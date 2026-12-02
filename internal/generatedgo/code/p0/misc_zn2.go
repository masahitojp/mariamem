package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN20Backward_lifo_buffer12end_of_spaceEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	return v2
}
func F__ZN20Count_distinct_field3addEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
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
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 536, 1))))
	if v7&int32(2) != 0 {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 484, 4)))
		v23 = F_tree_insert(m, v6+int32(200), v5, int32(0), v22)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			v27 = base.B2i32(v23 == int32(0))
			return v27
		}
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 464, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 4)))
		if base.Ui32(v10) < base.Ui32(v11) {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 484, 4)))
			v23 = F_tree_insert(m, v6+int32(200), v5, int32(0), v22)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				v27 = base.B2i32(v23 == int32(0))
				return v27
			}
		} else {
			v14 = F__ZN6Unique5flushEv(m, v6)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				if v14 != 0 {
					v27 = int32(1)
					return v27
				} else {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 484, 4)))
					v23 = F_tree_insert(m, v6+int32(200), v5, int32(0), v22)
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						return int32(0)
					} else {
						v27 = base.B2i32(v23 == int32(0))
						return v27
					}
				}
			}
		}
	}
}
func F__ZN20Explain_table_access10push_extraE17explain_extra_tag(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = l1
	v13 = F_insert_dynamic(m, l0+int32(368), v6+int32(12))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		m.G0 = v6 + int32(16)
		return
	}
}
func F__ZN20Explain_table_accessD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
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
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 528, 4)))
	if v5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
	m.T0[v7].(func(*base.Module, int32))(m, v5)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 1))))
	if v10 == int32(1) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	return
L5:
	;
	goto L3
L6:
	;
	v13 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 1))) = uint8(v13)
	goto L9
L7:
	;
	goto L8
L8:
	;
	goto L14
L9:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 428, 4)))
	F_my_free(m, v15)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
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
	m.G0 = v4
	F__ZSt9terminatev(m)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L4
	} else {
		goto L13
	}
L12:
	;
	goto L10
L13:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L14:
	;
	F_delete_dynamic(m, l0+int32(368))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 1))))
	if v34 == int32(1) {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	m.ExcPending = 0
	m.G0 = v4
	F__ZSt9terminatev(m)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L4
	} else {
		goto L18
	}
L17:
	;
	goto L15
L18:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L19:
	;
	v37 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 1))) = uint8(v37)
	goto L22
L20:
	;
	goto L21
L21:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 1))))
	if v48 == int32(1) {
		goto L27
	} else {
		goto L28
	}
L22:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	F_my_free(m, v39)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L21
L24:
	;
	m.ExcPending = 0
	m.G0 = v4
	F__ZSt9terminatev(m)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L4
	} else {
		goto L26
	}
L25:
	;
	goto L23
L26:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L27:
	;
	v51 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 1))) = uint8(v51)
	goto L30
L28:
	;
	goto L29
L29:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
	if v62 == int32(1) {
		goto L35
	} else {
		goto L36
	}
L30:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	F_my_free(m, v53)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L29
L32:
	;
	m.ExcPending = 0
	m.G0 = v4
	F__ZSt9terminatev(m)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L4
	} else {
		goto L34
	}
L33:
	;
	goto L31
L34:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L35:
	;
	v65 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v65)
	goto L38
L36:
	;
	goto L37
L37:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
	if v76 == int32(1) {
		goto L43
	} else {
		goto L44
	}
L38:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	F_my_free(m, v67)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	goto L37
L40:
	;
	m.ExcPending = 0
	m.G0 = v4
	F__ZSt9terminatev(m)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L4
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
	v79 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v79)
	goto L46
L44:
	;
	goto L45
L45:
	;
	return
L46:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	F_my_free(m, v81)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	goto L45
L48:
	;
	m.ExcPending = 0
	m.G0 = v4
	F__ZSt9terminatev(m)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L4
	} else {
		goto L50
	}
L49:
	;
	goto L47
L50:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN20Sys_var_tx_isolation14session_updateEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v12 int64
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int64
	_ = v19
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if v5 == int32(1) {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
		v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v8+int32(1800))), 0, 4))) = uint32(v12)
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
		v15 = v14
	} else {
		v15 = v5
	}
	if v15 != 0 {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4)))
		if v16&int32(1) != 0 {
		} else {
			v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10356, 4))) = uint32(v19)
		}
	} else {
		v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10356, 4))) = uint32(v19)
	}
	return int32(0)
}
func F__ZN20store_key_const_item10copy_innerEv(m *base.Module, l0 int32) int32 {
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
	var v22 int32
	_ = v22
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
	var v38 int32
	_ = v38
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
	var v45 int32
	_ = v45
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
	var v59 int32
	_ = v59
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 25, 1))))
	if v4 != 0 {
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
		if v39 != 0 {
			v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 102, 1))))
			v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
			v45 = v40 & v41
		} else {
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
			v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 506, 1))))
			v45 = v44
		}
		if v45&int32(255) != 0 {
			v51 = int32(1)
		} else {
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 74, 1))))
			v51 = v50
		}
		v52 = int32(1)
		v53 = v51 & v52
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v53)
		v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
		if base.Ui32(int32(2)) < base.Ui32(v56) {
			v59 = v52
		} else {
			v59 = v56
		}
		return v59
	} else {
		v5 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 25, 1))) = uint8(v5)
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 4)))
		v12 = m.T0[v11].(func(*base.Module, int32, int32, int32) int32)(m, v7, v8, v5)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
			if v12 != 0 {
				if v16&int32(255) != 0 {
				} else {
					if v12 < int32(0) {
						v22 = int32(1)
					} else {
						v22 = v12
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v22)
					v24 = v22
					if v24&int32(255) != 0 {
					} else {
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 4)))
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16248, 4)))
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 556, 4)))
						if v31 != int32(5) {
						} else {
							v34 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v34)
						}
					}
				}
			} else {
				v24 = v16
				if v24&int32(255) != 0 {
				} else {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 4)))
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16248, 4)))
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 556, 4)))
					if v31 != int32(5) {
					} else {
						v34 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v34)
					}
				}
			}
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
			if v39 != 0 {
				v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 102, 1))))
				v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
				v45 = v40 & v41
			} else {
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
				v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 506, 1))))
				v45 = v44
			}
			if v45&int32(255) != 0 {
				v51 = int32(1)
			} else {
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 74, 1))))
				v51 = v50
			}
			v52 = int32(1)
			v53 = v51 & v52
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v53)
			v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
			if base.Ui32(int32(2)) < base.Ui32(v56) {
				v59 = v52
			} else {
				v59 = v56
			}
			return v59
		}
	}
}
func F__ZN21Explain_aggr_filesort18print_json_membersEP11Json_writerb(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int64
	_ = v63
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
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
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v118 int64
	_ = v118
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
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	v4 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(288)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 2))) = uint16(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8))) = int64(1099511627776)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v14 + int32(32)
	goto L2
L1:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 1))))
	if v136 == int32(1) {
		goto L39
	} else {
		goto L40
	}
L2:
	;
	v38 = int32(1)
	v39 = l0 + int32(8)
	v41 = l0 + int32(20)
	goto L5
L3:
	;
	goto L1
L4:
	;
	v117 = int32(m.ExcTag)
	v118 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 1))))
	if v121 == int32(1) {
		goto L30
	} else {
		goto L31
	}
L5:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
	if v46 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v86 = F__ZN11Json_writer10add_memberEPKc(m, l1, int32(8415873))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L4
	} else {
		goto L18
	}
L7:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	if v38&int32(1) == int32(0) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	goto L6
L10:
	;
	v57 = F__ZN6String6appendEPKcm(m, v14+int32(8), int32(8929302), int32(2))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L4
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v59 = m.G1
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+int32(372))), 0, 4)))
	goto L14
L13:
	;
	goto L12
L14:
	;
	v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1904, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1904, 8))) = v63 & int64(-2049)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 296, 4)))
	m.T0[v71].(func(*base.Module, int32, int32, int32))(m, v46, v14+int32(8), int32(105))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L4
	} else {
		goto L15
	}
L15:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1904, 8))) = v63
	v75 = int32(0)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	if v76 != int32(2) {
		v38 = v75
		v39 = v45
		v41 = v47
		goto L5
	} else {
		goto L16
	}
L16:
	;
	v83 = F__ZN6String6appendEPKcm(m, v14+int32(8), int32(8698309), int32(5))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L4
	} else {
		goto L17
	}
L17:
	;
	v38 = v75
	v39 = v45
	v41 = v47
	goto L5
L18:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v89 != 0 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	F__ZN11Json_writer7add_strEPKc(m, v86, v102)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L4
	} else {
		goto L27
	}
L20:
	;
	v99 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+v97)), 0, 1))) = uint8(v99)
	goto L19
L21:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	if base.Ui32(v88) < base.Ui32(v90) {
		v97 = v89
		goto L20
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v94 = F__ZN13Binary_string11realloc_rawEm(m, v14+int32(12), v88+int32(1))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L4
	} else {
		goto L25
	}
L24:
	;
	goto L23
L25:
	;
	if v94 != 0 {
		goto L19
	} else {
		goto L26
	}
L26:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v97 = v96
	goto L20
L27:
	;
	if l2 == int32(0) {
		goto L1
	} else {
		goto L28
	}
L28:
	;
	F__ZN16Filesort_tracker18print_json_membersEP11Json_writer(m, l0+int32(32), l1)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L4
	} else {
		goto L29
	}
L29:
	;
	goto L3
L30:
	;
	v124 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 1))) = uint8(v124)
	goto L33
L31:
	;
	goto L32
L32:
	;
	{
		m.ExcTag = uint32(v117)
		m.ExcVals[0] = uint64(v118)
		m.ExcPending = 1
	}
	goto L37
L33:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	F_my_free(m, v126)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	goto L32
L35:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	goto L34
L37:
	;
	return
L38:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L39:
	;
	v139 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 1))) = uint8(v139)
	goto L42
L40:
	;
	goto L41
L41:
	;
	m.G0 = v14 + int32(288)
	return
L42:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	F_my_free(m, v141)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	goto L41
L44:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L37
	} else {
		goto L46
	}
L45:
	;
	goto L43
L46:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN21Lex_length_and_dec_st3setEPKcS1_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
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
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v198 int32
	_ = v198
	var v215 int32
	_ = v215
	var v226 int32
	_ = v226
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v309 int32
	_ = v309
	var v313 int32
	_ = v313
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v348 int64
	_ = v348
	var v351 int64
	_ = v351
	var v357 int64
	_ = v357
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v391 int32
	_ = v391
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v433 int64
	_ = v433
	var v441 int64
	_ = v441
	var v447 int64
	_ = v447
	var v460 int64
	_ = v460
	var v469 int64
	_ = v469
	var v481 int64
	_ = v481
	var v483 int32
	_ = v483
	var v516 int64
	_ = v516
	var v518 int32
	_ = v518
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v531 int32
	_ = v531
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v544 int32
	_ = v544
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v570 int32
	_ = v570
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v581 int32
	_ = v581
	var v591 int32
	_ = v591
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v650 int32
	_ = v650
	var v652 int32
	_ = v652
	var v676 int32
	_ = v676
	var v683 int32
	_ = v683
	var v690 int32
	_ = v690
	var v695 int32
	_ = v695
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v710 int32
	_ = v710
	var v716 int32
	_ = v716
	var v733 int32
	_ = v733
	var v744 int32
	_ = v744
	var v755 int32
	_ = v755
	var v759 int32
	_ = v759
	var v770 int32
	_ = v770
	var v772 int32
	_ = v772
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v789 int32
	_ = v789
	var v793 int32
	_ = v793
	var v798 int32
	_ = v798
	var v800 int32
	_ = v800
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v819 int32
	_ = v819
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v827 int32
	_ = v827
	var v831 int32
	_ = v831
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v844 int32
	_ = v844
	var v849 int32
	_ = v849
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v857 int32
	_ = v857
	var v859 int32
	_ = v859
	var v866 int64
	_ = v866
	var v869 int64
	_ = v869
	var v875 int64
	_ = v875
	var v876 int32
	_ = v876
	var v878 int32
	_ = v878
	var v883 int32
	_ = v883
	var v885 int32
	_ = v885
	var v887 int32
	_ = v887
	var v889 int32
	_ = v889
	var v895 int32
	_ = v895
	var v898 int32
	_ = v898
	var v909 int32
	_ = v909
	var v931 int32
	_ = v931
	var v932 int32
	_ = v932
	var v951 int64
	_ = v951
	var v959 int64
	_ = v959
	var v965 int64
	_ = v965
	var v978 int64
	_ = v978
	var v987 int64
	_ = v987
	var v999 int64
	_ = v999
	var v1001 int32
	_ = v1001
	var v1034 int64
	_ = v1034
	var v1036 int32
	_ = v1036
	var v1041 int32
	_ = v1041
	var v1042 int32
	_ = v1042
	var v1044 int32
	_ = v1044
	var v1049 int32
	_ = v1049
	var v1050 int32
	_ = v1050
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v4
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))))
	if l1 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v20 = int32(8)
	goto L3
L2:
	;
	v20 = v4
	goto L3
L3:
	;
	v21 = v15&int32(-128) | v20
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))) = uint8(v21)
	if l1 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v26 = v9 + int32(12)
	v39 = m.G0
	v41 = v39 - int32(16)
	goto L11
L5:
	;
	v535 = v21
	goto L6
L6:
	;
	if l2 != 0 {
		goto L111
	} else {
		goto L112
	}
L7:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	v523 = base.B2i32(v518 != int32(0)) | base.B2i32(base.Ui64(int64(4294967295)) < base.Ui64(v516))
	if v523 != 0 {
		goto L105
	} else {
		goto L106
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 4))) = l1
	v516 = int64(0)
	goto L7
L9:
	;
	if v63&int32(255) == int32(45) {
		goto L28
	} else {
		goto L29
	}
L10:
	;
	v132 = v41 + int32(12)
	v134 = v58 + int32(65535)
	goto L9
L11:
	;
	v45 = v41 + int32(12)
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v46 == int32(0) {
		v483 = v45
		goto L8
	} else {
		goto L14
	}
L14:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v58 = l1
	v60 = l1 + int32(65535)
	v63 = v46
	goto L15
L15:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(1)+v63&int32(255))), 0, 1))))
	if v73&int32(8) == int32(0) {
		goto L10
	} else {
		goto L17
	}
L16:
	;
	v483 = v45
	goto L8
L17:
	;
	v78 = int32(1)
	v81 = v58 + v78
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))))
	if v82 != 0 {
		v58 = v81
		v60 = v60 + v78
		v63 = v82
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L26:
	;
	if v184&int32(255) == int32(48) {
		goto L41
	} else {
		goto L42
	}
L27:
	;
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))))
	v183 = v177
	v184 = v182
	v185 = v179
	v186 = v181
	v187 = v180
	goto L26
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(-1)
	v158 = v58 + int32(1)
	if v158 == v134 {
		v483 = v132
		goto L8
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(0)
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
	if v165 != int32(43) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v177 = v158
	v179 = int32(368547758)
	v180 = int32(8)
	v181 = int32(92233720)
	goto L27
L32:
	;
	v183 = v58
	v184 = v165
	v185 = int32(737095516)
	v186 = int32(184467440)
	v187 = int32(15)
	goto L26
L33:
	;
	goto L34
L34:
	;
	v172 = v58 + int32(1)
	if v172 == v134 {
		v483 = v132
		goto L8
	} else {
		goto L35
	}
L35:
	;
	v177 = v172
	v179 = int32(737095516)
	v180 = int32(15)
	v181 = int32(184467440)
	goto L27
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(34)
	if v63&int32(255) == int32(45) {
		goto L102
	} else {
		goto L103
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v367
	v460 = base.I64_extend_i32_u(v331)*int64(10) + base.I64_extend_i32_u(v288)*int64(10000000000) + base.I64_extend_i32_u(v360)&int64(255)
	if v63&int32(255) == int32(45) {
		goto L98
	} else {
		goto L99
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v334
	v441 = base.I64_extend_i32_u(v331) + base.I64_extend_i32_u(v288)*int64(1000000000)
	if v63&int32(255) == int32(45) {
		goto L95
	} else {
		goto L96
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v414
	if v63&int32(255) == int32(45) {
		goto L92
	} else {
		goto L93
	}
L40:
	;
	if base.Ui32(v134) < base.Ui32(v237) {
		goto L52
	} else {
		goto L53
	}
L41:
	;
	v192 = int32(0)
	if v183+int32(1) == v134 {
		v413 = v192
		v414 = v60
		goto L39
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v226 = v184 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v226&int32(255)) {
		v483 = v132
		goto L8
	} else {
		goto L51
	}
L44:
	;
	v198 = v183 + int32(10)
	goto L45
L45:
	;
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198-int32(9))), 0, 1))))
	if v215 == int32(48) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v237 = v198
	v241 = v192
	v252 = v198 - int32(9)
	goto L40
L47:
	;
	if v198-int32(8) != v134 {
		v198 = v198 + int32(1)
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
	v413 = v192
	v414 = v60
	goto L39
L51:
	;
	v237 = v183 + int32(9)
	v241 = v226 & int32(255)
	v252 = v183 + int32(1)
	goto L40
L52:
	;
	v254 = v134
	goto L54
L53:
	;
	v254 = v237
	goto L54
L54:
	;
	if v252 != v254 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v260 = v241
	v261 = v252
	goto L58
L56:
	;
	v288 = v241
	v289 = v252
	goto L57
L57:
	;
	if v289 == v134 {
		v413 = v288
		v414 = v289
		goto L39
	} else {
		goto L62
	}
L58:
	;
	v271 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 1))))
	v275 = (v271 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v275) {
		v413 = v260
		v414 = v261
		goto L39
	} else {
		goto L60
	}
L59:
	;
	v288 = v280
	v289 = v282
	goto L57
L60:
	;
	v280 = v260*int32(10) + v275
	v282 = v261 + int32(1)
	if v282 != v254 {
		v260 = v280
		v261 = v282
		goto L58
	} else {
		goto L61
	}
L61:
	;
	goto L59
L62:
	;
	v301 = v289 + int32(9)
	if base.Ui32(v134) < base.Ui32(v301) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v303 = v134
	goto L65
L64:
	;
	v303 = v301
	goto L65
L65:
	;
	v304 = int32(0)
	v309 = v304
	v313 = v304
	goto L68
L66:
	;
	v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 1))))
	v360 = v358 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v360&int32(255)) {
		goto L38
	} else {
		goto L77
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v339
	v348 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v339-v289)<<(uint(int32(2))%32))), 8963936, 4))))
	v351 = base.I64_extend_i32_u(v341) + v348*base.I64_extend_i32_u(v288)
	if v63&int32(255) == int32(45) {
		goto L74
	} else {
		goto L75
	}
L68:
	;
	v321 = v309 + v289
	v322 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 1))))
	v326 = (v322 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v326) {
		v339 = v321
		v341 = v313
		goto L67
	} else {
		goto L70
	}
L69:
	;
	if v134 != v303 {
		goto L66
	} else {
		goto L72
	}
L70:
	;
	v331 = v313*int32(10) + v326
	v333 = v309 + int32(1)
	v334 = v289 + v333
	if v334 != v303 {
		v309 = v333
		v313 = v331
		goto L68
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	if v333 == int32(9) {
		goto L38
	} else {
		goto L73
	}
L73:
	;
	v339 = v334
	v341 = v331
	goto L67
L74:
	;
	v357 = int64(0) - v351
	goto L76
L75:
	;
	v357 = v351
	goto L76
L76:
	;
	v516 = v357
	goto L7
L77:
	;
	v365 = v333 + v289
	v367 = v365 + int32(1)
	if v367 == v134 {
		goto L37
	} else {
		goto L78
	}
L78:
	;
	v369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 1))))
	v371 = v369 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v371&int32(255)) {
		goto L37
	} else {
		goto L79
	}
L79:
	;
	v377 = v365 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v377
	if v377 != v134 {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	v391 = v371 + v360*int32(10)
	if v288 != v186 {
		goto L87
	} else {
		goto L88
	}
L81:
	;
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 1))))
	if base.Ui32((v380-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		goto L36
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	if base.Ui32(v186) < base.Ui32(v288) {
		goto L36
	} else {
		goto L86
	}
L84:
	;
	if base.Ui32(v288) <= base.Ui32(v186) {
		goto L80
	} else {
		goto L85
	}
L85:
	;
	goto L36
L86:
	;
	goto L80
L87:
	;
	v516 = base.I64_extend_i32_u(v331)*int64(100) + base.I64_extend_i32_u(v288)*int64(100000000000) + base.I64_extend_i32_u(v391)&int64(255)
	goto L7
L88:
	;
	if base.Ui32(v185) < base.Ui32(v331) {
		goto L36
	} else {
		goto L89
	}
L89:
	;
	if v331 != v185 {
		goto L87
	} else {
		goto L90
	}
L90:
	;
	if base.Ui32(v187) < base.Ui32(v391&int32(255)) {
		goto L36
	} else {
		goto L91
	}
L91:
	;
	goto L87
L92:
	;
	v433 = base.I64_extend_i32_s(int32(0) - v413)
	goto L94
L93:
	;
	v433 = base.I64_extend_i32_u(v413)
	goto L94
L94:
	;
	v516 = v433
	goto L7
L95:
	;
	v447 = int64(0) - v441
	goto L97
L96:
	;
	v447 = v441
	goto L97
L97:
	;
	v516 = v447
	goto L7
L98:
	;
	if base.Ui64(int64(-9223372036854775807-1)) < base.Ui64(v460) {
		goto L36
	} else {
		goto L101
	}
L99:
	;
	v469 = v460
	goto L100
L100:
	;
	v516 = v469
	goto L7
L101:
	;
	v469 = int64(0) - v460
	goto L100
L102:
	;
	v481 = int64(-9223372036854775807 - 1)
	goto L104
L103:
	;
	v481 = int64(-1)
	goto L104
L104:
	;
	v516 = v481
	goto L7
L105:
	;
	v524 = int32(-1)
	goto L107
L106:
	;
	v524 = base.I32_wrap_i64(v516)
	goto L107
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v524
	v526 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))))
	if v523 != 0 {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v531 = int32(32)
	goto L110
L109:
	;
	v531 = int32(0)
	goto L110
L110:
	;
	v535 = v526&int32(-49) | v531
	goto L6
L111:
	;
	v538 = int32(16)
	goto L113
L112:
	;
	v538 = int32(0)
	goto L113
L113:
	;
	v539 = v535 | v538
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))) = uint8(v539)
	if l2 != 0 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v544 = v9 + int32(8)
	v557 = m.G0
	v559 = v557 - int32(16)
	goto L121
L115:
	;
	goto L116
L116:
	;
	m.G0 = v9 + int32(16)
	return
L117:
	;
	v1036 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v1041 = base.B2i32(v1036 != int32(0)) | base.B2i32(base.Ui64(int64(255)) < base.Ui64(v1034))
	if v1041 != 0 {
		goto L215
	} else {
		goto L216
	}
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 0, 4))) = int32(33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1001)), 0, 4))) = l2
	v1034 = int64(0)
	goto L117
L119:
	;
	if v581&int32(255) == int32(45) {
		goto L138
	} else {
		goto L139
	}
L120:
	;
	v650 = v559 + int32(12)
	v652 = v576 + int32(65535)
	goto L119
L121:
	;
	v563 = v559 + int32(12)
	v564 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v564 == int32(0) {
		v1001 = v563
		goto L118
	} else {
		goto L124
	}
L124:
	;
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v576 = l2
	v578 = l2 + int32(65535)
	v581 = v564
	goto L125
L125:
	;
	v591 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570+int32(1)+v581&int32(255))), 0, 1))))
	if v591&int32(8) == int32(0) {
		goto L120
	} else {
		goto L127
	}
L126:
	;
	v1001 = v563
	goto L118
L127:
	;
	v596 = int32(1)
	v599 = v576 + v596
	v600 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 0, 1))))
	if v600 != 0 {
		v576 = v599
		v578 = v578 + v596
		v581 = v600
		goto L125
	} else {
		goto L128
	}
L128:
	;
	goto L126
L136:
	;
	if v702&int32(255) == int32(48) {
		goto L151
	} else {
		goto L152
	}
L137:
	;
	v700 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v695)), 0, 1))))
	v701 = v695
	v702 = v700
	v703 = v697
	v704 = v699
	v705 = v698
	goto L136
L138:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 0, 4))) = int32(-1)
	v676 = v576 + int32(1)
	if v676 == v652 {
		v1001 = v650
		goto L118
	} else {
		goto L141
	}
L139:
	;
	goto L140
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 0, 4))) = int32(0)
	v683 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 0, 1))))
	if v683 != int32(43) {
		goto L142
	} else {
		goto L143
	}
L141:
	;
	v695 = v676
	v697 = int32(368547758)
	v698 = int32(8)
	v699 = int32(92233720)
	goto L137
L142:
	;
	v701 = v576
	v702 = v683
	v703 = int32(737095516)
	v704 = int32(184467440)
	v705 = int32(15)
	goto L136
L143:
	;
	goto L144
L144:
	;
	v690 = v576 + int32(1)
	if v690 == v652 {
		v1001 = v650
		goto L118
	} else {
		goto L145
	}
L145:
	;
	v695 = v690
	v697 = int32(737095516)
	v698 = int32(15)
	v699 = int32(184467440)
	goto L137
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 0, 4))) = int32(34)
	if v581&int32(255) == int32(45) {
		goto L212
	} else {
		goto L213
	}
L147:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 0, 4))) = v885
	v978 = base.I64_extend_i32_u(v849)*int64(10) + base.I64_extend_i32_u(v806)*int64(10000000000) + base.I64_extend_i32_u(v878)&int64(255)
	if v581&int32(255) == int32(45) {
		goto L208
	} else {
		goto L209
	}
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 0, 4))) = v852
	v959 = base.I64_extend_i32_u(v849) + base.I64_extend_i32_u(v806)*int64(1000000000)
	if v581&int32(255) == int32(45) {
		goto L205
	} else {
		goto L206
	}
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 0, 4))) = v932
	if v581&int32(255) == int32(45) {
		goto L202
	} else {
		goto L203
	}
L150:
	;
	if base.Ui32(v652) < base.Ui32(v755) {
		goto L162
	} else {
		goto L163
	}
L151:
	;
	v710 = int32(0)
	if v701+int32(1) == v652 {
		v931 = v710
		v932 = v578
		goto L149
	} else {
		goto L154
	}
L152:
	;
	goto L153
L153:
	;
	v744 = v702 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v744&int32(255)) {
		v1001 = v650
		goto L118
	} else {
		goto L161
	}
L154:
	;
	v716 = v701 + int32(10)
	goto L155
L155:
	;
	v733 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716-int32(9))), 0, 1))))
	if v733 == int32(48) {
		goto L157
	} else {
		goto L158
	}
L156:
	;
	v755 = v716
	v759 = v710
	v770 = v716 - int32(9)
	goto L150
L157:
	;
	if v716-int32(8) != v652 {
		v716 = v716 + int32(1)
		goto L155
	} else {
		goto L160
	}
L158:
	;
	goto L159
L159:
	;
	goto L156
L160:
	;
	v931 = v710
	v932 = v578
	goto L149
L161:
	;
	v755 = v701 + int32(9)
	v759 = v744 & int32(255)
	v770 = v701 + int32(1)
	goto L150
L162:
	;
	v772 = v652
	goto L164
L163:
	;
	v772 = v755
	goto L164
L164:
	;
	if v770 != v772 {
		goto L165
	} else {
		goto L166
	}
L165:
	;
	v778 = v759
	v779 = v770
	goto L168
L166:
	;
	v806 = v759
	v807 = v770
	goto L167
L167:
	;
	if v807 == v652 {
		v931 = v806
		v932 = v807
		goto L149
	} else {
		goto L172
	}
L168:
	;
	v789 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 0, 1))))
	v793 = (v789 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v793) {
		v931 = v778
		v932 = v779
		goto L149
	} else {
		goto L170
	}
L169:
	;
	v806 = v798
	v807 = v800
	goto L167
L170:
	;
	v798 = v778*int32(10) + v793
	v800 = v779 + int32(1)
	if v800 != v772 {
		v778 = v798
		v779 = v800
		goto L168
	} else {
		goto L171
	}
L171:
	;
	goto L169
L172:
	;
	v819 = v807 + int32(9)
	if base.Ui32(v652) < base.Ui32(v819) {
		goto L173
	} else {
		goto L174
	}
L173:
	;
	v821 = v652
	goto L175
L174:
	;
	v821 = v819
	goto L175
L175:
	;
	v822 = int32(0)
	v827 = v822
	v831 = v822
	goto L178
L176:
	;
	v876 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v852)), 0, 1))))
	v878 = v876 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v878&int32(255)) {
		goto L148
	} else {
		goto L187
	}
L177:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 0, 4))) = v857
	v866 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v857-v807)<<(uint(int32(2))%32))), 8963936, 4))))
	v869 = base.I64_extend_i32_u(v859) + v866*base.I64_extend_i32_u(v806)
	if v581&int32(255) == int32(45) {
		goto L184
	} else {
		goto L185
	}
L178:
	;
	v839 = v827 + v807
	v840 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839)), 0, 1))))
	v844 = (v840 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v844) {
		v857 = v839
		v859 = v831
		goto L177
	} else {
		goto L180
	}
L179:
	;
	if v652 != v821 {
		goto L176
	} else {
		goto L182
	}
L180:
	;
	v849 = v831*int32(10) + v844
	v851 = v827 + int32(1)
	v852 = v807 + v851
	if v852 != v821 {
		v827 = v851
		v831 = v849
		goto L178
	} else {
		goto L181
	}
L181:
	;
	goto L179
L182:
	;
	if v851 == int32(9) {
		goto L148
	} else {
		goto L183
	}
L183:
	;
	v857 = v852
	v859 = v849
	goto L177
L184:
	;
	v875 = int64(0) - v869
	goto L186
L185:
	;
	v875 = v869
	goto L186
L186:
	;
	v1034 = v875
	goto L117
L187:
	;
	v883 = v851 + v807
	v885 = v883 + int32(1)
	if v885 == v652 {
		goto L147
	} else {
		goto L188
	}
L188:
	;
	v887 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 0, 1))))
	v889 = v887 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v889&int32(255)) {
		goto L147
	} else {
		goto L189
	}
L189:
	;
	v895 = v883 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 0, 4))) = v895
	if v895 != v652 {
		goto L191
	} else {
		goto L192
	}
L190:
	;
	v909 = v889 + v878*int32(10)
	if v806 != v704 {
		goto L197
	} else {
		goto L198
	}
L191:
	;
	v898 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v895)), 0, 1))))
	if base.Ui32((v898-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		goto L146
	} else {
		goto L194
	}
L192:
	;
	goto L193
L193:
	;
	if base.Ui32(v704) < base.Ui32(v806) {
		goto L146
	} else {
		goto L196
	}
L194:
	;
	if base.Ui32(v806) <= base.Ui32(v704) {
		goto L190
	} else {
		goto L195
	}
L195:
	;
	goto L146
L196:
	;
	goto L190
L197:
	;
	v1034 = base.I64_extend_i32_u(v849)*int64(100) + base.I64_extend_i32_u(v806)*int64(100000000000) + base.I64_extend_i32_u(v909)&int64(255)
	goto L117
L198:
	;
	if base.Ui32(v703) < base.Ui32(v849) {
		goto L146
	} else {
		goto L199
	}
L199:
	;
	if v849 != v703 {
		goto L197
	} else {
		goto L200
	}
L200:
	;
	if base.Ui32(v705) < base.Ui32(v909&int32(255)) {
		goto L146
	} else {
		goto L201
	}
L201:
	;
	goto L197
L202:
	;
	v951 = base.I64_extend_i32_s(int32(0) - v931)
	goto L204
L203:
	;
	v951 = base.I64_extend_i32_u(v931)
	goto L204
L204:
	;
	v1034 = v951
	goto L117
L205:
	;
	v965 = int64(0) - v959
	goto L207
L206:
	;
	v965 = v959
	goto L207
L207:
	;
	v1034 = v965
	goto L117
L208:
	;
	if base.Ui64(int64(-9223372036854775807-1)) < base.Ui64(v978) {
		goto L146
	} else {
		goto L211
	}
L209:
	;
	v987 = v978
	goto L210
L210:
	;
	v1034 = v987
	goto L117
L211:
	;
	v987 = int64(0) - v978
	goto L210
L212:
	;
	v999 = int64(-9223372036854775807 - 1)
	goto L214
L213:
	;
	v999 = int64(-1)
	goto L214
L214:
	;
	v1034 = v999
	goto L117
L215:
	;
	v1042 = int32(-1)
	goto L217
L216:
	;
	v1042 = base.I32_wrap_i64(v1034)
	goto L217
L217:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v1042)
	v1044 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))))
	if v1041 != 0 {
		goto L218
	} else {
		goto L219
	}
L218:
	;
	v1049 = int32(64)
	goto L220
L219:
	;
	v1049 = int32(0)
	goto L220
L220:
	;
	v1050 = v1044&int32(191) | v1049
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))) = uint8(v1050)
	goto L116
}
func F__ZN21Partition_read_cursorD0Ev(m *base.Module, l0 int32) {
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
	var v20 int32
	_ = v20
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v61 int64
	_ = v61
	v5 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(17023216)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(17023368)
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
	v20 = m.ExcPending
	if v20 != 0 {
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
	return
L10:
	;
	goto L8
L11:
	;
	goto L5
L12:
	;
	if l0 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L13:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v33 != 0 {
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
	v50 = m.ExcPending
	if v50 != 0 {
		goto L9
	} else {
		goto L23
	}
L16:
	;
	F_my_free(m, v33)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v36 == int32(0) {
		goto L12
	} else {
		goto L20
	}
L19:
	;
	goto L18
L20:
	;
	F_end_slave_io_cache(m, v36)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L15
	} else {
		goto L21
	}
L21:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	F_my_free(m, v41)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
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
	return
L25:
	;
	F_dlfree(m, l0)
	mBase = m.M
	goto L24
L26:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v54 == int32(0) {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v58 = F_malloc_usable_size(m, l0)
	mBase = m.M
	v61 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v58))
	goto L25
}
func F__ZN21sp_instr_copen_by_ref7executeEP3THDPj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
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
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4058, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4058, 4))) = v7 & int32(-2049)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, v12)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4))) = v15
		v23 = F__ZN13sp_lex_keeper26validate_lex_and_exec_coreEP3THDPjbP12sp_lex_instr(m, l0+int32(36), l1, l2, int32(0), l0)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
			F__Z13cleanup_itemsP4Item(m, v26)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4))) = v11
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v30 + int32(1)
				return v23
			}
		}
	}
}
func F__ZN22Gcalc_poly_transporter10start_ringEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v7
	return int32(0)
}
func F__ZN22Histogram_json_builder19append_column_valueEPvb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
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
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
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
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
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
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v159 int32
	_ = v159
	var v160 int64
	_ = v160
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v186 int32
	_ = v186
	var v187 int64
	_ = v187
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v205 int32
	_ = v205
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v251 int32
	_ = v251
	v4 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(1584)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 812, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 796, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 816, 2))) = uint16(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 804, 8))) = int64(3289944948736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 800, 4))) = v11 + int32(818)
	goto L3
L1:
	;
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))))
	if v224 == int32(1) {
		goto L72
	} else {
		goto L73
	}
L2:
	;
	v220 = int32(0)
	goto L1
L3:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 300, 4)))
	m.T0[v27].(func(*base.Module, int32, int32, int32))(m, v24, l1, v25)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L2
L5:
	;
	v186 = int32(m.ExcTag)
	v187 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 816, 1))))
	if v190 == int32(1) {
		goto L63
	} else {
		goto L64
	}
L6:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v32 = v11 + int32(796)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 132, 4)))
	v37 = m.T0[v36].(func(*base.Module, int32, int32, int32) int32)(m, v30, v32, v32)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v39 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 2))) = uint16(v39)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = int64(3289944948736)
	v48 = v11 + int32(30)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v48
	v51 = v11 + int32(12)
	goto L8
L8:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 1))))
	if v52 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L4
L10:
	;
	v159 = int32(m.ExcTag)
	v160 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))))
	if v163 == int32(1) {
		goto L55
	} else {
		goto L56
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = int32(18519836)
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 800, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 804, 4)))
	v125 = F__ZN13Binary_string7set_hexEPKcj(m, v51, v123, v124)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L10
	} else {
		goto L41
	}
L12:
	;
	v55 = int32(766)
	v58 = v48
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v55
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
	v69 = F_json_escape(m, v63, v64, v64+v65, int32(18484592), v58, v55+v58)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L10
	} else {
		goto L15
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v69
	v90 = l0 + int32(88)
	if l2 != 0 {
		goto L28
	} else {
		goto L29
	}
L15:
	;
	if v69 < int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v73 = int32(1)
	if v69 != int32(-1) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	goto L14
L19:
	;
	if v69 != int32(-2) {
		v220 = v73
		goto L1
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
	if int32(0) <= v78 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L11
L23:
	;
	v83 = F__ZN13Binary_string10real_allocEm(m, v51, v78<<(uint(int32(1))%32))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L10
	} else {
		goto L26
	}
L24:
	;
	v86 = v78
	goto L25
L25:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v55 = v86
	v58 = v87
	goto L13
L26:
	;
	if v83 != 0 {
		v220 = v73
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
	v86 = v85
	goto L25
L28:
	;
	v93 = int32(8443534)
	goto L30
L29:
	;
	v93 = int32(8663713)
	goto L30
L30:
	;
	v94 = F__ZN11Json_writer10add_memberEPKc(m, v90, v93)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L10
	} else {
		goto L31
	}
L31:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	if v97 != 0 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	F__ZN11Json_writer7add_strEPKc(m, v90, v110)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L10
	} else {
		goto L40
	}
L33:
	;
	v107 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+v105)), 0, 1))) = uint8(v107)
	goto L32
L34:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
	if base.Ui32(v96) < base.Ui32(v98) {
		v105 = v97
		goto L33
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v102 = F__ZN13Binary_string11realloc_rawEm(m, v51, v96+int32(1))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L10
	} else {
		goto L38
	}
L37:
	;
	goto L36
L38:
	;
	if v102 != 0 {
		goto L32
	} else {
		goto L39
	}
L39:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v105 = v104
	goto L33
L40:
	;
	goto L2
L41:
	;
	v128 = l0 + int32(88)
	if l2 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v131 = int32(8419376)
	goto L44
L43:
	;
	v131 = int32(8419386)
	goto L44
L44:
	;
	v132 = F__ZN11Json_writer10add_memberEPKc(m, v128, v131)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L10
	} else {
		goto L45
	}
L45:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	if v135 != 0 {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	F__ZN11Json_writer7add_strEPKc(m, v128, v148)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L10
	} else {
		goto L54
	}
L47:
	;
	v145 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+v143)), 0, 1))) = uint8(v145)
	goto L46
L48:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
	if base.Ui32(v134) < base.Ui32(v136) {
		v143 = v135
		goto L47
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v140 = F__ZN13Binary_string11realloc_rawEm(m, v51, v134+int32(1))
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L10
	} else {
		goto L52
	}
L51:
	;
	goto L50
L52:
	;
	if v140 != 0 {
		goto L46
	} else {
		goto L53
	}
L53:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v143 = v142
	goto L47
L54:
	;
	goto L9
L55:
	;
	v166 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))) = uint8(v166)
	goto L58
L56:
	;
	goto L57
L57:
	;
	{
		m.ExcTag = uint32(v159)
		m.ExcVals[0] = uint64(v160)
		m.ExcPending = 1
	}
	goto L5
L58:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	F_my_free(m, v168)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	goto L57
L60:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L5
	} else {
		goto L62
	}
L61:
	;
	goto L59
L62:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L63:
	;
	v193 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 816, 1))) = uint8(v193)
	goto L66
L64:
	;
	goto L65
L65:
	;
	{
		m.ExcTag = uint32(v186)
		m.ExcVals[0] = uint64(v187)
		m.ExcPending = 1
	}
	goto L70
L66:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 800, 4)))
	F_my_free(m, v195)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	goto L65
L68:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	goto L67
L70:
	;
	return int32(0)
L71:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L72:
	;
	v227 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))) = uint8(v227)
	goto L75
L73:
	;
	goto L74
L74:
	;
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 816, 1))))
	if v238 == int32(1) {
		goto L80
	} else {
		goto L81
	}
L75:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	F_my_free(m, v229)
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	goto L74
L77:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L70
	} else {
		goto L79
	}
L78:
	;
	goto L76
L79:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L80:
	;
	v241 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 816, 1))) = uint8(v241)
	goto L83
L81:
	;
	goto L82
L82:
	;
	m.G0 = v11 + int32(1584)
	return v220
L83:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 800, 4)))
	F_my_free(m, v243)
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	goto L82
L85:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L70
	} else {
		goto L87
	}
L86:
	;
	goto L84
L87:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN22Histogram_json_builder30finalize_bucket_with_end_valueEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int64
	_ = v13
	var v14 int64
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int64
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	v7 = F__ZN22Histogram_json_builder19append_column_valueEPvb(m, l0, l1, int32(0))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 == int32(0) {
			v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
			v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
			v16 = l0 + int32(88)
			v18 = F__ZN11Json_writer10add_memberEPKc(m, v16, int32(8613192))
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				F__ZN11Json_writer10add_doubleEd(m, v18, base.F64_div(base.F64_convert_i64_s(v14), base.F64_convert_i64_u(v13)))
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return int32(0)
				} else {
					v26 = F__ZN11Json_writer10add_memberEPKc(m, v16, int32(8423903))
					mBase = m.M
					v27 = m.ExcPending
					if v27 != 0 {
						return int32(0)
					} else {
						v28 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))))
						F__ZN11Json_writer6add_llEx(m, v26, v28)
						mBase = m.M
						v30 = m.ExcPending
						if v30 != 0 {
							return int32(0)
						} else {
							F__ZN11Json_writer10end_objectEv(m, v16)
							mBase = m.M
							v32 = m.ExcPending
							if v32 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = int64(0)
								v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v37 + int32(1)
								return v7
							}
						}
					}
				}
			}
		} else {
			return v7
		}
	}
}
func F__ZN22Histogram_json_builderD0Ev(m *base.Module, l0 int32) {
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
			v19 = m.ExcPending
			if v19 != 0 {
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
func F__ZN22Partial_rows_log_event13get_data_sizeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int64
	_ = v3
	var v4 int64
	_ = v4
	var v8 int32
	_ = v8
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
	return v2 + base.I32_wrap_i64(v3-v4) + v8<<(uint(int32(3))%32)&int32(8) + int32(9)
}
func F__ZN22Partial_rows_log_event17write_data_headerEP16Log_event_writer(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int64
	_ = v11
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int64
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	v5 = m.G0
	v7 = v5 - int32(192)
	m.G0 = v7
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 1))) = uint8(v9)
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8))) = base.I64_rotl(v11, int64(32))
	if v9&int32(1) == int32(0) {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		if v19 != 0 {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
			v22 = F_crc32_z(m, v20, v7, int32(9))
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v22
		} else {
		}
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v25 = int32(1)
		v27 = l1 + v24>>(uint(v25)%32)
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		if v24&v25 != 0 {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v28)), 0, 4)))
			v35 = v34
		} else {
			v35 = v28
		}
		v36 = m.T0[v35].(func(*base.Module, int32, int32, int32) int32)(m, v27, v7, int32(9))
		mBase = m.M
		v39 = m.ExcPending
		if v39 != 0 {
			return int32(0)
		} else {
			v64 = v36
			m.G0 = v7 + int32(192)
			return base.B2i32(v64 != int32(0))
		}
	} else {
		v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 9, 8))) = v40
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		if v42 != 0 {
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
			v45 = F_crc32_z(m, v43, v7, int32(17))
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v45
		} else {
		}
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v48 = int32(1)
		v50 = l1 + v47>>(uint(v48)%32)
		v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		if v47&v48 != 0 {
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v51)), 0, 4)))
			v58 = v57
		} else {
			v58 = v51
		}
		v59 = m.T0[v58].(func(*base.Module, int32, int32, int32) int32)(m, v50, v7, int32(17))
		mBase = m.M
		v60 = m.ExcPending
		if v60 != 0 {
			return int32(0)
		} else {
			v64 = v59
			m.G0 = v7 + int32(192)
			return base.B2i32(v64 != int32(0))
		}
	}
}
func F__ZN22Sql_cmd_alter_sequence7executeEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v21 int32
	_ = v21
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v52 int32
	_ = v52
	var v75 int64
	_ = v75
	var v78 int32
	_ = v78
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v151, v151__h uint64
	_, _ = v151, v151__h
	var v156 int64
	_ = v156
	var v189 int32
	_ = v189
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v201, v201__h uint64
	_, _ = v201, v201__h
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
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
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v279 int32
	_ = v279
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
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
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v324 int32
	_ = v324
	var v325 int64
	_ = v325
	var v330 int64
	_ = v330
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v343 int64
	_ = v343
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v395 int32
	_ = v395
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v429 int32
	_ = v429
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v438 int64
	_ = v438
	var v440 int32
	_ = v440
	var v445 int64
	_ = v445
	var v451 int64
	_ = v451
	var v452 int32
	_ = v452
	var v460 int64
	_ = v460
	var v461 int32
	_ = v461
	var v469 int64
	_ = v469
	var v470 int32
	_ = v470
	var v478 int64
	_ = v478
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v496 int32
	_ = v496
	var v498 int64
	_ = v498
	var v502 int64
	_ = v502
	var v503 int32
	_ = v503
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v538 int32
	_ = v538
	var v541 int32
	_ = v541
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v562 int64
	_ = v562
	var v564 int64
	_ = v564
	var v569 int64
	_ = v569
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v579 int64
	_ = v579
	var v580 int32
	_ = v580
	var v584 int64
	_ = v584
	var v590 int64
	_ = v590
	var v591 int64
	_ = v591
	var v593 int64
	_ = v593
	var v598 int64
	_ = v598
	var v600 int64
	_ = v600
	var v601 int64
	_ = v601
	var v603 int64
	_ = v603
	var v607 int64
	_ = v607
	var v613 int64
	_ = v613
	var v619 int32
	_ = v619
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v626 int32
	_ = v626
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v650 int32
	_ = v650
	var v653 int32
	_ = v653
	var v657 int32
	_ = v657
	var v659 int32
	_ = v659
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
	var v671 int32
	_ = v671
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v683 int32
	_ = v683
	var v686 int64
	_ = v686
	var v690 int32
	_ = v690
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v695 int64
	_ = v695
	var v698 int32
	_ = v698
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v720 int32
	_ = v720
	var v729 int32
	_ = v729
	var v736 int32
	_ = v736
	var v739 int32
	_ = v739
	var v741 int32
	_ = v741
	var v743 int32
	_ = v743
	var v749 int32
	_ = v749
	var v755 int32
	_ = v755
	v14 = m.G0
	v16 = v14 - int32(816)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 3408, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 132, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 796, 4))) = int32(16769056)
	v24, v24__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v16, int32(800), v24, v24__h)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4)))
	v29 = v21 + int32(504)
	if v29 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v16 + int32(816)
	return v755
L2:
	;
	goto L7
L3:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8))) = int64(1099511627775)
	goto L5
L4:
	;
	goto L5
L5:
	;
	goto L2
L7:
	;
	goto L8
L8:
	;
	v34 = int32(1)
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 133, 1))))
	if v35&v34 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 756, 4))) = int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 556, 4))) = int32(6)
	v42 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 616, 4))) = v42
	v44, v44__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v16, int32(592), v44, v44__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 628, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 612, 4))) = v16 + int32(608)
	v52 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 608, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 640, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 624, 4))) = v16 + int32(620)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 620, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 652, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 636, 4))) = v16 + int32(632)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 632, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 648, 4))) = v16 + int32(644)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 644, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 680, 4))) = v42
	v75 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 664, 8))) = v75
	v78 = v16 + int32(656)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 660, 4))) = v78
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 656, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 692, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 676, 4))) = v16 + int32(672)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 672, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 684, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 688, 4))) = v16 + int32(684)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 724, 8))) = v75
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 704, 8))) = v75
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 712, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 716, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 720, 4))) = v16 + int32(716)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 740, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 732, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 736, 4))) = v16 + int32(732)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 752, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 764, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 748, 4))) = v16 + int32(744)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 744, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 776, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 760, 4))) = v16 + int32(756)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 756, 4))) = v52
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 780, 8))) = int64(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 772, 4))) = v16 + int32(768)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 768, 4))) = v52
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 696, 8))) = int64(4)
	v138 = F__ZN19sequence_definition23prepare_sequence_fieldsEP4ListI12Create_fieldEb(m, v19, v78, int32(1))
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v238&int32(64) != 0 {
		goto L26
	} else {
		goto L27
	}
L12:
	;
	return int32(0)
L13:
	;
	if v138 != 0 {
		v755 = v34
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v144 = int32(0)
	base.MemoryFill(m, v16+int32(24), v144, int32(216))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 244, 4))) = int32(11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 240, 4))) = int32(8777238)
	v151, v151__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v16, int32(248), v151, v151__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 264, 1))) = uint8(v144)
	v156 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 268, 8))) = v156
	base.Simd_p_v128_store(m, v16, int32(276), v151, v151__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 292, 1))) = uint8(v144)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 300, 8))) = v156
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 296, 4))) = int32(-1)
	base.Simd_p_v128_store(m, v16, int32(308), v151, v151__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 324, 1))) = uint8(v144)
	base.Simd_p_v128_store(m, v16, int32(328), v151, v151__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 341, 8))) = v156
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 352, 4))) = v144
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 356, 1))) = uint8(v144)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 384, 4))) = v144
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 376, 8))) = v156
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 365, 8))) = v156
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 360, 8))) = v156
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 344, 4))) = v16 + int32(592)
	if v189&int32(64) != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v196 = v16 + int32(796)
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4)))
	if v198 != 0 {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	goto L17
L17:
	;
	v201, v201__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v16, int32(576), v201, v201__h)
	v205 = int32(560)
	base.Simd_p_v128_store(m, v16, v205, v201, v201__h)
	v207 = int32(16784344)
	v215 = int32(0)
	v219 = F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb(m, l1, v207, v207, v16+int32(24), v21, v16+v205, v16+int32(592), v215, v215, v215, v215)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L12
	} else {
		goto L22
	}
L18:
	;
	goto L17
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4, 4))) = v198
	goto L21
L20:
	;
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4))) = v196
	goto L18
L22:
	;
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v221&int32(64) == int32(0) {
		v755 = v219
		goto L1
	} else {
		goto L23
	}
L23:
	;
	v227 = v16 + int32(796)
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 12, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 8, 4)))
	goto L24
L24:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4))) = v236
	goto L25
L25:
	;
	v755 = v219
	goto L1
L26:
	;
	v242 = v16 + int32(796)
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4)))
	if v244 != 0 {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = int32(16768944)
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v252 = int32(0)
	v256 = F__Z20open_and_lock_tablesP3THDRK14DDL_options_stP10TABLE_LISTbjP19Prelocking_strategy(m, l1, v249+int32(3528), v21, v252, v252, v16+int32(24))
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L12
	} else {
		goto L33
	}
L29:
	;
	goto L28
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 4, 4))) = v244
	goto L32
L31:
	;
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4))) = v242
	goto L29
L33:
	;
	v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v258&int32(64) != 0 {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	v736 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))))
	if v736 == int32(1) {
		goto L198
	} else {
		goto L199
	}
L35:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 148, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4)))
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 752, 4)))
	v366 = v364 + int32(168)
	v369 = F___pthread_rwlock_trywrlock(m, v366)
	mBase = m.M
	if v369 != int32(10) {
		goto L71
	} else {
		goto L72
	}
L36:
	;
	v279 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 2))) = uint16(v279)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))) = v279
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = int32(18519724)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 8))) = int64(2199023255552)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = v16 + int32(46)
	goto L45
L37:
	;
	v262 = v16 + int32(796)
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 12, 4)))
	v264 = int32(0)
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 8, 4)))
	goto L40
L38:
	;
	goto L39
L39:
	;
	if v256 == int32(0) {
		goto L35
	} else {
		goto L44
	}
L40:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4))) = v271
	goto L41
L41:
	;
	if v256 == int32(0) {
		goto L35
	} else {
		goto L42
	}
L42:
	;
	if base.B2i32(v263 == v264)&base.B2i32(v264 < v266) != 0 {
		goto L36
	} else {
		goto L43
	}
L43:
	;
	v755 = int32(1)
	goto L1
L44:
	;
	v755 = int32(1)
	goto L1
L45:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 4)))
	v294 = F__ZN6String6appendEPKcm(m, v16+int32(24), v292, v293)
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v342 = int32(m.ExcTag)
	v343 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))))
	if v346 == int32(1) {
		goto L62
	} else {
		goto L63
	}
L48:
	;
	v296 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 592, 1))) = uint8(v296)
	v303 = F__ZN6String6appendEPKcm(m, v16+int32(24), v16+int32(592), int32(1))
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 4)))
	v309 = F__ZN6String6appendEPKcm(m, v16+int32(24), v307, v308)
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L47
	} else {
		goto L50
	}
L50:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 12, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 364, 4)))
	v316 = F__ZN13Binary_string10c_ptr_safeEv(m, v16+int32(28))
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L47
	} else {
		goto L51
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v316
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(0), int32(4091), v313, v16+int32(16))
	mBase = m.M
	v324 = m.ExcPending
	if v324 != 0 {
		goto L47
	} else {
		goto L52
	}
L52:
	;
	v325 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10064, 8))) = v325
	v330 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10256, 8)))
	goto L55
L53:
	;
	goto L34
L55:
	;
	goto L56
L56:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10256, 8))) = v330 + v325
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
	if v338 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	goto L53
L58:
	;
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 564, 1))))
	if v339 != 0 {
		goto L57
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	F__ZN16Diagnostics_area13set_ok_statusEyyPKc(m, v337, v325, v325, int32(0))
	mBase = m.M
	goto L57
L61:
	;
	goto L60
L62:
	;
	v349 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v349)
	goto L65
L63:
	;
	goto L64
L64:
	;
	{
		m.ExcTag = uint32(v342)
		m.ExcVals[0] = uint64(v343)
		m.ExcPending = 1
	}
	goto L12
L65:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	F_my_free(m, v351)
	mBase = m.M
	v353 = m.ExcPending
	if v353 != 0 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	goto L64
L67:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L12
	} else {
		goto L69
	}
L68:
	;
	goto L66
L69:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L70:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 4, 4)))
	v436 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 1248, 1))) = uint8(v436)
	v438 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = v438
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 132, 4)))
	if v440&int32(8) == int32(0) {
		goto L95
	} else {
		goto L96
	}
L71:
	;
	goto L70
L72:
	;
	v374 = int32(-100)
	goto L73
L73:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4)))
	if v376 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	v389 = F___pthread_rwlock_trywrlock(m, v366)
	mBase = m.M
	if v389 != int32(10) {
		goto L71
	} else {
		goto L81
	}
L75:
	;
	goto L74
L76:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 4, 4)))
	if v379 != 0 {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v380 = base.AtomicFence(m)
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4)))
	if v381 == int32(0) {
		goto L75
	} else {
		goto L78
	}
L78:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 4, 4)))
	if v384 != 0 {
		goto L75
	} else {
		goto L79
	}
L79:
	;
	v385 = base.AtomicFence(m)
	v387 = v374 + int32(2)
	if v387 != 0 {
		v374 = v387
		goto L73
	} else {
		goto L80
	}
L80:
	;
	goto L75
L81:
	;
	goto L82
L82:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4)))
	if v395 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	goto L71
L84:
	;
	v429 = F___pthread_rwlock_trywrlock(m, v366)
	mBase = m.M
	if v429 == int32(10) {
		goto L82
	} else {
		goto L94
	}
L85:
	;
	goto L86
L86:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 4, 4)))
	v405 = base.AtomicRmwCmpxchg32(m, v366, int32(4), v401, v401+int32(1))
	if v401 != v405 {
		goto L86
	} else {
		goto L88
	}
L87:
	;
	v408 = v395 | int32(-2147483648)
	v410 = base.AtomicRmwCmpxchg32(m, v366, int32(0), v395, v408)
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 8, 4)))
	v412 = F___timedwait(m, v366, v408)
	mBase = m.M
	goto L89
L88:
	;
	goto L87
L89:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 4, 4)))
	v420 = base.AtomicRmwCmpxchg32(m, v366, int32(4), v416, v416-int32(1))
	if v416 != v420 {
		goto L89
	} else {
		goto L91
	}
L90:
	;
	if v412 == int32(0) {
		goto L84
	} else {
		goto L92
	}
L91:
	;
	goto L90
L92:
	;
	if v412 != int32(27) {
		goto L71
	} else {
		goto L93
	}
L93:
	;
	goto L84
L94:
	;
	goto L83
L95:
	;
	v445 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 80, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 80, 8))) = v445
	goto L97
L96:
	;
	goto L97
L97:
	;
	if v440&int32(1) == int32(0) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v451 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 8, 8)))
	v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 140, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 1))) = uint8(v452)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 8))) = v451
	goto L100
L99:
	;
	goto L100
L100:
	;
	if v440&int32(2) == int32(0) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v460 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 16, 8)))
	v461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 140, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 1))) = uint8(v461)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 8))) = v460
	goto L103
L102:
	;
	goto L103
L103:
	;
	if v440&int32(4) == int32(0) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v469 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 24, 8)))
	v470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 140, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 72, 1))) = uint8(v470)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 8))) = v469
	goto L106
L105:
	;
	goto L106
L106:
	;
	if v440&int32(16) == int32(0) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v478 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 88, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 88, 8))) = v478
	goto L109
L108:
	;
	goto L109
L109:
	;
	if v440&int32(32) == int32(0) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v484 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 128, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 128, 1))) = uint8(v484)
	goto L112
L111:
	;
	goto L112
L112:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 136, 4))) = v486
	v488 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 140, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 140, 1))) = uint8(v488)
	if v440&int32(64) != 0 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	if v440&int32(128) == int32(0) {
		goto L116
	} else {
		goto L117
	}
L114:
	;
	goto L115
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 132, 4))) = int32(-1)
	v507 = int32(1)
	v510 = F__ZN19sequence_definition16check_and_adjustEP3THDbb(m, v19, l1, int32(0), v507)
	mBase = m.M
	v511 = m.ExcPending
	if v511 != 0 {
		goto L12
	} else {
		goto L121
	}
L116:
	;
	v496 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 72, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 120, 1))) = uint8(v496)
	v498 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 112, 8))) = v498
	goto L118
L117:
	;
	goto L118
L118:
	;
	v502 = F__ZN19sequence_definition14truncate_valueERK15Longlong_hybrid(m, v19, v19+int32(112))
	mBase = m.M
	v503 = m.ExcPending
	if v503 != 0 {
		goto L12
	} else {
		goto L119
	}
L119:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = v502
	goto L115
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 132, 4))) = v20
	v755 = v729
	goto L1
L121:
	;
	if v510 != 0 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4)))
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v513
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v512
	F_my_error(m, int32(4085), int32(0), v16)
	mBase = m.M
	v519 = m.ExcPending
	if v519 != 0 {
		goto L12
	} else {
		goto L125
	}
L123:
	;
	goto L124
L124:
	;
	v556 = F__ZN19sequence_definition5writeEP5TABLEb(m, v19, v362, int32(1))
	mBase = m.M
	v557 = m.ExcPending
	if v557 != 0 {
		goto L12
	} else {
		goto L140
	}
L125:
	;
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 4, 4)))
	v521 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 1248, 1))) = uint8(v521)
	goto L127
L126:
	;
	v729 = v507
	goto L120
L127:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 4, 4)))
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4)))
	v534 = int32(1)
	v538 = v533 & int32(2147483647)
	if v538 != v534 {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	if v545 != 0 {
		goto L136
	} else {
		goto L137
	}
L129:
	;
	v541 = v533 - v534
	goto L131
L130:
	;
	v541 = int32(0)
	goto L131
L131:
	;
	if v538 != int32(2147483647) {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v545 = v541
	goto L134
L133:
	;
	v545 = int32(0)
	goto L134
L134:
	;
	v547 = base.AtomicRmwCmpxchg32(m, v366, int32(0), v533, v545)
	if v547 != v533 {
		goto L127
	} else {
		goto L135
	}
L135:
	;
	goto L128
L136:
	;
	goto L126
L137:
	;
	v549 = int32(0)
	if base.B2i32(v532 == v549)&base.B2i32(v549 <= v533) != 0 {
		goto L136
	} else {
		goto L138
	}
L138:
	;
	F___wasilibc_futex_wake_wasix(m, v366, v538)
	mBase = m.M
	goto L136
L139:
	;
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 4, 4)))
	v633 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 1248, 1))) = uint8(v633)
	goto L163
L140:
	;
	if v556 == int32(0) {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	base.MemoryCopy(m, v364, v19, int32(160))
	v562 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 152, 8))) = v562
	v564 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 80, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 144, 8))) = v564
	if v564 == int64(0) {
		goto L144
	} else {
		goto L145
	}
L142:
	;
	goto L143
L143:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 4, 4)))
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 0, 4)))
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 40, 4)))
	m.T0[v624].(func(*base.Module, int32, int32, int32))(m, v621, v556, int32(0))
	mBase = m.M
	v626 = m.ExcPending
	if v626 != 0 {
		goto L12
	} else {
		goto L161
	}
L144:
	;
	v569 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27400996, 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 144, 8))) = v569
	if v569 != int64(1) {
		goto L147
	} else {
		goto L148
	}
L145:
	;
	goto L146
L146:
	;
	v619 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 160, 1))) = uint8(v619)
	goto L139
L147:
	;
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401000, 0, 4)))
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400996, 0, 4)))
	v577 = base.I32_rem_u_s(v574, v576)
	v579 = base.I64_extend_i32_u(v577)
	goto L149
L148:
	;
	v579 = int64(0)
	goto L149
L149:
	;
	v580 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 140, 1))))
	if v580 == int32(0) {
		goto L152
	} else {
		goto L153
	}
L150:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 152, 8))) = v613
	goto L146
L151:
	;
	v613 = v607 + int64(1)
	goto L150
L152:
	;
	v584 = base.I64_rem_s(v562, v569)
	v590 = base.I64_rem_s(v569+v579-(v584+v584>>(uint(int64(63))%64)&v569), v569)
	v591 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 16, 8)))
	if v591 < v562 {
		v607 = v591
		goto L151
	} else {
		goto L155
	}
L153:
	;
	goto L154
L154:
	;
	v598 = base.I64_rem_u_s(v562, v569)
	v600 = base.I64_rem_s(v569+v579-v598, v569)
	v601 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 16, 8)))
	if base.Ui64(v601) < base.Ui64(v562) {
		v607 = v601
		goto L151
	} else {
		goto L158
	}
L155:
	;
	v593 = v562 + v590
	if v591 < v593 {
		v607 = v591
		goto L151
	} else {
		goto L156
	}
L156:
	;
	if v591-v590 < v562 {
		v607 = v591
		goto L151
	} else {
		goto L157
	}
L157:
	;
	v613 = v593
	goto L150
L158:
	;
	v603 = v562 + v600
	if base.Ui64(v601) < base.Ui64(v603) {
		v607 = v601
		goto L151
	} else {
		goto L159
	}
L159:
	;
	if base.Ui64(v562) <= base.Ui64(v601-v600) {
		v613 = v603
		goto L150
	} else {
		goto L160
	}
L160:
	;
	v607 = v601
	goto L151
L161:
	;
	goto L139
L162:
	;
	v667 = int32(1)
	v668 = F__Z17trans_commit_stmtP3THD(m, l1)
	mBase = m.M
	v669 = m.ExcPending
	if v669 != 0 {
		goto L12
	} else {
		goto L175
	}
L163:
	;
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 4, 4)))
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4)))
	v646 = int32(1)
	v650 = v645 & int32(2147483647)
	if v650 != v646 {
		goto L165
	} else {
		goto L166
	}
L164:
	;
	if v657 != 0 {
		goto L172
	} else {
		goto L173
	}
L165:
	;
	v653 = v645 - v646
	goto L167
L166:
	;
	v653 = int32(0)
	goto L167
L167:
	;
	if v650 != int32(2147483647) {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	v657 = v653
	goto L170
L169:
	;
	v657 = int32(0)
	goto L170
L170:
	;
	v659 = base.AtomicRmwCmpxchg32(m, v366, int32(0), v645, v657)
	if v659 != v645 {
		goto L163
	} else {
		goto L171
	}
L171:
	;
	goto L164
L172:
	;
	goto L162
L173:
	;
	v661 = int32(0)
	if base.B2i32(v644 == v661)&base.B2i32(v661 <= v645) != 0 {
		goto L172
	} else {
		goto L174
	}
L174:
	;
	F___wasilibc_futex_wake_wasix(m, v366, v650)
	mBase = m.M
	goto L172
L175:
	;
	v670 = F__Z21trans_commit_implicitP3THD(m, l1)
	mBase = m.M
	v671 = m.ExcPending
	if v671 != 0 {
		goto L12
	} else {
		goto L176
	}
L176:
	;
	if v556 != 0 {
		v729 = v667
		goto L120
	} else {
		goto L177
	}
L177:
	;
	if v668 != 0 {
		v729 = v667
		goto L120
	} else {
		goto L178
	}
L178:
	;
	if v670 != 0 {
		v729 = v667
		goto L120
	} else {
		goto L179
	}
L179:
	;
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	v676 = F__Z13write_bin_logP3THDbPKcmb(m, l1, int32(1), v673, v674, int32(0))
	mBase = m.M
	v677 = m.ExcPending
	if v677 != 0 {
		goto L12
	} else {
		goto L180
	}
L180:
	;
	if v676 != 0 {
		v729 = v667
		goto L120
	} else {
		goto L181
	}
L181:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10064, 8))) = int64(0)
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
	if v681 != 0 {
		goto L182
	} else {
		goto L183
	}
L182:
	;
	v683 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 564, 1))))
	if v683 != 0 {
		v729 = int32(0)
		goto L120
	} else {
		goto L185
	}
L183:
	;
	goto L184
L184:
	;
	v686 = int64(0)
	v690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 556, 4)))
	switch v690 - int32(3) {
	case 0:
		goto L190
	default:
		goto L189
	case 2, 3:
		goto L187
	}
L185:
	;
	goto L184
L186:
	;
	v729 = int32(0)
	goto L120
L187:
	;
	goto L186
L188:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 544, 8))) = v686
	goto L196
L189:
	;
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 688, 4)))
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v701)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 552, 4))) = v702
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 536, 8))) = v686
	v707 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 564, 1))))
	if v707 != 0 {
		goto L191
	} else {
		goto L192
	}
L190:
	;
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 688, 4)))
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 60, 4)))
	v695 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 536, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 536, 8))) = v695 + v686
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 552, 4))) = v694 + v698
	goto L188
L191:
	;
	v708 = int32(3)
	goto L193
L192:
	;
	v708 = int32(1)
	goto L193
L193:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 556, 4))) = v708
	if v707 == int32(0) {
		goto L188
	} else {
		goto L194
	}
L194:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 560, 4))) = int32(3)
	goto L188
L196:
	;
	goto L197
L197:
	;
	v720 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680+int32(18))), 0, 1))) = uint8(v720)
	goto L187
L198:
	;
	v739 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v739)
	goto L201
L199:
	;
	goto L200
L200:
	;
	v755 = int32(0)
	goto L1
L201:
	;
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	F_my_free(m, v741)
	mBase = m.M
	v743 = m.ExcPending
	if v743 != 0 {
		goto L203
	} else {
		goto L204
	}
L202:
	;
	goto L200
L203:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v749 = m.ExcPending
	if v749 != 0 {
		goto L12
	} else {
		goto L205
	}
L204:
	;
	goto L202
L205:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN22Sql_cmd_truncate_table16handler_truncateEP3THDP10TABLE_LISTb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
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
	var v76 int32
	_ = v76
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
	var v97 int32
	_ = v97
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int64
	_ = v114
	var v116 int64
	_ = v116
	var v119 int32
	_ = v119
	var v120 int64
	_ = v120
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int64
	_ = v133
	var v135 int64
	_ = v135
	var v138 int32
	_ = v138
	var v139 int64
	_ = v139
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int64
	_ = v152
	var v154 int64
	_ = v154
	var v157 int32
	_ = v157
	var v158 int64
	_ = v158
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int64
	_ = v171
	var v173 int64
	_ = v173
	var v176 int32
	_ = v176
	var v177 int64
	_ = v177
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v198 int32
	_ = v198
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v347 int32
	_ = v347
	var v348 int64
	_ = v348
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v364 int32
	_ = v364
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v407, v407__h uint64
	_, _ = v407, v407__h
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v433, v433__h uint64
	_, _ = v433, v433__h
	var v436 int64
	_ = v436
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v454 int32
	_ = v454
	var v455 int64
	_ = v455
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v482 int32
	_ = v482
	var v487 int32
	_ = v487
	var v511 int32
	_ = v511
	v19 = m.G0
	v21 = v19 - int32(224)
	m.G0 = v21
	if l2 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v21 + int32(224)
	return v511
L2:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1907, 1))))
	if v58&int32(4) != 0 {
		goto L13
	} else {
		goto L14
	}
L3:
	;
	v25 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 772, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 624, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 48, 4))) = int32(16768944)
	v31 = int32(2)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v39 = F__Z20open_and_lock_tablesP3THDRK14DDL_options_stP10TABLE_LISTbjP19Prelocking_strategy(m, l0, v32+int32(3528), l1, v25, v31, v21+int32(48))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 48, 4))) = int32(16768944)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v48 = int32(0)
	v52 = F__Z20open_and_lock_tablesP3THDRK14DDL_options_stP10TABLE_LISTbjP19Prelocking_strategy(m, l0, v45+int32(3528), l1, v48, v48, v21+int32(48))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L6
	} else {
		goto L9
	}
L6:
	;
	return int32(0)
L7:
	;
	if v39 != 0 {
		v511 = v31
		goto L1
	} else {
		goto L8
	}
L8:
	;
	goto L2
L9:
	;
	if v52 == int32(0) {
		goto L2
	} else {
		goto L10
	}
L10:
	;
	v511 = int32(2)
	goto L1
L11:
	;
	v511 = int32(2)
	goto L1
L12:
	;
	v469 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 1))))
	if v469 == int32(1) {
		goto L86
	} else {
		goto L87
	}
L13:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 4, 4)))
	if l2 != 0 {
		v401 = v385
		goto L58
	} else {
		goto L59
	}
L14:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4))) = v21 + int32(12)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 428, 4)))
	v72 = m.T0[v71].(func(*base.Module, int32) int32)(m, v69)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L6
	} else {
		goto L15
	}
L15:
	;
	if v72 == int32(0) {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 424, 4)))
	v81 = m.T0[v80].(func(*base.Module, int32, int32, int32) int32)(m, v76, l0, v21+int32(12))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L6
	} else {
		goto L17
	}
L17:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 556, 4)))
	if v84 == int32(5) {
		goto L11
	} else {
		goto L18
	}
L18:
	;
	v97 = v21 + int32(12)
	goto L19
L19:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
	if v108 == int32(0) {
		goto L13
	} else {
		goto L21
	}
L20:
	;
	v191 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 40, 4))) = v191
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 2))) = uint16(v191)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 8))) = int64(687194767360)
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 4))) = v198
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4))) = v21 + int32(48)
	goto L31
L21:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 344, 8)))
	v116 = int64(32)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 12, 4)))
	v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 8)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 108, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 4)))
	v128 = m.T0[v127].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v112, base.I32_wrap_i64(v114), base.I32_wrap_i64(int64(base.Ui64(v114)>>(uint(v116)%64))), base.I32_wrap_i64(v120), base.I32_wrap_i64(int64(base.Ui64(v120)>>(uint(v116)%64))), int32(0))
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L6
	} else {
		goto L23
	}
L22:
	;
	goto L20
L23:
	;
	if v128 != 0 {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 352, 8)))
	v135 = int64(32)
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 16, 4)))
	v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 8)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 108, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 4, 4)))
	v147 = m.T0[v146].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v131, base.I32_wrap_i64(v133), base.I32_wrap_i64(int64(base.Ui64(v133)>>(uint(v135)%64))), base.I32_wrap_i64(v139), base.I32_wrap_i64(int64(base.Ui64(v139)>>(uint(v135)%64))), int32(0))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L6
	} else {
		goto L25
	}
L25:
	;
	if v147 != 0 {
		goto L22
	} else {
		goto L26
	}
L26:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 344, 8)))
	v154 = int64(32)
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 4)))
	v158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 8)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 108, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 4)))
	v166 = m.T0[v165].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v150, base.I32_wrap_i64(v152), base.I32_wrap_i64(int64(base.Ui64(v152)>>(uint(v154)%64))), base.I32_wrap_i64(v158), base.I32_wrap_i64(int64(base.Ui64(v158)>>(uint(v154)%64))), int32(0))
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L6
	} else {
		goto L27
	}
L27:
	;
	if v166 != 0 {
		goto L22
	} else {
		goto L28
	}
L28:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 352, 8)))
	v173 = int64(32)
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 8, 4)))
	v177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 8)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 108, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 4, 4)))
	v185 = m.T0[v184].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v169, base.I32_wrap_i64(v171), base.I32_wrap_i64(int64(base.Ui64(v171)>>(uint(v173)%64))), base.I32_wrap_i64(v177), base.I32_wrap_i64(int64(base.Ui64(v177)>>(uint(v173)%64))), int32(0))
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L6
	} else {
		goto L29
	}
L29:
	;
	if v185 == int32(0) {
		v97 = v107
		goto L19
	} else {
		goto L30
	}
L30:
	;
	goto L22
L31:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+int32(4))), 0, 4)))
	v210 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, v21+int32(24), v206, v209)
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v347 = int32(m.ExcTag)
	v348 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 1))))
	if v351 == int32(1) {
		goto L50
	} else {
		goto L51
	}
L34:
	;
	v212 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 223, 1))) = uint8(v212)
	v219 = F__ZN6String6appendEPKcm(m, v21+int32(24), v21+int32(223), int32(1))
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 8, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223+int32(4))), 0, 4)))
	v228 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, v21+int32(24), v224, v227)
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L33
	} else {
		goto L36
	}
L36:
	;
	v234 = F__ZN6String6appendEPKcm(m, v21+int32(24), int32(8925281), int32(13))
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L33
	} else {
		goto L37
	}
L37:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238+int32(4))), 0, 4)))
	v243 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, v21+int32(24), v239, v242)
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L33
	} else {
		goto L38
	}
L38:
	;
	v249 = F__ZN6String6appendEPKcm(m, v21+int32(24), int32(8896013), int32(14))
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L33
	} else {
		goto L39
	}
L39:
	;
	v255 = F__ZL21fk_info_append_fieldsP3THDP6StringP4ListI25st_mysql_const_lex_stringE(m, l0, v21+int32(24), v108+int32(32))
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L33
	} else {
		goto L40
	}
L40:
	;
	v261 = F__ZN6String6appendEPKcm(m, v21+int32(24), int32(8925559), int32(13))
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L33
	} else {
		goto L41
	}
L41:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 12, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(4))), 0, 4)))
	v270 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, v21+int32(24), v266, v269)
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L33
	} else {
		goto L42
	}
L42:
	;
	v272 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 223, 1))) = uint8(v272)
	v279 = F__ZN6String6appendEPKcm(m, v21+int32(24), v21+int32(223), int32(1))
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L33
	} else {
		goto L43
	}
L43:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 16, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283+int32(4))), 0, 4)))
	v288 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, v21+int32(24), v284, v287)
	mBase = m.M
	v289 = m.ExcPending
	if v289 != 0 {
		goto L33
	} else {
		goto L44
	}
L44:
	;
	v294 = F__ZN6String6appendEPKcm(m, v21+int32(24), int32(8896116), int32(2))
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L33
	} else {
		goto L45
	}
L45:
	;
	v300 = F__ZL21fk_info_append_fieldsP3THDP6StringP4ListI25st_mysql_const_lex_stringE(m, l0, v21+int32(24), v108+int32(44))
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L33
	} else {
		goto L46
	}
L46:
	;
	v302 = int32(41)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 223, 1))) = uint8(v302)
	v309 = F__ZN6String6appendEPKcm(m, v21+int32(24), v21+int32(223), int32(1))
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L33
	} else {
		goto L47
	}
L47:
	;
	if (v210|v219|v228|v234|v243|v249|v255|v261|v270|v279|v288|v294|v300|v309)&int32(1) != 0 {
		v468 = int32(0)
		goto L12
	} else {
		goto L48
	}
L48:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 4)))
	v330 = F_strmake_root(m, v327, v328, v329)
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L33
	} else {
		goto L49
	}
L49:
	;
	v468 = v330
	goto L12
L50:
	;
	v354 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 1))) = uint8(v354)
	goto L53
L51:
	;
	goto L52
L52:
	;
	{
		m.ExcTag = uint32(v347)
		m.ExcVals[0] = uint64(v348)
		m.ExcPending = 1
	}
	goto L6
L53:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4)))
	F_my_free(m, v356)
	mBase = m.M
	v358 = m.ExcPending
	if v358 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	goto L52
L55:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v364 = m.ExcPending
	if v364 != 0 {
		goto L6
	} else {
		goto L57
	}
L56:
	;
	goto L54
L57:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L58:
	;
	v402 = F__ZN7handler11ha_truncateEv(m, v401)
	mBase = m.M
	v403 = m.ExcPending
	if v403 != 0 {
		goto L6
	} else {
		goto L66
	}
L59:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 112, 4)))
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 8, 4)))
	if v387&int32(524288) == int32(0) {
		v401 = v385
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v393 = F__Z24wait_while_table_is_usedP3THDP5TABLE17ha_extra_function(m, l0, v384, int32(21))
	mBase = m.M
	v394 = m.ExcPending
	if v394 != 0 {
		goto L6
	} else {
		goto L61
	}
L61:
	;
	if v393 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v511 = int32(2)
	goto L1
L63:
	;
	goto L64
L64:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4)))
	F__Z25close_all_tables_for_nameP3THDP11TABLE_SHARE17ha_extra_functionP5TABLE(m, l0, v396, int32(2), v384)
	mBase = m.M
	v399 = m.ExcPending
	if v399 != 0 {
		goto L6
	} else {
		goto L65
	}
L65:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 4, 4)))
	v401 = v400
	goto L58
L66:
	;
	if l2 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	if v402 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L68:
	;
	if v402 != 0 {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v404 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 4))) = v404
	v407, v407__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v21, int32(104), v407, v407__h)
	base.Simd_p_v128_store(m, v21, int32(88), v407, v407__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 52, 4))) = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 48, 4))) = int32(8774296)
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 4, 4)))
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 4)))
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 816, 4)))
	v420 = m.T0[v419].(func(*base.Module, int32) int32)(m, v417)
	mBase = m.M
	v421 = m.ExcPending
	if v421 != 0 {
		goto L6
	} else {
		goto L70
	}
L70:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 1))) = uint8(v420)
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 4, 4)))
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 0, 4)))
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 444, 4)))
	v426 = m.T0[v425].(func(*base.Module, int32) int32)(m, v423)
	mBase = m.M
	v427 = m.ExcPending
	if v427 != 0 {
		goto L6
	} else {
		goto L71
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 80, 4))) = v426
	v429 = F_strlen(m, v426)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 84, 4))) = v429
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4)))
	base.Simd_p_fx173(m, v431, v21)
	v436 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 236, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 56, 8))) = v436
	F__Z14backup_log_ddlPK15backup_log_info(m, v21+int32(48))
	mBase = m.M
	v441 = m.ExcPending
	if v441 != 0 {
		goto L6
	} else {
		goto L72
	}
L72:
	;
	v511 = v404
	goto L1
L73:
	;
	v511 = int32(0)
	goto L1
L74:
	;
	goto L75
L75:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 4, 4)))
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 4)))
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 40, 4)))
	m.T0[v448].(func(*base.Module, int32, int32, int32))(m, v445, v402, int32(0))
	mBase = m.M
	v450 = m.ExcPending
	if v450 != 0 {
		goto L6
	} else {
		goto L76
	}
L76:
	;
	if v402 == int32(131) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v511 = int32(2)
	goto L1
L78:
	;
	goto L79
L79:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 4, 4)))
	v455 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 16, 8)))
	if v455&int64(281474976710657) != int64(0) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v511 = int32(1)
	goto L1
L81:
	;
	goto L82
L82:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 112, 4)))
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 8, 4)))
	if v464&int32(65536) != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v467 = int32(1)
	goto L85
L84:
	;
	v467 = int32(2)
	goto L85
L85:
	;
	v511 = v467
	goto L1
L86:
	;
	v472 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 1))) = uint8(v472)
	goto L89
L87:
	;
	goto L88
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v468
	F_my_error(m, int32(1701), int32(0), v21)
	mBase = m.M
	v487 = m.ExcPending
	if v487 != 0 {
		goto L6
	} else {
		goto L94
	}
L89:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4)))
	F_my_free(m, v474)
	mBase = m.M
	v476 = m.ExcPending
	if v476 != 0 {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	goto L88
L91:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v482 = m.ExcPending
	if v482 != 0 {
		goto L6
	} else {
		goto L93
	}
L92:
	;
	goto L90
L93:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L94:
	;
	goto L11
}
func F__ZN22String_copier_for_item14copy_with_warnEPK15charset_info_stP6StringS2_PKcjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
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
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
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
	var v62 int32
	_ = v62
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
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	v11 = m.G0
	v13 = v11 - int32(560)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4)))
	v16 = v15 * l5
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if v17 != 0 {
		v20 = base.B2i32(base.Ui32(v16) <= base.Ui32(v17))
	} else {
		v20 = int32(0)
	}
	if v20 == int32(0) {
		v25 = F__ZN13Binary_string10real_allocEm(m, l2+int32(4), v16)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			if v25 != 0 {
				v173 = int32(1)
				m.G0 = v13 + int32(560)
				return v173
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
				v31 = v30
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v33 = F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m, l0, l1, v32, v31, l3, l4, l5, l6)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v33
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v37 != 0 {
						v38 = int32(0)
						v40 = v13 + int32(36)
						base.MemoryFill(m, v40, v38, int32(512))
						v44 = int32(18519724)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 556, 4))) = v44
						v47 = l4 + l5 - v37
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 552, 4))) = v47
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 548, 4))) = v37
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = int32(16058220)
						if l3 == v44 {
							v54 = l1
						} else {
							v54 = l3
						}
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 4)))
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 2516, 4)))
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 1200, 4)))
						v62 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v40, int32(512), v37, v47, int32(18519724))
						mBase = m.M
						v63 = m.ExcPending
						if v63 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v40
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v55
							F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v56, int32(1), int32(1300), v59, v13+int32(16))
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
								return int32(0)
							} else {
								v173 = v38
								m.G0 = v13 + int32(560)
								return v173
							}
						}
					} else {
						v72 = int32(0)
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if v73 == v72 {
							v173 = v72
							m.G0 = v13 + int32(560)
							return v173
						} else {
							v77 = v13 + int32(32)
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 104, 4)))
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 88, 4)))
							v81 = m.T0[v80].(func(*base.Module, int32, int32, int32) int32)(m, l3, v73, l4+l5)
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
								return int32(0)
							} else {
								if v81 == int32(0) {
									v150 = v77
								} else {
									if v81&int32(1) != 0 {
										v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
										v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v88)>>(uint(int32(4))%32)))), 9690384, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))) = uint8(v91)
										v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
										v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93&int32(15)+int32(9690384))), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1, 1))) = uint8(v98)
										v104 = v13 + int32(34)
										v105 = v73 + int32(1)
									} else {
										v104 = v77
										v105 = v73
									}
									if v81 == int32(1) {
										v150 = v104
									} else {
										v109 = v104
										v112 = v105
										for {
											v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))))
											v114 = int32(4)
											v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v113)>>(uint(v114)%32)))), 9690384, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))) = uint8(v116)
											v118 = int32(1)
											v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))))
											v121 = int32(15)
											v123 = int32(9690384)
											v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120&v121+v123)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+v118)), 0, 1))) = uint8(v125)
											v127 = int32(2)
											v130 = v112 + v118
											v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))))
											v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v131)>>(uint(v114)%32)))), 9690384, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+v127)), 0, 1))) = uint8(v134)
											v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))))
											v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138&v121+v123)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(3))), 0, 1))) = uint8(v143)
											v146 = v109 + v114
											v148 = v112 + v127
											if v148 != v73+v81 {
												v109 = v146
												v112 = v148
												continue
											} else {
												break
											}
											break
										}
										v150 = v146
									}
								}
								v154 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))) = uint8(v154)
								v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 2516, 4)))
								v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
								v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 3908, 4)))
								v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
								v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v161
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v160
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v13 + int32(32)
								F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v156, int32(1), int32(1977), v159, v13)
								mBase = m.M
								v170 = m.ExcPending
								if v170 != 0 {
									return int32(0)
								} else {
									v173 = v72
									m.G0 = v13 + int32(560)
									return v173
								}
							}
						}
					}
				}
			}
		}
	} else {
		v31 = v17
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		v33 = F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m, l0, l1, v32, v31, l3, l4, l5, l6)
		mBase = m.M
		v34 = m.ExcPending
		if v34 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v33
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v37 != 0 {
				v38 = int32(0)
				v40 = v13 + int32(36)
				base.MemoryFill(m, v40, v38, int32(512))
				v44 = int32(18519724)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 556, 4))) = v44
				v47 = l4 + l5 - v37
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 552, 4))) = v47
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 548, 4))) = v37
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = int32(16058220)
				if l3 == v44 {
					v54 = l1
				} else {
					v54 = l3
				}
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 4)))
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 2516, 4)))
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 1200, 4)))
				v62 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v40, int32(512), v37, v47, int32(18519724))
				mBase = m.M
				v63 = m.ExcPending
				if v63 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v40
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v55
					F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v56, int32(1), int32(1300), v59, v13+int32(16))
					mBase = m.M
					v71 = m.ExcPending
					if v71 != 0 {
						return int32(0)
					} else {
						v173 = v38
						m.G0 = v13 + int32(560)
						return v173
					}
				}
			} else {
				v72 = int32(0)
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v73 == v72 {
					v173 = v72
					m.G0 = v13 + int32(560)
					return v173
				} else {
					v77 = v13 + int32(32)
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 104, 4)))
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 88, 4)))
					v81 = m.T0[v80].(func(*base.Module, int32, int32, int32) int32)(m, l3, v73, l4+l5)
					mBase = m.M
					v82 = m.ExcPending
					if v82 != 0 {
						return int32(0)
					} else {
						if v81 == int32(0) {
							v150 = v77
						} else {
							if v81&int32(1) != 0 {
								v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
								v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v88)>>(uint(int32(4))%32)))), 9690384, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))) = uint8(v91)
								v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
								v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93&int32(15)+int32(9690384))), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1, 1))) = uint8(v98)
								v104 = v13 + int32(34)
								v105 = v73 + int32(1)
							} else {
								v104 = v77
								v105 = v73
							}
							if v81 == int32(1) {
								v150 = v104
							} else {
								v109 = v104
								v112 = v105
								for {
									v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))))
									v114 = int32(4)
									v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v113)>>(uint(v114)%32)))), 9690384, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))) = uint8(v116)
									v118 = int32(1)
									v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))))
									v121 = int32(15)
									v123 = int32(9690384)
									v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120&v121+v123)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+v118)), 0, 1))) = uint8(v125)
									v127 = int32(2)
									v130 = v112 + v118
									v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))))
									v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v131)>>(uint(v114)%32)))), 9690384, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+v127)), 0, 1))) = uint8(v134)
									v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))))
									v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138&v121+v123)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(3))), 0, 1))) = uint8(v143)
									v146 = v109 + v114
									v148 = v112 + v127
									if v148 != v73+v81 {
										v109 = v146
										v112 = v148
										continue
									} else {
										break
									}
									break
								}
								v150 = v146
							}
						}
						v154 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))) = uint8(v154)
						v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 2516, 4)))
						v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
						v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 3908, 4)))
						v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
						v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v161
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v160
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v13 + int32(32)
						F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v156, int32(1), int32(1977), v159, v13)
						mBase = m.M
						v170 = m.ExcPending
						if v170 != 0 {
							return int32(0)
						} else {
							v173 = v72
							m.G0 = v13 + int32(560)
							return v173
						}
					}
				}
			}
		}
	}
}
func F__ZN23Frame_positional_cursor8next_rowEv(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	F__ZN23Frame_positional_cursor21save_positional_valueEv(m, l0)
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		return
	}
}
func F__ZN23Mrr_simple_index_reader8get_nextEPPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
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
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	goto L1
L1:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 365, 1))))
	if v12 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	return v81
L3:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 324, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v83
	if v81 != 0 {
		goto L35
	} else {
		goto L36
	}
L4:
	;
	v38 = v34
	goto L18
L5:
	;
	v34 = int32(1)
	goto L4
L6:
	;
	v34 = int32(0)
	goto L4
L7:
	;
	v15 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 365, 1))) = uint8(v15)
	goto L6
L8:
	;
	goto L9
L9:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 328, 4)))
	if v17 != int32(48) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 256, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, v11)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	v28 = F__ZN7handler27ha_was_semi_consistent_readEv(m, v11)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L13
	} else {
		goto L16
	}
L13:
	;
	return int32(0)
L14:
	;
	if v22 == int32(137) {
		goto L6
	} else {
		goto L15
	}
L15:
	;
	v81 = v22
	goto L3
L16:
	;
	if v28 != 0 {
		goto L5
	} else {
		goto L17
	}
L17:
	;
	goto L6
L18:
	;
	if v38 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v38 = int32(1)
	goto L18
L21:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 260, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 272, 4)))
	v46 = m.T0[v45].(func(*base.Module, int32, int32) int32)(m, v42, v11+int32(292))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L13
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 300, 4)))
	if v57 != 0 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	if v46 == int32(0) {
		goto L20
	} else {
		goto L25
	}
L25:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 324, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v50
	return int32(137)
L26:
	;
	v58 = v11 + int32(292)
	goto L28
L27:
	;
	v58 = int32(0)
	goto L28
L28:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 316, 4)))
	if v62 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v63 = v11 + int32(308)
	goto L31
L30:
	;
	v63 = int32(0)
	goto L31
L31:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 328, 4)))
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 364, 1))))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 252, 4)))
	v72 = m.T0[v71].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v11, v58, v63, int32(base.Ui32(v64&int32(32))>>(uint(int32(5))%32)), v69)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L13
	} else {
		goto L32
	}
L32:
	;
	if v72 != int32(137) {
		v81 = v72
		goto L3
	} else {
		goto L33
	}
L33:
	;
	v38 = int32(0)
	goto L18
L34:
	;
	goto L2
L35:
	;
	if v81 == int32(120) {
		goto L34
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 280, 4)))
	if v95 == int32(0) {
		goto L34
	} else {
		goto L40
	}
L38:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 40, 4)))
	m.T0[v90].(func(*base.Module, int32, int32, int32))(m, v87, v81, int32(0))
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L13
	} else {
		goto L39
	}
L39:
	;
	return v81
L40:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 260, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 324, 4)))
	v100 = m.T0[v95].(func(*base.Module, int32, int32) int32)(m, v98, v99)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L13
	} else {
		goto L41
	}
L41:
	;
	if v100 != 0 {
		goto L1
	} else {
		goto L42
	}
L42:
	;
	goto L34
}
func F__ZN24QUICK_INDEX_MERGE_SELECT8get_nextEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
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
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 1))))
	if v4 == int32(1) {
		v64 = l0 + int32(68)
		v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
		v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
		v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 4)))
		v70 = m.T0[v69].(func(*base.Module, int32) int32)(m, v67)
		mBase = m.M
		v71 = m.ExcPending
		if v71 != 0 {
			return int32(0)
		} else {
			v73 = v70
			return v73
		}
	} else {
		v10 = l0 + int32(112)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
		v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, v10)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			if v12 != int32(-1) {
				v73 = v12
				return v73
			} else {
				F__Z15end_read_recordP11READ_RECORD(m, v10)
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return int32(0)
				} else {
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
					F_close_cached_file(m, v20+int32(608))
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						return int32(0)
					} else {
						v26 = v20 + int32(568)
						F__ZN9SORT_INFO15free_addon_buffEv(m, v26)
						mBase = m.M
						v28 = m.ExcPending
						if v28 != 0 {
							return int32(0)
						} else {
							v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 780, 4)))
							F_my_free(m, v29)
							mBase = m.M
							v31 = m.ExcPending
							if v31 != 0 {
								return int32(0)
							} else {
								v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 768, 4)))
								F_my_free(m, v32)
								mBase = m.M
								v34 = m.ExcPending
								if v34 != 0 {
									return int32(0)
								} else {
									v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 776, 4)))
									F_my_free(m, v35)
									mBase = m.M
									v37 = m.ExcPending
									if v37 != 0 {
										return int32(0)
									} else {
										F__ZN15Filesort_buffer16free_sort_bufferEv(m, v26)
										mBase = m.M
										v39 = m.ExcPending
										if v39 != 0 {
											return int32(0)
										} else {
											v40 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 788, 1))) = uint8(v40)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 768, 4))) = v40
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 776, 8))) = int64(0)
											v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
											if v46 == v40 {
												return int32(137)
											} else {
												v51 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 1))) = uint8(v51)
												v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
												v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
												v55 = m.T0[v54].(func(*base.Module, int32) int32)(m, v46)
												mBase = m.M
												v56 = m.ExcPending
												if v56 != 0 {
													return int32(0)
												} else {
													if v55 != 0 {
														v73 = v55
														return v73
													} else {
														v58 = l0 + int32(68)
														v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
														v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
														v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
														v62 = m.T0[v61].(func(*base.Module, int32) int32)(m, v59)
														mBase = m.M
														v63 = m.ExcPending
														if v63 != 0 {
															return int32(0)
														} else {
															if v62 != 0 {
																v73 = v62
																return v73
															} else {
																v64 = v58
																v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
																v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
																v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 4)))
																v70 = m.T0[v69].(func(*base.Module, int32) int32)(m, v67)
																mBase = m.M
																v71 = m.ExcPending
																if v71 != 0 {
																	return int32(0)
																} else {
																	v73 = v70
																	return v73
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
func F__ZN25Frame_unbounded_followingD2Ev(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(17023392)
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
func F__ZN25Log_to_file_event_handler9log_errorE8loglevelPKcPv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v19 int32
	_ = v19
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v11 = F_vsnprintf(m, int32(27456960), int32(512), l2, l3)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456944, 0, 4))) = int32(2000)
		if l1 != 0 {
			m.G0 = v7 + int32(16)
			return int32(0)
		} else {
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27412736, 0, 1))))
			if v19&int32(1) == int32(0) {
				m.G0 = v7 + int32(16)
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = int32(2000)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(27456960)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(8742126)
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
				v33 = F_fprintf(m, v31, int32(8937974), v7)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					m.G0 = v7 + int32(16)
					return int32(0)
				}
			}
		}
	}
}
func F__ZN25plugin_show_error_handler16handle_conditionEP3THDjPKcPN21Sql_state_errno_level18enum_warning_levelES3_PP13Sql_condition(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	return base.B2i32(l2&int32(-2) == int32(1126))
}
func F__ZN26Field_varstring_compressed7val_strEP6StringS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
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
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	if v8 == int32(1) {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 1))))
		v13 = v11
	} else {
		v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))))
		v13 = v12
	}
	v15 = F__ZNK13Field_longstr10uncompressEP6StringS1_PKhj(m, l0, l1, l2, v7+v8, v13)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		return v15
	}
}
func F__ZN26Json_schema_property_names14handle_keywordEP3THDP11st_mem_rootP16st_json_engine_tPKcS7_P4ListI19Json_schema_keywordE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = int32(1)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v13 != v12 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8488073)
		F_my_error(m, int32(4193), int32(0), v10)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			v28 = v12
			m.G0 = v10 + int32(16)
			return v28
		}
	} else {
		v26 = F__Z32create_object_and_handle_keywordP3THDP11st_mem_rootP16st_json_engine_tP4ListI19Json_schema_keywordES8_(m, l1, l2, l3, l0+int32(32), l6)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			v28 = v26
			m.G0 = v10 + int32(16)
			return v28
		}
	}
}
func F__ZN26Json_schema_property_names8validateEPK16st_json_engine_tP11st_mem_rootPKhS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v120 int32
	_ = v120
	v6 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(112)
	m.G0 = v12
	base.MemoryCopy(m, v12+int32(8), l1, int32(104))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v18 != int32(1) {
		v120 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v12 + int32(112)
	return v120
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 104, 4)))
	v24 = F_json_scan_next(m, v12+int32(8))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v24 != 0 {
		v120 = v6
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 104, 4)))
	if v28 < v21 {
		v120 = v6
		goto L1
	} else {
		goto L6
	}
L6:
	;
	goto L7
L7:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
	if v41 != int32(1) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v120 = v6
	goto L1
L9:
	;
	v110 = F_json_scan_next(m, v12+int32(8))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L3
	} else {
		goto L28
	}
L10:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	goto L11
L11:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	v57 = F_json_read_keyname_chr(m, v12+int32(8))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L3
	} else {
		goto L13
	}
L12:
	;
	v63 = F_json_read_value(m, v12+int32(8))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L3
	} else {
		goto L15
	}
L13:
	;
	if v57 == int32(0) {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	goto L12
L15:
	;
	if v63 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v120 = int32(1)
	goto L1
L17:
	;
	goto L18
L18:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4)))
	if int32(2) < v66 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v80 = l0 + int32(32)
	goto L23
L20:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 104, 4)))
	v72 = F_json_skip_to_level(m, v12+int32(8), v71)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L3
	} else {
		goto L21
	}
L21:
	;
	if v72 == int32(0) {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	v120 = int32(1)
	goto L1
L23:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
	if v87 == int32(0) {
		goto L9
	} else {
		goto L25
	}
L24:
	;
	v120 = int32(1)
	goto L1
L25:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
	v94 = m.T0[v93].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v87, v12+int32(8), l2, v44, v54)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L3
	} else {
		goto L26
	}
L26:
	;
	if v94 == int32(0) {
		v80 = v86
		goto L23
	} else {
		goto L27
	}
L27:
	;
	goto L24
L28:
	;
	if v110 != 0 {
		v120 = v6
		goto L1
	} else {
		goto L29
	}
L29:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 104, 4)))
	if v21 <= v112 {
		goto L7
	} else {
		goto L30
	}
L30:
	;
	goto L8
}
func F__ZN26Start_encryption_log_event13get_type_codeEv(m *base.Module, l0 int32) int32 {
	return int32(164)
}
func F__ZN27Binlog_checkpoint_log_event5writeEP16Log_event_writer(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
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
	var v39 int32
	_ = v39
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
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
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
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v12
	v17 = F__ZN9Log_event12write_headerEP16Log_event_writerm(m, l0, l1, v12+int32(4))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		if v17 != 0 {
			v82 = int32(1)
			m.G0 = v10 + int32(16)
			return v82
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			if v21 != 0 {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
				v26 = F_crc32_z(m, v22, v10+int32(12), int32(4))
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v26
			} else {
			}
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v29 = int32(1)
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v33 = l1 + v30>>(uint(v29)%32)
			if v30&v29 != 0 {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v28)), 0, 4)))
				v42 = v41
			} else {
				v42 = v28
			}
			v43 = m.T0[v42].(func(*base.Module, int32, int32, int32) int32)(m, v33, v10+int32(12), int32(4))
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				return int32(0)
			} else {
				if v43 != 0 {
					v82 = v29
					m.G0 = v10 + int32(16)
					return v82
				} else {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
					if v45 == int32(0) {
						v73 = F__ZN16Log_event_writer12write_footerEv(m, l1)
						mBase = m.M
						v74 = m.ExcPending
						if v74 != 0 {
							return int32(0)
						} else {
							v82 = base.B2i32(v73 != int32(0))
							m.G0 = v10 + int32(16)
							return v82
						}
					} else {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
						if v49 != 0 {
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
							v51 = F_crc32_z(m, v50, v48, v45)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v51
						} else {
						}
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v55 = int32(1)
						v57 = l1 + v54>>(uint(v55)%32)
						if v54&v55 != 0 {
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v53)), 0, 4)))
							v63 = v62
						} else {
							v63 = v53
						}
						v64 = m.T0[v63].(func(*base.Module, int32, int32, int32) int32)(m, v57, v48, v45)
						mBase = m.M
						v65 = m.ExcPending
						if v65 != 0 {
							return int32(0)
						} else {
							if v64 == int32(0) {
								v73 = F__ZN16Log_event_writer12write_footerEv(m, l1)
								mBase = m.M
								v74 = m.ExcPending
								if v74 != 0 {
									return int32(0)
								} else {
									v82 = base.B2i32(v73 != int32(0))
									m.G0 = v10 + int32(16)
									return v82
								}
							} else {
								v82 = int32(1)
								m.G0 = v10 + int32(16)
								return v82
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN27Binlog_checkpoint_log_eventD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16752328)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	F_my_free(m, v7)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v4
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
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16749940)
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		if v18 == int32(0) {
			F_my_free(m, l0)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				m.ExcPending = 0
				m.G0 = v4
				F__ZSt9terminatev(m)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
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
			v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
			if v21&int32(1) == int32(0) {
				F_my_free(m, l0)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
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
				F_my_free(m, v18)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					F_my_free(m, l0)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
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
}
func F__ZN27Create_func_numinteriorring12create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v49, v49__h uint64
	_, _ = v49, v49__h
	var v55 int64
	_ = v55
	var v60 int64
	_ = v60
	var v65 int32
	_ = v65
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(152))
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
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = int32(18519836)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16361128)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 70, 2))) = uint16(v39)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 128, 4))) = int32(18519724)
			v49, v49__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v18, int32(132), v49, v49__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 148, 2))) = uint16(v21)
			v55 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16468620)
			v60 = v55 * int64(21)
			if base.I32_wrap_i64(int64(base.Ui64(v60)>>(uint(int64(32))%64))) != 0 {
				v65 = int32(-1)
			} else {
				v65 = base.I32_wrap_i64(v60)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v65
		} else {
		}
		return v8
	}
}
func F__ZN27Field_iterator_natural_join4nextEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v4
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v6
	return
}
func F__ZN28Execute_load_query_log_eventD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16752132)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v7 != 0 {
		F_my_free(m, v7)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			m.ExcPending = 0
			m.G0 = v4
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16749940)
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			if v18 == int32(0) {
				F_my_free(m, l0)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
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
				v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
				if v21&int32(1) == int32(0) {
					F_my_free(m, l0)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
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
					F_my_free(m, v18)
					mBase = m.M
					v27 = m.ExcPending
					if v27 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v33 = m.ExcPending
						if v33 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						F_my_free(m, l0)
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							m.ExcPending = 0
							m.G0 = v4
							F__ZSt9terminatev(m)
							mBase = m.M
							v41 = m.ExcPending
							if v41 != 0 {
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
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16749940)
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		if v18 == int32(0) {
			F_my_free(m, l0)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				m.ExcPending = 0
				m.G0 = v4
				F__ZSt9terminatev(m)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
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
			v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
			if v21&int32(1) == int32(0) {
				F_my_free(m, l0)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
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
				F_my_free(m, v18)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					F_my_free(m, l0)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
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
}
func F__ZN28QUICK_INDEX_INTERSECT_SELECT8get_nextEv(m *base.Module, l0 int32) int32 {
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v44 int32
	_ = v44
	v5 = l0 + int32(112)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, v5)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 == int32(-1) {
			F__Z15end_read_recordP11READ_RECORD(m, v5)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
				F_close_cached_file(m, v15+int32(608))
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return int32(0)
				} else {
					v21 = v15 + int32(568)
					F__ZN9SORT_INFO15free_addon_buffEv(m, v21)
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						return int32(0)
					} else {
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 780, 4)))
						F_my_free(m, v24)
						mBase = m.M
						v26 = m.ExcPending
						if v26 != 0 {
							return int32(0)
						} else {
							v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 768, 4)))
							F_my_free(m, v27)
							mBase = m.M
							v29 = m.ExcPending
							if v29 != 0 {
								return int32(0)
							} else {
								v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 776, 4)))
								F_my_free(m, v30)
								mBase = m.M
								v32 = m.ExcPending
								if v32 != 0 {
									return int32(0)
								} else {
									F__ZN15Filesort_buffer16free_sort_bufferEv(m, v21)
									mBase = m.M
									v34 = m.ExcPending
									if v34 != 0 {
										return int32(0)
									} else {
										v35 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 788, 1))) = uint8(v35)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 768, 4))) = v35
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 776, 8))) = int64(0)
										v44 = int32(137)
										return v44
									}
								}
							}
						}
					}
				}
			}
		} else {
			v44 = v7
			return v44
		}
	}
}
func F__ZN28select_result_explain_buffer9send_dataER4ListI4ItemE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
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
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v39 int64
	_ = v39
	var v41 int32
	_ = v41
	var v42 int64
	_ = v42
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
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int64
	_ = v65
	var v66 int64
	_ = v66
	var v71 int64
	_ = v71
	var v74 int64
	_ = v74
	var v81 int32
	_ = v81
	var v82 int64
	_ = v82
	var v83 int64
	_ = v83
	var v89 int32
	_ = v89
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
	var v97 int64
	_ = v97
	var v101 int64
	_ = v101
	var v102 int64
	_ = v102
	var v104 int64
	_ = v104
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	v7 = m.G1
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(372))), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(372))), 0, 4))) = v11
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 116, 4)))
	v20 = int32(0)
	v22 = F__Z11fill_recordP3THDP5TABLEPP5FieldR4ListI4ItemEbbb(m, v16, v17, v18, l1, int32(1), v20, v20)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 36, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4)))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 3568, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 3568, 4))) = v31 + int32(1)
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 4)))
		v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 10112, 8)))
		v39 = v37 + int64(1)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 10112, 8))) = v39
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 48, 4)))
		v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4544, 8)))
		if base.Ui64(v42) < base.Ui64(v39) {
			F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v36)
			mBase = m.M
			v45 = m.ExcPending
			if v45 != 0 {
				return int32(0)
			} else {
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1064, 4)))
				if v46 == int32(0) {
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 648, 4)))
					v51 = m.T0[v50].(func(*base.Module, int32, int32) int32)(m, v28, v27)
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						return int32(0)
					} else {
						v110 = v51
						v113 = m.G1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(372))), 0, 4))) = v10
						return base.B2i32(v110 != int32(0))
					}
				} else {
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 32, 4)))
					v57 = m.G0
					v59 = v57 - int32(16)
					m.G0 = v59
					v62 = F_gettimeofday(m, v59)
					mBase = m.M
					if v62 == int32(0) {
						v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 8)))
						v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 8)))
						v74 = v65 + v66*int64(1000000)
					} else {
						v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8)))
						v74 = v71 + int64(1)
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8))) = v74
					m.G0 = v59 + int32(16)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 8))) = v74
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 10640, 4)))
					if v81 != 0 {
						v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 8)))
						v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 10648, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 8))) = v82 + (v74 - v83)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 10640, 4))) = int32(0)
					} else {
					}
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 648, 4)))
					v91 = m.T0[v90].(func(*base.Module, int32, int32) int32)(m, v28, v27)
					mBase = m.M
					v92 = m.ExcPending
					if v92 != 0 {
						return int32(0)
					} else {
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1064, 4)))
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 32, 4)))
						v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 8))) = v97 + int64(1)
						v101 = F_my_timer_microseconds(m)
						mBase = m.M
						v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 16, 8)))
						v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 8))) = v101 - v102 + v104
						F__Z24process_gap_time_trackerP3THDy(m, v95, v101)
						mBase = m.M
						v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 24, 4)))
						if v108 != 0 {
							F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v95, v108, v101)
							mBase = m.M
						} else {
						}
						v110 = v91
						v113 = m.G1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(372))), 0, 4))) = v10
						return base.B2i32(v110 != int32(0))
					}
				}
			}
		} else {
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1064, 4)))
			if v46 == int32(0) {
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 648, 4)))
				v51 = m.T0[v50].(func(*base.Module, int32, int32) int32)(m, v28, v27)
				mBase = m.M
				v52 = m.ExcPending
				if v52 != 0 {
					return int32(0)
				} else {
					v110 = v51
					v113 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(372))), 0, 4))) = v10
					return base.B2i32(v110 != int32(0))
				}
			} else {
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 32, 4)))
				v57 = m.G0
				v59 = v57 - int32(16)
				m.G0 = v59
				v62 = F_gettimeofday(m, v59)
				mBase = m.M
				if v62 == int32(0) {
					v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 8)))
					v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 8)))
					v74 = v65 + v66*int64(1000000)
				} else {
					v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8)))
					v74 = v71 + int64(1)
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8))) = v74
				m.G0 = v59 + int32(16)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 8))) = v74
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 10640, 4)))
				if v81 != 0 {
					v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 8)))
					v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 10648, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 8))) = v82 + (v74 - v83)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 10640, 4))) = int32(0)
				} else {
				}
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 648, 4)))
				v91 = m.T0[v90].(func(*base.Module, int32, int32) int32)(m, v28, v27)
				mBase = m.M
				v92 = m.ExcPending
				if v92 != 0 {
					return int32(0)
				} else {
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1064, 4)))
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 32, 4)))
					v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 8))) = v97 + int64(1)
					v101 = F_my_timer_microseconds(m)
					mBase = m.M
					v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 16, 8)))
					v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 8))) = v101 - v102 + v104
					F__Z24process_gap_time_trackerP3THDy(m, v95, v101)
					mBase = m.M
					v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 24, 4)))
					if v108 != 0 {
						F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v95, v108, v101)
						mBase = m.M
					} else {
					}
					v110 = v91
					v113 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(372))), 0, 4))) = v10
					return base.B2i32(v110 != int32(0))
				}
			}
		}
	}
}
func F__ZN29Sys_var_charset_collation_map8do_checkEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int64
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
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
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	v8 = int32(1)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v11 = F_alloc_root(m, v9, int32(72))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 == int32(0) {
			v88 = v8
			return v88
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1888, 4)))
			v23 = m.G0
			v25 = v23 - int32(32)
			m.G0 = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = int32(18519724)
			v29, v29__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v25, int32(12), v29, v29__h)
			v32 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 28, 2))) = uint16(v32)
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 160, 4)))
			v38 = m.T0[v37].(func(*base.Module, int32, int32) int32)(m, v17, v25+int32(8))
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				v49 = int32(m.ExcTag)
				v50 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v25
				v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 28, 1))))
				if v53 == int32(1) {
					v56 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 28, 1))) = uint8(v56)
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
					F_my_free(m, v58)
					mBase = m.M
					v60 = m.ExcPending
					if v60 != 0 {
						m.ExcPending = 0
						m.G0 = v25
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
				if v38 == int32(0) {
					v68 = int32(1)
					v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 28, 1))))
					if v69 == int32(1) {
						v72 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 28, 1))) = uint8(v72)
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
						F_my_free(m, v74)
						mBase = m.M
						v76 = m.ExcPending
						if v76 != 0 {
							m.ExcPending = 0
							m.G0 = v25
							F__ZSt9terminatev(m)
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v25 + int32(32)
							if v68 != 0 {
								v88 = v8
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v11
								v88 = int32(0)
							}
							return v88
						}
					} else {
						m.G0 = v25 + int32(32)
						if v68 != 0 {
							v88 = v8
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v11
							v88 = int32(0)
						}
						return v88
					}
				} else {
					v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 8))) = v43
					v45 = F__ZN24Charset_collation_map_st9from_textERK25st_mysql_const_lex_stringm(m, v11, v25, v18<<(uint(int32(7))%32)&int32(1024))
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						v49 = int32(m.ExcTag)
						v50 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v25
						v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 28, 1))))
						if v53 == int32(1) {
							v56 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 28, 1))) = uint8(v56)
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
							F_my_free(m, v58)
							mBase = m.M
							v60 = m.ExcPending
							if v60 != 0 {
								m.ExcPending = 0
								m.G0 = v25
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
						v68 = v45
						v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 28, 1))))
						if v69 == int32(1) {
							v72 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 28, 1))) = uint8(v72)
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
							F_my_free(m, v74)
							mBase = m.M
							v76 = m.ExcPending
							if v76 != 0 {
								m.ExcPending = 0
								m.G0 = v25
								F__ZSt9terminatev(m)
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v25 + int32(32)
								if v68 != 0 {
									v88 = v8
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v11
									v88 = int32(0)
								}
								return v88
							}
						} else {
							m.G0 = v25 + int32(32)
							if v68 != 0 {
								v88 = v8
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v11
								v88 = int32(0)
							}
							return v88
						}
					}
				}
			}
		}
	}
}
func F__ZN29my_var_sp_assoc_array_element7set_rowEP3THDR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int64
	_ = v40
	var v42 int32
	_ = v42
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	v7 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v10 = F_alloc_root(m, v8, int32(136))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		m.ExcPending = 0
		m.G0 = v7
		F__ZSt9terminatev(m)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v10 != 0 {
			v20 = F__ZN4ItemC2EP3THD(m, v10, l1)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = int32(16254416)
			v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 2))))
			v25 = v23 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 2))) = uint16(v25)
			F__ZN9Item_args13set_argumentsEP3THDR4ListI4ItemE(m, v20+int32(80), l1, l2)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				v31 = int32(m.ExcTag)
				v32 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				v35 = F__ZN16Item_basic_valueD2Ev(m, v20)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
				} else {
					{
						m.ExcTag = uint32(v31)
						m.ExcVals[0] = uint64(v32)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				v38 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 1))) = uint8(v38)
				v40 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 104, 8))) = v40
				v42 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 128, 1))) = uint8(v42)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 120, 8))) = v40
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 96, 4))) = int32(16771772)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = int32(16770908)
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
				v53 = m.T0[v52].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, v10)
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					return int32(0)
				} else {
					return v53
				}
			}
		} else {
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
			v53 = m.T0[v52].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, v10)
			mBase = m.M
			v54 = m.ExcPending
			if v54 != 0 {
				return int32(0)
			} else {
				return v53
			}
		}
	}
}
func F__ZN29select_materialize_with_stats27reset_for_next_ps_executionEv(m *base.Module, l0 int32) {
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
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 588, 4)))
	v7 = v5 * int32(24)
	if v7 != 0 {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
		base.MemoryFill(m, v8, int32(0), v7)
	} else {
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = int32(0)
	F__ZN11select_unit27reset_for_next_ps_executionEv(m, l0)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return
	} else {
		return
	}
}
func F__ZN2ib5errorD2Ev(m *base.Module, l0 int32) {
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
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int64
	_ = v78
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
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
		F__Z15sql_print_errorPKcz(m, int32(8517121), v6)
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
			v59 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27547704, 0, 1))) = uint8(v59)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16853964)
			v63 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 47, 1))))
			if v63 < int32(0) {
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
				if v67 == int32(0) {
				} else {
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v71 == int32(0) {
					} else {
						v75 = F_malloc_usable_size(m, v67)
						mBase = m.M
						v78 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v75))
					}
				}
				F_dlfree(m, v67)
				mBase = m.M
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16853556)
			v84 = F__ZNSt3__26localeD1Ev(m, l0+int32(8))
			mBase = m.M
			v85 = m.ExcPending
			if v85 != 0 {
				return
			} else {
				v88 = F__ZNSt3__28ios_baseD2Ev(m, l0+int32(56))
				mBase = m.M
				v89 = m.ExcPending
				if v89 != 0 {
					return
				} else {
					m.G0 = v6 + int32(16)
					return
				}
			}
		}
	}
}
func F__ZN2ib6loggerlsIhEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v16 int32
	_ = v16
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 15, 1))) = uint8(v8)
	v13 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, l0, v6+int32(15), int32(1))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		m.G0 = v6 + int32(16)
		return l0
	}
}
func F__ZN2ib6loggerlsIyEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v4 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IyEERS3_T_(m, l0, v3)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return l0
	}
}

package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN14Item_aes_crypt10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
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
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2308, 4)))
	v5 = int32(3)
	v6 = base.I32_rem_u_s(v4, v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = v6<<(uint(int32(6))%32) + int32(128)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2308, 4)))
	v14 = base.I32_div_u_s(v12, v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v14
	v16 = F__ZN9Item_func10fix_fieldsEP3THDPP4Item(m, l0, l1, l2)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1882, 1))))
		if v20&int32(96) != 0 {
			v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
			v25 = v23 | int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v25)
		} else {
		}
		return v16
	}
}
func F__ZN14Item_bool_func18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(1)
	v5 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v5)
	return v5
}
func F__ZN14Item_bool_func7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 172, 4)))
	v4 = m.T0[v3].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int64(0)
	} else {
		return base.I64_extend_i32_u(v4)
	}
}
func F__ZN14Item_cache_int11cache_valueEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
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
	var v18 int64
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v6 != 0 {
		v7 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v7)
		v9 = m.G1
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(372))), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16248, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 556, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 212, 4)))
		v18 = m.T0[v17].(func(*base.Module, int32) int64)(m, v15)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = v18
			if v14 == int32(5) {
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16248, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 556, 4)))
				if v26 != int32(5) {
				} else {
					v29 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v29)
				}
			}
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 74, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 1))) = uint8(v32)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v32)
			v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 10, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v35)
			return base.B2i32(v6 != int32(0))
		}
	} else {
		return base.B2i32(v6 != int32(0))
	}
}
func F__ZN14Item_cache_int8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int64
	_ = v14
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v2 != 0 {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v11 != 0 {
			return float64(0)
		} else {
			v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
			return base.F64_convert_i64_s(v14)
		}
	} else {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 876, 4)))
		v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v8 = m.ExcPending
		if v8 != 0 {
			return float64(0)
		} else {
			if v5 != 0 {
				v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
				if v11 != 0 {
					return float64(0)
				} else {
					v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
					return base.F64_convert_i64_s(v14)
				}
			} else {
				return float64(0)
			}
		}
	}
}
func F__ZN14Item_cache_row11bring_valueEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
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
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	v2 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v5 == v2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 704, 4)))
	m.T0[v9].(func(*base.Module, int32))(m, v5)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return
L4:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 74, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v13)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v15 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v20 = int32(0)
	v21 = v2
	goto L6
L6:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v20)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 704, 4)))
	m.T0[v27].(func(*base.Module, int32))(m, v25)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L3
	} else {
		goto L8
	}
L7:
	;
	goto L1
L8:
	;
	v33 = v21 + int32(1)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if base.Ui32(v33) < base.Ui32(v34) {
		v20 = v20 + int32(4)
		v21 = v33
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L7
}
func F__ZN14Item_cache_row5setupEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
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
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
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
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v83 int32
	_ = v83
	v4 = int32(0)
	v8 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = l2
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	if v12 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v83
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 684, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v25 != 0 {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	return int32(0)
L6:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 856, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, v17)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	if v23 != 0 {
		v83 = v8
		goto L1
	} else {
		goto L8
	}
L8:
	;
	goto L4
L9:
	;
	v30 = int32(0)
	v33 = v4
	goto L12
L10:
	;
	goto L11
L11:
	;
	v83 = int32(0)
	goto L1
L12:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 688, 4)))
	v36 = m.T0[v35].(func(*base.Module, int32, int32) int32)(m, l2, v33)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L5
	} else {
		goto L14
	}
L13:
	;
	goto L11
L14:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v30)), 0, 4)))
	if v40 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 92, 4)))
	v45 = m.T0[v44].(func(*base.Module, int32) int32)(m, v36)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L5
	} else {
		goto L18
	}
L16:
	;
	v61 = v40
	goto L17
L17:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 860, 4)))
	v64 = m.T0[v63].(func(*base.Module, int32, int32, int32) int32)(m, v61, l1, v36)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L5
	} else {
		goto L23
	}
L18:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 508, 4)))
	v49 = m.T0[v48].(func(*base.Module, int32, int32, int32) int32)(m, v45, l1, v36)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L5
	} else {
		goto L19
	}
L19:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v30)), 0, 4))) = v49
	if v49 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	return int32(1)
L21:
	;
	goto L22
L22:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v30)), 0, 4)))
	v61 = v60
	goto L17
L23:
	;
	v69 = v33 + int32(1)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if base.Ui32(v69) < base.Ui32(v70) {
		v30 = v30 + int32(4)
		v33 = v69
		goto L12
	} else {
		goto L24
	}
L24:
	;
	goto L13
}
func F__ZN14Item_cache_str13save_in_fieldEP5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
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
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v5 == int32(0) {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 876, 4)))
		v10 = m.T0[v9].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			if v10 == int32(0) {
				v19 = F__Z34set_field_to_null_with_conversionsP5Fieldb(m, l1, l2)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					return v19
				}
			} else {
				v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
				if v16 != int32(1) {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 92, 4)))
					v24 = m.T0[v23].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return int32(0)
					} else {
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 484, 4)))
						v28 = m.T0[v27].(func(*base.Module, int32, int32, int32, int32) int32)(m, v24, l0, l1, l2)
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
							return int32(0)
						} else {
							if v28 == int32(0) {
								v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
								v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 32, 4)))
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16248, 4)))
								v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 556, 4)))
								v38 = base.B2i32(v35 == int32(5))
							} else {
								v38 = v28
							}
							v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 1))))
							if v39 != int32(1) {
								v53 = v38
								return v53
							} else {
								v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 240, 4)))
								v44 = m.T0[v43].(func(*base.Module, int32) int32)(m, l1)
								mBase = m.M
								v45 = m.ExcPending
								if v45 != 0 {
									return int32(0)
								} else {
									if v44 != int32(254) {
										v53 = v38
									} else {
										v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
										v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
										v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
										if base.Ui32(v50) < base.Ui32(v51) {
											v53 = int32(1)
										} else {
											v53 = v38
										}
									}
									return v53
								}
							}
						}
					}
				} else {
					v19 = F__Z34set_field_to_null_with_conversionsP5Fieldb(m, l1, l2)
					mBase = m.M
					v20 = m.ExcPending
					if v20 != 0 {
						return int32(0)
					} else {
						return v19
					}
				}
			}
		}
	} else {
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v16 != int32(1) {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 92, 4)))
			v24 = m.T0[v23].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 484, 4)))
				v28 = m.T0[v27].(func(*base.Module, int32, int32, int32, int32) int32)(m, v24, l0, l1, l2)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return int32(0)
				} else {
					if v28 == int32(0) {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 32, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16248, 4)))
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 556, 4)))
						v38 = base.B2i32(v35 == int32(5))
					} else {
						v38 = v28
					}
					v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 1))))
					if v39 != int32(1) {
						v53 = v38
						return v53
					} else {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 240, 4)))
						v44 = m.T0[v43].(func(*base.Module, int32) int32)(m, l1)
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							return int32(0)
						} else {
							if v44 != int32(254) {
								v53 = v38
							} else {
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
								v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
								if base.Ui32(v50) < base.Ui32(v51) {
									v53 = int32(1)
								} else {
									v53 = v38
								}
							}
							return v53
						}
					}
				}
			}
		} else {
			v19 = F__Z34set_field_to_null_with_conversionsP5Fieldb(m, l1, l2)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				return v19
			}
		}
	}
}
func F__ZN14Item_case_expr9this_itemEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 10476, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 108, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+v5<<(uint(int32(2))%32))), 0, 4)))
	return v9
}
func F__ZN14Item_composite15make_send_fieldEP3THDP10Send_field(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var v5 int32
	_ = v5
	F__ZN14Item_composite19illegal_method_callEPKc(m)
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		return
	}
}
func F__ZN14Item_func_area8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v5 float64
	_ = v5
	var v6 int32
	_ = v6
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
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 float64
	_ = v43
	var v45 int32
	_ = v45
	var v46 float64
	_ = v46
	v5 = float64(0)
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8))) = int64(0)
	v12 = int32(1)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 148, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32, int32) int32)(m, v14, l0+int32(128))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return float64(0)
	} else {
		if v19 == int32(0) {
			v45 = v12
			v46 = v5
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v45)
			m.G0 = v8 + int32(32)
			return v46
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
			v29 = F__ZN8Geometry9constructEP15Geometry_bufferPKcj(m, v8+int32(12), v27, v28)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return float64(0)
			} else {
				if v29 == int32(0) {
					v45 = v12
					v46 = v5
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v45)
					m.G0 = v8 + int32(32)
					return v46
				} else {
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 60, 4)))
					v39 = m.T0[v38].(func(*base.Module, int32, int32, int32) int32)(m, v29, v8+int32(24), v8+int32(8))
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return float64(0)
					} else {
						v43 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8)))
						v45 = base.B2i32(v39 != int32(0))
						v46 = v43
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v45)
						m.G0 = v8 + int32(32)
						return v46
					}
				}
			}
		}
	}
}
func F__ZN14Item_func_case12reorder_argsEj(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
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
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v138 int32
	_ = v138
	v3 = int32(0)
	v13 = m.G0
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v15 = v14 - l1
	v17 = int32(base.Ui32(v15) >> (uint(int32(1)) % 32))
	v19 = v17 << (uint(int32(3)) % 32)
	if base.Ui32(v19) <= base.Ui32(int32(4096)) {
		v26 = v13 - (v19+int32(15))&int32(-16)
		m.G0 = v26
		v31 = v26
		if v19 != 0 {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			base.MemoryCopy(m, v31, v32+l1<<(uint(int32(2))%32), v19)
		} else {
		}
		switch v17 {
		case 0:
			m.G0 = v13
			return
		case 1:
			v100 = v3
			v107 = int32(2)
			v108 = (l1 + v100) << (uint(v107) % 32)
			v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v113 = v31 + v100<<(uint(int32(3))%32)
			v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+v109)), 0, 4))) = v114
			v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+v108+v17<<(uint(v107)%32))), 0, 4))) = v121
			if base.Ui32(v19) <= base.Ui32(int32(4096)) {
				m.G0 = v13
				return
			} else {
				F_my_free(m, v31)
				mBase = m.M
				v138 = m.ExcPending
				if v138 != 0 {
					return
				} else {
					m.G0 = v13
					return
				}
			}
		default:
			v37 = int32(2)
			v40 = v17 << (uint(v37) % 32)
			v45 = l1 << (uint(v37) % 32)
			v46 = v31
			v49 = v3
			for {
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v45)), 0, 4))) = v57
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v62 = int32(4)
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v62)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v40+v45)), 0, 4))) = v64
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v70 = int32(8)
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v70)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v45+v62)), 0, 4))) = v72
				v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(12))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+v40+v45+v62)), 0, 4))) = v81
				v88 = v49 + int32(2)
				if v17&int32(2147483646) != v88 {
					v45 = v45 + v70
					v46 = v46 + int32(16)
					v49 = v88
					continue
				} else {
					break
				}
				break
			}
			if v15&int32(2) == int32(0) {
			} else {
				v100 = v88
				v107 = int32(2)
				v108 = (l1 + v100) << (uint(v107) % 32)
				v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v113 = v31 + v100<<(uint(int32(3))%32)
				v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+v109)), 0, 4))) = v114
				v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+v108+v17<<(uint(v107)%32))), 0, 4))) = v121
			}
			if base.Ui32(v19) <= base.Ui32(int32(4096)) {
				m.G0 = v13
				return
			} else {
				F_my_free(m, v31)
				mBase = m.M
				v138 = m.ExcPending
				if v138 != 0 {
					return
				} else {
					m.G0 = v13
					return
				}
			}
		}
	} else {
		v29 = F_my_malloc(m, v19, int32(65552))
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return
		} else {
			v31 = v29
			if v19 != 0 {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				base.MemoryCopy(m, v31, v32+l1<<(uint(int32(2))%32), v19)
			} else {
			}
			switch v17 {
			case 0:
				m.G0 = v13
				return
			case 1:
				v100 = v3
				v107 = int32(2)
				v108 = (l1 + v100) << (uint(v107) % 32)
				v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v113 = v31 + v100<<(uint(int32(3))%32)
				v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+v109)), 0, 4))) = v114
				v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+v108+v17<<(uint(v107)%32))), 0, 4))) = v121
				if base.Ui32(v19) <= base.Ui32(int32(4096)) {
					m.G0 = v13
					return
				} else {
					F_my_free(m, v31)
					mBase = m.M
					v138 = m.ExcPending
					if v138 != 0 {
						return
					} else {
						m.G0 = v13
						return
					}
				}
			default:
				v37 = int32(2)
				v40 = v17 << (uint(v37) % 32)
				v45 = l1 << (uint(v37) % 32)
				v46 = v31
				v49 = v3
				for {
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v45)), 0, 4))) = v57
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v62 = int32(4)
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v62)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v40+v45)), 0, 4))) = v64
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v70 = int32(8)
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v70)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v45+v62)), 0, 4))) = v72
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(12))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+v40+v45+v62)), 0, 4))) = v81
					v88 = v49 + int32(2)
					if v17&int32(2147483646) != v88 {
						v45 = v45 + v70
						v46 = v46 + int32(16)
						v49 = v88
						continue
					} else {
						break
					}
					break
				}
				if v15&int32(2) == int32(0) {
				} else {
					v100 = v88
					v107 = int32(2)
					v108 = (l1 + v100) << (uint(v107) % 32)
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v113 = v31 + v100<<(uint(int32(3))%32)
					v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+v109)), 0, 4))) = v114
					v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+v108+v17<<(uint(v107)%32))), 0, 4))) = v121
				}
				if base.Ui32(v19) <= base.Ui32(int32(4096)) {
					m.G0 = v13
					return
				} else {
					F_my_free(m, v31)
					mBase = m.M
					v138 = m.ExcPending
					if v138 != 0 {
						return
					} else {
						m.G0 = v13
						return
					}
				}
			}
		}
	}
}
func F__ZN14Item_func_char5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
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
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18554420, 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18554424, 0, 4)))
	v13 = F__ZN6String6appendEPKcm(m, l1, v10, v12)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		v15 = int32(40)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 14, 1))) = uint8(v15)
		v20 = F__ZN6String6appendEPKcm(m, l1, v7+int32(14), int32(1))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return
		} else {
			F__ZNK9Item_func10print_argsEP6Stringj15enum_query_type(m, l0, l1, int32(0), l2)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if v25 != int32(18519724) {
					v30 = F__ZN6String6appendEPKcm(m, l1, int32(8920762), int32(7))
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return
					} else {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 20, 4)))
						v35 = F__ZN6String6appendEPKcm(m, l1, v33, v34)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return
						} else {
							v38 = int32(41)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v38)
							v43 = F__ZN6String6appendEPKcm(m, l1, v7+int32(15), int32(1))
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								return
							} else {
								m.G0 = v7 + int32(16)
								return
							}
						}
					}
				} else {
					v38 = int32(41)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v38)
					v43 = F__ZN6String6appendEPKcm(m, l1, v7+int32(15), int32(1))
					mBase = m.M
					v44 = m.ExcPending
					if v44 != 0 {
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
func F__ZN14Item_func_char7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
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
	var v37 int64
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
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	v3 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v3
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v20 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v23 = v3
	v29 = v3
	goto L4
L2:
	;
	v104 = v3
	goto L3
L3:
	;
	v114 = l1 + int32(4)
	v117 = F__ZN13Binary_string11realloc_rawEm(m, v114, v104+int32(1))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L6
	} else {
		goto L23
	}
L4:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v23)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 132, 4)))
	v37 = m.T0[v36].(func(*base.Module, int32) int64)(m, v34)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v104 = v101
	goto L3
L6:
	;
	return int32(0)
L7:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v23)), 0, 4)))
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 74, 1))))
	if v44 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v47 = base.I32_wrap_i64(v37)
	if base.Ui32(int32(16777216)) <= base.Ui32(v47) {
		goto L14
	} else {
		goto L15
	}
L9:
	;
	goto L10
L10:
	;
	v98 = v29 + int32(1)
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v98) < base.Ui32(v99) {
		v23 = v23 + int32(4)
		v29 = v98
		goto L4
	} else {
		goto L22
	}
L11:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 1))) = uint8(v79)
	v88 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, v14+int32(12), v81, int32(18519724))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L6
	} else {
		goto L21
	}
L12:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 13, 1))) = uint8(v76)
	v79 = int32(base.Ui32(v47) >> (uint(v74) % 32))
	v81 = v73
	goto L11
L13:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 14, 1))) = uint8(v66)
	v73 = v67
	v74 = v68
	v76 = int32(base.Ui32(v47) >> (uint(v69) % 32))
	goto L12
L14:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 15, 1))) = uint8(v37)
	v66 = int32(base.Ui32(v47) >> (uint(int32(8)) % 32))
	v67 = int32(4)
	v68 = int32(24)
	v69 = int32(16)
	goto L13
L15:
	;
	goto L16
L16:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v47) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v66 = v47
	v67 = int32(3)
	v68 = int32(16)
	v69 = int32(8)
	goto L13
L18:
	;
	goto L19
L19:
	;
	if base.Ui32(v47) < base.Ui32(int32(256)) {
		v79 = v47
		v81 = int32(1)
		goto L11
	} else {
		goto L20
	}
L20:
	;
	v73 = int32(2)
	v74 = int32(8)
	v76 = v47
	goto L12
L21:
	;
	goto L10
L22:
	;
	goto L5
L23:
	;
	if v117 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v123 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v104)), 0, 1))) = uint8(v123)
	goto L26
L25:
	;
	goto L26
L26:
	;
	v126 = F__ZN4Item24check_well_formed_resultEP6Stringb(m, l0, l1, int32(0))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L6
	} else {
		goto L27
	}
L27:
	;
	m.G0 = v14 + int32(16)
	return v126
}
func F__ZN14Item_func_leftD0Ev(m *base.Module, l0 int32) {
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
	var v19 int32
	_ = v19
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
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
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
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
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
func F__ZN14Item_func_like11get_mm_leafEP15RANGE_OPT_PARAMP5FieldP8KEY_PARTN9Item_func8FunctypeEP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZL20get_mm_leaf_for_LIKEP14Item_bool_funcP15RANGE_OPT_PARAMP5FieldP8KEY_PARTN9Item_func8FunctypeEP4Item(m, l0, l1, l2, l3, l4, l5)
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZN14Item_func_like11get_mm_treeEP15RANGE_OPT_PARAMPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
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
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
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
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = v7
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 1))))
	if v9 != 0 {
		v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 20, 4))) = v5
		v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 284, 4)))
		v84 = m.T0[v83].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v85 = m.ExcPending
		if v85 != 0 {
			return int32(0)
		} else {
			if v84 != 0 {
				v90 = F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m, l0, l1)
				mBase = m.M
				v91 = m.ExcPending
				if v91 != 0 {
					return int32(0)
				} else {
					v93 = v90
					return v93
				}
			} else {
				return int32(0)
			}
		}
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 284, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, v11)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			if v14 == int32(0) {
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 20, 4))) = v5
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 284, 4)))
				v84 = m.T0[v83].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v85 = m.ExcPending
				if v85 != 0 {
					return int32(0)
				} else {
					if v84 != 0 {
						v90 = F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m, l0, l1)
						mBase = m.M
						v91 = m.ExcPending
						if v91 != 0 {
							return int32(0)
						} else {
							v93 = v90
							return v93
						}
					} else {
						return int32(0)
					}
				}
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 800, 4)))
				v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, v11)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					if v22 != 0 {
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 20, 4))) = v5
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 284, 4)))
						v84 = m.T0[v83].(func(*base.Module, int32) int32)(m, l0)
						mBase = m.M
						v85 = m.ExcPending
						if v85 != 0 {
							return int32(0)
						} else {
							if v84 != 0 {
								v90 = F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m, l0, l1)
								mBase = m.M
								v91 = m.ExcPending
								if v91 != 0 {
									return int32(0)
								} else {
									v93 = v90
									return v93
								}
							} else {
								return int32(0)
							}
						}
					} else {
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 148, 4)))
						v30 = m.T0[v29].(func(*base.Module, int32, int32) int32)(m, v25, l0+int32(196))
						mBase = m.M
						v31 = m.ExcPending
						if v31 != 0 {
							return int32(0)
						} else {
							if v30 == int32(0) {
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 20, 4))) = v5
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 284, 4)))
								v84 = m.T0[v83].(func(*base.Module, int32) int32)(m, l0)
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									return int32(0)
								} else {
									if v84 != 0 {
										v90 = F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m, l0, l1)
										mBase = m.M
										v91 = m.ExcPending
										if v91 != 0 {
											return int32(0)
										} else {
											v93 = v90
											return v93
										}
									} else {
										return int32(0)
									}
								}
							} else {
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
								if v34 == int32(0) {
									v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4))) = v5
									v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
									v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
									v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
									v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 396, 4)))
									v55 = m.T0[v54].(func(*base.Module, int32) int32)(m, v52)
									mBase = m.M
									v56 = m.ExcPending
									if v56 != 0 {
										return int32(0)
									} else {
										v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
										v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 112, 4)))
										v59 = m.T0[v58].(func(*base.Module, int32) int32)(m, v55)
										mBase = m.M
										v60 = m.ExcPending
										if v60 != 0 {
											return int32(0)
										} else {
											if v59 != 0 {
												v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 284, 4)))
												v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, l0)
												mBase = m.M
												v75 = m.ExcPending
												if v75 != 0 {
													return int32(0)
												} else {
													if v74 != 0 {
														v90 = F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m, l0, l1)
														mBase = m.M
														v91 = m.ExcPending
														if v91 != 0 {
															return int32(0)
														} else {
															v93 = v90
															return v93
														}
													} else {
														return int32(0)
													}
												}
											} else {
												v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
												v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 284, 4)))
												v63 = m.T0[v62].(func(*base.Module, int32) int32)(m, v55)
												mBase = m.M
												v64 = m.ExcPending
												if v64 != 0 {
													return int32(0)
												} else {
													if v63 != 0 {
														v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 284, 4)))
														v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, l0)
														mBase = m.M
														v75 = m.ExcPending
														if v75 != 0 {
															return int32(0)
														} else {
															if v74 != 0 {
																v90 = F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m, l0, l1)
																mBase = m.M
																v91 = m.ExcPending
																if v91 != 0 {
																	return int32(0)
																} else {
																	v93 = v90
																	return v93
																}
															} else {
																return int32(0)
															}
														}
													} else {
														if v51 != 0 {
															v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
															v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 800, 4)))
															v67 = m.T0[v66].(func(*base.Module, int32) int32)(m, v51)
															mBase = m.M
															v68 = m.ExcPending
															if v68 != 0 {
																return int32(0)
															} else {
																if v67 != 0 {
																	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 284, 4)))
																	v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, l0)
																	mBase = m.M
																	v75 = m.ExcPending
																	if v75 != 0 {
																		return int32(0)
																	} else {
																		if v74 != 0 {
																			v90 = F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m, l0, l1)
																			mBase = m.M
																			v91 = m.ExcPending
																			if v91 != 0 {
																				return int32(0)
																			} else {
																				v93 = v90
																				return v93
																			}
																		} else {
																			return int32(0)
																		}
																	}
																} else {
																	v69 = F__ZN14Item_bool_func21get_full_func_mm_treeEP15RANGE_OPT_PARAMP10Item_fieldP4Item(m, l0, l1, v55, v51)
																	mBase = m.M
																	v70 = m.ExcPending
																	if v70 != 0 {
																		return int32(0)
																	} else {
																		if v69 != 0 {
																			v93 = v69
																			return v93
																		} else {
																			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 284, 4)))
																			v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, l0)
																			mBase = m.M
																			v75 = m.ExcPending
																			if v75 != 0 {
																				return int32(0)
																			} else {
																				if v74 != 0 {
																					v90 = F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m, l0, l1)
																					mBase = m.M
																					v91 = m.ExcPending
																					if v91 != 0 {
																						return int32(0)
																					} else {
																						v93 = v90
																						return v93
																					}
																				} else {
																					return int32(0)
																				}
																			}
																		}
																	}
																}
															}
														} else {
															v69 = F__ZN14Item_bool_func21get_full_func_mm_treeEP15RANGE_OPT_PARAMP10Item_fieldP4Item(m, l0, l1, v55, v51)
															mBase = m.M
															v70 = m.ExcPending
															if v70 != 0 {
																return int32(0)
															} else {
																if v69 != 0 {
																	v93 = v69
																	return v93
																} else {
																	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 284, 4)))
																	v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, l0)
																	mBase = m.M
																	v75 = m.ExcPending
																	if v75 != 0 {
																		return int32(0)
																	} else {
																		if v74 != 0 {
																			v90 = F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m, l0, l1)
																			mBase = m.M
																			v91 = m.ExcPending
																			if v91 != 0 {
																				return int32(0)
																			} else {
																				v93 = v90
																				return v93
																			}
																		} else {
																			return int32(0)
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
								} else {
									v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
									v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
									v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 20, 4))) = v5
									v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18549392, 0, 1))))
									if v40 == v44 {
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 284, 4)))
										v84 = m.T0[v83].(func(*base.Module, int32) int32)(m, l0)
										mBase = m.M
										v85 = m.ExcPending
										if v85 != 0 {
											return int32(0)
										} else {
											if v84 != 0 {
												v90 = F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m, l0, l1)
												mBase = m.M
												v91 = m.ExcPending
												if v91 != 0 {
													return int32(0)
												} else {
													v93 = v90
													return v93
												}
											} else {
												return int32(0)
											}
										}
									} else {
										v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18549393, 0, 1))))
										if v40 == v47 {
											v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 284, 4)))
											v84 = m.T0[v83].(func(*base.Module, int32) int32)(m, l0)
											mBase = m.M
											v85 = m.ExcPending
											if v85 != 0 {
												return int32(0)
											} else {
												if v84 != 0 {
													v90 = F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m, l0, l1)
													mBase = m.M
													v91 = m.ExcPending
													if v91 != 0 {
														return int32(0)
													} else {
														v93 = v90
														return v93
													}
												} else {
													return int32(0)
												}
											}
										} else {
											v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
											v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
											v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
											v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
											v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 396, 4)))
											v55 = m.T0[v54].(func(*base.Module, int32) int32)(m, v52)
											mBase = m.M
											v56 = m.ExcPending
											if v56 != 0 {
												return int32(0)
											} else {
												v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
												v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 112, 4)))
												v59 = m.T0[v58].(func(*base.Module, int32) int32)(m, v55)
												mBase = m.M
												v60 = m.ExcPending
												if v60 != 0 {
													return int32(0)
												} else {
													if v59 != 0 {
														v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 284, 4)))
														v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, l0)
														mBase = m.M
														v75 = m.ExcPending
														if v75 != 0 {
															return int32(0)
														} else {
															if v74 != 0 {
																v90 = F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m, l0, l1)
																mBase = m.M
																v91 = m.ExcPending
																if v91 != 0 {
																	return int32(0)
																} else {
																	v93 = v90
																	return v93
																}
															} else {
																return int32(0)
															}
														}
													} else {
														v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
														v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 284, 4)))
														v63 = m.T0[v62].(func(*base.Module, int32) int32)(m, v55)
														mBase = m.M
														v64 = m.ExcPending
														if v64 != 0 {
															return int32(0)
														} else {
															if v63 != 0 {
																v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 284, 4)))
																v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, l0)
																mBase = m.M
																v75 = m.ExcPending
																if v75 != 0 {
																	return int32(0)
																} else {
																	if v74 != 0 {
																		v90 = F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m, l0, l1)
																		mBase = m.M
																		v91 = m.ExcPending
																		if v91 != 0 {
																			return int32(0)
																		} else {
																			v93 = v90
																			return v93
																		}
																	} else {
																		return int32(0)
																	}
																}
															} else {
																if v51 != 0 {
																	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
																	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 800, 4)))
																	v67 = m.T0[v66].(func(*base.Module, int32) int32)(m, v51)
																	mBase = m.M
																	v68 = m.ExcPending
																	if v68 != 0 {
																		return int32(0)
																	} else {
																		if v67 != 0 {
																			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 284, 4)))
																			v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, l0)
																			mBase = m.M
																			v75 = m.ExcPending
																			if v75 != 0 {
																				return int32(0)
																			} else {
																				if v74 != 0 {
																					v90 = F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m, l0, l1)
																					mBase = m.M
																					v91 = m.ExcPending
																					if v91 != 0 {
																						return int32(0)
																					} else {
																						v93 = v90
																						return v93
																					}
																				} else {
																					return int32(0)
																				}
																			}
																		} else {
																			v69 = F__ZN14Item_bool_func21get_full_func_mm_treeEP15RANGE_OPT_PARAMP10Item_fieldP4Item(m, l0, l1, v55, v51)
																			mBase = m.M
																			v70 = m.ExcPending
																			if v70 != 0 {
																				return int32(0)
																			} else {
																				if v69 != 0 {
																					v93 = v69
																					return v93
																				} else {
																					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 284, 4)))
																					v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, l0)
																					mBase = m.M
																					v75 = m.ExcPending
																					if v75 != 0 {
																						return int32(0)
																					} else {
																						if v74 != 0 {
																							v90 = F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m, l0, l1)
																							mBase = m.M
																							v91 = m.ExcPending
																							if v91 != 0 {
																								return int32(0)
																							} else {
																								v93 = v90
																								return v93
																							}
																						} else {
																							return int32(0)
																						}
																					}
																				}
																			}
																		}
																	}
																} else {
																	v69 = F__ZN14Item_bool_func21get_full_func_mm_treeEP15RANGE_OPT_PARAMP10Item_fieldP4Item(m, l0, l1, v55, v51)
																	mBase = m.M
																	v70 = m.ExcPending
																	if v70 != 0 {
																		return int32(0)
																	} else {
																		if v69 != 0 {
																			v93 = v69
																			return v93
																		} else {
																			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 284, 4)))
																			v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, l0)
																			mBase = m.M
																			v75 = m.ExcPending
																			if v75 != 0 {
																				return int32(0)
																			} else {
																				if v74 != 0 {
																					v90 = F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m, l0, l1)
																					mBase = m.M
																					v91 = m.ExcPending
																					if v91 != 0 {
																						return int32(0)
																					} else {
																						v93 = v90
																						return v93
																					}
																				} else {
																					return int32(0)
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
	}
}
func F__ZN14Item_func_like22propagate_equal_fieldsEP3THDRKN12Value_source7ContextEP10COND_EQUAL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v31 int32
	_ = v31
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	if v10&int32(393216) == int32(131072) {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 888, 4)))
		v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v17
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = int32(18767948)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(0)
			F__ZN9Item_args22propagate_equal_fieldsEP3THDRKN12Value_source7ContextEP10COND_EQUAL(m, l0+int32(84), l1, v7+int32(4), l3)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				m.G0 = v7 + int32(16)
				return l0
			}
		}
	} else {
		m.G0 = v7 + int32(16)
		return l0
	}
}
func F__ZN14Item_func_rand7cleanupEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	v2 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 1))) = uint8(v2)
	v4 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v4)
	v6 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v6)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v8 != 0 {
		v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v9
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
	v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v15 = v13 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v15)
	v17 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v17)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = int64(0)
	return
}
func F__ZN14Item_func_trimD2Ev(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16552532)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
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
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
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
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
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
func F__ZN14Item_func_user13save_in_fieldEP5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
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
	var v29 int32
	_ = v29
	v6 = l0 + int32(28)
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v7 == int32(1) {
		v10 = F__Z17set_field_to_nullP5Field(m, l1)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			v29 = v10
			return v29
		}
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		if v14 != 0 {
			v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 102, 1))))
			v19 = v15 & (v16 ^ int32(-1))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))) = uint8(v19)
		} else {
		}
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 48, 4)))
		v26 = m.T0[v25].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v21, v22, v23)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			v29 = v26
			return v29
		}
	}
}
func F__ZN14Item_func_week7val_intEv(m *base.Module, l0 int32) int64 {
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
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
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
	var v51 int64
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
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
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v178 int64
	_ = v178
	v6 = m.G0
	v8 = v6 - int32(48)
	m.G0 = v8
	v12 = m.G1
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(372))), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1884, 1))))
	if v20&int32(4) != 0 {
		v23 = int32(64)
	} else {
		v23 = int32(32)
	}
	F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v8+int32(8), v15, v17, v23|int32(25165824))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		return int64(0)
	} else {
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4)))
		if v30 == int32(0) {
			v33 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v33)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = int32(1)
			v43 = v8 + int32(8)
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
			if base.Ui32(int32(2)) <= base.Ui32(v44) {
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 132, 4)))
				v51 = m.T0[v50].(func(*base.Module, int32) int64)(m, v48)
				mBase = m.M
				v52 = m.ExcPending
				if v52 != 0 {
					return int64(0)
				} else {
					v56 = base.I32_wrap_i64(v51)
					v57 = int32(7)
					v59 = int32(2)
					v61 = int32(4)
					v65 = v56&v57 ^ v56<<(uint(v59)%32)&v61 ^ v61
					v67 = v8 + int32(44)
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
					v77 = F_calc_daynr(m, v74, v75, v76)
					mBase = m.M
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
					v79 = int32(1)
					v81 = F_calc_daynr(m, v78, v79, v79)
					mBase = m.M
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v82
					v90 = base.I32_rem_s(v81-v65&v79+int32(6), v57)
					v92 = v65 & v61
					v94 = v65 & v59
					v96 = int32(base.Ui32(v94) >> (uint(v79) % 32))
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
					if v97 != v79 {
						v126 = v96
						v127 = v90
						v128 = v81
						v129 = v127 - v128
						if v92 != 0 {
							v136 = base.B2i32(v127 == int32(0))
						} else {
							v136 = base.B2i32(base.Ui32(v127) < base.Ui32(int32(4)))
						}
						if v136 != 0 {
							v137 = v129
						} else {
							v137 = v129 - int32(7)
						}
						v138 = v137 + v77
						if v126 == int32(0) {
							v162 = base.I32_div_u_s(v138, int32(7))
							v169 = v162 + int32(1)
							v174 = v169
						} else {
							if base.Ui32(v138) < base.Ui32(int32(364)) {
								v162 = base.I32_div_u_s(v138, int32(7))
								v169 = v162 + int32(1)
								v174 = v169
							} else {
								v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
								v144 = F_calc_days_in_year(m, v143)
								mBase = m.M
								v147 = base.I32_rem_u_s(v144+v127, int32(7))
								if v92 != 0 {
									v152 = base.B2i32(v147 == int32(0))
								} else {
									v152 = base.B2i32(base.Ui32(v147) < base.Ui32(int32(4)))
								}
								if v152 != int32(1) {
									v162 = base.I32_div_u_s(v138, int32(7))
									v169 = v162 + int32(1)
									v174 = v169
								} else {
									v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
									v156 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v155 + v156
									v174 = v156
								}
							}
						}
					} else {
						v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
						if base.Ui32(int32(7)-v90) < base.Ui32(v100) {
							v126 = v96
							v127 = v90
							v128 = v81
							v129 = v127 - v128
							if v92 != 0 {
								v136 = base.B2i32(v127 == int32(0))
							} else {
								v136 = base.B2i32(base.Ui32(v127) < base.Ui32(int32(4)))
							}
							if v136 != 0 {
								v137 = v129
							} else {
								v137 = v129 - int32(7)
							}
							v138 = v137 + v77
							if v126 == int32(0) {
								v162 = base.I32_div_u_s(v138, int32(7))
								v169 = v162 + int32(1)
								v174 = v169
							} else {
								if base.Ui32(v138) < base.Ui32(int32(364)) {
									v162 = base.I32_div_u_s(v138, int32(7))
									v169 = v162 + int32(1)
									v174 = v169
								} else {
									v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
									v144 = F_calc_days_in_year(m, v143)
									mBase = m.M
									v147 = base.I32_rem_u_s(v144+v127, int32(7))
									if v92 != 0 {
										v152 = base.B2i32(v147 == int32(0))
									} else {
										v152 = base.B2i32(base.Ui32(v147) < base.Ui32(int32(4)))
									}
									if v152 != int32(1) {
										v162 = base.I32_div_u_s(v138, int32(7))
										v169 = v162 + int32(1)
										v174 = v169
									} else {
										v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
										v156 = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v155 + v156
										v174 = v156
									}
								}
							}
						} else {
							if v94 == int32(0) {
								v106 = int32(0)
								if v92 != 0 {
									v111 = base.B2i32(v90 == v106)
								} else {
									v111 = base.B2i32(base.Ui32(v90) < base.Ui32(int32(4)))
								}
								if v111 != int32(1) {
									v169 = v106
									v174 = v169
								} else {
									v114 = int32(1)
									v115 = v82 - v114
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v115
									v117 = F_calc_days_in_year(m, v115)
									mBase = m.M
									v123 = base.I32_rem_u_s(v90-v117+int32(371), int32(7))
									v126 = v114
									v127 = v123
									v128 = v81 - v117
									v129 = v127 - v128
									if v92 != 0 {
										v136 = base.B2i32(v127 == int32(0))
									} else {
										v136 = base.B2i32(base.Ui32(v127) < base.Ui32(int32(4)))
									}
									if v136 != 0 {
										v137 = v129
									} else {
										v137 = v129 - int32(7)
									}
									v138 = v137 + v77
									if v126 == int32(0) {
										v162 = base.I32_div_u_s(v138, int32(7))
										v169 = v162 + int32(1)
										v174 = v169
									} else {
										if base.Ui32(v138) < base.Ui32(int32(364)) {
											v162 = base.I32_div_u_s(v138, int32(7))
											v169 = v162 + int32(1)
											v174 = v169
										} else {
											v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
											v144 = F_calc_days_in_year(m, v143)
											mBase = m.M
											v147 = base.I32_rem_u_s(v144+v127, int32(7))
											if v92 != 0 {
												v152 = base.B2i32(v147 == int32(0))
											} else {
												v152 = base.B2i32(base.Ui32(v147) < base.Ui32(int32(4)))
											}
											if v152 != int32(1) {
												v162 = base.I32_div_u_s(v138, int32(7))
												v169 = v162 + int32(1)
												v174 = v169
											} else {
												v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
												v156 = int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v155 + v156
												v174 = v156
											}
										}
									}
								}
							} else {
								v114 = int32(1)
								v115 = v82 - v114
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v115
								v117 = F_calc_days_in_year(m, v115)
								mBase = m.M
								v123 = base.I32_rem_u_s(v90-v117+int32(371), int32(7))
								v126 = v114
								v127 = v123
								v128 = v81 - v117
								v129 = v127 - v128
								if v92 != 0 {
									v136 = base.B2i32(v127 == int32(0))
								} else {
									v136 = base.B2i32(base.Ui32(v127) < base.Ui32(int32(4)))
								}
								if v136 != 0 {
									v137 = v129
								} else {
									v137 = v129 - int32(7)
								}
								v138 = v137 + v77
								if v126 == int32(0) {
									v162 = base.I32_div_u_s(v138, int32(7))
									v169 = v162 + int32(1)
									v174 = v169
								} else {
									if base.Ui32(v138) < base.Ui32(int32(364)) {
										v162 = base.I32_div_u_s(v138, int32(7))
										v169 = v162 + int32(1)
										v174 = v169
									} else {
										v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
										v144 = F_calc_days_in_year(m, v143)
										mBase = m.M
										v147 = base.I32_rem_u_s(v144+v127, int32(7))
										if v92 != 0 {
											v152 = base.B2i32(v147 == int32(0))
										} else {
											v152 = base.B2i32(base.Ui32(v147) < base.Ui32(int32(4)))
										}
										if v152 != int32(1) {
											v162 = base.I32_div_u_s(v138, int32(7))
											v169 = v162 + int32(1)
											v174 = v169
										} else {
											v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
											v156 = int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v155 + v156
											v174 = v156
										}
									}
								}
							}
						}
					}
					v178 = base.I64_extend_i32_u(v174)
					m.G0 = v8 + int32(48)
					return v178
				}
			} else {
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2276, 4)))
				v56 = v54
				v57 = int32(7)
				v59 = int32(2)
				v61 = int32(4)
				v65 = v56&v57 ^ v56<<(uint(v59)%32)&v61 ^ v61
				v67 = v8 + int32(44)
				v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
				v77 = F_calc_daynr(m, v74, v75, v76)
				mBase = m.M
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
				v79 = int32(1)
				v81 = F_calc_daynr(m, v78, v79, v79)
				mBase = m.M
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v82
				v90 = base.I32_rem_s(v81-v65&v79+int32(6), v57)
				v92 = v65 & v61
				v94 = v65 & v59
				v96 = int32(base.Ui32(v94) >> (uint(v79) % 32))
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
				if v97 != v79 {
					v126 = v96
					v127 = v90
					v128 = v81
					v129 = v127 - v128
					if v92 != 0 {
						v136 = base.B2i32(v127 == int32(0))
					} else {
						v136 = base.B2i32(base.Ui32(v127) < base.Ui32(int32(4)))
					}
					if v136 != 0 {
						v137 = v129
					} else {
						v137 = v129 - int32(7)
					}
					v138 = v137 + v77
					if v126 == int32(0) {
						v162 = base.I32_div_u_s(v138, int32(7))
						v169 = v162 + int32(1)
						v174 = v169
					} else {
						if base.Ui32(v138) < base.Ui32(int32(364)) {
							v162 = base.I32_div_u_s(v138, int32(7))
							v169 = v162 + int32(1)
							v174 = v169
						} else {
							v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
							v144 = F_calc_days_in_year(m, v143)
							mBase = m.M
							v147 = base.I32_rem_u_s(v144+v127, int32(7))
							if v92 != 0 {
								v152 = base.B2i32(v147 == int32(0))
							} else {
								v152 = base.B2i32(base.Ui32(v147) < base.Ui32(int32(4)))
							}
							if v152 != int32(1) {
								v162 = base.I32_div_u_s(v138, int32(7))
								v169 = v162 + int32(1)
								v174 = v169
							} else {
								v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
								v156 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v155 + v156
								v174 = v156
							}
						}
					}
				} else {
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
					if base.Ui32(int32(7)-v90) < base.Ui32(v100) {
						v126 = v96
						v127 = v90
						v128 = v81
						v129 = v127 - v128
						if v92 != 0 {
							v136 = base.B2i32(v127 == int32(0))
						} else {
							v136 = base.B2i32(base.Ui32(v127) < base.Ui32(int32(4)))
						}
						if v136 != 0 {
							v137 = v129
						} else {
							v137 = v129 - int32(7)
						}
						v138 = v137 + v77
						if v126 == int32(0) {
							v162 = base.I32_div_u_s(v138, int32(7))
							v169 = v162 + int32(1)
							v174 = v169
						} else {
							if base.Ui32(v138) < base.Ui32(int32(364)) {
								v162 = base.I32_div_u_s(v138, int32(7))
								v169 = v162 + int32(1)
								v174 = v169
							} else {
								v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
								v144 = F_calc_days_in_year(m, v143)
								mBase = m.M
								v147 = base.I32_rem_u_s(v144+v127, int32(7))
								if v92 != 0 {
									v152 = base.B2i32(v147 == int32(0))
								} else {
									v152 = base.B2i32(base.Ui32(v147) < base.Ui32(int32(4)))
								}
								if v152 != int32(1) {
									v162 = base.I32_div_u_s(v138, int32(7))
									v169 = v162 + int32(1)
									v174 = v169
								} else {
									v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
									v156 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v155 + v156
									v174 = v156
								}
							}
						}
					} else {
						if v94 == int32(0) {
							v106 = int32(0)
							if v92 != 0 {
								v111 = base.B2i32(v90 == v106)
							} else {
								v111 = base.B2i32(base.Ui32(v90) < base.Ui32(int32(4)))
							}
							if v111 != int32(1) {
								v169 = v106
								v174 = v169
							} else {
								v114 = int32(1)
								v115 = v82 - v114
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v115
								v117 = F_calc_days_in_year(m, v115)
								mBase = m.M
								v123 = base.I32_rem_u_s(v90-v117+int32(371), int32(7))
								v126 = v114
								v127 = v123
								v128 = v81 - v117
								v129 = v127 - v128
								if v92 != 0 {
									v136 = base.B2i32(v127 == int32(0))
								} else {
									v136 = base.B2i32(base.Ui32(v127) < base.Ui32(int32(4)))
								}
								if v136 != 0 {
									v137 = v129
								} else {
									v137 = v129 - int32(7)
								}
								v138 = v137 + v77
								if v126 == int32(0) {
									v162 = base.I32_div_u_s(v138, int32(7))
									v169 = v162 + int32(1)
									v174 = v169
								} else {
									if base.Ui32(v138) < base.Ui32(int32(364)) {
										v162 = base.I32_div_u_s(v138, int32(7))
										v169 = v162 + int32(1)
										v174 = v169
									} else {
										v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
										v144 = F_calc_days_in_year(m, v143)
										mBase = m.M
										v147 = base.I32_rem_u_s(v144+v127, int32(7))
										if v92 != 0 {
											v152 = base.B2i32(v147 == int32(0))
										} else {
											v152 = base.B2i32(base.Ui32(v147) < base.Ui32(int32(4)))
										}
										if v152 != int32(1) {
											v162 = base.I32_div_u_s(v138, int32(7))
											v169 = v162 + int32(1)
											v174 = v169
										} else {
											v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
											v156 = int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v155 + v156
											v174 = v156
										}
									}
								}
							}
						} else {
							v114 = int32(1)
							v115 = v82 - v114
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v115
							v117 = F_calc_days_in_year(m, v115)
							mBase = m.M
							v123 = base.I32_rem_u_s(v90-v117+int32(371), int32(7))
							v126 = v114
							v127 = v123
							v128 = v81 - v117
							v129 = v127 - v128
							if v92 != 0 {
								v136 = base.B2i32(v127 == int32(0))
							} else {
								v136 = base.B2i32(base.Ui32(v127) < base.Ui32(int32(4)))
							}
							if v136 != 0 {
								v137 = v129
							} else {
								v137 = v129 - int32(7)
							}
							v138 = v137 + v77
							if v126 == int32(0) {
								v162 = base.I32_div_u_s(v138, int32(7))
								v169 = v162 + int32(1)
								v174 = v169
							} else {
								if base.Ui32(v138) < base.Ui32(int32(364)) {
									v162 = base.I32_div_u_s(v138, int32(7))
									v169 = v162 + int32(1)
									v174 = v169
								} else {
									v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
									v144 = F_calc_days_in_year(m, v143)
									mBase = m.M
									v147 = base.I32_rem_u_s(v144+v127, int32(7))
									if v92 != 0 {
										v152 = base.B2i32(v147 == int32(0))
									} else {
										v152 = base.B2i32(base.Ui32(v147) < base.Ui32(int32(4)))
									}
									if v152 != int32(1) {
										v162 = base.I32_div_u_s(v138, int32(7))
										v169 = v162 + int32(1)
										v174 = v169
									} else {
										v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
										v156 = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v155 + v156
										v174 = v156
									}
								}
							}
						}
					}
				}
				v178 = base.I64_extend_i32_u(v174)
				m.G0 = v8 + int32(48)
				return v178
			}
		} else {
			v38 = base.B2i32(v30 != int32(1))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v38)
			if v30 != int32(1) {
				v178 = int64(0)
				m.G0 = v8 + int32(48)
				return v178
			} else {
				v43 = v8 + int32(8)
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
				if base.Ui32(int32(2)) <= base.Ui32(v44) {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 132, 4)))
					v51 = m.T0[v50].(func(*base.Module, int32) int64)(m, v48)
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						return int64(0)
					} else {
						v56 = base.I32_wrap_i64(v51)
						v57 = int32(7)
						v59 = int32(2)
						v61 = int32(4)
						v65 = v56&v57 ^ v56<<(uint(v59)%32)&v61 ^ v61
						v67 = v8 + int32(44)
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
						v77 = F_calc_daynr(m, v74, v75, v76)
						mBase = m.M
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
						v79 = int32(1)
						v81 = F_calc_daynr(m, v78, v79, v79)
						mBase = m.M
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v82
						v90 = base.I32_rem_s(v81-v65&v79+int32(6), v57)
						v92 = v65 & v61
						v94 = v65 & v59
						v96 = int32(base.Ui32(v94) >> (uint(v79) % 32))
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
						if v97 != v79 {
							v126 = v96
							v127 = v90
							v128 = v81
							v129 = v127 - v128
							if v92 != 0 {
								v136 = base.B2i32(v127 == int32(0))
							} else {
								v136 = base.B2i32(base.Ui32(v127) < base.Ui32(int32(4)))
							}
							if v136 != 0 {
								v137 = v129
							} else {
								v137 = v129 - int32(7)
							}
							v138 = v137 + v77
							if v126 == int32(0) {
								v162 = base.I32_div_u_s(v138, int32(7))
								v169 = v162 + int32(1)
								v174 = v169
							} else {
								if base.Ui32(v138) < base.Ui32(int32(364)) {
									v162 = base.I32_div_u_s(v138, int32(7))
									v169 = v162 + int32(1)
									v174 = v169
								} else {
									v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
									v144 = F_calc_days_in_year(m, v143)
									mBase = m.M
									v147 = base.I32_rem_u_s(v144+v127, int32(7))
									if v92 != 0 {
										v152 = base.B2i32(v147 == int32(0))
									} else {
										v152 = base.B2i32(base.Ui32(v147) < base.Ui32(int32(4)))
									}
									if v152 != int32(1) {
										v162 = base.I32_div_u_s(v138, int32(7))
										v169 = v162 + int32(1)
										v174 = v169
									} else {
										v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
										v156 = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v155 + v156
										v174 = v156
									}
								}
							}
						} else {
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
							if base.Ui32(int32(7)-v90) < base.Ui32(v100) {
								v126 = v96
								v127 = v90
								v128 = v81
								v129 = v127 - v128
								if v92 != 0 {
									v136 = base.B2i32(v127 == int32(0))
								} else {
									v136 = base.B2i32(base.Ui32(v127) < base.Ui32(int32(4)))
								}
								if v136 != 0 {
									v137 = v129
								} else {
									v137 = v129 - int32(7)
								}
								v138 = v137 + v77
								if v126 == int32(0) {
									v162 = base.I32_div_u_s(v138, int32(7))
									v169 = v162 + int32(1)
									v174 = v169
								} else {
									if base.Ui32(v138) < base.Ui32(int32(364)) {
										v162 = base.I32_div_u_s(v138, int32(7))
										v169 = v162 + int32(1)
										v174 = v169
									} else {
										v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
										v144 = F_calc_days_in_year(m, v143)
										mBase = m.M
										v147 = base.I32_rem_u_s(v144+v127, int32(7))
										if v92 != 0 {
											v152 = base.B2i32(v147 == int32(0))
										} else {
											v152 = base.B2i32(base.Ui32(v147) < base.Ui32(int32(4)))
										}
										if v152 != int32(1) {
											v162 = base.I32_div_u_s(v138, int32(7))
											v169 = v162 + int32(1)
											v174 = v169
										} else {
											v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
											v156 = int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v155 + v156
											v174 = v156
										}
									}
								}
							} else {
								if v94 == int32(0) {
									v106 = int32(0)
									if v92 != 0 {
										v111 = base.B2i32(v90 == v106)
									} else {
										v111 = base.B2i32(base.Ui32(v90) < base.Ui32(int32(4)))
									}
									if v111 != int32(1) {
										v169 = v106
										v174 = v169
									} else {
										v114 = int32(1)
										v115 = v82 - v114
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v115
										v117 = F_calc_days_in_year(m, v115)
										mBase = m.M
										v123 = base.I32_rem_u_s(v90-v117+int32(371), int32(7))
										v126 = v114
										v127 = v123
										v128 = v81 - v117
										v129 = v127 - v128
										if v92 != 0 {
											v136 = base.B2i32(v127 == int32(0))
										} else {
											v136 = base.B2i32(base.Ui32(v127) < base.Ui32(int32(4)))
										}
										if v136 != 0 {
											v137 = v129
										} else {
											v137 = v129 - int32(7)
										}
										v138 = v137 + v77
										if v126 == int32(0) {
											v162 = base.I32_div_u_s(v138, int32(7))
											v169 = v162 + int32(1)
											v174 = v169
										} else {
											if base.Ui32(v138) < base.Ui32(int32(364)) {
												v162 = base.I32_div_u_s(v138, int32(7))
												v169 = v162 + int32(1)
												v174 = v169
											} else {
												v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
												v144 = F_calc_days_in_year(m, v143)
												mBase = m.M
												v147 = base.I32_rem_u_s(v144+v127, int32(7))
												if v92 != 0 {
													v152 = base.B2i32(v147 == int32(0))
												} else {
													v152 = base.B2i32(base.Ui32(v147) < base.Ui32(int32(4)))
												}
												if v152 != int32(1) {
													v162 = base.I32_div_u_s(v138, int32(7))
													v169 = v162 + int32(1)
													v174 = v169
												} else {
													v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
													v156 = int32(1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v155 + v156
													v174 = v156
												}
											}
										}
									}
								} else {
									v114 = int32(1)
									v115 = v82 - v114
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v115
									v117 = F_calc_days_in_year(m, v115)
									mBase = m.M
									v123 = base.I32_rem_u_s(v90-v117+int32(371), int32(7))
									v126 = v114
									v127 = v123
									v128 = v81 - v117
									v129 = v127 - v128
									if v92 != 0 {
										v136 = base.B2i32(v127 == int32(0))
									} else {
										v136 = base.B2i32(base.Ui32(v127) < base.Ui32(int32(4)))
									}
									if v136 != 0 {
										v137 = v129
									} else {
										v137 = v129 - int32(7)
									}
									v138 = v137 + v77
									if v126 == int32(0) {
										v162 = base.I32_div_u_s(v138, int32(7))
										v169 = v162 + int32(1)
										v174 = v169
									} else {
										if base.Ui32(v138) < base.Ui32(int32(364)) {
											v162 = base.I32_div_u_s(v138, int32(7))
											v169 = v162 + int32(1)
											v174 = v169
										} else {
											v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
											v144 = F_calc_days_in_year(m, v143)
											mBase = m.M
											v147 = base.I32_rem_u_s(v144+v127, int32(7))
											if v92 != 0 {
												v152 = base.B2i32(v147 == int32(0))
											} else {
												v152 = base.B2i32(base.Ui32(v147) < base.Ui32(int32(4)))
											}
											if v152 != int32(1) {
												v162 = base.I32_div_u_s(v138, int32(7))
												v169 = v162 + int32(1)
												v174 = v169
											} else {
												v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
												v156 = int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v155 + v156
												v174 = v156
											}
										}
									}
								}
							}
						}
						v178 = base.I64_extend_i32_u(v174)
						m.G0 = v8 + int32(48)
						return v178
					}
				} else {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2276, 4)))
					v56 = v54
					v57 = int32(7)
					v59 = int32(2)
					v61 = int32(4)
					v65 = v56&v57 ^ v56<<(uint(v59)%32)&v61 ^ v61
					v67 = v8 + int32(44)
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
					v77 = F_calc_daynr(m, v74, v75, v76)
					mBase = m.M
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
					v79 = int32(1)
					v81 = F_calc_daynr(m, v78, v79, v79)
					mBase = m.M
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v82
					v90 = base.I32_rem_s(v81-v65&v79+int32(6), v57)
					v92 = v65 & v61
					v94 = v65 & v59
					v96 = int32(base.Ui32(v94) >> (uint(v79) % 32))
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
					if v97 != v79 {
						v126 = v96
						v127 = v90
						v128 = v81
						v129 = v127 - v128
						if v92 != 0 {
							v136 = base.B2i32(v127 == int32(0))
						} else {
							v136 = base.B2i32(base.Ui32(v127) < base.Ui32(int32(4)))
						}
						if v136 != 0 {
							v137 = v129
						} else {
							v137 = v129 - int32(7)
						}
						v138 = v137 + v77
						if v126 == int32(0) {
							v162 = base.I32_div_u_s(v138, int32(7))
							v169 = v162 + int32(1)
							v174 = v169
						} else {
							if base.Ui32(v138) < base.Ui32(int32(364)) {
								v162 = base.I32_div_u_s(v138, int32(7))
								v169 = v162 + int32(1)
								v174 = v169
							} else {
								v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
								v144 = F_calc_days_in_year(m, v143)
								mBase = m.M
								v147 = base.I32_rem_u_s(v144+v127, int32(7))
								if v92 != 0 {
									v152 = base.B2i32(v147 == int32(0))
								} else {
									v152 = base.B2i32(base.Ui32(v147) < base.Ui32(int32(4)))
								}
								if v152 != int32(1) {
									v162 = base.I32_div_u_s(v138, int32(7))
									v169 = v162 + int32(1)
									v174 = v169
								} else {
									v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
									v156 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v155 + v156
									v174 = v156
								}
							}
						}
					} else {
						v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
						if base.Ui32(int32(7)-v90) < base.Ui32(v100) {
							v126 = v96
							v127 = v90
							v128 = v81
							v129 = v127 - v128
							if v92 != 0 {
								v136 = base.B2i32(v127 == int32(0))
							} else {
								v136 = base.B2i32(base.Ui32(v127) < base.Ui32(int32(4)))
							}
							if v136 != 0 {
								v137 = v129
							} else {
								v137 = v129 - int32(7)
							}
							v138 = v137 + v77
							if v126 == int32(0) {
								v162 = base.I32_div_u_s(v138, int32(7))
								v169 = v162 + int32(1)
								v174 = v169
							} else {
								if base.Ui32(v138) < base.Ui32(int32(364)) {
									v162 = base.I32_div_u_s(v138, int32(7))
									v169 = v162 + int32(1)
									v174 = v169
								} else {
									v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
									v144 = F_calc_days_in_year(m, v143)
									mBase = m.M
									v147 = base.I32_rem_u_s(v144+v127, int32(7))
									if v92 != 0 {
										v152 = base.B2i32(v147 == int32(0))
									} else {
										v152 = base.B2i32(base.Ui32(v147) < base.Ui32(int32(4)))
									}
									if v152 != int32(1) {
										v162 = base.I32_div_u_s(v138, int32(7))
										v169 = v162 + int32(1)
										v174 = v169
									} else {
										v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
										v156 = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v155 + v156
										v174 = v156
									}
								}
							}
						} else {
							if v94 == int32(0) {
								v106 = int32(0)
								if v92 != 0 {
									v111 = base.B2i32(v90 == v106)
								} else {
									v111 = base.B2i32(base.Ui32(v90) < base.Ui32(int32(4)))
								}
								if v111 != int32(1) {
									v169 = v106
									v174 = v169
								} else {
									v114 = int32(1)
									v115 = v82 - v114
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v115
									v117 = F_calc_days_in_year(m, v115)
									mBase = m.M
									v123 = base.I32_rem_u_s(v90-v117+int32(371), int32(7))
									v126 = v114
									v127 = v123
									v128 = v81 - v117
									v129 = v127 - v128
									if v92 != 0 {
										v136 = base.B2i32(v127 == int32(0))
									} else {
										v136 = base.B2i32(base.Ui32(v127) < base.Ui32(int32(4)))
									}
									if v136 != 0 {
										v137 = v129
									} else {
										v137 = v129 - int32(7)
									}
									v138 = v137 + v77
									if v126 == int32(0) {
										v162 = base.I32_div_u_s(v138, int32(7))
										v169 = v162 + int32(1)
										v174 = v169
									} else {
										if base.Ui32(v138) < base.Ui32(int32(364)) {
											v162 = base.I32_div_u_s(v138, int32(7))
											v169 = v162 + int32(1)
											v174 = v169
										} else {
											v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
											v144 = F_calc_days_in_year(m, v143)
											mBase = m.M
											v147 = base.I32_rem_u_s(v144+v127, int32(7))
											if v92 != 0 {
												v152 = base.B2i32(v147 == int32(0))
											} else {
												v152 = base.B2i32(base.Ui32(v147) < base.Ui32(int32(4)))
											}
											if v152 != int32(1) {
												v162 = base.I32_div_u_s(v138, int32(7))
												v169 = v162 + int32(1)
												v174 = v169
											} else {
												v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
												v156 = int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v155 + v156
												v174 = v156
											}
										}
									}
								}
							} else {
								v114 = int32(1)
								v115 = v82 - v114
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v115
								v117 = F_calc_days_in_year(m, v115)
								mBase = m.M
								v123 = base.I32_rem_u_s(v90-v117+int32(371), int32(7))
								v126 = v114
								v127 = v123
								v128 = v81 - v117
								v129 = v127 - v128
								if v92 != 0 {
									v136 = base.B2i32(v127 == int32(0))
								} else {
									v136 = base.B2i32(base.Ui32(v127) < base.Ui32(int32(4)))
								}
								if v136 != 0 {
									v137 = v129
								} else {
									v137 = v129 - int32(7)
								}
								v138 = v137 + v77
								if v126 == int32(0) {
									v162 = base.I32_div_u_s(v138, int32(7))
									v169 = v162 + int32(1)
									v174 = v169
								} else {
									if base.Ui32(v138) < base.Ui32(int32(364)) {
										v162 = base.I32_div_u_s(v138, int32(7))
										v169 = v162 + int32(1)
										v174 = v169
									} else {
										v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
										v144 = F_calc_days_in_year(m, v143)
										mBase = m.M
										v147 = base.I32_rem_u_s(v144+v127, int32(7))
										if v92 != 0 {
											v152 = base.B2i32(v147 == int32(0))
										} else {
											v152 = base.B2i32(base.Ui32(v147) < base.Ui32(int32(4)))
										}
										if v152 != int32(1) {
											v162 = base.I32_div_u_s(v138, int32(7))
											v169 = v162 + int32(1)
											v174 = v169
										} else {
											v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
											v156 = int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v155 + v156
											v174 = v156
										}
									}
								}
							}
						}
					}
					v178 = base.I64_extend_i32_u(v174)
					m.G0 = v8 + int32(48)
					return v178
				}
			}
		}
	}
}
func F__ZN14Item_func_year16val_int_endpointEbPb(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v38, v38__h uint64
	_, _ = v38, v38__h
	var v42 int32
	_ = v42
	var v44 int64
	_ = v44
	var v45 int64
	_ = v45
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	v13 = m.G1
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(372))), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v20 = F__ZN22Datetime_from_temporalC2EP3THDP4Item16date_conv_mode_t(m, v9+int32(12), v16, v18, int32(0))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int64(0)
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 4)))
		v26 = base.B2i32(v24 != int32(1))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v26)
		if v26 == int32(0) {
			if l1 != 0 {
				v42 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v42)
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
				if v31 != int32(1) {
					v42 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v42)
				} else {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
					if v34 != int32(1) {
						v42 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v42)
					} else {
						v38, v38__h = base.Simd_p_v128_load(m, v20, int32(12))
						if base.Simd_p_v128_any_true(v38, v38__h) == int32(0) {
						} else {
							v42 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v42)
						}
					}
				}
			}
			v44 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))))
			v45 = v44
		} else {
			v45 = int64(-9223372036854775807 - 1)
		}
		m.G0 = v9 + int32(48)
		return v45
	}
}
func F__ZN14Item_subselect12is_expensiveEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 float64
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 float64
	_ = v51
	var v52 float64
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 float64
	_ = v58
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	v2 = int32(0)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 1))))
	if v6 == v2 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v72
L2:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, v9)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v19 != 0 {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	return int32(0)
L6:
	;
	if v12 != 0 {
		v72 = v2
		goto L1
	} else {
		goto L7
	}
L7:
	;
	goto L4
L8:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 1))) = uint8(v69)
	v72 = v69
	goto L1
L9:
	;
	v30 = v18
	v31 = float64(0)
	v32 = int32(1)
	goto L15
L10:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 144, 4)))
	if v20 == int32(0) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 784, 4)))
	if v23 != 0 {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	if v24 != 0 {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v69 = int32(0)
	goto L8
L14:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 2104, 8)))
	v69 = base.F64_gt(v58, base.F64_convert_i64_u(v61))
	goto L8
L15:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 144, 4)))
	if v34 == int32(0) {
		v69 = int32(1)
		goto L8
	} else {
		goto L17
	}
L16:
	;
	if v32 != 0 {
		v69 = int32(0)
		goto L8
	} else {
		goto L26
	}
L17:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 880, 4)))
	if v38 != int32(3) {
		v69 = int32(1)
		goto L8
	} else {
		goto L18
	}
L18:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 784, 4)))
	if v41 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	if v55 != 0 {
		v30 = v55
		goto L15
	} else {
		goto L25
	}
L20:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 872, 4)))
	if v44 != 0 {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	if v46 == int32(0) {
		v69 = int32(1)
		goto L8
	} else {
		goto L22
	}
L22:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
	if v50 != 0 {
		v69 = int32(1)
		goto L8
	} else {
		goto L23
	}
L23:
	;
	v51 = F__ZN4JOIN17get_examined_rowsEv(m, v34)
	mBase = m.M
	v52 = base.F64_add(v31, v51)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	if v54 != 0 {
		v30 = v54
		v31 = v52
		v32 = int32(0)
		goto L15
	} else {
		goto L24
	}
L24:
	;
	v58 = v52
	goto L14
L25:
	;
	goto L16
L26:
	;
	v58 = v31
	goto L14
}
func F__ZN14Item_subselect18fix_length_and_decEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32, int32) int32)(m, v2, int32(0))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZN14Item_subselect25check_vcol_func_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	v4 = int32(32)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v6 | v4
	if base.Ui32(v6) < base.Ui32(v4) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(8859804)
	} else {
	}
	return int32(0)
}
func F__ZN14Item_subselect30update_table_bitmaps_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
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
	v20 = int64(4294967796)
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

package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13Item_cond_and14add_key_fieldsEP4JOINPP9KEY_FIELDPjyPP14SARGABLE_PARAM(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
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
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	if v10 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v14 = v10
	v21 = v9
	goto L3
L3:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 316, 4)))
	m.T0[v23].(func(*base.Module, int32, int32, int32, int32, int64, int32))(m, v14, l1, l2, l3, l4, l5)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v13 == v28 {
		goto L1
	} else {
		goto L8
	}
L5:
	;
	return
L6:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	if v27 != 0 {
		v14 = v27
		v21 = v26
		goto L3
	} else {
		goto L7
	}
L7:
	;
	goto L4
L8:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v37 = v13
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(12))), 0, 4))) = v30
	v43 = v37 + int32(32)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v43 != v44 {
		v37 = v43
		goto L9
	} else {
		goto L11
	}
L10:
	;
	goto L1
L11:
	;
	goto L10
}
func F__ZN13Item_cond_and26mark_as_condition_AND_partEP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) {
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
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v5 = v4
	goto L1
L1:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	if v8 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	return
L3:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 828, 4)))
	m.T0[v10].(func(*base.Module, int32, int32))(m, v8, l1)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	goto L2
L6:
	;
	return
L7:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v5 = v13
	goto L1
}
func F__ZN13Item_cond_and8val_boolEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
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
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	v2 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v2)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	if v8 == v2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(1)
L2:
	;
	goto L3
L3:
	;
	v14 = v8
	v15 = v7
	goto L5
L4:
	;
	return v40
L5:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 172, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, v14)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	v40 = base.B2i32(v35 == int32(0))
	goto L4
L7:
	;
	return int32(0)
L8:
	;
	if v19 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 1))))
	if v25&int32(64) != 0 {
		v40 = v2
		goto L4
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	if v34 != 0 {
		v14 = v34
		v15 = v33
		goto L5
	} else {
		goto L14
	}
L12:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 74, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v28)
	if v28 != int32(1) {
		v40 = v2
		goto L4
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	goto L6
}
func F__ZN13Item_datefunc11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v32 int32
	_ = v32
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v39, v39__h uint64
	_, _ = v39, v39__h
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
	var v57 int64
	_ = v57
	var v58 int32
	_ = v58
	var v61 int64
	_ = v61
	var v62 int64
	_ = v62
	var v63 int64
	_ = v63
	var v64 int64
	_ = v64
	var v73 int64
	_ = v73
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
	var v87 int32
	_ = v87
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	v5 = m.G0
	v7 = v5 - int32(80)
	m.G0 = v7
	v11 = m.G1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(372))), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1880, 4)))
	F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v7+int32(44), v14, l0, v15&int32(58720256)|int32(32))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4)))
		if v24 == int32(1) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4))) = int32(0)
			v29, v29__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v7, int32(56), v29, v29__h)
		} else {
		}
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4))) = v32
		base.Simd_p_fx128(m, v7)
		if v32 == int32(0) {
			v45 = v7 + int32(8)
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
			v51 = int32(100)
			v57 = base.I64_extend_i32_u(v48 + (v49+v50*v51)*v51)
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 32, 4)))
			if int32(0) < v58 {
				v61 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 20, 4))))
				v62 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 4))))
				v63 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4))))
				v64 = int64(100)
				v73 = v61 + (v62+(v63+v57*v64)*v64)*v64
			} else {
				v73 = v57
			}
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 24, 4)))
			v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 28, 1))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(9)
			v81 = F_longlong2decimal(m, v73, l1)
			mBase = m.M
			if v74 != 0 {
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v87 = base.I32_div_s(v83-int32(1), int32(9))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+v87<<(uint(int32(2))%32)+int32(4))), 0, 4))) = v74 * int32(1000)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(6)
			} else {
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v75&int32(255) != int32(0)))
			v111 = l1
		} else {
			v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			v104 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4))) = v104
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v104)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
			v111 = v104
		}
		m.G0 = v7 + int32(80)
		return v111
	}
}
func F__ZN13Item_func_kdf18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v20 int64
	_ = v20
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(int32(5)) <= base.Ui32(v5) {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 284, 4)))
		v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, v9)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			if v12 != 0 {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 132, 4)))
				v20 = m.T0[v19].(func(*base.Module, int32) int64)(m, v17)
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return int32(0)
				} else {
					if v20&int64(7) == int64(0) {
						v28 = base.I32_wrap_i64(v20)
					} else {
						v28 = int32(0)
					}
					if base.Ui64(v20-int64(1)) < base.Ui64(int64(65536)) {
						v34 = v28
					} else {
						v34 = int32(0)
					}
					v49 = v34
					v51 = int32(base.Ui32(v49) >> (uint(int32(3)) % 32))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v51
					if v51 != 0 {
						v54 = v51
					} else {
						v54 = int32(32)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v54
					v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
					v58 = v56 | int32(1)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v58)
					return int32(0)
				}
			} else {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
				if base.Ui32(int32(4)) < base.Ui32(v36) {
					v49 = int32(0)
				} else {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2308, 4)))
					v42 = base.I32_rem_u_s(v40, int32(3))
					v49 = v42<<(uint(int32(6))%32) + int32(128)
				}
				v51 = int32(base.Ui32(v49) >> (uint(int32(3)) % 32))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v51
				if v51 != 0 {
					v54 = v51
				} else {
					v54 = int32(32)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v54
				v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
				v58 = v56 | int32(1)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v58)
				return int32(0)
			}
		}
	} else {
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2308, 4)))
		v42 = base.I32_rem_u_s(v40, int32(3))
		v49 = v42<<(uint(int32(6))%32) + int32(128)
		v51 = int32(base.Ui32(v49) >> (uint(int32(3)) % 32))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v51
		if v51 != 0 {
			v54 = v51
		} else {
			v54 = int32(32)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v54
		v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
		v58 = v56 | int32(1)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v58)
		return int32(0)
	}
}
func F__ZN13Item_func_mod6int_opEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int64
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
	var v22 int64
	_ = v22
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
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v57 int64
	_ = v57
	var v62 int64
	_ = v62
	var v64 int64
	_ = v64
	var v69 int64
	_ = v69
	var v70 int64
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v82 int64
	_ = v82
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v107 int64
	_ = v107
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32) int64)(m, v10)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int64(0)
	} else {
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 10, 1))))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 132, 4)))
		v22 = m.T0[v21].(func(*base.Module, int32) int64)(m, v19)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int64(0)
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
			v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 74, 1))))
			if v26 == int32(0) {
				v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10, 1))))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
				v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 74, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v31)
				if v31 != 0 {
					v107 = int64(0)
					return v107
				} else {
					if v22 == int64(0) {
						v35 = m.G1
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(372))), 0, 4)))
						v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1883, 1))))
						if v39&int32(4) != 0 {
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2516, 4)))
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 1460, 4)))
							F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v38, int32(1), int32(1365), v46)
							mBase = m.M
							v48 = m.ExcPending
							if v48 != 0 {
								return int64(0)
							} else {
								v49 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v49)
								v107 = int64(0)
								return v107
							}
						} else {
							v49 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v49)
							v107 = int64(0)
							return v107
						}
					} else {
						v57 = v13 >> (uint(int64(63)) % 64)
						if v17&int32(1) != 0 {
							v62 = v13
						} else {
							v62 = v13 ^ v57 - v57
						}
						v64 = v22 >> (uint(int64(63)) % 64)
						if v29&int32(1) != 0 {
							v69 = v22
						} else {
							v69 = v22 ^ v64 - v64
						}
						v70 = base.I64_rem_u_s(v62, v69)
						v73 = (v17 ^ int32(-1)) & base.B2i32(v13 < int64(0)) & base.B2i32(v70 != int64(0))
						v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
						if v74 == int32(1) {
							if v73 == int32(0) {
								v107 = v70
								return v107
							} else {
								v97 = int32(8793246)
								F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, v97)
								mBase = m.M
								v99 = m.ExcPending
								if v99 != 0 {
									return int64(0)
								} else {
									v107 = int64(0)
									return v107
								}
							}
						} else {
							if v73 != 0 {
								if v70 < int64(0) {
									v82 = int64(-9223372036854775807 - 1)
									if base.B2i32(v70 == v82) == int32(0) {
										v97 = int32(8726022)
										F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, v97)
										mBase = m.M
										v99 = m.ExcPending
										if v99 != 0 {
											return int64(0)
										} else {
											v107 = int64(0)
											return v107
										}
									} else {
										v107 = v82
										return v107
									}
								} else {
									return int64(0) - v70
								}
							} else {
								if int64(0) <= v70 {
									v107 = v70
									return v107
								} else {
									v97 = int32(8726022)
									F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, v97)
									mBase = m.M
									v99 = m.ExcPending
									if v99 != 0 {
										return int64(0)
									} else {
										v107 = int64(0)
										return v107
									}
								}
							}
						}
					}
				}
			} else {
				v100 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v100)
				v107 = int64(0)
				return v107
			}
		}
	}
}
func F__ZN13Item_func_not8val_boolEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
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
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 172, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, v4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v13)
		return (v13 | v7 ^ int32(-1)) & int32(1)
	}
}
func F__ZN13Item_func_xor8val_boolEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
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
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	v2 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v2)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v9 == v2 {
		v44 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v44 & int32(1)
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v14 = v2
	v15 = v12
	v16 = v2
	v17 = v2
	goto L3
L3:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v16)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 172, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32) int32)(m, v20)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v44 = v38
	goto L1
L5:
	;
	return int32(0)
L6:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v16)), 0, 4)))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 74, 1))))
	if v30 == int32(1) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v33 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v33)
	v44 = int32(0)
	goto L1
L8:
	;
	goto L9
L9:
	;
	v38 = v14 ^ v23
	v40 = v17 + int32(1)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v40) < base.Ui32(v41) {
		v14 = v38
		v15 = v27
		v16 = v16 + int32(4)
		v17 = v40
		goto L3
	} else {
		goto L10
	}
L10:
	;
	goto L4
}
func F__ZN13Item_proc_int3setEd(m *base.Module, l0 int32, l1 float64) {
	mBase := m.M
	_ = mBase
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = base.I64_trunc_sat_f64_s(l1)
	return
}
func F__ZN13Item_str_func17make_empty_resultEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))))
	if v3 == int32(0) {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = int64(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(8953159)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v6
		return l1
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v15
		return l1
	}
}
func F__ZN13Item_sum_rank7cleanupEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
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
	var v18 int32
	_ = v18
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	var v44 int32
	_ = v44
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	if v5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	if v6 != int32(18586424) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	F__ZN8Item_sum7cleanupEv(m, l0)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L12
	} else {
		goto L19
	}
L4:
	;
	v10 = v6
	goto L7
L5:
	;
	goto L6
L6:
	;
	if v5 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L7:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v13 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	m.T0[v16].(func(*base.Module, int32))(m, v13)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	if v14 != int32(18586424) {
		v10 = v14
		goto L7
	} else {
		goto L14
	}
L12:
	;
	return
L13:
	;
	goto L11
L14:
	;
	goto L8
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = int32(0)
	goto L3
L16:
	;
	F_dlfree(m, v5)
	mBase = m.M
	goto L15
L17:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v28 == int32(0) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v32 = F_malloc_usable_size(m, v5)
	mBase = m.M
	v35 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v32))
	goto L16
L19:
	;
	return
}
func F__ZN13Item_timefunc10val_nativeEP3THDP6Native(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v18 int64
	_ = v18
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
	if v12&int32(4) != 0 {
		v15 = int32(64)
	} else {
		v15 = int32(32)
	}
	v18 = base.I64_extend_i32_u(v15) | int64(4328521732)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 8))) = v18
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v18
	F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m, v6+int32(-52), l1, v6+int32(-4), l0, v8)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		return int32(0)
	} else {
		v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
		v32 = F__ZNK4Time9to_nativeEP6Nativej(m, v6+int32(-52), l2, v31)
		mBase = m.M
		v33 = m.ExcPending
		if v33 != 0 {
			return int32(0)
		} else {
			m.G0 = v8 - int32(-64)
			return v32
		}
	}
}

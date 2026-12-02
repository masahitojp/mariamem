package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK27Type_handler_decimal_result13Item_eq_valueEP3THDPK19Type_cmp_attributesP4ItemS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	v6 = m.G0
	v8 = v6 - int32(128)
	m.G0 = v8
	v12 = F__ZN4VDecC2EP4Item(m, v8+int32(68), l3)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		v18 = F__ZN4VDecC2EP4Item(m, v8+int32(8), l4)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			v20 = int32(0)
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
			if v21 == v20 {
				v43 = v20
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
				if v24 == int32(0) {
					v43 = v20
				} else {
					v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 1))))
					v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 1))))
					if v29 == v30 {
						v33 = F_do_sub(m, v21, v24, int32(0))
						mBase = m.M
						v40 = v33
					} else {
						if base.I32_extend8_s(v30) < base.I32_extend8_s(v29) {
							v39 = int32(-1)
						} else {
							v39 = int32(1)
						}
						v40 = v39
					}
					v43 = base.B2i32(v40 == int32(0))
				}
			}
			m.G0 = v8 + int32(128)
			return v43
		}
	}
}
func F__ZNK27Type_handler_decimal_result13Item_get_dateEP3THDP4ItemPN8Temporal4WarnEP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	v7 = m.G0
	v9 = v7 + int32(-64)
	m.G0 = v9
	if l4 == int32(0) {
		m.G0 = v9 - int32(-64)
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = int32(9)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v7 + int32(-36)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 168, 4)))
		v22 = m.T0[v21].(func(*base.Module, int32, int32) int32)(m, l2, v7+int32(-56))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v22
			if v22 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 32, 4))) = int32(-2)
				m.G0 = v9 - int32(-64)
				return
			} else {
				F__ZN8Temporal17make_from_decimalEP3THDPNS_4WarnEPK10my_decimal11date_mode_t(m, l4, l1, l3, v22, l5)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return
				} else {
					m.G0 = v9 - int32(-64)
					return
				}
			}
		}
	}
}
func F__ZNK27Type_handler_decimal_result13Item_val_boolEP4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	v3 = m.G0
	v5 = v3 + int32(-64)
	m.G0 = v5
	v9 = F__ZN4VDecC2EP4Item(m, v3+int32(-60), l1)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	if v13 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v14 = int32(0)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	if v14 < v19 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v58 = int32(0)
	goto L5
L5:
	;
	m.G0 = v5 - int32(-64)
	return v58
L6:
	;
	v58 = base.B2i32(v54 == int32(0))
	goto L5
L7:
	;
	v22 = int32(8)
	goto L9
L8:
	;
	v22 = v14
	goto L9
L9:
	;
	v25 = base.I32_div_s(v22+v19, int32(9))
	v30 = int32(0)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	if v30 < v31 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v34 = int32(8)
	goto L12
L11:
	;
	v34 = v30
	goto L12
L12:
	;
	v37 = base.I32_div_s(v34+v31, int32(9))
	v42 = v16
	goto L13
L13:
	;
	if base.Ui32(v16+v25<<(uint(int32(2))%32)+v37<<(uint(int32(2))%32)) <= base.Ui32(v42) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v54 = int32(0)
	goto L6
L15:
	;
	v54 = int32(1)
	goto L6
L16:
	;
	goto L17
L17:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	if v46 == int32(0) {
		v42 = v42 + int32(4)
		goto L13
	} else {
		goto L18
	}
L18:
	;
	goto L14
}
func F__ZNK27Type_handler_decimal_result14make_in_vectorEP3THDPK12Item_func_inj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(84))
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16256252)
			v22 = F_thd_calloc(m, l1, l3*int32(56))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(3373)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(56)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v22
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 4))) = v8 + int32(48)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4))) = int32(9)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16213756)
				return v8
			}
		} else {
			return v8
		}
	}
}
func F__ZNK27Type_handler_decimal_result18make_sort_key_partEPhP4ItemPK15SORT_FIELD_ATTRP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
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
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v6 + int32(-36)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 220, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32, int32) int32)(m, l2, v6+int32(-56))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return
	} else {
		v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
		if v21&int32(1) != 0 {
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))))
			if v24 == int32(1) {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				v29 = v27 + int32(1)
				if v29 == int32(0) {
				} else {
					base.MemoryFill(m, l1, int32(0), v29)
				}
				m.G0 = v8 - int32(-64)
				return
			} else {
				v34 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v34)
				v38 = l1 + v34
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
				v45 = F__ZNK10my_decimal9to_binaryEPhitj(m, v19, v38, v39-base.B2i32(v40 != int32(0)), v40, int32(30))
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					return
				} else {
					m.G0 = v8 - int32(-64)
					return
				}
			}
		} else {
			v38 = l1
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
			v45 = F__ZNK10my_decimal9to_binaryEPhitj(m, v19, v38, v39-base.B2i32(v40 != int32(0)), v40, int32(30))
			mBase = m.M
			v46 = m.ExcPending
			if v46 != 0 {
				return
			} else {
				m.G0 = v8 - int32(-64)
				return
			}
		}
	}
}
func F__ZNK27Type_handler_decimal_result20create_typecast_itemEP3THDP4ItemRK20Type_cast_attributes(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v14 int64
	_ = v14
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int64
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v77 int64
	_ = v77
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v107 int64
	_ = v107
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v123 int64
	_ = v123
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = v14
	if base.Ui64(int64(66)) <= base.Ui64(v14) {
		F__ZL21wrong_precision_errorjP4Itemj(m, int32(1426), l2, int32(65))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			v131 = int32(0)
			m.G0 = v11 + int32(16)
			return v131
		}
	} else {
		if base.Ui64(int64(39)) <= base.Ui64(v13) {
			F__ZL21wrong_precision_errorjP4Itemj(m, int32(1425), l2, int32(38))
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				v131 = int32(0)
				m.G0 = v11 + int32(16)
				return v131
			}
		} else {
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 6, 2))) = uint16(v13)
			v34 = v11 + int32(8)
			v36 = v11 + int32(6)
			v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8)))
			if v37 != int64(0) {
			} else {
				v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 2))))
				if v40 != 0 {
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8))) = int64(10)
					v43 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 2))) = uint16(v43)
				}
			}
			v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
			v46 = base.I32_wrap_i64(v45)
			v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 6, 2))))
			if base.Ui32(v46) < base.Ui32(v47) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(8951523)
				v51 = int32(0)
				F_my_error(m, int32(1427), v51, v11)
				mBase = m.M
				v55 = m.ExcPending
				if v55 != 0 {
					return int32(0)
				} else {
					v131 = v51
					m.G0 = v11 + int32(16)
					return v131
				}
			} else {
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v58 = F_alloc_root(m, v56, int32(184))
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
					m.ExcPending = 0
					m.G0 = v11
					F__ZSt9terminatev(m)
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v58 == int32(0) {
						v131 = int32(0)
					} else {
						v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 6, 2))))
						v70 = F__ZN4ItemC2EP3THD(m, v58, l1)
						mBase = m.M
						v71 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 96, 4))) = v71
						v73 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 80, 4))) = v73
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 112, 1))) = uint8(v71)
						v77 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 104, 8))) = v77
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 88, 4))) = l2
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 120, 8))) = v77
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(16360184)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 84, 4))) = v70 + int32(88)
						v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 68, 2))))
						v89 = v87 & int32(65531)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 68, 2))) = uint16(v89)
						v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(16367704)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 70, 2))) = uint16(v91)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 8))) = int64(957777707015)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4))) = int32(18519836)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 2))) = uint16(v69)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 144, 4))) = v70 + int32(148)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 136, 4))) = int32(9)
						v107 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
						v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 10, 1))))
						v114 = int32(65535)
						v123 = v107 * base.I64_extend_i32_u((base.B2i32(v69 != v73)+v46+(v111^v71)&base.B2i32(v46&v114 != v73))&v114)
						if base.I32_wrap_i64(int64(base.Ui64(v123)>>(uint(int64(32))%64))) != 0 {
							v128 = int32(-1)
						} else {
							v128 = base.I32_wrap_i64(v123)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4))) = v128
						v131 = v70
					}
					m.G0 = v11 + int32(16)
					return v131
				}
			}
		}
	}
}
func F__ZNK27Type_handler_decimal_result22Item_decimal_precisionEPK4Item(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	v4 = int32(1)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 88, 4)))
	v8 = base.I32_div_u_s(v5, v7)
	v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))))
	v18 = v8&int32(65535) - base.B2i32(v11 != int32(0)) - (v15 ^ v4)
	if v18 <= v4 {
		v21 = v4
	} else {
		v21 = v18
	}
	v23 = v21 & int32(65535)
	if base.Ui32(int32(65)) <= base.Ui32(v23) {
		v26 = int32(65)
	} else {
		v26 = v23
	}
	return v26
}

package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN22Item_date_add_interval5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m, v11, l1, l2, int32(12))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 1))))
		if v17 != 0 {
			v18 = int32(8922118)
		} else {
			v18 = int32(8922131)
		}
		v20 = F__ZN6String6appendEPKcm(m, l1, v18, int32(12))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 296, 4)))
			m.T0[v25].(func(*base.Module, int32, int32, int32))(m, v23, l1, l2)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return
			} else {
				v28 = int32(32)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v28)
				v33 = F__ZN6String6appendEPKcm(m, l1, v8+int32(15), int32(1))
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return
				} else {
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35<<(uint(int32(2))%32))), 16636992, 4)))
					v39 = F_strlen(m, v38)
					mBase = m.M
					v40 = F__ZN6String6appendEPKcm(m, l1, v38, v39)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return
					} else {
						m.G0 = v8 + int32(16)
						return
					}
				}
			}
		}
	}
}
func F__ZN22Item_datetime_typecast8get_dateEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 4)))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
	if v16&int32(4) != 0 {
		v19 = int32(64)
	} else {
		v19 = int32(32)
	}
	v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, l2, l1, v22, v19|(v13&int32(58720256)|l3&int32(58720257)))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		return int32(0)
	} else {
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
		if v35 == int32(0) {
			v38 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = v38
			v41 = v38
		} else {
			v41 = v35
		}
		if base.Ui32(v20) < base.Ui32(int32(6)) {
			v43 = v20
		} else {
			v43 = int32(6)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = int32(0)
		switch int32(base.Ui32(v19)>>(uint(int32(5))%32))&int32(3) - int32(1) {
		case 0:
			if v41 != int32(1) {
				v84 = v41
			} else {
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v43)<<(uint(int32(3))%32))), 18550368, 4)))
				v72 = base.I32_rem_s(v66, v71)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v66 - v72
				v84 = int32(1)
			}
			v86 = base.B2i32(v84 != int32(1))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v86)
			m.G0 = v11 + int32(16)
			return v86
		case 1:
			if v41 != int32(1) {
				v84 = v41
				v86 = base.B2i32(v84 != int32(1))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v86)
				m.G0 = v11 + int32(16)
				return v86
			} else {
				F__ZN8Datetime19round_or_invalidateEP3THDjPi(m, l2, l1, v43, v11+int32(12))
				mBase = m.M
				v81 = m.ExcPending
				if v81 != 0 {
					return int32(0)
				} else {
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
					v84 = v82
					v86 = base.B2i32(v84 != int32(1))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v86)
					m.G0 = v11 + int32(16)
					return v86
				}
			}
		case 2:
			v84 = v41
			v86 = base.B2i32(v84 != int32(1))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v86)
			m.G0 = v11 + int32(16)
			return v86
		default:
			if v41 != int32(1) {
				v84 = v41
			} else {
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v43)<<(uint(int32(3))%32))), 18550368, 4)))
				v60 = base.I32_rem_s(v54, v59)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v54 - v60
				v84 = int32(1)
			}
			v86 = base.B2i32(v84 != int32(1))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v86)
			m.G0 = v11 + int32(16)
			return v86
		}
	}
}
func F__ZN22Item_field_assoc_array14element_by_keyEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 900, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 608, 4)))
		v12 = m.T0[v11].(func(*base.Module, int32, int32, int32) int32)(m, v6, l1, l2)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			return v12
		}
	}
}
func F__ZN22Item_func_conv_charset5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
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
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v12 = F__ZN6String6appendEPKcm(m, l1, int32(8897177), int32(8))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 296, 4)))
		m.T0[v17].(func(*base.Module, int32, int32, int32))(m, v15, l1, l2)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return
		} else {
			v22 = F__ZN6String6appendEPKcm(m, l1, int32(8922398), int32(7))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4)))
				v27 = F__ZN6String6appendEPKcm(m, l1, v25, v26)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return
				} else {
					v29 = int32(41)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v29)
					v34 = F__ZN6String6appendEPKcm(m, l1, v8+int32(15), int32(1))
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						m.G0 = v8 + int32(16)
						return
					}
				}
			}
		}
	}
}
func F__ZN22Item_func_conv_charset7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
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
	var v52 int32
	_ = v52
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = int32(1)
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))))
	if v12 == v11 {
		v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v18 != 0 {
			v19 = int32(0)
		} else {
			v19 = l0 + int32(28)
		}
		v52 = v19
		m.G0 = v9 + int32(16)
		return v52
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 148, 4)))
		v26 = m.T0[v25].(func(*base.Module, int32, int32) int32)(m, v21, l0+int32(132))
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return int32(0)
		} else {
			v30 = m.G1
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(372))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v33
			v35 = int32(0)
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
			v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 74, 1))))
			if v38 == v35 {
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
				v46 = F__ZN22String_copier_for_item14copy_with_warnEPK15charset_info_stP6StringS2_PKcjj(m, v9, v42, l1, v43, v44, v45, v45)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return int32(0)
				} else {
					if v46 != 0 {
						v48 = int32(0)
					} else {
						v48 = l1
					}
					v49 = v48
					v50 = v46
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v50)
					v52 = v49
					m.G0 = v9 + int32(16)
					return v52
				}
			} else {
				v49 = v35
				v50 = v11
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v50)
				v52 = v49
				m.G0 = v9 + int32(16)
				return v52
			}
		}
	}
}
func F__ZN22Item_func_current_role10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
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
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	v5 = F__ZN9Item_func10fix_fieldsEP3THDPP4Item(m, l0, l1, l2)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1882, 1))))
		if v9&int32(96) != 0 {
			v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
			v14 = v12 | int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v14)
		} else {
		}
		v16 = int32(1)
		if v5 != 0 {
			v50 = v16
			return v50
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
			if v17 != 0 {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4)))
				if v18 != 0 {
					v21 = v18
				} else {
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7160, 4)))
					v21 = v20
				}
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7160, 4)))
				v21 = v20
			}
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1297, 1))))
			if v22 != 0 {
				v24 = v21 + int32(1297)
				v25 = F_strlen(m, v24)
				mBase = m.M
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v26
				v30 = F__ZN13Binary_string4copyEPKcm(m, l0+int32(32), v24, v25)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					if v30 != 0 {
						v50 = v16
						return v50
					} else {
						v32 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v32)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v32
						v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
						v38 = v36 & int32(65534)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v38)
						return v32
					}
				}
			} else {
				v42 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v42)
				v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
				v46 = v44 | v42
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v46)
				v50 = int32(0)
				return v50
			}
		}
	}
}
func F__ZN22Item_func_current_user10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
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
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = F__ZN9Item_func10fix_fieldsEP3THDPP4Item(m, l0, l1, l2)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1882, 1))))
		if v17&int32(96) != 0 {
			v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
			v22 = v20 | int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v22)
		} else {
		}
		if v13 != 0 {
			v68 = int32(1)
			m.G0 = v11 + int32(16)
			return v68
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
			if v25 != 0 {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 40, 4)))
				if v26 != 0 {
					v29 = v26
				} else {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7160, 4)))
					v29 = v28
				}
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7160, 4)))
				v29 = v28
			}
			v31 = v29 + int32(12)
			v32 = F_strlen(m, v31)
			mBase = m.M
			v34 = v29 + int32(1041)
			v35 = F_strlen(m, v34)
			mBase = m.M
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 88, 4)))
			v41 = (v32 + v35 + int32(2)) * v40
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			if v42 != 0 {
				v45 = base.B2i32(base.Ui32(v41) <= base.Ui32(v42))
			} else {
				v45 = int32(0)
			}
			if v45 == int32(0) {
				v50 = F__ZN13Binary_string10real_allocEm(m, l0+int32(32), v41)
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					return int32(0)
				} else {
					if v50 != 0 {
						v64 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v64)
						v68 = v64
						m.G0 = v11 + int32(16)
						return v68
					} else {
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 104, 4)))
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 40, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v34
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v31
						v59 = m.T0[v54].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v39, v52, v41, int32(8505790), v11)
						mBase = m.M
						v60 = m.ExcPending
						if v60 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v59
							v68 = int32(0)
							m.G0 = v11 + int32(16)
							return v68
						}
					}
				}
			} else {
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 104, 4)))
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 40, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v34
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v31
				v59 = m.T0[v54].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v39, v52, v41, int32(8505790), v11)
				mBase = m.M
				v60 = m.ExcPending
				if v60 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v59
					v68 = int32(0)
					m.G0 = v11 + int32(16)
					return v68
				}
			}
		}
	}
}
func F__ZN22Item_func_get_user_var30get_settable_routine_parameterEv(m *base.Module, l0 int32) int32 {
	return l0 + int32(152)
}
func F__ZN22Item_func_get_user_var5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	v6 = F__ZN6String6appendEPKcm(m, l1, int32(8800462), int32(1))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		v8 = m.G1
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(372))), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
		v14 = F__Z17append_identifierP3THDP6StringPKcm(m, v11, l1, v12, v13)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZN22Item_func_group_concat24change_context_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4))) = l1
	return int32(0)
}
func F__ZN22Item_func_json_extract11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v59 int32
	_ = v59
	var v63 int64
	_ = v63
	var v66 int64
	_ = v66
	var v269 int32
	_ = v269
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v314 int32
	_ = v314
	var v316 int64
	_ = v316
	var v323 int32
	_ = v323
	var v327 int64
	_ = v327
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v350 int32
	_ = v350
	var v352 int64
	_ = v352
	var v355 int64
	_ = v355
	var v359 int32
	_ = v359
	var v360 int64
	_ = v360
	var v361 int32
	_ = v361
	var v368 int32
	_ = v368
	var v370 int64
	_ = v370
	var v372 int32
	_ = v372
	var v377 int64
	_ = v377
	var v379 int64
	_ = v379
	var v380 int64
	_ = v380
	var v382 int64
	_ = v382
	var v388 int64
	_ = v388
	var v393 int32
	_ = v393
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int64
	_ = v449
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v839 int32
	_ = v839
	v3 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v19 = F__ZN22Item_func_json_extract9read_jsonEP6StringP16json_value_typesPPcPi(m, l0, v3, v10+int32(12), v10+int32(8), v10+int32(4))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		if v19 == int32(0) {
			v839 = v3
			m.G0 = v10 + int32(32)
			return v839
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
			if base.Ui32(int32(7)) < base.Ui32(v25) {
				v839 = v3
				m.G0 = v10 + int32(32)
				return v839
			} else {
				v29 = int32(1) << (uint(v25) % 32)
				if v29&int32(199) == int32(0) {
					if v29&int32(24) != 0 {
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v42 = F__Z14str2my_decimaljPKcmPK15charset_info_stP10my_decimalPS0_(m, int32(22), v37, v38, v39, l1, v10+int32(16))
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v42
							v45 = int32(257)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))) = uint16(v45)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 2, 2))) = uint16(v45)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(base.B2i32(base.Ui32(int32(1)) < base.Ui32(v42)))
							F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m(m, v10+int32(16), int32(0), v10+int32(2), int32(8763149), v39, v37, v38)
							mBase = m.M
							v59 = m.ExcPending
							if v59 != 0 {
								return int32(0)
							} else {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(l1 == int32(0)))
								v839 = l1
								m.G0 = v10 + int32(32)
								return v839
							}
						}
					} else {
						v63 = int64(1)
						v66 = int64(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v66)
						v269 = int32(1)
						v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						if v298 < v269 {
							v301 = v298
							v302 = int32(2)
						} else {
							v301 = v269
							v302 = int32(0)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
						v305 = int32(9)
						v308 = v301*v305 - v305
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v308
						v314 = v308
						v316 = v63
						for {
							v323 = v314 + int32(1)
							v327 = base.I64_div_u_s(v316, int64(10))
							if base.Ui64(int64(9)) < base.Ui64(v316) {
								v314 = v323
								v316 = v327
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v323
						if v301 == int32(0) {
						} else {
							v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							v344 = v341 + v301<<(uint(int32(2))%32)
							if v301&int32(1) == int32(0) {
								v359 = v344
								v360 = v63
								v361 = v301
							} else {
								v350 = v344 - int32(4)
								v352 = base.I64_div_u_s(v63, int64(1000000000))
								v355 = v352*int64(3294967296) + v63
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 4))) = uint32(v355)
								v359 = v350
								v360 = v352
								v361 = v301 - int32(1)
							}
							if v301 == int32(1) {
							} else {
								v368 = v359 - int32(8)
								v370 = v360
								v372 = v361
								for {
									v377 = base.I64_div_u_s(v370, int64(1000000000))
									v379 = base.I64_div_u_s(v370, int64(1000000000000000000))
									v380 = int64(3294967296)
									v382 = v377 + v379*v380
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 4))) = uint32(v382)
									v388 = v377*v380 + v370
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368+int32(4))), 0, 4))) = uint32(v388)
									v393 = v372 - int32(2)
									if v393 != 0 {
										v368 = v368 - int32(8)
										v370 = v379
										v372 = v393
										continue
									} else {
										break
									}
									break
								}
							}
						}
						if v302&int32(30) == int32(0) {
							v839 = l1
							m.G0 = v10 + int32(32)
							return v839
						} else {
							v447 = F__Z25decimal_operation_resultsiPKcS0_(m, v302, int32(8953159), int32(8763149))
							mBase = m.M
							v448 = m.ExcPending
							if v448 != 0 {
								return int32(0)
							} else {
								v839 = l1
								m.G0 = v10 + int32(32)
								return v839
							}
						}
					}
				} else {
					v449 = int64(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v449)
					v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v791 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 0, 4))) = v791
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v791)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
					v839 = l1
					m.G0 = v10 + int32(32)
					return v839
				}
			}
		}
	}
}
func F__ZN22Item_func_json_extract7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v36 int32
	_ = v36
	var v39 int64
	_ = v39
	v4 = m.G0
	v6 = v4 - int32(32)
	m.G0 = v6
	v15 = F__ZN22Item_func_json_extract9read_jsonEP6StringP16json_value_typesPPcPi(m, l0, int32(0), v6+int32(28), v6+int32(24), v6+int32(20))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int64(0)
	} else {
		if v15 == int32(0) {
			v39 = int64(0)
			m.G0 = v6 + int32(32)
			return v39
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 4)))
			switch v22 - int32(3) {
			case 0, 1:
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 104, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 64, 4)))
				v35 = m.T0[v34].(func(*base.Module, int32, int32, int32, int32, int32, int32) int64)(m, v25, v26, v27, int32(10), v6+int32(16), v6+int32(12))
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int64(0)
				} else {
					v39 = v35
					m.G0 = v6 + int32(32)
					return v39
				}
			case 2:
				v39 = int64(1)
				m.G0 = v6 + int32(32)
				return v39
			default:
				v39 = int64(0)
				m.G0 = v6 + int32(32)
				return v39
			}
		}
	}
}
func F__ZN22Item_func_json_extract8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v3 float64
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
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
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 float64
	_ = v33
	var v34 int32
	_ = v34
	var v37 float64
	_ = v37
	v3 = float64(0)
	v4 = m.G0
	v6 = v4 - int32(32)
	m.G0 = v6
	v15 = F__ZN22Item_func_json_extract9read_jsonEP6StringP16json_value_typesPPcPi(m, l0, int32(0), v6+int32(28), v6+int32(24), v6+int32(20))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return float64(0)
	} else {
		if v15 == int32(0) {
			v37 = v3
			m.G0 = v6 + int32(32)
			return v37
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 4)))
			switch v21 - int32(3) {
			case 0, 1:
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 104, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 4)))
				v33 = m.T0[v32].(func(*base.Module, int32, int32, int32, int32, int32) float64)(m, v24, v25, v26, v6+int32(16), v6+int32(12))
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return float64(0)
				} else {
					v37 = v33
					m.G0 = v6 + int32(32)
					return v37
				}
			case 2:
				v37 = float64(1)
				m.G0 = v6 + int32(32)
				return v37
			default:
				v37 = v3
				m.G0 = v6 + int32(32)
				return v37
			}
		}
	}
}
func F__ZN22Item_func_regexp_instrD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16250656)
	F__ZN21Regexp_processor_pcreD2Ev(m, l0+int32(128))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v14 == int32(1) {
			v17 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v17)
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v19)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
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
func F__ZN22Item_func_release_lock7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v7 int64
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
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
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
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
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v174 int64
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v188 int64
	_ = v188
	v7 = int64(0)
	v9 = m.G0
	v11 = v9 - int32(400)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 148, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32, int32) int32)(m, v14, l0+int32(128))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int64(0)
L2:
	;
	v23 = m.G1
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(372))), 0, 4)))
	goto L3
L3:
	;
	v27 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v27)
	if v19 == int32(0) {
		v188 = v7
		goto L4
	} else {
		goto L5
	}
L4:
	;
	m.G0 = v11 + int32(400)
	return v188
L5:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	if v31 == int32(0) {
		v188 = v7
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v35 = v19 + int32(4)
	if base.Ui32(int32(193)) <= base.Ui32(v31) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if v38 != 0 {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	goto L9
L9:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if v57 != 0 {
		goto L21
	} else {
		goto L22
	}
L10:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v51
	F_my_error(m, int32(1059), int32(0), v11)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L1
	} else {
		goto L18
	}
L11:
	;
	v48 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v31)), 0, 1))) = uint8(v48)
	goto L10
L12:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	if base.Ui32(v31) < base.Ui32(v39) {
		v46 = v38
		goto L11
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v43 = F__ZN13Binary_string11realloc_rawEm(m, v35, v31+int32(1))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L1
	} else {
		goto L16
	}
L15:
	;
	goto L14
L16:
	;
	if v43 != 0 {
		goto L10
	} else {
		goto L17
	}
L17:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v46 = v45
	goto L11
L18:
	;
	v188 = v7
	goto L4
L19:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v71 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 1))) = uint8(v71)
	v74 = v11 + int32(13)
	goto L29
L20:
	;
	v67 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v65)), 0, 1))) = uint8(v67)
	goto L19
L21:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	if base.Ui32(v31) < base.Ui32(v58) {
		v65 = v57
		goto L20
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v62 = F__ZN13Binary_string11realloc_rawEm(m, v35, v31+int32(1))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L1
	} else {
		goto L25
	}
L24:
	;
	goto L23
L25:
	;
	if v62 != 0 {
		goto L19
	} else {
		goto L26
	}
L26:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v65 = v64
	goto L20
L27:
	;
	v102 = v11 + int32(12)
	v105 = v97 + (v102 ^ int32(-1))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 6, 2))) = uint16(v105)
	goto L38
L28:
	;
	goto L27
L29:
	;
	v77 = v74
	v78 = v70
	v79 = int32(192)
	goto L32
L31:
	;
	v95 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))) = uint8(v95)
	v97 = v86
	goto L28
L32:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))) = uint8(v81)
	if v81 == int32(0) {
		v97 = v77
		goto L28
	} else {
		goto L34
	}
L33:
	;
	goto L31
L34:
	;
	v85 = int32(1)
	v86 = v77 + v85
	v90 = v79 - v85
	if v90 != 0 {
		v77 = v86
		v78 = v78 + v85
		v79 = v90
		goto L32
	} else {
		goto L35
	}
L35:
	;
	goto L33
L36:
	;
	v140 = int32(1)
	v141 = v135 - v102 + v140
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 2))) = uint16(v141)
	v148 = F_my_hash_sort(m, int32(18521900), v74, v141&int32(65535)-v140)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L1
	} else {
		goto L45
	}
L37:
	;
	goto L36
L38:
	;
	v115 = v102 + v105&int32(65535) + int32(2)
	v116 = int32(8953159)
	v117 = int32(192)
	goto L41
L40:
	;
	v133 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))) = uint8(v133)
	v135 = v124
	goto L37
L41:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))) = uint8(v119)
	if v119 == int32(0) {
		v135 = v115
		goto L37
	} else {
		goto L43
	}
L42:
	;
	goto L40
L43:
	;
	v123 = int32(1)
	v124 = v115 + v123
	v128 = v117 - v123
	if v128 != 0 {
		v115 = v124
		v116 = v116 + v123
		v117 = v128
		goto L41
	} else {
		goto L44
	}
L44:
	;
	goto L42
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v148
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 7276, 4)))
	if v151 != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v168 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v168)
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 4, 4)))
	v172 = v170 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 4, 4))) = v172
	v174 = int64(1)
	if v172 != 0 {
		v188 = v174
		goto L4
	} else {
		goto L53
	}
L47:
	;
	v153 = v26 + int32(7268)
	v154 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 2))))
	v155 = F_my_hash_search(m, v153, v102, v154)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L1
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v163 = F__ZN11MDL_context14get_lock_ownerEP7MDL_key(m, v26+int32(296), v11+int32(4))
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L1
	} else {
		goto L52
	}
L50:
	;
	if v155 != 0 {
		goto L46
	} else {
		goto L51
	}
L51:
	;
	goto L49
L52:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v163 == int32(0)))
	v188 = v7
	goto L4
L53:
	;
	v175 = F_my_hash_delete(m, v153, v155)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L1
	} else {
		goto L54
	}
L54:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4)))
	F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v26+int32(296), v179)
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L1
	} else {
		goto L55
	}
L55:
	;
	F_my_free(m, v155)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L1
	} else {
		goto L56
	}
L56:
	;
	v188 = v174
	goto L4
}
func F__ZN22Item_func_rollup_const10val_nativeEP3THDP6Native(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 152, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32, int32, int32) int32)(m, v5, l1, l2)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v8)
		return v8
	}
}
func F__ZN22Item_func_session_user10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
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
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1889, 1))))
	if v13&int32(2) != 0 {
		v16 = F__ZN14Item_func_user10fix_fieldsEP3THDPP4Item(m, l0, l1, l2)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			v68 = v16
			m.G0 = v11 + int32(16)
			return v68
		}
	} else {
		v20 = F__ZN9Item_func10fix_fieldsEP3THDPP4Item(m, l0, l1, l2)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1882, 1))))
			if v22&int32(96) != 0 {
				v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
				v27 = v25 | int32(1)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v27)
			} else {
			}
			if v20 != 0 {
				v68 = int32(1)
				m.G0 = v11 + int32(16)
				return v68
			} else {
				v31 = l1 + int32(5452)
				v32 = F_strlen(m, v31)
				mBase = m.M
				v34 = l1 + int32(6481)
				v35 = F_strlen(m, v34)
				mBase = m.M
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 88, 4)))
				v41 = (v32 + v35 + int32(2)) * v40
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
				if v42 != 0 {
					v45 = base.B2i32(base.Ui32(v41) <= base.Ui32(v42))
				} else {
					v45 = int32(0)
				}
				if v45 == int32(0) {
					v50 = F__ZN13Binary_string10real_allocEm(m, l0+int32(32), v41)
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						return int32(0)
					} else {
						if v50 != 0 {
							v64 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v64)
							v68 = v64
							m.G0 = v11 + int32(16)
							return v68
						} else {
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 104, 4)))
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 40, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v34
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v31
							v59 = m.T0[v54].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v39, v52, v41, int32(8505790), v11)
							mBase = m.M
							v60 = m.ExcPending
							if v60 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v59
								v68 = int32(0)
								m.G0 = v11 + int32(16)
								return v68
							}
						}
					}
				} else {
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 104, 4)))
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 40, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v34
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v31
					v59 = m.T0[v54].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v39, v52, v41, int32(8505790), v11)
					mBase = m.M
					v60 = m.ExcPending
					if v60 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v59
						v68 = int32(0)
						m.G0 = v11 + int32(16)
						return v68
					}
				}
			}
		}
	}
}
func F__ZN22Item_func_set_user_var18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int64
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
	var v38 int32
	_ = v38
	var v43 int64
	_ = v43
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
	var v60 int64
	_ = v60
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	v7 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 2))))
	v13 = v7 | v10&int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v13)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v16)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	if v19 == int32(7) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(7)
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 92, 4)))
		v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, v24)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			v32 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 88, 4)))
			v38 = base.I32_div_u_s(v35, v37)
			v43 = v32 * base.I64_extend_i32_u(v38+base.B2i32(v27 == int32(18769728)))
			v67 = v33
			v68 = base.B2i32(base.I32_wrap_i64(int64(base.Ui64(v43)>>(uint(int64(32))%64))) != int32(0))
			v71 = int32(18522012)
			v72 = base.I32_wrap_i64(v43)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v71
			if v68&int32(1) != 0 {
				v77 = int32(-1)
			} else {
				v77 = v72
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v77
			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
			v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 10, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v80)
			return int32(0)
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(6)
		v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
		v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4)))
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 88, 4)))
		v57 = base.I32_div_u_s(v54, v56)
		v60 = base.I64_extend_i32_u(v57) * base.I64_extend_i32_u(v56)
		v67 = v8
		v68 = base.B2i32(base.I32_wrap_i64(int64(base.Ui64(v60)>>(uint(int64(32))%64))) != int32(0))
		v71 = v55
		v72 = base.I32_wrap_i64(v60)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v71
		if v68&int32(1) != 0 {
			v77 = int32(-1)
		} else {
			v77 = v72
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v77
		v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
		v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 10, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v80)
		return int32(0)
	}
}
func F__ZN22Item_func_set_user_var7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 float64
	_ = v23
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
	var v30 int64
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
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
	var v71 float64
	_ = v71
	var v73 int32
	_ = v73
	var v74 int64
	_ = v74
	var v75 int32
	_ = v75
	var v77 int64
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v214 int32
	_ = v214
	var v221 int32
	_ = v221
	var v228 int32
	_ = v228
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v254 int32
	_ = v254
	var v271 int32
	_ = v271
	var v282 int32
	_ = v282
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v365 int32
	_ = v365
	var v369 int32
	_ = v369
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v404 int64
	_ = v404
	var v407 int64
	_ = v407
	var v413 int64
	_ = v413
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v447 int32
	_ = v447
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v489 int64
	_ = v489
	var v497 int64
	_ = v497
	var v503 int64
	_ = v503
	var v516 int64
	_ = v516
	var v525 int64
	_ = v525
	var v537 int64
	_ = v537
	var v539 int32
	_ = v539
	var v572 int64
	_ = v572
	var v574 int64
	_ = v574
	v3 = int64(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L6
	} else {
		goto L7
	}
L1:
	;
	v56 = F__ZN22Item_func_set_user_var6updateEv(m, l0)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L6
	} else {
		goto L13
	}
L2:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 168, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32, int32) int32)(m, v47, l0+int32(184))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L6
	} else {
		goto L12
	}
L3:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 148, 4)))
	v43 = m.T0[v42].(func(*base.Module, int32, int32) int32)(m, v38, l0+int32(160))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L6
	} else {
		goto L11
	}
L4:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 132, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32) int64)(m, v27)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L6
	} else {
		goto L10
	}
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 128, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32) float64)(m, v20)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L6
	} else {
		goto L9
	}
L6:
	;
	return int64(0)
L7:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 52, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v11)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	switch v17 {
	case 0:
		goto L3
	case 1:
		goto L5
	case 2:
		goto L4
	default:
		goto L1
	case 4:
		goto L2
	}
L9:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 8))) = v23
	goto L1
L10:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 8))) = v30
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 10, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v35)
	goto L1
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = v43
	goto L1
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = v52
	goto L1
L13:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
	v61 = base.B2i32(v59 == int32(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v61)
	if v59 == int32(0) {
		v574 = v3
		goto L14
	} else {
		goto L15
	}
L14:
	;
	m.G0 = v7 + int32(16)
	return v574
L15:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 52, 4)))
	v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v65)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L6
	} else {
		goto L20
	}
L16:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
	v82 = v7 + int32(12)
	v95 = m.G0
	v97 = v95 - int32(16)
	goto L26
L17:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
	v77 = F__ZNK10my_decimal11to_longlongEb(m, v75, int32(0))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L6
	} else {
		goto L21
	}
L18:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
	v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 8)))
	v574 = v74
	goto L14
L19:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
	v71 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 8)))
	v574 = base.I64_trunc_sat_f64_s(v71)
	goto L14
L20:
	;
	switch v68 {
	case 0:
		goto L16
	case 1:
		goto L19
	case 2:
		goto L18
	default:
		v574 = v3
		goto L14
	case 4:
		goto L17
	}
L21:
	;
	v574 = v77
	goto L14
L22:
	;
	v574 = v572
	goto L14
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = int32(33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 0, 4))) = v79
	v572 = int64(0)
	goto L22
L24:
	;
	if v119&int32(255) == int32(45) {
		goto L43
	} else {
		goto L44
	}
L25:
	;
	v188 = v97 + int32(12)
	v190 = v114 + int32(65535)
	goto L24
L26:
	;
	v101 = v97 + int32(12)
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))))
	if v102 == int32(0) {
		v539 = v101
		goto L23
	} else {
		goto L29
	}
L29:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v114 = v79
	v116 = v79 + int32(65535)
	v119 = v102
	goto L30
L30:
	;
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(1)+v119&int32(255))), 0, 1))))
	if v129&int32(8) == int32(0) {
		goto L25
	} else {
		goto L32
	}
L31:
	;
	v539 = v101
	goto L23
L32:
	;
	v134 = int32(1)
	v137 = v114 + v134
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
	if v138 != 0 {
		v114 = v137
		v116 = v116 + v134
		v119 = v138
		goto L30
	} else {
		goto L33
	}
L33:
	;
	goto L31
L41:
	;
	if v240&int32(255) == int32(48) {
		goto L56
	} else {
		goto L57
	}
L42:
	;
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
	v239 = v233
	v240 = v238
	v241 = v235
	v242 = v237
	v243 = v236
	goto L41
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = int32(-1)
	v214 = v114 + int32(1)
	if v214 == v190 {
		v539 = v188
		goto L23
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = int32(0)
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
	if v221 != int32(43) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v233 = v214
	v235 = int32(368547758)
	v236 = int32(8)
	v237 = int32(92233720)
	goto L42
L47:
	;
	v239 = v114
	v240 = v221
	v241 = int32(737095516)
	v242 = int32(184467440)
	v243 = int32(15)
	goto L41
L48:
	;
	goto L49
L49:
	;
	v228 = v114 + int32(1)
	if v228 == v190 {
		v539 = v188
		goto L23
	} else {
		goto L50
	}
L50:
	;
	v233 = v228
	v235 = int32(737095516)
	v236 = int32(15)
	v237 = int32(184467440)
	goto L42
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = int32(34)
	if v119&int32(255) == int32(45) {
		goto L117
	} else {
		goto L118
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = v423
	v516 = base.I64_extend_i32_u(v387)*int64(10) + base.I64_extend_i32_u(v344)*int64(10000000000) + base.I64_extend_i32_u(v416)&int64(255)
	if v119&int32(255) == int32(45) {
		goto L113
	} else {
		goto L114
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = v390
	v497 = base.I64_extend_i32_u(v387) + base.I64_extend_i32_u(v344)*int64(1000000000)
	if v119&int32(255) == int32(45) {
		goto L110
	} else {
		goto L111
	}
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = v470
	if v119&int32(255) == int32(45) {
		goto L107
	} else {
		goto L108
	}
L55:
	;
	if base.Ui32(v190) < base.Ui32(v293) {
		goto L67
	} else {
		goto L68
	}
L56:
	;
	v248 = int32(0)
	if v239+int32(1) == v190 {
		v469 = v248
		v470 = v116
		goto L54
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v282 = v240 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v282&int32(255)) {
		v539 = v188
		goto L23
	} else {
		goto L66
	}
L59:
	;
	v254 = v239 + int32(10)
	goto L60
L60:
	;
	v271 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254-int32(9))), 0, 1))))
	if v271 == int32(48) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v293 = v254
	v297 = v248
	v308 = v254 - int32(9)
	goto L55
L62:
	;
	if v254-int32(8) != v190 {
		v254 = v254 + int32(1)
		goto L60
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	goto L61
L65:
	;
	v469 = v248
	v470 = v116
	goto L54
L66:
	;
	v293 = v239 + int32(9)
	v297 = v282 & int32(255)
	v308 = v239 + int32(1)
	goto L55
L67:
	;
	v310 = v190
	goto L69
L68:
	;
	v310 = v293
	goto L69
L69:
	;
	if v308 != v310 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v316 = v297
	v317 = v308
	goto L73
L71:
	;
	v344 = v297
	v345 = v308
	goto L72
L72:
	;
	if v345 == v190 {
		v469 = v344
		v470 = v345
		goto L54
	} else {
		goto L77
	}
L73:
	;
	v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 1))))
	v331 = (v327 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v331) {
		v469 = v316
		v470 = v317
		goto L54
	} else {
		goto L75
	}
L74:
	;
	v344 = v336
	v345 = v338
	goto L72
L75:
	;
	v336 = v316*int32(10) + v331
	v338 = v317 + int32(1)
	if v338 != v310 {
		v316 = v336
		v317 = v338
		goto L73
	} else {
		goto L76
	}
L76:
	;
	goto L74
L77:
	;
	v357 = v345 + int32(9)
	if base.Ui32(v190) < base.Ui32(v357) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v359 = v190
	goto L80
L79:
	;
	v359 = v357
	goto L80
L80:
	;
	v360 = int32(0)
	v365 = v360
	v369 = v360
	goto L83
L81:
	;
	v414 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 1))))
	v416 = v414 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v416&int32(255)) {
		goto L53
	} else {
		goto L92
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = v395
	v404 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v395-v345)<<(uint(int32(2))%32))), 8966064, 4))))
	v407 = base.I64_extend_i32_u(v397) + v404*base.I64_extend_i32_u(v344)
	if v119&int32(255) == int32(45) {
		goto L89
	} else {
		goto L90
	}
L83:
	;
	v377 = v365 + v345
	v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 1))))
	v382 = (v378 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v382) {
		v395 = v377
		v397 = v369
		goto L82
	} else {
		goto L85
	}
L84:
	;
	if v190 != v359 {
		goto L81
	} else {
		goto L87
	}
L85:
	;
	v387 = v369*int32(10) + v382
	v389 = v365 + int32(1)
	v390 = v345 + v389
	if v390 != v359 {
		v365 = v389
		v369 = v387
		goto L83
	} else {
		goto L86
	}
L86:
	;
	goto L84
L87:
	;
	if v389 == int32(9) {
		goto L53
	} else {
		goto L88
	}
L88:
	;
	v395 = v390
	v397 = v387
	goto L82
L89:
	;
	v413 = int64(0) - v407
	goto L91
L90:
	;
	v413 = v407
	goto L91
L91:
	;
	v572 = v413
	goto L22
L92:
	;
	v421 = v389 + v345
	v423 = v421 + int32(1)
	if v423 == v190 {
		goto L52
	} else {
		goto L93
	}
L93:
	;
	v425 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 0, 1))))
	v427 = v425 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v427&int32(255)) {
		goto L52
	} else {
		goto L94
	}
L94:
	;
	v433 = v421 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = v433
	if v433 != v190 {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	v447 = v427 + v416*int32(10)
	if v344 != v242 {
		goto L102
	} else {
		goto L103
	}
L96:
	;
	v436 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 1))))
	if base.Ui32((v436-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		goto L51
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	if base.Ui32(v242) < base.Ui32(v344) {
		goto L51
	} else {
		goto L101
	}
L99:
	;
	if base.Ui32(v344) <= base.Ui32(v242) {
		goto L95
	} else {
		goto L100
	}
L100:
	;
	goto L51
L101:
	;
	goto L95
L102:
	;
	v572 = base.I64_extend_i32_u(v387)*int64(100) + base.I64_extend_i32_u(v344)*int64(100000000000) + base.I64_extend_i32_u(v447)&int64(255)
	goto L22
L103:
	;
	if base.Ui32(v241) < base.Ui32(v387) {
		goto L51
	} else {
		goto L104
	}
L104:
	;
	if v387 != v241 {
		goto L102
	} else {
		goto L105
	}
L105:
	;
	if base.Ui32(v243) < base.Ui32(v447&int32(255)) {
		goto L51
	} else {
		goto L106
	}
L106:
	;
	goto L102
L107:
	;
	v489 = base.I64_extend_i32_s(int32(0) - v469)
	goto L109
L108:
	;
	v489 = base.I64_extend_i32_u(v469)
	goto L109
L109:
	;
	v572 = v489
	goto L22
L110:
	;
	v503 = int64(0) - v497
	goto L112
L111:
	;
	v503 = v497
	goto L112
L112:
	;
	v572 = v503
	goto L22
L113:
	;
	if base.Ui64(int64(-9223372036854775807-1)) < base.Ui64(v516) {
		goto L51
	} else {
		goto L116
	}
L114:
	;
	v525 = v516
	goto L115
L115:
	;
	v572 = v525
	goto L22
L116:
	;
	v525 = int64(0) - v516
	goto L115
L117:
	;
	v537 = int64(-9223372036854775807 - 1)
	goto L119
L118:
	;
	v537 = int64(-1)
	goto L119
L119:
	;
	v572 = v537
	goto L22
}
func F__ZN22Item_func_vec_fromtext18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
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
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int64
	_ = v27
	var v28 int32
	_ = v28
	var v33 int64
	_ = v33
	var v36 int64
	_ = v36
	var v39 int64
	_ = v39
	var v44 int32
	_ = v44
	var v46 int64
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 int64
	_ = v55
	var v60 int32
	_ = v60
	v4 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 4)))
	v12 = int32(4)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	F_mem_root_dynamic_array_init(m, v13, v4, l0+int32(256), v12, v4)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		v23 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v23)
		if base.Ui32(v11) <= base.Ui32(v9) {
			v27 = int64(4)
			v28 = base.I32_div_u_s(v9, v11)
			v33 = base.I64_extend_i32_u(v28)<<(uint(int64(1))%64) - int64(2)
			if base.Ui64(v33) <= base.Ui64(v27) {
				v36 = v27
			} else {
				v36 = v33
			}
			if base.Ui64(int64(65532)) <= base.Ui64(v36) {
				v39 = int64(65532)
			} else {
				v39 = v36
			}
			v44 = base.I32_wrap_i64(v39) & int32(65532)
		} else {
			v44 = v12
		}
		v46 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18521988, 0, 4))))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18521900)
		v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
		v51 = v49 | int32(1)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v51)
		v55 = v46 * base.I64_extend_i32_u(v44)
		if base.I32_wrap_i64(int64(base.Ui64(v55)>>(uint(int64(32))%64))) != 0 {
			v60 = int32(-1)
		} else {
			v60 = base.I32_wrap_i64(v55)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v60
		return int32(0)
	}
}
func F__ZN22Item_splocal_row_field9set_valueEP3THDP11sp_rcontextPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32, int32) int32)(m, v6, l2)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
		v15 = F__ZN11sp_rcontext22set_variable_row_fieldEP3THDjjPP4Item(m, v9, l1, v13, v14, l3)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			return base.B2i32(v15 != int32(0))
		}
	}
}
func F__ZN22Item_splocal_row_field9this_itemEv(m *base.Module, l0 int32) int32 {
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
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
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
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 10476, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32, int32) int32)(m, v3, v5)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v13<<(uint(int32(2))%32))), 0, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 688, 4)))
		v21 = m.T0[v20].(func(*base.Module, int32, int32) int32)(m, v17, v18)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			return v21
		}
	}
}
func F__ZN22Item_timestamp_literal10val_nativeEP3THDP6Native(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
	v7 = F__ZNK26Timestamp_or_zero_datetime9to_nativeEP6Nativej(m, l0+int32(88), l2, v6)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZN22Item_timestamp_literal11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v47 int64
	_ = v47
	var v52 int64
	_ = v52
	var v57 int64
	_ = v57
	var v64 int64
	_ = v64
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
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
	var v99 int64
	_ = v99
	var v100 int32
	_ = v100
	var v103 int64
	_ = v103
	var v104 int64
	_ = v104
	var v105 int64
	_ = v105
	var v106 int64
	_ = v106
	var v115 int64
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	v11 = m.G1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(372))), 0, 4)))
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 1))))
	if v15 == int32(1) {
		v20 = base.AtomicLoad32_8u(m, int32(27460216), int32(0))
		if v20&int32(1) != 0 {
			v39 = int32(-2)
			v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27460208, 0, 1))))
			v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27460200, 0, 8)))
			if base.B2i32(v41&int32(1) == int32(0))&base.B2i32(v47 < int64(0)) != 0 {
				v70 = v39
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v70
				v80 = v70
			} else {
				v52 = v47 >> (uint(int64(63)) % 64)
				if v41&int32(1) != 0 {
					v57 = v47
				} else {
					v57 = v47 ^ v52 - v52
				}
				v64 = F_number_to_datetime_or_date(m, v57, int32(0), v9+int32(8), int64(0), v9+int32(44))
				mBase = m.M
				if v64 == int64(-1) {
					v70 = v39
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v70
					v80 = v70
				} else {
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
					if v68 != 0 {
						v80 = v68
					} else {
						v70 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v70
						v80 = v70
					}
				}
			}
			if v80 == int32(1) {
				v87 = v9 + int32(8)
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 4)))
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
				v93 = int32(100)
				v99 = base.I64_extend_i32_u(v90 + (v91+v92*v93)*v93)
				v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 32, 4)))
				if int32(0) < v100 {
					v103 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 20, 4))))
					v104 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4))))
					v105 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4))))
					v106 = int64(100)
					v115 = v103 + (v104+(v105+v99*v106)*v106)*v106
				} else {
					v115 = v99
				}
				v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 24, 4)))
				v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 28, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(9)
				v123 = F_longlong2decimal(m, v115, l1)
				mBase = m.M
				if v116 != 0 {
					v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v129 = base.I32_div_s(v125-int32(1), int32(9))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124+v129<<(uint(int32(2))%32)+int32(4))), 0, 4))) = v116 * int32(1000)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(6)
				} else {
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v117&int32(255) != int32(0)))
				v153 = l1
			} else {
				v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v146 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v146
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v146)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
				v153 = v146
			}
			m.G0 = v9 + int32(48)
			return v153
		} else {
			v24 = F___cxa_guard_acquire(m, int32(27460216))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				if v24 == int32(0) {
					v39 = int32(-2)
					v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27460208, 0, 1))))
					v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27460200, 0, 8)))
					if base.B2i32(v41&int32(1) == int32(0))&base.B2i32(v47 < int64(0)) != 0 {
						v70 = v39
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v70
						v80 = v70
					} else {
						v52 = v47 >> (uint(int64(63)) % 64)
						if v41&int32(1) != 0 {
							v57 = v47
						} else {
							v57 = v47 ^ v52 - v52
						}
						v64 = F_number_to_datetime_or_date(m, v57, int32(0), v9+int32(8), int64(0), v9+int32(44))
						mBase = m.M
						if v64 == int64(-1) {
							v70 = v39
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v70
							v80 = v70
						} else {
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
							if v68 != 0 {
								v80 = v68
							} else {
								v70 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v70
								v80 = v70
							}
						}
					}
					if v80 == int32(1) {
						v87 = v9 + int32(8)
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 4)))
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
						v93 = int32(100)
						v99 = base.I64_extend_i32_u(v90 + (v91+v92*v93)*v93)
						v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 32, 4)))
						if int32(0) < v100 {
							v103 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 20, 4))))
							v104 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4))))
							v105 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4))))
							v106 = int64(100)
							v115 = v103 + (v104+(v105+v99*v106)*v106)*v106
						} else {
							v115 = v99
						}
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 24, 4)))
						v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 28, 1))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(9)
						v123 = F_longlong2decimal(m, v115, l1)
						mBase = m.M
						if v116 != 0 {
							v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v129 = base.I32_div_s(v125-int32(1), int32(9))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124+v129<<(uint(int32(2))%32)+int32(4))), 0, 4))) = v116 * int32(1000)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(6)
						} else {
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v117&int32(255) != int32(0)))
						v153 = l1
					} else {
						v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						v146 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v146
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v146)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
						v153 = v146
					}
					m.G0 = v9 + int32(48)
					return v153
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27460200, 0, 8))) = int64(0)
					v34 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27460208, 0, 1))) = uint8(v34)
					F___cxa_guard_release(m, int32(27460216))
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return int32(0)
					} else {
						v39 = int32(-2)
						v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27460208, 0, 1))))
						v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27460200, 0, 8)))
						if base.B2i32(v41&int32(1) == int32(0))&base.B2i32(v47 < int64(0)) != 0 {
							v70 = v39
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v70
							v80 = v70
						} else {
							v52 = v47 >> (uint(int64(63)) % 64)
							if v41&int32(1) != 0 {
								v57 = v47
							} else {
								v57 = v47 ^ v52 - v52
							}
							v64 = F_number_to_datetime_or_date(m, v57, int32(0), v9+int32(8), int64(0), v9+int32(44))
							mBase = m.M
							if v64 == int64(-1) {
								v70 = v39
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v70
								v80 = v70
							} else {
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
								if v68 != 0 {
									v80 = v68
								} else {
									v70 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v70
									v80 = v70
								}
							}
						}
						if v80 == int32(1) {
							v87 = v9 + int32(8)
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 4)))
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
							v93 = int32(100)
							v99 = base.I64_extend_i32_u(v90 + (v91+v92*v93)*v93)
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 32, 4)))
							if int32(0) < v100 {
								v103 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 20, 4))))
								v104 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4))))
								v105 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4))))
								v106 = int64(100)
								v115 = v103 + (v104+(v105+v99*v106)*v106)*v106
							} else {
								v115 = v99
							}
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 24, 4)))
							v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 28, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(9)
							v123 = F_longlong2decimal(m, v115, l1)
							mBase = m.M
							if v116 != 0 {
								v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v129 = base.I32_div_s(v125-int32(1), int32(9))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124+v129<<(uint(int32(2))%32)+int32(4))), 0, 4))) = v116 * int32(1000)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(6)
							} else {
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v117&int32(255) != int32(0)))
							v153 = l1
						} else {
							v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							v146 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v146
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v146)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
							v153 = v146
						}
						m.G0 = v9 + int32(48)
						return v153
					}
				}
			}
		}
	} else {
		v77 = F__ZN8DatetimeC2EP3THDRK10my_timeval(m, v9+int32(8), v14, l0+int32(88))
		mBase = m.M
		v78 = m.ExcPending
		if v78 != 0 {
			return int32(0)
		} else {
			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 32, 4)))
			v80 = v79
			if v80 == int32(1) {
				v87 = v9 + int32(8)
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 4)))
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
				v93 = int32(100)
				v99 = base.I64_extend_i32_u(v90 + (v91+v92*v93)*v93)
				v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 32, 4)))
				if int32(0) < v100 {
					v103 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 20, 4))))
					v104 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4))))
					v105 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4))))
					v106 = int64(100)
					v115 = v103 + (v104+(v105+v99*v106)*v106)*v106
				} else {
					v115 = v99
				}
				v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 24, 4)))
				v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 28, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(9)
				v123 = F_longlong2decimal(m, v115, l1)
				mBase = m.M
				if v116 != 0 {
					v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v129 = base.I32_div_s(v125-int32(1), int32(9))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124+v129<<(uint(int32(2))%32)+int32(4))), 0, 4))) = v116 * int32(1000)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(6)
				} else {
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v117&int32(255) != int32(0)))
				v153 = l1
			} else {
				v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v146 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v146
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v146)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
				v153 = v146
			}
			m.G0 = v9 + int32(48)
			return v153
		}
	}
}

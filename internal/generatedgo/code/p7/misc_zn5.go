package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN5Field10store_textEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 48, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZN5Field11set_defaultEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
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
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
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
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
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
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v10 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(16780264)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 656, 4)))
		v17 = v8 + int32(12)
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v18
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v20
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v22
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v24
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v26
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v28
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 64, 4)))
		v35 = m.T0[v34].(func(*base.Module, int32, int32, int32) int32)(m, v31, l0, int32(0))
		mBase = m.M
		v38 = m.ExcPending
		if v38 != 0 {
			return int32(0)
		} else {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 32, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 656, 4)))
			v43 = v8 + int32(12)
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4))) = v44
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4))) = v46
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4))) = v48
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 20, 4))) = v50
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4))) = v52
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 24, 4))) = v54
			v84 = v35
			m.G0 = v8 + int32(32)
			return v84
		}
	} else {
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
		v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 288, 4)))
		v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 36, 4)))
		v60 = v58 - v59
		v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 156, 4)))
		v64 = m.T0[v63].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v65 = m.ExcPending
		if v65 != 0 {
			return int32(0)
		} else {
			if v64 != 0 {
				base.MemoryCopy(m, v61, v61+v60, v64)
			} else {
			}
			v68 = int32(0)
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 36, 4)))
			if base.Ui32(v69) < base.Ui32(v71) {
				v84 = v68
			} else {
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if base.Ui32(v73) < base.Ui32(v69) {
					v84 = v68
				} else {
					v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
					v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+v60)), 0, 1))))
					v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
					v81 = v75&(v77^v78) ^ v78
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))) = uint8(v81)
					v84 = v68
				}
			}
			m.G0 = v8 + int32(32)
			return v84
		}
	}
}
func F__ZN5Field11store_fieldEPS_(m *base.Module, l0 int32, l1 int32) int32 {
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
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 32, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZN5Field12do_field_intEPK10Copy_field(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 116, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int64)(m, v4)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 96, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 4)))
		v18 = m.T0[v17].(func(*base.Module, int32, int64, int32) int32)(m, v9, v7, int32(base.Ui32(v11&int32(32))>>(uint(int32(5))%32)))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZN5Field14store_time_decEPK13st_mysql_timej(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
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
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	switch v10 + int32(2) {
	case 0, 1:
		v50 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 1))) = uint8(v50)
		v55 = int32(0)
	case 2:
		v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
		v15 = int32(45)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 1))) = uint8(v15)
		v17 = int32(100)
		v18 = base.I32_div_u_s(v14, v17)
		v21 = int32(1)
		v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18&int32(255)<<(uint(v21)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))) = uint16(v23)
		v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v14-v18*v17)&int32(65535)<<(uint(v21)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2, 2))) = uint16(v32)
		v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 7, 1))) = uint8(v15)
		v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34<<(uint(v21)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 5, 2))) = uint16(v39)
		v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
		v42 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 10, 1))) = uint8(v42)
		v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41<<(uint(v21)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 2))) = uint16(v46)
		v55 = int32(10)
	case 3:
		v13 = F_my_datetime_to_str(m, l1, v7, l2)
		mBase = m.M
		v55 = v13
	case 4:
		v49 = F_my_time_to_str(m, l1, v7, l2)
		mBase = m.M
		v55 = v49
	default:
		v55 = int32(0)
	}
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 444, 4)))
	v59 = m.T0[v58].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		return int32(0)
	} else {
		v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 13, 1))))
		if v63&int32(32) != 0 {
			v70 = int32(18519836)
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 48, 4)))
			v73 = m.T0[v72].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v7, v55, v70)
			mBase = m.M
			v74 = m.ExcPending
			if v74 != 0 {
				return int32(0)
			} else {
				m.G0 = v7 + int32(32)
				return v73
			}
		} else {
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 444, 4)))
			v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v69 = m.ExcPending
			if v69 != 0 {
				return int32(0)
			} else {
				v70 = v68
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 48, 4)))
				v73 = m.T0[v72].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v7, v55, v70)
				mBase = m.M
				v74 = m.ExcPending
				if v74 != 0 {
					return int32(0)
				} else {
					m.G0 = v7 + int32(32)
					return v73
				}
			}
		}
	}
}
func F__ZN5Field15pos_in_intervalEPS_S0_(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	return float64(0.5)
}
func F__ZN5Field21make_item_field_spvarEP3THDRK16Spvar_definition(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(176))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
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
		if v7 != 0 {
			v17 = F__ZN10Item_fieldC2EP3THDP5Field(m, v7, l1, l0)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				return v7
			}
		} else {
			return v7
		}
	}
}
func F__ZN5Field25stored_field_make_mm_leafEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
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
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int64
	_ = v63
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v107 int64
	_ = v107
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v160 int64
	_ = v160
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v208 int64
	_ = v208
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v256 int64
	_ = v256
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v276 int32
	_ = v276
	v6 = int32(0)
	v12 = m.G0
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))))
	v19 = F_alloc_root(m, v15, v16+int32(1))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		if v19 == int32(0) {
			v276 = v6
			return v276
		} else {
			if v13 != 0 {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v27 != 0 {
					v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
					v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
					v34 = base.B2i32(v28&v29 != int32(0))
				} else {
					v34 = int32(0)
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))) = uint8(v34)
			} else {
			}
			v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 2))))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 396, 4)))
			v43 = m.T0[v42].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v19+base.B2i32(v13 != int32(0)), v38, v39, v40)
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				return int32(0)
			} else {
				switch l3 {
				case 0, 1:
					v239 = F_alloc_root(m, v15, int32(64))
					mBase = m.M
					v240 = m.ExcPending
					if v240 != 0 {
						m.ExcPending = 0
						m.G0 = v12
						F__ZSt9terminatev(m)
						mBase = m.M
						v246 = m.ExcPending
						if v246 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v239 == int32(0) {
							v276 = v6
						} else {
							v249 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 2, 1))) = uint8(v249)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 2))) = uint16(v249)
							v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 56, 8))) = int64(4294967299)
							v256 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 48, 8))) = v256
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 36, 8))) = v256
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 24, 4))) = v19
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 20, 4))) = v19
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 16, 4))) = l0
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 8, 8))) = int64(4294967297)
							v265 = int32(18558896)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 32, 4))) = v265
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 28, 4))) = v265
							v269 = int32(1)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 6, 2))) = uint16(v269)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 4, 1))) = uint8(base.B2i32(v253 != v249))
							v276 = v239
						}
						return v276
					}
				case 2:
					v90 = F_alloc_root(m, v15, int32(64))
					mBase = m.M
					v91 = m.ExcPending
					if v91 != 0 {
						m.ExcPending = 0
						m.G0 = v12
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
							v276 = v6
							return v276
						} else {
							v100 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 2, 1))) = uint8(v100)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 2))) = uint16(v100)
							v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 56, 8))) = int64(4294967299)
							v107 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 48, 8))) = v107
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 36, 8))) = v107
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 24, 4))) = v19
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 20, 4))) = v19
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 16, 4))) = l0
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 8))) = int64(4294967297)
							v116 = int32(18558896)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 32, 4))) = v116
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 28, 4))) = v116
							v120 = int32(1)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 6, 2))) = uint16(v120)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 1))) = uint8(base.B2i32(v104 != v100))
							v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if v126 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 20, 4))) = int32(18558960)
								v130 = int32(4)
							} else {
								v130 = v120
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v130)
							v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 9, 1))))
							if v132&int32(4) != 0 {
								return v90
							} else {
								v136 = F__Z24stored_field_cmp_to_itemP3THDP5FieldP4Item(m, v14, l0, l4)
								mBase = m.M
								v137 = m.ExcPending
								if v137 != 0 {
									return int32(0)
								} else {
									if v136 != 0 {
										return v90
									} else {
										v139 = int32(8)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1, 1))) = uint8(v139)
										return v90
									}
								}
							}
						}
					}
				case 3:
					v46 = F_alloc_root(m, v15, int32(64))
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						m.ExcPending = 0
						m.G0 = v12
						F__ZSt9terminatev(m)
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v46 == int32(0) {
							v276 = v6
							return v276
						} else {
							v56 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 2, 1))) = uint8(v56)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 2))) = uint16(v56)
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 56, 8))) = int64(4294967299)
							v63 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 48, 8))) = v63
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 36, 8))) = v63
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 4))) = v19
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 4))) = v19
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 4))) = l0
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 8))) = int64(4294967297)
							v72 = int32(18558896)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 32, 4))) = v72
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 28, 4))) = v72
							v76 = int32(1)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 6, 2))) = uint16(v76)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 1))) = uint8(base.B2i32(v60 != v56))
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if v82 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 4))) = int32(18558960)
								v86 = int32(4)
							} else {
								v86 = v76
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))) = uint8(v86)
							return v46
						}
					}
				case 4:
					v191 = F_alloc_root(m, v15, int32(64))
					mBase = m.M
					v192 = m.ExcPending
					if v192 != 0 {
						m.ExcPending = 0
						m.G0 = v12
						F__ZSt9terminatev(m)
						mBase = m.M
						v198 = m.ExcPending
						if v198 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v191 == int32(0) {
							v276 = v6
							return v276
						} else {
							v201 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 2, 1))) = uint8(v201)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 2))) = uint16(v201)
							v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 56, 8))) = int64(4294967299)
							v208 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 48, 8))) = v208
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 36, 8))) = v208
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 24, 4))) = v19
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 20, 4))) = v19
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 16, 4))) = l0
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 8, 8))) = int64(4294967297)
							v217 = int32(18558896)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 32, 4))) = v217
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 28, 4))) = v217
							v221 = int32(1)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 6, 2))) = uint16(v221)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 1))) = uint8(base.B2i32(v205 != v201))
							v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 9, 1))))
							if v226&int32(4) != 0 {
								v235 = int32(2)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 1, 1))) = uint8(v235)
								return v191
							} else {
								v229 = F__Z24stored_field_cmp_to_itemP3THDP5FieldP4Item(m, v14, l0, l4)
								mBase = m.M
								v230 = m.ExcPending
								if v230 != 0 {
									return int32(0)
								} else {
									if int32(0) <= v229 {
									} else {
										v233 = int32(4)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))) = uint8(v233)
									}
									v235 = int32(2)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 1, 1))) = uint8(v235)
									return v191
								}
							}
						}
					}
				case 5:
					v143 = F_alloc_root(m, v15, int32(64))
					mBase = m.M
					v144 = m.ExcPending
					if v144 != 0 {
						m.ExcPending = 0
						m.G0 = v12
						F__ZSt9terminatev(m)
						mBase = m.M
						v150 = m.ExcPending
						if v150 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v143 == int32(0) {
							v276 = v6
							return v276
						} else {
							v153 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 2, 1))) = uint8(v153)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 2))) = uint16(v153)
							v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 56, 8))) = int64(4294967299)
							v160 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 48, 8))) = v160
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 36, 8))) = v160
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 24, 4))) = v19
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 20, 4))) = v19
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 16, 4))) = l0
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8, 8))) = int64(4294967297)
							v169 = int32(18558896)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 32, 4))) = v169
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 28, 4))) = v169
							v173 = int32(1)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 6, 2))) = uint16(v173)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 1))) = uint8(base.B2i32(v157 != v153))
							v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 9, 1))))
							if v178&int32(4) != 0 {
								v187 = int32(2)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 1, 1))) = uint8(v187)
								return v143
							} else {
								v181 = F__Z24stored_field_cmp_to_itemP3THDP5FieldP4Item(m, v14, l0, l4)
								mBase = m.M
								v182 = m.ExcPending
								if v182 != 0 {
									return int32(0)
								} else {
									if int32(0) < v181 {
									} else {
										v185 = int32(4)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 1))) = uint8(v185)
									}
									v187 = int32(2)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 1, 1))) = uint8(v187)
									return v143
								}
							}
						}
					}
				default:
					v276 = v6
					return v276
				}
			}
		}
	}
}
func F__ZN5MyCTX6updateEPKhjPhPj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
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
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if l1 != 0 {
		v10 = l1
	} else {
		v10 = int32(18969488)
	}
	v11 = F_wolfSSL_EVP_CipherUpdate(m, v8, l3, l4, v10, l2)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 != int32(1) {
			v17 = int32(-101)
		} else {
			v17 = int32(0)
		}
		return v17
	}
}
func F__ZN5TABLE11add_tmp_keyEjjPFjPhES0_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v52 int32
	_ = v52
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v101 int32
	_ = v101
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int64
	_ = v132
	var v133 int64
	_ = v133
	var v136 int32
	_ = v136
	var v137 int64
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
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
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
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
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int64
	_ = v246
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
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
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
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
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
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
	var v306 int32
	_ = v306
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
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
	var v329 int32
	_ = v329
	var v346 int32
	_ = v346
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
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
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
	var v386 int32
	_ = v386
	v17 = m.G0
	v19 = v17 - int32(112)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = l1
	v25 = v21 + l1*int32(120)
	v32 = F_snprintf(m, v19+int32(48), int32(64), int32(8589203), v19+int32(32))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 60, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(24))), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(20))), 0, 4))) = v32 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(16))), 0, 4))) = v25 + int32(56)
	v52 = l2 << (uint(int32(2)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = v25 + int32(80)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = l2 * int32(28)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v19 + int32(44)
	v65 = F_multi_alloc_root(m, l0+int32(560), v19)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if v65 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 72, 4))) = v67
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 56, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 60, 4)))
	if v72 != 0 {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	goto L6
L6:
	;
	m.G0 = v19 + int32(112)
	return base.B2i32(v65 == int32(0))
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4))) = l2
	v101 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 64, 4))) = v101
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4))) = v101
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 1))) = uint8(v101)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 8))) = int64(35184372097024)
	if l5 != 0 {
		goto L16
	} else {
		goto L17
	}
L8:
	;
	goto L7
L9:
	;
	v74 = v69
	v75 = v19 + int32(48)
	v76 = v72
	goto L12
L10:
	;
	v88 = v69
	goto L11
L11:
	;
	v92 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))) = uint8(v92)
	goto L8
L12:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v78)
	if v78 == int32(0) {
		goto L8
	} else {
		goto L14
	}
L13:
	;
	v88 = v83
	goto L11
L14:
	;
	v82 = int32(1)
	v83 = v74 + v82
	v87 = v76 - v82
	if v87 != 0 {
		v74 = v83
		v75 = v75 + v82
		v76 = v87
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = int32(8193)
	goto L18
L17:
	;
	goto L18
L18:
	;
	if v52 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 80, 4)))
	base.MemoryFill(m, v111, int32(0), v52)
	goto L21
L20:
	;
	goto L21
L21:
	;
	v114 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 116, 4))) = v114
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 96, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 92, 4))) = v114
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 84, 8))) = int64(0)
	if l2 == v114 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 468, 4)))
	v351 = m.T0[v350].(func(*base.Module, int32, int32, int32, int32) int32)(m, v346, l1, int32(0), int32(1))
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L1
	} else {
		goto L48
	}
L23:
	;
	v123 = m.T0[l3].(func(*base.Module, int32) int32)(m, l4)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L1
	} else {
		goto L24
	}
L24:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v128 = v125 + v123<<(uint(int32(2))%32)
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v132 = int64(1) << (uint(base.I64_extend_i32_u(l1)) % 64)
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 48, 8))) = v132 | v133
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 56, 8))) = v137 | v132
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 102, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 27, 1))) = uint8(v142)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 8, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v147 = v123 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 22, 2))) = uint16(v147)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4))) = v141
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 8, 4))) = v144 - v145
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4, 4))) = v152 - v153
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 228, 4)))
	v158 = m.T0[v157].(func(*base.Module, int32) int32)(m, v141)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L1
	} else {
		goto L25
	}
L25:
	;
	v160 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 24, 2))) = uint16(v160)
	v163 = v158 & int32(65535)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 12, 4))) = v163
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 16, 4))) = v163
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 8, 4)))
	if v166 == v160 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 220, 4)))
	v179 = m.T0[v178].(func(*base.Module, int32) int32)(m, v141)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L1
	} else {
		goto L31
	}
L27:
	;
	v169 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 27, 1))) = uint8(v169)
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 8, 4)))
	if v171 == v169 {
		goto L26
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 16, 4))) = v163 + int32(1)
	goto L26
L30:
	;
	goto L29
L31:
	;
	v181 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 24, 2))))
	v182 = v179 | v181
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 24, 2))) = uint16(v182)
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 224, 4)))
	v186 = m.T0[v185].(func(*base.Module, int32) int32)(m, v141)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L1
	} else {
		goto L32
	}
L32:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 16, 4))) = v186 + v188
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 216, 4)))
	v193 = m.T0[v192].(func(*base.Module, int32) int32)(m, v141)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L1
	} else {
		goto L33
	}
L33:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 26, 1))) = uint8(v193)
	v197 = v193 & int32(255)
	v203 = int32(1)
	v204 = (base.B2i32(base.Ui32(int32(17)) < base.Ui32(v197)) | int32(base.Ui32(int32(98301))>>(uint(v197)%32))) & v203
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 20, 2))) = uint16(v204)
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4))) = v206 + v208
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 96, 4))) = v212 | int32(16384)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4))) = v207 + int32(28)
	if l2 == v203 {
		goto L22
	} else {
		goto L34
	}
L34:
	;
	v234 = l2 - int32(1)
	goto L35
L35:
	;
	v239 = m.T0[l3].(func(*base.Module, int32) int32)(m, l4)
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L1
	} else {
		goto L37
	}
L36:
	;
	goto L22
L37:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v244 = v241 + v239<<(uint(int32(2))%32)
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4)))
	v246 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 56, 8))) = v246 | v132
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4)))
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 102, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 27, 1))) = uint8(v251)
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 8, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v256 = v239 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 22, 2))) = uint16(v256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4))) = v250
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 8, 4))) = v253 - v254
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 4, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 4, 4))) = v261 - v262
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 228, 4)))
	v267 = m.T0[v266].(func(*base.Module, int32) int32)(m, v250)
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L1
	} else {
		goto L38
	}
L38:
	;
	v269 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 24, 2))) = uint16(v269)
	v272 = v267 & int32(65535)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 12, 4))) = v272
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 16, 4))) = v272
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 8, 4)))
	if v275 == v269 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 220, 4)))
	v288 = m.T0[v287].(func(*base.Module, int32) int32)(m, v250)
	mBase = m.M
	v289 = m.ExcPending
	if v289 != 0 {
		goto L1
	} else {
		goto L44
	}
L40:
	;
	v278 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 27, 1))) = uint8(v278)
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 8, 4)))
	if v280 == v278 {
		goto L39
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 16, 4))) = v272 + int32(1)
	goto L39
L43:
	;
	goto L42
L44:
	;
	v290 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 24, 2))))
	v291 = v288 | v290
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 24, 2))) = uint16(v291)
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 224, 4)))
	v295 = m.T0[v294].(func(*base.Module, int32) int32)(m, v250)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L1
	} else {
		goto L45
	}
L45:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 16, 4))) = v295 + v297
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 216, 4)))
	v302 = m.T0[v301].(func(*base.Module, int32) int32)(m, v250)
	mBase = m.M
	v303 = m.ExcPending
	if v303 != 0 {
		goto L1
	} else {
		goto L46
	}
L46:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 26, 1))) = uint8(v302)
	v306 = v302 & int32(255)
	v312 = int32(1)
	v313 = (base.B2i32(base.Ui32(int32(17)) < base.Ui32(v306)) | int32(base.Ui32(int32(98301))>>(uint(v306)%32))) & v312
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 20, 2))) = uint16(v313)
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4))) = v315 + v317
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 96, 4))) = v321 | int32(16384)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4))) = v316 + int32(28)
	v329 = v234 - v312
	if v329 != 0 {
		v234 = v329
		goto L35
	} else {
		goto L47
	}
L47:
	;
	goto L36
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = v351
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v354 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 660, 4)))
	if base.Ui32(v365) < base.Ui32(v363) {
		goto L53
	} else {
		goto L54
	}
L50:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 180, 4)))
	if v357 == int32(0) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	F__Z28infer_derived_key_statisticsP18st_select_lex_unitP6st_keyj(m, v357, v25, l2)
	mBase = m.M
	v361 = m.ExcPending
	if v361 != 0 {
		goto L1
	} else {
		goto L52
	}
L52:
	;
	goto L49
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 660, 4))) = v363
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v369 = v368
	goto L55
L54:
	;
	v369 = v364
	goto L55
L55:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 644, 4)))
	v371 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 644, 4))) = v370 + v371
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 648, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 648, 4))) = v375 + v371
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 656, 4)))
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 656, 4))) = v380 + v381
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 652, 4)))
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 652, 4))) = v385 + v386
	goto L6
}
func F__ZN5TABLE13field_to_fillEv(m *base.Module, l0 int32) int32 {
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
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v3 != 0 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 24, 4)))
		if v4 != 0 {
			v7 = v4
		} else {
			v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
			v7 = v6
		}
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
		v7 = v6
	}
	return v7
}
func F__ZN5TABLE16actual_key_flagsEP6st_key(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1864, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(base.Ui32(v4)>>(uint(int32(25))%32))&int32(4))), 0, 4)))
	return v10
}
func F__ZN5TABLE18key_storage_lengthEj(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v19 int32
	_ = v19
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v7 = v4 + l1*int32(120)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 84, 4)))
	if v8 != 0 {
		v19 = v8
		return v19
	} else {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 9, 1))))
		if v9&int32(2) != 0 {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 428, 4)))
			return v13
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 396, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
			v19 = v16 + v17
			return v19
		}
	}
}
func F__ZN5TABLE23hlindexes_on_delete_allEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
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
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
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
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int64
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v68 int32
	_ = v68
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	if v6 == int32(0) {
		v68 = int32(0)
		return v68
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4)))
		if v9 == int32(0) {
			v68 = int32(0)
			return v68
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 644, 4)))
			v15 = m.G0
			v17 = v15 - int32(16)
			m.G0 = v17
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
			if l1 != 0 {
				v24 = int32(748)
			} else {
				v24 = int32(744)
			}
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v24)), 0, 4)))
			v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, v20)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				if v27 == int32(0) {
					v36 = F__ZN11MHNSW_Share7acquireEPPS_P5TABLEb(m, v17+int32(12), l0, int32(1))
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
						if v36 == int32(0) {
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
							m.T0[v43].(func(*base.Module, int32, int32))(m, v38, v41)
							mBase = m.M
							v45 = m.ExcPending
							if v45 != 0 {
								return int32(0)
							} else {
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 8)))
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4)))
								m.T0[v54].(func(*base.Module, int32, int32, int32))(m, v38, base.B2i32(v47&int64(281474976710657) == int64(0)), v52)
								mBase = m.M
								v56 = m.ExcPending
								if v56 != 0 {
									return int32(0)
								} else {
									m.G0 = v17 + int32(16)
									if v27 != 0 {
										v68 = v27
									} else {
										v68 = int32(0)
									}
									return v68
								}
							}
						} else {
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 8)))
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4)))
							m.T0[v54].(func(*base.Module, int32, int32, int32))(m, v38, base.B2i32(v47&int64(281474976710657) == int64(0)), v52)
							mBase = m.M
							v56 = m.ExcPending
							if v56 != 0 {
								return int32(0)
							} else {
								m.G0 = v17 + int32(16)
								if v27 != 0 {
									v68 = v27
								} else {
									v68 = int32(0)
								}
								return v68
							}
						}
					}
				} else {
					m.G0 = v17 + int32(16)
					if v27 != 0 {
						v68 = v27
					} else {
						v68 = int32(0)
					}
					return v68
				}
			}
		}
	}
}
func F__ZN5TABLE24open_hlindexes_for_writeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	v2 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 644, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 648, 4)))
	if base.Ui32(v7) <= base.Ui32(v6) {
		v27 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v27
L2:
	;
	v10 = v6
	goto L3
L3:
	;
	v13 = F__ZN5TABLE12hlindex_openEj(m, l0, v10)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v27 = int32(1)
	goto L1
L5:
	;
	goto L4
L6:
	;
	return int32(0)
L7:
	;
	if v13 != 0 {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v17 = F__ZN5TABLE12hlindex_lockEj(m, l0)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	if v17 != 0 {
		goto L5
	} else {
		goto L10
	}
L10:
	;
	v20 = v10 + int32(1)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 648, 4)))
	if base.Ui32(v20) < base.Ui32(v22) {
		v10 = v20
		goto L3
	} else {
		goto L11
	}
L11:
	;
	v27 = v2
	goto L1
}
func F__ZN5TABLE30insert_all_rows_into_tmp_tableEP3THDPS_P15TMP_TABLE_PARAMb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v15 int32
	_ = v15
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
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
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
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int64
	_ = v82
	var v83 int32
	_ = v83
	var v87, v87__h uint64
	_, _ = v87, v87__h
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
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
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int64
	_ = v135
	var v137 int64
	_ = v137
	var v139 int32
	_ = v139
	var v140 int64
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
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
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v163 int64
	_ = v163
	var v164 int64
	_ = v164
	var v169 int64
	_ = v169
	var v172 int64
	_ = v172
	var v179 int32
	_ = v179
	var v180 int64
	_ = v180
	var v181 int64
	_ = v181
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int64
	_ = v194
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v208 int64
	_ = v208
	var v209 int64
	_ = v209
	var v214 int64
	_ = v214
	var v217 int64
	_ = v217
	var v222 int64
	_ = v222
	var v224 int64
	_ = v224
	var v228 int32
	_ = v228
	var v229 int64
	_ = v229
	var v230 int64
	_ = v230
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v325 int32
	_ = v325
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v345 int32
	_ = v345
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v406 int32
	_ = v406
	v11, v11__h = 0x0, 0x0
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	if l4 != 0 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v17 + int32(16)
	return v406
L2:
	;
	v406 = int32(1)
	goto L1
L3:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v375 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 352, 4))) = v375
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 404, 4))) = v375
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 4)))
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 644, 4)))
	v381 = m.T0[v380].(func(*base.Module, int32) int32)(m, v374)
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L8
	} else {
		goto L107
	}
L4:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 4)))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 40, 4)))
	m.T0[v357].(func(*base.Module, int32, int32, int32))(m, v354, v345, int32(0))
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L8
	} else {
		goto L106
	}
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v20 = F__ZN7handler18ha_delete_all_rowsEv(m, v19)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 396, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32) int32)(m, v25)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L8
	} else {
		goto L11
	}
L8:
	;
	return int32(0)
L9:
	;
	if v20 != 0 {
		v345 = v20
		goto L4
	} else {
		goto L10
	}
L10:
	;
	goto L7
L11:
	;
	if v28 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v33 = F__ZN7handler18ha_disable_indexesE6BitmapILj64EEb(m, v30, int64(0), int32(0))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L8
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 404, 4)))
	switch v36 - int32(1) {
	case 0:
		goto L19
	case 1:
		goto L18
	default:
		v60 = v35
		goto L16
	}
L15:
	;
	goto L14
L16:
	;
	v62 = int32(1)
	v64 = F__ZN7handler22ha_rnd_init_with_errorEb(m, v60, v62)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L8
	} else {
		goto L21
	}
L17:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v53)), 0, 4)))
	v57 = m.T0[v56].(func(*base.Module, int32) int32)(m, v35)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L8
	} else {
		goto L20
	}
L18:
	;
	v48 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 352, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 404, 4))) = v48
	v53 = int32(644)
	goto L17
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 388, 4))) = int32(64)
	v41 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 404, 4))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 352, 4))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 332, 4))) = v41
	v53 = int32(636)
	goto L17
L20:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v60 = v59
	goto L16
L21:
	;
	if v64 != 0 {
		v406 = v62
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 515, 1))))
	if v66 == int32(1) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v99 = int32(0)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v103 = F__ZN7handler11ha_rnd_nextEPh(m, v101, v102)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L8
	} else {
		goto L30
	}
L24:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 340, 4)))
	v73 = m.T0[v72].(func(*base.Module, int32, int32) int32)(m, v69, int32(23))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L8
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 320, 4)))
	v79 = m.T0[v78].(func(*base.Module, int32, int32) int32)(m, v75, int32(16))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L8
	} else {
		goto L28
	}
L27:
	;
	goto L23
L28:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 192, 8)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 1024, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 24, 8))) = v82
	v87, v87__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v83, int32(1032), v87, v87__h)
	base.Simd_p_v128_store(m, v83, int32(1048), v11, v11__h)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 724, 4)))
	m.T0[v94].(func(*base.Module, int32, int64, int32))(m, v83, v82, int32(0))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L8
	} else {
		goto L29
	}
L29:
	;
	goto L23
L30:
	;
	if v103 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	goto L34
L32:
	;
	v325 = v99
	goto L33
L33:
	;
	v334 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 515, 1))))
	if v334 != 0 {
		v406 = v99
		goto L1
	} else {
		goto L103
	}
L34:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 32, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 3568, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 3568, 4))) = v129 + int32(1)
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 32, 4)))
	v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 10112, 8)))
	v137 = v135 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 10112, 8))) = v137
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 48, 4)))
	v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 4544, 8)))
	if base.Ui64(v140) < base.Ui64(v137) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v325 = v242
	goto L33
L36:
	;
	F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v134)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L8
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 1064, 4)))
	if v144 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	goto L38
L40:
	;
	if v242 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L41:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 648, 4)))
	v149 = m.T0[v148].(func(*base.Module, int32, int32) int32)(m, v126, v125)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L8
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 32, 4)))
	v155 = m.G0
	v157 = v155 - int32(16)
	m.G0 = v157
	v160 = F_gettimeofday(m, v157)
	mBase = m.M
	if v160 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L44:
	;
	v242 = v149
	goto L40
L45:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 16, 8))) = v172
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 10640, 4)))
	if v179 != 0 {
		goto L51
	} else {
		goto L52
	}
L46:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8))) = v172
	m.G0 = v157 + int32(16)
	goto L45
L47:
	;
	v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 8, 8)))
	v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 8)))
	v172 = v163 + v164*int64(1000000)
	goto L46
L48:
	;
	goto L49
L49:
	;
	v169 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8)))
	v172 = v169 + int64(1)
	goto L46
L50:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 648, 4)))
	v189 = m.T0[v188].(func(*base.Module, int32, int32) int32)(m, v126, v125)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L8
	} else {
		goto L54
	}
L51:
	;
	v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 8)))
	v181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 10648, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 8))) = v180 + (v172 - v181)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 10640, 4))) = int32(0)
	goto L53
L52:
	;
	goto L53
L53:
	;
	goto L50
L54:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 32, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 1064, 4)))
	v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 8))) = v194 + int64(1)
	v200 = m.G0
	v202 = v200 - int32(16)
	m.G0 = v202
	v205 = F_gettimeofday(m, v202)
	mBase = m.M
	if v205 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 16, 8)))
	v224 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 8, 8))) = v217 - v222 + v224
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 10640, 4)))
	if v228 != 0 {
		goto L61
	} else {
		goto L62
	}
L56:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8))) = v217
	m.G0 = v202 + int32(16)
	goto L55
L57:
	;
	v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 8, 8)))
	v209 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 8)))
	v217 = v208 + v209*int64(1000000)
	goto L56
L58:
	;
	goto L59
L59:
	;
	v214 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8)))
	v217 = v214 + int64(1)
	goto L56
L60:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 24, 4)))
	if v236 == int32(0) {
		v242 = v189
		goto L40
	} else {
		goto L64
	}
L61:
	;
	v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 8)))
	v230 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 10648, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 8))) = v229 + (v217 - v230)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 10640, 4))) = int32(0)
	goto L63
L62:
	;
	goto L63
L63:
	;
	goto L60
L64:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 10648, 8))) = v217
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 10640, 4))) = v236
	goto L65
L65:
	;
	v242 = v189
	goto L40
L66:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
	if v263 != 0 {
		goto L72
	} else {
		goto L73
	}
L67:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 96, 4)))
	v252 = m.T0[v251].(func(*base.Module, int32, int32, int32) int32)(m, v248, v242, int32(3))
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L8
	} else {
		goto L68
	}
L68:
	;
	if v252 == int32(0) {
		goto L66
	} else {
		goto L69
	}
L69:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	v260 = F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb(m, l1, l2, v256, l3+int32(36), v242, int32(1), v17+int32(15))
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L8
	} else {
		goto L70
	}
L70:
	;
	if v260 != 0 {
		goto L2
	} else {
		goto L71
	}
L71:
	;
	goto L66
L72:
	;
	v265 = l1 + int32(5244)
	v266 = F___pthread_mutex_lock(m, v265)
	mBase = m.M
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10408, 4)))
	if v268 != 0 {
		goto L76
	} else {
		goto L77
	}
L73:
	;
	goto L74
L74:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10632, 4)))
	if v310 != 0 {
		goto L97
	} else {
		goto L98
	}
L75:
	;
	if v285 != 0 {
		goto L89
	} else {
		goto L90
	}
L76:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 4)))
	v285 = v269
	goto L75
L77:
	;
	goto L78
L78:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
	switch v271 - int32(4) {
	case 0, 1:
		goto L85
	default:
		goto L80
	case 4, 5:
		goto L84
	case 6:
		goto L82
	case 8, 9, 10, 11:
		v283 = int32(1927)
		goto L79
	case 12, 13:
		goto L83
	case 14, 15:
		goto L81
	}
L79:
	;
	v285 = v283
	goto L75
L80:
	;
	v283 = int32(0)
	goto L79
L81:
	;
	v285 = int32(1159)
	goto L75
L82:
	;
	v285 = int32(4052)
	goto L75
L83:
	;
	v285 = int32(1053)
	goto L75
L84:
	;
	v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10446, 1))))
	if v277 != 0 {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	v285 = int32(1317)
	goto L75
L86:
	;
	v278 = int32(4192)
	goto L88
L87:
	;
	v278 = int32(1969)
	goto L88
L88:
	;
	v285 = v278
	goto L75
L89:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10408, 4)))
	if v286 != 0 {
		goto L93
	} else {
		goto L94
	}
L90:
	;
	goto L91
L91:
	;
	v309 = F___pthread_mutex_unlock(m, v265)
	mBase = m.M
	goto L3
L92:
	;
	F_my_message(m, v285, v304, int32(0))
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L8
	} else {
		goto L96
	}
L93:
	;
	v304 = v286 + int32(4)
	goto L92
L94:
	;
	goto L95
L95:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v290 = int32(1000)
	v293 = base.I32_div_s(v285-v290, v290)
	v294 = int32(2)
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289+v293<<(uint(v294)%32))), 0, 4)))
	v299 = base.I32_rem_s(v285, v290)
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+v299<<(uint(v294)%32))), 0, 4)))
	v304 = v303
	goto L92
L96:
	;
	goto L91
L97:
	;
	F__ZN10Apc_target20process_apc_requestsEb(m, l1+int32(10624), int32(0))
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L8
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v316 = F__ZN7handler11ha_rnd_nextEPh(m, v314, v315)
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L8
	} else {
		goto L101
	}
L100:
	;
	goto L99
L101:
	;
	if v316 == int32(0) {
		goto L34
	} else {
		goto L102
	}
L102:
	;
	goto L35
L103:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v336 = F__ZN7handler18ha_end_bulk_insertEv(m, v335)
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L8
	} else {
		goto L104
	}
L104:
	;
	if v336 == int32(0) {
		v406 = v99
		goto L1
	} else {
		goto L105
	}
L105:
	;
	v345 = v325
	goto L4
L106:
	;
	goto L3
L107:
	;
	goto L2
}
func F__ZN5TABLE41prepare_triggers_for_delete_stmt_or_eventEv(m *base.Module, l0 int32) int32 {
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
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	v2 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v6 == v2 {
		v31 = v2
		return v31
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 4)))
		if v9 != v10 {
			v12 = v9 - v10
			if v12 != 0 {
				base.MemoryFill(m, v10, int32(0), v12)
			} else {
			}
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
			v17 = v15
		} else {
			v17 = v6
		}
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
		if v18 == int32(0) {
			v31 = v2
			return v31
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 340, 4)))
			v25 = m.T0[v24].(func(*base.Module, int32, int32) int32)(m, v21, int32(39))
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				v31 = int32(1)
				return v31
			}
		}
	}
}
func F__ZN5TABLE9OPT_RANGE9get_costsEP13ALL_READ_COST(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4, v4__h uint64
	_, _ = v4, v4__h
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v11 float64
	_ = v11
	var v13 int64
	_ = v13
	var v15 int64
	_ = v15
	base.Simd_p_fx450(m, l0, l1)
	v11 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8))) = v11
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8))) = v13
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8))) = v15
	return
}
func F__ZN5VSec9C2EP3THDP4ItemPKcy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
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
	var v21 int32
	_ = v21
	var v22 int64
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int64
	_ = v40
	var v45 int64
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v90 int32
	_ = v90
	var v94 int64
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int64
	_ = v102
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v112 int64
	_ = v112
	var v117 int32
	_ = v117
	var v123 int64
	_ = v123
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v154 int32
	_ = v154
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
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
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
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
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 float64
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v217 float64
	_ = v217
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v227 int32
	_ = v227
	var v235 int64
	_ = v235
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v256 int32
	_ = v256
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v301 int32
	_ = v301
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v319 int64
	_ = v319
	var v331 int32
	_ = v331
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v344 int64
	_ = v344
	var v348 int32
	_ = v348
	var v352 int64
	_ = v352
	var v356 int32
	_ = v356
	var v359 int64
	_ = v359
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v394 int32
	_ = v394
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v409 int32
	_ = v409
	var v420 int32
	_ = v420
	var v424 int64
	_ = v424
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v485 int32
	_ = v485
	var v495 int32
	_ = v495
	var v499 int32
	_ = v499
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v533 int32
	_ = v533
	var v536 int32
	_ = v536
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v555 int32
	_ = v555
	var v560 int32
	_ = v560
	var v568 int32
	_ = v568
	var v582 int32
	_ = v582
	var v587 int32
	_ = v587
	var v593 int32
	_ = v593
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v604 int32
	_ = v604
	var v609 int32
	_ = v609
	var v615 int32
	_ = v615
	var v624 int32
	_ = v624
	var v626 int32
	_ = v626
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v641 int32
	_ = v641
	var v646 int32
	_ = v646
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v666 int32
	_ = v666
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v673 int32
	_ = v673
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v684 int32
	_ = v684
	var v687 int32
	_ = v687
	var v690 int32
	_ = v690
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v700 int32
	_ = v700
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v712 int32
	_ = v712
	var v716 int32
	_ = v716
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v745 int32
	_ = v745
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v758 int32
	_ = v758
	var v760 int32
	_ = v760
	var v762 int32
	_ = v762
	var v769 int32
	_ = v769
	var v770 int32
	_ = v770
	var v772 int32
	_ = v772
	var v779 int32
	_ = v779
	var v789 int32
	_ = v789
	var v799 int32
	_ = v799
	var v808 int32
	_ = v808
	var v829 int32
	_ = v829
	var v832 int32
	_ = v832
	var v839 int32
	_ = v839
	var v843 int32
	_ = v843
	var v845 int32
	_ = v845
	var v851 int32
	_ = v851
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v863 int32
	_ = v863
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v871 int32
	_ = v871
	var v876 int32
	_ = v876
	var v880 int32
	_ = v880
	var v881 int32
	_ = v881
	var v882 int32
	_ = v882
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v897 int32
	_ = v897
	var v902 int32
	_ = v902
	var v904 int32
	_ = v904
	var v905 int32
	_ = v905
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v917 int32
	_ = v917
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v922 int32
	_ = v922
	var v925 int32
	_ = v925
	var v939 int32
	_ = v939
	var v943 int32
	_ = v943
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v962 int32
	_ = v962
	var v963 int32
	_ = v963
	var v964 int32
	_ = v964
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v980 int32
	_ = v980
	v13 = m.G0
	v15 = v13 - int32(1152)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
	if v18 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v15 + int32(1152)
	return l0
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 132, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32) int64)(m, l2)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 92, 4)))
	v201 = m.T0[v200].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L5
	} else {
		goto L38
	}
L5:
	;
	return int32(0)
L6:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))))
	v27 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v27
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))) = uint8(v27)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v27
	v33 = int32(1)
	v37 = (v26 ^ v33) & base.B2i32(v22 < int64(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(v37)
	v40 = v22 >> (uint(int64(63)) % 64)
	if v26&v33 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v45 = v22
	goto L9
L8:
	;
	v45 = v22 ^ v40 - v40
	goto L9
L9:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v45
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v47)
	if v47 != 0 {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	if base.Ui64(v45) <= base.Ui64(l4) {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v50 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))) = uint8(v50)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = l4
	v54 = v15 + int32(104)
	base.MemoryFill(m, v54, int32(0), int32(516))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 624, 8))) = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 104, 4))) = int32(16058420)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 632, 1))) = uint8(v26)
	v65 = v54 | int32(4)
	if v26&v50 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v70 = int32(10)
	goto L14
L13:
	;
	v70 = int32(-10)
	goto L14
L14:
	;
	v75 = m.G0
	v77 = v75 - int32(80)
	if int64(0) <= v22 {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519940, 0, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 40, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 1168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v65
	v192 = m.T0[v182].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v15+int32(640), int32(512), v185, v15)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L5
	} else {
		goto L36
	}
L16:
	;
	goto L15
L17:
	;
	v96 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 64, 1))) = uint8(v96)
	v99 = v77 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v94) {
		goto L23
	} else {
		goto L24
	}
L18:
	;
	if v22 != int64(0) {
		v94 = v22
		v95 = v65
		goto L17
	} else {
		goto L21
	}
L19:
	;
	if int32(0) <= v70 {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v82 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))) = uint8(v82)
	v94 = int64(0) - v22
	v95 = v65 + int32(1)
	goto L17
L21:
	;
	v90 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 2))) = uint16(v90)
	goto L16
L22:
	;
	v162 = v95 - int32(1)
	v163 = v154
	goto L33
L23:
	;
	v102 = v94
	v105 = v99
	goto L26
L24:
	;
	v123 = v94
	v126 = v99
	goto L25
L25:
	;
	v133 = base.I32_wrap_i64(v123)
	v134 = v126
	goto L30
L26:
	;
	v110 = v105 - int32(1)
	v112 = base.I64_div_u_s(v102, int64(10))
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v102+v112*int64(4294967286)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))) = uint8(v117)
	if base.Ui64(int64(21474836479)) < base.Ui64(v102) {
		v102 = v112
		v105 = v110
		goto L26
	} else {
		goto L28
	}
L27:
	;
	if base.Ui64(v102) < base.Ui64(int64(10)) {
		v154 = v110
		goto L22
	} else {
		goto L29
	}
L28:
	;
	goto L27
L29:
	;
	v123 = v112
	v126 = v110
	goto L25
L30:
	;
	v139 = v134 - int32(1)
	v141 = base.I32_div_u_s(v133, int32(10))
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v141*int32(246)+v133)&int32(255))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))) = uint8(v147)
	if base.Ui32(int32(9)) < base.Ui32(v133) {
		v133 = v141
		v134 = v139
		goto L30
	} else {
		goto L32
	}
L31:
	;
	v154 = v139
	goto L22
L32:
	;
	goto L31
L33:
	;
	v167 = int32(1)
	v168 = v162 + v167
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))) = uint8(v169)
	if v169 != 0 {
		v162 = v168
		v163 = v163 + v167
		goto L33
	} else {
		goto L35
	}
L34:
	;
	goto L16
L35:
	;
	goto L34
L36:
	;
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l1, int32(1), int32(1292), v15+int32(640))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L5
	} else {
		goto L37
	}
L37:
	;
	goto L1
L38:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 56, 4)))
	v205 = m.T0[v204].(func(*base.Module, int32) int32)(m, v201)
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L5
	} else {
		goto L39
	}
L39:
	;
	if v205 == int32(1) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 128, 4)))
	v211 = m.T0[v210].(func(*base.Module, int32) float64)(m, l2)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L5
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 64, 4))) = v15 + int32(68)
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 168, 4)))
	v311 = m.T0[v310].(func(*base.Module, int32, int32) int32)(m, l2, v15+int32(48))
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L5
	} else {
		goto L59
	}
L43:
	;
	v214 = base.F64_lt(v211, float64(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(v214)
	if v214 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v217 = base.F64_neg(v211)
	goto L46
L45:
	;
	v217 = v211
	goto L46
L46:
	;
	v219 = base.F64_gt(v217, float64(9.223372036854776e+18))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))) = uint8(v219)
	if v219 != 0 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	v264 = v15 + int32(104)
	v265 = int32(0)
	base.MemoryFill(m, v264, v265, int32(516))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 624, 8))) = v211
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 104, 4))) = int32(16058324)
	v276 = v264 | int32(4)
	v278 = F_my_gcvt(m, v211, int32(1), int32(512), v276, v265)
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L5
	} else {
		goto L56
	}
L48:
	;
	v256 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))) = uint8(v256)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = l4
	goto L47
L49:
	;
	v221 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v221
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v221
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(9223372036854775807)
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v227)
	if base.Ui64(int64(9223372036854775806)) < base.Ui64(l4) {
		goto L47
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v235 = base.I64_trunc_sat_f64_u(v217)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v235
	v241 = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_sub(v217, base.F64_floor(v217)), float64(1e+09)))
	v242 = int32(1000)
	v243 = base.I32_div_u_s(v241, v242)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v243
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v241 - v243*v242
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v249)
	if v249 != 0 {
		goto L1
	} else {
		goto L54
	}
L52:
	;
	if v227&int32(1) == int32(0) {
		goto L48
	} else {
		goto L53
	}
L53:
	;
	goto L47
L54:
	;
	if base.Ui64(v235) <= base.Ui64(l4) {
		goto L1
	} else {
		goto L55
	}
L55:
	;
	goto L48
L56:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519940, 0, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 40, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 1168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = v276
	v294 = m.T0[v282].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v15+int32(640), int32(512), v285, v15+int32(16))
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L5
	} else {
		goto L57
	}
L57:
	;
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l1, int32(1), int32(1292), v15+int32(640))
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L5
	} else {
		goto L58
	}
L58:
	;
	goto L1
L59:
	;
	v314 = base.B2i32(v311 == int32(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v314)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4))) = v311
	if v311 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v319 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 8))) = v319
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v319
	goto L1
L61:
	;
	goto L62
L62:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4)))
	if v331 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L63:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(base.B2i32(v420 != int32(0)))
	v424 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))) = uint8(base.B2i32(base.Ui64(int64(9223372036854775806)) < base.Ui64(v424)))
	v428 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
	if v428 != 0 {
		goto L85
	} else {
		goto L86
	}
L64:
	;
	v364 = int32(0)
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 4, 4)))
	if v366 != 0 {
		goto L70
	} else {
		goto L71
	}
L65:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v359
	v361 = v356
	goto L64
L66:
	;
	v356 = int32(-1)
	v359 = int64(0)
	goto L65
L67:
	;
	goto L68
L68:
	;
	v339 = base.I32_div_s(v331-int32(1), int32(9))
	v341 = v339 << (uint(int32(2)) % 32)
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 16, 4)))
	v344 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341+v342)), 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v344
	if v331 < int32(10) {
		v361 = v339
		goto L64
	} else {
		goto L69
	}
L69:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 16, 4)))
	v352 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348+v341-int32(4))), 0, 4))))
	v356 = v339
	v359 = v352*int64(1000000000) + v344
	goto L65
L70:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 16, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367+v361<<(uint(int32(2))%32)+int32(4))), 0, 4)))
	v375 = base.I32_div_s(v373, int32(1000))
	v376 = v375
	goto L72
L71:
	;
	v376 = v364
	goto L72
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(8))), 0, 4))) = v376
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 4, 4)))
	if v378 != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 16, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v361<<(uint(int32(2))%32)+int32(4))), 0, 4)))
	v387 = base.I32_rem_s(v385, int32(1000))
	v388 = v387
	goto L75
L74:
	;
	v388 = v364
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(16))), 0, 4))) = v388
	if v361 < int32(2) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 12, 1))))
	goto L63
L77:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 16, 4)))
	v399 = v394
	v400 = v361 - int32(1)
	goto L78
L78:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 4)))
	if v403 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(9223372036854775807)
	goto L76
L80:
	;
	v409 = v400 - int32(1)
	if v409 != 0 {
		v399 = v399 + int32(4)
		v400 = v409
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
	goto L76
L84:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
	v437 = v15 + int32(108)
	v438 = int32(0)
	v439 = int32(512)
	base.MemoryFill(m, v437, v438, v439)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 620, 4))) = v435
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 104, 4))) = int32(16058544)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 640, 4))) = v439
	v447 = v15 + int32(640)
	v450 = int32(32)
	v459 = m.G0
	v460 = int32(16)
	v461 = v459 - v460
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 4, 4)))
	v463 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 2))))
	v467 = base.I32_rem_s(v463-int32(1), int32(9))
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435+v460)), 0, 4)))
	if v463 == v438 {
		goto L91
	} else {
		goto L92
	}
L85:
	;
	if base.Ui64(v424) < base.Ui64(int64(9223372036854775807)) {
		goto L1
	} else {
		goto L88
	}
L86:
	;
	if base.Ui64(v424) <= base.Ui64(l4) {
		goto L85
	} else {
		goto L87
	}
L87:
	;
	v430 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))) = uint8(v430)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = l4
	goto L84
L88:
	;
	goto L84
L89:
	;
	v960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519940, 0, 4)))
	v961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v960)), 40, 4)))
	v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v962)), 0, 4)))
	v964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963)), 1168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4))) = v437
	v973 = m.T0[v961].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v15+int32(640), int32(512), v964, v15+int32(32))
	mBase = m.M
	v974 = m.ExcPending
	if v974 != 0 {
		goto L5
	} else {
		goto L210
	}
L90:
	;
	v593 = v582 & int32(65535)
	if int32(0)-v593 == v462 {
		goto L115
	} else {
		goto L116
	}
L91:
	;
	v582 = int32(0)
	v587 = v470
	goto L90
L92:
	;
	goto L93
L93:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 0, 4)))
	if v474 != 0 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	v533 = base.I32_rem_u_s((v520-int32(1))&int32(65535), int32(9))
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533<<(uint(int32(2))%32))), 16035024, 4)))
	if v524 < v536 {
		goto L109
	} else {
		goto L110
	}
L95:
	;
	v520 = v463
	v522 = v470
	v524 = v474
	goto L94
L96:
	;
	goto L97
L97:
	;
	v476 = v470 + int32(4)
	v479 = v463 + (v467 ^ int32(-1))
	v481 = v479 & int32(65535)
	if v481 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v582 = int32(0)
	v587 = v476
	goto L90
L99:
	;
	goto L100
L100:
	;
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 4)))
	if v485 != 0 {
		v520 = v479
		v522 = v476
		v524 = v485
		goto L94
	} else {
		goto L101
	}
L101:
	;
	v495 = v481
	v499 = v470 + int32(8)
	goto L103
L102:
	;
	v520 = v503
	v522 = v508 - int32(4)
	v524 = v506
	goto L94
L103:
	;
	v503 = v495 - int32(9)
	v505 = v503 & int32(65535)
	if v505 != 0 {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	v582 = int32(0)
	v587 = v499
	goto L90
L105:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 0, 4)))
	v508 = v499 + int32(4)
	if v506 == int32(0) {
		v495 = v505
		v499 = v508
		goto L103
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	goto L104
L108:
	;
	goto L102
L109:
	;
	v544 = v520
	v545 = v533
	goto L112
L110:
	;
	v568 = v520
	goto L111
L111:
	;
	v582 = v568
	v587 = v522
	goto L90
L112:
	;
	v552 = int32(1)
	v553 = v544 - v552
	v555 = v545 - v552
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555&int32(65535)<<(uint(int32(2))%32))), 16035024, 4)))
	if v524 < v560 {
		v544 = v553
		v545 = v555
		goto L112
	} else {
		goto L114
	}
L113:
	;
	v568 = v553
	goto L111
L114:
	;
	goto L113
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 12, 4))) = int32(0)
	v601 = int32(1)
	v602 = v461 + int32(12)
	goto L117
L116:
	;
	v601 = v593
	v602 = v587
	goto L117
L117:
	;
	v604 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 12, 1))))
	goto L119
L119:
	;
	goto L120
L120:
	;
	if base.Ui32(v601) <= base.Ui32(int32(1)) {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v609 = int32(1)
	goto L123
L122:
	;
	v609 = v601
	goto L123
L123:
	;
	goto L125
L125:
	;
	goto L126
L126:
	;
	v615 = v604 + (v609 + (base.B2i32(v462 != int32(0)) + v462))
	goto L129
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 4))) = v658
	v666 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437+v658)), 0, 1))) = uint8(v666)
	v668 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 12, 1))))
	if v668 != 0 {
		goto L155
	} else {
		goto L156
	}
L129:
	;
	goto L130
L130:
	;
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 4)))
	v626 = v624 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 4))) = v626
	if v615 < v624 {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v657 = v462
	v658 = v615
	v660 = v601
	v661 = v462
	goto L127
L141:
	;
	goto L142
L142:
	;
	v629 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 12, 1))))
	v630 = int32(0)
	v631 = v615 - v626
	v636 = v631 - base.B2i32(v462 != v630)&base.B2i32(v462 < v631)
	v637 = v462 - v636
	v638 = base.B2i32(v462 < v636)
	if v462 < v636 {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v639 = v630
	goto L145
L144:
	;
	v639 = v637
	goto L145
L145:
	;
	v641 = int32(0)
	if v462 < v636 {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v646 = v637
	goto L148
L147:
	;
	v646 = v641
	goto L148
L148:
	;
	goto L149
L149:
	;
	goto L151
L151:
	;
	goto L152
L152:
	;
	goto L154
L154:
	;
	v657 = v639
	v658 = v629 + (v639 + v609 + base.B2i32(v639 != v641))
	v660 = v646 + v601
	v661 = v639
	goto L127
L155:
	;
	v669 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 1))) = uint8(v669)
	v673 = v15 + int32(109)
	goto L157
L156:
	;
	v673 = v437
	goto L157
L157:
	;
	if v661 == int32(0) {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v829 = v609 - v660 - base.B2i32(v660 == int32(0))
	if v829 != 0 {
		goto L183
	} else {
		goto L184
	}
L159:
	;
	v676 = v673 + v609
	v677 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 0, 1))) = uint8(v677)
	v680 = v676 + int32(1)
	if int32(0) < v661 {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	v684 = int32(0)
	if v684 < v660 {
		goto L163
	} else {
		goto L164
	}
L161:
	;
	v799 = v680
	goto L162
L162:
	;
	if v657 == v661 {
		goto L158
	} else {
		goto L181
	}
L163:
	;
	v687 = int32(8)
	goto L165
L164:
	;
	v687 = v684
	goto L165
L165:
	;
	v690 = base.I32_div_s(v687+v660, int32(9))
	v696 = v602 + v690<<(uint(int32(2))%32)
	v697 = v661
	v700 = v680
	goto L166
L166:
	;
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 0, 4)))
	v709 = int32(9)
	if base.Ui32(v709) <= base.Ui32(v697) {
		goto L168
	} else {
		goto L169
	}
L167:
	;
	v799 = v779
	goto L162
L168:
	;
	v712 = v709
	goto L170
L169:
	;
	v712 = v697
	goto L170
L170:
	;
	if v712&int32(1) != 0 {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	v716 = base.I32_div_s(v708, int32(100000000))
	v718 = v716 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 0, 1))) = uint8(v718)
	v720 = int32(1)
	v730 = v700 + v720
	v731 = (v716*int32(-100000000) + v708) * int32(10)
	v732 = v712 - v720
	goto L173
L172:
	;
	v730 = v700
	v731 = v708
	v732 = v712
	goto L173
L173:
	;
	if v697 != int32(1) {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v741 = v730
	v742 = v731
	v745 = v732
	goto L177
L175:
	;
	v779 = v730
	goto L176
L176:
	;
	v789 = int32(9)
	if v789 < v697 {
		v696 = v696 + int32(4)
		v697 = v697 - v789
		v700 = v779
		goto L166
	} else {
		goto L180
	}
L177:
	;
	v750 = base.I32_div_s(v742, int32(100000000))
	v751 = int32(48)
	v752 = v750 + v751
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741)), 0, 1))) = uint8(v752)
	v758 = v750*int32(-100000000) + v742
	v760 = base.I32_div_s(v758, int32(10000000))
	v762 = v760 + v751
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741+int32(1))), 0, 1))) = uint8(v762)
	v769 = int32(2)
	v770 = v741 + v769
	v772 = v745 - v769
	if v772 != 0 {
		v741 = v770
		v742 = v760*int32(-1000000000) + v758*int32(100)
		v745 = v772
		goto L177
	} else {
		goto L179
	}
L178:
	;
	v779 = v770
	goto L176
L179:
	;
	goto L178
L180:
	;
	goto L167
L181:
	;
	v808 = v657 - v661
	if v808 == int32(0) {
		goto L158
	} else {
		goto L182
	}
L182:
	;
	base.MemoryFill(m, v799, v450, v808)
	goto L158
L183:
	;
	if v829 != 0 {
		goto L186
	} else {
		goto L187
	}
L184:
	;
	v832 = v673
	goto L185
L185:
	;
	if v660 != 0 {
		goto L190
	} else {
		goto L191
	}
L186:
	;
	base.MemoryFill(m, v673, v450, v829)
	goto L188
L187:
	;
	goto L188
L188:
	;
	v832 = v673 + v829
	goto L185
L189:
	;
	goto L89
L190:
	;
	if v660 <= int32(0) {
		goto L189
	} else {
		goto L193
	}
L191:
	;
	goto L192
L192:
	;
	v943 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 0, 1))) = uint8(v943)
	goto L189
L193:
	;
	v839 = base.I32_div_u_s(v660+int32(8), int32(9))
	v843 = v832 + v660
	v845 = v602 + v839<<(uint(int32(2))%32)
	v851 = v660
	goto L194
L194:
	;
	v858 = v845 - int32(4)
	v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 0, 4)))
	v860 = int32(9)
	if base.Ui32(v860) <= base.Ui32(v851) {
		goto L197
	} else {
		goto L198
	}
L195:
	;
	goto L189
L196:
	;
	if v851 != int32(1) {
		goto L203
	} else {
		goto L204
	}
L197:
	;
	v863 = v860
	goto L199
L198:
	;
	v863 = v851
	goto L199
L199:
	;
	if v863&int32(1) == int32(0) {
		goto L200
	} else {
		goto L201
	}
L200:
	;
	v880 = v843
	v881 = v859
	v882 = v863
	goto L196
L201:
	;
	goto L202
L202:
	;
	v868 = int32(1)
	v869 = v843 - v868
	v871 = base.I32_div_s(v859, int32(10))
	v876 = v871*int32(246) + v859 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 0, 1))) = uint8(v876)
	v880 = v869
	v881 = v871
	v882 = v863 - v868
	goto L196
L203:
	;
	v893 = v881
	v894 = v880 - int32(2)
	v897 = v882
	goto L206
L204:
	;
	v925 = v880
	goto L205
L205:
	;
	v939 = int32(9)
	if v939 < v851 {
		v843 = v925
		v845 = v858
		v851 = v851 - v939
		goto L194
	} else {
		goto L209
	}
L206:
	;
	v902 = base.I32_div_s(v893, int32(10))
	v904 = base.I32_div_s(v893, int32(100))
	v905 = int32(246)
	v908 = int32(48)
	v909 = v902 + v904*v905 + v908
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894)), 0, 1))) = uint8(v909)
	v917 = v902*v905 + v893 + v908
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894+int32(1))), 0, 1))) = uint8(v917)
	v919 = int32(2)
	v920 = v894 - v919
	v922 = v897 - v919
	if v922 != 0 {
		v893 = v904
		v894 = v920
		v897 = v922
		goto L206
	} else {
		goto L208
	}
L207:
	;
	v925 = v920 + int32(2)
	goto L205
L208:
	;
	goto L207
L209:
	;
	goto L195
L210:
	;
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l1, int32(1), int32(1292), v15+int32(640))
	mBase = m.M
	v980 = m.ExcPending
	if v980 != 0 {
		goto L5
	} else {
		goto L211
	}
L211:
	;
	goto L1
}
func F__ZN5tpool10task_groupD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int64
	_ = v27
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int64
	_ = v71
	var v79 int32
	_ = v79
	var v80 int64
	_ = v80
	var v81 int64
	_ = v81
	var v84 int64
	_ = v84
	var v91 int64
	_ = v91
	var v93 int64
	_ = v93
	var v95 int64
	_ = v95
	var v98 int64
	_ = v98
	var v101 int64
	_ = v101
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v150 int32
	_ = v150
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
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v170 int64
	_ = v170
	v6 = m.G0
	goto L2
L1:
	;
	v153 = F__ZNSt3__218condition_variableD2Ev(m, l0+int32(48))
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L28
	} else {
		goto L30
	}
L2:
	;
	v8 = l0 + int32(24)
	F__ZNSt3__25mutex4lockEv(m, v8)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	m.ExcPending = 0
	m.G0 = v6
	F__ZSt9terminatev(m)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L28
	} else {
		goto L29
	}
L5:
	;
	goto L6
L6:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	F__ZNSt3__25mutex6unlockEv(m, v8)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	if v16 == int32(0) {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v21 = m.G0
	v23 = v21 - int32(16)
	m.G0 = v23
	v25 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = v25
	v27 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = int32(1000000)
	v37 = m.G0
	v39 = v37 - int32(112)
	m.G0 = v39
	v42 = v39 + int32(104)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 8))) = v27
	v46 = v39 + int32(80)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 8))) = v27
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(96))), 0, 8))) = v27
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(88))), 0, 8))) = v27
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(72))), 0, 8))) = v27
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))) = uint16(v25)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v25
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 64, 8))) = v27
	v67 = int32(28)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	if base.Ui32(int32(999999999)) < base.Ui32(v68) {
		v127 = v67
		goto L11
	} else {
		goto L12
	}
L10:
	;
	if v127 != 0 {
		goto L24
	} else {
		goto L25
	}
L11:
	;
	m.G0 = v39 + int32(112)
	goto L10
L12:
	;
	v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8)))
	if v71 < int64(0) {
		v127 = v67
		goto L11
	} else {
		goto L13
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4))) = int32(0)
	F___muloti4(m, v39, v71, v39+int32(20))
	mBase = m.M
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
	v80 = int64(0)
	v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 8)))
	v84 = v80 - v81&int64(1)
	if v79|base.B2i32(v84^v81 != v80) != 0 {
		v127 = v67
		goto L11
	} else {
		goto L14
	}
L14:
	;
	if v84 < int64(0) {
		v127 = v67
		goto L11
	} else {
		goto L15
	}
L15:
	;
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8)))
	v93 = v91 + base.I64_extend_i32_u(v68)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 88, 8))) = v93
	v95 = int64(0)
	v98 = base.I64_extend_i32_u(base.B2i32(base.Ui64(v93) < base.Ui64(v91))) + v84
	v101 = v95 - v98&int64(1)
	if v101^v98 != v95 {
		v127 = v67
		goto L11
	} else {
		goto L16
	}
L16:
	;
	if v101 < int64(0) {
		v127 = v67
		goto L11
	} else {
		goto L17
	}
L17:
	;
	if v93 == int64(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 88, 8))) = int64(1)
	goto L20
L19:
	;
	goto L20
L20:
	;
	v120 = F___wasi_poll_oneoff(m, v39-int32(-64), v39+int32(24), int32(1), v39+int32(60))
	mBase = m.M
	v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 32, 2))))
	if (v120|v121)&int32(65535) != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v125 = int32(58)
	goto L23
L22:
	;
	v125 = int32(0)
	goto L23
L23:
	;
	v127 = v125
	goto L11
L24:
	;
	v133 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4))) = v127
	goto L26
L25:
	;
	goto L26
L26:
	;
	m.G0 = v23 + int32(16)
	F__ZNSt3__25mutex4lockEv(m, v8)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L4
	} else {
		goto L27
	}
L27:
	;
	goto L6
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
	v155 = F__ZNSt3__25mutexD2Ev(m, v8)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L28
	} else {
		goto L31
	}
L31:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v157 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v157
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v157 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	goto L34
L34:
	;
	return
L35:
	;
	goto L34
L36:
	;
	F_dlfree(m, v157)
	mBase = m.M
	goto L35
L37:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v163 == int32(0) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v167 = F_malloc_usable_size(m, v157)
	mBase = m.M
	v170 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v167))
	goto L36
}
func F__ZN5tpool5cacheINS_5aiocbELb1EED2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int64
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int64
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v3 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v3
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
		if v3 == int32(0) {
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v9 == int32(0) {
			} else {
				v13 = F_malloc_usable_size(m, v3)
				mBase = m.M
				v16 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v13))
			}
		}
		F_dlfree(m, v3)
		mBase = m.M
	} else {
	}
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v18 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v18
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
		if v18 == int32(0) {
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v24 == int32(0) {
			} else {
				v28 = F_malloc_usable_size(m, v18)
				mBase = m.M
				v31 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v28))
			}
		}
		F_dlfree(m, v18)
		mBase = m.M
	} else {
	}
	v35 = F__ZNSt3__218condition_variableD2Ev(m, l0+int32(24))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		return
	} else {
		v37 = F__ZNSt3__25mutexD2Ev(m, l0)
		mBase = m.M
		v38 = m.ExcPending
		if v38 != 0 {
			return
		} else {
			return
		}
	}
}

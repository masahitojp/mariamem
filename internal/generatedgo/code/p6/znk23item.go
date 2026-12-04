package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK23Item_field_packable_row12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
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
	var v24 int32
	_ = v24
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int64
	_ = v44
	var v46 int32
	_ = v46
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59, v59__h uint64
	_, _ = v59, v59__h
	var v60 int32
	_ = v60
	var v61, v61__h uint64
	_, _ = v61, v61__h
	var v62 int32
	_ = v62
	var v63, v63__h uint64
	_, _ = v63, v63__h
	var v64 int32
	_ = v64
	var v65, v65__h uint64
	_, _ = v65, v65__h
	var v78 int64
	_ = v78
	var v80 int32
	_ = v80
	var v81, v81__h uint64
	_, _ = v81, v81__h
	var v84 int32
	_ = v84
	var v85, v85__h uint64
	_, _ = v85, v85__h
	var v94 int32
	_ = v94
	var v96 int64
	_ = v96
	var v104 int32
	_ = v104
	v9 = m.G0
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v12 = F_alloc_root(m, v10, int32(208))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		m.ExcPending = 0
		m.G0 = v9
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
		if v12 != 0 {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v22
			v24 = int32(4)
			base.Simd_p_fx113(m, l0, v12)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(16260496)
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v30
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v32
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v34
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = v36
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v39 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = v39
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v38
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 2))) = uint16(v39)
			v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 8))) = v44
			v46 = int32(60)
			base.Simd_p_fx114(m, l0, v12)
			v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 76, 1))) = uint8(v50)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(16279172)
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(16261360)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4))) = v54
			v58 = int32(132)
			v59, v59__h = base.Simd_p_v128_load_rng(m, l0, v58, int32(84), int32(64))
			v60 = int32(116)
			v61, v61__h = base.Simd_p_v128_load_nc(m, l0, v60)
			v62 = int32(100)
			v63, v63__h = base.Simd_p_v128_load_nc(m, l0, v62)
			v64 = int32(84)
			v65, v65__h = base.Simd_p_v128_load_nc(m, l0, v64)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 148, 4))) = int32(16266812)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(16265924)
			base.Simd_p_v128_store(m, v12, v64, v65, v65__h)
			base.Simd_p_v128_store(m, v12, v62, v63, v63__h)
			base.Simd_p_v128_store(m, v12, v60, v61, v61__h)
			base.Simd_p_v128_store(m, v12, v58, v59, v59__h)
			v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 152, 8))) = v78
			v80 = int32(160)
			v84 = int32(176)
			v85, v85__h = base.Simd_p_fx851(m, l0, v12)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 148, 4))) = int32(16896168)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(16895280)
			base.Simd_p_v128_store(m, v12, v84, v85, v85__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 192, 4))) = int32(16896208)
			v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 204, 4))) = v94
			v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 196, 8))) = v96
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 192, 4))) = int32(16895144)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 148, 4))) = int32(16895104)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(16894208)
			v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v104
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v12
		} else {
		}
		return v12
	}
}
func F__ZNK23Item_func_curdate_local17func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18557648, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v4
	return
}
func F__ZNK23Item_func_dyncol_exists17func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18552136, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v4
	return
}
func F__ZNK23Item_func_geometry_type17func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18556120, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v4
	return
}
func F__ZNK23Item_func_json_arrayagg14cut_max_lengthEP6Stringjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v11 == int32(0) {
		m.G0 = v9 + int32(16)
		return
	} else {
		if l2 != l3 {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v11-int32(1))), 0, 1))))
			if v19 == int32(34) {
				F__ZNK22Item_func_group_concat14cut_max_lengthEP6Stringjj(m, l0, l1, l2, l3-int32(1))
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return
				} else {
					v28 = int32(34)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v28)
					v33 = F__ZN6String6appendEPKcm(m, l1, v9+int32(15), int32(1))
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return
					} else {
						m.G0 = v9 + int32(16)
						return
					}
				}
			} else {
				F__ZNK22Item_func_group_concat14cut_max_lengthEP6Stringjj(m, l0, l1, l2, l3)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return
				} else {
					m.G0 = v9 + int32(16)
					return
				}
			}
		} else {
			F__ZNK22Item_func_group_concat14cut_max_lengthEP6Stringjj(m, l0, l1, l2, l3)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return
			} else {
				m.G0 = v9 + int32(16)
				return
			}
		}
	}
}
func F__ZNK23Item_func_json_arrayagg8sum_funcEv(m *base.Module, l0 int32) int32 {
	return int32(27)
}
func F__ZNK23Item_func_json_overlaps17func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18559192, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v4
	return
}
func F__ZNK23Item_func_set_collation15check_argumentsEv(m *base.Module, l0 int32) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F__ZNK9Item_func35check_argument_types_can_return_strEjj(m, l0, int32(1))
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}
func F__ZNK23Item_func_substr_oracle12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v63 int64
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(152))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v19
			v21 = int32(4)
			base.Simd_p_fx113(m, l0, v9)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16260496)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v27
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v29
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v31
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v33
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v36 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v35
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 2))) = uint16(v36)
			v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 8))) = v41
			v43 = int32(60)
			base.Simd_p_fx114(m, l0, v9)
			v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v47)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16279172)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v51
			v53 = int32(84)
			base.Simd_p_fx115(m, l0, v9)
			v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = v57
			v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 1))) = uint8(v59)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16362360)
			v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16551924)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v63
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v67
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4))) = v69
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 4))) = v71
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 144, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 140, 4))) = v73
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 148, 2))) = uint16(v36)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16352336)
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v81
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v9
		} else {
		}
		return v9
	}
}

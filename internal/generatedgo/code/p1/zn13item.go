package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13Item_cond_and24exists2in_reserved_itemsEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	return v2
}
func F__ZN13Item_datetime7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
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
	var v49 int64
	_ = v49
	var v51 int64
	_ = v51
	v3 = l0 + int32(96)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 32, 4)))
	switch v5 {
	case 0:
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 8, 4)))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
		v51 = base.I64_extend_i32_u(v29 + (v30*int32(100) + v33*int32(10000)))
	case 1:
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 20, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 16, 4)))
		v8 = int32(100)
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 12, 4)))
		v11 = int32(10000)
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 8, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
		v51 = base.I64_extend_i32_u(v6+(v7*v8+v10*v11)) + base.I64_extend_i32_u(v16+(v17*v8+v20*v11))*int64(1000000)
	case 2:
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 20, 4)))
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 16, 4)))
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 12, 4)))
		v49 = base.I64_extend_i32_u(v39 + (v40*int32(100) + v43*int32(10000)))
		v51 = v49
	default:
		v49 = int64(0)
		v51 = v49
	}
	return v51
}
func F__ZN13Item_func_abs7real_opEv(m *base.Module, l0 int32) float64 {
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
	var v8 float64
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 128, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) float64)(m, v5)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return float64(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v14)
		return base.F64_abs(v8)
	}
}
func F__ZN13Item_func_chr7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int64
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	v3 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v3
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 132, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32) int64)(m, v20)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		return int32(0)
	} else {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
		v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 74, 1))))
		if v29 == int32(0) {
			v33 = l1 + int32(4)
			v34 = base.I32_wrap_i64(v23)
			if base.Ui32(int32(16777216)) <= base.Ui32(v34) {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v23)
				v55 = int32(4)
				v56 = int32(24)
				v57 = int32(base.Ui32(v34) >> (uint(int32(8)) % 32))
				v58 = int32(16)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 14, 1))) = uint8(v57)
				v61 = v55
				v62 = v56
				v65 = int32(base.Ui32(v34) >> (uint(v58) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 13, 1))) = uint8(v65)
				v68 = int32(base.Ui32(v34) >> (uint(v62) % 32))
				v69 = v61
			} else {
				if base.Ui32(int32(65535)) < base.Ui32(v34) {
					v55 = int32(3)
					v56 = int32(16)
					v57 = v34
					v58 = int32(8)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 14, 1))) = uint8(v57)
					v61 = v55
					v62 = v56
					v65 = int32(base.Ui32(v34) >> (uint(v58) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 13, 1))) = uint8(v65)
					v68 = int32(base.Ui32(v34) >> (uint(v62) % 32))
					v69 = v61
				} else {
					if base.Ui32(v34) < base.Ui32(int32(256)) {
						v68 = v34
						v69 = int32(1)
					} else {
						v61 = int32(2)
						v62 = int32(8)
						v65 = v34
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 13, 1))) = uint8(v65)
						v68 = int32(base.Ui32(v34) >> (uint(v62) % 32))
						v69 = v61
					}
				}
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 1))) = uint8(v68)
			v77 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, v13+int32(12), v69, int32(18519724))
			mBase = m.M
			v78 = m.ExcPending
			if v78 != 0 {
				return int32(0)
			} else {
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				v82 = F__ZN13Binary_string11realloc_rawEm(m, v33, v79+int32(1))
				mBase = m.M
				v83 = m.ExcPending
				if v83 != 0 {
					return int32(0)
				} else {
					if v82 == int32(0) {
						v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
						v88 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v79)), 0, 1))) = uint8(v88)
					} else {
					}
					v91 = F__ZN4Item24check_well_formed_resultEP6Stringb(m, l0, l1, int32(0))
					mBase = m.M
					v92 = m.ExcPending
					if v92 != 0 {
						return int32(0)
					} else {
						v93 = v91
						m.G0 = v13 + int32(16)
						return v93
					}
				}
			}
		} else {
			v53 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v53)
			v93 = v3
			m.G0 = v13 + int32(16)
			return v93
		}
	}
}
func F__ZN13Item_func_cot8val_realEv(m *base.Module, l0 int32) float64 {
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
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v36 float64
	_ = v36
	var v40 int32
	_ = v40
	var v41 float64
	_ = v41
	var v42 float64
	_ = v42
	var v45 float64
	_ = v45
	var v46 float64
	_ = v46
	var v51 float64
	_ = v51
	var v59 int32
	_ = v59
	var v61 float64
	_ = v61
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
			v61 = float64(0)
			return v61
		} else {
			v20 = m.G0
			v22 = v20 - int32(16)
			m.G0 = v22
			v29 = base.I32_wrap_i64(int64(base.Ui64(base.I64_reinterpret_f64(v9))>>(uint(int64(32))%64))) & int32(2147483647)
			if base.Ui32(v29) <= base.Ui32(int32(1072243195)) {
				if base.Ui32(v29) < base.Ui32(int32(1044381696)) {
					v46 = v9
				} else {
					v36 = F___tan(m, v9, float64(0), int32(0))
					mBase = m.M
					v46 = v36
				}
			} else {
				if base.Ui32(int32(2146435072)) <= base.Ui32(v29) {
					v46 = base.F64_sub(v9, v9)
				} else {
					v40 = F___rem_pio2(m, v9, v22)
					mBase = m.M
					v41 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
					v42 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 8)))
					v45 = F___tan(m, v41, v42, v40&int32(1))
					mBase = m.M
					v46 = v45
				}
			}
			m.G0 = v22 + int32(16)
			v51 = base.F64_div(float64(1), v46)
			if base.Ui64(base.I64_reinterpret_f64(v51)<<(uint(int64(1))%64)) < base.Ui64(int64(-9007199254740992)) {
				v61 = v51
				return v61
			} else {
				F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8779917))
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
					return float64(0)
				} else {
					v61 = float64(0)
					return v61
				}
			}
		}
	}
}
func F__ZN13Item_func_div16result_precisionEv(m *base.Module, l0 int32) {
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
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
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
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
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
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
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
	var v84 int32
	_ = v84
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, v8)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 92, 4)))
		v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v14)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 272, 4)))
			v21 = m.T0[v20].(func(*base.Module, int32, int32) int32)(m, v17, v14)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
				if base.Ui32(v11+v21+v24) <= base.Ui32(int32(64)) {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4)))
					v32 = m.T0[v31].(func(*base.Module, int32) int32)(m, v29)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return
					} else {
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 92, 4)))
						v38 = m.T0[v37].(func(*base.Module, int32) int32)(m, v35)
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							return
						} else {
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 272, 4)))
							v42 = m.T0[v41].(func(*base.Module, int32, int32) int32)(m, v38, v35)
							mBase = m.M
							v43 = m.ExcPending
							if v43 != 0 {
								return
							} else {
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
								v48 = v32 + v42 + v45
								v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 92, 4)))
								v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v51)
								mBase = m.M
								v55 = m.ExcPending
								if v55 != 0 {
									return
								} else {
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
									v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 264, 4)))
									v58 = m.T0[v57].(func(*base.Module, int32, int32) int32)(m, v54, v51)
									mBase = m.M
									v59 = m.ExcPending
									if v59 != 0 {
										return
									} else {
										v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
										if base.Ui32(v58+v60) <= base.Ui32(int32(37)) {
											v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
											v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
											v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
											v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 92, 4)))
											v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v65)
											mBase = m.M
											v69 = m.ExcPending
											if v69 != 0 {
												return
											} else {
												v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
												v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 264, 4)))
												v72 = m.T0[v71].(func(*base.Module, int32, int32) int32)(m, v68, v65)
												mBase = m.M
												v73 = m.ExcPending
												if v73 != 0 {
													return
												} else {
													v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
													v76 = v72 + v74
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v76)
													v79 = int32(65535)
													v81 = int32(0)
													v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = (v48 + base.B2i32(v76&v79 != v81) + (v84^int32(1))&base.B2i32(v48&v79 != v81)) & v79
													return
												}
											}
										} else {
											v76 = int32(38)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v76)
											v79 = int32(65535)
											v81 = int32(0)
											v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = (v48 + base.B2i32(v76&v79 != v81) + (v84^int32(1))&base.B2i32(v48&v79 != v81)) & v79
											return
										}
									}
								}
							}
						}
					}
				} else {
					v48 = int32(65)
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 92, 4)))
					v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v51)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						return
					} else {
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 264, 4)))
						v58 = m.T0[v57].(func(*base.Module, int32, int32) int32)(m, v54, v51)
						mBase = m.M
						v59 = m.ExcPending
						if v59 != 0 {
							return
						} else {
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
							if base.Ui32(v58+v60) <= base.Ui32(int32(37)) {
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 92, 4)))
								v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v65)
								mBase = m.M
								v69 = m.ExcPending
								if v69 != 0 {
									return
								} else {
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 264, 4)))
									v72 = m.T0[v71].(func(*base.Module, int32, int32) int32)(m, v68, v65)
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
										return
									} else {
										v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
										v76 = v72 + v74
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v76)
										v79 = int32(65535)
										v81 = int32(0)
										v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = (v48 + base.B2i32(v76&v79 != v81) + (v84^int32(1))&base.B2i32(v48&v79 != v81)) & v79
										return
									}
								}
							} else {
								v76 = int32(38)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v76)
								v79 = int32(65535)
								v81 = int32(0)
								v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = (v48 + base.B2i32(v76&v79 != v81) + (v84^int32(1))&base.B2i32(v48&v79 != v81)) & v79
								return
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN13Item_func_div7real_opEv(m *base.Module, l0 int32) float64 {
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
	var v10 float64
	_ = v10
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
	var v18 float64
	_ = v18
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
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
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
	var v46 float64
	_ = v46
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v61 float64
	_ = v61
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 128, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) float64)(m, v7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return float64(0)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 128, 4)))
		v18 = m.T0[v17].(func(*base.Module, int32) float64)(m, v15)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return float64(0)
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 74, 1))))
			if v22 == int32(0) {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
				v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 74, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v26)
				if v26 != 0 {
					v61 = float64(0)
					return v61
				} else {
					if base.F64_eq(v18, float64(0)) != 0 {
						v30 = m.G1
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(372))), 0, 4)))
						v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 1883, 1))))
						if v34&int32(4) != 0 {
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 2516, 4)))
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1460, 4)))
							F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v33, int32(1), int32(1365), v41)
							mBase = m.M
							v43 = m.ExcPending
							if v43 != 0 {
								return float64(0)
							} else {
								v44 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v44)
								v61 = float64(0)
								return v61
							}
						} else {
							v44 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v44)
							v61 = float64(0)
							return v61
						}
					} else {
						v46 = base.F64_div(v10, v18)
						if base.Ui64(base.I64_reinterpret_f64(v46)<<(uint(int64(1))%64)) < base.Ui64(int64(-9007199254740992)) {
							v61 = v46
							return v61
						} else {
							F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8779917))
							mBase = m.M
							v54 = m.ExcPending
							if v54 != 0 {
								return float64(0)
							} else {
								v61 = float64(0)
								return v61
							}
						}
					}
				}
			} else {
				v55 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v55)
				v61 = float64(0)
				return v61
			}
		}
	}
}
func F__ZN13Item_func_elt18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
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
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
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
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v111 int32
	_ = v111
	var v112 int64
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v119 int64
	_ = v119
	var v124 int32
	_ = v124
	var v134 int32
	_ = v134
	v3 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v3)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 860, 4)))
	m.T0[v27].(func(*base.Module, int32, int32))(m, v18+int32(8), l0)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		return int32(0)
	} else {
		v32 = int32(1)
		v36 = l0 + int32(12)
		v38 = v22 + int32(4)
		v40 = v23 - v32
		v45 = F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji(m, v36, v18+int32(8), v38, v40, int32(11), v32)
		mBase = m.M
		v46 = m.ExcPending
		if v46 != 0 {
			return int32(0)
		} else {
			if v45 != 0 {
				v134 = v32
				m.G0 = v18 + int32(16)
				return v134
			} else {
				v51 = F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE(m, v36, v18+int32(8), v38, v40, int32(1), int32(0))
				mBase = m.M
				v52 = m.ExcPending
				if v52 != 0 {
					return int32(0)
				} else {
					if v51 != 0 {
						v134 = v32
					} else {
						v53 = int32(0)
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
						if base.Ui32(int32(2)) <= base.Ui32(v55) {
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
							v66 = v53
							v67 = v60 + int32(4)
							v69 = v55 - int32(1)
							v70 = v63
							for {
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 12, 4)))
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 88, 4)))
								v83 = base.I32_div_u_s(v80, v82)
								v85 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 2))))
								if base.Ui32(v70&int32(65535)) < base.Ui32(v85) {
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v85)
									v90 = v85
								} else {
									v90 = v70
								}
								if base.Ui32(v83) < base.Ui32(v66) {
									v91 = v66
								} else {
									v91 = v83
								}
								v95 = v69 - int32(1)
								if v95 != 0 {
									v66 = v91
									v67 = v67 + int32(4)
									v69 = v95
									v70 = v90
									continue
								} else {
									break
								}
								break
							}
							v98 = v91
						} else {
							v98 = v53
						}
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v112 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 88, 4))))
						v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
						v115 = v113 | int32(1)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v115)
						v119 = v112 * base.I64_extend_i32_u(v98)
						if base.I32_wrap_i64(int64(base.Ui64(v119)>>(uint(int64(32))%64))) != 0 {
							v124 = int32(-1)
						} else {
							v124 = base.I32_wrap_i64(v119)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v124
						v134 = v53
					}
					m.G0 = v18 + int32(16)
					return v134
				}
			}
		}
	}
}
func F__ZN13Item_func_elt7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	v3 = int32(0)
	v5 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v5)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int64)(m, v8)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = base.I32_wrap_i64(v11)
		if v15 == int32(0) {
			v37 = v3
			return v37
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
			if base.Ui32(v18) <= base.Ui32(v15) {
				v37 = v3
				return v37
			} else {
				v21 = v15 << (uint(int32(2)) % 32)
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v22)), 0, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 148, 4)))
				v27 = m.T0[v26].(func(*base.Module, int32, int32) int32)(m, v24, l1)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					if v27 != 0 {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v29
					} else {
					}
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v21)), 0, 4)))
					v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 74, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v34)
					v37 = v27
					return v37
				}
			}
		}
	}
}
func F__ZN13Item_func_elt8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v3 float64
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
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
	var v27 float64
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 float64
	_ = v35
	v3 = float64(0)
	v5 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v5)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int64)(m, v8)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return float64(0)
	} else {
		v15 = base.I32_wrap_i64(v11)
		if v15 == int32(0) {
			v35 = v3
			return v35
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
			if base.Ui32(v18) <= base.Ui32(v15) {
				v35 = v3
				return v35
			} else {
				v21 = v15 << (uint(int32(2)) % 32)
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v22)), 0, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 128, 4)))
				v27 = m.T0[v26].(func(*base.Module, int32) float64)(m, v24)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return float64(0)
				} else {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v21)), 0, 4)))
					v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 74, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v32)
					v35 = v27
					return v35
				}
			}
		}
	}
}
func F__ZN13Item_func_kdf7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v23 int64
	_ = v23
	var v39 int32
	_ = v39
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
	var v61 int32
	_ = v61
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
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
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
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int64
	_ = v240
	var v241 int32
	_ = v241
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v293 int32
	_ = v293
	var v301 int32
	_ = v301
	var v305 int64
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v313 int64
	_ = v313
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v323 int64
	_ = v323
	var v328 int32
	_ = v328
	var v334 int64
	_ = v334
	var v337 int32
	_ = v337
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v358 int32
	_ = v358
	var v365 int32
	_ = v365
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int64
	_ = v421
	var v422 int32
	_ = v422
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v467 int32
	_ = v467
	var v475 int32
	_ = v475
	var v479 int64
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v487 int64
	_ = v487
	var v490 int32
	_ = v490
	var v495 int32
	_ = v495
	var v497 int64
	_ = v497
	var v502 int32
	_ = v502
	var v508 int64
	_ = v508
	var v511 int32
	_ = v511
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v532 int32
	_ = v532
	var v539 int32
	_ = v539
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v577 int32
	_ = v577
	var v579 int64
	_ = v579
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v590 int32
	_ = v590
	var v592 int32
	_ = v592
	var v595 int32
	_ = v595
	var v607 int32
	_ = v607
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v636 int32
	_ = v636
	var v642 int32
	_ = v642
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v663 int32
	_ = v663
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v677 int32
	_ = v677
	var v678 int64
	_ = v678
	var v681 int32
	_ = v681
	var v684 int32
	_ = v684
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v729 int32
	_ = v729
	var v730 int64
	_ = v730
	var v733 int32
	_ = v733
	var v736 int32
	_ = v736
	var v738 int32
	_ = v738
	var v740 int32
	_ = v740
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v752 int32
	_ = v752
	var v754 int32
	_ = v754
	var v756 int32
	_ = v756
	var v762 int32
	_ = v762
	var v766 int32
	_ = v766
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v773 int32
	_ = v773
	var v779 int32
	_ = v779
	var v800 int32
	_ = v800
	var v810 int32
	_ = v810
	var v812 int32
	_ = v812
	var v815 int32
	_ = v815
	var v817 int32
	_ = v817
	var v819 int32
	_ = v819
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v829 int32
	_ = v829
	var v831 int32
	_ = v831
	var v833 int32
	_ = v833
	var v839 int32
	_ = v839
	v3 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(800)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 712, 4))) = v3
	v19 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 696, 4))) = v19
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 716, 2))) = uint16(v3)
	v23 = int64(343597383680)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 704, 8))) = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 700, 4))) = v15 + int32(718)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 608, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 596, 4))) = v15 + int32(614)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 592, 4))) = v19
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 612, 2))) = uint16(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 600, 8))) = v23
	goto L5
L1:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v810)
	v812 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 612, 1))))
	if v812 == int32(1) {
		goto L212
	} else {
		goto L213
	}
L2:
	;
	v800 = int32(0)
	v810 = int32(1)
	goto L1
L3:
	;
	v800 = l1
	v810 = int32(0)
	goto L1
L4:
	;
	v766 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 68, 1))))
	if v766 == int32(1) {
		goto L203
	} else {
		goto L204
	}
L5:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 148, 4)))
	v45 = m.T0[v44].(func(*base.Module, int32, int32) int32)(m, v40, v15+int32(696))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if base.B2i32(v716 == int32(0)) == int32(0) {
		goto L2
	} else {
		goto L202
	}
L7:
	;
	v729 = int32(m.ExcTag)
	v730 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v733 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 612, 1))))
	if v733 == int32(1) {
		goto L185
	} else {
		goto L186
	}
L8:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 148, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32, int32) int32)(m, v48, v15+int32(592))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 588, 4))) = v55
	if v45 == int32(0) {
		goto L2
	} else {
		goto L10
	}
L10:
	;
	if v53 == int32(0) {
		goto L2
	} else {
		goto L11
	}
L11:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v61) < base.Ui32(int32(4)) {
		v232 = v3
		goto L12
	} else {
		goto L13
	}
L12:
	;
	if v55 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L13:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 148, 4)))
	v68 = m.T0[v67].(func(*base.Module, int32, int32) int32)(m, v65, l1)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L7
	} else {
		goto L14
	}
L14:
	;
	if v68 == int32(0) {
		goto L2
	} else {
		goto L15
	}
L15:
	;
	v73 = v68 + int32(4)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
	if v75 != 0 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v89 = int32(8609860)
	v90 = int32(0)
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))))
	if v93 == v90 {
		v116 = v89
		v118 = v90
		goto L25
	} else {
		goto L26
	}
L17:
	;
	v85 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+v83)), 0, 1))) = uint8(v85)
	goto L16
L18:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 4)))
	if base.Ui32(v74) < base.Ui32(v76) {
		v83 = v75
		goto L17
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v80 = F__ZN13Binary_string11realloc_rawEm(m, v73, v74+int32(1))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L7
	} else {
		goto L22
	}
L21:
	;
	goto L20
L22:
	;
	if v80 != 0 {
		goto L16
	} else {
		goto L23
	}
L23:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v83 = v82
	goto L17
L24:
	;
	if v120-v122 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L25:
	;
	v120 = F_tolower(m, v118)
	mBase = m.M
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))))
	v122 = F_tolower(m, v121)
	mBase = m.M
	goto L24
L26:
	;
	v98 = v88 + int32(1)
	v99 = v89
	v100 = v93
	goto L27
L27:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
	if v103 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v116 = v111
	v118 = v90
	goto L25
L29:
	;
	v116 = v99
	v118 = v100
	goto L25
L30:
	;
	goto L31
L31:
	;
	if v100 == v103 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v110 = int32(1)
	v111 = v99 + v110
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))))
	if v112 != 0 {
		v98 = v98 + v110
		v99 = v111
		v100 = v112
		goto L27
	} else {
		goto L35
	}
L33:
	;
	v107 = F_tolower(m, v100)
	mBase = m.M
	v108 = F_tolower(m, v103)
	mBase = m.M
	if v107 == v108 {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v116 = v99
	v118 = v100
	goto L25
L35:
	;
	goto L28
L36:
	;
	v232 = int32(1)
	goto L12
L37:
	;
	goto L38
L38:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 4)))
	if v88 != 0 {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v141 = int32(8706424)
	v142 = int32(0)
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 1))))
	if v145 == v142 {
		v168 = v141
		v170 = v142
		goto L48
	} else {
		goto L49
	}
L40:
	;
	v137 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v127)), 0, 1))) = uint8(v137)
	goto L39
L41:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 4)))
	if base.Ui32(v127) < base.Ui32(v128) {
		v135 = v88
		goto L40
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v132 = F__ZN13Binary_string11realloc_rawEm(m, v73, v127+int32(1))
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L7
	} else {
		goto L45
	}
L44:
	;
	goto L43
L45:
	;
	if v132 != 0 {
		goto L39
	} else {
		goto L46
	}
L46:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v135 = v134
	goto L40
L47:
	;
	if v172-v174 == int32(0) {
		v232 = v3
		goto L12
	} else {
		goto L59
	}
L48:
	;
	v172 = F_tolower(m, v170)
	mBase = m.M
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))))
	v174 = F_tolower(m, v173)
	mBase = m.M
	goto L47
L49:
	;
	v150 = v140 + int32(1)
	v151 = v141
	v152 = v145
	goto L50
L50:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))))
	if v155 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v168 = v163
	v170 = v142
	goto L48
L52:
	;
	v168 = v151
	v170 = v152
	goto L48
L53:
	;
	goto L54
L54:
	;
	if v152 == v155 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v162 = int32(1)
	v163 = v151 + v162
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
	if v164 != 0 {
		v150 = v150 + v162
		v151 = v163
		v152 = v164
		goto L50
	} else {
		goto L58
	}
L56:
	;
	v159 = F_tolower(m, v152)
	mBase = m.M
	v160 = F_tolower(m, v155)
	mBase = m.M
	if v159 == v160 {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v168 = v151
	v170 = v152
	goto L48
L58:
	;
	goto L51
L59:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 860, 4)))
	m.T0[v181].(func(*base.Module, int32, int32))(m, v15+int32(48), l0)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L7
	} else {
		goto L60
	}
L60:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4)))
	v186 = v15 + int32(52)
	base.MemoryFill(m, v186, int32(0), int32(512))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 564, 4))) = v190
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 568, 4))) = v192
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = int32(16597176)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 572, 4))) = v194
	v201 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v15+int32(53), int32(510), v190, v192, v194)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L7
	} else {
		goto L61
	}
L61:
	;
	v203 = v201 + v186
	v206 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203+int32(1))), 0, 1))) = uint8(v206)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 52, 1))) = uint8(v206)
	v212 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203+int32(2))), 0, 1))) = uint8(v212)
	v214 = m.G1
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+int32(372))), 0, 4)))
	goto L62
L62:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 2516, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 8, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 188, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4))) = v184
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v186
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v217, int32(1), int32(3047), v220, v15+int32(32))
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L7
	} else {
		goto L63
	}
L63:
	;
	goto L2
L64:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 16, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 132, 4)))
	v240 = m.T0[v239].(func(*base.Module, int32) int64)(m, v237)
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L7
	} else {
		goto L67
	}
L65:
	;
	v410 = v55
	goto L66
L66:
	;
	if v232 != 0 {
		goto L100
	} else {
		goto L101
	}
L67:
	;
	if base.B2i32(base.Ui64(v240-int64(1)) <= base.Ui64(int64(65535)))&base.B2i32(v240&int64(7) == int64(0)) == int32(0) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 16, 4)))
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 74, 1))))
	if v255 != 0 {
		goto L2
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	v408 = int32(base.Ui32(base.I32_wrap_i64(v240)) >> (uint(int32(3)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 588, 4))) = v408
	v410 = v408
	goto L66
L71:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 860, 4)))
	m.T0[v259].(func(*base.Module, int32, int32))(m, v15+int32(48), l0)
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L7
	} else {
		goto L72
	}
L72:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 16, 4)))
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 10, 1))))
	v267 = v15 + int32(48)
	base.MemoryFill(m, v267, int32(0), int32(516))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 576, 1))) = uint8(v265)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 568, 8))) = v240
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = int32(16058420)
	v278 = v267 | int32(4)
	if v265 != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v281 = int32(10)
	goto L75
L74:
	;
	v281 = int32(-10)
	goto L75
L75:
	;
	v286 = m.G0
	v288 = v286 - int32(80)
	if int64(0) <= v240 {
		goto L79
	} else {
		goto L80
	}
L76:
	;
	v391 = m.G1
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391+int32(372))), 0, 4)))
	goto L97
L77:
	;
	goto L76
L78:
	;
	v307 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 64, 1))) = uint8(v307)
	v310 = v288 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v305) {
		goto L84
	} else {
		goto L85
	}
L79:
	;
	if v240 != int64(0) {
		v305 = v240
		v306 = v278
		goto L78
	} else {
		goto L82
	}
L80:
	;
	if int32(0) <= v281 {
		goto L79
	} else {
		goto L81
	}
L81:
	;
	v293 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 1))) = uint8(v293)
	v305 = int64(0) - v240
	v306 = v278 + int32(1)
	goto L78
L82:
	;
	v301 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 2))) = uint16(v301)
	goto L77
L83:
	;
	v373 = v306 - int32(1)
	v374 = v365
	goto L94
L84:
	;
	v313 = v305
	v316 = v310
	goto L87
L85:
	;
	v334 = v305
	v337 = v310
	goto L86
L86:
	;
	v344 = base.I32_wrap_i64(v334)
	v345 = v337
	goto L91
L87:
	;
	v321 = v316 - int32(1)
	v323 = base.I64_div_u_s(v313, int64(10))
	v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v313+v323*int64(4294967286)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 1))) = uint8(v328)
	if base.Ui64(int64(21474836479)) < base.Ui64(v313) {
		v313 = v323
		v316 = v321
		goto L87
	} else {
		goto L89
	}
L88:
	;
	if base.Ui64(v313) < base.Ui64(int64(10)) {
		v365 = v321
		goto L83
	} else {
		goto L90
	}
L89:
	;
	goto L88
L90:
	;
	v334 = v323
	v337 = v321
	goto L86
L91:
	;
	v350 = v345 - int32(1)
	v352 = base.I32_div_u_s(v344, int32(10))
	v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v352*int32(246)+v344)&int32(255))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 1))) = uint8(v358)
	if base.Ui32(int32(9)) < base.Ui32(v344) {
		v344 = v352
		v345 = v350
		goto L91
	} else {
		goto L93
	}
L92:
	;
	v365 = v350
	goto L83
L93:
	;
	goto L92
L94:
	;
	v378 = int32(1)
	v379 = v373 + v378
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 1))) = uint8(v380)
	if v380 != 0 {
		v373 = v379
		v374 = v374 + v378
		goto L94
	} else {
		goto L96
	}
L95:
	;
	goto L77
L96:
	;
	goto L95
L97:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 2516, 4)))
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 8, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 188, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = v262
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v278
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v394, int32(1), int32(3047), v397, v15+int32(16))
	mBase = m.M
	v405 = m.ExcPending
	if v405 != 0 {
		goto L7
	} else {
		goto L98
	}
L98:
	;
	goto L2
L99:
	;
	v581 = l1 + int32(4)
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v583 = v582 + v410
	v586 = F__ZN13Binary_string11realloc_rawEm(m, v581, v583+int32(1))
	mBase = m.M
	v587 = m.ExcPending
	if v587 != 0 {
		goto L7
	} else {
		goto L136
	}
L100:
	;
	v579 = int64(0)
	goto L99
L101:
	;
	goto L102
L102:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v413) < base.Ui32(int32(3)) {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v579 = int64(1000)
	goto L99
L104:
	;
	goto L105
L105:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 8, 4)))
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 4)))
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 132, 4)))
	v421 = m.T0[v420].(func(*base.Module, int32) int64)(m, v418)
	mBase = m.M
	v422 = m.ExcPending
	if v422 != 0 {
		goto L7
	} else {
		goto L106
	}
L106:
	;
	if base.Ui64(int64(-2147483648)) < base.Ui64(v421-int64(2147483648)) {
		v579 = v421
		goto L99
	} else {
		goto L107
	}
L107:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 8, 4)))
	v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 74, 1))))
	if v429 != 0 {
		goto L2
	} else {
		goto L108
	}
L108:
	;
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 860, 4)))
	m.T0[v433].(func(*base.Module, int32, int32))(m, v15+int32(48), l0)
	mBase = m.M
	v435 = m.ExcPending
	if v435 != 0 {
		goto L7
	} else {
		goto L109
	}
L109:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4)))
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 8, 4)))
	v439 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 10, 1))))
	v441 = v15 + int32(48)
	base.MemoryFill(m, v441, int32(0), int32(516))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 576, 1))) = uint8(v439)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 568, 8))) = v421
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = int32(16058420)
	v452 = v441 | int32(4)
	if v439 != 0 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v455 = int32(10)
	goto L112
L111:
	;
	v455 = int32(-10)
	goto L112
L112:
	;
	v460 = m.G0
	v462 = v460 - int32(80)
	if int64(0) <= v421 {
		goto L116
	} else {
		goto L117
	}
L113:
	;
	v565 = m.G1
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565+int32(372))), 0, 4)))
	goto L134
L114:
	;
	goto L113
L115:
	;
	v481 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 64, 1))) = uint8(v481)
	v484 = v462 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v479) {
		goto L121
	} else {
		goto L122
	}
L116:
	;
	if v421 != int64(0) {
		v479 = v421
		v480 = v452
		goto L115
	} else {
		goto L119
	}
L117:
	;
	if int32(0) <= v455 {
		goto L116
	} else {
		goto L118
	}
L118:
	;
	v467 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 1))) = uint8(v467)
	v479 = int64(0) - v421
	v480 = v452 + int32(1)
	goto L115
L119:
	;
	v475 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 2))) = uint16(v475)
	goto L114
L120:
	;
	v547 = v480 - int32(1)
	v548 = v539
	goto L131
L121:
	;
	v487 = v479
	v490 = v484
	goto L124
L122:
	;
	v508 = v479
	v511 = v484
	goto L123
L123:
	;
	v518 = base.I32_wrap_i64(v508)
	v519 = v511
	goto L128
L124:
	;
	v495 = v490 - int32(1)
	v497 = base.I64_div_u_s(v487, int64(10))
	v502 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v487+v497*int64(4294967286)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 1))) = uint8(v502)
	if base.Ui64(int64(21474836479)) < base.Ui64(v487) {
		v487 = v497
		v490 = v495
		goto L124
	} else {
		goto L126
	}
L125:
	;
	if base.Ui64(v487) < base.Ui64(int64(10)) {
		v539 = v495
		goto L120
	} else {
		goto L127
	}
L126:
	;
	goto L125
L127:
	;
	v508 = v497
	v511 = v495
	goto L123
L128:
	;
	v524 = v519 - int32(1)
	v526 = base.I32_div_u_s(v518, int32(10))
	v532 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v526*int32(246)+v518)&int32(255))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 0, 1))) = uint8(v532)
	if base.Ui32(int32(9)) < base.Ui32(v518) {
		v518 = v526
		v519 = v524
		goto L128
	} else {
		goto L130
	}
L129:
	;
	v539 = v524
	goto L120
L130:
	;
	goto L129
L131:
	;
	v552 = int32(1)
	v553 = v547 + v552
	v554 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 0, 1))) = uint8(v554)
	if v554 != 0 {
		v547 = v553
		v548 = v548 + v552
		goto L131
	} else {
		goto L133
	}
L132:
	;
	goto L114
L133:
	;
	goto L132
L134:
	;
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 2516, 4)))
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 8, 4)))
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 188, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v436
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v452
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v568, int32(1), int32(3047), v571, v15)
	mBase = m.M
	v577 = m.ExcPending
	if v577 != 0 {
		goto L7
	} else {
		goto L135
	}
L135:
	;
	goto L2
L136:
	;
	if v586 == int32(0) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 0, 4)))
	v592 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590+v583)), 0, 1))) = uint8(v592)
	goto L139
L138:
	;
	goto L139
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v410
	if v232 != 0 {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v595 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 64, 4))) = v595
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 68, 2))) = uint16(v595)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 8))) = int64(343597383680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 52, 4))) = v15 + int32(70)
	goto L143
L141:
	;
	goto L142
L142:
	;
	v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	v702 = F_wolfSSL_EVP_get_digestbyname(m, int32(8816124))
	mBase = m.M
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 0, 4)))
	if v696 == int32(0) {
		goto L181
	} else {
		goto L182
	}
L143:
	;
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(int32(3)) <= base.Ui32(v607) {
		goto L146
	} else {
		goto L147
	}
L145:
	;
	v677 = int32(m.ExcTag)
	v678 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v681 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 68, 1))))
	if v681 == int32(1) {
		goto L171
	} else {
		goto L172
	}
L146:
	;
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 8, 4)))
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v611)), 0, 4)))
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614)), 148, 4)))
	v616 = m.T0[v615].(func(*base.Module, int32, int32) int32)(m, v611, v15+int32(48))
	mBase = m.M
	v617 = m.ExcPending
	if v617 != 0 {
		goto L145
	} else {
		goto L149
	}
L147:
	;
	v619 = v595
	goto L148
L148:
	;
	v622 = F_wolfSSL_EVP_PKEY_CTX_new_id(m, int32(1036), int32(0))
	mBase = m.M
	v623 = m.ExcPending
	if v623 != 0 {
		goto L145
	} else {
		goto L150
	}
L149:
	;
	v619 = v616
	goto L148
L150:
	;
	v624 = F_wolfSSL_EVP_PKEY_derive_init(m, v622)
	mBase = m.M
	v625 = m.ExcPending
	if v625 != 0 {
		goto L145
	} else {
		goto L151
	}
L151:
	;
	v626 = int32(0)
	if v624 <= v626 {
		v670 = v626
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v671 = F_wolfSSL_EVP_PKEY_CTX_free(m, v622)
	mBase = m.M
	v672 = m.ExcPending
	if v672 != 0 {
		goto L145
	} else {
		goto L170
	}
L153:
	;
	v630 = F_wolfSSL_EVP_get_digestbyname(m, int32(8816124))
	mBase = m.M
	v631 = int32(0)
	if v622 == v631 {
		v642 = v631
		goto L155
	} else {
		goto L156
	}
L154:
	;
	if v642 <= int32(0) {
		v670 = v626
		goto L152
	} else {
		goto L159
	}
L155:
	;
	goto L154
L156:
	;
	if v630 == int32(0) {
		v642 = v631
		goto L155
	} else {
		goto L157
	}
L157:
	;
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 0, 4)))
	if v636 == int32(0) {
		v642 = v631
		goto L155
	} else {
		goto L158
	}
L158:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636)), 52, 4))) = v630
	v642 = int32(1)
	goto L155
L159:
	;
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
	v647 = F_wolfSSL_EVP_PKEY_CTX_set1_hkdf_key(m, v622, v645, v646)
	mBase = m.M
	v648 = m.ExcPending
	if v648 != 0 {
		goto L145
	} else {
		goto L160
	}
L160:
	;
	if v647 <= int32(0) {
		v670 = v626
		goto L152
	} else {
		goto L161
	}
L161:
	;
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	v653 = F_wolfSSL_EVP_PKEY_CTX_set1_hkdf_salt(m, v622, v651, v652)
	mBase = m.M
	v654 = m.ExcPending
	if v654 != 0 {
		goto L145
	} else {
		goto L162
	}
L162:
	;
	if v653 <= int32(0) {
		v670 = v626
		goto L152
	} else {
		goto L163
	}
L163:
	;
	if v619 != 0 {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 4, 4)))
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 8, 4)))
	v659 = F_wolfSSL_EVP_PKEY_CTX_add1_hkdf_info(m, v622, v657, v658)
	mBase = m.M
	v660 = m.ExcPending
	if v660 != 0 {
		goto L145
	} else {
		goto L167
	}
L165:
	;
	goto L166
L166:
	;
	v663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 0, 4)))
	v666 = F_wolfSSL_EVP_PKEY_derive(m, v622, v663, v15+int32(588))
	mBase = m.M
	v667 = m.ExcPending
	if v667 != 0 {
		goto L145
	} else {
		goto L169
	}
L167:
	;
	if v659 <= int32(0) {
		v670 = v626
		goto L152
	} else {
		goto L168
	}
L168:
	;
	goto L166
L169:
	;
	v670 = base.B2i32(int32(0) < v666)
	goto L152
L170:
	;
	goto L4
L171:
	;
	v684 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 68, 1))) = uint8(v684)
	goto L174
L172:
	;
	goto L173
L173:
	;
	{
		m.ExcTag = uint32(v677)
		m.ExcVals[0] = uint64(v678)
		m.ExcPending = 1
	}
	goto L7
L174:
	;
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 52, 4)))
	F_my_free(m, v686)
	mBase = m.M
	v688 = m.ExcPending
	if v688 != 0 {
		goto L176
	} else {
		goto L177
	}
L175:
	;
	goto L173
L176:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v694 = m.ExcPending
	if v694 != 0 {
		goto L7
	} else {
		goto L178
	}
L177:
	;
	goto L175
L178:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L179:
	;
	goto L6
L180:
	;
	v715 = F_EvpMd2MacType(m, v702)
	mBase = m.M
	v716 = F_wc_PBKDF2(m, v703, v713, v714, v698, v699, base.I32_wrap_i64(v579), v410, v715)
	mBase = m.M
	goto L179
L181:
	;
	v713 = int32(8951523)
	v714 = int32(0)
	goto L180
L182:
	;
	goto L183
L183:
	;
	if v697 != int32(-1) {
		v713 = v696
		v714 = v697
		goto L180
	} else {
		goto L184
	}
L184:
	;
	v712 = F_strlen(m, v696)
	mBase = m.M
	v713 = v696
	v714 = v712
	goto L180
L185:
	;
	v736 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 612, 1))) = uint8(v736)
	goto L188
L186:
	;
	goto L187
L187:
	;
	v749 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 716, 1))))
	if v749 == int32(1) {
		goto L194
	} else {
		goto L195
	}
L188:
	;
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 596, 4)))
	F_my_free(m, v738)
	mBase = m.M
	v740 = m.ExcPending
	if v740 != 0 {
		goto L190
	} else {
		goto L191
	}
L189:
	;
	goto L187
L190:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v748 = m.ExcPending
	if v748 != 0 {
		goto L192
	} else {
		goto L193
	}
L191:
	;
	goto L189
L192:
	;
	return int32(0)
L193:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L194:
	;
	v752 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 716, 1))) = uint8(v752)
	goto L197
L195:
	;
	goto L196
L196:
	;
	{
		m.ExcTag = uint32(v729)
		m.ExcVals[0] = uint64(v730)
		m.ExcPending = 1
	}
	goto L192
L197:
	;
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 700, 4)))
	F_my_free(m, v754)
	mBase = m.M
	v756 = m.ExcPending
	if v756 != 0 {
		goto L199
	} else {
		goto L200
	}
L198:
	;
	goto L196
L199:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v762 = m.ExcPending
	if v762 != 0 {
		goto L192
	} else {
		goto L201
	}
L200:
	;
	goto L198
L201:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L202:
	;
	goto L3
L203:
	;
	v769 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 68, 1))) = uint8(v769)
	goto L206
L204:
	;
	goto L205
L205:
	;
	if v670 == int32(0) {
		goto L2
	} else {
		goto L211
	}
L206:
	;
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 52, 4)))
	F_my_free(m, v771)
	mBase = m.M
	v773 = m.ExcPending
	if v773 != 0 {
		goto L208
	} else {
		goto L209
	}
L207:
	;
	goto L205
L208:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v779 = m.ExcPending
	if v779 != 0 {
		goto L192
	} else {
		goto L210
	}
L209:
	;
	goto L207
L210:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L211:
	;
	goto L3
L212:
	;
	v815 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 612, 1))) = uint8(v815)
	goto L215
L213:
	;
	goto L214
L214:
	;
	v826 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 716, 1))))
	if v826 == int32(1) {
		goto L220
	} else {
		goto L221
	}
L215:
	;
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 596, 4)))
	F_my_free(m, v817)
	mBase = m.M
	v819 = m.ExcPending
	if v819 != 0 {
		goto L217
	} else {
		goto L218
	}
L216:
	;
	goto L214
L217:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v825 = m.ExcPending
	if v825 != 0 {
		goto L192
	} else {
		goto L219
	}
L218:
	;
	goto L216
L219:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L220:
	;
	v829 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 716, 1))) = uint8(v829)
	goto L223
L221:
	;
	goto L222
L222:
	;
	m.G0 = v15 + int32(800)
	return v800
L223:
	;
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 700, 4)))
	F_my_free(m, v831)
	mBase = m.M
	v833 = m.ExcPending
	if v833 != 0 {
		goto L225
	} else {
		goto L226
	}
L224:
	;
	goto L222
L225:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v839 = m.ExcPending
	if v839 != 0 {
		goto L192
	} else {
		goto L227
	}
L226:
	;
	goto L224
L227:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN13Item_func_neg5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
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
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 860, 4)))
	m.T0[v12].(func(*base.Module, int32, int32))(m, v7+int32(8), l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
		v17 = F__ZN6String6appendEPKcm(m, l1, v15, v16)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 292, 4)))
			v23 = m.T0[v22].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return
			} else {
				F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m, v20, l1, l2, v23)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return
				} else {
					m.G0 = v7 + int32(16)
					return
				}
			}
		}
	}
}
func F__ZN13Item_func_not10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11, v11__h uint64
	_, _ = v11, v11__h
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
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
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
	var v38 int32
	_ = v38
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
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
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
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int64
	_ = v125
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v150 int64
	_ = v150
	var v182 int64
	_ = v182
	var v184 int64
	_ = v184
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v199, v199__h uint64
	_, _ = v199, v199__h
	var v214 int64
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	v11, v11__h = 0x0, 0x0
	v12 = m.G0
	v14 = v12 - int32(32)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 840, 4)))
	m.T0[v19].(func(*base.Module, int32, int32))(m, v17, l0)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
		v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 68, 1))))
		if v26&int32(4) == int32(0) {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 44, 4)))
			v34 = m.T0[v33].(func(*base.Module, int32, int32, int32) int32)(m, v25, l1, v24)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				if v34 != 0 {
					v245 = int32(1)
					m.G0 = v14 + int32(32)
					return v245
				} else {
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
					v38 = v37
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 396, 4)))
					v42 = m.T0[v41].(func(*base.Module, int32) int32)(m, v38)
					mBase = m.M
					v43 = m.ExcPending
					if v43 != 0 {
						return int32(0)
					} else {
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 112, 4)))
						v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, v42)
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							return int32(0)
						} else {
							if v46 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = int32(16780264)
								v52 = int32(0)
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
								if v53 == int32(5) {
									v79 = v52
								} else {
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
									v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4)))
									if v57 == int32(3) {
										v79 = v52
									} else {
										v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
										v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
										if v60 == v61 {
											v79 = v52
										} else {
											v64 = v14 + int32(12)
											v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = v65
											v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4))) = v67
											v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 4))) = v69
											v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v71
											v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v73
											v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v75
											v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
											v79 = v77
										}
									}
								}
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
								v82 = F_alloc_root(m, v80, int32(448))
								mBase = m.M
								v83 = m.ExcPending
								if v83 != 0 {
									m.ExcPending = 0
									m.G0 = v14
									F__ZSt9terminatev(m)
									mBase = m.M
									v89 = m.ExcPending
									if v89 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v82 != 0 {
										v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
										v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
										v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
										v96 = F_alloc_root(m, v94, int32(96))
										mBase = m.M
										v97 = m.ExcPending
										if v97 != 0 {
											m.ExcPending = 0
											m.G0 = v14
											F__ZSt9terminatev(m)
											mBase = m.M
											v103 = m.ExcPending
											if v103 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v96 != 0 {
												v104 = F__ZN4ItemC2EP3THD(m, v96, l1)
												mBase = m.M
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 16, 8))) = int64(957777707015)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 12, 4))) = int32(18519836)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 88, 8))) = int64(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 80, 4))) = int32(16265600)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4))) = int32(16264724)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4))) = int32(1)
											} else {
											}
											v118 = F__ZN4ItemC2EP3THD(m, v82, l1)
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 96, 4))) = int32(2)
											v121 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 80, 4))) = v121
											v123 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 112, 1))) = uint8(v123)
											v125 = int64(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 104, 8))) = v125
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 92, 4))) = v96
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 88, 4))) = v93
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 120, 8))) = v125
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = int32(16360184)
											v134 = v118 + int32(88)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 84, 4))) = v134
											v136 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 68, 2))))
											v138 = v136 & int32(65531)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 68, 2))) = uint16(v138)
											v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 70, 2))))
											v141 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 70, 2))))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16, 8))) = int64(957777707015)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 12, 4))) = int32(18519836)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = int32(16361128)
											v148 = v140 | v141
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 70, 2))) = uint16(v148)
											v150 = int64(80)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 200, 8))) = v150
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 192, 4))) = v118 + int32(210)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 184, 8))) = v125
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 168, 4))) = v121
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 164, 1))) = uint8(v123)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 148, 4))) = int32(18519724)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 144, 4))) = int32(18767492)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 140, 4))) = v118 + int32(92)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 136, 4))) = v134
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 208, 2))) = uint16(v121)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 300, 8))) = v150
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 309, 1))) = uint8(v121)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 292, 4))) = v118 + int32(310)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 196, 4))) = v121
											v182 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
											v184 = v182 * int64(21)
											if base.I32_wrap_i64(int64(base.Ui64(v184)>>(uint(int64(32))%64))) != 0 {
												v189 = int32(-1)
											} else {
												v189 = base.I32_wrap_i64(v184)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4))) = v189
											v191 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 308, 1))) = uint8(v191)
											v193 = int32(18519724)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 392, 4))) = v193
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 296, 4))) = v191
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 412, 2))) = uint16(v191)
											v199, v199__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v118, int32(396), v199, v199__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 416, 4))) = v193
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 436, 2))) = uint16(v191)
											base.Simd_p_v128_store(m, v118, int32(420), v11, v11__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 440, 4))) = int32(-1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 128, 4))) = int32(16228340)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = int32(16227428)
											v214 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 52, 8))) = v214
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v118
											v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
											v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 44, 4)))
											v219 = m.T0[v218].(func(*base.Module, int32, int32, int32) int32)(m, v118, l1, l2)
											mBase = m.M
											v220 = m.ExcPending
											if v220 != 0 {
												return int32(0)
											} else {
												v227 = v219
												if v79 == int32(0) {
													v245 = v227
												} else {
													v231 = v14 + int32(12)
													v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4))) = v232
													v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4))) = v234
													v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 12, 4))) = v236
													v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 8, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v238
													v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v240
													v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 12, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v242
													v245 = v227
												}
												m.G0 = v14 + int32(32)
												return v245
											}
										}
									} else {
										v227 = int32(1)
										if v79 == int32(0) {
											v245 = v227
										} else {
											v231 = v14 + int32(12)
											v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4))) = v232
											v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4))) = v234
											v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 12, 4))) = v236
											v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v238
											v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v240
											v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 12, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v242
											v245 = v227
										}
										m.G0 = v14 + int32(32)
										return v245
									}
								}
							} else {
								v90 = F__ZN9Item_func10fix_fieldsEP3THDPP4Item(m, l0, l1, l2)
								mBase = m.M
								v91 = m.ExcPending
								if v91 != 0 {
									return int32(0)
								} else {
									v245 = v90
									m.G0 = v14 + int32(32)
									return v245
								}
							}
						}
					}
				}
			}
		} else {
			v38 = v25
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 396, 4)))
			v42 = m.T0[v41].(func(*base.Module, int32) int32)(m, v38)
			mBase = m.M
			v43 = m.ExcPending
			if v43 != 0 {
				return int32(0)
			} else {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 112, 4)))
				v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, v42)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return int32(0)
				} else {
					if v46 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = int32(16780264)
						v52 = int32(0)
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
						if v53 == int32(5) {
							v79 = v52
						} else {
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4)))
							if v57 == int32(3) {
								v79 = v52
							} else {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
								if v60 == v61 {
									v79 = v52
								} else {
									v64 = v14 + int32(12)
									v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = v65
									v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4))) = v67
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 4))) = v69
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v71
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v73
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v75
									v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
									v79 = v77
								}
							}
						}
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
						v82 = F_alloc_root(m, v80, int32(448))
						mBase = m.M
						v83 = m.ExcPending
						if v83 != 0 {
							m.ExcPending = 0
							m.G0 = v14
							F__ZSt9terminatev(m)
							mBase = m.M
							v89 = m.ExcPending
							if v89 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v82 != 0 {
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
								v96 = F_alloc_root(m, v94, int32(96))
								mBase = m.M
								v97 = m.ExcPending
								if v97 != 0 {
									m.ExcPending = 0
									m.G0 = v14
									F__ZSt9terminatev(m)
									mBase = m.M
									v103 = m.ExcPending
									if v103 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v96 != 0 {
										v104 = F__ZN4ItemC2EP3THD(m, v96, l1)
										mBase = m.M
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 16, 8))) = int64(957777707015)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 12, 4))) = int32(18519836)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 88, 8))) = int64(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 80, 4))) = int32(16265600)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4))) = int32(16264724)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4))) = int32(1)
									} else {
									}
									v118 = F__ZN4ItemC2EP3THD(m, v82, l1)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 96, 4))) = int32(2)
									v121 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 80, 4))) = v121
									v123 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 112, 1))) = uint8(v123)
									v125 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 104, 8))) = v125
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 92, 4))) = v96
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 88, 4))) = v93
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 120, 8))) = v125
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = int32(16360184)
									v134 = v118 + int32(88)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 84, 4))) = v134
									v136 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 68, 2))))
									v138 = v136 & int32(65531)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 68, 2))) = uint16(v138)
									v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 70, 2))))
									v141 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 70, 2))))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16, 8))) = int64(957777707015)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 12, 4))) = int32(18519836)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = int32(16361128)
									v148 = v140 | v141
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 70, 2))) = uint16(v148)
									v150 = int64(80)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 200, 8))) = v150
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 192, 4))) = v118 + int32(210)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 184, 8))) = v125
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 168, 4))) = v121
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 164, 1))) = uint8(v123)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 148, 4))) = int32(18519724)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 144, 4))) = int32(18767492)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 140, 4))) = v118 + int32(92)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 136, 4))) = v134
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 208, 2))) = uint16(v121)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 300, 8))) = v150
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 309, 1))) = uint8(v121)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 292, 4))) = v118 + int32(310)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 196, 4))) = v121
									v182 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
									v184 = v182 * int64(21)
									if base.I32_wrap_i64(int64(base.Ui64(v184)>>(uint(int64(32))%64))) != 0 {
										v189 = int32(-1)
									} else {
										v189 = base.I32_wrap_i64(v184)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4))) = v189
									v191 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 308, 1))) = uint8(v191)
									v193 = int32(18519724)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 392, 4))) = v193
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 296, 4))) = v191
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 412, 2))) = uint16(v191)
									v199, v199__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v118, int32(396), v199, v199__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 416, 4))) = v193
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 436, 2))) = uint16(v191)
									base.Simd_p_v128_store(m, v118, int32(420), v11, v11__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 440, 4))) = int32(-1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 128, 4))) = int32(16228340)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = int32(16227428)
									v214 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 52, 8))) = v214
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v118
									v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
									v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 44, 4)))
									v219 = m.T0[v218].(func(*base.Module, int32, int32, int32) int32)(m, v118, l1, l2)
									mBase = m.M
									v220 = m.ExcPending
									if v220 != 0 {
										return int32(0)
									} else {
										v227 = v219
										if v79 == int32(0) {
											v245 = v227
										} else {
											v231 = v14 + int32(12)
											v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4))) = v232
											v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4))) = v234
											v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 12, 4))) = v236
											v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v238
											v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v240
											v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 12, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v242
											v245 = v227
										}
										m.G0 = v14 + int32(32)
										return v245
									}
								}
							} else {
								v227 = int32(1)
								if v79 == int32(0) {
									v245 = v227
								} else {
									v231 = v14 + int32(12)
									v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4))) = v232
									v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4))) = v234
									v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 12, 4))) = v236
									v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v238
									v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v240
									v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v242
									v245 = v227
								}
								m.G0 = v14 + int32(32)
								return v245
							}
						}
					} else {
						v90 = F__ZN9Item_func10fix_fieldsEP3THDPP4Item(m, l0, l1, l2)
						mBase = m.M
						v91 = m.ExcPending
						if v91 != 0 {
							return int32(0)
						} else {
							v245 = v90
							m.G0 = v14 + int32(32)
							return v245
						}
					}
				}
			}
		}
	}
}
func F__ZN13Item_func_ord18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int64
	_ = v6
	var v8 int64
	_ = v8
	var v13 int32
	_ = v13
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v6 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 88, 4))))
	v8 = v6 * int64(7)
	if base.I32_wrap_i64(int64(base.Ui64(v8)>>(uint(int64(32))%64))) != 0 {
		v13 = int32(-1)
	} else {
		v13 = base.I32_wrap_i64(v8)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v13
	return int32(0)
}
func F__ZN13Item_func_sha18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	var v13 int64
	_ = v13
	var v18 int32
	_ = v18
	v4 = m.G1
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(372))), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2500, 4)))
	v9 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 88, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v8
	v13 = v9 * int64(40)
	if base.I32_wrap_i64(int64(base.Ui64(v13)>>(uint(int64(32))%64))) != 0 {
		v18 = int32(-1)
	} else {
		v18 = base.I32_wrap_i64(v13)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v18
	return int32(0)
}
func F__ZN13Item_func_xor15neg_transformerEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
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
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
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
	var v61 int64
	_ = v61
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v86 int64
	_ = v86
	var v91 int64
	_ = v91
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v140 int64
	_ = v140
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v163 int32
	_ = v163
	var v168 int64
	_ = v168
	var v173 int64
	_ = v173
	var v178 int32
	_ = v178
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 716, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32, int32) int32)(m, v10, l1)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		if v13 != 0 {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v19 = F_alloc_root(m, v17, int32(136))
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v19 == int32(0) {
					return int32(0)
				} else {
					v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 4)))
					v129 = v19
					v130 = v13
					v131 = v128
					v133 = F__ZN4ItemC2EP3THD(m, v129, l1)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 96, 4))) = int32(2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 80, 4))) = int32(0)
					v138 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 112, 1))) = uint8(v138)
					v140 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 104, 8))) = v140
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 92, 4))) = v131
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 88, 4))) = v130
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 120, 8))) = v140
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4))) = int32(16360184)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 84, 4))) = v133 + int32(88)
					v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 68, 2))))
					v153 = v151 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 68, 2))) = uint16(v153)
					v155 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 70, 2))))
					v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 70, 2))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 16, 8))) = int64(957777707015)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 12, 4))) = int32(18519836)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4))) = int32(16361128)
					v163 = v155 | v156
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 70, 2))) = uint16(v163)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 128, 4))) = int32(16224528)
					v168 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4))) = int32(16223628)
					v173 = v168 * int64(21)
					if base.I32_wrap_i64(int64(base.Ui64(v173)>>(uint(int64(32))%64))) != 0 {
						v178 = int32(-1)
					} else {
						v178 = base.I32_wrap_i64(v173)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4))) = v178
					return v133
				}
			}
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 716, 4)))
			v31 = m.T0[v30].(func(*base.Module, int32, int32) int32)(m, v28, l1)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				if v31 != 0 {
					v35 = F_alloc_root(m, v33, int32(136))
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v35 == int32(0) {
							return int32(0)
						} else {
							v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
							v129 = v35
							v130 = v122
							v131 = v31
							v133 = F__ZN4ItemC2EP3THD(m, v129, l1)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 96, 4))) = int32(2)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 80, 4))) = int32(0)
							v138 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 112, 1))) = uint8(v138)
							v140 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 104, 8))) = v140
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 92, 4))) = v131
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 88, 4))) = v130
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 120, 8))) = v140
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4))) = int32(16360184)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 84, 4))) = v133 + int32(88)
							v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 68, 2))))
							v153 = v151 & int32(65531)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 68, 2))) = uint16(v153)
							v155 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 70, 2))))
							v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 70, 2))))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 16, 8))) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 12, 4))) = int32(18519836)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4))) = int32(16361128)
							v163 = v155 | v156
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 70, 2))) = uint16(v163)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 128, 4))) = int32(16224528)
							v168 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4))) = int32(16223628)
							v173 = v168 * int64(21)
							if base.I32_wrap_i64(int64(base.Ui64(v173)>>(uint(int64(32))%64))) != 0 {
								v178 = int32(-1)
							} else {
								v178 = base.I32_wrap_i64(v173)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4))) = v178
							return v133
						}
					}
				} else {
					v44 = F_alloc_root(m, v33, int32(136))
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						m.ExcPending = 0
						m.G0 = v8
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
						if v44 != 0 {
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
							v54 = F__ZN4ItemC2EP3THD(m, v44, l1)
							mBase = m.M
							v55 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 96, 4))) = v55
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 80, 4))) = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 112, 1))) = uint8(v55)
							v61 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 104, 8))) = v61
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 88, 4))) = v53
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 120, 8))) = v61
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = int32(16360184)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 84, 4))) = v54 + int32(88)
							v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 68, 2))))
							v73 = v71 & int32(65531)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 68, 2))) = uint16(v73)
							v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 70, 2))))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 8))) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4))) = int32(18519836)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = int32(16361128)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 70, 2))) = uint16(v75)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 128, 4))) = int32(16225476)
							v86 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = int32(16224576)
							v91 = v86 * int64(21)
							if base.I32_wrap_i64(int64(base.Ui64(v91)>>(uint(int64(32))%64))) != 0 {
								v96 = int32(-1)
							} else {
								v96 = base.I32_wrap_i64(v91)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4))) = v96
						} else {
						}
						v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
						v103 = F_alloc_root(m, v101, int32(136))
						mBase = m.M
						v104 = m.ExcPending
						if v104 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v110 = m.ExcPending
							if v110 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v103 == int32(0) {
								return int32(0)
							} else {
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
								v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
								v129 = v103
								v130 = v44
								v131 = v116
								v133 = F__ZN4ItemC2EP3THD(m, v129, l1)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 96, 4))) = int32(2)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 80, 4))) = int32(0)
								v138 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 112, 1))) = uint8(v138)
								v140 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 104, 8))) = v140
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 92, 4))) = v131
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 88, 4))) = v130
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 120, 8))) = v140
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4))) = int32(16360184)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 84, 4))) = v133 + int32(88)
								v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 68, 2))))
								v153 = v151 & int32(65531)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 68, 2))) = uint16(v153)
								v155 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 70, 2))))
								v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 70, 2))))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 16, 8))) = int64(957777707015)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 12, 4))) = int32(18519836)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4))) = int32(16361128)
								v163 = v155 | v156
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 70, 2))) = uint16(v163)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 128, 4))) = int32(16224528)
								v168 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4))) = int32(16223628)
								v173 = v168 * int64(21)
								if base.I32_wrap_i64(int64(base.Ui64(v173)>>(uint(int64(32))%64))) != 0 {
									v178 = int32(-1)
								} else {
									v178 = base.I32_wrap_i64(v173)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4))) = v178
								return v133
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN13Item_proc_int7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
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
	v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	v5 = m.G1
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(372))), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2500, 4)))
	v10 = F__ZN6String7set_intExbPK15charset_info_st(m, l1, v3, int32(0), v9)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return l1
	}
}
func F__ZN13Item_str_func7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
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
	var v36 int32
	_ = v36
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
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int64
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v83 int64
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v101 int32
	_ = v101
	var v103 int64
	_ = v103
	var v109 int64
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	v2 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(96)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 2))) = uint16(v2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8))) = int64(94489280512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v10 + int32(38)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 148, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32, int32) int32)(m, l0, v10+int32(16))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		v82 = int32(m.ExcTag)
		v83 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v10
		v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 1))))
		if v86 == int32(1) {
			v89 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 1))) = uint8(v89)
			v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
			F_my_free(m, v91)
			mBase = m.M
			v93 = m.ExcPending
			if v93 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v101 = m.ExcPending
				if v101 != 0 {
					return int64(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v82)
					m.ExcVals[0] = uint64(v83)
					m.ExcPending = 1
				}
				return int64(0)
			}
		} else {
			{
				m.ExcTag = uint32(v82)
				m.ExcVals[0] = uint64(v83)
				m.ExcPending = 1
			}
			return int64(0)
		}
	} else {
		if v28 == int32(0) {
			v109 = int64(0)
			v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 1))))
			if v110 == int32(1) {
				v113 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 1))) = uint8(v113)
				v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
				F_my_free(m, v115)
				mBase = m.M
				v117 = m.ExcPending
				if v117 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v123 = m.ExcPending
					if v123 != 0 {
						return int64(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v10 + int32(96)
					return v109
				}
			} else {
				m.G0 = v10 + int32(96)
				return v109
			}
		} else {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
			v36 = v10 + int32(62)
			v37 = m.G1
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(372))), 0, 4)))
			v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 10447, 1))))
			v42 = int32(1)
			v43 = v41 ^ v42
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))) = uint8(v43)
			v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 10447, 1))))
			v47 = v45 ^ v42
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))) = uint8(v47)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 4))) = v33 + v32
			v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 2))))
			v53 = v10 - int32(-64)
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 104, 4)))
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 76, 4)))
			v60 = m.T0[v59].(func(*base.Module, int32, int32, int32, int32) int64)(m, v34, v33, v53, v53|int32(4))
			mBase = m.M
			v61 = m.ExcPending
			if v61 != 0 {
				v82 = int32(m.ExcTag)
				v83 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 1))))
				if v86 == int32(1) {
					v89 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 1))) = uint8(v89)
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
					F_my_free(m, v91)
					mBase = m.M
					v93 = m.ExcPending
					if v93 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v101 = m.ExcPending
						if v101 != 0 {
							return int64(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v82)
							m.ExcVals[0] = uint64(v83)
							m.ExcPending = 1
						}
						return int64(0)
					}
				} else {
					{
						m.ExcTag = uint32(v82)
						m.ExcVals[0] = uint64(v83)
						m.ExcPending = 1
					}
					return int64(0)
				}
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 8))) = v60
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 94, 2))) = uint16(v51)
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))) = uint8(base.B2i32(int32(0) < v64))
				v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 94, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 14, 2))) = uint16(v68)
				F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m(m, v10-int32(-64), v40, v10+int32(14), int32(8744223), v34, v33, v32)
				mBase = m.M
				v76 = m.ExcPending
				if v76 != 0 {
					v82 = int32(m.ExcTag)
					v83 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 1))))
					if v86 == int32(1) {
						v89 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 1))) = uint8(v89)
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
						F_my_free(m, v91)
						mBase = m.M
						v93 = m.ExcPending
						if v93 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v101 = m.ExcPending
							if v101 != 0 {
								return int64(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v82)
								m.ExcVals[0] = uint64(v83)
								m.ExcPending = 1
							}
							return int64(0)
						}
					} else {
						{
							m.ExcTag = uint32(v82)
							m.ExcVals[0] = uint64(v83)
							m.ExcPending = 1
						}
						return int64(0)
					}
				} else {
					v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 8)))
					v109 = v103
					v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 1))))
					if v110 == int32(1) {
						v113 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 1))) = uint8(v113)
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
						F_my_free(m, v115)
						mBase = m.M
						v117 = m.ExcPending
						if v117 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v123 = m.ExcPending
							if v123 != 0 {
								return int64(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v10 + int32(96)
							return v109
						}
					} else {
						m.G0 = v10 + int32(96)
						return v109
					}
				}
			}
		}
	}
}
func F__ZN13Item_timefunc7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int64
	_ = v22
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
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
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int64
	_ = v102
	var v107 int64
	_ = v107
	var v108 int64
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	v10 = m.G1
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(372))), 0, 4)))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1884, 1))))
	if v16&int32(4) != 0 {
		v19 = int32(64)
	} else {
		v19 = int32(32)
	}
	v22 = base.I64_extend_i32_u(v19) | int64(4328521732)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 8))) = v22
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v22
	F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m, v6+int32(-52), v13, v6+int32(-4), l0, v8)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		return int32(0)
	} else {
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 4)))
		if v34 == int32(2) {
			v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519836)
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			if base.Ui32(v40) <= base.Ui32(int32(29)) {
				v46 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), int32(30))
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return int32(0)
				} else {
					if v46 != 0 {
					} else {
						v49 = v6 + int32(-52)
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v51 = int32(0)
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
						if v53 != 0 {
							v58 = v51
						} else {
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
							if v54 != 0 {
								v58 = v51
							} else {
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
								v58 = v55 * int32(24)
							}
						}
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
						v60 = v59 + v58
						v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 28, 1))))
						if v61 != 0 {
							v62 = int32(45)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))) = uint8(v62)
							v66 = v50 + int32(1)
						} else {
							v66 = v50
						}
						if base.Ui32(int32(100)) <= base.Ui32(v60) {
							v71 = F_longlong10_to_str(m, base.I64_extend_i32_u(v60), v66, int32(10))
							mBase = m.M
							v78 = v71
						} else {
							v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60<<(uint(int32(1))%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 2))) = uint16(v74)
							v78 = v66 + int32(2)
						}
						v79 = int32(58)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))) = uint8(v79)
						if v37 == int32(39) {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 24, 4)))
							if v85 != 0 {
								v86 = int32(6)
							} else {
								v86 = int32(0)
							}
							v87 = v86
						} else {
							v87 = v37
						}
						v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 1))))
						v89 = int32(58)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 3, 1))) = uint8(v89)
						v91 = int32(1)
						v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88<<(uint(v91)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1, 2))) = uint16(v93)
						v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 1))))
						v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95<<(uint(v91)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 2))) = uint16(v98)
						if v87 != 0 {
							v100 = int32(46)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 6, 1))) = uint8(v100)
							v102 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 24, 4))))
							v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v87)<<(uint(int32(3))%32))), 18548192, 8)))
							v108 = base.I64_div_s(v102, v107)
							v112 = F_fmt_usec(m, base.I32_wrap_i64(v108), v78+int32(7), v87)
							mBase = m.M
							v115 = v112
						} else {
							v115 = v78 + int32(6)
						}
						v116 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))) = uint8(v116)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v115 - v50
					}
					v121 = l1
					m.G0 = v8 - int32(-64)
					return v121
				}
			} else {
				v49 = v6 + int32(-52)
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v51 = int32(0)
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
				if v53 != 0 {
					v58 = v51
				} else {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
					if v54 != 0 {
						v58 = v51
					} else {
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
						v58 = v55 * int32(24)
					}
				}
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
				v60 = v59 + v58
				v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 28, 1))))
				if v61 != 0 {
					v62 = int32(45)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))) = uint8(v62)
					v66 = v50 + int32(1)
				} else {
					v66 = v50
				}
				if base.Ui32(int32(100)) <= base.Ui32(v60) {
					v71 = F_longlong10_to_str(m, base.I64_extend_i32_u(v60), v66, int32(10))
					mBase = m.M
					v78 = v71
				} else {
					v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60<<(uint(int32(1))%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 2))) = uint16(v74)
					v78 = v66 + int32(2)
				}
				v79 = int32(58)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))) = uint8(v79)
				if v37 == int32(39) {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 24, 4)))
					if v85 != 0 {
						v86 = int32(6)
					} else {
						v86 = int32(0)
					}
					v87 = v86
				} else {
					v87 = v37
				}
				v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 1))))
				v89 = int32(58)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 3, 1))) = uint8(v89)
				v91 = int32(1)
				v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88<<(uint(v91)%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1, 2))) = uint16(v93)
				v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 1))))
				v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95<<(uint(v91)%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 2))) = uint16(v98)
				if v87 != 0 {
					v100 = int32(46)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 6, 1))) = uint8(v100)
					v102 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 24, 4))))
					v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v87)<<(uint(int32(3))%32))), 18548192, 8)))
					v108 = base.I64_div_s(v102, v107)
					v112 = F_fmt_usec(m, base.I32_wrap_i64(v108), v78+int32(7), v87)
					mBase = m.M
					v115 = v112
				} else {
					v115 = v78 + int32(6)
				}
				v116 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))) = uint8(v116)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v115 - v50
				v121 = l1
				m.G0 = v8 - int32(-64)
				return v121
			}
		} else {
			v121 = int32(0)
			m.G0 = v8 - int32(-64)
			return v121
		}
	}
}

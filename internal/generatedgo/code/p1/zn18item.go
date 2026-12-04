package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN18Item_cache_decimal11cache_valueEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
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
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45, v45__h uint64
	_, _ = v45, v45__h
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
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v7 == int32(0) {
		return base.B2i32(v7 != int32(0))
	} else {
		v10 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v10)
		v12 = m.G1
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(372))), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16248, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 556, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v20 = l0 + int32(108)
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 220, 4)))
		v23 = m.T0[v22].(func(*base.Module, int32, int32) int32)(m, v18, v20)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			if v17 == int32(5) {
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16248, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 556, 4)))
				if v30 != int32(5) {
				} else {
					v33 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v33)
				}
			}
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 74, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 1))) = uint8(v36)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v36)
			if v23 == v20 {
			} else {
				if v36&int32(1) != 0 {
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v42
					v44 = int32(0)
					base.Simd_p_fx0(m, v23, v20)
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v48
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v50
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v52
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v54
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 36, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v56
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v58
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 44, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v60
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = v62
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 52, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = l0 + int32(128)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v64
				}
			}
			return base.B2i32(v7 != int32(0))
		}
	}
}
func F__ZN18Item_cache_wrapper13save_in_fieldEP5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 64, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32, int32, int32) int32)(m, v5, l1, l2)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v13)
		return v8
	}
}
func F__ZN18Item_cache_wrapper39add_maybe_null_after_ora_join_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v4 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 68, 2))))
	if v4&int32(1) != 0 {
		v7 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
		v9 = v7 | int32(1)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v9)
	} else {
	}
	return int32(0)
}
func F__ZN18Item_date_typecastC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v11 int64
	_ = v11
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	v4 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	v5 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 96, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 80, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 112, 1))) = uint8(v5)
	v11 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 104, 8))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 88, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 120, 8))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))) = int32(16362360)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 84, 4))) = v4 + int32(88)
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 68, 2))))
	v23 = v21 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 68, 2))) = uint16(v23)
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))) = int32(16673728)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 70, 2))) = uint16(v25)
	return v4
}
func F__ZN18Item_default_value19create_tmp_field_exEP11st_mem_rootP5TABLEP13Tmp_field_srcPK15Tmp_field_param(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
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
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 132, 4)))
	if v13 == int32(0) {
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 1))))
		if v16&int32(16) == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v12
			v63 = F__ZN10Item_field32create_tmp_field_from_item_fieldEP11st_mem_rootP5TABLEP8Item_refPK15Tmp_field_param(m, l0, l1, l2, int32(0), l4)
			mBase = m.M
			v64 = m.ExcPending
			if v64 != 0 {
				return int32(0)
			} else {
				v66 = v63
				m.G0 = v10 + int32(16)
				return v66
			}
		} else {
			v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 3, 1))))
			if v21 == int32(1) {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v24
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = l0
			}
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 92, 4)))
			v29 = m.T0[v28].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 128, 4)))
				v35 = m.T0[v34].(func(*base.Module, int32, int32) int32)(m, v29, l0)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					v37 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 1))) = uint8(v37)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v37
					v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
					if v44&int32(1) != 0 {
						v47 = int32(8953159)
					} else {
						v47 = v37
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v47
					v53 = F__ZNK12Type_handler25make_and_init_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP5TABLE(m, v35, l1, l0+int32(52), v10+int32(4), l0, l2)
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						return int32(0)
					} else {
						if v53 == int32(0) {
							v66 = v37
						} else {
							v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1, 1))))
							if v57 != int32(1) {
								v66 = v53
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v53
								v66 = v53
							}
						}
						m.G0 = v10 + int32(16)
						return v66
					}
				}
			}
		}
	} else {
		v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 3, 1))))
		if v21 == int32(1) {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v24
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = l0
		}
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 92, 4)))
		v29 = m.T0[v28].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return int32(0)
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 128, 4)))
			v35 = m.T0[v34].(func(*base.Module, int32, int32) int32)(m, v29, l0)
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return int32(0)
			} else {
				v37 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 1))) = uint8(v37)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v37
				v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
				if v44&int32(1) != 0 {
					v47 = int32(8953159)
				} else {
					v47 = v37
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v47
				v53 = F__ZNK12Type_handler25make_and_init_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP5TABLE(m, v35, l1, l0+int32(52), v10+int32(4), l0, l2)
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					return int32(0)
				} else {
					if v53 == int32(0) {
						v66 = v37
					} else {
						v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1, 1))))
						if v57 != int32(1) {
							v66 = v53
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v53
							v66 = v53
						}
					}
					m.G0 = v10 + int32(16)
					return v66
				}
			}
		}
	}
}
func F__ZN18Item_default_value8val_realEv(m *base.Module, l0 int32) float64 {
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 float64
	_ = v28
	var v29 int32
	_ = v29
	var v30 float64
	_ = v30
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 132, 4)))
	if v5 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 200, 4)))
		v8 = m.T0[v7].(func(*base.Module, int32) int32)(m, v4)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return float64(0)
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			v13 = v12
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
			if v14 != 0 {
				v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 102, 1))))
				v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
				v20 = v15 & v16
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
				v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 506, 1))))
				v20 = v19
			}
			v22 = v20 & int32(255)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v22 != int32(0)))
			if v22 != 0 {
				v30 = float64(0)
				return v30
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 112, 4)))
				v28 = m.T0[v27].(func(*base.Module, int32) float64)(m, v13)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return float64(0)
				} else {
					v30 = v28
					return v30
				}
			}
		}
	} else {
		v13 = v4
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
		if v14 != 0 {
			v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 102, 1))))
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
			v20 = v15 & v16
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 506, 1))))
			v20 = v19
		}
		v22 = v20 & int32(255)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v22 != int32(0)))
		if v22 != 0 {
			v30 = float64(0)
			return v30
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 112, 4)))
			v28 = m.T0[v27].(func(*base.Module, int32) float64)(m, v13)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return float64(0)
			} else {
				v30 = v28
				return v30
			}
		}
	}
}
func F__ZN18Item_func_boundary11Transporter12single_pointEdd(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	return int32(0)
}
func F__ZN18Item_func_coalesce6ref_opEP3THD(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v38 int32
	_ = v38
	v4 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	if v7 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	v11 = v4
	v12 = v4
	goto L5
L3:
	;
	goto L4
L4:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(0)
	v38 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v38)
	goto L1
L5:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v11)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 176, 4)))
	m.T0[v18].(func(*base.Module, int32, int32, int32))(m, l0, v16, l2)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	return
L8:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v21 == int32(0) {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v27 = v12 + int32(1)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	if base.Ui32(v27) < base.Ui32(v28) {
		v11 = v11 + int32(4)
		v12 = v27
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
}
func F__ZN18Item_func_compressD0Ev(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16591844)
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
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
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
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
func F__ZN18Item_func_interval18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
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
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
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
	var v76 int32
	_ = v76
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
	var v82 int32
	_ = v82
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
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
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
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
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
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v165 int32
	_ = v165
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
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
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 float64
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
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
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268, v268__h uint64
	_, _ = v268, v268__h
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 float64
	_ = v312
	var v313 int32
	_ = v313
	var v322 int32
	_ = v322
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int64
	_ = v348
	var v349 int32
	_ = v349
	var v350 int64
	_ = v350
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int64
	_ = v368
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v386 int32
	_ = v386
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 396, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, v12)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v386
L2:
	;
	return int32(0)
L3:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 684, 4)))
	v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, v15)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	if v21 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v27 = int32(0)
	goto L8
L6:
	;
	goto L7
L7:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 396, 4)))
	v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v65)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L2
	} else {
		goto L15
	}
L8:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 396, 4)))
	v39 = m.T0[v38].(func(*base.Module, int32) int32)(m, v36)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L2
	} else {
		goto L10
	}
L9:
	;
	goto L7
L10:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 688, 4)))
	v43 = m.T0[v42].(func(*base.Module, int32, int32) int32)(m, v39, v27)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L2
	} else {
		goto L11
	}
L11:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 696, 4)))
	v48 = m.T0[v47].(func(*base.Module, int32, int32) int32)(m, v43, int32(1))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L2
	} else {
		goto L12
	}
L12:
	;
	if v48 != 0 {
		v386 = int32(1)
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v51 = v27 + int32(1)
	if v21 != v51 {
		v27 = v51
		goto L8
	} else {
		goto L14
	}
L14:
	;
	goto L9
L15:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 688, 4)))
	v73 = m.T0[v72].(func(*base.Module, int32, int32) int32)(m, v68, int32(0))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L2
	} else {
		goto L16
	}
L16:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 92, 4)))
	v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v73)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L2
	} else {
		goto L17
	}
L17:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 52, 4)))
	v81 = m.T0[v80].(func(*base.Module, int32) int32)(m, v77)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L2
	} else {
		goto L18
	}
L18:
	;
	if v81 != int32(4) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 396, 4)))
	v89 = m.T0[v88].(func(*base.Module, int32) int32)(m, v86)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L2
	} else {
		goto L22
	}
L20:
	;
	v107 = int32(1)
	goto L21
L21:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v107)
	if base.Ui32(v21) < base.Ui32(int32(9)) {
		goto L26
	} else {
		goto L27
	}
L22:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 688, 4)))
	v94 = m.T0[v93].(func(*base.Module, int32, int32) int32)(m, v89, int32(0))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L2
	} else {
		goto L23
	}
L23:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 92, 4)))
	v98 = m.T0[v97].(func(*base.Module, int32) int32)(m, v94)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L2
	} else {
		goto L24
	}
L24:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 52, 4)))
	v102 = m.T0[v101].(func(*base.Module, int32) int32)(m, v98)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L2
	} else {
		goto L25
	}
L25:
	;
	v107 = base.B2i32(v102 == int32(2))
	goto L21
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(2)
	v336 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v338 = v336 & int32(65534)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v338)
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 4)))
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 396, 4)))
	v344 = m.T0[v343].(func(*base.Module, int32) int32)(m, v341)
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		goto L2
	} else {
		goto L71
	}
L27:
	;
	v115 = int32(2)
	goto L28
L28:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 396, 4)))
	v126 = m.T0[v125].(func(*base.Module, int32) int32)(m, v123)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L2
	} else {
		goto L30
	}
L29:
	;
	if v142 != 0 {
		goto L26
	} else {
		goto L39
	}
L30:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 688, 4)))
	v132 = m.T0[v131].(func(*base.Module, int32, int32) int32)(m, v126, v115-int32(1))
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L2
	} else {
		goto L31
	}
L31:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 284, 4)))
	v136 = m.T0[v135].(func(*base.Module, int32) int32)(m, v132)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L2
	} else {
		goto L32
	}
L32:
	;
	if v136 == int32(0) {
		goto L26
	} else {
		goto L33
	}
L33:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 348, 4)))
	v142 = m.T0[v141].(func(*base.Module, int32) int32)(m, v132)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L2
	} else {
		goto L34
	}
L34:
	;
	if v142 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	if base.B2i32(base.Ui32(v21) <= base.Ui32(v115)) == int32(0) {
		v115 = v115 + int32(1)
		goto L28
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	goto L29
L38:
	;
	goto L37
L39:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v154 = int32(72)
	v158 = F_alloc_root(m, v153, v21*v154-v154)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L2
	} else {
		goto L40
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v158
	if v158 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	return int32(1)
L42:
	;
	goto L43
L43:
	;
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))))
	if v165 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v172 = int32(8)
	v173 = int32(1)
	goto L47
L45:
	;
	goto L46
L46:
	;
	v205 = int32(0)
	v210 = int32(1)
	goto L53
L47:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 396, 4)))
	v184 = m.T0[v183].(func(*base.Module, int32) int32)(m, v181)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L2
	} else {
		goto L49
	}
L48:
	;
	goto L26
L49:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 688, 4)))
	v188 = m.T0[v187].(func(*base.Module, int32, int32) int32)(m, v184, v173)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L2
	} else {
		goto L50
	}
L50:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 128, 4)))
	v192 = m.T0[v191].(func(*base.Module, int32) float64)(m, v188)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L2
	} else {
		goto L51
	}
L51:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194+v172)), 0, 8))) = v192
	v200 = v173 + int32(1)
	if v21 != v200 {
		v172 = v172 + int32(72)
		v173 = v200
		goto L47
	} else {
		goto L52
	}
L52:
	;
	goto L48
L53:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 396, 4)))
	v218 = m.T0[v217].(func(*base.Module, int32) int32)(m, v215)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L2
	} else {
		goto L55
	}
L54:
	;
	goto L26
L55:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 688, 4)))
	v222 = m.T0[v221].(func(*base.Module, int32, int32) int32)(m, v218, v210)
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L2
	} else {
		goto L56
	}
L56:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v225 = v224 + v205
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 92, 4)))
	v228 = m.T0[v227].(func(*base.Module, int32) int32)(m, v222)
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L2
	} else {
		goto L59
	}
L57:
	;
	v322 = v210 + int32(1)
	if v21 != v322 {
		v205 = v205 + int32(72)
		v210 = v322
		goto L53
	} else {
		goto L70
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4))) = int32(1)
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 128, 4)))
	v312 = m.T0[v311].(func(*base.Module, int32) float64)(m, v222)
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L2
	} else {
		goto L69
	}
L59:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 52, 4)))
	v232 = m.T0[v231].(func(*base.Module, int32) int32)(m, v228)
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L2
	} else {
		goto L60
	}
L60:
	;
	if v232 != int32(4) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 92, 4)))
	v238 = m.T0[v237].(func(*base.Module, int32) int32)(m, v222)
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L2
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4))) = int32(4)
	v250 = v225 + int32(32)
	v252 = v225 + int32(36)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4))) = v252
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(24))), 0, 4))) = int32(9)
	v259 = v225 + int32(16)
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 168, 4)))
	v262 = m.T0[v261].(func(*base.Module, int32, int32) int32)(m, v222, v259)
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L2
	} else {
		goto L67
	}
L64:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 52, 4)))
	v242 = m.T0[v241].(func(*base.Module, int32) int32)(m, v238)
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L2
	} else {
		goto L65
	}
L65:
	;
	if v242 != int32(2) {
		goto L58
	} else {
		goto L66
	}
L66:
	;
	goto L63
L67:
	;
	if v262 == v259 {
		goto L57
	} else {
		goto L68
	}
L68:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 16, 4))) = v265
	v267 = int32(0)
	base.Simd_p_fx0(m, v262, v259)
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))) = v271
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(40))), 0, 4))) = v275
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(44))), 0, 4))) = v279
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(48))), 0, 4))) = v283
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(52))), 0, 4))) = v287
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(56))), 0, 4))) = v291
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(60))), 0, 4))) = v295
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225-int32(-64))), 0, 4))) = v299
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4))) = v252
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(68))), 0, 4))) = v301
	goto L57
L69:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(8))), 0, 8))) = v312
	goto L57
L70:
	;
	goto L54
L71:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 4)))
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 236, 4)))
	v348 = m.T0[v347].(func(*base.Module, int32) int64)(m, v344)
	mBase = m.M
	v349 = m.ExcPending
	if v349 != 0 {
		goto L2
	} else {
		goto L72
	}
L72:
	;
	v350 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v348 | v350
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 4)))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 284, 4)))
	v355 = m.T0[v354].(func(*base.Module, int32) int32)(m, v344)
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L2
	} else {
		goto L73
	}
L73:
	;
	v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
	v358 = v355 & v357
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v358)
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 4)))
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 396, 4)))
	v364 = m.T0[v363].(func(*base.Module, int32) int32)(m, v361)
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L2
	} else {
		goto L74
	}
L74:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 4)))
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 244, 4)))
	v368 = m.T0[v367].(func(*base.Module, int32) int64)(m, v364)
	mBase = m.M
	v369 = m.ExcPending
	if v369 != 0 {
		goto L2
	} else {
		goto L75
	}
L75:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v368
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 4)))
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 396, 4)))
	v375 = m.T0[v374].(func(*base.Module, int32) int32)(m, v372)
	mBase = m.M
	v376 = m.ExcPending
	if v376 != 0 {
		goto L2
	} else {
		goto L76
	}
L76:
	;
	v377 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))))
	v378 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 70, 2))))
	v379 = v377 | v378
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))) = uint16(v379)
	v386 = int32(0)
	goto L1
}
func F__ZN18Item_func_isclosed7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11, v11__h uint64
	_, _ = v11, v11__h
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
	var v28 int64
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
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
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v72 int64
	_ = v72
	var v74 int64
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	v2 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4))) = int32(18521900)
	v11, v11__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v7, int32(28), v11, v11__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 2))) = uint16(v2)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 148, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32, int32) int32)(m, v17, v7+int32(24))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		v51 = int32(m.ExcTag)
		v52 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))))
		if v55 == int32(1) {
			v58 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))) = uint8(v58)
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
			F_my_free(m, v60)
			mBase = m.M
			v62 = m.ExcPending
			if v62 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v70 = m.ExcPending
				if v70 != 0 {
					return int64(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v51)
					m.ExcVals[0] = uint64(v52)
					m.ExcPending = 1
				}
				return int64(0)
			}
		} else {
			{
				m.ExcTag = uint32(v51)
				m.ExcVals[0] = uint64(v52)
				m.ExcPending = 1
			}
			return int64(0)
		}
	} else {
		v24 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v24)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v24
		v28 = int64(-1)
		if v22 == v24 {
			v74 = v28
			v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))))
			if v75 == int32(1) {
				v78 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))) = uint8(v78)
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
				F_my_free(m, v80)
				mBase = m.M
				v82 = m.ExcPending
				if v82 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v88 = m.ExcPending
					if v88 != 0 {
						return int64(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v7 + int32(48)
					return v74
				}
			} else {
				m.G0 = v7 + int32(48)
				return v74
			}
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
			v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 74, 1))))
			if v33 != 0 {
				v74 = v28
				v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))))
				if v75 == int32(1) {
					v78 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))) = uint8(v78)
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
					F_my_free(m, v80)
					mBase = m.M
					v82 = m.ExcPending
					if v82 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v88 = m.ExcPending
						if v88 != 0 {
							return int64(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v7 + int32(48)
						return v74
					}
				} else {
					m.G0 = v7 + int32(48)
					return v74
				}
			} else {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
				v38 = F__ZN8Geometry9constructEP15Geometry_bufferPKcj(m, v7+int32(12), v36, v37)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					v51 = int32(m.ExcTag)
					v52 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))))
					if v55 == int32(1) {
						v58 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))) = uint8(v58)
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
						F_my_free(m, v60)
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v70 = m.ExcPending
							if v70 != 0 {
								return int64(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v51)
								m.ExcVals[0] = uint64(v52)
								m.ExcPending = 1
							}
							return int64(0)
						}
					} else {
						{
							m.ExcTag = uint32(v51)
							m.ExcVals[0] = uint64(v52)
							m.ExcPending = 1
						}
						return int64(0)
					}
				} else {
					if v38 == int32(0) {
						v74 = v28
						v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))))
						if v75 == int32(1) {
							v78 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))) = uint8(v78)
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
							F_my_free(m, v80)
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									return int64(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v7 + int32(48)
								return v74
							}
						} else {
							m.G0 = v7 + int32(48)
							return v74
						}
					} else {
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 64, 4)))
						v46 = m.T0[v45].(func(*base.Module, int32, int32) int32)(m, v38, v7+int32(8))
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							v51 = int32(m.ExcTag)
							v52 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))))
							if v55 == int32(1) {
								v58 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))) = uint8(v58)
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
								F_my_free(m, v60)
								mBase = m.M
								v62 = m.ExcPending
								if v62 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v70 = m.ExcPending
									if v70 != 0 {
										return int64(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v51)
										m.ExcVals[0] = uint64(v52)
										m.ExcPending = 1
									}
									return int64(0)
								}
							} else {
								{
									m.ExcTag = uint32(v51)
									m.ExcVals[0] = uint64(v52)
									m.ExcPending = 1
								}
								return int64(0)
							}
						} else {
							if v46 != 0 {
								v74 = v28
							} else {
								v72 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))))
								v74 = v72
							}
							v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))))
							if v75 == int32(1) {
								v78 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))) = uint8(v78)
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
								F_my_free(m, v80)
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v88 = m.ExcPending
									if v88 != 0 {
										return int64(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v7 + int32(48)
									return v74
								}
							} else {
								m.G0 = v7 + int32(48)
								return v74
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN18Item_func_issimple7val_intEv(m *base.Module, l0 int32) int64 {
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
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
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
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v113, v113__h uint64
	_, _ = v113, v113__h
	var v139, v139__h uint64
	_, _ = v139, v139__h
	var v142, v142__h uint64
	_, _ = v142, v142__h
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
	var v152 float64
	_ = v152
	var v153 float64
	_ = v153
	var v154 float64
	_ = v154
	var v155 float64
	_ = v155
	var v157 float64
	_ = v157
	var v158 float64
	_ = v158
	var v159 float64
	_ = v159
	var v161 float64
	_ = v161
	var v162 float64
	_ = v162
	var v163 float64
	_ = v163
	var v165 float64
	_ = v165
	var v167 float64
	_ = v167
	var v175 float64
	_ = v175
	var v177 float64
	_ = v177
	var v184 float64
	_ = v184
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v414 int32
	_ = v414
	var v420 int32
	_ = v420
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v470 int32
	_ = v470
	var v475 int32
	_ = v475
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var __phi503 int32
	_ = __phi503
	var v504 int32
	_ = v504
	var __phi504 int32
	_ = __phi504
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v544 int32
	_ = v544
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v554 int32
	_ = v554
	var __phi554 int32
	_ = __phi554
	var v555 int32
	_ = v555
	var __phi555 int32
	_ = __phi555
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v595 int32
	_ = v595
	var v602 int32
	_ = v602
	var v606 int32
	_ = v606
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v638 int32
	_ = v638
	var v652 int32
	_ = v652
	var v658 int32
	_ = v658
	var v661 int32
	_ = v661
	var v663 int32
	_ = v663
	var v667 int32
	_ = v667
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v676 int32
	_ = v676
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v727 int32
	_ = v727
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v734 int32
	_ = v734
	var v737 int32
	_ = v737
	var v740 int32
	_ = v740
	var v747 int32
	_ = v747
	var v748 int32
	_ = v748
	var v763 int32
	_ = v763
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
	var v790 int32
	_ = v790
	var v791 int64
	_ = v791
	var v797 int32
	_ = v797
	var v799 int32
	_ = v799
	var v801 int32
	_ = v801
	var v802 int64
	_ = v802
	var v806 int32
	_ = v806
	var v808 int32
	_ = v808
	var v811 int32
	_ = v811
	var v813 int32
	_ = v813
	var v815 int32
	_ = v815
	var v821 int32
	_ = v821
	var v823 int32
	_ = v823
	var v825 int32
	_ = v825
	var v829 int32
	_ = v829
	var v832 int64
	_ = v832
	var v841 int64
	_ = v841
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 148, 4)))
	v21 = m.T0[v20].(func(*base.Module, int32, int32) int32)(m, v16, l0+int32(152))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int64(0)
L2:
	;
	v25 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v25)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 74, 1))))
	if v29 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	m.G0 = v13 + int32(32)
	return v841
L4:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
	v57 = m.T0[v56].(func(*base.Module, int32) int32)(m, v34)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L1
	} else {
		goto L12
	}
L5:
	;
	v52 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v52)
	v841 = int64(0)
	goto L3
L6:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	v34 = F__ZN8Geometry9constructEP15Geometry_bufferPKcj(m, v13+int32(12), v32, v33)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	if v34 != 0 {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 74, 1))))
	if v38 != 0 {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 860, 4)))
	m.T0[v42].(func(*base.Module, int32, int32))(m, v13+int32(24), l0)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v45
	F_my_error(m, int32(3037), int32(0), v13)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	goto L5
L12:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 16, 4)))
	if v59 == int32(1) {
		v841 = int64(1)
		goto L3
	} else {
		goto L13
	}
L13:
	;
	v63 = v13 + int32(24)
	v64 = m.G0
	v66 = v64 - int32(256)
	m.G0 = v66
	v69 = v66 + int32(192)
	v70 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 56, 4))) = v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 40, 4))) = v70
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 20, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4))) = int32(104)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = int32(8192)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 60, 4))) = v66 + int32(248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 16, 4))) = v66 + int32(204)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 4))) = int32(78)
	goto L14
L14:
	;
	goto L16
L15:
	;
	v808 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 92, 1))))
	if v808 == int32(1) {
		goto L257
	} else {
		goto L258
	}
L16:
	;
	v89 = v66 + int32(136)
	v90 = int32(64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 20, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = int32(8192)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 16, 4))) = v66 + int32(148)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v90
	v104 = base.I32_div_u_s(int32(8184), v90)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4))) = v104
	goto L19
L17:
	;
	goto L15
L18:
	;
	v801 = int32(m.ExcTag)
	v802 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v66
	F__ZN14Gcalc_dyn_listD2Ev(m, v69)
	mBase = m.M
	v806 = m.ExcPending
	if v806 != 0 {
		goto L1
	} else {
		goto L256
	}
L19:
	;
	v106 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 48, 4))) = v106
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 44, 4))) = v66 + int32(176)
	v111 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 72, 4))) = v111
	v113, v113__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v66, int32(76), v113, v113__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 92, 2))) = uint16(v106)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 96, 4))) = v111
	base.Simd_p_v128_store(m, v66, int32(100), v113, v113__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 116, 2))) = uint16(v106)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 132, 4))) = v106
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 60, 4))) = v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 4))) = v106
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 68, 4))) = v106
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 40, 4))) = int32(16844016)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 64, 4))) = v66 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = v106
	v139, v139__h = 0xffefffffffffffff, 0xffefffffffffffff
	base.Simd_p_v128_store(m, v66, int32(16), v139, v139__h)
	v142, v142__h = 0x7fefffffffffffff, 0x7fefffffffffffff
	base.Simd_p_v128_store(m, v66, v106, v142, v142__h)
	goto L20
L20:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 40, 4)))
	v149 = m.T0[v148].(func(*base.Module, int32, int32, int32) int32)(m, v34, v66, v66+int32(36))
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L17
L22:
	;
	v790 = int32(m.ExcTag)
	v791 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v66
	F__ZN14Gcalc_functionD2Ev(m, v66+int32(72))
	mBase = m.M
	v797 = m.ExcPending
	if v797 != 0 {
		goto L18
	} else {
		goto L254
	}
L23:
	;
	v151 = int32(1)
	if v149 != 0 {
		v763 = v151
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v766 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 116, 1))))
	if v766 != int32(1) {
		goto L15
	} else {
		goto L248
	}
L25:
	;
	v152 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 8)))
	v153 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 8)))
	v154 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 8)))
	v155 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 24, 8)))
	v157 = float64(0.01)
	v158 = base.F64_abs(v152)
	v159 = base.F64_abs(v153)
	if base.F64_gt(v158, v159) != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 116, 4)))
	v194 = m.T0[v193].(func(*base.Module, int32, int32) int32)(m, v34, v66+int32(40))
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L22
	} else {
		goto L42
	}
L27:
	;
	v161 = v158
	goto L29
L28:
	;
	v161 = v159
	goto L29
L29:
	;
	v162 = base.F64_abs(v154)
	v163 = base.F64_abs(v155)
	if base.F64_gt(v162, v163) != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v165 = v162
	goto L32
L31:
	;
	v165 = v163
	goto L32
L32:
	;
	if base.F64_gt(v161, v165) != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v167 = v161
	goto L35
L34:
	;
	v167 = v165
	goto L35
L35:
	;
	if base.F64_gt(v167, float64(0.01)) != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v175 = v157
	goto L39
L37:
	;
	v184 = v157
	goto L38
L38:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 32, 8))) = base.F64_div(base.F64_div(float64(1e+18), v184), float64(10))
	goto L26
L39:
	;
	v177 = base.F64_mul(v175, float64(10))
	if base.F64_lt(v177, v167) != 0 {
		v175 = v177
		goto L39
	} else {
		goto L41
	}
L40:
	;
	v184 = v177
	goto L38
L41:
	;
	goto L40
L42:
	;
	if v194 != 0 {
		v763 = v151
		goto L24
	} else {
		goto L43
	}
L43:
	;
	v196 = int32(0)
	v208 = m.G0
	v210 = v208 - int32(768)
	m.G0 = v210
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4))) = v196
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 44, 4))) = v196
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 40, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 48, 4)))
	if v218 < int32(2) {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 36, 4))) = v694
	if v694 != 0 {
		goto L217
	} else {
		goto L218
	}
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 40, 4))) = v638
	if v638 != 0 {
		goto L198
	} else {
		goto L199
	}
L46:
	;
	v638 = v217
	goto L45
L47:
	;
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 4, 4))) = v218
	v225 = v210
	v226 = v217
	v229 = v218
	goto L49
L49:
	;
	if int32(4) <= v229 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v240 = v225
	v244 = v229
	goto L54
L52:
	;
	v270 = v225
	v274 = v229
	goto L53
L53:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 48, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 48, 4)))
	if v284 != v285 {
		v301 = v285
		v302 = v284
		goto L61
	} else {
		goto L62
	}
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240+int32(20))), 0, 4))) = int32(0)
	v259 = int32(base.Ui32(v244) >> (uint(int32(1)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240+int32(16))), 0, 4))) = v259
	v261 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240+v261)), 0, 4))) = v244 - v259
	v266 = v240 + int32(12)
	if v261 <= v259 {
		v240 = v266
		v244 = v259
		goto L54
	} else {
		goto L56
	}
L55:
	;
	v270 = v266
	v274 = v259
	goto L53
L56:
	;
	goto L55
L57:
	;
	if v274 == int32(2) {
		goto L77
	} else {
		goto L78
	}
L58:
	;
	v318 = v282
	v319 = v226
	goto L57
L59:
	;
	v318 = v226
	v319 = v282
	goto L57
L60:
	;
	if int32(0) <= v291 {
		goto L58
	} else {
		goto L75
	}
L61:
	;
	if base.Ui32(v301) < base.Ui32(v302) {
		goto L70
	} else {
		goto L71
	}
L62:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 52, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 52, 4)))
	if v287 != v288 {
		v301 = v288
		v302 = v287
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 40, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 40, 4)))
	if v290 == v291 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 44, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 44, 4)))
	if v293 == v294 {
		goto L58
	} else {
		goto L67
	}
L65:
	;
	v296 = v291
	v297 = v290
	goto L66
L66:
	;
	if base.Ui32(v297) <= base.Ui32(v296) {
		goto L60
	} else {
		goto L68
	}
L67:
	;
	v296 = v294
	v297 = v293
	goto L66
L68:
	;
	if v290 < int32(0) {
		goto L58
	} else {
		goto L69
	}
L69:
	;
	goto L59
L70:
	;
	if v284 < int32(0) {
		goto L58
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	if v285 < int32(0) {
		goto L59
	} else {
		goto L74
	}
L73:
	;
	goto L59
L74:
	;
	goto L58
L75:
	;
	goto L59
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4))) = int32(0)
	v414 = v270
	v420 = v408
	goto L117
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4))) = v318
	v403 = v318
	v408 = v319
	v410 = v283
	goto L76
L78:
	;
	goto L79
L79:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 48, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 48, 4)))
	if v326 != v327 {
		v343 = v326
		v344 = v327
		goto L84
	} else {
		goto L85
	}
L80:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 4))) = v394
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4))) = v393
	v403 = v393
	v408 = v398
	v410 = v400
	goto L76
L81:
	;
	v393 = v283
	v394 = v318
	v398 = v319
	goto L80
L82:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 48, 4)))
	if v356 != v327 {
		v372 = v356
		v373 = v327
		goto L102
	} else {
		goto L103
	}
L83:
	;
	if int32(0) <= v333 {
		goto L81
	} else {
		goto L98
	}
L84:
	;
	if base.Ui32(v344) < base.Ui32(v343) {
		goto L93
	} else {
		goto L94
	}
L85:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 52, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 52, 4)))
	if v329 != v330 {
		v343 = v329
		v344 = v330
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 40, 4)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 40, 4)))
	if v332 == v333 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 44, 4)))
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 44, 4)))
	if v335 == v336 {
		goto L81
	} else {
		goto L90
	}
L88:
	;
	v338 = v333
	v339 = v332
	goto L89
L89:
	;
	if base.Ui32(v339) <= base.Ui32(v338) {
		goto L83
	} else {
		goto L91
	}
L90:
	;
	v338 = v336
	v339 = v335
	goto L89
L91:
	;
	if v332 < int32(0) {
		goto L81
	} else {
		goto L92
	}
L92:
	;
	goto L82
L93:
	;
	if v326 < int32(0) {
		goto L81
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	if v327 < int32(0) {
		goto L82
	} else {
		goto L97
	}
L96:
	;
	goto L82
L97:
	;
	goto L81
L98:
	;
	goto L82
L99:
	;
	v393 = v318
	v394 = v283
	v398 = v319
	goto L80
L100:
	;
	v393 = v318
	v394 = v319
	v398 = v283
	goto L80
L101:
	;
	if int32(0) <= v362 {
		goto L99
	} else {
		goto L116
	}
L102:
	;
	if base.Ui32(v373) < base.Ui32(v372) {
		goto L111
	} else {
		goto L112
	}
L103:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 52, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 52, 4)))
	if v358 != v359 {
		v372 = v358
		v373 = v359
		goto L102
	} else {
		goto L104
	}
L104:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 40, 4)))
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 40, 4)))
	if v362 == v361 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 44, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 44, 4)))
	if v364 == v365 {
		goto L99
	} else {
		goto L108
	}
L106:
	;
	v367 = v361
	v368 = v362
	goto L107
L107:
	;
	if base.Ui32(v367) <= base.Ui32(v368) {
		goto L101
	} else {
		goto L109
	}
L108:
	;
	v367 = v364
	v368 = v365
	goto L107
L109:
	;
	if v361 < int32(0) {
		goto L99
	} else {
		goto L110
	}
L110:
	;
	goto L100
L111:
	;
	if v356 < int32(0) {
		goto L99
	} else {
		goto L114
	}
L112:
	;
	goto L113
L113:
	;
	if v327 < int32(0) {
		goto L100
	} else {
		goto L115
	}
L114:
	;
	goto L100
L115:
	;
	goto L99
L116:
	;
	goto L100
L117:
	;
	v427 = v414 - int32(12)
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 8, 4)))
	if v428 != int32(1) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	if v428 != 0 {
		v638 = v420
		goto L45
	} else {
		goto L122
	}
L120:
	;
	goto L121
L121:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 0, 4)))
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 48, 4)))
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 48, 4)))
	if v439 != v440 {
		v459 = v439
		v460 = v440
		goto L125
	} else {
		goto L126
	}
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 0, 4))) = v420
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 8, 4))) = int32(1)
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414-int32(8))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 4, 4))) = v436
	v225 = v414
	v226 = v410
	v229 = v436
	goto L49
L123:
	;
	v482 = base.B2i32(v480 <= int32(0))
	if v480 <= int32(0) {
		goto L140
	} else {
		goto L141
	}
L124:
	;
	if int32(0) <= v446 {
		goto L137
	} else {
		goto L138
	}
L125:
	;
	if base.Ui32(v460) < base.Ui32(v459) {
		v480 = v439>>(uint(int32(31))%32) | int32(1)
		goto L123
	} else {
		goto L133
	}
L126:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 52, 4)))
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 52, 4)))
	if v442 != v443 {
		v459 = v442
		v460 = v443
		goto L125
	} else {
		goto L127
	}
L127:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 40, 4)))
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 40, 4)))
	if v446 == v445 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 44, 4)))
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 44, 4)))
	if v449 == v450 {
		v480 = int32(0)
		goto L123
	} else {
		goto L131
	}
L129:
	;
	v452 = v445
	v453 = v446
	goto L130
L130:
	;
	if base.Ui32(v452) <= base.Ui32(v453) {
		goto L124
	} else {
		goto L132
	}
L131:
	;
	v452 = v449
	v453 = v450
	goto L130
L132:
	;
	v480 = v445>>(uint(int32(31))%32) | int32(1)
	goto L123
L133:
	;
	if int32(0) <= v440 {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v470 = int32(-1)
	goto L136
L135:
	;
	v470 = int32(1)
	goto L136
L136:
	;
	v480 = v470
	goto L123
L137:
	;
	v475 = int32(-1)
	goto L139
L138:
	;
	v475 = int32(1)
	goto L139
L139:
	;
	v480 = v475
	goto L123
L140:
	;
	v483 = v420
	goto L142
L141:
	;
	v483 = v438
	goto L142
L142:
	;
	if v480 <= int32(0) {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v484 = v438
	goto L145
L144:
	;
	v484 = v420
	goto L145
L145:
	;
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 4)))
	if v485 == int32(0) {
		v618 = v484
		v620 = v483
		goto L146
	} else {
		goto L147
	}
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 0, 4))) = v620
	v414 = v427
	v420 = v484
	goto L117
L147:
	;
	v489 = v484
	v490 = v485
	v491 = v483
	goto L148
L148:
	;
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 48, 4)))
	__phi503 = v489
	__phi504 = v490
	v503 = __phi503
	v504 = __phi504
	goto L150
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 0, 4))) = v504
	v414 = v427
	v420 = v484
	goto L117
L150:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 48, 4)))
	if v515 == v501 {
		goto L155
	} else {
		goto L156
	}
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 0, 4))) = v491
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 0, 4)))
	if v550 != 0 {
		goto L174
	} else {
		goto L175
	}
L152:
	;
	goto L151
L153:
	;
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 0, 4)))
	if v544 != 0 {
		__phi503 = v504
		__phi504 = v544
		v503 = __phi503
		v504 = __phi504
		goto L150
	} else {
		goto L173
	}
L154:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 40, 4)))
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 40, 4)))
	if v527 == v528 {
		goto L164
	} else {
		goto L165
	}
L155:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 52, 4)))
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 52, 4)))
	if v517 == v518 {
		goto L154
	} else {
		goto L158
	}
L156:
	;
	v520 = v501
	v521 = v515
	goto L157
L157:
	;
	if base.Ui32(v521) < base.Ui32(v520) {
		goto L159
	} else {
		goto L160
	}
L158:
	;
	v520 = v517
	v521 = v518
	goto L157
L159:
	;
	if int32(0) <= v501 {
		goto L153
	} else {
		goto L162
	}
L160:
	;
	goto L161
L161:
	;
	if v515 < int32(0) {
		goto L153
	} else {
		goto L163
	}
L162:
	;
	goto L152
L163:
	;
	goto L152
L164:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 44, 4)))
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 44, 4)))
	if v530 == v531 {
		goto L152
	} else {
		goto L167
	}
L165:
	;
	v533 = v527
	v534 = v528
	goto L166
L166:
	;
	if base.Ui32(v534) < base.Ui32(v533) {
		goto L168
	} else {
		goto L169
	}
L167:
	;
	v533 = v530
	v534 = v531
	goto L166
L168:
	;
	if int32(0) <= v527 {
		goto L153
	} else {
		goto L171
	}
L169:
	;
	goto L170
L170:
	;
	if int32(0) <= v528 {
		goto L152
	} else {
		goto L172
	}
L171:
	;
	goto L152
L172:
	;
	goto L153
L173:
	;
	v618 = v504
	v620 = v491
	goto L146
L174:
	;
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 48, 4)))
	__phi554 = v550
	__phi555 = v491
	v554 = __phi554
	v555 = __phi555
	goto L177
L175:
	;
	v606 = v491
	goto L176
L176:
	;
	goto L149
L177:
	;
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 48, 4)))
	if v565 != v551 {
		v581 = v551
		v582 = v565
		goto L183
	} else {
		goto L184
	}
L178:
	;
	v606 = v554
	goto L176
L179:
	;
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 0, 4)))
	if v602 != 0 {
		__phi554 = v602
		__phi555 = v554
		v554 = __phi554
		v555 = __phi555
		goto L177
	} else {
		goto L197
	}
L180:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 0, 4))) = v504
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 0, 4)))
	if v595 == int32(0) {
		v618 = v504
		v620 = v554
		goto L146
	} else {
		goto L196
	}
L181:
	;
	if v565 < int32(0) {
		goto L179
	} else {
		goto L195
	}
L182:
	;
	if int32(0) <= v571 {
		goto L180
	} else {
		goto L194
	}
L183:
	;
	if base.Ui32(v581) <= base.Ui32(v582) {
		goto L181
	} else {
		goto L192
	}
L184:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 52, 4)))
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 52, 4)))
	if v567 != v568 {
		v581 = v567
		v582 = v568
		goto L183
	} else {
		goto L185
	}
L185:
	;
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 40, 4)))
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 40, 4)))
	if v570 == v571 {
		goto L186
	} else {
		goto L187
	}
L186:
	;
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 44, 4)))
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 44, 4)))
	if v573 == v574 {
		goto L180
	} else {
		goto L189
	}
L187:
	;
	v576 = v570
	v577 = v571
	goto L188
L188:
	;
	if base.Ui32(v576) <= base.Ui32(v577) {
		goto L182
	} else {
		goto L190
	}
L189:
	;
	v576 = v573
	v577 = v574
	goto L188
L190:
	;
	if int32(0) <= v570 {
		goto L179
	} else {
		goto L191
	}
L191:
	;
	goto L180
L192:
	;
	if int32(0) <= v551 {
		goto L179
	} else {
		goto L193
	}
L193:
	;
	goto L180
L194:
	;
	goto L179
L195:
	;
	goto L180
L196:
	;
	v489 = v504
	v490 = v595
	v491 = v554
	goto L148
L197:
	;
	goto L178
L198:
	;
	v652 = v638
	goto L201
L199:
	;
	goto L200
L200:
	;
	m.G0 = v210 + int32(768)
	goto L44
L201:
	;
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 12, 4)))
	if v658 != 0 {
		goto L203
	} else {
		goto L204
	}
L202:
	;
	goto L200
L203:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 56, 4))) = int32(0)
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 12, 4)))
	if v652 == v661 {
		goto L206
	} else {
		goto L207
	}
L204:
	;
	goto L205
L205:
	;
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 16, 4)))
	if v667 != 0 {
		goto L209
	} else {
		goto L210
	}
L206:
	;
	v663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 12, 4))) = v663
	goto L208
L207:
	;
	goto L208
L208:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 16, 4))) = int32(0)
	goto L205
L209:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 56, 4))) = int32(0)
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 12, 4)))
	if v652 == v670 {
		goto L212
	} else {
		goto L213
	}
L210:
	;
	goto L211
L211:
	;
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 0, 4)))
	if v676 != 0 {
		v652 = v676
		goto L201
	} else {
		goto L215
	}
L212:
	;
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 12, 4))) = v672
	goto L214
L213:
	;
	goto L214
L214:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 16, 4))) = int32(0)
	goto L211
L215:
	;
	goto L202
L216:
	;
	goto L221
L217:
	;
	v696 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 48, 4))) = v696
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 32, 4))) = v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 28, 4))) = v696
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 44, 4))) = v66 + int32(232)
	goto L219
L218:
	;
	goto L219
L219:
	;
	goto L216
L220:
	;
	v763 = int32(0)
	goto L24
L221:
	;
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 36, 4)))
	if v714 != 0 {
		goto L223
	} else {
		goto L224
	}
L222:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = int32(1)
	goto L220
L223:
	;
	v715 = F__ZN19Gcalc_scan_iterator4stepEv(m, v69)
	mBase = m.M
	v716 = m.ExcPending
	if v716 != 0 {
		goto L22
	} else {
		goto L226
	}
L224:
	;
	goto L225
L225:
	;
	goto L222
L226:
	;
	if v715 != 0 {
		goto L227
	} else {
		goto L228
	}
L227:
	;
	v763 = int32(1)
	goto L24
L228:
	;
	goto L229
L229:
	;
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 56, 4)))
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 44, 4)))
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4)))
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 48, 4)))
	if v720 == v721 {
		goto L231
	} else {
		goto L232
	}
L230:
	;
	if v734 == int32(4) {
		goto L240
	} else {
		goto L241
	}
L231:
	;
	v723 = v718
	goto L233
L232:
	;
	v723 = v720
	goto L233
L233:
	;
	v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 40, 4)))
	if v724 == int32(0) {
		goto L234
	} else {
		goto L235
	}
L234:
	;
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 44, 4)))
	if v727&int32(83) != 0 {
		goto L221
	} else {
		goto L237
	}
L235:
	;
	goto L236
L236:
	;
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 44, 4)))
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 40, 4)))
	if v731 != 0 {
		v734 = v730
		goto L230
	} else {
		goto L238
	}
L237:
	;
	v734 = v727
	goto L230
L238:
	;
	if v730 == int32(32) {
		goto L221
	} else {
		goto L239
	}
L239:
	;
	v734 = v730
	goto L230
L240:
	;
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 40, 4)))
	if v737 == int32(0) {
		goto L221
	} else {
		goto L243
	}
L241:
	;
	goto L242
L242:
	;
	v740 = int32(0)
	if v724 == v740 {
		v763 = v740
		goto L24
	} else {
		goto L244
	}
L243:
	;
	goto L220
L244:
	;
	if v734&int32(18) == int32(0) {
		v763 = v740
		goto L24
	} else {
		goto L245
	}
L245:
	;
	v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 40, 4)))
	if v747 != 0 {
		v763 = v740
		goto L24
	} else {
		goto L246
	}
L246:
	;
	v748 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 44, 1))))
	if v748&int32(18) != 0 {
		goto L221
	} else {
		goto L247
	}
L247:
	;
	v763 = v740
	goto L24
L248:
	;
	v769 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 116, 1))) = uint8(v769)
	goto L249
L249:
	;
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 100, 4)))
	F_my_free(m, v771)
	mBase = m.M
	v773 = m.ExcPending
	if v773 != 0 {
		goto L251
	} else {
		goto L252
	}
L250:
	;
	goto L21
L251:
	;
	m.ExcPending = 0
	m.G0 = v66
	F__ZSt9terminatev(m)
	mBase = m.M
	v779 = m.ExcPending
	if v779 != 0 {
		goto L22
	} else {
		goto L253
	}
L252:
	;
	goto L250
L253:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L254:
	;
	F__ZN14Gcalc_dyn_listD2Ev(m, v89)
	mBase = m.M
	v799 = m.ExcPending
	if v799 != 0 {
		goto L18
	} else {
		goto L255
	}
L255:
	;
	{
		m.ExcTag = uint32(v790)
		m.ExcVals[0] = uint64(v791)
		m.ExcPending = 1
	}
	goto L18
L256:
	;
	{
		m.ExcTag = uint32(v801)
		m.ExcVals[0] = uint64(v802)
		m.ExcPending = 1
	}
	goto L1
L257:
	;
	v811 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 92, 1))) = uint8(v811)
	goto L260
L258:
	;
	goto L259
L259:
	;
	F__ZN14Gcalc_dyn_listD2Ev(m, v89)
	mBase = m.M
	v823 = m.ExcPending
	if v823 != 0 {
		goto L1
	} else {
		goto L265
	}
L260:
	;
	v813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 76, 4)))
	F_my_free(m, v813)
	mBase = m.M
	v815 = m.ExcPending
	if v815 != 0 {
		goto L262
	} else {
		goto L263
	}
L261:
	;
	goto L259
L262:
	;
	m.ExcPending = 0
	m.G0 = v66
	F__ZSt9terminatev(m)
	mBase = m.M
	v821 = m.ExcPending
	if v821 != 0 {
		goto L1
	} else {
		goto L264
	}
L263:
	;
	goto L261
L264:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L265:
	;
	F__ZN14Gcalc_dyn_listD2Ev(m, v69)
	mBase = m.M
	v825 = m.ExcPending
	if v825 != 0 {
		goto L1
	} else {
		goto L266
	}
L266:
	;
	m.G0 = v66 + int32(256)
	if v763 != 0 {
		goto L267
	} else {
		goto L268
	}
L267:
	;
	v829 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v829)
	v841 = int64(0)
	goto L3
L268:
	;
	goto L269
L269:
	;
	v832 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))))
	v841 = v832
	goto L3
}
func F__ZN18Item_func_make_setD2Ev(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16572364)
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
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
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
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
func F__ZN18Item_func_makedate8get_dateEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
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
	var v18 int64
	_ = v18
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
	var v27 int32
	_ = v27
	var v28 int64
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
	var v38 int32
	_ = v38
	var v42 int64
	_ = v42
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v56 int64
	_ = v56
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v114 int32
	_ = v114
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v251 int32
	_ = v251
	var v272 int32
	_ = v272
	var v274, v274__h uint64
	_, _ = v274, v274__h
	var v285 int32
	_ = v285
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 132, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32) int64)(m, v15)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		v23 = v12 + int32(8)
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 132, 4)))
		v28 = m.T0[v27].(func(*base.Module, int32) int64)(m, v25)
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return int32(0)
		} else {
			v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 74, 1))))
			v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 10, 1))))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 92, 4)))
			v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, v25)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				if v30 == int32(1) {
					v38 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 1))) = uint8(v38)
					v56 = int64(0)
					if v34 == int32(18769908) {
						v59 = base.I32_wrap_i64(v56)
						if base.Ui64(v56) < base.Ui64(int64(1901)) {
							v66 = v59 + int32(1900)
						} else {
							v66 = v59
						}
						if base.Ui64(v56) < base.Ui64(int64(70)) {
							v69 = v59 + int32(2000)
						} else {
							v69 = v66
						}
						v73 = v69
					} else {
						v73 = base.I32_wrap_i64(v56)
					}
				} else {
					v42 = int64(base.Ui64(v28) >> (uint(int64(63)) % 64))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 1))) = uint8(v42)
					if v31&int32(1) != 0 {
						v48 = int32(9999)
					} else {
						v48 = int32(0)
					}
					if v28 < int64(0) {
						v73 = v48
					} else {
						if base.Ui64(v28) < base.Ui64(int64(10000)) {
							v56 = v28
							if v34 == int32(18769908) {
								v59 = base.I32_wrap_i64(v56)
								if base.Ui64(v56) < base.Ui64(int64(1901)) {
									v66 = v59 + int32(1900)
								} else {
									v66 = v59
								}
								if base.Ui64(v56) < base.Ui64(int64(70)) {
									v69 = v59 + int32(2000)
								} else {
									v69 = v66
								}
								v73 = v69
							} else {
								v73 = base.I32_wrap_i64(v56)
							}
						} else {
							v53 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 1))) = uint8(v53)
							v73 = int32(9999)
						}
					}
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 5, 1))) = uint8(v30)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v73
				v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 5, 1))))
				if v76 != 0 {
					v285 = int32(1)
				} else {
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
					v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 74, 1))))
					if v79 != 0 {
						v285 = int32(1)
					} else {
						v80 = base.I32_wrap_i64(v18)
						if v80 <= int32(0) {
							v285 = int32(1)
						} else {
							v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 1))))
							if v83&int32(1) != 0 {
								v285 = int32(1)
							} else {
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
								if v86 <= int32(99) {
									v92 = v86 + int32(1900)
									if base.Ui32(v92) < base.Ui32(int32(1970)) {
										v95 = v86 + int32(2000)
									} else {
										v95 = v92
									}
									v96 = v95
								} else {
									v96 = v86
								}
								if v96|int32(1) == int32(0) {
									v138 = int32(0)
								} else {
									v114 = v96 - int32(1)
									v125 = base.I32_div_s(v114, int32(4))
									v128 = base.I32_div_s(v114, int32(100))
									v129 = int32(3)
									v134 = base.I32_div_s(v128*v129+v129, int32(-4))
									v138 = v125 + (v96*int32(365) + int32(32) - int32(31)) + v134
								}
								v141 = v138 + v80 - int32(1)
								v143 = l2 + int32(4)
								v156 = base.B2i32(base.Ui32(v141-int32(3652425)) < base.Ui32(int32(-3652059)))
								if v156 == int32(0) {
									v159 = int32(100)
									v162 = base.I32_div_u_s(v141*v159, int32(36525))
									v167 = v162 - int32(1)
									v168 = int32(2)
									v174 = base.I32_div_u_s(v167&int32(65535), v159)
									v175 = int32(3)
									v181 = v162*int32(-365) + v141 - int32(base.Ui32(v167)>>(uint(v168)%32)) + int32(base.Ui32(v174*v175+v175)>>(uint(v168)%32))
									v182 = F_calc_days_in_year(m, v162)
									mBase = m.M
									if base.Ui32(v182) < base.Ui32(v181) {
										v184 = v181
										v188 = v182
										v189 = v162
										for {
											v195 = v184 - v188
											v197 = v189 + int32(1)
											v198 = F_calc_days_in_year(m, v197)
											mBase = m.M
											if base.Ui32(v198) < base.Ui32(v195) {
												v184 = v195
												v188 = v198
												v189 = v197
												continue
											} else {
												break
											}
											break
										}
										v200 = v195
										v204 = v198
										v205 = v197
									} else {
										v200 = v181
										v204 = v182
										v205 = v162
									}
									v211 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v211
									v215 = int32(59)
									v217 = base.B2i32(v204 == int32(366)) & base.B2i32(base.Ui32(v215) < base.Ui32(v200))
									v219 = v200 - v211
									if v217 != 0 {
										v223 = v219
									} else {
										v223 = v200
									}
									v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18550528, 0, 1))))
									if base.Ui32(v225) < base.Ui32(v223) {
										v228 = int32(1)
										v232 = v223
										v234 = v225
										for {
											v240 = v228 + int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v240
											v244 = v232 - v234
											v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+int32(18550528))), 0, 1))))
											if base.Ui32(v245) < base.Ui32(v244) {
												v228 = v240
												v232 = v244
												v234 = v245
												continue
											} else {
												break
											}
											break
										}
										v251 = v244
									} else {
										v251 = v223
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v205
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(8))), 0, 4))) = v251 + v217&base.B2i32(v219 == v215)
								} else {
								}
								if base.Ui32(v141-int32(3652425)) < base.Ui32(int32(-3652059)) {
									v285 = int32(1)
								} else {
									v272 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = v272
									v274, v274__h = 0x0, 0x0
									base.Simd_p_v128_store(m, l2, int32(12), v274, v274__h)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))) = uint8(v272)
									v285 = v272
								}
							}
						}
					}
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v285)
				m.G0 = v12 + int32(16)
				return v285
			}
		}
	}
}
func F__ZN18Item_func_maketime18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v24 int64
	_ = v24
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4)))
	v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18522012)
	v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v13 = v11 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v13)
	v15 = int32(6)
	if base.Ui32(v15) <= base.Ui32(v6) {
		v18 = v15
	} else {
		v18 = v6
	}
	v19 = base.I64_extend_i32_u(v18)
	if v6 != 0 {
		v24 = int64(11)
	} else {
		v24 = int64(10)
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = v19<<(uint(int64(32))%64) | (v24 + v19)
	return int32(0)
}
func F__ZN18Item_func_maketime8get_dateEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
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
	var v24 int64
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
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int64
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
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v68 int64
	_ = v68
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
	var v81 int64
	_ = v81
	var v86 int64
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93, v93__h uint64
	_, _ = v93, v93__h
	var v105 int32
	_ = v105
	var v108 int64
	_ = v108
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v153, v153__h uint64
	_, _ = v153, v153__h
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v217, v217__h uint64
	_, _ = v217, v217__h
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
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
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v337, v337__h uint64
	_, _ = v337, v337__h
	var v340 int32
	_ = v340
	var v345 int32
	_ = v345
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v367 int32
	_ = v367
	var v372 int32
	_ = v372
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v408 int32
	_ = v408
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v422, v422__h uint64
	_, _ = v422, v422__h
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v439 int32
	_ = v439
	var v444 int32
	_ = v444
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v456 int32
	_ = v456
	var v464 int32
	_ = v464
	var v468 int64
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v476 int64
	_ = v476
	var v479 int32
	_ = v479
	var v484 int32
	_ = v484
	var v486 int64
	_ = v486
	var v491 int32
	_ = v491
	var v497 int64
	_ = v497
	var v500 int32
	_ = v500
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v521 int32
	_ = v521
	var v528 int32
	_ = v528
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v549 int32
	_ = v549
	var v554 int64
	_ = v554
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v573 int32
	_ = v573
	var v575 int32
	_ = v575
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v608 int32
	_ = v608
	var v628 int32
	_ = v628
	v16 = m.G0
	v18 = v16 - int32(1136)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 132, 4)))
	v24 = m.T0[v23].(func(*base.Module, int32) int64)(m, v21)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		return int32(0)
	} else {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
		v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 10, 1))))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 132, 4)))
		v34 = m.T0[v33].(func(*base.Module, int32) int64)(m, v31)
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			return int32(0)
		} else {
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
			v42 = F__ZN5VSec9C2EP3THDP4ItemPKcy(m, v18+int32(600), l1, v39, int32(8500241), int64(59))
			mBase = m.M
			v43 = m.ExcPending
			if v43 != 0 {
				return int32(0)
			} else {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
				v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 74, 1))))
				if v46 != 0 {
					v628 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v628)
					m.G0 = v18 + int32(1136)
					return v628
				} else {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
					v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 74, 1))))
					if v48 != 0 {
						v628 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v628)
						m.G0 = v18 + int32(1136)
						return v628
					} else {
						if base.Ui64(int64(59)) < base.Ui64(v34) {
							v628 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v628)
							m.G0 = v18 + int32(1136)
							return v628
						} else {
							v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 1))))
							if v51&int32(1) != 0 {
								v628 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v628)
								m.G0 = v18 + int32(1136)
								return v628
							} else {
								v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 1))))
								if v54&int32(1) != 0 {
									v628 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v628)
									m.G0 = v18 + int32(1136)
									return v628
								} else {
									v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 13, 1))))
									if v57&int32(1) == int32(0) {
										if l2 == int32(0) {
											v372 = base.I32_wrap_i64(v34)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = int32(839)
											v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
											v381 = v18 + int32(592)
											v386 = int32(1)
											v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
											if base.Ui32(int32(59)) < base.Ui32(v388) {
												v428 = v386
												v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4))) = v431 | v428
											} else {
												v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
												if base.Ui32(int32(59)) < base.Ui32(v392) {
													v428 = v386
													v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4))) = v431 | v428
												} else {
													if v379 == int32(39) {
														v398 = int32(6)
													} else {
														v398 = v379
													}
													v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
													v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
													v403 = v399 + v400*int32(24)
													if base.Ui32(int32(839)) <= base.Ui32(v403) {
														v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398<<(uint(int32(2))%32))), 16019728, 4)))
														v420 = v408
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v420
														v422, v422__h = 0x34600000000, 0x3b0000003b
														base.Simd_p_v128_store(m, l2, int32(8), v422, v422__h)
														v428 = int32(2)
														v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4))) = v431 | v428
													} else {
														if v392 != int32(59) {
														} else {
															if v388 != int32(59) {
															} else {
																if v403 != int32(838) {
																} else {
																	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398<<(uint(int32(2))%32))), 16019728, 4)))
																	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
																	if base.Ui32(v418) <= base.Ui32(v417) {
																	} else {
																		v420 = v417
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v420
																		v422, v422__h = 0x34600000000, 0x3b0000003b
																		base.Simd_p_v128_store(m, l2, int32(8), v422, v422__h)
																		v428 = int32(2)
																		v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4))) = v431 | v428
																	}
																}
															}
														}
													}
												}
											}
											v439 = v18 + int32(560)
											if v30&int32(1) != 0 {
												v444 = int32(10)
											} else {
												v444 = int32(-10)
											}
											v449 = m.G0
											v451 = v449 - int32(80)
											if int64(0) <= v24 {
												if v24 != int64(0) {
													v468 = v24
													v469 = v439
													v470 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 64, 1))) = uint8(v470)
													v473 = v451 - int32(-64)
													if base.Ui64(int64(2147483648)) <= base.Ui64(v468) {
														v476 = v468
														v479 = v473
														for {
															v484 = v479 - int32(1)
															v486 = base.I64_div_u_s(v476, int64(10))
															v491 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v476+v486*int64(4294967286)))), 9692512, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 1))) = uint8(v491)
															if base.Ui64(int64(21474836479)) < base.Ui64(v476) {
																v476 = v486
																v479 = v484
																continue
															} else {
																break
															}
															break
														}
														if base.Ui64(v476) < base.Ui64(int64(10)) {
															v528 = v484
														} else {
															v497 = v486
															v500 = v484
															v507 = base.I32_wrap_i64(v497)
															v508 = v500
															for {
																v513 = v508 - int32(1)
																v515 = base.I32_div_u_s(v507, int32(10))
																v521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v515*int32(246)+v507)&int32(255))), 9692512, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 1))) = uint8(v521)
																if base.Ui32(int32(9)) < base.Ui32(v507) {
																	v507 = v515
																	v508 = v513
																	continue
																} else {
																	break
																}
																break
															}
															v528 = v513
														}
													} else {
														v497 = v468
														v500 = v473
														v507 = base.I32_wrap_i64(v497)
														v508 = v500
														for {
															v513 = v508 - int32(1)
															v515 = base.I32_div_u_s(v507, int32(10))
															v521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v515*int32(246)+v507)&int32(255))), 9692512, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 1))) = uint8(v521)
															if base.Ui32(int32(9)) < base.Ui32(v507) {
																v507 = v515
																v508 = v513
																continue
															} else {
																break
															}
															break
														}
														v528 = v513
													}
													v536 = v469 - int32(1)
													v537 = v528
													for {
														v541 = int32(1)
														v542 = v536 + v541
														v543 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 0, 1))) = uint8(v543)
														if v543 != 0 {
															v536 = v542
															v537 = v537 + v541
															continue
														} else {
															break
														}
														break
													}
													v549 = v542
												} else {
													v464 = int32(48)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 2))) = uint16(v464)
													v549 = v18 + int32(561)
												}
											} else {
												if int32(0) <= v444 {
													if v24 != int64(0) {
														v468 = v24
														v469 = v439
														v470 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 64, 1))) = uint8(v470)
														v473 = v451 - int32(-64)
														if base.Ui64(int64(2147483648)) <= base.Ui64(v468) {
															v476 = v468
															v479 = v473
															for {
																v484 = v479 - int32(1)
																v486 = base.I64_div_u_s(v476, int64(10))
																v491 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v476+v486*int64(4294967286)))), 9692512, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 1))) = uint8(v491)
																if base.Ui64(int64(21474836479)) < base.Ui64(v476) {
																	v476 = v486
																	v479 = v484
																	continue
																} else {
																	break
																}
																break
															}
															if base.Ui64(v476) < base.Ui64(int64(10)) {
																v528 = v484
															} else {
																v497 = v486
																v500 = v484
																v507 = base.I32_wrap_i64(v497)
																v508 = v500
																for {
																	v513 = v508 - int32(1)
																	v515 = base.I32_div_u_s(v507, int32(10))
																	v521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v515*int32(246)+v507)&int32(255))), 9692512, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 1))) = uint8(v521)
																	if base.Ui32(int32(9)) < base.Ui32(v507) {
																		v507 = v515
																		v508 = v513
																		continue
																	} else {
																		break
																	}
																	break
																}
																v528 = v513
															}
														} else {
															v497 = v468
															v500 = v473
															v507 = base.I32_wrap_i64(v497)
															v508 = v500
															for {
																v513 = v508 - int32(1)
																v515 = base.I32_div_u_s(v507, int32(10))
																v521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v515*int32(246)+v507)&int32(255))), 9692512, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 1))) = uint8(v521)
																if base.Ui32(int32(9)) < base.Ui32(v507) {
																	v507 = v515
																	v508 = v513
																	continue
																} else {
																	break
																}
																break
															}
															v528 = v513
														}
														v536 = v469 - int32(1)
														v537 = v528
														for {
															v541 = int32(1)
															v542 = v536 + v541
															v543 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 0, 1))) = uint8(v543)
															if v543 != 0 {
																v536 = v542
																v537 = v537 + v541
																continue
															} else {
																break
															}
															break
														}
														v549 = v542
													} else {
														v464 = int32(48)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 2))) = uint16(v464)
														v549 = v18 + int32(561)
													}
												} else {
													v456 = int32(45)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 1))) = uint8(v456)
													v468 = int64(0) - v24
													v469 = v18 + int32(561)
													v470 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 64, 1))) = uint8(v470)
													v473 = v451 - int32(-64)
													if base.Ui64(int64(2147483648)) <= base.Ui64(v468) {
														v476 = v468
														v479 = v473
														for {
															v484 = v479 - int32(1)
															v486 = base.I64_div_u_s(v476, int64(10))
															v491 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v476+v486*int64(4294967286)))), 9692512, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 1))) = uint8(v491)
															if base.Ui64(int64(21474836479)) < base.Ui64(v476) {
																v476 = v486
																v479 = v484
																continue
															} else {
																break
															}
															break
														}
														if base.Ui64(v476) < base.Ui64(int64(10)) {
															v528 = v484
														} else {
															v497 = v486
															v500 = v484
															v507 = base.I32_wrap_i64(v497)
															v508 = v500
															for {
																v513 = v508 - int32(1)
																v515 = base.I32_div_u_s(v507, int32(10))
																v521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v515*int32(246)+v507)&int32(255))), 9692512, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 1))) = uint8(v521)
																if base.Ui32(int32(9)) < base.Ui32(v507) {
																	v507 = v515
																	v508 = v513
																	continue
																} else {
																	break
																}
																break
															}
															v528 = v513
														}
													} else {
														v497 = v468
														v500 = v473
														v507 = base.I32_wrap_i64(v497)
														v508 = v500
														for {
															v513 = v508 - int32(1)
															v515 = base.I32_div_u_s(v507, int32(10))
															v521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v515*int32(246)+v507)&int32(255))), 9692512, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 1))) = uint8(v521)
															if base.Ui32(int32(9)) < base.Ui32(v507) {
																v507 = v515
																v508 = v513
																continue
															} else {
																break
															}
															break
														}
														v528 = v513
													}
													v536 = v469 - int32(1)
													v537 = v528
													for {
														v541 = int32(1)
														v542 = v536 + v541
														v543 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 0, 1))) = uint8(v543)
														if v543 != 0 {
															v536 = v542
															v537 = v537 + v541
															continue
														} else {
															break
														}
														break
													}
													v549 = v542
												}
											}
											v554 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 8)))
											*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = uint32(v554)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v372
											v563 = F_snprintf(m, v549, v18-v549+int32(588), int32(8428816), v18+int32(16))
											mBase = m.M
											v564 = m.ExcPending
											if v564 != 0 {
												return int32(0)
											} else {
												v566 = v18 + int32(36)
												v568 = int32(512)
												base.MemoryFill(m, v566, int32(0), v568)
												v570 = int32(18521900)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 556, 4))) = v570
												v573 = v18 + int32(560)
												v575 = v563 + (v549 - v573)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 552, 4))) = v575
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = int32(16060348)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 4))) = v573
												v586 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v566, v568, v573, v575, v570)
												mBase = m.M
												v587 = m.ExcPending
												if v587 != 0 {
													return int32(0)
												} else {
													v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522116, 0, 4)))
													v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 40, 4)))
													v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
													v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 0, 4)))
													v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 1168, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(8635969)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v566
													v601 = m.T0[v590].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18522012), v18+int32(624), int32(512), v593, v18)
													mBase = m.M
													v602 = m.ExcPending
													if v602 != 0 {
														return int32(0)
													} else {
														F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l1, int32(1), int32(1292), v18+int32(624))
														mBase = m.M
														v608 = m.ExcPending
														if v608 != 0 {
															return int32(0)
														} else {
															v628 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v628)
															m.G0 = v18 + int32(1136)
															return v628
														}
													}
												}
											}
										} else {
											v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8)))
											v72 = base.B2i32(v68&int64(17179869184) == int64(0))
											if v68&int64(17179869184) == int64(0) {
												v73 = int32(32)
											} else {
												v73 = int32(64)
											}
											v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
											v75 = int32(1)
											v79 = (v30 ^ v75) & base.B2i32(v24 < int64(0))
											v81 = v24 >> (uint(int64(63)) % 64)
											if v30&v75 != 0 {
												v86 = v24
											} else {
												v86 = v24 ^ v81 - v81
											}
											v87 = base.I32_wrap_i64(v34)
											v89 = v18 + int32(596)
											v90 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = v90
											v93, v93__h = 0x0, 0x0
											base.Simd_p_v128_store(m, l2, int32(16), v93, v93__h)
											base.Simd_p_v128_store(m, l2, v90, v93, v93__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(2)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v87
											if base.Ui64(int64(838)) < base.Ui64(v86) {
												v105 = int32(839)
											} else {
												v105 = base.I32_wrap_i64(v86)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v105
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))) = uint8(v79)
											v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 8)))
											*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = uint32(v108)
											v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v110
											v113 = int32(0)
											v117 = int32(1)
											v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
											if base.Ui32(int32(59)) < base.Ui32(v119) {
												v159 = v117
												v161 = v117
												v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = v162 | v159
												v167 = v161
											} else {
												v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
												if base.Ui32(int32(59)) < base.Ui32(v123) {
													v159 = v117
													v161 = int32(1)
													v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = v162 | v159
													v167 = v161
												} else {
													v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
													v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
													v134 = v130 + v131*int32(24)
													if base.Ui32(int32(839)) <= base.Ui32(v134) {
														v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 24, 16019728, 4)))
														v151 = v139
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v151
														v153, v153__h = 0x34600000000, 0x3b0000003b
														base.Simd_p_v128_store(m, l2, int32(8), v153, v153__h)
														v159 = int32(2)
														v161 = int32(0)
														v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = v162 | v159
														v167 = v161
													} else {
														if v123 != int32(59) {
															v167 = v113
														} else {
															if v119 != int32(59) {
																v167 = v113
															} else {
																if v134 != int32(838) {
																	v167 = v113
																} else {
																	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 24, 16019728, 4)))
																	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
																	if base.Ui32(v149) <= base.Ui32(v148) {
																		v167 = v113
																	} else {
																		v151 = v148
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v151
																		v153, v153__h = 0x34600000000, 0x3b0000003b
																		base.Simd_p_v128_store(m, l2, int32(8), v153, v153__h)
																		v159 = int32(2)
																		v161 = int32(0)
																		v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = v162 | v159
																		v167 = v161
																	}
																}
															}
														}
													}
												}
											}
											if v167 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(-2)
											} else {
											}
											if v72 == int32(0) {
												v175 = v18 + int32(596)
												v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4)))
												if base.Ui32(v176) < base.Ui32(int32(500)) {
												} else {
													v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
													v183 = base.I32_div_u_s(v176+int32(500), int32(1000))
													v184 = v179 + v183
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v184
													if base.Ui32(v184) < base.Ui32(int32(1000000)) {
													} else {
														v189 = base.I32_rem_u_s(v184, int32(1000000))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v189
														v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
														if base.Ui32(v191) <= base.Ui32(int32(58)) {
															v197 = v191 + int32(1)
														} else {
															v197 = int32(0)
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = v197
														if base.Ui32(v191) < base.Ui32(int32(59)) {
														} else {
															v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
															if base.Ui32(v201) <= base.Ui32(int32(58)) {
																v207 = v201 + int32(1)
															} else {
																v207 = int32(0)
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v207
															if base.Ui32(v201) < base.Ui32(int32(59)) {
															} else {
																v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
																v213 = v211 + int32(1)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v213
																if base.Ui32(v213) < base.Ui32(int32(839)) {
																} else {
																	v217, v217__h = 0x3b00000346, 0xf423f0000003b
																	base.Simd_p_v128_store(m, l2, int32(12), v217, v217__h)
																	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = v220 | int32(2)
																}
															}
														}
													}
												}
												v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
												v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 0, 18550368, 4)))
												v231 = base.I32_rem_s(v225, v230)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v225 - v231
												if v231 != v225 {
												} else {
													v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))))
													if v235 == int32(0) {
													} else {
														v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
														if v238 != 0 {
														} else {
															v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
															if v239 != 0 {
															} else {
																v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
																if v240 != 0 {
																} else {
																	v241 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))) = uint8(v241)
																}
															}
														}
													}
												}
											} else {
											}
											v244 = v18 + int32(596)
											if v73 != int32(64) {
												if v73 != int32(32) {
													if v73 != 0 {
													} else {
														v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
														if v249 != int32(2) {
														} else {
															v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
															v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v74)<<(uint(int32(3))%32))), 18550368, 4)))
															v258 = base.I32_rem_s(v252, v257)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v252 - v258
															if v258 != v252 {
															} else {
																v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))))
																if v262 == int32(0) {
																} else {
																	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
																	if v265 != 0 {
																	} else {
																		v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
																		if v266 != 0 {
																		} else {
																			v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
																			if v267 != 0 {
																			} else {
																				v268 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))) = uint8(v268)
																			}
																		}
																	}
																}
															}
														}
													}
												} else {
													v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
													if v270 != int32(2) {
													} else {
														v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
														v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v74)<<(uint(int32(3))%32))), 18550368, 4)))
														v279 = base.I32_rem_s(v273, v278)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v273 - v279
														if v279 != v273 {
														} else {
															v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))))
															if v283 == int32(0) {
															} else {
																v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
																if v286 != 0 {
																} else {
																	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
																	if v287 != 0 {
																	} else {
																		v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
																		if v288 != 0 {
																		} else {
																			v289 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))) = uint8(v289)
																		}
																	}
																}
															}
														}
													}
												}
											} else {
												v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
												if v291 != int32(2) {
												} else {
													if v74 == int32(6) {
													} else {
														v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
														v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74<<(uint(int32(2))%32))), 16951952, 4)))
														v303 = base.I32_div_u_s(v299+int32(500), int32(1000))
														v304 = v296 + v303
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v304
														if base.Ui32(v304) < base.Ui32(int32(1000000)) {
														} else {
															v309 = base.I32_rem_u_s(v304, int32(1000000))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v309
															v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
															if base.Ui32(v311) <= base.Ui32(int32(58)) {
																v317 = v311 + int32(1)
															} else {
																v317 = int32(0)
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = v317
															if base.Ui32(v311) < base.Ui32(int32(59)) {
															} else {
																v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
																if base.Ui32(v321) <= base.Ui32(int32(58)) {
																	v327 = v321 + int32(1)
																} else {
																	v327 = int32(0)
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v327
																if base.Ui32(v321) < base.Ui32(int32(59)) {
																} else {
																	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
																	v333 = v331 + int32(1)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v333
																	if base.Ui32(v333) < base.Ui32(int32(839)) {
																	} else {
																		v337, v337__h = 0x3b00000346, 0xf423f0000003b
																		base.Simd_p_v128_store(m, l2, int32(12), v337, v337__h)
																		v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4))) = v340 | int32(2)
																	}
																}
															}
														}
													}
													v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
													v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v74)<<(uint(int32(3))%32))), 18550368, 4)))
													v351 = base.I32_rem_s(v345, v350)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v345 - v351
													if v351 != v345 {
													} else {
														v355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))))
														if v355 == int32(0) {
														} else {
															v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
															if v358 != 0 {
															} else {
																v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
																if v359 != 0 {
																} else {
																	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
																	if v360 != 0 {
																	} else {
																		v361 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))) = uint8(v361)
																	}
																}
															}
														}
													}
												}
											}
											v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 596, 4)))
											if v367 == int32(0) {
												v628 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v628)
												m.G0 = v18 + int32(1136)
												return v628
											} else {
												v372 = v87
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = int32(839)
												v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
												v381 = v18 + int32(592)
												v386 = int32(1)
												v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
												if base.Ui32(int32(59)) < base.Ui32(v388) {
													v428 = v386
													v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4))) = v431 | v428
												} else {
													v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
													if base.Ui32(int32(59)) < base.Ui32(v392) {
														v428 = v386
														v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4))) = v431 | v428
													} else {
														if v379 == int32(39) {
															v398 = int32(6)
														} else {
															v398 = v379
														}
														v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
														v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
														v403 = v399 + v400*int32(24)
														if base.Ui32(int32(839)) <= base.Ui32(v403) {
															v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398<<(uint(int32(2))%32))), 16019728, 4)))
															v420 = v408
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v420
															v422, v422__h = 0x34600000000, 0x3b0000003b
															base.Simd_p_v128_store(m, l2, int32(8), v422, v422__h)
															v428 = int32(2)
															v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4))) = v431 | v428
														} else {
															if v392 != int32(59) {
															} else {
																if v388 != int32(59) {
																} else {
																	if v403 != int32(838) {
																	} else {
																		v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398<<(uint(int32(2))%32))), 16019728, 4)))
																		v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
																		if base.Ui32(v418) <= base.Ui32(v417) {
																		} else {
																			v420 = v417
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v420
																			v422, v422__h = 0x34600000000, 0x3b0000003b
																			base.Simd_p_v128_store(m, l2, int32(8), v422, v422__h)
																			v428 = int32(2)
																			v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4))) = v431 | v428
																		}
																	}
																}
															}
														}
													}
												}
												v439 = v18 + int32(560)
												if v30&int32(1) != 0 {
													v444 = int32(10)
												} else {
													v444 = int32(-10)
												}
												v449 = m.G0
												v451 = v449 - int32(80)
												if int64(0) <= v24 {
													if v24 != int64(0) {
														v468 = v24
														v469 = v439
														v470 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 64, 1))) = uint8(v470)
														v473 = v451 - int32(-64)
														if base.Ui64(int64(2147483648)) <= base.Ui64(v468) {
															v476 = v468
															v479 = v473
															for {
																v484 = v479 - int32(1)
																v486 = base.I64_div_u_s(v476, int64(10))
																v491 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v476+v486*int64(4294967286)))), 9692512, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 1))) = uint8(v491)
																if base.Ui64(int64(21474836479)) < base.Ui64(v476) {
																	v476 = v486
																	v479 = v484
																	continue
																} else {
																	break
																}
																break
															}
															if base.Ui64(v476) < base.Ui64(int64(10)) {
																v528 = v484
															} else {
																v497 = v486
																v500 = v484
																v507 = base.I32_wrap_i64(v497)
																v508 = v500
																for {
																	v513 = v508 - int32(1)
																	v515 = base.I32_div_u_s(v507, int32(10))
																	v521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v515*int32(246)+v507)&int32(255))), 9692512, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 1))) = uint8(v521)
																	if base.Ui32(int32(9)) < base.Ui32(v507) {
																		v507 = v515
																		v508 = v513
																		continue
																	} else {
																		break
																	}
																	break
																}
																v528 = v513
															}
														} else {
															v497 = v468
															v500 = v473
															v507 = base.I32_wrap_i64(v497)
															v508 = v500
															for {
																v513 = v508 - int32(1)
																v515 = base.I32_div_u_s(v507, int32(10))
																v521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v515*int32(246)+v507)&int32(255))), 9692512, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 1))) = uint8(v521)
																if base.Ui32(int32(9)) < base.Ui32(v507) {
																	v507 = v515
																	v508 = v513
																	continue
																} else {
																	break
																}
																break
															}
															v528 = v513
														}
														v536 = v469 - int32(1)
														v537 = v528
														for {
															v541 = int32(1)
															v542 = v536 + v541
															v543 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 0, 1))) = uint8(v543)
															if v543 != 0 {
																v536 = v542
																v537 = v537 + v541
																continue
															} else {
																break
															}
															break
														}
														v549 = v542
													} else {
														v464 = int32(48)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 2))) = uint16(v464)
														v549 = v18 + int32(561)
													}
												} else {
													if int32(0) <= v444 {
														if v24 != int64(0) {
															v468 = v24
															v469 = v439
															v470 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 64, 1))) = uint8(v470)
															v473 = v451 - int32(-64)
															if base.Ui64(int64(2147483648)) <= base.Ui64(v468) {
																v476 = v468
																v479 = v473
																for {
																	v484 = v479 - int32(1)
																	v486 = base.I64_div_u_s(v476, int64(10))
																	v491 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v476+v486*int64(4294967286)))), 9692512, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 1))) = uint8(v491)
																	if base.Ui64(int64(21474836479)) < base.Ui64(v476) {
																		v476 = v486
																		v479 = v484
																		continue
																	} else {
																		break
																	}
																	break
																}
																if base.Ui64(v476) < base.Ui64(int64(10)) {
																	v528 = v484
																} else {
																	v497 = v486
																	v500 = v484
																	v507 = base.I32_wrap_i64(v497)
																	v508 = v500
																	for {
																		v513 = v508 - int32(1)
																		v515 = base.I32_div_u_s(v507, int32(10))
																		v521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v515*int32(246)+v507)&int32(255))), 9692512, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 1))) = uint8(v521)
																		if base.Ui32(int32(9)) < base.Ui32(v507) {
																			v507 = v515
																			v508 = v513
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v528 = v513
																}
															} else {
																v497 = v468
																v500 = v473
																v507 = base.I32_wrap_i64(v497)
																v508 = v500
																for {
																	v513 = v508 - int32(1)
																	v515 = base.I32_div_u_s(v507, int32(10))
																	v521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v515*int32(246)+v507)&int32(255))), 9692512, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 1))) = uint8(v521)
																	if base.Ui32(int32(9)) < base.Ui32(v507) {
																		v507 = v515
																		v508 = v513
																		continue
																	} else {
																		break
																	}
																	break
																}
																v528 = v513
															}
															v536 = v469 - int32(1)
															v537 = v528
															for {
																v541 = int32(1)
																v542 = v536 + v541
																v543 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 0, 1))) = uint8(v543)
																if v543 != 0 {
																	v536 = v542
																	v537 = v537 + v541
																	continue
																} else {
																	break
																}
																break
															}
															v549 = v542
														} else {
															v464 = int32(48)
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 2))) = uint16(v464)
															v549 = v18 + int32(561)
														}
													} else {
														v456 = int32(45)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 1))) = uint8(v456)
														v468 = int64(0) - v24
														v469 = v18 + int32(561)
														v470 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 64, 1))) = uint8(v470)
														v473 = v451 - int32(-64)
														if base.Ui64(int64(2147483648)) <= base.Ui64(v468) {
															v476 = v468
															v479 = v473
															for {
																v484 = v479 - int32(1)
																v486 = base.I64_div_u_s(v476, int64(10))
																v491 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v476+v486*int64(4294967286)))), 9692512, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 1))) = uint8(v491)
																if base.Ui64(int64(21474836479)) < base.Ui64(v476) {
																	v476 = v486
																	v479 = v484
																	continue
																} else {
																	break
																}
																break
															}
															if base.Ui64(v476) < base.Ui64(int64(10)) {
																v528 = v484
															} else {
																v497 = v486
																v500 = v484
																v507 = base.I32_wrap_i64(v497)
																v508 = v500
																for {
																	v513 = v508 - int32(1)
																	v515 = base.I32_div_u_s(v507, int32(10))
																	v521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v515*int32(246)+v507)&int32(255))), 9692512, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 1))) = uint8(v521)
																	if base.Ui32(int32(9)) < base.Ui32(v507) {
																		v507 = v515
																		v508 = v513
																		continue
																	} else {
																		break
																	}
																	break
																}
																v528 = v513
															}
														} else {
															v497 = v468
															v500 = v473
															v507 = base.I32_wrap_i64(v497)
															v508 = v500
															for {
																v513 = v508 - int32(1)
																v515 = base.I32_div_u_s(v507, int32(10))
																v521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v515*int32(246)+v507)&int32(255))), 9692512, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 1))) = uint8(v521)
																if base.Ui32(int32(9)) < base.Ui32(v507) {
																	v507 = v515
																	v508 = v513
																	continue
																} else {
																	break
																}
																break
															}
															v528 = v513
														}
														v536 = v469 - int32(1)
														v537 = v528
														for {
															v541 = int32(1)
															v542 = v536 + v541
															v543 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 0, 1))) = uint8(v543)
															if v543 != 0 {
																v536 = v542
																v537 = v537 + v541
																continue
															} else {
																break
															}
															break
														}
														v549 = v542
													}
												}
												v554 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 8)))
												*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = uint32(v554)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v372
												v563 = F_snprintf(m, v549, v18-v549+int32(588), int32(8428816), v18+int32(16))
												mBase = m.M
												v564 = m.ExcPending
												if v564 != 0 {
													return int32(0)
												} else {
													v566 = v18 + int32(36)
													v568 = int32(512)
													base.MemoryFill(m, v566, int32(0), v568)
													v570 = int32(18521900)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 556, 4))) = v570
													v573 = v18 + int32(560)
													v575 = v563 + (v549 - v573)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 552, 4))) = v575
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = int32(16060348)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 4))) = v573
													v586 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v566, v568, v573, v575, v570)
													mBase = m.M
													v587 = m.ExcPending
													if v587 != 0 {
														return int32(0)
													} else {
														v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522116, 0, 4)))
														v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 40, 4)))
														v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
														v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 0, 4)))
														v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 1168, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(8635969)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v566
														v601 = m.T0[v590].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18522012), v18+int32(624), int32(512), v593, v18)
														mBase = m.M
														v602 = m.ExcPending
														if v602 != 0 {
															return int32(0)
														} else {
															F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l1, int32(1), int32(1292), v18+int32(624))
															mBase = m.M
															v608 = m.ExcPending
															if v608 != 0 {
																return int32(0)
															} else {
																v628 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v628)
																m.G0 = v18 + int32(1136)
																return v628
															}
														}
													}
												}
											}
										}
									} else {
										v628 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v628)
										m.G0 = v18 + int32(1136)
										return v628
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
func F__ZN18Item_func_unsigned7val_intEv(m *base.Module, l0 int32) int64 {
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
	var v8 int64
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
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 140, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) int64)(m, v5)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int64(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v14)
		return v8
	}
}
func F__ZN18Item_func_validate7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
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
	var v61 float64
	_ = v61
	var v75 int32
	_ = v75
	var v76 float64
	_ = v76
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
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
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v123, v123__h uint64
	_, _ = v123, v123__h
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int64
	_ = v141
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	v7 = m.G0
	v9 = v7 - int32(96)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 148, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32, int32) int32)(m, v12, l0+int32(128))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		v21 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v21)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v21
		v25 = int32(0)
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
		v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 74, 1))))
		if v28 != 0 {
			v189 = v25
			m.G0 = v9 + int32(96)
			return v189
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
			v33 = F__ZN8Geometry9constructEP15Geometry_bufferPKcj(m, v9+int32(84), v31, v32)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return int32(0)
			} else {
				if v33 == int32(0) {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 860, 4)))
					m.T0[v40].(func(*base.Module, int32, int32))(m, v9+int32(56), l0)
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return int32(0)
					} else {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v43
						F_my_error(m, int32(3037), int32(0), v9)
						mBase = m.M
						v48 = m.ExcPending
						if v48 != 0 {
							return int32(0)
						} else {
							v189 = v25
							m.G0 = v9 + int32(96)
							return v189
						}
					}
				} else {
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
					v51 = m.T0[v50].(func(*base.Module, int32) int32)(m, v33)
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						return int32(0)
					} else {
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 4)))
						if v53 == int32(1) {
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
							if base.Ui32(v56) < base.Ui32(v57+int32(16)) {
								v189 = v25
								m.G0 = v9 + int32(96)
								return v189
							} else {
								v61 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8)))
								if base.F64_gt(v61, float64(180))|base.F64_le(v61, float64(-180)) != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = int32(8623423)
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = v61
									F_my_error(m, int32(4214), int32(0), v9+int32(16))
									mBase = m.M
									v75 = m.ExcPending
									if v75 != 0 {
										return int32(0)
									} else {
										v189 = v25
										m.G0 = v9 + int32(96)
										return v189
									}
								} else {
									v76 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 8)))
									if base.F64_gt(base.F64_abs(v76), float64(90)) != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = int32(8623423)
										*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 8))) = v76
										F_my_error(m, int32(4213), int32(0), v9+int32(32))
										mBase = m.M
										v88 = m.ExcPending
										if v88 != 0 {
											return int32(0)
										} else {
											v189 = v25
											m.G0 = v9 + int32(96)
											return v189
										}
									} else {
										v89 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v89)
										v189 = v17
										m.G0 = v9 + int32(96)
										return v189
									}
								}
							}
						} else {
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 68, 4)))
							v95 = m.T0[v94].(func(*base.Module, int32, int32) int32)(m, v33, v9+int32(80))
							mBase = m.M
							v96 = m.ExcPending
							if v96 != 0 {
								return int32(0)
							} else {
								if v95 != 0 {
									v189 = v25
									m.G0 = v9 + int32(96)
									return v189
								} else {
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4)))
									if v97 == int32(0) {
										v189 = v25
										m.G0 = v9 + int32(96)
										return v189
									} else {
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
										v102 = m.T0[v101].(func(*base.Module, int32) int32)(m, v33)
										mBase = m.M
										v103 = m.ExcPending
										if v103 != 0 {
											return int32(0)
										} else {
											v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 16, 4)))
											if v104 == int32(3) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 4))) = int32(18521900)
												v123, v123__h = 0x0, 0x0
												base.Simd_p_v128_store(m, v9, int32(60), v123, v123__h)
												v126 = int32(0)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 2))) = uint16(v126)
												v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
												v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 124, 4)))
												v132 = m.T0[v131].(func(*base.Module, int32, int32) int32)(m, v33, v9+int32(56))
												mBase = m.M
												v133 = m.ExcPending
												if v133 != 0 {
													v140 = int32(m.ExcTag)
													v141 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v9
													v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))))
													if v144 == int32(1) {
														v147 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v147)
														v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4)))
														F_my_free(m, v149)
														mBase = m.M
														v151 = m.ExcPending
														if v151 != 0 {
															m.ExcPending = 0
															m.G0 = v9
															F__ZSt9terminatev(m)
															mBase = m.M
															v157 = m.ExcPending
															if v157 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															{
																m.ExcTag = uint32(v140)
																m.ExcVals[0] = uint64(v141)
																m.ExcPending = 1
															}
															return int32(0)
														}
													} else {
														{
															m.ExcTag = uint32(v140)
															m.ExcVals[0] = uint64(v141)
															m.ExcPending = 1
														}
														return int32(0)
													}
												} else {
													if v132 != 0 {
														v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))))
														if v159 == int32(1) {
															v162 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v162)
															v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4)))
															F_my_free(m, v164)
															mBase = m.M
															v166 = m.ExcPending
															if v166 != 0 {
																m.ExcPending = 0
																m.G0 = v9
																F__ZSt9terminatev(m)
																mBase = m.M
																v172 = m.ExcPending
																if v172 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																v189 = v25
																m.G0 = v9 + int32(96)
																return v189
															}
														} else {
															v189 = v25
															m.G0 = v9 + int32(96)
															return v189
														}
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = int32(4)
														v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4)))
														v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 64, 4)))
														v138 = F__ZN6String6appendEPKcm(m, v17, v136, v137)
														mBase = m.M
														v139 = m.ExcPending
														if v139 != 0 {
															v140 = int32(m.ExcTag)
															v141 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v9
															v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))))
															if v144 == int32(1) {
																v147 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v147)
																v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4)))
																F_my_free(m, v149)
																mBase = m.M
																v151 = m.ExcPending
																if v151 != 0 {
																	m.ExcPending = 0
																	m.G0 = v9
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v157 = m.ExcPending
																	if v157 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	{
																		m.ExcTag = uint32(v140)
																		m.ExcVals[0] = uint64(v141)
																		m.ExcPending = 1
																	}
																	return int32(0)
																}
															} else {
																{
																	m.ExcTag = uint32(v140)
																	m.ExcVals[0] = uint64(v141)
																	m.ExcPending = 1
																}
																return int32(0)
															}
														} else {
															v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))))
															if v173 != int32(1) {
																v187 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v187)
																v189 = v17
																m.G0 = v9 + int32(96)
																return v189
															} else {
																v176 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v176)
																v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4)))
																F_my_free(m, v178)
																mBase = m.M
																v180 = m.ExcPending
																if v180 != 0 {
																	m.ExcPending = 0
																	m.G0 = v9
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v186 = m.ExcPending
																	if v186 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	v187 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v187)
																	v189 = v17
																	m.G0 = v9 + int32(96)
																	return v189
																}
															}
														}
													}
												}
											} else {
												v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
												v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 8, 4)))
												v109 = m.T0[v108].(func(*base.Module, int32) int32)(m, v33)
												mBase = m.M
												v110 = m.ExcPending
												if v110 != 0 {
													return int32(0)
												} else {
													v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 16, 4)))
													if v111 == int32(6) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 4))) = int32(18521900)
														v123, v123__h = 0x0, 0x0
														base.Simd_p_v128_store(m, v9, int32(60), v123, v123__h)
														v126 = int32(0)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 2))) = uint16(v126)
														v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
														v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 124, 4)))
														v132 = m.T0[v131].(func(*base.Module, int32, int32) int32)(m, v33, v9+int32(56))
														mBase = m.M
														v133 = m.ExcPending
														if v133 != 0 {
															v140 = int32(m.ExcTag)
															v141 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v9
															v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))))
															if v144 == int32(1) {
																v147 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v147)
																v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4)))
																F_my_free(m, v149)
																mBase = m.M
																v151 = m.ExcPending
																if v151 != 0 {
																	m.ExcPending = 0
																	m.G0 = v9
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v157 = m.ExcPending
																	if v157 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	{
																		m.ExcTag = uint32(v140)
																		m.ExcVals[0] = uint64(v141)
																		m.ExcPending = 1
																	}
																	return int32(0)
																}
															} else {
																{
																	m.ExcTag = uint32(v140)
																	m.ExcVals[0] = uint64(v141)
																	m.ExcPending = 1
																}
																return int32(0)
															}
														} else {
															if v132 != 0 {
																v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))))
																if v159 == int32(1) {
																	v162 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v162)
																	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4)))
																	F_my_free(m, v164)
																	mBase = m.M
																	v166 = m.ExcPending
																	if v166 != 0 {
																		m.ExcPending = 0
																		m.G0 = v9
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v172 = m.ExcPending
																		if v172 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		v189 = v25
																		m.G0 = v9 + int32(96)
																		return v189
																	}
																} else {
																	v189 = v25
																	m.G0 = v9 + int32(96)
																	return v189
																}
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = int32(4)
																v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4)))
																v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 64, 4)))
																v138 = F__ZN6String6appendEPKcm(m, v17, v136, v137)
																mBase = m.M
																v139 = m.ExcPending
																if v139 != 0 {
																	v140 = int32(m.ExcTag)
																	v141 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v9
																	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))))
																	if v144 == int32(1) {
																		v147 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v147)
																		v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4)))
																		F_my_free(m, v149)
																		mBase = m.M
																		v151 = m.ExcPending
																		if v151 != 0 {
																			m.ExcPending = 0
																			m.G0 = v9
																			F__ZSt9terminatev(m)
																			mBase = m.M
																			v157 = m.ExcPending
																			if v157 != 0 {
																				return int32(0)
																			} else {
																				base.Wasm_trap_unreachable()
																				for {
																				}
																			}
																		} else {
																			{
																				m.ExcTag = uint32(v140)
																				m.ExcVals[0] = uint64(v141)
																				m.ExcPending = 1
																			}
																			return int32(0)
																		}
																	} else {
																		{
																			m.ExcTag = uint32(v140)
																			m.ExcVals[0] = uint64(v141)
																			m.ExcPending = 1
																		}
																		return int32(0)
																	}
																} else {
																	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))))
																	if v173 != int32(1) {
																		v187 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v187)
																		v189 = v17
																		m.G0 = v9 + int32(96)
																		return v189
																	} else {
																		v176 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v176)
																		v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4)))
																		F_my_free(m, v178)
																		mBase = m.M
																		v180 = m.ExcPending
																		if v180 != 0 {
																			m.ExcPending = 0
																			m.G0 = v9
																			F__ZSt9terminatev(m)
																			mBase = m.M
																			v186 = m.ExcPending
																			if v186 != 0 {
																				return int32(0)
																			} else {
																				base.Wasm_trap_unreachable()
																				for {
																				}
																			}
																		} else {
																			v187 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v187)
																			v189 = v17
																			m.G0 = v9 + int32(96)
																			return v189
																		}
																	}
																}
															}
														}
													} else {
														v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
														v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 8, 4)))
														v116 = m.T0[v115].(func(*base.Module, int32) int32)(m, v33)
														mBase = m.M
														v117 = m.ExcPending
														if v117 != 0 {
															return int32(0)
														} else {
															v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
															if v118 != int32(7) {
																v187 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v187)
																v189 = v17
																m.G0 = v9 + int32(96)
																return v189
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 4))) = int32(18521900)
																v123, v123__h = 0x0, 0x0
																base.Simd_p_v128_store(m, v9, int32(60), v123, v123__h)
																v126 = int32(0)
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 2))) = uint16(v126)
																v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
																v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 124, 4)))
																v132 = m.T0[v131].(func(*base.Module, int32, int32) int32)(m, v33, v9+int32(56))
																mBase = m.M
																v133 = m.ExcPending
																if v133 != 0 {
																	v140 = int32(m.ExcTag)
																	v141 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v9
																	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))))
																	if v144 == int32(1) {
																		v147 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v147)
																		v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4)))
																		F_my_free(m, v149)
																		mBase = m.M
																		v151 = m.ExcPending
																		if v151 != 0 {
																			m.ExcPending = 0
																			m.G0 = v9
																			F__ZSt9terminatev(m)
																			mBase = m.M
																			v157 = m.ExcPending
																			if v157 != 0 {
																				return int32(0)
																			} else {
																				base.Wasm_trap_unreachable()
																				for {
																				}
																			}
																		} else {
																			{
																				m.ExcTag = uint32(v140)
																				m.ExcVals[0] = uint64(v141)
																				m.ExcPending = 1
																			}
																			return int32(0)
																		}
																	} else {
																		{
																			m.ExcTag = uint32(v140)
																			m.ExcVals[0] = uint64(v141)
																			m.ExcPending = 1
																		}
																		return int32(0)
																	}
																} else {
																	if v132 != 0 {
																		v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))))
																		if v159 == int32(1) {
																			v162 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v162)
																			v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4)))
																			F_my_free(m, v164)
																			mBase = m.M
																			v166 = m.ExcPending
																			if v166 != 0 {
																				m.ExcPending = 0
																				m.G0 = v9
																				F__ZSt9terminatev(m)
																				mBase = m.M
																				v172 = m.ExcPending
																				if v172 != 0 {
																					return int32(0)
																				} else {
																					base.Wasm_trap_unreachable()
																					for {
																					}
																				}
																			} else {
																				v189 = v25
																				m.G0 = v9 + int32(96)
																				return v189
																			}
																		} else {
																			v189 = v25
																			m.G0 = v9 + int32(96)
																			return v189
																		}
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = int32(4)
																		v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4)))
																		v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 64, 4)))
																		v138 = F__ZN6String6appendEPKcm(m, v17, v136, v137)
																		mBase = m.M
																		v139 = m.ExcPending
																		if v139 != 0 {
																			v140 = int32(m.ExcTag)
																			v141 = int64(m.ExcVals[0])
																			m.ExcPending = 0
																			m.G0 = v9
																			v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))))
																			if v144 == int32(1) {
																				v147 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v147)
																				v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4)))
																				F_my_free(m, v149)
																				mBase = m.M
																				v151 = m.ExcPending
																				if v151 != 0 {
																					m.ExcPending = 0
																					m.G0 = v9
																					F__ZSt9terminatev(m)
																					mBase = m.M
																					v157 = m.ExcPending
																					if v157 != 0 {
																						return int32(0)
																					} else {
																						base.Wasm_trap_unreachable()
																						for {
																						}
																					}
																				} else {
																					{
																						m.ExcTag = uint32(v140)
																						m.ExcVals[0] = uint64(v141)
																						m.ExcPending = 1
																					}
																					return int32(0)
																				}
																			} else {
																				{
																					m.ExcTag = uint32(v140)
																					m.ExcVals[0] = uint64(v141)
																					m.ExcPending = 1
																				}
																				return int32(0)
																			}
																		} else {
																			v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))))
																			if v173 != int32(1) {
																				v187 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v187)
																				v189 = v17
																				m.G0 = v9 + int32(96)
																				return v189
																			} else {
																				v176 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v176)
																				v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4)))
																				F_my_free(m, v178)
																				mBase = m.M
																				v180 = m.ExcPending
																				if v180 != 0 {
																					m.ExcPending = 0
																					m.G0 = v9
																					F__ZSt9terminatev(m)
																					mBase = m.M
																					v186 = m.ExcPending
																					if v186 != 0 {
																						return int32(0)
																					} else {
																						base.Wasm_trap_unreachable()
																						for {
																						}
																					}
																				} else {
																					v187 = int32(0)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v187)
																					v189 = v17
																					m.G0 = v9 + int32(96)
																					return v189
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
func F__ZN18Item_func_validateD0Ev(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16466140)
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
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
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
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
func F__ZN18Item_iterator_list4nextEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v3
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v5
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	return v8
}
func F__ZN18Item_real_typecast5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
		v20 = F__ZN6String6appendEPKcm(m, l1, int32(8897171), int32(5))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 296, 4)))
			m.T0[v25].(func(*base.Module, int32, int32, int32))(m, v23, l1, l2)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return
			} else {
				v30 = F__ZN6String6appendEPKcm(m, l1, int32(8919266), int32(4))
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return
				} else {
					v32 = F__ZN6String6appendEPKcm(m, l1, v17, v16)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return
					} else {
						v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
						if v34 != int32(39) {
							v37 = int32(40)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))) = uint8(v37)
							v40 = F__ZN6String6appendEPKcm(m, l1, v10, int32(1))
							mBase = m.M
							v41 = m.ExcPending
							if v41 != 0 {
								return
							} else {
								v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v46 = m.G0
								v48 = v46 - int32(80)
								if v42&int32(10) < int32(0) {
									v52 = int32(45)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))) = uint8(v52)
									v58 = int32(0) - v42
									v59 = v8 + int32(-63)
								} else {
									v58 = v42
									v59 = v10
								}
								v60 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 64, 1))) = uint8(v60)
								v62 = int32(10)
								v63 = base.I32_div_u_s(v58, v62)
								v68 = v63*int32(246) + v58 + int32(48)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 63, 1))) = uint8(v68)
								v71 = v48 + int32(63)
								if base.Ui32(v62) <= base.Ui32(v58) {
									v76 = v63
									v77 = v71
									for {
										v80 = v77 - int32(1)
										v82 = base.I32_div_u_s(v76, int32(10))
										v87 = v82*int32(246) + v76 + int32(48)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))) = uint8(v87)
										if base.Ui32(int32(9)) < base.Ui32(v76) {
											v76 = v82
											v77 = v80
											continue
										} else {
											break
										}
										break
									}
									v94 = v80
								} else {
									v94 = v71
								}
								v100 = v59 - int32(1)
								v101 = v94
								for {
									v103 = int32(1)
									v104 = v100 + v103
									v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 1))) = uint8(v105)
									if v105 != 0 {
										v100 = v104
										v101 = v101 + v103
										continue
									} else {
										break
									}
									break
								}
								v110 = F__ZN6String6appendEPKcm(m, l1, v10, v104-v10)
								mBase = m.M
								v111 = m.ExcPending
								if v111 != 0 {
									return
								} else {
									v112 = int32(44)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 63, 1))) = uint8(v112)
									v117 = F__ZN6String6appendEPKcm(m, l1, v8+int32(-1), int32(1))
									mBase = m.M
									v118 = m.ExcPending
									if v118 != 0 {
										return
									} else {
										v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
										v123 = m.G0
										v125 = v123 - int32(80)
										if v119&int32(10) < int32(0) {
											v129 = int32(45)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))) = uint8(v129)
											v135 = int32(0) - v119
											v136 = v8 + int32(-63)
										} else {
											v135 = v119
											v136 = v10
										}
										v137 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 64, 1))) = uint8(v137)
										v139 = int32(10)
										v140 = base.I32_div_u_s(v135, v139)
										v145 = v140*int32(246) + v135 + int32(48)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 63, 1))) = uint8(v145)
										v148 = v125 + int32(63)
										if base.Ui32(v139) <= base.Ui32(v135) {
											v153 = v140
											v154 = v148
											for {
												v157 = v154 - int32(1)
												v159 = base.I32_div_u_s(v153, int32(10))
												v164 = v159*int32(246) + v153 + int32(48)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))) = uint8(v164)
												if base.Ui32(int32(9)) < base.Ui32(v153) {
													v153 = v159
													v154 = v157
													continue
												} else {
													break
												}
												break
											}
											v171 = v157
										} else {
											v171 = v148
										}
										v177 = v136 - int32(1)
										v178 = v171
										for {
											v180 = int32(1)
											v181 = v177 + v180
											v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))) = uint8(v182)
											if v182 != 0 {
												v177 = v181
												v178 = v178 + v180
												continue
											} else {
												break
											}
											break
										}
										v187 = F__ZN6String6appendEPKcm(m, l1, v10, v181-v10)
										mBase = m.M
										v188 = m.ExcPending
										if v188 != 0 {
											return
										} else {
											v189 = int32(41)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 63, 1))) = uint8(v189)
											v194 = F__ZN6String6appendEPKcm(m, l1, v8+int32(-1), int32(1))
											mBase = m.M
											v195 = m.ExcPending
											if v195 != 0 {
												return
											} else {
												v196 = int32(41)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 63, 1))) = uint8(v196)
												v201 = F__ZN6String6appendEPKcm(m, l1, v8+int32(-1), int32(1))
												mBase = m.M
												v202 = m.ExcPending
												if v202 != 0 {
													return
												} else {
													m.G0 = v10 - int32(-64)
													return
												}
											}
										}
									}
								}
							}
						} else {
							v196 = int32(41)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 63, 1))) = uint8(v196)
							v201 = F__ZN6String6appendEPKcm(m, l1, v8+int32(-1), int32(1))
							mBase = m.M
							v202 = m.ExcPending
							if v202 != 0 {
								return
							} else {
								m.G0 = v10 - int32(-64)
								return
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN18Item_sum_cume_dist3addEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	v2 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8))) = v2 + int64(1)
	return int32(0)
}
func F__ZN18Item_sum_cume_dist8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v6 int32
	_ = v6
	var v10 int64
	_ = v10
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
	v6 = base.B2i32(v4 == int64(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v6)
	if v4 == int64(0) {
		return float64(0)
	} else {
		v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
		return base.F64_div(base.F64_convert_i64_u(v10), base.F64_convert_i64_u(v4))
	}
}
func F__ZN18Item_time_typecast18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v14 int32
	_ = v14
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 92, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, v4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 724, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32, int32) int32)(m, v7, l0)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			return v13
		}
	}
}
func F__ZN18Item_trigger_field13save_in_fieldEP5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v6 == int32(1) {
		v9 = F__Z34set_field_to_null_with_conversionsP5Fieldb(m, l1, l2)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			return v9
		}
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
		if v15 != 0 {
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 102, 1))))
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
			v21 = v16 & v17
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
			v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 506, 1))))
			v21 = v20
		}
		if v21&int32(255) != 0 {
			v24 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v24)
			v26 = F__Z34set_field_to_null_with_conversionsP5Fieldb(m, l1, l2)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				return v26
			}
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			if v29 != 0 {
				v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
				v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 102, 1))))
				v34 = v30 & (v31 ^ int32(-1))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))) = uint8(v34)
			} else {
			}
			v36 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v36)
			if l1 != v14 {
				v40 = F__Z10field_convP5FieldS0_(m, l1, v14)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return int32(0)
				} else {
					v42 = v40
					return v42
				}
			} else {
				v42 = v36
				return v42
			}
		}
	}
}
func F__ZN18Item_trigger_field7cleanupEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v6 int64
	_ = v6
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	v2 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v2)
	v4 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v4)
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 8))) = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v8 != 0 {
		v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v9
	} else {
	}
	v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v13 = v11 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v13)
	return
}
func F__ZN18Item_trigger_field7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v3 int64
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
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v23 int32
	_ = v23
	var v26 int64
	_ = v26
	v3 = int64(0)
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v4 != 0 {
		v26 = v3
		return v26
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4)))
		if v6 != 0 {
			v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 102, 1))))
			v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))))
			v12 = v7 & v8
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4)))
			v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 506, 1))))
			v12 = v11
		}
		v14 = v12 & int32(255)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v14 != int32(0)))
		if v14 != 0 {
			v26 = v3
			return v26
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 116, 4)))
			v20 = m.T0[v19].(func(*base.Module, int32) int64)(m, v5)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int64(0)
			} else {
				v26 = v20
				return v26
			}
		}
	}
}
func F__ZN18Item_trigger_field9set_valueEP3THDP11sp_rcontextPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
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
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int64
	_ = v54
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 1))))
	if v5&int32(4) != 0 {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
		v20 = F__ZN3THD31sp_fix_func_item_for_assignmentEPK5FieldPP4Item(m, l1, v19, l3)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			if v20 == int32(0) {
				return int32(1)
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
				v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 99, 1))))
				if v27&int32(24) != 0 {
					return int32(0)
				} else {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
					v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 504, 1))))
					v34 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 504, 1))) = uint8(v34)
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 64, 4)))
					v40 = m.T0[v39].(func(*base.Module, int32, int32, int32) int32)(m, v20, v36, int32(0))
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return int32(0)
					} else {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 504, 1))) = uint8(v33)
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4)))
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 352, 4)))
						v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 100, 2))))
						v53 = v47 + int32(base.Ui32(v48)>>(uint(int32(3))%32))&int32(8184)
						v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 8))) = v54 | int64(1)<<(uint(base.I64_extend_i32_u(v48))%64)
						return int32(base.Ui32(v40) >> (uint(int32(31)) % 32))
					}
				}
			}
		}
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
		v11 = m.T0[v10].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, int32(0))
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			if v11 == int32(0) {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
				v20 = F__ZN3THD31sp_fix_func_item_for_assignmentEPK5FieldPP4Item(m, l1, v19, l3)
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return int32(0)
				} else {
					if v20 == int32(0) {
						return int32(1)
					} else {
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
						v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 99, 1))))
						if v27&int32(24) != 0 {
							return int32(0)
						} else {
							v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
							v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 504, 1))))
							v34 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 504, 1))) = uint8(v34)
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 64, 4)))
							v40 = m.T0[v39].(func(*base.Module, int32, int32, int32) int32)(m, v20, v36, int32(0))
							mBase = m.M
							v41 = m.ExcPending
							if v41 != 0 {
								return int32(0)
							} else {
								v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
								v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 504, 1))) = uint8(v33)
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4)))
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 352, 4)))
								v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 100, 2))))
								v53 = v47 + int32(base.Ui32(v48)>>(uint(int32(3))%32))&int32(8184)
								v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 8))) = v54 | int64(1)<<(uint(base.I64_extend_i32_u(v48))%64)
								return int32(base.Ui32(v40) >> (uint(int32(31)) % 32))
							}
						}
					}
				}
			} else {
				return int32(1)
			}
		}
	}
}

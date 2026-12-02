package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK24Type_handler_assoc_array15prepare_for_setEP10Item_field(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v3 = int32(0)
	if l1 == v3 {
		v31 = v3
		return v31
	} else {
		v9 = F___dynamic_cast(m, l1, int32(16277932), int32(16884552), int32(-2))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			if v9 == int32(0) {
				v31 = v3
				return v31
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v16
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v19
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
				v24 = m.T0[v23].(func(*base.Module, int32) int32)(m, v21)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					v29 = F___dynamic_cast(m, v21, int32(16884552), int32(16277932), int32(-2))
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						return int32(0)
					} else {
						v31 = v29
						return v31
					}
				}
			}
		}
	}
}
func F__ZNK24Type_handler_assoc_array8get_itemEP3THDPK10Item_fieldRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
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
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	v5 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(560)
	m.G0 = v9
	if l2 == v5 {
		v67 = v5
		m.G0 = v9 + int32(560)
		return v67
	} else {
		v17 = F___dynamic_cast(m, l2, int32(16277932), int32(16886632), int32(0))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			if v17 == int32(0) {
				v67 = v5
				m.G0 = v9 + int32(560)
				return v67
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 152, 4)))
				if v23 == int32(0) {
					v67 = v5
					m.G0 = v9 + int32(560)
					return v67
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
					if v26 != int32(16883924) {
						v67 = v5
						m.G0 = v9 + int32(560)
						return v67
					} else {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 488, 4)))
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 116, 4)))
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 444, 4)))
						v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, v31)
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							return int32(0)
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 548, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 536, 4))) = v34
							v39 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 556, 2))) = uint16(v39)
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 544, 4))) = v41
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 540, 4))) = v43
							v47 = F__ZNK17Field_assoc_array14element_by_keyEP3THDP6String(m, v23, v9, v9+int32(536))
							mBase = m.M
							v48 = m.ExcPending
							if v48 != 0 {
								return int32(0)
							} else {
								if v47 != 0 {
									v67 = v47
									m.G0 = v9 + int32(560)
									return v67
								} else {
									v50 = v9 + int32(12)
									v52 = int32(512)
									base.MemoryFill(m, v50, int32(0), v52)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 532, 4))) = v34
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 528, 4))) = v41
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 524, 4))) = v43
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(16058220)
									v60 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v50, v52, v43, v41, v34)
									mBase = m.M
									v61 = m.ExcPending
									if v61 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v50
										F_my_error(m, int32(4228), int32(0), v9)
										mBase = m.M
										v66 = m.ExcPending
										if v66 != 0 {
											return int32(0)
										} else {
											v67 = v47
											m.G0 = v9 + int32(560)
											return v67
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
func F__ZNK24Type_handler_date_common25Item_func_min_max_val_intEP17Item_func_min_max(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v31 int64
	_ = v31
	v4 = m.G0
	v6 = v4 - int32(48)
	m.G0 = v6
	v10 = m.G1
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(372))), 0, 4)))
	v14 = F__ZN4DateC2EP3THDP4Item(m, v6+int32(12), v13, l1)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int64(0)
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4)))
		if v18 == int32(0) {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			v31 = base.I64_extend_i32_u(v21 + (v22*int32(100) + v25*int32(10000)))
		} else {
			v31 = int64(0)
		}
		m.G0 = v6 + int32(48)
		return v31
	}
}
func F__ZNK24Type_handler_date_common32Column_definition_fix_attributesEP17Column_definition(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(10)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18767816)
	return int32(0)
}
func F__ZNK24Type_handler_real_result30make_const_item_for_comparisonEP3THDP4ItemPKS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 float64
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) float64)(m, l2)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))))
		if v16 == int32(1) {
			v20 = F_alloc_root(m, v15, int32(84))
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				m.ExcPending = 0
				m.G0 = v8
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
				if v20 == int32(0) {
					return int32(0)
				} else {
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4)))
					v68 = F__ZN4ItemC2EP3THD(m, v20, l1)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 80, 4))) = int32(16278920)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4))) = int32(16278044)
					v73 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 74, 1))) = uint8(v73)
					if v67 != 0 {
						v76 = v67
					} else {
						v76 = int32(8760815)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 52, 4))) = v76
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4))) = int32(0)
					v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 68, 2))))
					v82 = v80 | int32(1)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 68, 2))) = uint16(v82)
					v84 = F_strlen(m, v76)
					mBase = m.M
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 8))) = int64(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 4))) = int32(18519724)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 56, 4))) = v84
					return v68
				}
			}
		} else {
			v29 = F_alloc_root(m, v15, int32(96))
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v29 == int32(0) {
					return int32(0)
				} else {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 1))))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4)))
					v44 = F__ZN4ItemC2EP3THD(m, v29, l1)
					mBase = m.M
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 8))) = int64(957777707015)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4))) = int32(18519836)
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 88, 8))) = v11
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 80, 4))) = int32(16269372)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = int32(16268496)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 84, 4))) = v43
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 52, 4))) = v43
					if v43 != 0 {
						v56 = F_strlen(m, v43)
						mBase = m.M
						v58 = v56
					} else {
						v58 = int32(0)
					}
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 2))) = uint16(v42)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 56, 4))) = v58
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4))) = v41
					return v44
				}
			}
		}
	}
}
func F__ZNK24Type_handler_real_result32Item_func_mod_fix_length_and_decEP13Item_func_mod(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	v3 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))) = uint16(v3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))) = uint8(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v3
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	if v17 != 0 {
		v18 = v16
		v21 = v3
		v22 = v3
		v24 = v17
		for {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
			v29 = v21 & int32(65535)
			if base.Ui32(int32(30)) < base.Ui32(v29) {
				v36 = v27
				v37 = v21
			} else {
				v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 2))))
				if base.Ui32(v32) <= base.Ui32(v29) {
					v36 = v27
					v37 = v21
				} else {
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))) = uint16(v32)
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
					v36 = v35
					v37 = v32
				}
			}
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
			if base.Ui32(v22) < base.Ui32(v39) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v39
				v42 = v39
			} else {
				v42 = v22
			}
			v46 = v24 - int32(1)
			if v46 != 0 {
				v18 = v18 + int32(4)
				v21 = v37
				v22 = v42
				v24 = v46
				continue
			} else {
				break
			}
			break
		}
		v49 = v37 & int32(65535)
		if base.Ui32(int32(31)) <= base.Ui32(v49) {
			v54 = int32(23)
		} else {
			v54 = v49 + int32(17)
		}
		v65 = v54
	} else {
		v65 = int32(17)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v65
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 10, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))) = uint8(v68)
	return int32(0)
}
func F__ZNK24Type_handler_real_result36Item_func_hybrid_field_type_val_realEP27Item_func_hybrid_field_type(m *base.Module, l0 int32, l1 int32) float64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 float64
	_ = v5
	var v8 int32
	_ = v8
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 884, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) float64)(m, l1)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return float64(0)
	} else {
		return v5
	}
}
func F__ZNK24Type_handler_real_result36Item_func_int_val_fix_length_and_decEP17Item_func_int_val(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = int32(18767672)
	v5 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
	v6 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))) = uint16(v6)
	if base.Ui32(v5) < base.Ui32(int32(31)) {
		v12 = int32(17)
	} else {
		v12 = int32(23)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v12
	return int32(0)
}
func F__ZNK24Type_handler_time_common22Item_decimal_precisionEPK4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v3 = int32(6)
	v4 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
	if base.Ui32(v3) <= base.Ui32(v4) {
		v7 = v3
	} else {
		v7 = v4
	}
	return v7 + int32(7)
}
func F__ZNK24Type_handler_time_common25Item_func_min_max_val_strEP17Item_func_min_maxP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v17 int32
	_ = v17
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
	var v37 int64
	_ = v37
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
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
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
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
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int64
	_ = v116
	var v121 int64
	_ = v121
	var v122 int64
	_ = v122
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	v12 = m.G1
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(372))), 0, 4)))
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1880, 8)))
	v17 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4))) = v17
	if v16&int64(17179869184) == int64(0) {
		v28 = int32(33554468)
	} else {
		v28 = int32(33554500)
	}
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 332, 4)))
	v31 = m.T0[v30].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v15, v8+int32(-48), v28)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		return int32(0)
	} else {
		if v31 != 0 {
			v134 = v17
			m.G0 = v10 - int32(-64)
			return v134
		} else {
			v37 = base.I64_extend_i32_u(v28) | int64(4294967296)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v37
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 8))) = v37
			F__ZN4Time31valid_MYSQL_TIME_to_valid_valueEP3THDPiNS_7OptionsE(m, v8+int32(-48), v15, v8+int32(-12), v8+int32(-56))
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				return int32(0)
			} else {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4)))
				if v48 != int32(2) {
					v134 = v17
					m.G0 = v10 - int32(-64)
					return v134
				} else {
					v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18519836)
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
					if base.Ui32(v54) <= base.Ui32(int32(29)) {
						v60 = F__ZN13Binary_string10real_allocEm(m, l2+int32(4), int32(30))
						mBase = m.M
						v61 = m.ExcPending
						if v61 != 0 {
							return int32(0)
						} else {
							if v60 != 0 {
							} else {
								v63 = v8 + int32(-48)
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
								v65 = int32(0)
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
								if v67 != 0 {
									v72 = v65
								} else {
									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
									if v68 != 0 {
										v72 = v65
									} else {
										v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 4)))
										v72 = v69 * int32(24)
									}
								}
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 12, 4)))
								v74 = v73 + v72
								v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 28, 1))))
								if v75 != 0 {
									v76 = int32(45)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))) = uint8(v76)
									v80 = v64 + int32(1)
								} else {
									v80 = v64
								}
								if base.Ui32(int32(100)) <= base.Ui32(v74) {
									v85 = F_longlong10_to_str(m, base.I64_extend_i32_u(v74), v80, int32(10))
									mBase = m.M
									v92 = v85
								} else {
									v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74<<(uint(int32(1))%32))), 16017632, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 2))) = uint16(v88)
									v92 = v80 + int32(2)
								}
								v93 = int32(58)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))) = uint8(v93)
								if v51 == int32(39) {
									v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 24, 4)))
									if v99 != 0 {
										v100 = int32(6)
									} else {
										v100 = int32(0)
									}
									v101 = v100
								} else {
									v101 = v51
								}
								v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 1))))
								v103 = int32(58)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 3, 1))) = uint8(v103)
								v105 = int32(1)
								v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102<<(uint(v105)%32))), 16017632, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 1, 2))) = uint16(v107)
								v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 20, 1))))
								v112 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109<<(uint(v105)%32))), 16017632, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 2))) = uint16(v112)
								if v101 != 0 {
									v114 = int32(46)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 6, 1))) = uint8(v114)
									v116 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 24, 4))))
									v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v101)<<(uint(int32(3))%32))), 18548192, 8)))
									v122 = base.I64_div_s(v116, v121)
									v126 = F_fmt_usec(m, base.I32_wrap_i64(v122), v92+int32(7), v101)
									mBase = m.M
									v129 = v126
								} else {
									v129 = v92 + int32(6)
								}
								v130 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v130)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v129 - v64
							}
							v134 = l2
							m.G0 = v10 - int32(-64)
							return v134
						}
					} else {
						v63 = v8 + int32(-48)
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						v65 = int32(0)
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
						if v67 != 0 {
							v72 = v65
						} else {
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
							if v68 != 0 {
								v72 = v65
							} else {
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 4)))
								v72 = v69 * int32(24)
							}
						}
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 12, 4)))
						v74 = v73 + v72
						v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 28, 1))))
						if v75 != 0 {
							v76 = int32(45)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))) = uint8(v76)
							v80 = v64 + int32(1)
						} else {
							v80 = v64
						}
						if base.Ui32(int32(100)) <= base.Ui32(v74) {
							v85 = F_longlong10_to_str(m, base.I64_extend_i32_u(v74), v80, int32(10))
							mBase = m.M
							v92 = v85
						} else {
							v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74<<(uint(int32(1))%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 2))) = uint16(v88)
							v92 = v80 + int32(2)
						}
						v93 = int32(58)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))) = uint8(v93)
						if v51 == int32(39) {
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 24, 4)))
							if v99 != 0 {
								v100 = int32(6)
							} else {
								v100 = int32(0)
							}
							v101 = v100
						} else {
							v101 = v51
						}
						v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 1))))
						v103 = int32(58)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 3, 1))) = uint8(v103)
						v105 = int32(1)
						v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102<<(uint(v105)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 1, 2))) = uint16(v107)
						v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 20, 1))))
						v112 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109<<(uint(v105)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 2))) = uint16(v112)
						if v101 != 0 {
							v114 = int32(46)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 6, 1))) = uint8(v114)
							v116 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 24, 4))))
							v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v101)<<(uint(int32(3))%32))), 18548192, 8)))
							v122 = base.I64_div_s(v116, v121)
							v126 = F_fmt_usec(m, base.I32_wrap_i64(v122), v92+int32(7), v101)
							mBase = m.M
							v129 = v126
						} else {
							v129 = v92 + int32(6)
						}
						v130 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v130)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v129 - v64
						v134 = l2
						m.G0 = v10 - int32(-64)
						return v134
					}
				}
			}
		}
	}
}
func F__ZNK24Type_handler_time_common25Item_param_set_param_funcEP10Item_paramPPhm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v127, v127__h uint64
	_, _ = v127, v127__h
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v166 int32
	_ = v166
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	v5 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(48)
	m.G0 = v12
	v14 = m.G1
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(372))), 0, 4)))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 572, 1))))
	if v18 == int32(0) {
		if base.Ui32(int32(36)) <= base.Ui32(l3) {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			base.Simd_p_fx205(m, v23, v12)
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v32
		} else {
			v35 = v12 + int32(8)
			v37, v37__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v35, int32(16), v37, v37__h)
			base.Simd_p_v128_store(m, v35, int32(0), v37, v37__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 4))) = int32(2)
		}
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = int64(0)
		v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
		v53 = v50 + v45*int32(24)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v53
		if base.Ui32(int32(839)) <= base.Ui32(v53) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = int32(59)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 8))) = int64(253403071302)
		} else {
		}
		F__ZN10Item_param8set_timeEP13st_mysql_time25enum_mysql_timestamp_typej(m, l1, v12+int32(8), int32(2), int32(23))
		mBase = m.M
		v66 = m.ExcPending
		if v66 != 0 {
			return
		} else {
			m.G0 = v12 + int32(48)
			return
		}
	} else {
		v67 = m.G1
		v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(372))), 0, 4)))
		v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 572, 1))))
		if v71 != int32(1) {
			v115 = l3
			if base.Ui32(int32(8)) <= base.Ui32(v115) {
				v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 1))) = uint8(base.B2i32(v135 != int32(0)))
				v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 5, 1))))
				v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 1, 4)))
				v143 = v139 + v140*int32(24)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v143
				v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 6, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v145
				v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 7, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v147
				if base.Ui32(int32(12)) <= base.Ui32(v115) {
					v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 8, 4)))
					v153 = v151
				} else {
					v153 = int32(0)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v153
				if base.Ui32(int32(839)) <= base.Ui32(v143) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = int32(59)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 8))) = int64(253403071302)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = int64(0)
				v166 = v115
			} else {
				v121 = v115
				v125 = v12 + int32(8)
				v127, v127__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v125, int32(16), v127, v127__h)
				base.Simd_p_v128_store(m, v125, int32(0), v127, v127__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 32, 4))) = int32(2)
				v166 = v121
			}
		} else {
			if l3 == int32(0) {
				v121 = v5
				v125 = v12 + int32(8)
				v127, v127__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v125, int32(16), v127, v127__h)
				base.Simd_p_v128_store(m, v125, int32(0), v127, v127__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 32, 4))) = int32(2)
				v166 = v121
			} else {
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
				if base.Ui32(v77) <= base.Ui32(int32(250)) {
					v81 = v76 + int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v81
					v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
					v110 = v81
					v111 = v83
					if base.Ui32(l3+v76) < base.Ui32(v111+v110) {
						v121 = v5
						v125 = v12 + int32(8)
						v127, v127__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v125, int32(16), v127, v127__h)
						base.Simd_p_v128_store(m, v125, int32(0), v127, v127__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 32, 4))) = int32(2)
						v166 = v121
					} else {
						v115 = v111
						if base.Ui32(int32(8)) <= base.Ui32(v115) {
							v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 1))) = uint8(base.B2i32(v135 != int32(0)))
							v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 5, 1))))
							v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 1, 4)))
							v143 = v139 + v140*int32(24)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v143
							v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 6, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v145
							v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 7, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v147
							if base.Ui32(int32(12)) <= base.Ui32(v115) {
								v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 8, 4)))
								v153 = v151
							} else {
								v153 = int32(0)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v153
							if base.Ui32(int32(839)) <= base.Ui32(v143) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = int32(59)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 8))) = int64(253403071302)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = int64(0)
							v166 = v115
						} else {
							v121 = v115
							v125 = v12 + int32(8)
							v127, v127__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v125, int32(16), v127, v127__h)
							base.Simd_p_v128_store(m, v125, int32(0), v127, v127__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 32, 4))) = int32(2)
							v166 = v121
						}
					}
				} else {
					switch v77 - int32(252) {
					case 0:
						if base.Ui32(l3) < base.Ui32(int32(3)) {
							v121 = v5
							v125 = v12 + int32(8)
							v127, v127__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v125, int32(16), v127, v127__h)
							base.Simd_p_v128_store(m, v125, int32(0), v127, v127__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 32, 4))) = int32(2)
							v166 = v121
						} else {
							v89 = v76 + int32(3)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v89
							v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 1, 2))))
							v110 = v89
							v111 = v91
							if base.Ui32(l3+v76) < base.Ui32(v111+v110) {
								v121 = v5
								v125 = v12 + int32(8)
								v127, v127__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v125, int32(16), v127, v127__h)
								base.Simd_p_v128_store(m, v125, int32(0), v127, v127__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 32, 4))) = int32(2)
								v166 = v121
							} else {
								v115 = v111
								if base.Ui32(int32(8)) <= base.Ui32(v115) {
									v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 1))) = uint8(base.B2i32(v135 != int32(0)))
									v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 5, 1))))
									v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 1, 4)))
									v143 = v139 + v140*int32(24)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v143
									v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 6, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v145
									v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 7, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v147
									if base.Ui32(int32(12)) <= base.Ui32(v115) {
										v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 8, 4)))
										v153 = v151
									} else {
										v153 = int32(0)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v153
									if base.Ui32(int32(839)) <= base.Ui32(v143) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = int32(59)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 8))) = int64(253403071302)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = int64(0)
									v166 = v115
								} else {
									v121 = v115
									v125 = v12 + int32(8)
									v127, v127__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v125, int32(16), v127, v127__h)
									base.Simd_p_v128_store(m, v125, int32(0), v127, v127__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 32, 4))) = int32(2)
									v166 = v121
								}
							}
						}
					case 1:
						if base.Ui32(l3) < base.Ui32(int32(4)) {
							v121 = v5
							v125 = v12 + int32(8)
							v127, v127__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v125, int32(16), v127, v127__h)
							base.Simd_p_v128_store(m, v125, int32(0), v127, v127__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 32, 4))) = int32(2)
							v166 = v121
						} else {
							v95 = v76 + int32(4)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v95
							v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 1, 2))))
							v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(3))), 0, 1))))
							v110 = v95
							v111 = v97 | v100<<(uint(int32(16))%32)
							if base.Ui32(l3+v76) < base.Ui32(v111+v110) {
								v121 = v5
								v125 = v12 + int32(8)
								v127, v127__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v125, int32(16), v127, v127__h)
								base.Simd_p_v128_store(m, v125, int32(0), v127, v127__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 32, 4))) = int32(2)
								v166 = v121
							} else {
								v115 = v111
								if base.Ui32(int32(8)) <= base.Ui32(v115) {
									v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 1))) = uint8(base.B2i32(v135 != int32(0)))
									v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 5, 1))))
									v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 1, 4)))
									v143 = v139 + v140*int32(24)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v143
									v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 6, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v145
									v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 7, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v147
									if base.Ui32(int32(12)) <= base.Ui32(v115) {
										v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 8, 4)))
										v153 = v151
									} else {
										v153 = int32(0)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v153
									if base.Ui32(int32(839)) <= base.Ui32(v143) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = int32(59)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 8))) = int64(253403071302)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = int64(0)
									v166 = v115
								} else {
									v121 = v115
									v125 = v12 + int32(8)
									v127, v127__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v125, int32(16), v127, v127__h)
									base.Simd_p_v128_store(m, v125, int32(0), v127, v127__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 32, 4))) = int32(2)
									v166 = v121
								}
							}
						}
					default:
						if base.Ui32(l3) < base.Ui32(int32(9)) {
							v121 = v5
							v125 = v12 + int32(8)
							v127, v127__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v125, int32(16), v127, v127__h)
							base.Simd_p_v128_store(m, v125, int32(0), v127, v127__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 32, 4))) = int32(2)
							v166 = v121
						} else {
							v107 = v76 + int32(9)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v107
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 1, 4)))
							v110 = v107
							v111 = v109
							if base.Ui32(l3+v76) < base.Ui32(v111+v110) {
								v121 = v5
								v125 = v12 + int32(8)
								v127, v127__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v125, int32(16), v127, v127__h)
								base.Simd_p_v128_store(m, v125, int32(0), v127, v127__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 32, 4))) = int32(2)
								v166 = v121
							} else {
								v115 = v111
								if base.Ui32(int32(8)) <= base.Ui32(v115) {
									v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 1))) = uint8(base.B2i32(v135 != int32(0)))
									v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 5, 1))))
									v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 1, 4)))
									v143 = v139 + v140*int32(24)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v143
									v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 6, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v145
									v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 7, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v147
									if base.Ui32(int32(12)) <= base.Ui32(v115) {
										v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 8, 4)))
										v153 = v151
									} else {
										v153 = int32(0)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v153
									if base.Ui32(int32(839)) <= base.Ui32(v143) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = int32(59)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 8))) = int64(253403071302)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = int64(0)
									v166 = v115
								} else {
									v121 = v115
									v125 = v12 + int32(8)
									v127, v127__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v125, int32(16), v127, v127__h)
									base.Simd_p_v128_store(m, v125, int32(0), v127, v127__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 32, 4))) = int32(2)
									v166 = v121
								}
							}
						}
					}
				}
			}
		}
		F__ZN10Item_param8set_timeEP13st_mysql_time25enum_mysql_timestamp_typej(m, l1, v12+int32(8), int32(2), int32(23))
		mBase = m.M
		v175 = m.ExcPending
		if v175 != 0 {
			return
		} else {
			v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v176 + v166
			m.G0 = v12 + int32(48)
			return
		}
	}
}
func F__ZNK24Type_handler_time_common31Item_val_native_with_conversionEP3THDP4ItemP6Native(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h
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
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int64
	_ = v28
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
	var v48 int64
	_ = v48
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
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v108 int64
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v125 int64
	_ = v125
	var v127 int32
	_ = v127
	var v128 int64
	_ = v128
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v145 int64
	_ = v145
	var v148 int64
	_ = v148
	var v154 int32
	_ = v154
	var v157 int64
	_ = v157
	var v160 int64
	_ = v160
	var v163 int64
	_ = v163
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v175 int64
	_ = v175
	var v178 int64
	_ = v178
	var v181 int64
	_ = v181
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v223 int32
	_ = v223
	var v230 int32
	_ = v230
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 4)))
		v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, v14)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			if v20 == int32(18767804) {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 152, 4)))
				v26 = m.T0[v25].(func(*base.Module, int32, int32, int32) int32)(m, l2, l1, l3)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					v230 = v26
					m.G0 = v10 - int32(-64)
					return v230
				}
			} else {
				v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4))) = int32(0)
				if v28&int64(17179869184) == int64(0) {
					v39 = int32(33554468)
				} else {
					v39 = int32(33554500)
				}
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 332, 4)))
				v42 = m.T0[v41].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, l1, v8+int32(-48), v39)
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					return int32(0)
				} else {
					if v42 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = int32(-2)
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 284, 4)))
						v62 = m.T0[v61].(func(*base.Module, int32) int32)(m, l2)
						mBase = m.M
						v63 = m.ExcPending
						if v63 != 0 {
							return int32(0)
						} else {
							if v62 != 0 {
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 92, 4)))
								v66 = m.T0[v65].(func(*base.Module, int32) int32)(m, l2)
								mBase = m.M
								v67 = m.ExcPending
								if v67 != 0 {
									return int32(0)
								} else {
									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 256, 4)))
									v70 = m.T0[v69].(func(*base.Module, int32, int32, int32) int32)(m, v66, l1, l2)
									mBase = m.M
									v71 = m.ExcPending
									if v71 != 0 {
										return int32(0)
									} else {
										v79 = v70
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4)))
										if v80 != int32(2) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = int32(0)
											v230 = int32(1)
											m.G0 = v10 - int32(-64)
											return v230
										} else {
											v86 = int32(1)
											v92 = int32(base.Ui32(v79+v86)>>(uint(v86)%32)) + int32(3)
											v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
											v94 = v92 + v93
											v97 = F__ZN13Binary_string11realloc_rawEm(m, l3, v94+int32(1))
											mBase = m.M
											v98 = m.ExcPending
											if v98 != 0 {
												return int32(0)
											} else {
												if v97 != 0 {
													v230 = v86
												} else {
													v99 = int32(0)
													v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v94)), 0, 1))) = uint8(v99)
													v105 = v8 + int32(-48)
													v108 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 24, 4))))
													v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 20, 4)))
													v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 12, 4)))
													v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 4)))
													v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 16, 4)))
													v125 = v108 + base.I64_extend_i32_s(v109|((v110+v111*int32(24))<<(uint(int32(12))%32)|v117<<(uint(int32(6))%32)))<<(uint(int64(24))%64)
													v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 28, 1))))
													if v127 != 0 {
														v128 = int64(0) - v125
													} else {
														v128 = v125
													}
													v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
													if base.Ui32(v79) <= base.Ui32(int32(6)) {
														v134 = int32(1) << (uint(v79) % 32)
														if v134&int32(6) != 0 {
															v157 = int64(base.Ui64(v128) >> (uint(int64(32)) % 64))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 1, 1))) = uint8(v157)
															v160 = int64(base.Ui64(v128) >> (uint(int64(24)) % 64))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 2, 1))) = uint8(v160)
															v163 = base.I64_rem_s(v128, int64(16777216))
															v166 = base.I32_div_s(base.I32_wrap_i64(v163), int32(10000))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 3, 1))) = uint8(v166)
															v172 = base.I32_wrap_i64(int64(base.Ui64(v128)>>(uint(int64(40))%64))) ^ int32(128)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v172)
														} else {
															if v134&int32(24) != 0 {
																v175 = int64(base.Ui64(v128) >> (uint(int64(32)) % 64))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 1, 1))) = uint8(v175)
																v178 = int64(base.Ui64(v128) >> (uint(int64(24)) % 64))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 2, 1))) = uint8(v178)
																v181 = base.I64_rem_s(v128, int64(16777216))
																v184 = base.I32_div_s(base.I32_wrap_i64(v181), int32(100))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 1))) = uint8(v184)
																v190 = base.I32_wrap_i64(int64(base.Ui64(v128)>>(uint(int64(40))%64))) ^ int32(128)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v190)
																v193 = int32(base.Ui32(v184) >> (uint(int32(8)) % 32))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 3, 1))) = uint8(v193)
															} else {
																if int32(1)<<(uint(v79)%32)&int32(96) != 0 {
																	v195 = base.I32_wrap_i64(v128)
																	v196 = int32(8)
																	v202 = v195<<(uint(v196)%32) | int32(base.Ui32(v195&int32(65280))>>(uint(v196)%32))
																	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 2))) = uint16(v202)
																	v223 = int32(0)
																	__sv5, __sv5__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v128) >> (uint(int64(40)) % 64))))
																	__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v128)>>(uint(int64(32))%64))))
																	__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(2), int32(base.Ui32(v195)>>(uint(int32(24))%32)))
																	__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(3), int32(base.Ui32(v195)>>(uint(int32(16))%32)))
																	__sv1, __sv1__h = base.Simd_p_v128_xor(__sv2, __sv2__h, 0x80, 0x0)
																	base.Simd_p_v128_store32_lane(m, v129, v223, v223, __sv1, __sv1__h)
																} else {
																	v145 = int64(base.Ui64(v128) >> (uint(int64(32)) % 64))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 1, 1))) = uint8(v145)
																	v148 = int64(base.Ui64(v128) >> (uint(int64(24)) % 64))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 2, 1))) = uint8(v148)
																	v154 = base.I32_wrap_i64(int64(base.Ui64(v128)>>(uint(int64(40))%64))) ^ int32(128)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v154)
																}
															}
														}
													} else {
														v145 = int64(base.Ui64(v128) >> (uint(int64(32)) % 64))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 1, 1))) = uint8(v145)
														v148 = int64(base.Ui64(v128) >> (uint(int64(24)) % 64))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 2, 1))) = uint8(v148)
														v154 = base.I32_wrap_i64(int64(base.Ui64(v128)>>(uint(int64(40))%64))) ^ int32(128)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v154)
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v92
													v230 = v99
												}
												m.G0 = v10 - int32(-64)
												return v230
											}
										}
									}
								}
							} else {
								v72 = int32(6)
								v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
								if base.Ui32(v72) <= base.Ui32(v73) {
									v76 = v72
								} else {
									v76 = v73
								}
								v79 = v76
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4)))
								if v80 != int32(2) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = int32(0)
									v230 = int32(1)
									m.G0 = v10 - int32(-64)
									return v230
								} else {
									v86 = int32(1)
									v92 = int32(base.Ui32(v79+v86)>>(uint(v86)%32)) + int32(3)
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
									v94 = v92 + v93
									v97 = F__ZN13Binary_string11realloc_rawEm(m, l3, v94+int32(1))
									mBase = m.M
									v98 = m.ExcPending
									if v98 != 0 {
										return int32(0)
									} else {
										if v97 != 0 {
											v230 = v86
										} else {
											v99 = int32(0)
											v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v94)), 0, 1))) = uint8(v99)
											v105 = v8 + int32(-48)
											v108 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 24, 4))))
											v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 20, 4)))
											v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 12, 4)))
											v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 4)))
											v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 16, 4)))
											v125 = v108 + base.I64_extend_i32_s(v109|((v110+v111*int32(24))<<(uint(int32(12))%32)|v117<<(uint(int32(6))%32)))<<(uint(int64(24))%64)
											v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 28, 1))))
											if v127 != 0 {
												v128 = int64(0) - v125
											} else {
												v128 = v125
											}
											v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
											if base.Ui32(v79) <= base.Ui32(int32(6)) {
												v134 = int32(1) << (uint(v79) % 32)
												if v134&int32(6) != 0 {
													v157 = int64(base.Ui64(v128) >> (uint(int64(32)) % 64))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 1, 1))) = uint8(v157)
													v160 = int64(base.Ui64(v128) >> (uint(int64(24)) % 64))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 2, 1))) = uint8(v160)
													v163 = base.I64_rem_s(v128, int64(16777216))
													v166 = base.I32_div_s(base.I32_wrap_i64(v163), int32(10000))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 3, 1))) = uint8(v166)
													v172 = base.I32_wrap_i64(int64(base.Ui64(v128)>>(uint(int64(40))%64))) ^ int32(128)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v172)
												} else {
													if v134&int32(24) != 0 {
														v175 = int64(base.Ui64(v128) >> (uint(int64(32)) % 64))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 1, 1))) = uint8(v175)
														v178 = int64(base.Ui64(v128) >> (uint(int64(24)) % 64))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 2, 1))) = uint8(v178)
														v181 = base.I64_rem_s(v128, int64(16777216))
														v184 = base.I32_div_s(base.I32_wrap_i64(v181), int32(100))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 1))) = uint8(v184)
														v190 = base.I32_wrap_i64(int64(base.Ui64(v128)>>(uint(int64(40))%64))) ^ int32(128)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v190)
														v193 = int32(base.Ui32(v184) >> (uint(int32(8)) % 32))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 3, 1))) = uint8(v193)
													} else {
														if int32(1)<<(uint(v79)%32)&int32(96) != 0 {
															v195 = base.I32_wrap_i64(v128)
															v196 = int32(8)
															v202 = v195<<(uint(v196)%32) | int32(base.Ui32(v195&int32(65280))>>(uint(v196)%32))
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 2))) = uint16(v202)
															v223 = int32(0)
															__sv10, __sv10__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v128) >> (uint(int64(40)) % 64))))
															__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v128)>>(uint(int64(32))%64))))
															__sv8, __sv8__h = base.Simd_p_i8x16_replace_lane(__sv9, __sv9__h, int32(2), int32(base.Ui32(v195)>>(uint(int32(24))%32)))
															__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(3), int32(base.Ui32(v195)>>(uint(int32(16))%32)))
															__sv6, __sv6__h = base.Simd_p_v128_xor(__sv7, __sv7__h, 0x80, 0x0)
															base.Simd_p_v128_store32_lane(m, v129, v223, v223, __sv6, __sv6__h)
														} else {
															v145 = int64(base.Ui64(v128) >> (uint(int64(32)) % 64))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 1, 1))) = uint8(v145)
															v148 = int64(base.Ui64(v128) >> (uint(int64(24)) % 64))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 2, 1))) = uint8(v148)
															v154 = base.I32_wrap_i64(int64(base.Ui64(v128)>>(uint(int64(40))%64))) ^ int32(128)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v154)
														}
													}
												}
											} else {
												v145 = int64(base.Ui64(v128) >> (uint(int64(32)) % 64))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 1, 1))) = uint8(v145)
												v148 = int64(base.Ui64(v128) >> (uint(int64(24)) % 64))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 2, 1))) = uint8(v148)
												v154 = base.I32_wrap_i64(int64(base.Ui64(v128)>>(uint(int64(40))%64))) ^ int32(128)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v154)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v92
											v230 = v99
										}
										m.G0 = v10 - int32(-64)
										return v230
									}
								}
							}
						}
					} else {
						v48 = base.I64_extend_i32_u(v39) | int64(4294967296)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v48
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 8))) = v48
						F__ZN4Time31valid_MYSQL_TIME_to_valid_valueEP3THDPiNS_7OptionsE(m, v8+int32(-48), l1, v8+int32(-12), v8+int32(-56))
						mBase = m.M
						v58 = m.ExcPending
						if v58 != 0 {
							return int32(0)
						} else {
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 284, 4)))
							v62 = m.T0[v61].(func(*base.Module, int32) int32)(m, l2)
							mBase = m.M
							v63 = m.ExcPending
							if v63 != 0 {
								return int32(0)
							} else {
								if v62 != 0 {
									v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 92, 4)))
									v66 = m.T0[v65].(func(*base.Module, int32) int32)(m, l2)
									mBase = m.M
									v67 = m.ExcPending
									if v67 != 0 {
										return int32(0)
									} else {
										v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
										v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 256, 4)))
										v70 = m.T0[v69].(func(*base.Module, int32, int32, int32) int32)(m, v66, l1, l2)
										mBase = m.M
										v71 = m.ExcPending
										if v71 != 0 {
											return int32(0)
										} else {
											v79 = v70
											v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4)))
											if v80 != int32(2) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = int32(0)
												v230 = int32(1)
												m.G0 = v10 - int32(-64)
												return v230
											} else {
												v86 = int32(1)
												v92 = int32(base.Ui32(v79+v86)>>(uint(v86)%32)) + int32(3)
												v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
												v94 = v92 + v93
												v97 = F__ZN13Binary_string11realloc_rawEm(m, l3, v94+int32(1))
												mBase = m.M
												v98 = m.ExcPending
												if v98 != 0 {
													return int32(0)
												} else {
													if v97 != 0 {
														v230 = v86
													} else {
														v99 = int32(0)
														v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v94)), 0, 1))) = uint8(v99)
														v105 = v8 + int32(-48)
														v108 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 24, 4))))
														v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 20, 4)))
														v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 12, 4)))
														v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 4)))
														v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 16, 4)))
														v125 = v108 + base.I64_extend_i32_s(v109|((v110+v111*int32(24))<<(uint(int32(12))%32)|v117<<(uint(int32(6))%32)))<<(uint(int64(24))%64)
														v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 28, 1))))
														if v127 != 0 {
															v128 = int64(0) - v125
														} else {
															v128 = v125
														}
														v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
														if base.Ui32(v79) <= base.Ui32(int32(6)) {
															v134 = int32(1) << (uint(v79) % 32)
															if v134&int32(6) != 0 {
																v157 = int64(base.Ui64(v128) >> (uint(int64(32)) % 64))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 1, 1))) = uint8(v157)
																v160 = int64(base.Ui64(v128) >> (uint(int64(24)) % 64))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 2, 1))) = uint8(v160)
																v163 = base.I64_rem_s(v128, int64(16777216))
																v166 = base.I32_div_s(base.I32_wrap_i64(v163), int32(10000))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 3, 1))) = uint8(v166)
																v172 = base.I32_wrap_i64(int64(base.Ui64(v128)>>(uint(int64(40))%64))) ^ int32(128)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v172)
															} else {
																if v134&int32(24) != 0 {
																	v175 = int64(base.Ui64(v128) >> (uint(int64(32)) % 64))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 1, 1))) = uint8(v175)
																	v178 = int64(base.Ui64(v128) >> (uint(int64(24)) % 64))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 2, 1))) = uint8(v178)
																	v181 = base.I64_rem_s(v128, int64(16777216))
																	v184 = base.I32_div_s(base.I32_wrap_i64(v181), int32(100))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 1))) = uint8(v184)
																	v190 = base.I32_wrap_i64(int64(base.Ui64(v128)>>(uint(int64(40))%64))) ^ int32(128)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v190)
																	v193 = int32(base.Ui32(v184) >> (uint(int32(8)) % 32))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 3, 1))) = uint8(v193)
																} else {
																	if int32(1)<<(uint(v79)%32)&int32(96) != 0 {
																		v195 = base.I32_wrap_i64(v128)
																		v196 = int32(8)
																		v202 = v195<<(uint(v196)%32) | int32(base.Ui32(v195&int32(65280))>>(uint(v196)%32))
																		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 2))) = uint16(v202)
																		v223 = int32(0)
																		__sv15, __sv15__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v128) >> (uint(int64(40)) % 64))))
																		__sv14, __sv14__h = base.Simd_p_i8x16_replace_lane(__sv15, __sv15__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v128)>>(uint(int64(32))%64))))
																		__sv13, __sv13__h = base.Simd_p_i8x16_replace_lane(__sv14, __sv14__h, int32(2), int32(base.Ui32(v195)>>(uint(int32(24))%32)))
																		__sv12, __sv12__h = base.Simd_p_i8x16_replace_lane(__sv13, __sv13__h, int32(3), int32(base.Ui32(v195)>>(uint(int32(16))%32)))
																		__sv11, __sv11__h = base.Simd_p_v128_xor(__sv12, __sv12__h, 0x80, 0x0)
																		base.Simd_p_v128_store32_lane(m, v129, v223, v223, __sv11, __sv11__h)
																	} else {
																		v145 = int64(base.Ui64(v128) >> (uint(int64(32)) % 64))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 1, 1))) = uint8(v145)
																		v148 = int64(base.Ui64(v128) >> (uint(int64(24)) % 64))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 2, 1))) = uint8(v148)
																		v154 = base.I32_wrap_i64(int64(base.Ui64(v128)>>(uint(int64(40))%64))) ^ int32(128)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v154)
																	}
																}
															}
														} else {
															v145 = int64(base.Ui64(v128) >> (uint(int64(32)) % 64))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 1, 1))) = uint8(v145)
															v148 = int64(base.Ui64(v128) >> (uint(int64(24)) % 64))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 2, 1))) = uint8(v148)
															v154 = base.I32_wrap_i64(int64(base.Ui64(v128)>>(uint(int64(40))%64))) ^ int32(128)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v154)
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v92
														v230 = v99
													}
													m.G0 = v10 - int32(-64)
													return v230
												}
											}
										}
									}
								} else {
									v72 = int32(6)
									v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
									if base.Ui32(v72) <= base.Ui32(v73) {
										v76 = v72
									} else {
										v76 = v73
									}
									v79 = v76
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4)))
									if v80 != int32(2) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = int32(0)
										v230 = int32(1)
										m.G0 = v10 - int32(-64)
										return v230
									} else {
										v86 = int32(1)
										v92 = int32(base.Ui32(v79+v86)>>(uint(v86)%32)) + int32(3)
										v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
										v94 = v92 + v93
										v97 = F__ZN13Binary_string11realloc_rawEm(m, l3, v94+int32(1))
										mBase = m.M
										v98 = m.ExcPending
										if v98 != 0 {
											return int32(0)
										} else {
											if v97 != 0 {
												v230 = v86
											} else {
												v99 = int32(0)
												v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v94)), 0, 1))) = uint8(v99)
												v105 = v8 + int32(-48)
												v108 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 24, 4))))
												v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 20, 4)))
												v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 12, 4)))
												v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 4)))
												v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 16, 4)))
												v125 = v108 + base.I64_extend_i32_s(v109|((v110+v111*int32(24))<<(uint(int32(12))%32)|v117<<(uint(int32(6))%32)))<<(uint(int64(24))%64)
												v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 28, 1))))
												if v127 != 0 {
													v128 = int64(0) - v125
												} else {
													v128 = v125
												}
												v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
												if base.Ui32(v79) <= base.Ui32(int32(6)) {
													v134 = int32(1) << (uint(v79) % 32)
													if v134&int32(6) != 0 {
														v157 = int64(base.Ui64(v128) >> (uint(int64(32)) % 64))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 1, 1))) = uint8(v157)
														v160 = int64(base.Ui64(v128) >> (uint(int64(24)) % 64))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 2, 1))) = uint8(v160)
														v163 = base.I64_rem_s(v128, int64(16777216))
														v166 = base.I32_div_s(base.I32_wrap_i64(v163), int32(10000))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 3, 1))) = uint8(v166)
														v172 = base.I32_wrap_i64(int64(base.Ui64(v128)>>(uint(int64(40))%64))) ^ int32(128)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v172)
													} else {
														if v134&int32(24) != 0 {
															v175 = int64(base.Ui64(v128) >> (uint(int64(32)) % 64))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 1, 1))) = uint8(v175)
															v178 = int64(base.Ui64(v128) >> (uint(int64(24)) % 64))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 2, 1))) = uint8(v178)
															v181 = base.I64_rem_s(v128, int64(16777216))
															v184 = base.I32_div_s(base.I32_wrap_i64(v181), int32(100))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 1))) = uint8(v184)
															v190 = base.I32_wrap_i64(int64(base.Ui64(v128)>>(uint(int64(40))%64))) ^ int32(128)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v190)
															v193 = int32(base.Ui32(v184) >> (uint(int32(8)) % 32))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 3, 1))) = uint8(v193)
														} else {
															if int32(1)<<(uint(v79)%32)&int32(96) != 0 {
																v195 = base.I32_wrap_i64(v128)
																v196 = int32(8)
																v202 = v195<<(uint(v196)%32) | int32(base.Ui32(v195&int32(65280))>>(uint(v196)%32))
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 2))) = uint16(v202)
																v223 = int32(0)
																__sv20, __sv20__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v128) >> (uint(int64(40)) % 64))))
																__sv19, __sv19__h = base.Simd_p_i8x16_replace_lane(__sv20, __sv20__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v128)>>(uint(int64(32))%64))))
																__sv18, __sv18__h = base.Simd_p_i8x16_replace_lane(__sv19, __sv19__h, int32(2), int32(base.Ui32(v195)>>(uint(int32(24))%32)))
																__sv17, __sv17__h = base.Simd_p_i8x16_replace_lane(__sv18, __sv18__h, int32(3), int32(base.Ui32(v195)>>(uint(int32(16))%32)))
																__sv16, __sv16__h = base.Simd_p_v128_xor(__sv17, __sv17__h, 0x80, 0x0)
																base.Simd_p_v128_store32_lane(m, v129, v223, v223, __sv16, __sv16__h)
															} else {
																v145 = int64(base.Ui64(v128) >> (uint(int64(32)) % 64))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 1, 1))) = uint8(v145)
																v148 = int64(base.Ui64(v128) >> (uint(int64(24)) % 64))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 2, 1))) = uint8(v148)
																v154 = base.I32_wrap_i64(int64(base.Ui64(v128)>>(uint(int64(40))%64))) ^ int32(128)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v154)
															}
														}
													}
												} else {
													v145 = int64(base.Ui64(v128) >> (uint(int64(32)) % 64))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 1, 1))) = uint8(v145)
													v148 = int64(base.Ui64(v128) >> (uint(int64(24)) % 64))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 2, 1))) = uint8(v148)
													v154 = base.I32_wrap_i64(int64(base.Ui64(v128)>>(uint(int64(40))%64))) ^ int32(128)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v154)
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v92
												v230 = v99
											}
											m.G0 = v10 - int32(-64)
											return v230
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
func F__ZNK24Type_handler_time_common35Item_func_hybrid_field_type_val_strEP27Item_func_hybrid_field_typeP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	v11 = m.G1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(372))), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 900, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32, int32, int32) int32)(m, l1, v14, v9+int32(12))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		if v19 == int32(0) {
			v26 = v9 + int32(12)
			v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
			if base.Ui32(v28) <= base.Ui32(int32(29)) {
				v35 = F__ZN13Binary_string10real_allocEm(m, l2+int32(4), int32(30))
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					if v35 != 0 {
						v90 = int32(1)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18519836)
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4)))
						switch v42 + int32(2) {
						case 0, 1:
							v82 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))) = uint8(v82)
							v87 = int32(0)
						case 2:
							v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 2))))
							v47 = int32(45)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 1))) = uint8(v47)
							v49 = int32(100)
							v50 = base.I32_div_u_s(v46, v49)
							v53 = int32(1)
							v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50&int32(255)<<(uint(v53)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 2))) = uint16(v55)
							v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v46-v50*v49)&int32(65535)<<(uint(v53)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2, 2))) = uint16(v64)
							v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 7, 1))) = uint8(v47)
							v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66<<(uint(v53)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 5, 2))) = uint16(v71)
							v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 1))))
							v74 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 10, 1))) = uint8(v74)
							v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73<<(uint(v53)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 2))) = uint16(v78)
							v87 = int32(10)
						case 3:
							v45 = F_my_datetime_to_str(m, v26, v40, v27)
							mBase = m.M
							v87 = v45
						case 4:
							v81 = F_my_time_to_str(m, v26, v40, v27)
							mBase = m.M
							v87 = v81
						default:
							v87 = int32(0)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v87
						v90 = int32(0)
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v90)
					if v90 != 0 {
						v93 = int32(0)
					} else {
						v93 = l2
					}
					v94 = v93
					m.G0 = v9 + int32(48)
					return v94
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18519836)
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4)))
				switch v42 + int32(2) {
				case 0, 1:
					v82 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))) = uint8(v82)
					v87 = int32(0)
				case 2:
					v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 2))))
					v47 = int32(45)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 1))) = uint8(v47)
					v49 = int32(100)
					v50 = base.I32_div_u_s(v46, v49)
					v53 = int32(1)
					v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50&int32(255)<<(uint(v53)%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 2))) = uint16(v55)
					v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v46-v50*v49)&int32(65535)<<(uint(v53)%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2, 2))) = uint16(v64)
					v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 7, 1))) = uint8(v47)
					v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66<<(uint(v53)%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 5, 2))) = uint16(v71)
					v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 1))))
					v74 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 10, 1))) = uint8(v74)
					v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73<<(uint(v53)%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 2))) = uint16(v78)
					v87 = int32(10)
				case 3:
					v45 = F_my_datetime_to_str(m, v26, v40, v27)
					mBase = m.M
					v87 = v45
				case 4:
					v81 = F_my_time_to_str(m, v26, v40, v27)
					mBase = m.M
					v87 = v81
				default:
					v87 = int32(0)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v87
				v90 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v90)
				if v90 != 0 {
					v93 = int32(0)
				} else {
					v93 = l2
				}
				v94 = v93
				m.G0 = v9 + int32(48)
				return v94
			}
		} else {
			v94 = int32(0)
			m.G0 = v9 + int32(48)
			return v94
		}
	}
}
func F__ZNK24Type_handler_time_common36Item_func_hybrid_field_type_get_dateEP3THDP27Item_func_hybrid_field_typePN8Temporal4WarnEP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	var v12, v12__h uint64
	_, _ = v12, v12__h
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 900, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32, int32, int32) int32)(m, l2, l1, l4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		if v9 != 0 {
			v12, v12__h = 0x0, 0x0
			base.Simd_p_v128_store(m, l4, int32(16), v12, v12__h)
			base.Simd_p_v128_store(m, l4, int32(0), v12, v12__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 32, 4))) = int32(-2)
		} else {
		}
		return
	}
}
func F__ZNK24Type_handler_time_common36Item_func_int_val_fix_length_and_decEP17Item_func_int_val(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = int32(18767804)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18519836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = int64(10)
	return int32(0)
}

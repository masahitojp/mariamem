package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK10Item_cache21type_extra_attributesEv(m *base.Module, l0 int32, l1 int32) {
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
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	if v3 != 0 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 24, 4)))
		m.T0[v5].(func(*base.Module, int32, int32))(m, l0, v3)
		mBase = m.M
		v7 = m.ExcPending
		if v7 != 0 {
			return
		} else {
			return
		}
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
		return
	}
}
func F__ZNK10Item_field21type_extra_attributesEv(m *base.Module, l0 int32, l1 int32) {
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
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 440, 4)))
	m.T0[v5].(func(*base.Module, int32, int32))(m, l0, v3)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		return
	}
}
func F__ZNK10Item_field22load_data_fixed_lengthEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 92, 4)))
	return v3
}
func F__ZNK10Item_ident17get_depended_fromEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v3 == int32(0) {
		return int32(0)
	} else {
		v8 = v3
		for {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 164, 4)))
			if v10 != 0 {
				v8 = v10
				continue
			} else {
				break
			}
			break
		}
		return v8
	}
}
func F__ZNK10Item_param11used_tablesEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int64
	_ = v7
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 113, 1))))
	if v4&int32(1) != 0 {
		v7 = int64(2305843009213693952)
	} else {
		v7 = int64(0)
	}
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	if v9 != 0 {
		v10 = v7
	} else {
		v10 = int64(2305843009213693952)
	}
	return v10
}
func F__ZNK10Item_param14get_item_constEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	if base.Ui32(v5-int32(1)) < base.Ui32(int32(3)) {
		v10 = l0 + int32(80)
	} else {
		v10 = int32(0)
	}
	return v10
}
func F__ZNK10Item_param18const_ptr_longlongEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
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
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	v2 = int32(0)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	switch v4 - int32(2) {
	case 0, 1:
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 4)))
		v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v22)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			if v25 != int32(2) {
				v41 = v2
				return v41
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 56, 4)))
				v35 = m.T0[v34].(func(*base.Module, int32) int32)(m, v32)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					if v35 == int32(2) {
						v39 = l0 + int32(128)
					} else {
						v39 = int32(0)
					}
					v41 = v39
					return v41
				}
			}
		}
	case 2, 3:
		v8 = m.G1
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(372))), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2516, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 4)))
		F_my_message(m, int32(4032), v14, int32(0))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	default:
		v41 = v2
		return v41
	}
}
func F__ZNK10Item_param19value_query_val_strEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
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
	var v13 int64
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 float64
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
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
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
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
	var v70 int32
	_ = v70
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
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int64
	_ = v128
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	v4 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 56, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, v6)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		switch v9 {
		case 0:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(0)
			v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
			v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
			v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
			v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8)))
			v134 = F__Z19append_query_stringPK15charset_info_stP6StringPKcmb(m, v125, l2, v126, v127, base.I32_wrap_i64(int64(base.Ui64(v128&int64(1048576))>>(uint(int64(20))%64))))
			mBase = m.M
			v135 = m.ExcPending
			if v135 != 0 {
				return int32(0)
			} else {
				v142 = l2
				return v142
			}
		case 1:
			v18 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
			v22 = F__ZN6String18set_real_with_typeEdjPK15charset_info_st16my_gcvt_arg_type(m, l2, v18, int32(39), int32(18521900), int32(1))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				v142 = l2
				return v142
			}
		case 2:
			v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
			v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
			v16 = F__ZN6String7set_intExbPK15charset_info_st(m, l2, v13, v14, int32(18521900))
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				v142 = l2
				return v142
			}
		default:
			v142 = v4
			return v142
		case 4:
			v27 = int32(0)
			v30 = F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj(m, l0+int32(168), l2, v27, v27, v27)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				if int32(1) < v30 {
					v34 = int32(27461172)
				} else {
					v34 = l2
				}
				return v34
			}
		case 5:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(0)
			v39 = l2 + int32(4)
			v41 = F__ZN13Binary_string11realloc_rawEm(m, v39, int32(43))
			mBase = m.M
			v42 = m.ExcPending
			if v42 != 0 {
				return int32(0)
			} else {
				if v41 != 0 {
					v142 = v4
					return v142
				} else {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
					v44 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 42, 1))) = uint8(v44)
					v47 = l0 + int32(128)
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
					switch v48 {
					case 0:
						v51 = F__ZN6String6appendEPKcm(m, l2, int32(8774575), int32(4))
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return int32(0)
						} else {
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							v63 = v61 + v62
							v64 = int32(39)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))) = uint8(v64)
							v67 = v63 + int32(1)
							v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4)))
							switch v70 + int32(2) {
							case 0, 1:
								v110 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v110)
								v115 = int32(0)
							case 2:
								v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 2))))
								v75 = int32(45)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 1))) = uint8(v75)
								v77 = int32(100)
								v78 = base.I32_div_u_s(v74, v77)
								v81 = int32(1)
								v83 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78&int32(255)<<(uint(v81)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 2))) = uint16(v83)
								v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v74-v78*v77)&int32(65535)<<(uint(v81)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 2, 2))) = uint16(v92)
								v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 7, 1))) = uint8(v75)
								v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94<<(uint(v81)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 5, 2))) = uint16(v99)
								v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 1))))
								v102 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 10, 1))) = uint8(v102)
								v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101<<(uint(v81)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 2))) = uint16(v106)
								v115 = int32(10)
							case 3:
								v73 = F_my_datetime_to_str(m, v47, v67, v68)
								mBase = m.M
								v115 = v73
							case 4:
								v109 = F_my_time_to_str(m, v47, v67, v68)
								mBase = m.M
								v115 = v109
							default:
								v115 = int32(0)
							}
							v117 = int32(39)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v67)), 0, 1))) = uint8(v117)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v115 + v61 + int32(2)
							v142 = l2
							return v142
						}
					case 1:
						v59 = F__ZN6String6appendEPKcm(m, l2, int32(8747764), int32(9))
						mBase = m.M
						v60 = m.ExcPending
						if v60 != 0 {
							return int32(0)
						} else {
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							v63 = v61 + v62
							v64 = int32(39)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))) = uint8(v64)
							v67 = v63 + int32(1)
							v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4)))
							switch v70 + int32(2) {
							case 0, 1:
								v110 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v110)
								v115 = int32(0)
							case 2:
								v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 2))))
								v75 = int32(45)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 1))) = uint8(v75)
								v77 = int32(100)
								v78 = base.I32_div_u_s(v74, v77)
								v81 = int32(1)
								v83 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78&int32(255)<<(uint(v81)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 2))) = uint16(v83)
								v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v74-v78*v77)&int32(65535)<<(uint(v81)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 2, 2))) = uint16(v92)
								v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 7, 1))) = uint8(v75)
								v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94<<(uint(v81)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 5, 2))) = uint16(v99)
								v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 1))))
								v102 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 10, 1))) = uint8(v102)
								v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101<<(uint(v81)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 2))) = uint16(v106)
								v115 = int32(10)
							case 3:
								v73 = F_my_datetime_to_str(m, v47, v67, v68)
								mBase = m.M
								v115 = v73
							case 4:
								v109 = F_my_time_to_str(m, v47, v67, v68)
								mBase = m.M
								v115 = v109
							default:
								v115 = int32(0)
							}
							v117 = int32(39)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v67)), 0, 1))) = uint8(v117)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v115 + v61 + int32(2)
							v142 = l2
							return v142
						}
					case 2:
						v55 = F__ZN6String6appendEPKcm(m, l2, int32(8777755), int32(4))
						mBase = m.M
						v56 = m.ExcPending
						if v56 != 0 {
							return int32(0)
						} else {
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							v63 = v61 + v62
							v64 = int32(39)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))) = uint8(v64)
							v67 = v63 + int32(1)
							v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4)))
							switch v70 + int32(2) {
							case 0, 1:
								v110 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v110)
								v115 = int32(0)
							case 2:
								v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 2))))
								v75 = int32(45)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 1))) = uint8(v75)
								v77 = int32(100)
								v78 = base.I32_div_u_s(v74, v77)
								v81 = int32(1)
								v83 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78&int32(255)<<(uint(v81)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 2))) = uint16(v83)
								v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v74-v78*v77)&int32(65535)<<(uint(v81)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 2, 2))) = uint16(v92)
								v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 7, 1))) = uint8(v75)
								v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94<<(uint(v81)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 5, 2))) = uint16(v99)
								v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 1))))
								v102 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 10, 1))) = uint8(v102)
								v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101<<(uint(v81)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 2))) = uint16(v106)
								v115 = int32(10)
							case 3:
								v73 = F_my_datetime_to_str(m, v47, v67, v68)
								mBase = m.M
								v115 = v73
							case 4:
								v109 = F_my_time_to_str(m, v47, v67, v68)
								mBase = m.M
								v115 = v109
							default:
								v115 = int32(0)
							}
							v117 = int32(39)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v67)), 0, 1))) = uint8(v117)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v115 + v61 + int32(2)
							v142 = l2
							return v142
						}
					default:
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						v63 = v61 + v62
						v64 = int32(39)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))) = uint8(v64)
						v67 = v63 + int32(1)
						v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4)))
						switch v70 + int32(2) {
						case 0, 1:
							v110 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v110)
							v115 = int32(0)
						case 2:
							v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 2))))
							v75 = int32(45)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 1))) = uint8(v75)
							v77 = int32(100)
							v78 = base.I32_div_u_s(v74, v77)
							v81 = int32(1)
							v83 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78&int32(255)<<(uint(v81)%32))), 16019760, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 2))) = uint16(v83)
							v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v74-v78*v77)&int32(65535)<<(uint(v81)%32))), 16019760, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 2, 2))) = uint16(v92)
							v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 7, 1))) = uint8(v75)
							v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94<<(uint(v81)%32))), 16019760, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 5, 2))) = uint16(v99)
							v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 1))))
							v102 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 10, 1))) = uint8(v102)
							v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101<<(uint(v81)%32))), 16019760, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 2))) = uint16(v106)
							v115 = int32(10)
						case 3:
							v73 = F_my_datetime_to_str(m, v47, v67, v68)
							mBase = m.M
							v115 = v73
						case 4:
							v109 = F_my_time_to_str(m, v47, v67, v68)
							mBase = m.M
							v115 = v109
						default:
							v115 = int32(0)
						}
						v117 = int32(39)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v67)), 0, 1))) = uint8(v117)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v115 + v61 + int32(2)
						v142 = l2
						return v142
					}
				}
			}
		}
	}
}

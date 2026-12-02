package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN45Lex_exact_charset_extended_collation_attrs_st21merge_exact_collationERK19Lex_exact_collation(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v72 int32
	_ = v72
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(48)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	switch v10 {
	case 0:
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(2)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v11
		v72 = int32(0)
		m.G0 = v8 + int32(48)
		return v72
	case 1:
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v16 = int32(16)
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v16)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v16)), 0, 4)))
		if v18 != v22 {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v24
			F_my_error(m, int32(1253), int32(0), v8)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				v72 = int32(1)
				m.G0 = v8 + int32(48)
				return v72
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(3)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v19
			v72 = int32(0)
			m.G0 = v8 + int32(48)
			return v72
		}
	case 2, 3:
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		if v37 == v38 {
			v72 = v3
			m.G0 = v8 + int32(48)
			return v72
		} else {
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4))) = v41
			v43 = int32(8926057)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v43
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v40
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v43
			F_my_error(m, int32(1302), int32(0), v8+int32(16))
			mBase = m.M
			v53 = m.ExcPending
			if v53 != 0 {
				return int32(0)
			} else {
				v72 = int32(1)
				m.G0 = v8 + int32(48)
				return v72
			}
		}
	case 4:
		v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 4))) = v55
		v57 = int32(1)
		v61 = F__ZNK19Lex_exact_collation41raise_if_conflicts_with_context_collationERK21Lex_context_collationb(m, l1, v8+int32(44), v57)
		mBase = m.M
		v62 = m.ExcPending
		if v62 != 0 {
			return int32(0)
		} else {
			if v61 != 0 {
				v72 = v57
			} else {
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(2)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v63
				v72 = int32(0)
			}
			m.G0 = v8 + int32(48)
			return v72
		}
	default:
		v72 = v3
		m.G0 = v8 + int32(48)
		return v72
	}
}
func F__ZN48Lex_extended_charset_extended_collation_attrs_st19merge_exact_charsetEP8Sql_usedRK24Charset_collation_map_stRK17Lex_exact_charset(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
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
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	v5 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v7 == v5 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(2)
	} else {
	}
	v12 = m.G0
	v14 = v12 + int32(-64)
	m.G0 = v14
	v17 = l0 + int32(4)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	switch v18 {
	case 0:
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v19
		v115 = v5
		m.G0 = v14 - int32(-64)
		return v115
	case 1:
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		if v23 == v24 {
			v115 = v5
			m.G0 = v14 - int32(-64)
			return v115
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v27
			v29 = int32(8925366)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v29
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v29
			F_my_error(m, int32(1302), int32(0), v14)
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return int32(0)
			} else {
				v115 = int32(1)
				m.G0 = v14 - int32(-64)
				return v115
			}
		}
	case 2:
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		v42 = int32(16)
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v42)), 0, 4)))
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v42)), 0, 4)))
		if v44 != v48 {
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v44
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v50
			F_my_error(m, int32(1253), int32(0), v12+int32(-48))
			mBase = m.M
			v58 = m.ExcPending
			if v58 != 0 {
				return int32(0)
			} else {
				v115 = int32(1)
				m.G0 = v14 - int32(-64)
				return v115
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = int32(3)
			v115 = v5
			m.G0 = v14 - int32(-64)
			return v115
		}
	case 3:
		v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		v63 = int32(16)
		v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+v63)), 0, 4)))
		v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v63)), 0, 4)))
		if v65 == v69 {
			v115 = v5
			m.G0 = v14 - int32(-64)
			return v115
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 4))) = v69
			v72 = int32(8925366)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4))) = v72
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4))) = v65
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = v72
			F_my_error(m, int32(1302), int32(0), v12+int32(-32))
			mBase = m.M
			v82 = m.ExcPending
			if v82 != 0 {
				return int32(0)
			} else {
				v115 = int32(1)
				m.G0 = v14 - int32(-64)
				return v115
			}
		}
	case 4:
		v84 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 1))) = uint8(v84)
		v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 4))) = v86
		v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4))) = v88
		v94 = F__ZN38Lex_exact_charset_opt_extended_collate32merge_context_collation_overrideEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation(m, v12+int32(-8), l1, l2, v12+int32(-12))
		mBase = m.M
		v95 = m.ExcPending
		if v95 != 0 {
			return int32(0)
		} else {
			if v94 != 0 {
				v115 = v94
				m.G0 = v14 - int32(-64)
				return v115
			} else {
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 4)))
				v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 1))))
				if v98 != 0 {
					v108 = int32(3)
					v109 = v97
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v108
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v109
					v115 = v94
					m.G0 = v14 - int32(-64)
					return v115
				} else {
					v99 = int32(1)
					v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 12, 1))))
					if v100&int32(32) != 0 {
						v108 = v99
						v109 = v97
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v108
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v109
						v115 = v94
						m.G0 = v14 - int32(-64)
						return v115
					} else {
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 16, 4)))
						v106 = F_get_charset_by_csname(m, v103, int32(32), int32(16))
						mBase = m.M
						v107 = m.ExcPending
						if v107 != 0 {
							return int32(0)
						} else {
							v108 = v99
							v109 = v106
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v108
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v109
							v115 = v94
							m.G0 = v14 - int32(-64)
							return v115
						}
					}
				}
			}
		}
	default:
		v115 = v5
		m.G0 = v14 - int32(-64)
		return v115
	}
}
func F__ZN4Item12is_expensiveEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int64
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 75, 1))))
	if v8 < int32(0) {
		v11 = int64(4294967776)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = v11
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 408, 4)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8))) = v11
		v17 = int32(0)
		v19 = m.T0[v14].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v6, v17, v17)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 75, 1))) = uint8(v19)
			v24 = v19
			m.G0 = v6 + int32(16)
			return base.B2i32(v24 != int32(0))
		}
	} else {
		v24 = v8
		m.G0 = v6 + int32(16)
		return base.B2i32(v24 != int32(0))
	}
}
func F__ZN4Item16val_int_from_strEPi(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v24 int32
	_ = v24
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
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int64
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int64
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int64
	_ = v91
	var v95 int64
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(832)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 8))) = int64(3289944949502)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 2))) = uint16(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = v9 - int32(-64)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 148, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32, int32) int32)(m, l0, v9+int32(40))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		v68 = int32(m.ExcTag)
		v69 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v9
		v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))))
		if v72 == int32(1) {
			v75 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))) = uint8(v75)
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
			F_my_free(m, v77)
			mBase = m.M
			v79 = m.ExcPending
			if v79 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v87 = m.ExcPending
				if v87 != 0 {
					return int64(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v68)
					m.ExcVals[0] = uint64(v69)
					m.ExcPending = 1
				}
				return int64(0)
			}
		} else {
			{
				m.ExcTag = uint32(v68)
				m.ExcVals[0] = uint64(v69)
				m.ExcPending = 1
			}
			return int64(0)
		}
	} else {
		if v26 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
			v95 = int64(0)
			v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))))
			if v96 == int32(1) {
				v99 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))) = uint8(v99)
				v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
				F_my_free(m, v101)
				mBase = m.M
				v103 = m.ExcPending
				if v103 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v109 = m.ExcPending
					if v109 != 0 {
						return int64(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v9 + int32(832)
					return v95
				}
			} else {
				m.G0 = v9 + int32(832)
				return v95
			}
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v34 + v35
			v39 = v9 + int32(16)
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 104, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 76, 4)))
			v46 = m.T0[v45].(func(*base.Module, int32, int32, int32, int32) int64)(m, v33, v34, v39, v39|int32(4))
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				v68 = int32(m.ExcTag)
				v69 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))))
				if v72 == int32(1) {
					v75 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))) = uint8(v75)
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
					F_my_free(m, v77)
					mBase = m.M
					v79 = m.ExcPending
					if v79 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v87 = m.ExcPending
						if v87 != 0 {
							return int64(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v68)
							m.ExcVals[0] = uint64(v69)
							m.ExcPending = 1
						}
						return int64(0)
					}
				} else {
					{
						m.ExcTag = uint32(v68)
						m.ExcVals[0] = uint64(v69)
						m.ExcPending = 1
					}
					return int64(0)
				}
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 8))) = v46
				v49 = int32(257)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 830, 2))) = uint16(v49)
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
				v52 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 1))) = uint8(base.B2i32(v52 < v51))
				v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 830, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 14, 2))) = uint16(v55)
				F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m(m, v9+int32(16), v52, v9+int32(14), int32(8744223), v33, v34, v35)
				mBase = m.M
				v64 = m.ExcPending
				if v64 != 0 {
					v68 = int32(m.ExcTag)
					v69 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))))
					if v72 == int32(1) {
						v75 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))) = uint8(v75)
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
						F_my_free(m, v77)
						mBase = m.M
						v79 = m.ExcPending
						if v79 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v87 = m.ExcPending
							if v87 != 0 {
								return int64(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v68)
								m.ExcVals[0] = uint64(v69)
								m.ExcPending = 1
							}
							return int64(0)
						}
					} else {
						{
							m.ExcTag = uint32(v68)
							m.ExcVals[0] = uint64(v69)
							m.ExcPending = 1
						}
						return int64(0)
					}
				} else {
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v89
					v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 8)))
					v95 = v91
					v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))))
					if v96 == int32(1) {
						v99 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))) = uint8(v99)
						v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
						F_my_free(m, v101)
						mBase = m.M
						v103 = m.ExcPending
						if v103 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v109 = m.ExcPending
							if v109 != 0 {
								return int64(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v9 + int32(832)
							return v95
						}
					} else {
						m.G0 = v9 + int32(832)
						return v95
					}
				}
			}
		}
	}
}
func F__ZN4Item17get_date_from_intEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v13 int64
	_ = v13
	var v16 int32
	_ = v16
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
	var v50 int32
	_ = v50
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32) int64)(m, l0)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = v13
		v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 1))) = uint8(v18)
		v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v21 == int32(0) {
			v24 = int32(0)
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 396, 4)))
			v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 112, 4)))
				v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, v27)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					if v31 != 0 {
						v36 = v24
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
						v36 = v35
					}
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 396, 4)))
					v39 = m.T0[v38].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return int32(0)
					} else {
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 112, 4)))
						v43 = m.T0[v42].(func(*base.Module, int32) int32)(m, v39)
						mBase = m.M
						v44 = m.ExcPending
						if v44 != 0 {
							return int32(0)
						} else {
							if v43 != 0 {
								v46 = v24
							} else {
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
								v46 = v45
							}
							v47 = F__Z25int_to_datetime_with_warnP3THDRK15Longlong_hybridP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc(m, l1, v9, l2, l3, v36, v46)
							mBase = m.M
							v48 = m.ExcPending
							if v48 != 0 {
								return int32(0)
							} else {
								v50 = v47
								m.G0 = v9 + int32(16)
								return v50
							}
						}
					}
				}
			}
		} else {
			v50 = int32(1)
			m.G0 = v9 + int32(16)
			return v50
		}
	}
}
func F__ZN4Item18datetime_precisionEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v23 int32
	_ = v23
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 284, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 != 0 {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 4)))
			v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return int32(0)
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 260, 4)))
				v16 = m.T0[v15].(func(*base.Module, int32, int32, int32) int32)(m, v12, l1, l0)
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					return int32(0)
				} else {
					return v16
				}
			}
		} else {
			v19 = int32(6)
			v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
			if base.Ui32(v19) <= base.Ui32(v20) {
				v23 = v19
			} else {
				v23 = v20
			}
			return v23
		}
	}
}
func F__ZN4Item19val_string_from_intEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v10 int32
	_ = v10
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
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 132, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int64)(m, l0)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v11 != 0 {
			v16 = int32(0)
			return v16
		} else {
			v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
			v14 = F__ZN6String7set_intExbPK15charset_info_st(m, l1, v7, v12, int32(18519836))
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				v16 = l1
				return v16
			}
		}
	}
}
func F__ZN4Item20get_date_from_stringEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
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
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v104 int64
	_ = v104
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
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
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	v5 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(608)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 572, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 576, 2))) = uint16(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 564, 8))) = int64(115964116992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 560, 4))) = v12 + int32(578)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 396, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		v103 = int32(m.ExcTag)
		v104 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v12
		v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 576, 1))))
		if v107 == int32(1) {
			v110 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 576, 1))) = uint8(v110)
			v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 560, 4)))
			F_my_free(m, v112)
			mBase = m.M
			v114 = m.ExcPending
			if v114 != 0 {
				m.ExcPending = 0
				m.G0 = v12
				F__ZSt9terminatev(m)
				mBase = m.M
				v122 = m.ExcPending
				if v122 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v103)
					m.ExcVals[0] = uint64(v104)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v103)
				m.ExcVals[0] = uint64(v104)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 112, 4)))
		v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, v27)
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			v103 = int32(m.ExcTag)
			v104 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v12
			v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 576, 1))))
			if v107 == int32(1) {
				v110 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 576, 1))) = uint8(v110)
				v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 560, 4)))
				F_my_free(m, v112)
				mBase = m.M
				v114 = m.ExcPending
				if v114 != 0 {
					m.ExcPending = 0
					m.G0 = v12
					F__ZSt9terminatev(m)
					mBase = m.M
					v122 = m.ExcPending
					if v122 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v103)
						m.ExcVals[0] = uint64(v104)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				{
					m.ExcTag = uint32(v103)
					m.ExcVals[0] = uint64(v104)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			if v31 != 0 {
				v43 = v5
				v44 = int32(0)
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
				if v35 == int32(0) {
					v43 = v5
					v44 = int32(0)
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 344, 4)))
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 352, 4)))
					v43 = v38
					v44 = v39
				}
			}
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 396, 4)))
			v47 = m.T0[v46].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v48 = m.ExcPending
			if v48 != 0 {
				v103 = int32(m.ExcTag)
				v104 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v12
				v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 576, 1))))
				if v107 == int32(1) {
					v110 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 576, 1))) = uint8(v110)
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 560, 4)))
					F_my_free(m, v112)
					mBase = m.M
					v114 = m.ExcPending
					if v114 != 0 {
						m.ExcPending = 0
						m.G0 = v12
						F__ZSt9terminatev(m)
						mBase = m.M
						v122 = m.ExcPending
						if v122 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v103)
							m.ExcVals[0] = uint64(v104)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v103)
						m.ExcVals[0] = uint64(v104)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 112, 4)))
				v51 = m.T0[v50].(func(*base.Module, int32) int32)(m, v47)
				mBase = m.M
				v52 = m.ExcPending
				if v52 != 0 {
					v103 = int32(m.ExcTag)
					v104 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 576, 1))))
					if v107 == int32(1) {
						v110 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 576, 1))) = uint8(v110)
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 560, 4)))
						F_my_free(m, v112)
						mBase = m.M
						v114 = m.ExcPending
						if v114 != 0 {
							m.ExcPending = 0
							m.G0 = v12
							F__ZSt9terminatev(m)
							mBase = m.M
							v122 = m.ExcPending
							if v122 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v103)
								m.ExcVals[0] = uint64(v104)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v103)
							m.ExcVals[0] = uint64(v104)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v53 = int32(0)
					if v51 == v53 {
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
						v57 = v56
					} else {
						v57 = v53
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 552, 4))) = l3
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 548, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 544, 4))) = v57
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 540, 4))) = v44
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 536, 4))) = v43
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 532, 4))) = l1
					v64 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 528, 4))) = v64
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 520, 8))) = int64(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 1))) = uint8(v64)
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 148, 4)))
					v74 = m.T0[v73].(func(*base.Module, int32, int32) int32)(m, l0, v12+int32(556))
					mBase = m.M
					v75 = m.ExcPending
					if v75 != 0 {
						v89 = int32(m.ExcTag)
						v90 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						F__ZN8Temporal9Warn_pushD2Ev(m, v12+int32(8))
						mBase = m.M
						v96 = m.ExcPending
						if v96 != 0 {
						} else {
							{
								m.ExcTag = uint32(v89)
								m.ExcVals[0] = uint64(v90)
								m.ExcPending = 1
							}
						}
						v103 = int32(m.ExcTag)
						v104 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 576, 1))))
						if v107 == int32(1) {
							v110 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 576, 1))) = uint8(v110)
							v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 560, 4)))
							F_my_free(m, v112)
							mBase = m.M
							v114 = m.ExcPending
							if v114 != 0 {
								m.ExcPending = 0
								m.G0 = v12
								F__ZSt9terminatev(m)
								mBase = m.M
								v122 = m.ExcPending
								if v122 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v103)
									m.ExcVals[0] = uint64(v104)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v103)
								m.ExcVals[0] = uint64(v104)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						if v74 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(-2)
							v173 = int32(1)
							v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 576, 1))))
							if v181 == int32(1) {
								v184 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 576, 1))) = uint8(v184)
								v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 560, 4)))
								F_my_free(m, v186)
								mBase = m.M
								v188 = m.ExcPending
								if v188 != 0 {
									m.ExcPending = 0
									m.G0 = v12
									F__ZSt9terminatev(m)
									mBase = m.M
									v194 = m.ExcPending
									if v194 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v12 + int32(608)
									return v173
								}
							} else {
								m.G0 = v12 + int32(608)
								return v173
							}
						} else {
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
							F__ZN8Temporal13make_from_strEP3THDPNS_4WarnEPKcmPK15charset_info_st11date_mode_t(m, l2, l1, v12+int32(8), v83, v84, v85, l3)
							mBase = m.M
							v87 = m.ExcPending
							if v87 != 0 {
								v89 = int32(m.ExcTag)
								v90 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								F__ZN8Temporal9Warn_pushD2Ev(m, v12+int32(8))
								mBase = m.M
								v96 = m.ExcPending
								if v96 != 0 {
								} else {
									{
										m.ExcTag = uint32(v89)
										m.ExcVals[0] = uint64(v90)
										m.ExcPending = 1
									}
								}
								v103 = int32(m.ExcTag)
								v104 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 576, 1))))
								if v107 == int32(1) {
									v110 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 576, 1))) = uint8(v110)
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 560, 4)))
									F_my_free(m, v112)
									mBase = m.M
									v114 = m.ExcPending
									if v114 != 0 {
										m.ExcPending = 0
										m.G0 = v12
										F__ZSt9terminatev(m)
										mBase = m.M
										v122 = m.ExcPending
										if v122 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v103)
											m.ExcVals[0] = uint64(v104)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v103)
										m.ExcVals[0] = uint64(v104)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
								v126 = base.B2i32(v124 == int32(-2))
								v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 520, 4)))
								if v127 == int32(0) {
									v173 = v126
									v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 576, 1))))
									if v181 == int32(1) {
										v184 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 576, 1))) = uint8(v184)
										v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 560, 4)))
										F_my_free(m, v186)
										mBase = m.M
										v188 = m.ExcPending
										if v188 != 0 {
											m.ExcPending = 0
											m.G0 = v12
											F__ZSt9terminatev(m)
											mBase = m.M
											v194 = m.ExcPending
											if v194 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v12 + int32(608)
											return v173
										}
									} else {
										m.G0 = v12 + int32(608)
										return v173
									}
								} else {
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 544, 4)))
									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 540, 4)))
									v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 536, 4)))
									v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 532, 4)))
									v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 548, 4)))
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 32, 4)))
									if int32(0) <= v135 {
										if v135 == int32(2) {
											v142 = int32(8635950)
										} else {
											v142 = int32(8634776)
										}
										if v135 != 0 {
											v144 = v142
										} else {
											v144 = int32(8623518)
										}
										v160 = v144
									} else {
										v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 552, 4)))
										v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458960, 0, 4)))
										v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458956, 0, 4)))
										if v146&(v148|v150) != 0 {
											v160 = int32(8577805)
										} else {
											v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458952, 0, 4)))
											if v156&v146 != 0 {
												v158 = int32(8635950)
											} else {
												v158 = int32(8634776)
											}
											v160 = v158
										}
									}
									F__ZN8Temporal24push_conversion_warningsEP3THDbiPKcS3_S3_S3_S3_(m, v133, int32(base.Ui32(v135)>>(uint(int32(31))%32)), v127, v160, v132, v131, v130, v12+int32(8))
									mBase = m.M
									v166 = m.ExcPending
									if v166 != 0 {
										m.ExcPending = 0
										m.G0 = v12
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
										v173 = v126
										v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 576, 1))))
										if v181 == int32(1) {
											v184 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 576, 1))) = uint8(v184)
											v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 560, 4)))
											F_my_free(m, v186)
											mBase = m.M
											v188 = m.ExcPending
											if v188 != 0 {
												m.ExcPending = 0
												m.G0 = v12
												F__ZSt9terminatev(m)
												mBase = m.M
												v194 = m.ExcPending
												if v194 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												m.G0 = v12 + int32(608)
												return v173
											}
										} else {
											m.G0 = v12 + int32(608)
											return v173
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
func F__ZN4Item22safe_charset_converterEP3THDPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	v5 = m.G0
	v6 = int32(1)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v7 == l2 {
		v27 = int32(0)
		if v7 != int32(18519724) {
			v42 = v27
		} else {
			if l2 == int32(18519724) {
				v42 = v27
			} else {
				v32 = int32(1)
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
				if base.Ui32(int32(2)) < base.Ui32(v33) {
					v42 = v32
				} else {
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 88, 4)))
					if v33 != v36 {
						v42 = v32
					} else {
						v38 = base.I32_rem_u_s(v6, v33)
						v42 = base.B2i32(v38 != int32(0))
					}
				}
			}
		}
	} else {
		if l2 == int32(0) {
			v27 = int32(0)
			if v7 != int32(18519724) {
				v42 = v27
			} else {
				if l2 == int32(18519724) {
					v42 = v27
				} else {
					v32 = int32(1)
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
					if base.Ui32(int32(2)) < base.Ui32(v33) {
						v42 = v32
					} else {
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 88, 4)))
						if v33 != v36 {
							v42 = v32
						} else {
							v38 = base.I32_rem_u_s(v6, v33)
							v42 = base.B2i32(v38 != int32(0))
						}
					}
				}
			}
		} else {
			if l2 == int32(18519724) {
				v27 = int32(0)
				if v7 != int32(18519724) {
					v42 = v27
				} else {
					if l2 == int32(18519724) {
						v42 = v27
					} else {
						v32 = int32(1)
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
						if base.Ui32(int32(2)) < base.Ui32(v33) {
							v42 = v32
						} else {
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 88, 4)))
							if v33 != v36 {
								v42 = v32
							} else {
								v38 = base.I32_rem_u_s(v6, v33)
								v42 = base.B2i32(v38 != int32(0))
							}
						}
					}
				}
			} else {
				v14 = int32(16)
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+v14)), 0, 4)))
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v14)), 0, 4)))
				if v16 == v19 {
					v27 = int32(0)
					if v7 != int32(18519724) {
						v42 = v27
					} else {
						if l2 == int32(18519724) {
							v42 = v27
						} else {
							v32 = int32(1)
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
							if base.Ui32(int32(2)) < base.Ui32(v33) {
								v42 = v32
							} else {
								v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 88, 4)))
								if v33 != v36 {
									v42 = v32
								} else {
									v38 = base.I32_rem_u_s(v6, v33)
									v42 = base.B2i32(v38 != int32(0))
								}
							}
						}
					}
				} else {
					v21 = int32(1)
					if v7 != int32(18519724) {
						v42 = v21
					} else {
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
						v25 = base.I32_rem_u_s(v6, v24)
						if v25 != 0 {
							v42 = v21
						} else {
							v27 = int32(0)
							if v7 != int32(18519724) {
								v42 = v27
							} else {
								if l2 == int32(18519724) {
									v42 = v27
								} else {
									v32 = int32(1)
									v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
									if base.Ui32(int32(2)) < base.Ui32(v33) {
										v42 = v32
									} else {
										v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 88, 4)))
										if v33 != v36 {
											v42 = v32
										} else {
											v38 = base.I32_rem_u_s(v6, v33)
											v42 = base.B2i32(v38 != int32(0))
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
	if v42 == int32(0) {
		v81 = l0
		return v81
	} else {
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		if v45 != int32(7) {
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v62 = F_alloc_root(m, v60, int32(160))
			mBase = m.M
			v63 = m.ExcPending
			if v63 != 0 {
				m.ExcPending = 0
				m.G0 = v5
				F__ZSt9terminatev(m)
				mBase = m.M
				v71 = m.ExcPending
				if v71 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v62 == int32(0) {
					return int32(0)
				} else {
					v76 = F__ZN22Item_func_conv_charsetC2EP3THDP4ItemPK15charset_info_stb(m, v62, l1, l0, l2)
					mBase = m.M
					v77 = m.ExcPending
					if v77 != 0 {
						return int32(0)
					} else {
						v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 156, 1))))
						if v79 != 0 {
							v80 = v76
						} else {
							v80 = int32(0)
						}
						v81 = v80
						return v81
					}
				}
			}
		} else {
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			if v48&int32(-224) != 0 {
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v62 = F_alloc_root(m, v60, int32(160))
				mBase = m.M
				v63 = m.ExcPending
				if v63 != 0 {
					m.ExcPending = 0
					m.G0 = v5
					F__ZSt9terminatev(m)
					mBase = m.M
					v71 = m.ExcPending
					if v71 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v62 == int32(0) {
						return int32(0)
					} else {
						v76 = F__ZN22Item_func_conv_charsetC2EP3THDP4ItemPK15charset_info_stb(m, v62, l1, l0, l2)
						mBase = m.M
						v77 = m.ExcPending
						if v77 != 0 {
							return int32(0)
						} else {
							v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 156, 1))))
							if v79 != 0 {
								v80 = v76
							} else {
								v80 = int32(0)
							}
							v81 = v80
							return v81
						}
					}
				}
			} else {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 13, 1))))
				if v52&int32(32) != 0 {
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v62 = F_alloc_root(m, v60, int32(160))
					mBase = m.M
					v63 = m.ExcPending
					if v63 != 0 {
						m.ExcPending = 0
						m.G0 = v5
						F__ZSt9terminatev(m)
						mBase = m.M
						v71 = m.ExcPending
						if v71 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v62 == int32(0) {
							return int32(0)
						} else {
							v76 = F__ZN22Item_func_conv_charsetC2EP3THDP4ItemPK15charset_info_stb(m, v62, l1, l0, l2)
							mBase = m.M
							v77 = m.ExcPending
							if v77 != 0 {
								return int32(0)
							} else {
								v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 156, 1))))
								if v79 != 0 {
									v80 = v76
								} else {
									v80 = int32(0)
								}
								v81 = v80
								return v81
							}
						}
					}
				} else {
					v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 13, 1))))
					if v55&int32(32) == int32(0) {
						v81 = l0
						return v81
					} else {
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
						v62 = F_alloc_root(m, v60, int32(160))
						mBase = m.M
						v63 = m.ExcPending
						if v63 != 0 {
							m.ExcPending = 0
							m.G0 = v5
							F__ZSt9terminatev(m)
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v62 == int32(0) {
								return int32(0)
							} else {
								v76 = F__ZN22Item_func_conv_charsetC2EP3THDP4ItemPK15charset_info_stb(m, v62, l1, l0, l2)
								mBase = m.M
								v77 = m.ExcPending
								if v77 != 0 {
									return int32(0)
								} else {
									v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 156, 1))))
									if v79 != 0 {
										v80 = v76
									} else {
										v80 = int32(0)
									}
									v81 = v80
									return v81
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN4Item23const_charset_converterEP3THDPK15charset_info_stbRK17Lex_ident_routine(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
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
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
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
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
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
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v256 int64
	_ = v256
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v375 int32
	_ = v375
	var v381 int32
	_ = v381
	var v388 int32
	_ = v388
	var v389 int64
	_ = v389
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v407 int32
	_ = v407
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v422 int32
	_ = v422
	var v429, v429__h uint64
	_, _ = v429, v429__h
	var v436 int32
	_ = v436
	var v442 int32
	_ = v442
	var v445 int64
	_ = v445
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v460 int32
	_ = v460
	var v468 int32
	_ = v468
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v484 int32
	_ = v484
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v504 int32
	_ = v504
	v5 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(128)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 2))) = uint16(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 8))) = int64(274877906944)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v12 + int32(50)
	goto L3
L1:
	;
	v491 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 1))))
	if v491 == int32(1) {
		goto L122
	} else {
		goto L123
	}
L2:
	;
	if v35 == int32(0) {
		goto L110
	} else {
		goto L111
	}
L3:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 148, 4)))
	v29 = m.T0[v28].(func(*base.Module, int32, int32) int32)(m, l0, v12+int32(28))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v388 = int32(m.ExcTag)
	v389 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 1))))
	if v392 == int32(1) {
		goto L101
	} else {
		goto L102
	}
L6:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v29 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	goto L10
L8:
	;
	goto L9
L9:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v44 == l2 {
		goto L19
	} else {
		goto L20
	}
L10:
	;
	v35 = F_alloc_root(m, v31, int32(84))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L5
	} else {
		goto L14
	}
L13:
	;
	goto L2
L14:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L15:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v215 != 0 {
		goto L58
	} else {
		goto L59
	}
L16:
	;
	if l2 == int32(18519724) {
		v484 = l0
		goto L1
	} else {
		goto L37
	}
L17:
	;
	if v79 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L18:
	;
	goto L17
L19:
	;
	v64 = int32(0)
	if v44 != int32(18519724) {
		v79 = v64
		goto L18
	} else {
		goto L26
	}
L20:
	;
	if l2 == int32(0) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	if l2 == int32(18519724) {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	v51 = int32(16)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v51)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v51)), 0, 4)))
	if v53 == v56 {
		goto L19
	} else {
		goto L23
	}
L23:
	;
	v58 = int32(1)
	if v44 != int32(18519724) {
		v79 = v58
		goto L18
	} else {
		goto L24
	}
L24:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v62 = base.I32_rem_u_s(v43, v61)
	if v62 != 0 {
		v79 = v58
		goto L18
	} else {
		goto L25
	}
L25:
	;
	goto L19
L26:
	;
	if l2 == int32(18519724) {
		v79 = v64
		goto L18
	} else {
		goto L27
	}
L27:
	;
	v69 = int32(1)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	if base.Ui32(int32(2)) < base.Ui32(v70) {
		v79 = v69
		goto L18
	} else {
		goto L28
	}
L28:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 88, 4)))
	if v70 != v73 {
		v79 = v69
		goto L18
	} else {
		goto L29
	}
L29:
	;
	v75 = base.I32_rem_u_s(v43, v70)
	v79 = base.B2i32(v75 != int32(0))
	goto L18
L30:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v96 = v82
	goto L16
L31:
	;
	goto L32
L32:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v83 != int32(7) {
		goto L15
	} else {
		goto L33
	}
L33:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v86&int32(-224) != 0 {
		goto L15
	} else {
		goto L34
	}
L34:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 13, 1))))
	if v90&int32(32) != 0 {
		goto L15
	} else {
		goto L35
	}
L35:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 13, 1))))
	if v93&int32(32) != 0 {
		goto L15
	} else {
		goto L36
	}
L36:
	;
	v96 = v89
	goto L16
L37:
	;
	if v96 != int32(18519724) {
		v484 = l0
		goto L1
	} else {
		goto L38
	}
L38:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 104, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 92, 4)))
	v109 = m.T0[v108].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v101, v102, v102+v103, v103, v12+int32(116))
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L5
	} else {
		goto L39
	}
L39:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 116, 4)))
	v112 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v112)
	v114 = v111 - v102
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	if base.Ui32(v115) <= base.Ui32(v114) {
		v484 = l0
		goto L1
	} else {
		goto L40
	}
L40:
	;
	v117 = m.G1
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+int32(372))), 0, 4)))
	goto L41
L41:
	;
	v122 = v12 + int32(116)
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	v124 = v123 + v114
	v125 = int32(3)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	v127 = v126 - v114
	if base.Ui32(v125) <= base.Ui32(v127) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v130 = v125
	goto L44
L43:
	;
	v130 = v127
	goto L44
L44:
	;
	if v130 == int32(0) {
		v198 = v122
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v204
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v12 + int32(116)
	v209 = int32(0)
	F_my_error(m, int32(1300), v209, v12)
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L5
	} else {
		goto L55
	}
L46:
	;
	v202 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 1))) = uint8(v202)
	goto L45
L47:
	;
	if v130&int32(1) != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v136)>>(uint(int32(4))%32)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))) = uint8(v139)
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141&int32(15)+int32(9690384))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 1, 1))) = uint8(v146)
	v152 = v12 + int32(118)
	v153 = v124 + int32(1)
	goto L50
L49:
	;
	v152 = v122
	v153 = v124
	goto L50
L50:
	;
	if v130 == int32(1) {
		v198 = v152
		goto L46
	} else {
		goto L51
	}
L51:
	;
	v157 = v152
	v160 = v153
	goto L52
L52:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
	v162 = int32(4)
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v161)>>(uint(v162)%32)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))) = uint8(v164)
	v166 = int32(1)
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
	v169 = int32(15)
	v171 = int32(9690384)
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168&v169+v171)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+v166)), 0, 1))) = uint8(v173)
	v175 = int32(2)
	v178 = v160 + v166
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 1))))
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v179)>>(uint(v162)%32)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+v175)), 0, 1))) = uint8(v182)
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 1))))
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186&v169+v171)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(3))), 0, 1))) = uint8(v191)
	v194 = v157 + v162
	v196 = v160 + v175
	if v196 != v124+v130 {
		v157 = v194
		v160 = v196
		goto L52
	} else {
		goto L54
	}
L53:
	;
	v198 = v194
	goto L46
L54:
	;
	goto L53
L55:
	;
	v484 = v209
	goto L1
L56:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
	if v260 != 0 {
		goto L79
	} else {
		goto L80
	}
L57:
	;
	if v217 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L58:
	;
	goto L61
L59:
	;
	goto L60
L60:
	;
	goto L66
L61:
	;
	v217 = F_alloc_root(m, v31, int32(92))
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L5
	} else {
		goto L65
	}
L64:
	;
	goto L57
L65:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L66:
	;
	v226 = F_alloc_root(m, v31, int32(84))
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	if v226 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L68:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L5
	} else {
		goto L70
	}
L69:
	;
	goto L67
L70:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L71:
	;
	v484 = int32(0)
	goto L1
L72:
	;
	goto L73
L73:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v241 = F__ZN11Item_stringC2EP3THDPK6StringPK15charset_info_stPj10Derivation17enum_repertoire_t(m, v226, l1, v29, l2, v12+int32(24), v239, v240)
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L5
	} else {
		goto L74
	}
L74:
	;
	v258 = v241
	goto L56
L75:
	;
	v484 = int32(0)
	goto L1
L76:
	;
	goto L77
L77:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v250 = F__ZN11Item_stringC2EP3THDPK6StringPK15charset_info_stPj10Derivation17enum_repertoire_t(m, v217, l1, v29, l2, v12+int32(24), v248, v249)
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L5
	} else {
		goto L78
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 80, 4))) = int32(16315248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4))) = int32(16314368)
	v256 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 84, 8))) = v256
	v258 = v250
	goto L56
L79:
	;
	v484 = int32(0)
	goto L1
L80:
	;
	goto L81
L81:
	;
	if l2 == int32(18519724) {
		v484 = v258
		goto L1
	} else {
		goto L82
	}
L82:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	if v264 != int32(18519724) {
		v484 = v258
		goto L1
	} else {
		goto L83
	}
L83:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 28, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 32, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 36, 4)))
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 104, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 92, 4)))
	v275 = m.T0[v274].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v267, v268, v268+v269, v269, v12+int32(116))
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L5
	} else {
		goto L84
	}
L84:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 116, 4)))
	v278 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 74, 1))) = uint8(v278)
	v280 = v277 - v268
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 36, 4)))
	if base.Ui32(v281) <= base.Ui32(v280) {
		v484 = v258
		goto L1
	} else {
		goto L85
	}
L85:
	;
	v283 = m.G1
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283+int32(372))), 0, 4)))
	goto L86
L86:
	;
	v288 = v12 + int32(116)
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 32, 4)))
	v290 = v289 + v280
	v291 = int32(3)
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 36, 4)))
	v293 = v292 - v280
	if base.Ui32(v291) <= base.Ui32(v293) {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v296 = v291
	goto L89
L88:
	;
	v296 = v293
	goto L89
L89:
	;
	if v296 == int32(0) {
		v364 = v288
		goto L91
	} else {
		goto L92
	}
L90:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v370
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v12 + int32(116)
	v375 = int32(0)
	F_my_error(m, int32(1300), v375, v12+int32(16))
	mBase = m.M
	v381 = m.ExcPending
	if v381 != 0 {
		goto L5
	} else {
		goto L100
	}
L91:
	;
	v368 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 1))) = uint8(v368)
	goto L90
L92:
	;
	if v296&int32(1) != 0 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 1))))
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v302)>>(uint(int32(4))%32)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))) = uint8(v305)
	v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 1))))
	v312 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307&int32(15)+int32(9690384))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 1, 1))) = uint8(v312)
	v318 = v12 + int32(118)
	v319 = v290 + int32(1)
	goto L95
L94:
	;
	v318 = v288
	v319 = v290
	goto L95
L95:
	;
	if v296 == int32(1) {
		v364 = v318
		goto L91
	} else {
		goto L96
	}
L96:
	;
	v323 = v318
	v326 = v319
	goto L97
L97:
	;
	v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 1))))
	v328 = int32(4)
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v327)>>(uint(v328)%32)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 1))) = uint8(v330)
	v332 = int32(1)
	v334 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 1))))
	v335 = int32(15)
	v337 = int32(9690384)
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334&v335+v337)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323+v332)), 0, 1))) = uint8(v339)
	v341 = int32(2)
	v344 = v326 + v332
	v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 1))))
	v348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v345)>>(uint(v328)%32)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323+v341)), 0, 1))) = uint8(v348)
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 1))))
	v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352&v335+v337)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323+int32(3))), 0, 1))) = uint8(v357)
	v360 = v323 + v328
	v362 = v326 + v341
	if v362 != v290+v296 {
		v323 = v360
		v326 = v362
		goto L97
	} else {
		goto L99
	}
L98:
	;
	v364 = v360
	goto L91
L99:
	;
	goto L98
L100:
	;
	v484 = v375
	goto L1
L101:
	;
	v395 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 1))) = uint8(v395)
	goto L104
L102:
	;
	goto L103
L103:
	;
	{
		m.ExcTag = uint32(v388)
		m.ExcVals[0] = uint64(v389)
		m.ExcPending = 1
	}
	goto L108
L104:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
	F_my_free(m, v397)
	mBase = m.M
	v399 = m.ExcPending
	if v399 != 0 {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	goto L103
L106:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v407 = m.ExcPending
	if v407 != 0 {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	goto L105
L108:
	;
	return int32(0)
L109:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L110:
	;
	v484 = int32(0)
	goto L1
L111:
	;
	goto L112
L112:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v413 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4))) = v413
	v415 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 10, 1))) = uint8(v415)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 2))) = uint16(v415)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4))) = v415
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = int32(16258368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 4))) = v413
	v429, v429__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v35, int32(32), v429, v429__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 48, 2))) = uint16(v415)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 68, 8))) = int64(-72057594037927932)
	v436 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 76, 1))) = uint8(v436)
	if v422&int32(4096) != 0 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v442 = int32(223)
	goto L115
L114:
	;
	v442 = int32(255)
	goto L115
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 4))) = v442
	v445 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 60, 8))) = v445
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 52, 8))) = v445
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4))) = v448
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v35
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 2320, 4)))
	if v452 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 4))) = int32(16278920)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = int32(16278044)
	v468 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 74, 1))) = uint8(v468)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4))) = int32(0)
	if v412 != 0 {
		goto L119
	} else {
		goto L120
	}
L117:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 560, 4)))
	v456 = int32(1)
	if base.Ui32(v456) < base.Ui32(v455-v456) {
		goto L116
	} else {
		goto L118
	}
L118:
	;
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 512, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 512, 4))) = v460 + int32(1)
	goto L116
L119:
	;
	v473 = v412
	goto L121
L120:
	;
	v473 = int32(8760815)
	goto L121
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 52, 4))) = v473
	v475 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 68, 2))))
	v477 = v475 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 68, 2))) = uint16(v477)
	v479 = F_strlen(m, v473)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 8))) = int64(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 56, 4))) = v479
	v484 = v35
	goto L1
L122:
	;
	v494 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 1))) = uint8(v494)
	goto L125
L123:
	;
	goto L124
L124:
	;
	m.G0 = v12 + int32(128)
	return v484
L125:
	;
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
	F_my_free(m, v496)
	mBase = m.M
	v498 = m.ExcPending
	if v498 != 0 {
		goto L127
	} else {
		goto L128
	}
L126:
	;
	goto L124
L127:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v504 = m.ExcPending
	if v504 != 0 {
		goto L108
	} else {
		goto L129
	}
L128:
	;
	goto L126
L129:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN4ItemC2EP3THDPS_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v25 int64
	_ = v25
	var v27 int64
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	v4 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v5
	v7 = int32(4)
	base.Simd_p_fx113(m, l2, l0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v19
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 2))) = uint16(v4)
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v25
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8))) = v27
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
	v31 = v29 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v31)
	v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))) = uint16(v33)
	v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v35)
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))))
	v38 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 75, 1))) = uint8(v38)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v37)
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 76, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v41)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l0
	return l0
}
func F__ZN4JOIN20add_sorting_to_tableEP13st_join_tableP8st_order(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v32 int32
	_ = v32
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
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
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	v7 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
	v11 = F_alloc_root(m, v9, int32(48))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		m.ExcPending = 0
		m.G0 = v7
		F__ZSt9terminatev(m)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v11 == int32(0) {
			v23 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 740, 4))) = v23
			return base.B2i32(v11 == v23)
		} else {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 724, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			v30 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 8))) = v30
			v32 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 31, 1))) = uint8(v32)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 2))) = uint16(v32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v29
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = v30
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = int64(-1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = l2
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 30, 1))) = uint8(base.B2i32(v28 != v32))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 740, 4))) = v11
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
			if l1 != v46+v47*int32(824) {
			} else {
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 144, 4)))
				v55 = F__ZN10TABLE_LIST13is_active_sjmEv(m, v53)
				mBase = m.M
				if v55 != 0 {
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 108, 4)))
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 50, 1))))
					v58 = v57
				} else {
					v58 = int32(0)
				}
				if v58&int32(1) == int32(0) {
				} else {
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 740, 4)))
					v64 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 31, 1))) = uint8(v64)
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 740, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 40, 4))) = int32(11422)
				}
			}
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			if v69 != 0 {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(0)
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4))) = int32(11397)
			return base.B2i32(v11 == int32(0))
		}
	}
}
func F__ZN4JOIN45transform_all_conds_and_on_exprs_in_join_listEP3THDP4ListI10TABLE_LISTEM4ItemFPS6_S1_PhE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v32 int64
	_ = v32
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v82 int32
	_ = v82
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	if v15 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(32)
	return v82
L2:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v20 = v15
	v23 = v14
	goto L5
L3:
	;
	goto L4
L4:
	;
	v82 = int32(0)
	goto L1
L5:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 600, 4)))
	if v27 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 56, 4)))
	if v43 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v17
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = v32
	v36 = F__ZN4JOIN45transform_all_conds_and_on_exprs_in_join_listEP3THDP4ListI10TABLE_LISTEM4ItemFPS6_S1_PhE(m, l0, l1, v27, v12+int32(16))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	if v36 == int32(0) {
		goto L7
	} else {
		goto L11
	}
L11:
	;
	v82 = int32(1)
	goto L1
L12:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	if v62 != 0 {
		v20 = v62
		v23 = v61
		goto L5
	} else {
		goto L16
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v17
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 416, 4)))
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v50
	v55 = m.T0[v49].(func(*base.Module, int32, int32, int32, int32) int32)(m, v43, l1, v12+int32(8), int32(0))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L9
	} else {
		goto L14
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 56, 4))) = v55
	if v55 != 0 {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v82 = int32(1)
	goto L1
L16:
	;
	goto L6
}
func F__ZN4ListI10SEL_IMERGEE9push_backEPKS0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	v4 = m.G0
	v5 = m.G1
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(372))), 0, 4)))
	v10 = F_thd_alloc(m, v8, int32(8))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v10 == int32(0) {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v23 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v23
			return base.B2i32(v10 == v23)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(18584248)
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = v10
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v34
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v36 + int32(1)
			return base.B2i32(v10 == int32(0))
		}
	}
}
func F__ZN4ListI4ItemE10push_frontEPKS0_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	v5 = m.G0
	v7 = F_alloc_root(m, l2, int32(8))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v5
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
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v17
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if l0 == v20 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v7
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v7
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v24 + int32(1)
		} else {
		}
		return base.B2i32(v7 == int32(0))
	}
}

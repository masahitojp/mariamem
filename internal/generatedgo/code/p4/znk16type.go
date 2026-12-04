package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK16Type_handler_bit32Column_definition_prepare_stage1EP3THDP11st_mem_rootP17Column_definition24column_definition_type_tPK25Column_derived_attributes(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int64
	_ = v12
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4))) = int32(2)
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	if v21&int32(4096) != 0 {
		v24 = base.I32_wrap_i64(int64(base.Ui64(v12+int64(7)) >> (uint(int64(3)) % 64)))
	} else {
		v24 = int32(base.Ui32(base.I32_wrap_i64(v12)) >> (uint(int32(3)) % 32))
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 72, 4))) = v24
	return int32(0)
}
func F__ZNK16Type_handler_bit33Column_definition_redefine_stage1EP17Column_definitionPKS0_PK7handler(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int64
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int64
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int64
	_ = v39
	var v44 int32
	_ = v44
	var v47 int64
	_ = v47
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v5
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4))) = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v11
	v13 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4))) = v15
	v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 2))) = uint16(v17)
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 34, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 34, 1))) = uint8(v19)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4))) = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4))) = v23
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 1))) = uint8(v25)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4))) = v27
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8))) = v29
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4))) = v31
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4))) = v33
	v35 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v35
	v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
	if v39&int64(268435456) == int64(0) {
		v44 = int32(4098)
	} else {
		v44 = v35
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v44
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v56&int32(4096) != 0 {
		v59 = base.I32_wrap_i64(int64(base.Ui64(v47+int64(7)) >> (uint(int64(3)) % 64)))
	} else {
		v59 = int32(base.Ui32(base.I32_wrap_i64(v47)) >> (uint(int32(3)) % 32))
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4))) = v59
	return int32(0)
}
func F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE16make_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP11TABLE_SHARE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30, v30__h uint64
	_, _ = v30, v30__h
	var v39 int64
	_ = v39
	var v74 int32
	_ = v74
	v7 = m.G0
	v9 = F_alloc_root(m, l1, int32(136))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v7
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
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 1))))
			if v21 != 0 {
				v26 = int32(1) << (uint(v23) % 32)
			} else {
				v26 = int32(0)
			}
			v28 = v26 & int32(255)
			v29 = int32(0)
			v30, v30__h = 0x0, 0x0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v29
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16040584)
			v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 8))) = v39
			base.Simd_p_v128_store(m, v9, int32(40), v30, v30__h)
			base.Simd_p_v128_store(m, v9, int32(56), v30, v30__h)
			base.Simd_p_v128_store(m, v9, int32(72), v30, v30__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 103, 1))) = uint8(v29)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 102, 1))) = uint8(v28)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4))) = int32(36)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 89, 1))) = uint8(v29)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 1))) = uint8(v29)
			base.Simd_p_v128_store(m, v9, int32(116), v30, v30__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4))) = v29
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 4))) = base.B2i32(v21 == v29)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 4))) = v29
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = int64(4607182418800017408)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 100, 2))) = uint16(v29)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v29
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = int32(8953159)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16926952)
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 4))) = v74 | int32(160)
		} else {
		}
		return v9
	}
}
func F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE18make_sort_key_partEPhP4ItemPK15SORT_FIELD_ATTRP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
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
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56, v56__h uint64
	_, _ = v56, v56__h
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123, v123__h uint64
	_, _ = v123, v123__h
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	v6 = m.G0
	v8 = v6 - int32(48)
	m.G0 = v8
	v10 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v10
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 2))) = uint16(v10)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = int64(73014444032)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v8 + int32(30)
	v19 = m.G1
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(372))), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 156, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32, int32, int32) int32)(m, l2, v22, v8+int32(12))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		v29 = int32(m.ExcTag)
		v30 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v8
		v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
		if v33 == int32(1) {
			v36 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v36)
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			F_my_free(m, v38)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v29)
					m.ExcVals[0] = uint64(v30)
					m.ExcPending = 1
				}
				return
			}
		} else {
			{
				m.ExcTag = uint32(v29)
				m.ExcVals[0] = uint64(v30)
				m.ExcPending = 1
			}
			return
		}
	} else {
		v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
		if v48&int32(1) != 0 {
			v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))))
			if v51 == int32(1) {
				v54 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v54)
				v56, v56__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l1, v54, v56, v56__h)
			} else {
				v59 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v59)
				v63 = l1 + v59
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 6, 1))))
				if base.Ui32(int32(94)) < base.Ui32((v65-int32(1))&int32(255)) {
					v122 = int32(0)
					v123, v123__h = base.Simd_p_fx119(m, v64, v122, v63)
				} else {
					v72 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 1))))
					if int32(0) <= v72 {
						v122 = int32(0)
						v123, v123__h = base.Simd_p_fx119(m, v64, v122, v63)
					} else {
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765688, 0, 4)))
						if v76 != 0 {
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765684, 0, 4)))
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765680, 0, 4)))
							base.MemoryCopy(m, v63+v78, v64+v81, v76)
						} else {
						}
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765700, 0, 4)))
						if v85 != 0 {
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765696, 0, 4)))
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765692, 0, 4)))
							base.MemoryCopy(m, v63+v87, v64+v90, v85)
						} else {
						}
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765712, 0, 4)))
						if v94 != 0 {
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765708, 0, 4)))
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765704, 0, 4)))
							base.MemoryCopy(m, v63+v96, v64+v99, v94)
						} else {
						}
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765724, 0, 4)))
						if v103 != 0 {
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765720, 0, 4)))
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765716, 0, 4)))
							base.MemoryCopy(m, v63+v105, v64+v108, v103)
						} else {
						}
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765736, 0, 4)))
						if v112 == int32(0) {
						} else {
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765732, 0, 4)))
							v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765728, 0, 4)))
							base.MemoryCopy(m, v63+v116, v64+v119, v112)
						}
					}
				}
			}
		} else {
			v63 = l1
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 6, 1))))
			if base.Ui32(int32(94)) < base.Ui32((v65-int32(1))&int32(255)) {
				v122 = int32(0)
				v123, v123__h = base.Simd_p_fx119(m, v64, v122, v63)
			} else {
				v72 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 1))))
				if int32(0) <= v72 {
					v122 = int32(0)
					v123, v123__h = base.Simd_p_fx119(m, v64, v122, v63)
				} else {
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765688, 0, 4)))
					if v76 != 0 {
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765684, 0, 4)))
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765680, 0, 4)))
						base.MemoryCopy(m, v63+v78, v64+v81, v76)
					} else {
					}
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765700, 0, 4)))
					if v85 != 0 {
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765696, 0, 4)))
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765692, 0, 4)))
						base.MemoryCopy(m, v63+v87, v64+v90, v85)
					} else {
					}
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765712, 0, 4)))
					if v94 != 0 {
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765708, 0, 4)))
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765704, 0, 4)))
						base.MemoryCopy(m, v63+v96, v64+v99, v94)
					} else {
					}
					v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765724, 0, 4)))
					if v103 != 0 {
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765720, 0, 4)))
						v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765716, 0, 4)))
						base.MemoryCopy(m, v63+v105, v64+v108, v103)
					} else {
					}
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765736, 0, 4)))
					if v112 == int32(0) {
					} else {
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765732, 0, 4)))
						v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765728, 0, 4)))
						base.MemoryCopy(m, v63+v116, v64+v119, v112)
					}
				}
			}
		}
		v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
		if v129 == int32(1) {
			v132 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v132)
			v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			F_my_free(m, v134)
			mBase = m.M
			v136 = m.ExcPending
			if v136 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v142 = m.ExcPending
				if v142 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				m.G0 = v8 + int32(48)
				return
			}
		} else {
			m.G0 = v8 + int32(48)
			return
		}
	}
}
func F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE24stored_field_cmp_to_itemEP3THDP5FieldP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int64
	_ = v38
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int64
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	v5 = m.G0
	v7 = v5 - int32(80)
	m.G0 = v7
	v12 = F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m, v7+int32(47), l3, int32(1))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 63, 1))) = uint8(v12)
		v17 = int32(0)
		if v12 != 0 {
			v81 = v17
			m.G0 = v7 + int32(80)
			return v81
		} else {
			v18 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))) = v18
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 2))) = uint16(v18)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 8))) = int64(73014444032)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v7 + int32(26)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 136, 4)))
			v31 = m.T0[v30].(func(*base.Module, int32, int32) int32)(m, l2, v7+int32(8))
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				v45 = int32(m.ExcTag)
				v46 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))))
				if v49 == int32(1) {
					v52 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))) = uint8(v52)
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
					F_my_free(m, v54)
					mBase = m.M
					v56 = m.ExcPending
					if v56 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v45)
							m.ExcVals[0] = uint64(v46)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v45)
						m.ExcVals[0] = uint64(v46)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				if v31 != 0 {
					v66 = v17
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4))) = int32(16)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 72, 4))) = v7 + int32(47)
					v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 64, 8))) = v38
					v44 = F__ZN4UUIDILb0EE3cmpERK25st_mysql_const_lex_stringS3_(m, v7+int32(72), v7-int32(-64))
					mBase = m.M
					v66 = int32(0) - v44
				}
				v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))))
				if v67 != int32(1) {
					v81 = v66
					m.G0 = v7 + int32(80)
					return v81
				} else {
					v70 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))) = uint8(v70)
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
					F_my_free(m, v72)
					mBase = m.M
					v74 = m.ExcPending
					if v74 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v80 = m.ExcPending
						if v80 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v81 = v66
						m.G0 = v7 + int32(80)
						return v81
					}
				}
			}
		}
	}
}
func F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE43Item_bool_rowready_func2_fix_length_and_decEP3THDP24Item_bool_rowready_func2(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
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
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	v4 = F__ZNK12Type_handler43Item_bool_rowready_func2_fix_length_and_decEP3THDP24Item_bool_rowready_func2(m, l0, l1, l2)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if v4 != 0 {
			return v4
		} else {
			v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
			if v8&int32(1) != 0 {
				return v4
			} else {
				v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
				v13 = F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item(m, v12)
				mBase = m.M
				v14 = m.ExcPending
				if v14 != 0 {
					return int32(0)
				} else {
					if v13 == int32(0) {
						v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
						v18 = F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item(m, v17)
						mBase = m.M
						v19 = m.ExcPending
						if v19 != 0 {
							return int32(0)
						} else {
							if v18 == int32(0) {
							} else {
								v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
								v24 = v22 | int32(1)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))) = uint16(v24)
							}
							return v4
						}
					} else {
						v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
						v24 = v22 | int32(1)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))) = uint16(v24)
						return v4
					}
				}
			}
		}
	}
}
func F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt12type_handlerEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v22 int32
	_ = v22
	v4 = base.AtomicLoad32_8u(m, int32(27751216), int32(0))
	if v4&int32(1) != 0 {
		return int32(27751204)
	} else {
		v8 = F___cxa_guard_acquire(m, int32(27751216))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v8 == int32(0) {
				return int32(27751204)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751204, 0, 4))) = int32(16926180)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751208, 0, 8))) = int64(0)
				F___cxa_guard_release(m, int32(27751216))
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return int32(0)
				} else {
					return int32(27751204)
				}
			}
		}
	}
}
func F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt4packEPhPKh(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v74, v74__h uint64
	_, _ = v74, v74__h
	var v78 int32
	_ = v78
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 1))))
	if base.Ui32(int32(128)) <= base.Ui32(v9&(int32(0)-v11)) {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765688, 0, 4)))
		if v17 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765680, 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765684, 0, 4)))
			base.MemoryCopy(m, v19+(v7+int32(16)), l2+v24, v17)
		} else {
		}
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765700, 0, 4)))
		if v28 != 0 {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765692, 0, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765696, 0, 4)))
			base.MemoryCopy(m, v30+(v7+int32(16)), l2+v35, v28)
		} else {
		}
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765712, 0, 4)))
		if v39 != 0 {
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765704, 0, 4)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765708, 0, 4)))
			base.MemoryCopy(m, v41+(v7+int32(16)), l2+v46, v39)
		} else {
		}
		v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765724, 0, 4)))
		if v50 != 0 {
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765716, 0, 4)))
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765720, 0, 4)))
			base.MemoryCopy(m, v52+(v7+int32(16)), l2+v57, v50)
		} else {
		}
		v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765736, 0, 4)))
		if v61 == int32(0) {
		} else {
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765728, 0, 4)))
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765732, 0, 4)))
			base.MemoryCopy(m, v65+(v7+int32(16)), l2+v70, v61)
		}
	} else {
		base.Simd_p_fx45(m, l2, v7)
	}
	v78 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v78
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = int32(18521900)
	v86 = F__ZNK10StringPack4packEPhPKh(m, v7+int32(8), l1, v7+v78)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		return int32(0)
	} else {
		m.G0 = v7 + int32(32)
		return v86
	}
}
func F__ZNK16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE16Item_literal_fbt12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v44 int32
	_ = v44
	var v45, v45__h uint64
	_, _ = v45, v45__h
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57 int32
	_ = v57
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(100))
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
			v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			v44 = int32(60)
			v45, v45__h = base.Simd_p_v128_load(m, l0, v44)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = int32(16937624)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16936752)
			base.Simd_p_v128_store(m, v9, v44, v45, v45__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v43)
			v53 = int32(84)
			base.Simd_p_fx115(m, l0, v9)
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v57
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v9
		} else {
		}
		return v9
	}
}
func F__ZNK16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE25create_boolean_false_itemEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21, v21__h uint64
	_, _ = v21, v21__h
	v3 = m.G0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v6 = F_alloc_root(m, v4, int32(100))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v6 != 0 {
			v16 = F__ZN4ItemC2EP3THD(m, v6, l1)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 4))) = int32(16937624)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(16936752)
			v21, v21__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v16, int32(84), v21, v21__h)
		} else {
		}
		return v6
	}
}
func F__ZNK16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE25make_table_field_from_defEP11TABLE_SHAREP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK8Bit_addrPK28Column_definition_attributesj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32, v32__h uint64
	_, _ = v32, v32__h
	var v41 int64
	_ = v41
	var v76 int32
	_ = v76
	v9 = m.G0
	v11 = F_alloc_root(m, l2, int32(136))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		m.ExcPending = 0
		m.G0 = v9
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
		if v11 != 0 {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
			v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))))
			if v23 != 0 {
				v28 = int32(1) << (uint(v25) % 32)
			} else {
				v28 = int32(0)
			}
			v30 = v28 & int32(255)
			v31 = int32(0)
			v32, v32__h = 0x0, 0x0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v31
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v23
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16040584)
			v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8))) = v41
			base.Simd_p_v128_store(m, v11, int32(40), v32, v32__h)
			base.Simd_p_v128_store(m, v11, int32(56), v32, v32__h)
			base.Simd_p_v128_store(m, v11, int32(72), v32, v32__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 103, 1))) = uint8(v31)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 102, 1))) = uint8(v30)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 4))) = int32(36)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 89, 1))) = uint8(v31)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 88, 1))) = uint8(v31)
			base.Simd_p_v128_store(m, v11, int32(116), v32, v32__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 4))) = v31
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 4))) = base.B2i32(v23 == v31)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 112, 4))) = v31
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 8))) = int64(4607182418800017408)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100, 2))) = uint16(v31)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = v31
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = int32(8953159)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16936080)
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 4))) = v76 | int32(160)
		} else {
		}
		return v11
	}
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE10field_typeEv(m *base.Module, l0 int32) int32 {
	return int32(254)
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE12cmp_item_fbt7compareEPK8cmp_item(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v25 int32
	_ = v25
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9, 4)))
	v5 = int32(16)
	v8 = int32(-16711936)
	v10 = int32(8)
	v14 = int32(base.Ui32((v4^base.I32_rotr(v4, v5))&v8)>>(uint(v10)%32)) ^ base.I32_rotr(v4, v10)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9, 4)))
	v25 = int32(base.Ui32((v15^base.I32_rotr(v15, v5))&v8)>>(uint(v10)%32)) ^ base.I32_rotr(v15, v10)
	return base.B2i32(base.Ui32(v25) < base.Ui32(v14)) - base.B2i32(base.Ui32(v14) < base.Ui32(v25))
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE38Item_val_native_with_conversion_resultEP3THDP4ItemP6Native(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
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
	var v46 int32
	_ = v46
	var v47 int64
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		if v13 == l0 {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 156, 4)))
			v20 = m.T0[v19].(func(*base.Module, int32, int32, int32) int32)(m, l2, l1, l3)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				v80 = v20
				m.G0 = v9 + int32(48)
				return v80
			}
		} else {
			v22 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(18521900)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 2))) = uint16(v22)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = int64(68719476736)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v9 + int32(30)
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 216, 4)))
			v37 = m.T0[v36].(func(*base.Module, int32, int32) int32)(m, l2, v9+int32(8))
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				v46 = int32(m.ExcTag)
				v47 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
				if v50 == int32(1) {
					v53 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v53)
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
					F_my_free(m, v55)
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v63 = m.ExcPending
						if v63 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v46)
							m.ExcVals[0] = uint64(v47)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v46)
						m.ExcVals[0] = uint64(v47)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				if v37 == int32(0) {
					v65 = int32(1)
					v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
					if v66 != int32(1) {
						v80 = v65
						m.G0 = v9 + int32(48)
						return v80
					} else {
						v69 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v69)
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						F_my_free(m, v71)
						mBase = m.M
						v73 = m.ExcPending
						if v73 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v79 = m.ExcPending
							if v79 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v80 = v65
							m.G0 = v9 + int32(48)
							return v80
						}
					}
				} else {
					v42 = F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE36character_or_binary_string_to_nativeEP3THDPK6StringP6Native(m, l0, l1, v37, l3)
					mBase = m.M
					v43 = m.ExcPending
					if v43 != 0 {
						v46 = int32(m.ExcTag)
						v47 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
						if v50 == int32(1) {
							v53 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v53)
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							F_my_free(m, v55)
							mBase = m.M
							v57 = m.ExcPending
							if v57 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v63 = m.ExcPending
								if v63 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v46)
									m.ExcVals[0] = uint64(v47)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v46)
								m.ExcVals[0] = uint64(v47)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						v65 = v42
						v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
						if v66 != int32(1) {
							v80 = v65
							m.G0 = v9 + int32(48)
							return v80
						} else {
							v69 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v69)
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							F_my_free(m, v71)
							mBase = m.M
							v73 = m.ExcPending
							if v73 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v79 = m.ExcPending
								if v79 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v80 = v65
								m.G0 = v9 + int32(48)
								return v80
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt18rpl_conv_type_fromERK11Conv_sourcePK14Relay_log_infoRK10Conv_param(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 236, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		if v9 != v13 {
			v15 = int32(4)
			if v13 != int32(18770040) {
				v30 = v15
				return v30
			} else {
				v18 = int32(18770040)
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770040, 0, 4)))
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 288, 4)))
				v22 = m.T0[v21].(func(*base.Module, int32, int32) int32)(m, v18, l1)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					if v22 != int32(4) {
						v30 = v15
						return v30
					} else {
						v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
						v28 = F__ZNK5Field33rpl_conv_type_from_same_data_typeEtPK14Relay_log_infoRK10Conv_param(m, l0, v27, l2, l3)
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
							return int32(0)
						} else {
							v30 = v28
							return v30
						}
					}
				}
			}
		} else {
			v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
			v28 = F__ZNK5Field33rpl_conv_type_from_same_data_typeEtPK14Relay_log_infoRK10Conv_param(m, l0, v27, l2, l3)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				v30 = v28
				return v30
			}
		}
	}
}
func F__ZNK16Type_handler_fbtI5Inet620Type_collection_inetE13default_valueEv(m *base.Module, l0 int32) int32 {
	return int32(18764604)
}
func F__ZNK16Type_handler_fbtI5Inet620Type_collection_inetE14make_in_vectorEP3THDPK12Item_func_inj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v35, v35__h uint64
	_, _ = v35, v35__h
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(44))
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16258380)
			v22 = F_thd_calloc(m, l1, l3<<(uint(int32(4))%32))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(13731)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(16)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v22
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16924092)
				v35, v35__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v8, int32(28), v35, v35__h)
				return v8
			}
		} else {
			return v8
		}
	}
}
func F__ZNK16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt18rpl_conv_type_fromERK11Conv_sourcePK14Relay_log_infoRK10Conv_param(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 236, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		if v9 != v13 {
			v15 = int32(4)
			if v13 != int32(18770040) {
				v30 = v15
				return v30
			} else {
				v18 = int32(18770040)
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770040, 0, 4)))
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 288, 4)))
				v22 = m.T0[v21].(func(*base.Module, int32, int32) int32)(m, v18, l1)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					if v22 != int32(16) {
						v30 = v15
						return v30
					} else {
						v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
						v28 = F__ZNK5Field33rpl_conv_type_from_same_data_typeEtPK14Relay_log_infoRK10Conv_param(m, l0, v27, l2, l3)
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
							return int32(0)
						} else {
							v30 = v28
							return v30
						}
					}
				}
			}
		} else {
			v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
			v28 = F__ZNK5Field33rpl_conv_type_from_same_data_typeEtPK14Relay_log_infoRK10Conv_param(m, l0, v27, l2, l3)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				v30 = v28
				return v30
			}
		}
	}
}
func F__ZNK16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt8sql_typeER6String(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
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
	var v17 int64
	_ = v17
	var v22 int32
	_ = v22
	var v25 int64
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	v3 = m.G0
	v6 = base.AtomicLoad32_8u(m, int32(27750928), int32(0))
	if v6&int32(1) != 0 {
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750920, 0, 4)))
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750924, 0, 4)))
		F__ZN6String9set_asciiEPKcm(m, l1, v32, v34)
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			return
		} else {
			return
		}
	} else {
		v10 = F___cxa_guard_acquire(m, int32(27750928))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return
		} else {
			if v10 == int32(0) {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750920, 0, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750924, 0, 4)))
				F__ZN6String9set_asciiEPKcm(m, l1, v32, v34)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return
				} else {
					return
				}
			} else {
				v14 = F__ZL5inet6v(m)
				mBase = m.M
				v15 = m.ExcPending
				if v15 != 0 {
					v16 = int32(m.ExcTag)
					v17 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v3
					F___cxa_guard_abort(m, int32(27750928))
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
					} else {
						{
							m.ExcTag = uint32(v16)
							m.ExcVals[0] = uint64(v17)
							m.ExcPending = 1
						}
					}
					return
				} else {
					v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27750920, 0, 8))) = v25
					F___cxa_guard_release(m, int32(27750928))
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return
					} else {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750920, 0, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750924, 0, 4)))
						F__ZN6String9set_asciiEPKcm(m, l1, v32, v34)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return
						} else {
							return
						}
					}
				}
			}
		}
	}
}
func F__ZNK16Type_handler_row11make_outvarEP3THDRK16Lex_ident_sys_stRK16sp_rcontext_addrP7sp_headb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v27 int64
	_ = v27
	var v31 int64
	_ = v31
	var v38 int32
	_ = v38
	v8 = int32(0)
	v9 = m.G0
	if l5 != 0 {
		v38 = v8
		return v38
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v13 = F_alloc_root(m, v11, int32(32))
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v13 == int32(0) {
				v38 = v8
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(16902548)
				v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = int32(1)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 8))) = v27
				v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = l4
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = int32(18770360)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8))) = v31
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(16995052)
				v38 = v13
			}
			return v38
		}
	}
}
func F__ZNK16Type_handler_row33sp_variable_declarations_finalizeEP3THDP3LEXiRK17Column_definition(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	if v7 != 0 {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
		if v8 != 0 {
			v15 = F__ZNK19Row_definition_list9deep_copyEP3THD(m, v8, l1)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				if v15 == int32(0) {
					return int32(1)
				} else {
					v21 = F__ZN22Type_handler_composite37sp_variable_declarations_row_finalizeEP3THDP3LEXiP19Row_definition_list(m, l1, l2, l3, v15)
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						return int32(0)
					} else {
						return v21
					}
				}
			}
		} else {
			v10 = F__ZNK12Type_handler33sp_variable_declarations_finalizeEP3THDP3LEXiRK17Column_definition(m, l0, l1, l2, l3, l4)
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return int32(0)
			} else {
				return v10
			}
		}
	} else {
		v10 = F__ZNK12Type_handler33sp_variable_declarations_finalizeEP3THDP3LEXiRK17Column_definition(m, l0, l1, l2, l3, l4)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			return v10
		}
	}
}
func F__ZNK16Type_handler_row40Spvar_definition_with_complex_data_typesEP16Spvar_definition(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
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
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	v3 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
	if v5 == v3 {
		v29 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v29
L2:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v8 != int32(18770360) {
		v29 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v13 = v5
	goto L4
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v16 = int32(0)
	v17 = base.B2i32(v15 != v16)
	if v15 == v16 {
		v29 = v17
		goto L1
	} else {
		goto L6
	}
L5:
	;
	v29 = v17
	goto L1
L6:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 148, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32) int32)(m, v20)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	if v23 == int32(0) {
		v13 = v14
		goto L4
	} else {
		goto L9
	}
L9:
	;
	goto L5
}

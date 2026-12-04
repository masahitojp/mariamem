package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Field_assoc_array12get_next_keyEPK6StringPS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZN17Field_assoc_array21get_next_or_prior_keyEPK6StringPS0_b(m, l0, l1, l2, int32(1))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZN17Field_date_common11get_mm_leafEP15RANGE_OPT_PARAMP8KEY_PARTPK14Item_bool_func20scalar_comparison_opP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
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
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int64
	_ = v60
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	v7 = int32(0)
	v10 = m.G0
	v11 = F__ZNK5Field25can_optimize_scalar_rangeEPK15RANGE_OPT_PARAMPK8KEY_PARTPK14Item_bool_func20scalar_comparison_opP4Item(m, l0, l1, l2, l3, l4, l5)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 != 0 {
			v83 = v7
			return v83
		} else {
			v15 = F__ZN4Item25save_in_field_no_warningsEP5Fieldb(m, l5, l0)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				if l4 != int32(1) {
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v19 != 0 {
						v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
						v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
						v25 = base.B2i32(v20&v21 != int32(0))
					} else {
						v25 = v7
					}
					v26 = int32(18561072)
					if v15 < int32(0) {
						v83 = v26
						return v83
					} else {
						if v25 != 0 {
							v83 = v26
							return v83
						} else {
							switch v15 {
							case 0:
								v47 = F__ZN5Field25stored_field_make_mm_leafEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item(m, l0, l1, l2, l4, l5)
								mBase = m.M
								v48 = m.ExcPending
								if v48 != 0 {
									return int32(0)
								} else {
									v83 = v47
									return v83
								}
							default:
								v49 = F__ZN5Field35stored_field_make_mm_leaf_truncatedEP15RANGE_OPT_PARAM20scalar_comparison_opP4Item(m, l0, l1, l4, l5)
								mBase = m.M
								v50 = m.ExcPending
								if v50 != 0 {
									return int32(0)
								} else {
									return v49
								}
							case 3:
								if base.Ui32(int32(1)) < base.Ui32(l4) {
									v47 = F__ZN5Field25stored_field_make_mm_leafEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item(m, l0, l1, l2, l4, l5)
									mBase = m.M
									v48 = m.ExcPending
									if v48 != 0 {
										return int32(0)
									} else {
										v83 = v47
										return v83
									}
								} else {
									v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
									v39 = F_alloc_root(m, v37, int32(64))
									mBase = m.M
									v40 = m.ExcPending
									if v40 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v46 = m.ExcPending
										if v46 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v52 = int32(0)
										if v39 == v52 {
											v83 = v52
											return v83
										} else {
											v55 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2, 1))) = uint8(v55)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 2))) = uint16(v55)
											v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											v60 = int64(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 48, 8))) = v60
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 36, 8))) = v60
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 8))) = v60
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4))) = l0
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 8))) = int64(4294967297)
											v69 = int32(18561072)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 32, 4))) = v69
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 28, 4))) = v69
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 56, 8))) = int64(4294967296)
											v75 = int32(1)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 2))) = uint16(v75)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 1))) = uint8(base.B2i32(v59 != v55))
											return v39
										}
									}
								}
							}
						}
					}
				} else {
					if int32(0) <= v15 {
						switch v15 {
						case 0:
							v47 = F__ZN5Field25stored_field_make_mm_leafEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item(m, l0, l1, l2, l4, l5)
							mBase = m.M
							v48 = m.ExcPending
							if v48 != 0 {
								return int32(0)
							} else {
								v83 = v47
								return v83
							}
						default:
							v49 = F__ZN5Field35stored_field_make_mm_leaf_truncatedEP15RANGE_OPT_PARAM20scalar_comparison_opP4Item(m, l0, l1, l4, l5)
							mBase = m.M
							v50 = m.ExcPending
							if v50 != 0 {
								return int32(0)
							} else {
								return v49
							}
						case 3:
							if base.Ui32(int32(1)) < base.Ui32(l4) {
								v47 = F__ZN5Field25stored_field_make_mm_leafEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item(m, l0, l1, l2, l4, l5)
								mBase = m.M
								v48 = m.ExcPending
								if v48 != 0 {
									return int32(0)
								} else {
									v83 = v47
									return v83
								}
							} else {
								v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
								v39 = F_alloc_root(m, v37, int32(64))
								mBase = m.M
								v40 = m.ExcPending
								if v40 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v46 = m.ExcPending
									if v46 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v52 = int32(0)
									if v39 == v52 {
										v83 = v52
										return v83
									} else {
										v55 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2, 1))) = uint8(v55)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 2))) = uint16(v55)
										v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										v60 = int64(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 48, 8))) = v60
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 36, 8))) = v60
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 8))) = v60
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4))) = l0
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 8))) = int64(4294967297)
										v69 = int32(18561072)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 32, 4))) = v69
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 28, 4))) = v69
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 56, 8))) = int64(4294967296)
										v75 = int32(1)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 2))) = uint16(v75)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 1))) = uint8(base.B2i32(v59 != v55))
										return v39
									}
								}
							}
						}
					} else {
						return int32(18561072)
					}
				}
			}
		}
	}
}
func F__ZN17Field_new_decimalC2EPhjS0_hN5Field5utypeEPK25st_mysql_const_lex_stringtbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	mBase := m.M
	_ = mBase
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
	var v19 int64
	_ = v19
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v117 int32
	_ = v117
	v5 = l4
	v6 = l5
	v9 = l8
	v10 = l9
	v11 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v11
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16040584)
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v19
	v21, v21__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(40), v21, v21__h)
	base.Simd_p_v128_store(m, l0, int32(56), v21, v21__h)
	base.Simd_p_v128_store(m, l0, int32(72), v21, v21__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 103, 1))) = uint8(v11)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))) = uint8(v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = l2
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 89, 1))) = uint8(v11)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 1))) = uint8(v6)
	base.Simd_p_v128_store(m, l0, int32(116), v21, v21__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v11
	v43 = base.B2i32(l3 == v11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v43
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))) = uint8(v10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 1))) = uint8(v9)
	v47 = int32(38)
	if base.Ui32(v47) <= base.Ui32(l7) {
		v50 = v47
	} else {
		v50 = l7
	}
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))) = uint16(v50)
	v52 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v52
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = int64(4607182418800017408)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 2))) = uint16(v52)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(8953159)
	if v9|v10 != 0 {
		if v9 != 0 {
			v65 = v43 | int32(64)
		} else {
			v65 = v43
		}
		if v10 != 0 {
			v68 = v65 | int32(32)
		} else {
			v68 = v65
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v68
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16949432)
	v74 = int32(1)
	v82 = l2&int32(65535) - base.B2i32(l7 != int32(0)) - (v10 ^ v74)
	if v82 <= v74 {
		v85 = v74
	} else {
		v85 = v82
	}
	v87 = v85 & int32(65535)
	if base.Ui32(int32(65)) <= base.Ui32(v87) {
		v90 = int32(65)
	} else {
		v90 = v87
	}
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))) = uint16(v90)
	v93 = v90 - v50
	v94 = int32(9)
	v95 = base.I32_div_s(v93, v94)
	v96 = int32(-36)
	v98 = int32(2)
	v101 = int32(16037232)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95*v96+v93<<(uint(v98)%32)+v101)), 0, 4)))
	v105 = base.I32_div_u_s(v50, v94)
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105*v96+v50<<(uint(v98)%32)+v101)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v103 + (v95+v105)<<(uint(v98)%32) + v117
	return
}

package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK16Type_handler_bit12is_supertypeERK19Type_std_attributesRK21Type_extra_attributesPK12Type_handlerS2_S5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	return base.B2i32(l0 == l3) & base.B2i32(base.Ui32(v9) <= base.Ui32(v8))
}
func F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE13Item_eq_valueEP3THDPK19Type_cmp_attributesP4ItemSA_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	v13 = F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m, v6+int32(-33), l3, int32(1))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 47, 1))) = uint8(v13)
		v21 = F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m, v6+int32(-50), l4, int32(1))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 1))) = uint8(v21)
			v24 = int32(0)
			if v21 != 0 {
				v45 = v24
			} else {
				v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 47, 1))))
				if v25&int32(1) != 0 {
					v45 = v24
				} else {
					v28 = int32(16)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 60, 4))) = v28
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 4))) = v6 + int32(-33)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 4))) = v28
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4))) = v6 + int32(-50)
					v42 = F__ZN4UUIDILb0EE3cmpERK25st_mysql_const_lex_stringS3_(m, v6+int32(-8), v6+int32(-16))
					mBase = m.M
					v45 = base.B2i32(v42 == int32(0))
				}
			}
			m.G0 = v8 - int32(-64)
			return v45
		}
	}
}
func F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE14Item_cache_fbt12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int64
	_ = v40
	var v42 int32
	_ = v42
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v58 int64
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(144))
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
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v18
			v20 = int32(4)
			base.Simd_p_fx113(m, l0, v8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16258368)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v26
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4))) = v28
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4))) = v30
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4))) = v32
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v35 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 4))) = v35
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = v34
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 2))) = uint16(v35)
			v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 8))) = v40
			v42 = int32(60)
			base.Simd_p_fx114(m, l0, v8)
			v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 76, 1))) = uint8(v46)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16254416)
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16300968)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 80, 4))) = v50
			v54 = int32(84)
			base.Simd_p_fx115(m, l0, v8)
			v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 97, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 97, 8))) = v58
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16926524)
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 108, 4))) = v62
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 112, 4))) = v64
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 120, 4))) = v35
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 116, 4))) = v66
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 124, 2))) = uint16(v35)
			v72 = int32(126)
			base.Simd_p_fx199(m, l0, v8)
			v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 142, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 142, 1))) = uint8(v76)
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v78
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v8
		} else {
		}
		return v8
	}
}
func F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE16print_item_valueEP3THDP4ItemP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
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
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	v5 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(128)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 2))) = uint16(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 8))) = int64(429496729600)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v8 + int32(26)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 148, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32, int32) int32)(m, l2, v8+int32(4))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		v57 = int32(m.ExcTag)
		v58 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v8
		v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))))
		if v61 == int32(1) {
			v64 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v64)
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
			F_my_free(m, v66)
			mBase = m.M
			v68 = m.ExcPending
			if v68 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v76 = m.ExcPending
				if v76 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v57)
					m.ExcVals[0] = uint64(v58)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v57)
				m.ExcVals[0] = uint64(v58)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		if v26 == int32(0) {
			v80 = v5
			v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))))
			if v83 == int32(1) {
				v86 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v86)
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
				F_my_free(m, v88)
				mBase = m.M
				v90 = m.ExcPending
				if v90 != 0 {
					m.ExcPending = 0
					m.G0 = v8
					F__ZSt9terminatev(m)
					mBase = m.M
					v96 = m.ExcPending
					if v96 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v8 + int32(128)
					return v80
				}
			} else {
				m.G0 = v8 + int32(128)
				return v80
			}
		} else {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
			v35 = F__ZN13Binary_string11realloc_rawEm(m, l3+int32(4), v32+int32(3))
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				v57 = int32(m.ExcTag)
				v58 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))))
				if v61 == int32(1) {
					v64 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v64)
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
					F_my_free(m, v66)
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v76 = m.ExcPending
						if v76 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v57)
							m.ExcVals[0] = uint64(v58)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v57)
						m.ExcVals[0] = uint64(v58)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				if v35 != 0 {
					v80 = v5
					v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))))
					if v83 == int32(1) {
						v86 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v86)
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
						F_my_free(m, v88)
						mBase = m.M
						v90 = m.ExcPending
						if v90 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v96 = m.ExcPending
							if v96 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v8 + int32(128)
							return v80
						}
					} else {
						m.G0 = v8 + int32(128)
						return v80
					}
				} else {
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
					v41 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v32+int32(2))), 0, 1))) = uint8(v41)
					v45 = F__ZN6String6appendEPKcm(m, l3, int32(8911146), int32(1))
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						v57 = int32(m.ExcTag)
						v58 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))))
						if v61 == int32(1) {
							v64 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v64)
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
							F_my_free(m, v66)
							mBase = m.M
							v68 = m.ExcPending
							if v68 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v76 = m.ExcPending
								if v76 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v57)
									m.ExcVals[0] = uint64(v58)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v57)
								m.ExcVals[0] = uint64(v58)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						if v45 != 0 {
							v80 = v5
							v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))))
							if v83 == int32(1) {
								v86 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v86)
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
								F_my_free(m, v88)
								mBase = m.M
								v90 = m.ExcPending
								if v90 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v96 = m.ExcPending
									if v96 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v8 + int32(128)
									return v80
								}
							} else {
								m.G0 = v8 + int32(128)
								return v80
							}
						} else {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
							v49 = F__ZN6String6appendEPKcm(m, l3, v47, v48)
							mBase = m.M
							v50 = m.ExcPending
							if v50 != 0 {
								v57 = int32(m.ExcTag)
								v58 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))))
								if v61 == int32(1) {
									v64 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v64)
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
									F_my_free(m, v66)
									mBase = m.M
									v68 = m.ExcPending
									if v68 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v76 = m.ExcPending
										if v76 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v57)
											m.ExcVals[0] = uint64(v58)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v57)
										m.ExcVals[0] = uint64(v58)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								if v49 != 0 {
									v80 = v5
									v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))))
									if v83 == int32(1) {
										v86 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v86)
										v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
										F_my_free(m, v88)
										mBase = m.M
										v90 = m.ExcPending
										if v90 != 0 {
											m.ExcPending = 0
											m.G0 = v8
											F__ZSt9terminatev(m)
											mBase = m.M
											v96 = m.ExcPending
											if v96 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v8 + int32(128)
											return v80
										}
									} else {
										m.G0 = v8 + int32(128)
										return v80
									}
								} else {
									v53 = F__ZN6String6appendEPKcm(m, l3, int32(8911146), int32(1))
									mBase = m.M
									v54 = m.ExcPending
									if v54 != 0 {
										v57 = int32(m.ExcTag)
										v58 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v8
										v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))))
										if v61 == int32(1) {
											v64 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v64)
											v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
											F_my_free(m, v66)
											mBase = m.M
											v68 = m.ExcPending
											if v68 != 0 {
												m.ExcPending = 0
												m.G0 = v8
												F__ZSt9terminatev(m)
												mBase = m.M
												v76 = m.ExcPending
												if v76 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v57)
													m.ExcVals[0] = uint64(v58)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											{
												m.ExcTag = uint32(v57)
												m.ExcVals[0] = uint64(v58)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										if v53 != 0 {
											v79 = int32(0)
										} else {
											v79 = l3
										}
										v80 = v79
										v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))))
										if v83 == int32(1) {
											v86 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v86)
											v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
											F_my_free(m, v88)
											mBase = m.M
											v90 = m.ExcPending
											if v90 != 0 {
												m.ExcPending = 0
												m.G0 = v8
												F__ZSt9terminatev(m)
												mBase = m.M
												v96 = m.ExcPending
												if v96 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												m.G0 = v8 + int32(128)
												return v80
											}
										} else {
											m.G0 = v8 + int32(128)
											return v80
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
func F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE25make_packed_sort_key_partEPhP4ItemPK15SORT_FIELD_ATTRP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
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
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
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
				v48 = m.ExcPending
				if v48 != 0 {
					return int32(0)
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
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v29)
				m.ExcVals[0] = uint64(v30)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
		if v50&int32(1) != 0 {
			v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))))
			if v53 == int32(1) {
				v56 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v56)
				v131 = v56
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
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763512, 0, 4)))
						if v76 != 0 {
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763508, 0, 4)))
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763504, 0, 4)))
							base.MemoryCopy(m, v63+v78, v64+v81, v76)
						} else {
						}
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763524, 0, 4)))
						if v85 != 0 {
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763520, 0, 4)))
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763516, 0, 4)))
							base.MemoryCopy(m, v63+v87, v64+v90, v85)
						} else {
						}
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763536, 0, 4)))
						if v94 != 0 {
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763532, 0, 4)))
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763528, 0, 4)))
							base.MemoryCopy(m, v63+v96, v64+v99, v94)
						} else {
						}
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763548, 0, 4)))
						if v103 != 0 {
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763544, 0, 4)))
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763540, 0, 4)))
							base.MemoryCopy(m, v63+v105, v64+v108, v103)
						} else {
						}
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763560, 0, 4)))
						if v112 == int32(0) {
						} else {
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763556, 0, 4)))
							v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763552, 0, 4)))
							base.MemoryCopy(m, v63+v116, v64+v119, v112)
						}
					}
				}
				v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
				v131 = v127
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
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763512, 0, 4)))
					if v76 != 0 {
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763508, 0, 4)))
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763504, 0, 4)))
						base.MemoryCopy(m, v63+v78, v64+v81, v76)
					} else {
					}
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763524, 0, 4)))
					if v85 != 0 {
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763520, 0, 4)))
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763516, 0, 4)))
						base.MemoryCopy(m, v63+v87, v64+v90, v85)
					} else {
					}
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763536, 0, 4)))
					if v94 != 0 {
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763532, 0, 4)))
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763528, 0, 4)))
						base.MemoryCopy(m, v63+v96, v64+v99, v94)
					} else {
					}
					v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763548, 0, 4)))
					if v103 != 0 {
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763544, 0, 4)))
						v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763540, 0, 4)))
						base.MemoryCopy(m, v63+v105, v64+v108, v103)
					} else {
					}
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763560, 0, 4)))
					if v112 == int32(0) {
					} else {
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763556, 0, 4)))
						v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763552, 0, 4)))
						base.MemoryCopy(m, v63+v116, v64+v119, v112)
					}
				}
			}
			v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
			v131 = v127
		}
		v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
		if v132 == int32(1) {
			v135 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v135)
			v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			F_my_free(m, v137)
			mBase = m.M
			v139 = m.ExcPending
			if v139 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v145 = m.ExcPending
				if v145 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				m.G0 = v8 + int32(48)
				return v131
			}
		} else {
			m.G0 = v8 + int32(48)
			return v131
		}
	}
}
func F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE31Item_hybrid_func_fix_attributesEP3THDRK25st_mysql_const_lex_stringP30Type_handler_hybrid_field_typeP19Type_all_attributesPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v36 int32
	_ = v36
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
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = int32(18519836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 8))) = int64(281474976710692)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = l0
	v18 = F___dynamic_cast(m, l4, int32(16263668), int32(16238108), int32(0))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 8, 4)))
	m.T0[v74].(func(*base.Module, int32, int32))(m, l4, v69)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L4
	} else {
		goto L25
	}
L2:
	;
	v52 = l6 - int32(1)
	v57 = l5
	goto L20
L3:
	;
	if l6 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L4:
	;
	return int32(0)
L5:
	;
	if v18 != 0 {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	v25 = F___dynamic_cast(m, l4, int32(16263668), int32(16236932), int32(0))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	if v25 != 0 {
		goto L3
	} else {
		goto L8
	}
L8:
	;
	if l6 != 0 {
		goto L2
	} else {
		goto L9
	}
L9:
	;
	v69 = int32(0)
	goto L1
L10:
	;
	v69 = int32(1)
	goto L1
L11:
	;
	goto L12
L12:
	;
	v36 = l5
	v37 = l6
	goto L13
L13:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 68, 2))))
	if v39&int32(1) != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v69 = int32(1)
	goto L1
L15:
	;
	v48 = v37 - int32(1)
	if v48 != 0 {
		v36 = v36 + int32(4)
		v37 = v48
		goto L13
	} else {
		goto L19
	}
L16:
	;
	v42 = F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item(m, v38)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L4
	} else {
		goto L17
	}
L17:
	;
	if v42 != 0 {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v69 = int32(0)
	goto L1
L19:
	;
	goto L14
L20:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v60 = F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item(m, v59)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L4
	} else {
		goto L22
	}
L21:
	;
	v69 = v60
	goto L1
L22:
	;
	if v60 != 0 {
		v69 = v60
		goto L1
	} else {
		goto L23
	}
L23:
	;
	if v52 != 0 {
		v52 = v52 - int32(1)
		v57 = v57 + int32(4)
		goto L20
	} else {
		goto L24
	}
L24:
	;
	goto L21
L25:
	;
	return int32(0)
}
func F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE35Item_func_hybrid_field_type_val_strEP27Item_func_hybrid_field_typeP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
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
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38, v38__h uint64
	_, _ = v38, v38__h
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v4
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 2))) = uint16(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8))) = int64(73014444032)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = v8 + int32(-18)
	v21 = m.G1
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(372))), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 152, 4)))
	v29 = m.T0[v28].(func(*base.Module, int32, int32, int32) int32)(m, l1, v24, v8+int32(-36))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		v57 = int32(m.ExcTag)
		v58 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v10
		v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
		if v61 == int32(1) {
			v64 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v64)
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
			F_my_free(m, v66)
			mBase = m.M
			v68 = m.ExcPending
			if v68 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v76 = m.ExcPending
				if v76 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v57)
					m.ExcVals[0] = uint64(v58)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v57)
				m.ExcVals[0] = uint64(v58)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		if v29 != 0 {
			v130 = int32(0)
			v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
			if v131 == int32(1) {
				v134 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v134)
				v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
				F_my_free(m, v136)
				mBase = m.M
				v138 = m.ExcPending
				if v138 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v144 = m.ExcPending
					if v144 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v10 - int32(-64)
					return v130
				}
			} else {
				m.G0 = v10 - int32(-64)
				return v130
			}
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4)))
			if v33 != int32(16) {
				v130 = int32(0)
				v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
				if v131 == int32(1) {
					v134 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v134)
					v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
					F_my_free(m, v136)
					mBase = m.M
					v138 = m.ExcPending
					if v138 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v144 = m.ExcPending
						if v144 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v10 - int32(-64)
						return v130
					}
				} else {
					m.G0 = v10 - int32(-64)
					return v130
				}
			} else {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
				v37 = int32(0)
				v38, v38__h = base.Simd_p_v128_load(m, v36, v37)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18519836)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v37)
				base.Simd_p_v128_store(m, v10, int32(8), v38, v38__h)
				v47 = l2 + int32(4)
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
				if base.Ui32(int32(36)) < base.Ui32(v48) {
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
					v85 = v82
					v87 = v37
					v88 = int32(680)
					for {
						v93 = v8 + int32(-56) + v87
						v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
						v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v94)>>(uint(int32(4))%32)))), 9690432, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))) = uint8(v97)
						v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
						v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99&int32(15)+int32(9690432))), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 1, 1))) = uint8(v104)
						if v88&int32(1) != 0 {
							v108 = int32(45)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 2, 1))) = uint8(v108)
							v114 = v85 + int32(3)
						} else {
							v114 = v85 + int32(2)
						}
						v115 = int32(1)
						v118 = v87 + v115
						if v118 != int32(16) {
							v85 = v114
							v87 = v118
							v88 = int32(base.Ui32(v88) >> (uint(v115) % 32))
							continue
						} else {
							break
						}
						break
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(36)
					v130 = l2
					v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
					if v131 == int32(1) {
						v134 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v134)
						v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
						F_my_free(m, v136)
						mBase = m.M
						v138 = m.ExcPending
						if v138 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v144 = m.ExcPending
							if v144 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v10 - int32(-64)
							return v130
						}
					} else {
						m.G0 = v10 - int32(-64)
						return v130
					}
				} else {
					v52 = F__ZN13Binary_string10real_allocEm(m, v47, int32(37))
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						v57 = int32(m.ExcTag)
						v58 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
						if v61 == int32(1) {
							v64 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v64)
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
							F_my_free(m, v66)
							mBase = m.M
							v68 = m.ExcPending
							if v68 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v76 = m.ExcPending
								if v76 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v57)
									m.ExcVals[0] = uint64(v58)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v57)
								m.ExcVals[0] = uint64(v58)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						if v52 == int32(0) {
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
							v85 = v82
							v87 = v37
							v88 = int32(680)
							for {
								v93 = v8 + int32(-56) + v87
								v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
								v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v94)>>(uint(int32(4))%32)))), 9690432, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))) = uint8(v97)
								v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
								v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99&int32(15)+int32(9690432))), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 1, 1))) = uint8(v104)
								if v88&int32(1) != 0 {
									v108 = int32(45)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 2, 1))) = uint8(v108)
									v114 = v85 + int32(3)
								} else {
									v114 = v85 + int32(2)
								}
								v115 = int32(1)
								v118 = v87 + v115
								if v118 != int32(16) {
									v85 = v114
									v87 = v118
									v88 = int32(base.Ui32(v88) >> (uint(v115) % 32))
									continue
								} else {
									break
								}
								break
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(36)
							v130 = l2
						} else {
							v130 = int32(0)
						}
						v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
						if v131 == int32(1) {
							v134 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v134)
							v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
							F_my_free(m, v136)
							mBase = m.M
							v138 = m.ExcPending
							if v138 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v144 = m.ExcPending
								if v144 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v10 - int32(-64)
								return v130
							}
						} else {
							m.G0 = v10 - int32(-64)
							return v130
						}
					}
				}
			}
		}
	}
}
func F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE36character_or_binary_string_to_nativeEP3THDPK6StringP6Native(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v21 int32
	_ = v21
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
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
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
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v150 int32
	_ = v150
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v230, v230__h uint64
	_, _ = v230, v230__h
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v309 int32
	_ = v309
	var v330 int32
	_ = v330
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v363 int32
	_ = v363
	var v367 int32
	_ = v367
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v389, v389__h uint64
	_, _ = v389, v389__h
	var v400 int32
	_ = v400
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v459 int32
	_ = v459
	v9 = m.G0
	v11 = v9 - int32(1088)
	m.G0 = v11
	v13 = int32(18519724)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v14 == v13 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v11 + int32(1088)
	return v459
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v17 == int32(16) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 13, 1))))
	if v71&int32(32) != 0 {
		goto L16
	} else {
		goto L17
	}
L5:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v23 = F__ZN13Binary_string4copyEPKcm(m, l3, v21, int32(16))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v31 = v17
	v32 = v13
	goto L7
L7:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v35 = v11 + int32(52)
	v37 = int32(512)
	base.MemoryFill(m, v35, int32(0), v37)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4))) = int32(16058220)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 568, 4))) = v31
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 564, 4))) = v43
	v46 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v35, v37, v43, v31, v32)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L8
	} else {
		goto L11
	}
L8:
	;
	return int32(0)
L9:
	;
	if v23 == int32(0) {
		v459 = int32(0)
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v31 = v30
	v32 = v29
	goto L7
L11:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519940, 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 40, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 2100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v35
	v60 = m.T0[v50].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v11+int32(576), int32(512), v53, v11)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L8
	} else {
		goto L12
	}
L12:
	;
	v62 = int32(1)
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l1, v62, int32(1292), v11+int32(576))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L8
	} else {
		goto L13
	}
L13:
	;
	v459 = v62
	goto L1
L14:
	;
	v454 = F__ZN13Binary_string4copyEPKcm(m, l3, v11+int32(31), int32(16))
	mBase = m.M
	v455 = m.ExcPending
	if v455 != 0 {
		goto L8
	} else {
		goto L94
	}
L15:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v407 = v11 + int32(52)
	v409 = int32(512)
	base.MemoryFill(m, v407, int32(0), v409)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4))) = int32(16058220)
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 564, 4))) = v413
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 568, 4))) = v415
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 4))) = v417
	v420 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v407, v409, v413, v415, v417)
	mBase = m.M
	v421 = m.ExcPending
	if v421 != 0 {
		goto L8
	} else {
		goto L90
	}
L16:
	;
	v75 = v11 + int32(31)
	v77 = v11 + int32(48)
	v84 = F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m, v11+int32(576), int32(18519836), v77, int32(37), v14, v70, v69, v69)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L8
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v244 = v11 + int32(31)
	if base.Ui32(v69) < base.Ui32(int32(32)) {
		goto L57
	} else {
		goto L58
	}
L19:
	;
	if base.Ui32(v84) < base.Ui32(int32(32)) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 47, 1))) = uint8(v241)
	if v241 != 0 {
		goto L15
	} else {
		goto L54
	}
L21:
	;
	goto L20
L22:
	;
	v230, v230__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v75, int32(0), v230, v230__h)
	v241 = int32(1)
	goto L21
L23:
	;
	v92 = v77 + v84
	v94 = v77
	v96 = int32(0)
	goto L24
L24:
	;
	if base.Ui32(v92) <= base.Ui32(v94) {
		goto L22
	} else {
		goto L26
	}
L25:
	;
	if base.Ui32(v208) < base.Ui32(v92) {
		goto L22
	} else {
		goto L52
	}
L26:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
	if base.Ui32((v102-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v123 = int32(208)
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v125 = v94 + int32(1)
	if base.Ui32(v92) <= base.Ui32(v125) {
		v141 = v125
		goto L31
	} else {
		goto L32
	}
L28:
	;
	if base.Ui32((v102-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v123 = int32(169)
		goto L27
	} else {
		goto L29
	}
L29:
	;
	if base.Ui32(int32(5)) < base.Ui32((v102-int32(65))&int32(255)) {
		goto L22
	} else {
		goto L30
	}
L30:
	;
	v123 = int32(201)
	goto L27
L31:
	;
	if base.Ui32(v92) <= base.Ui32(v141) {
		goto L22
	} else {
		goto L37
	}
L32:
	;
	v128 = v125
	goto L33
L33:
	;
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 1))))
	if v134 != int32(45) {
		v141 = v128
		goto L31
	} else {
		goto L35
	}
L34:
	;
	v141 = v92
	goto L31
L35:
	;
	v138 = v128 + int32(1)
	if v138 != v92 {
		v128 = v138
		goto L33
	} else {
		goto L36
	}
L36:
	;
	goto L34
L37:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 1))))
	if base.Ui32((v150-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v171 = int32(208)
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v176 = v171 + (v150 + (v102+v123)<<(uint(int32(4))%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+v96)), 0, 1))) = uint8(v176)
	v179 = v141 + int32(1)
	if v96 != int32(15) {
		goto L42
	} else {
		goto L43
	}
L39:
	;
	if base.Ui32((v150-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v171 = int32(169)
		goto L38
	} else {
		goto L40
	}
L40:
	;
	if base.Ui32(int32(5)) < base.Ui32((v150-int32(65))&int32(255)) {
		goto L22
	} else {
		goto L41
	}
L41:
	;
	v171 = int32(201)
	goto L38
L42:
	;
	if base.Ui32(v92) <= base.Ui32(v179) {
		v197 = v179
		goto L45
	} else {
		goto L46
	}
L43:
	;
	v208 = v179
	goto L44
L44:
	;
	goto L25
L45:
	;
	v204 = v96 + int32(1)
	if v204 != int32(16) {
		v94 = v197
		v96 = v204
		goto L24
	} else {
		goto L51
	}
L46:
	;
	v184 = v179
	goto L47
L47:
	;
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 1))))
	if v190 != int32(45) {
		v197 = v184
		goto L45
	} else {
		goto L49
	}
L48:
	;
	v197 = v92
	goto L45
L49:
	;
	v194 = v184 + int32(1)
	if v194 != v92 {
		v184 = v194
		goto L47
	} else {
		goto L50
	}
L50:
	;
	goto L48
L51:
	;
	v208 = v197
	goto L44
L52:
	;
	v215 = int32(0)
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 6, 1))))
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 1))))
	if base.Ui32(v216&(v215-v218)) < base.Ui32(int32(128)) {
		v241 = v215
		goto L21
	} else {
		goto L53
	}
L53:
	;
	goto L22
L54:
	;
	goto L14
L55:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 47, 1))) = uint8(v400)
	if v400 == int32(0) {
		goto L14
	} else {
		goto L89
	}
L56:
	;
	goto L55
L57:
	;
	v389, v389__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v244, int32(0), v389, v389__h)
	v400 = int32(1)
	goto L56
L58:
	;
	v251 = v70 + v69
	v253 = v70
	v255 = int32(0)
	goto L59
L59:
	;
	if base.Ui32(v251) <= base.Ui32(v253) {
		goto L57
	} else {
		goto L61
	}
L60:
	;
	if base.Ui32(v367) < base.Ui32(v251) {
		goto L57
	} else {
		goto L87
	}
L61:
	;
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 1))))
	if base.Ui32((v261-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v282 = int32(208)
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v284 = v253 + int32(1)
	if base.Ui32(v251) <= base.Ui32(v284) {
		v300 = v284
		goto L66
	} else {
		goto L67
	}
L63:
	;
	if base.Ui32((v261-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v282 = int32(169)
		goto L62
	} else {
		goto L64
	}
L64:
	;
	if base.Ui32(int32(5)) < base.Ui32((v261-int32(65))&int32(255)) {
		goto L57
	} else {
		goto L65
	}
L65:
	;
	v282 = int32(201)
	goto L62
L66:
	;
	if base.Ui32(v251) <= base.Ui32(v300) {
		goto L57
	} else {
		goto L72
	}
L67:
	;
	v287 = v284
	goto L68
L68:
	;
	v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 1))))
	if v293 != int32(45) {
		v300 = v287
		goto L66
	} else {
		goto L70
	}
L69:
	;
	v300 = v251
	goto L66
L70:
	;
	v297 = v287 + int32(1)
	if v297 != v251 {
		v287 = v297
		goto L68
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 1))))
	if base.Ui32((v309-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v330 = int32(208)
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v335 = v330 + (v309 + (v261+v282)<<(uint(int32(4))%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244+v255)), 0, 1))) = uint8(v335)
	v338 = v300 + int32(1)
	if v255 != int32(15) {
		goto L77
	} else {
		goto L78
	}
L74:
	;
	if base.Ui32((v309-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v330 = int32(169)
		goto L73
	} else {
		goto L75
	}
L75:
	;
	if base.Ui32(int32(5)) < base.Ui32((v309-int32(65))&int32(255)) {
		goto L57
	} else {
		goto L76
	}
L76:
	;
	v330 = int32(201)
	goto L73
L77:
	;
	if base.Ui32(v251) <= base.Ui32(v338) {
		v356 = v338
		goto L80
	} else {
		goto L81
	}
L78:
	;
	v367 = v338
	goto L79
L79:
	;
	goto L60
L80:
	;
	v363 = v255 + int32(1)
	if v363 != int32(16) {
		v253 = v356
		v255 = v363
		goto L59
	} else {
		goto L86
	}
L81:
	;
	v343 = v338
	goto L82
L82:
	;
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 1))))
	if v349 != int32(45) {
		v356 = v343
		goto L80
	} else {
		goto L84
	}
L83:
	;
	v356 = v251
	goto L80
L84:
	;
	v353 = v343 + int32(1)
	if v353 != v251 {
		v343 = v353
		goto L82
	} else {
		goto L85
	}
L85:
	;
	goto L83
L86:
	;
	v367 = v356
	goto L79
L87:
	;
	v374 = int32(0)
	v375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 6, 1))))
	v377 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 8, 1))))
	if base.Ui32(v375&(v374-v377)) < base.Ui32(int32(128)) {
		v400 = v374
		goto L56
	} else {
		goto L88
	}
L88:
	;
	goto L57
L89:
	;
	goto L15
L90:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519940, 0, 4)))
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 40, 4)))
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 4)))
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 2100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v405
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v407
	v436 = m.T0[v424].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v11+int32(576), int32(512), v427, v11+int32(16))
	mBase = m.M
	v437 = m.ExcPending
	if v437 != 0 {
		goto L8
	} else {
		goto L91
	}
L91:
	;
	v438 = int32(1)
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l1, v438, int32(1292), v11+int32(576))
	mBase = m.M
	v444 = m.ExcPending
	if v444 != 0 {
		goto L8
	} else {
		goto L92
	}
L92:
	;
	v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 47, 1))))
	if v445 != 0 {
		v459 = v438
		goto L1
	} else {
		goto L93
	}
L93:
	;
	goto L14
L94:
	;
	v459 = v454
	goto L1
}
func F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE44Item_func_in_fix_comparator_compatible_typesEP3THDP12Item_func_in(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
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
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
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
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
	if v6&int32(1) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
	v40 = v38 - int32(1)
	if v40 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L2:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
	if v9 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v13 = v9
	v16 = v12
	goto L4
L4:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v19 = F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item(m, v18)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
	v31 = v29 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))) = uint16(v31)
	goto L1
L6:
	;
	return int32(0)
L7:
	;
	if v19 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v28 = v13 - int32(1)
	if v28 != 0 {
		v13 = v28
		v16 = v16 + int32(4)
		goto L4
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	goto L5
L11:
	;
	goto L1
L12:
	;
	v75 = int32(1)
	v76 = F__ZN12Item_func_in31value_list_convert_const_to_intEP3THD(m, l2, l1)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L6
	} else {
		goto L24
	}
L13:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v46 = v43 + int32(4)
	v50 = v40
	goto L14
L14:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 284, 4)))
	v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v51)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L6
	} else {
		goto L17
	}
L15:
	;
	v67 = F__ZN12Item_func_in41fix_for_scalar_comparison_using_cmp_itemsEP3THDj(m, l2, l1, int32(1))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L6
	} else {
		goto L22
	}
L16:
	;
	goto L15
L17:
	;
	if v54 == int32(0) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 800, 4)))
	v60 = m.T0[v59].(func(*base.Module, int32) int32)(m, v51)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L6
	} else {
		goto L19
	}
L19:
	;
	if v60 != 0 {
		goto L16
	} else {
		goto L20
	}
L20:
	;
	v65 = v50 - int32(1)
	if v65 != 0 {
		v46 = v46 + int32(4)
		v50 = v65
		goto L14
	} else {
		goto L21
	}
L21:
	;
	goto L12
L22:
	;
	return v67
L23:
	;
	return v93
L24:
	;
	if v76 != 0 {
		v93 = v75
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 132, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 676, 4)))
	v84 = m.T0[v83].(func(*base.Module, int32, int32, int32, int32) int32)(m, v78, l1, l2, v79-int32(1))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L6
	} else {
		goto L26
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4))) = v84
	if v84 == int32(0) {
		v93 = v75
		goto L23
	} else {
		goto L27
	}
L27:
	;
	F__ZN12Item_func_in13fix_in_vectorEv(m, l2)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L6
	} else {
		goto L28
	}
L28:
	;
	v93 = int32(0)
	goto L23
}
func F__ZNK16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE14Item_get_cacheEP3THDPK4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int64
	_ = v40
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int64
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(144))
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
			v17 = m.G0
			v20 = base.AtomicLoad32_8u(m, int32(27748968), int32(0))
			if v20&int32(1) != 0 {
				v37 = F__ZN4ItemC2EP3THD(m, v7, l1)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 80, 4))) = int32(27748956)
				v40 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 8))) = v40
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(16300968)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 84, 8))) = v40
				v46 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 92, 1))) = uint8(v46)
				v48 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 104, 1))) = uint8(v48)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 74, 1))) = uint8(v48)
				v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 68, 2))))
				v56 = v52&int32(65530) | v48
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 68, 2))) = uint16(v56)
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16301028, 0, 4)))
				m.T0[v59].(func(*base.Module, int32))(m, v37)
				mBase = m.M
				v61 = m.ExcPending
				if v61 != 0 {
					v62 = int32(m.ExcTag)
					v63 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v17
					v66 = F__ZN16Item_basic_valueD2Ev(m, v37)
					mBase = m.M
					v67 = m.ExcPending
					if v67 != 0 {
					} else {
						{
							m.ExcTag = uint32(v62)
							m.ExcVals[0] = uint64(v63)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					v69 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 120, 4))) = v69
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(16935580)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 124, 2))) = uint16(v69)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 112, 8))) = int64(73014444032)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 108, 4))) = v37 + int32(126)
					return v7
				}
			} else {
				v24 = F___cxa_guard_acquire(m, int32(27748968))
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					if v24 == int32(0) {
						v37 = F__ZN4ItemC2EP3THD(m, v7, l1)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 80, 4))) = int32(27748956)
						v40 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 8))) = v40
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(16300968)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 84, 8))) = v40
						v46 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 92, 1))) = uint8(v46)
						v48 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 104, 1))) = uint8(v48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 74, 1))) = uint8(v48)
						v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 68, 2))))
						v56 = v52&int32(65530) | v48
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 68, 2))) = uint16(v56)
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16301028, 0, 4)))
						m.T0[v59].(func(*base.Module, int32))(m, v37)
						mBase = m.M
						v61 = m.ExcPending
						if v61 != 0 {
							v62 = int32(m.ExcTag)
							v63 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v17
							v66 = F__ZN16Item_basic_valueD2Ev(m, v37)
							mBase = m.M
							v67 = m.ExcPending
							if v67 != 0 {
							} else {
								{
									m.ExcTag = uint32(v62)
									m.ExcVals[0] = uint64(v63)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v69 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 120, 4))) = v69
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(16935580)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 124, 2))) = uint16(v69)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 112, 8))) = int64(73014444032)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 108, 4))) = v37 + int32(126)
							return v7
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748956, 0, 4))) = int32(16933064)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748960, 0, 8))) = int64(0)
						F___cxa_guard_release(m, int32(27748968))
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return int32(0)
						} else {
							v37 = F__ZN4ItemC2EP3THD(m, v7, l1)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 80, 4))) = int32(27748956)
							v40 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 8))) = v40
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(16300968)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 84, 8))) = v40
							v46 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 92, 1))) = uint8(v46)
							v48 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 104, 1))) = uint8(v48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 74, 1))) = uint8(v48)
							v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 68, 2))))
							v56 = v52&int32(65530) | v48
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 68, 2))) = uint16(v56)
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16301028, 0, 4)))
							m.T0[v59].(func(*base.Module, int32))(m, v37)
							mBase = m.M
							v61 = m.ExcPending
							if v61 != 0 {
								v62 = int32(m.ExcTag)
								v63 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v17
								v66 = F__ZN16Item_basic_valueD2Ev(m, v37)
								mBase = m.M
								v67 = m.ExcPending
								if v67 != 0 {
								} else {
									{
										m.ExcTag = uint32(v62)
										m.ExcVals[0] = uint64(v63)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v69 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 120, 4))) = v69
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(16935580)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 124, 2))) = uint16(v69)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 112, 8))) = int64(73014444032)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 108, 4))) = v37 + int32(126)
								return v7
							}
						}
					}
				}
			}
		} else {
			return v7
		}
	}
}
func F__ZNK16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE16create_item_copyEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v43 int32
	_ = v43
	var v45 int64
	_ = v45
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
	var v52 int64
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(124))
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
			v19 = F__ZN4ItemC2EP3THD(m, v9, l1)
			mBase = m.M
			v21 = v19 + int32(80)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(18767672)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 84, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(16319984)
			v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 1))))
			v28 = int32(1)
			v29 = v27 & v28
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 74, 1))) = uint8(v29)
			v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
			v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 68, 2))))
			v37 = v31&v28 | v34&int32(65534)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 68, 2))) = uint16(v37)
			v39 = int32(4)
			base.Simd_p_fx113(m, l2, v19)
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v43
			v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 8))) = v45
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 92, 4)))
			v49 = m.T0[v48].(func(*base.Module, int32) int32)(m, l2)
			mBase = m.M
			v50 = m.ExcPending
			if v50 != 0 {
				v51 = int32(m.ExcTag)
				v52 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v6
				v55 = F__ZN16Item_basic_valueD2Ev(m, v19)
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
				} else {
					{
						m.ExcTag = uint32(v51)
						m.ExcVals[0] = uint64(v52)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				v58 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 100, 4))) = v58
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(16937624)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v49
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 104, 2))) = uint16(v58)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 92, 8))) = int64(73014444032)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 88, 4))) = v19 + int32(106)
				return v9
			}
		} else {
			return v9
		}
	}
}
func F__ZNK16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt11dtcollationEv(m *base.Module, l0 int32) int32 {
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
	v4 = base.AtomicLoad32_8u(m, int32(27749008), int32(0))
	if v4&int32(1) != 0 {
		return int32(27748996)
	} else {
		v8 = F___cxa_guard_acquire(m, int32(27749008))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v8 == int32(0) {
				return int32(27748996)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27749000, 0, 8))) = int64(957777707015)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748996, 0, 4))) = int32(18519836)
				F___cxa_guard_release(m, int32(27749008))
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return int32(0)
				} else {
					return int32(27748996)
				}
			}
		}
	}
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE13Item_get_dateEP3THDP4ItemPN8Temporal4WarnEP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v8, v8__h uint64
	_, _ = v8, v8__h
	v8, v8__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l4, int32(16), v8, v8__h)
	base.Simd_p_v128_store(m, l4, int32(0), v8, v8__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 32, 4))) = int32(2)
	return
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE14Item_cache_fbt12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int64
	_ = v40
	var v42 int32
	_ = v42
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v58 int64
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(136))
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
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v18
			v20 = int32(4)
			base.Simd_p_fx113(m, l0, v8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16258368)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v26
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4))) = v28
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4))) = v30
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4))) = v32
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v35 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 4))) = v35
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = v34
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 2))) = uint16(v35)
			v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 8))) = v40
			v42 = int32(60)
			base.Simd_p_fx114(m, l0, v8)
			v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 76, 1))) = uint8(v46)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16254416)
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16300968)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 80, 4))) = v50
			v54 = int32(84)
			base.Simd_p_fx115(m, l0, v8)
			v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 97, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 97, 8))) = v58
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16912936)
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 108, 4))) = v62
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 112, 4))) = v64
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 120, 4))) = v35
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 116, 4))) = v66
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 124, 2))) = uint16(v35)
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 126, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 126, 4))) = v72
			v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 130, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 130, 1))) = uint8(v74)
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v76
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v8
		} else {
		}
		return v8
	}
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE16create_item_copyEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v43 int32
	_ = v43
	var v45 int64
	_ = v45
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
	var v52 int64
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(112))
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
			v19 = F__ZN4ItemC2EP3THD(m, v9, l1)
			mBase = m.M
			v21 = v19 + int32(80)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(18767672)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 84, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(16319984)
			v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 1))))
			v28 = int32(1)
			v29 = v27 & v28
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 74, 1))) = uint8(v29)
			v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
			v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 68, 2))))
			v37 = v31&v28 | v34&int32(65534)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 68, 2))) = uint16(v37)
			v39 = int32(4)
			base.Simd_p_fx113(m, l2, v19)
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v43
			v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 8))) = v45
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 92, 4)))
			v49 = m.T0[v48].(func(*base.Module, int32) int32)(m, l2)
			mBase = m.M
			v50 = m.ExcPending
			if v50 != 0 {
				v51 = int32(m.ExcTag)
				v52 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v6
				v55 = F__ZN16Item_basic_valueD2Ev(m, v19)
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
				} else {
					{
						m.ExcTag = uint32(v51)
						m.ExcVals[0] = uint64(v52)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				v58 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 100, 4))) = v58
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(16914968)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v49
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 104, 2))) = uint16(v58)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 92, 8))) = int64(21474836480)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 88, 4))) = v19 + int32(106)
				return v9
			}
		} else {
			return v9
		}
	}
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE16make_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP11TABLE_SHARE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16038456)
			v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 8))) = v39
			base.Simd_p_v128_store(m, v9, int32(40), v30, v30__h)
			base.Simd_p_v128_store(m, v9, int32(56), v30, v30__h)
			base.Simd_p_v128_store(m, v9, int32(72), v30, v30__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 103, 1))) = uint8(v29)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 102, 1))) = uint8(v28)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4))) = int32(15)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 89, 1))) = uint8(v29)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 1))) = uint8(v29)
			base.Simd_p_v128_store(m, v9, int32(116), v30, v30__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4))) = v29
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 4))) = base.B2i32(v21 == v29)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 4))) = v29
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = int64(4607182418800017408)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 100, 2))) = uint16(v29)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v29
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = int32(8951523)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16911268)
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 4))) = v74 | int32(160)
		} else {
		}
		return v9
	}
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE18make_sort_key_partEPhP4ItemPK15SORT_FIELD_ATTRP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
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
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v10 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v10
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 2))) = uint16(v10)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 8))) = int64(21474836480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v8 + int32(26)
	v19 = m.G1
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(372))), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 156, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32, int32, int32) int32)(m, l2, v22, v8+int32(8))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		v29 = int32(m.ExcTag)
		v30 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v8
		v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))))
		if v33 == int32(1) {
			v36 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v36)
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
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
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v54)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v54
			} else {
				v58 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v58)
				v62 = l1 + v58
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = v64
			}
		} else {
			v62 = l1
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = v64
		}
		v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))))
		if v66 == int32(1) {
			v69 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v69)
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
			F_my_free(m, v71)
			mBase = m.M
			v73 = m.ExcPending
			if v73 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v79 = m.ExcPending
				if v79 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				m.G0 = v8 + int32(32)
				return
			}
		} else {
			m.G0 = v8 + int32(32)
			return
		}
	}
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE24stored_field_cmp_to_itemEP3THDP5FieldP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v32 int64
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v12 = F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m, v7+int32(27), l3, int32(1))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 31, 1))) = uint8(v12)
	v17 = int32(0)
	if v12 != 0 {
		v101 = v17
		goto L3
	} else {
		goto L4
	}
L3:
	;
	m.G0 = v7 + int32(32)
	return v101
L4:
	;
	v18 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v18
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 2))) = uint16(v18)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 8))) = int64(21474836480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v7 + int32(18)
	goto L5
L5:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 136, 4)))
	v29 = m.T0[v28].(func(*base.Module, int32, int32) int32)(m, l2, v7)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if v29 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L7:
	;
	v31 = int32(m.ExcTag)
	v32 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v7
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 1))))
	if v35 == int32(1) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	v38 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 1))) = uint8(v38)
	goto L12
L10:
	;
	goto L11
L11:
	;
	{
		m.ExcTag = uint32(v31)
		m.ExcVals[0] = uint64(v32)
		m.ExcPending = 1
	}
	goto L1
L12:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	F_my_free(m, v40)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L11
L14:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L1
	} else {
		goto L16
	}
L15:
	;
	goto L13
L16:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L17:
	;
	v52 = int32(0)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	if v56 == v52 {
		v81 = v52
		goto L21
	} else {
		goto L22
	}
L18:
	;
	v85 = v17
	goto L19
L19:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 1))))
	if v86 != int32(1) {
		v101 = v85
		goto L3
	} else {
		goto L29
	}
L20:
	;
	v85 = v52 - v81
	goto L19
L21:
	;
	goto L20
L22:
	;
	v62 = v7 + int32(27)
	v63 = v55
	v64 = v56
	goto L23
L23:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	if v68 == v69 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v81 = v68 - v69
	goto L21
L25:
	;
	v71 = int32(1)
	v76 = v64 - v71
	if v76 != 0 {
		v62 = v62 + v71
		v63 = v63 + v71
		v64 = v76
		goto L23
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	goto L24
L28:
	;
	v81 = v52
	goto L21
L29:
	;
	v89 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 1))) = uint8(v89)
	goto L30
L30:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	F_my_free(m, v91)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v101 = v85
	goto L3
L32:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L1
	} else {
		goto L34
	}
L33:
	;
	goto L31
L34:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE25create_boolean_false_itemEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	v3 = m.G0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v6 = F_alloc_root(m, v4, int32(88))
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 4))) = int32(16912808)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(16911936)
		} else {
		}
		return v6
	}
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE32Item_func_min_max_fix_attributesEP3THDP17Item_func_min_maxPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 860, 4)))
	m.T0[v14].(func(*base.Module, int32, int32))(m, v9+int32(8), l2)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 568, 4)))
		v25 = m.T0[v24].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, v9+int32(8), l2+int32(128), l2, l3, l4)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			m.G0 = v9 + int32(16)
			return v25
		}
	}
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE36Item_func_hybrid_field_type_val_realEP27Item_func_hybrid_field_type(m *base.Module, l0 int32, l1 int32) float64 {
	return float64(0)
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE36subquery_type_allows_materializationEPK4ItemS5_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 92, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return base.B2i32(v7 == l0)
	}
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE45Item_char_typecast_func_handler_fbt_to_binary7val_strEP17Item_handled_funcP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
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
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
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
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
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
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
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
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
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
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v160 int64
	_ = v160
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v203 int32
	_ = v203
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(144)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = v4
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 2))) = uint16(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8))) = int64(343597383680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v10 + int32(54)
	goto L2
L1:
	;
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
	if v190 == int32(1) {
		goto L59
	} else {
		goto L60
	}
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v23 = m.G1
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(372))), 0, 4)))
	goto L5
L3:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 2136, 4)))
	v181 = base.B2i32(base.Ui32(v180) < base.Ui32(v120))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v181)
	if base.Ui32(v180) < base.Ui32(v120) {
		goto L56
	} else {
		goto L57
	}
L4:
	;
	v159 = int32(m.ExcTag)
	v160 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
	if v163 == int32(1) {
		goto L47
	} else {
		goto L48
	}
L5:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 152, 4)))
	v31 = m.T0[v30].(func(*base.Module, int32, int32, int32) int32)(m, v22, v26, v10+int32(36))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	if v31 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v34 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v34)
	v185 = int32(0)
	goto L1
L8:
	;
	goto L9
L9:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
	if v36 != int32(-1) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v121 = m.G1
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+int32(372))), 0, 4)))
	goto L37
L11:
	;
	v39 = m.G1
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(372))), 0, 4)))
	goto L14
L12:
	;
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18519724)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4)))
	v115 = F__ZN13Binary_string4copyEPKcm(m, l2+int32(4), v113, v114)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L4
	} else {
		goto L36
	}
L14:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 2136, 4)))
	if base.Ui32(v43) < base.Ui32(v36) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v45 = m.G1
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(372))), 0, 4)))
	goto L18
L16:
	;
	v74 = v36
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4))) = v74
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4)))
	if base.Ui32(v78) < base.Ui32(v74) {
		goto L24
	} else {
		goto L25
	}
L18:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 2516, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 1204, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4)))
	if v52 == int32(18519724) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v63 = int32(8412719)
	goto L21
L20:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 860, 4)))
	m.T0[v59].(func(*base.Module, int32, int32))(m, v10+int32(136), l1)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L4
	} else {
		goto L22
	}
L21:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 2136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v64
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v63
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v48, int32(1), int32(1301), v51, v10+int32(16))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L4
	} else {
		goto L23
	}
L22:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 136, 4)))
	v63 = v62
	goto L21
L23:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 2136, 4)))
	v74 = v73
	goto L17
L24:
	;
	v81 = l2 + int32(4)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if base.Ui32(v82) < base.Ui32(v74) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18519724)
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
	v107 = F__ZN13Binary_string4copyEPKcm(m, l2+int32(4), v106, v74)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L4
	} else {
		goto L35
	}
L27:
	;
	v84 = F__ZN13Binary_string10real_allocEm(m, v81, v74)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L4
	} else {
		goto L30
	}
L28:
	;
	v87 = v78
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18519724)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
	v91 = F__ZN13Binary_string4copyEPKcm(m, v81, v90, v87)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L4
	} else {
		goto L31
	}
L30:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4)))
	v87 = v86
	goto L29
L31:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v95 = v93 - v94
	if v95 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	base.MemoryFill(m, v96+v94, int32(0), v95)
	goto L34
L33:
	;
	goto L34
L34:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v100
	goto L10
L35:
	;
	goto L10
L36:
	;
	goto L10
L37:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 2136, 4)))
	if base.Ui32(v120) <= base.Ui32(v125) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v127 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v127)
	v185 = l2
	goto L1
L39:
	;
	goto L40
L40:
	;
	v129 = m.G1
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(372))), 0, 4)))
	goto L41
L41:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 2516, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 1204, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4)))
	if v136 == int32(18519724) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v147 = int32(8412719)
	goto L44
L43:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 860, 4)))
	m.T0[v143].(func(*base.Module, int32, int32))(m, v10+int32(136), l1)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L4
	} else {
		goto L45
	}
L44:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 2136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v148
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v147
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v132, int32(1), int32(1301), v135, v10)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L4
	} else {
		goto L46
	}
L45:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 136, 4)))
	v147 = v146
	goto L44
L46:
	;
	goto L3
L47:
	;
	v166 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v166)
	goto L50
L48:
	;
	goto L49
L49:
	;
	{
		m.ExcTag = uint32(v159)
		m.ExcVals[0] = uint64(v160)
		m.ExcPending = 1
	}
	goto L54
L50:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
	F_my_free(m, v168)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	goto L49
L52:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	goto L51
L54:
	;
	return int32(0)
L55:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L56:
	;
	v184 = int32(0)
	goto L58
L57:
	;
	v184 = l2
	goto L58
L58:
	;
	v185 = v184
	goto L1
L59:
	;
	v193 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v193)
	goto L62
L60:
	;
	goto L61
L61:
	;
	m.G0 = v10 + int32(144)
	return v185
L62:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
	F_my_free(m, v195)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	goto L61
L64:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L54
	} else {
		goto L66
	}
L65:
	;
	goto L63
L66:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt16binlog_type_infoEv(m *base.Module, l0 int32, l1 int32) {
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
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v28 int32
	_ = v28
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 240, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		v8 = v5 & int32(255)
		v10 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v10)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 19, 1))) = uint8(v8)
		v13 = int32(2)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 18, 1))) = uint8(v13)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v13
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(18519724)
		v28 = v10 ^ v8 | int32(1024)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v28)
		return
	}
}
func F__ZNK16Type_handler_fbtI5Inet620Type_collection_inetE12cmp_item_fbt7compareEPK8cmp_item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int64
	_ = v7
	var v8 int64
	_ = v8
	var v10 int64
	_ = v10
	var v12 int64
	_ = v12
	var v15 int64
	_ = v15
	var v17 int64
	_ = v17
	var v19 int64
	_ = v19
	var v21 int64
	_ = v21
	var v42 int64
	_ = v42
	var v43 int64
	_ = v43
	var v78 int64
	_ = v78
	var v80 int64
	_ = v80
	var v115 int64
	_ = v115
	var v116 int64
	_ = v116
	var v151 int64
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 8)))
	v8 = int64(56)
	v10 = int64(65280)
	v12 = int64(40)
	v15 = int64(16711680)
	v17 = int64(24)
	v19 = int64(4278190080)
	v21 = int64(8)
	v42 = v7<<(uint(v8)%64) | v7&v10<<(uint(v12)%64) | (v7&v15<<(uint(v17)%64) | v7&v19<<(uint(v21)%64)) | (int64(base.Ui64(v7)>>(uint(v21)%64))&v19 | int64(base.Ui64(v7)>>(uint(v17)%64))&v15 | (int64(base.Ui64(v7)>>(uint(v12)%64))&v10 | int64(base.Ui64(v7)>>(uint(v8)%64))))
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 17, 8)))
	v78 = v43<<(uint(v8)%64) | v43&v10<<(uint(v12)%64) | (v43&v15<<(uint(v17)%64) | v43&v19<<(uint(v21)%64)) | (int64(base.Ui64(v43)>>(uint(v21)%64))&v19 | int64(base.Ui64(v43)>>(uint(v17)%64))&v15 | (int64(base.Ui64(v43)>>(uint(v12)%64))&v10 | int64(base.Ui64(v43)>>(uint(v8)%64))))
	v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9, 8)))
	v115 = v80<<(uint(v8)%64) | v80&v10<<(uint(v12)%64) | (v80&v15<<(uint(v17)%64) | v80&v19<<(uint(v21)%64)) | (int64(base.Ui64(v80)>>(uint(v21)%64))&v19 | int64(base.Ui64(v80)>>(uint(v17)%64))&v15 | (int64(base.Ui64(v80)>>(uint(v12)%64))&v10 | int64(base.Ui64(v80)>>(uint(v8)%64))))
	v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9, 8)))
	v151 = v116<<(uint(v8)%64) | v116&v10<<(uint(v12)%64) | (v116&v15<<(uint(v17)%64) | v116&v19<<(uint(v21)%64)) | (int64(base.Ui64(v116)>>(uint(v21)%64))&v19 | int64(base.Ui64(v116)>>(uint(v17)%64))&v15 | (int64(base.Ui64(v116)>>(uint(v12)%64))&v10 | int64(base.Ui64(v116)>>(uint(v8)%64))))
	v153 = base.B2i32(v151 == v115)
	if v151 == v115 {
		v154 = base.B2i32(base.Ui64(v78) < base.Ui64(v42))
	} else {
		v154 = base.B2i32(base.Ui64(v151) < base.Ui64(v115))
	}
	if v151 == v115 {
		v157 = base.B2i32(base.Ui64(v42) < base.Ui64(v78))
	} else {
		v157 = base.B2i32(base.Ui64(v115) < base.Ui64(v151))
	}
	return v154 - v157
}
func F__ZNK16Type_handler_fbtI5Inet620Type_collection_inetE13Item_eq_valueEP3THDPK19Type_cmp_attributesP4ItemS9_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v30, v30__h uint64
	_, _ = v30, v30__h
	var v33 int32
	_ = v33
	v6 = m.G0
	v8 = v6 - int32(48)
	m.G0 = v8
	v13 = F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m, v8+int32(31), l3, int32(1))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 47, 1))) = uint8(v13)
		v18 = int32(0)
		v22 = F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m, v8+int32(14), l4, int32(1))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			if v22 != 0 {
				v33 = v18
			} else {
				v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 47, 1))))
				if v24&int32(1) != 0 {
					v33 = v18
				} else {
					v28, v28__h = base.Simd_p_v128_load_rng(m, v8, int32(31), int32(14), int32(33))
					v30, v30__h = base.Simd_p_v128_load_nc(m, v8, int32(14))
					__sv1, __sv1__h = base.Simd_p_i8x16_eq(v28, v28__h, v30, v30__h)
					v33 = base.Simd_p_i8x16_all_true(__sv1, __sv1__h)
				}
			}
			m.G0 = v8 + int32(48)
			return v33
		}
	}
}
func F__ZNK16Type_handler_fbtI5Inet620Type_collection_inetE24stored_field_cmp_to_itemEP3THDP5FieldP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	v5 = m.G0
	v7 = v5 + int32(-64)
	m.G0 = v7
	v12 = F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m, v5+int32(-17), l3, int32(1))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 63, 1))) = uint8(v12)
	v17 = int32(0)
	if v12 != 0 {
		v103 = v17
		goto L3
	} else {
		goto L4
	}
L3:
	;
	m.G0 = v7 - int32(-64)
	return v103
L4:
	;
	v18 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))) = v18
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 2))) = uint16(v18)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 8))) = int64(73014444032)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v5 + int32(-38)
	goto L5
L5:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 136, 4)))
	v31 = m.T0[v30].(func(*base.Module, int32, int32) int32)(m, l2, v5+int32(-56))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if v31 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L7:
	;
	v33 = int32(m.ExcTag)
	v34 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v7
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))))
	if v37 == int32(1) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	v40 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))) = uint8(v40)
	goto L12
L10:
	;
	goto L11
L11:
	;
	{
		m.ExcTag = uint32(v33)
		m.ExcVals[0] = uint64(v34)
		m.ExcPending = 1
	}
	goto L1
L12:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	F_my_free(m, v42)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L11
L14:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L1
	} else {
		goto L16
	}
L15:
	;
	goto L13
L16:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L17:
	;
	v54 = int32(0)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
	if v58 == v54 {
		v83 = v54
		goto L21
	} else {
		goto L22
	}
L18:
	;
	v87 = v17
	goto L19
L19:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))))
	if v88 != int32(1) {
		v103 = v87
		goto L3
	} else {
		goto L29
	}
L20:
	;
	v87 = v54 - v83
	goto L19
L21:
	;
	goto L20
L22:
	;
	v64 = v5 + int32(-17)
	v65 = v57
	v66 = v58
	goto L23
L23:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
	if v70 == v71 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v83 = v70 - v71
	goto L21
L25:
	;
	v73 = int32(1)
	v78 = v66 - v73
	if v78 != 0 {
		v64 = v64 + v73
		v65 = v65 + v73
		v66 = v78
		goto L23
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	goto L24
L28:
	;
	v83 = v54
	goto L21
L29:
	;
	v91 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))) = uint8(v91)
	goto L30
L30:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	F_my_free(m, v93)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v103 = v87
	goto L3
L32:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L1
	} else {
		goto L34
	}
L33:
	;
	goto L31
L34:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNK16Type_handler_fbtI5Inet620Type_collection_inetE25make_packed_sort_key_partEPhP4ItemPK15SORT_FIELD_ATTRP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66, v66__h uint64
	_, _ = v66, v66__h
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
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
				v48 = m.ExcPending
				if v48 != 0 {
					return int32(0)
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
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v29)
				m.ExcVals[0] = uint64(v30)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
		if v50&int32(1) != 0 {
			v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))))
			if v53 == int32(1) {
				v56 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v56)
				v70 = v56
			} else {
				v59 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v59)
				v63 = l1 + v59
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				v65 = int32(0)
				v66, v66__h = base.Simd_p_fx119(m, v64, v65, v63)
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
				v70 = v69
			}
		} else {
			v63 = l1
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			v65 = int32(0)
			v66, v66__h = base.Simd_p_fx119(m, v64, v65, v63)
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
			v70 = v69
		}
		v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
		if v71 == int32(1) {
			v74 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v74)
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			F_my_free(m, v76)
			mBase = m.M
			v78 = m.ExcPending
			if v78 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v84 = m.ExcPending
				if v84 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				m.G0 = v8 + int32(48)
				return v70
			}
		} else {
			m.G0 = v8 + int32(48)
			return v70
		}
	}
}
func F__ZNK16Type_handler_fbtI5Inet620Type_collection_inetE44Item_func_in_fix_comparator_compatible_typesEP3THDP12Item_func_in(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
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
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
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
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
	if v6&int32(1) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
	v40 = v38 - int32(1)
	if v40 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L2:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
	if v9 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v13 = v9
	v16 = v12
	goto L4
L4:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v19 = F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item(m, v18)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
	v31 = v29 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))) = uint16(v31)
	goto L1
L6:
	;
	return int32(0)
L7:
	;
	if v19 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v28 = v13 - int32(1)
	if v28 != 0 {
		v13 = v28
		v16 = v16 + int32(4)
		goto L4
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	goto L5
L11:
	;
	goto L1
L12:
	;
	v75 = int32(1)
	v76 = F__ZN12Item_func_in31value_list_convert_const_to_intEP3THD(m, l2, l1)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L6
	} else {
		goto L24
	}
L13:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v46 = v43 + int32(4)
	v50 = v40
	goto L14
L14:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 284, 4)))
	v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v51)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L6
	} else {
		goto L17
	}
L15:
	;
	v67 = F__ZN12Item_func_in41fix_for_scalar_comparison_using_cmp_itemsEP3THDj(m, l2, l1, int32(1))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L6
	} else {
		goto L22
	}
L16:
	;
	goto L15
L17:
	;
	if v54 == int32(0) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 800, 4)))
	v60 = m.T0[v59].(func(*base.Module, int32) int32)(m, v51)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L6
	} else {
		goto L19
	}
L19:
	;
	if v60 != 0 {
		goto L16
	} else {
		goto L20
	}
L20:
	;
	v65 = v50 - int32(1)
	if v65 != 0 {
		v46 = v46 + int32(4)
		v50 = v65
		goto L14
	} else {
		goto L21
	}
L21:
	;
	goto L12
L22:
	;
	return v67
L23:
	;
	return v93
L24:
	;
	if v76 != 0 {
		v93 = v75
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 132, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 676, 4)))
	v84 = m.T0[v83].(func(*base.Module, int32, int32, int32, int32) int32)(m, v78, l1, l2, v79-int32(1))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L6
	} else {
		goto L26
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4))) = v84
	if v84 == int32(0) {
		v93 = v75
		goto L23
	} else {
		goto L27
	}
L27:
	;
	F__ZN12Item_func_in13fix_in_vectorEv(m, l2)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L6
	} else {
		goto L28
	}
L28:
	;
	v93 = int32(0)
	goto L23
}
func F__ZNK16Type_handler_row29make_typedef_constructor_itemEP3THDRK11sp_type_defP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int64
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int64
	_ = v53
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	if l3 == int32(0) {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v11
		v13 = int32(0)
		F_my_error(m, int32(1210), v13, v7)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			v63 = v13
			m.G0 = v7 + int32(16)
			return v63
		}
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v22 = F_alloc_root(m, v20, int32(136))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			m.ExcPending = 0
			m.G0 = v7
			F__ZSt9terminatev(m)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v22 == int32(0) {
				v63 = int32(0)
				m.G0 = v7 + int32(16)
				return v63
			} else {
				v33 = F__ZN4ItemC2EP3THD(m, v22, l1)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(16254416)
				v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 68, 2))))
				v38 = v36 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 68, 2))) = uint16(v38)
				F__ZN9Item_args13set_argumentsEP3THDR4ListI4ItemE(m, v33+int32(80), l1, l3)
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					v44 = int32(m.ExcTag)
					v45 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v48 = F__ZN16Item_basic_valueD2Ev(m, v33)
					mBase = m.M
					v49 = m.ExcPending
					if v49 != 0 {
					} else {
						{
							m.ExcTag = uint32(v44)
							m.ExcVals[0] = uint64(v45)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					v51 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 112, 1))) = uint8(v51)
					v53 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 104, 8))) = v53
					v55 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 128, 1))) = uint8(v55)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 120, 8))) = v53
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 96, 4))) = int32(16771772)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(16770908)
					v63 = v33
					m.G0 = v7 + int32(16)
					return v63
				}
			}
		}
	}
}
func F__ZNK16Type_handler_row30make_const_item_for_comparisonEP3THDP4ItemPKS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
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
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 112, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return int32(0)
L2:
	;
	return int32(0)
L3:
	;
	if v7 != int32(17) {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 112, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, l3)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	if v15 != int32(17) {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 684, 4)))
	v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	if v21 == int32(0) {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v27 = v21 - int32(1)
	goto L9
L9:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 692, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32, int32) int32)(m, l2, v27)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L2
	} else {
		goto L11
	}
L10:
	;
	goto L1
L11:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 688, 4)))
	v37 = m.T0[v36].(func(*base.Module, int32, int32) int32)(m, l3, v27)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L2
	} else {
		goto L12
	}
L12:
	;
	F__Z18resolve_const_itemP3THDPP4ItemS2_(m, l1, v33, v37)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L2
	} else {
		goto L13
	}
L13:
	;
	v42 = v27 - int32(1)
	if v42 != int32(-1) {
		v27 = v42
		goto L9
	} else {
		goto L14
	}
L14:
	;
	goto L10
}

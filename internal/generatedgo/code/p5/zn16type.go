package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt5storeEd(m *base.Module, l0 int32, l1 float64) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19, v19__h uint64
	_, _ = v19, v19__h
	v4 = m.G0
	v6 = v4 - int32(528)
	m.G0 = v6
	base.MemoryFill(m, v6, int32(0), int32(516))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 520, 8))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16058324)
	F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, v6)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v19, v19__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v18, int32(0), v19, v19__h)
		m.G0 = v6 + int32(528)
		return int32(1)
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE12cmp_item_fbt11store_valueEP4Item(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v11 = F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m, v6+int32(12), l1, int32(1))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v11)
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9, 4))) = v14
		m.G0 = v6 + int32(16)
		return
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE12cmp_item_fbt3cmpEP4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = int32(-1)
	v13 = F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m, v7+int32(11), l1, int32(1))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		if v13 != 0 {
			v23 = v9
		} else {
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
			if v17&int32(1) != 0 {
				v23 = v9
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9, 4)))
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 11, 4)))
				v23 = base.B2i32(v20 != v21)
			}
		}
		m.G0 = v7 + int32(16)
		return v23
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE13Item_copy_fbtD2Ev(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16914968)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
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
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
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
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE14Item_cache_fbtD0Ev(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16912936)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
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
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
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
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE17Item_typecast_fbt10val_nativeEP3THDP6Native(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = int32(1)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v16 = F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m, v8+int32(11), v14, v10)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v16)
		if v16 == int32(0) {
			v26 = F__ZN13Binary_string4copyEPKcm(m, l2, v8+int32(11), int32(4))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				v28 = v26
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v28)
				m.G0 = v8 + int32(16)
				return v28
			}
		} else {
			v28 = v10
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v28)
			m.G0 = v8 + int32(16)
			return v28
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt15make_send_fieldEP10Send_field(m *base.Module, l0 int32, l1 int32) {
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
	var v23 int32
	_ = v23
	var v25 int64
	_ = v25
	F__ZN5Field15make_send_fieldEP10Send_field(m, l0, l1)
	mBase = m.M
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		v7 = base.AtomicLoad32_8u(m, int32(27748652), int32(0))
		if v7&int32(1) != 0 {
			v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748644, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v25
			return
		} else {
			v11 = F___cxa_guard_acquire(m, int32(27748652))
			mBase = m.M
			v12 = m.ExcPending
			if v12 != 0 {
				return
			} else {
				if v11 == int32(0) {
					v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748644, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v25
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748640, 0, 4))) = int32(16910360)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748644, 0, 8))) = int64(0)
					F___cxa_guard_release(m, int32(27748652))
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						return
					} else {
						v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748644, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v25
						return
					}
				}
			}
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt29do_field_fbt_native_to_binaryEPK10Copy_field(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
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
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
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
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	v2 = int32(0)
	v4 = m.G0
	v6 = v4 - int32(32)
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = v2
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 2))) = uint16(v2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 8))) = int64(21474836480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = v6 + int32(26)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 136, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32, int32) int32)(m, v17, v6+int32(8))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		v33 = int32(m.ExcTag)
		v34 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v6
		v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 1))))
		if v37 == int32(1) {
			v40 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 1))) = uint8(v40)
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
			F_my_free(m, v42)
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				m.ExcPending = 0
				m.G0 = v6
				F__ZSt9terminatev(m)
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v33)
					m.ExcVals[0] = uint64(v34)
					m.ExcPending = 1
				}
				return
			}
		} else {
			{
				m.ExcTag = uint32(v33)
				m.ExcVals[0] = uint64(v34)
				m.ExcPending = 1
			}
			return
		}
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 4)))
		v30 = m.T0[v29].(func(*base.Module, int32, int32, int32, int32) int32)(m, v24, v25, v26, int32(18519724))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			v33 = int32(m.ExcTag)
			v34 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v6
			v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 1))))
			if v37 == int32(1) {
				v40 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 1))) = uint8(v40)
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
				F_my_free(m, v42)
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					m.ExcPending = 0
					m.G0 = v6
					F__ZSt9terminatev(m)
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v33)
						m.ExcVals[0] = uint64(v34)
						m.ExcPending = 1
					}
					return
				}
			} else {
				{
					m.ExcTag = uint32(v33)
					m.ExcVals[0] = uint64(v34)
					m.ExcPending = 1
				}
				return
			}
		} else {
			v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 1))))
			if v52 == int32(1) {
				v55 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 1))) = uint8(v55)
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
				F_my_free(m, v57)
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
					m.ExcPending = 0
					m.G0 = v6
					F__ZSt9terminatev(m)
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v6 + int32(32)
					return
				}
			} else {
				m.G0 = v6 + int32(32)
				return
			}
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt5storeEd(m *base.Module, l0 int32, l1 float64) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	v4 = m.G0
	v6 = v4 - int32(528)
	m.G0 = v6
	base.MemoryFill(m, v6, int32(0), int32(516))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 520, 8))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16058324)
	F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, v6)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(0)
		m.G0 = v6 + int32(528)
		return int32(1)
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt5storeExb(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	v3 = l2
	v5 = m.G0
	v7 = v5 - int32(544)
	m.G0 = v7
	v10 = v7 + int32(8)
	base.MemoryFill(m, v10, int32(0), int32(516))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 536, 1))) = uint8(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 528, 8))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = int32(16058420)
	F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, v10)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(0)
		m.G0 = v7 + int32(544)
		return int32(1)
	}
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE12cmp_item_fbt3cmpEP4Item(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v26 int32
	_ = v26
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v9 = int32(-1)
	v13 = F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m, v7+int32(15), l1, int32(1))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		if v13 != 0 {
			v26 = v9
		} else {
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
			if v17&int32(1) != 0 {
				v26 = v9
			} else {
				v21, v21__h = base.Simd_p_v128_load(m, l0, int32(9))
				v23, v23__h = base.Simd_p_v128_load(m, v7, int32(15))
				__sv1, __sv1__h = base.Simd_p_i8x16_ne(v21, v21__h, v23, v23__h)
				v26 = base.Simd_p_v128_any_true(__sv1, __sv1__h)
			}
		}
		m.G0 = v7 + int32(32)
		return v26
	}
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE16Item_literal_fbt10val_nativeEP3THDP6Native(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZN13Binary_string4copyEPKcm(m, l2, l0+int32(84), int32(16))
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE16Item_literal_fbt5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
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
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v120 int64
	_ = v120
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(144)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 2))) = uint16(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 8))) = int64(442381631488)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v9 + int32(34)
	v24 = base.AtomicLoad32_8u(m, int32(27748728), v4)
	if v24&int32(1) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	goto L7
L2:
	;
	v28 = F___cxa_guard_acquire(m, int32(27748728))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return
L4:
	;
	if v28 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748716, 0, 4))) = int32(16916312)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748720, 0, 8))) = int64(0)
	F___cxa_guard_release(m, int32(27748728))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	goto L1
L7:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748720, 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748724, 0, 4)))
	v45 = F__ZN6String6appendEPKcm(m, l1, v42, v44)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))))
	if v138 == int32(1) {
		goto L42
	} else {
		goto L43
	}
L9:
	;
	v119 = int32(m.ExcTag)
	v120 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v9
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))))
	if v123 == int32(1) {
		goto L34
	} else {
		goto L35
	}
L10:
	;
	v47 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 143, 1))) = uint8(v47)
	v52 = F__ZN6String6appendEPKcm(m, l1, v9+int32(143), int32(1))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(18519836)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
	if base.Ui32(v56) <= base.Ui32(int32(39)) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	if v71 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L13:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
	v71 = v70
	goto L12
L14:
	;
	v62 = F__ZN13Binary_string10real_allocEm(m, v9+int32(16), int32(40))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L9
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	v67 = F__ZNK5Inet69to_stringEPcm(m, l0+int32(84), v66)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L9
	} else {
		goto L19
	}
L17:
	;
	if v62 != 0 {
		goto L13
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v67
	v71 = v67
	goto L12
L20:
	;
	v108 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 143, 1))) = uint8(v108)
	v113 = F__ZN6String6appendEPKcm(m, l1, v9+int32(143), int32(1))
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L9
	} else {
		goto L33
	}
L21:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v76 = v75 + v71
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v77) <= base.Ui32(v76) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v79) <= base.Ui32(int32(4095)) {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	goto L24
L24:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v96 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+v76)), 0, 1))) = uint8(v96)
	if v71 != 0 {
		goto L30
	} else {
		goto L31
	}
L25:
	;
	v85 = v79<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v85
	v87 = v85
	goto L27
L26:
	;
	v87 = v79
	goto L27
L27:
	;
	v91 = F__ZN13Binary_string11realloc_rawEm(m, l1+int32(4), v87+v76)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L9
	} else {
		goto L28
	}
L28:
	;
	if v91 != 0 {
		goto L20
	} else {
		goto L29
	}
L29:
	;
	goto L24
L30:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	base.MemoryCopy(m, v98+v99, v74, v71)
	goto L32
L31:
	;
	goto L32
L32:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v102 + v71
	goto L20
L33:
	;
	goto L8
L34:
	;
	v126 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))) = uint8(v126)
	goto L37
L35:
	;
	goto L36
L36:
	;
	{
		m.ExcTag = uint32(v119)
		m.ExcVals[0] = uint64(v120)
		m.ExcPending = 1
	}
	goto L3
L37:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	F_my_free(m, v128)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	goto L36
L39:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L3
	} else {
		goto L41
	}
L40:
	;
	goto L38
L41:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L42:
	;
	v141 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))) = uint8(v141)
	goto L45
L43:
	;
	goto L44
L44:
	;
	m.G0 = v9 + int32(144)
	return
L45:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	F_my_free(m, v143)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	goto L44
L47:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L3
	} else {
		goto L49
	}
L48:
	;
	goto L46
L49:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE17Item_typecast_fbt18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18519836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(281474976710695)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item(m, v10)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 != 0 {
			v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
			v17 = v15 | int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v17)
		} else {
		}
		return int32(0)
	}
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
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
	var v56 int32
	_ = v56
	var v57 int64
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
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
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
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
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257, v257__h uint64
	_, _ = v257, v257__h
	var v266 int32
	_ = v266
	var v279 int32
	_ = v279
	var v280 int64
	_ = v280
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v323, v323__h uint64
	_, _ = v323, v323__h
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	v10 = m.G0
	v12 = v10 + int32(-64)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v22 = base.AtomicLoad32_8u(m, int32(27748728), int32(0))
	if v22&int32(1) != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	if v16 == int32(27748716) {
		goto L10
	} else {
		goto L11
	}
L4:
	;
	v26 = F___cxa_guard_acquire(m, int32(27748728))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if v26 == int32(0) {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748716, 0, 4))) = int32(16916312)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748720, 0, 8))) = int64(0)
	F___cxa_guard_release(m, int32(27748728))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	goto L3
L8:
	;
	m.G0 = v12 - int32(-64)
	return v342
L9:
	;
	if v54 != 0 {
		goto L81
	} else {
		goto L82
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l0
	v42 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v42
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 8))) = int64(68719476752)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 2))) = uint16(v42)
	goto L13
L11:
	;
	goto L12
L12:
	;
	v75 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v75
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 2))) = uint16(v75)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = int64(171798691840)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v10 + int32(-42)
	goto L27
L13:
	;
	v48 = m.G1
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(372))), 0, 4)))
	goto L16
L15:
	;
	v56 = int32(m.ExcTag)
	v57 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 1))))
	if v60 == int32(1) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 152, 4)))
	v54 = m.T0[v53].(func(*base.Module, int32, int32, int32) int32)(m, l1, v51, v12)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	goto L9
L18:
	;
	v63 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 1))) = uint8(v63)
	goto L21
L19:
	;
	goto L20
L20:
	;
	{
		m.ExcTag = uint32(v56)
		m.ExcVals[0] = uint64(v57)
		m.ExcPending = 1
	}
	goto L1
L21:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	F_my_free(m, v65)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L20
L23:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L1
	} else {
		goto L25
	}
L24:
	;
	goto L22
L25:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L26:
	;
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 1))))
	if v306 != int32(1) {
		v342 = v299
		goto L8
	} else {
		goto L75
	}
L27:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 148, 4)))
	v88 = m.T0[v87].(func(*base.Module, int32, int32) int32)(m, l1, v12)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v299 = v266
	goto L26
L29:
	;
	v279 = int32(m.ExcTag)
	v280 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 1))))
	if v283 == int32(1) {
		goto L67
	} else {
		goto L68
	}
L30:
	;
	if v88 == int32(0) {
		v299 = int32(1)
		goto L26
	} else {
		goto L31
	}
L31:
	;
	v93 = m.G0
	v95 = v93 - int32(1072)
	m.G0 = v95
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	if v97 != int32(18519724) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	m.G0 = v95 + int32(1072)
	goto L28
L33:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 13, 1))))
	if v102&int32(32) != 0 {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	goto L35
L35:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 4)))
	if v188 != int32(16) {
		goto L54
	} else {
		goto L55
	}
L36:
	;
	if l2 == int32(0) {
		v266 = v119
		goto L32
	} else {
		goto L43
	}
L37:
	;
	v106 = v95 + int32(32)
	v113 = F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m, v95+int32(560), int32(18519836), v106, int32(40), v97, v101, v100, v100)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L29
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v117 = F__ZN5Inet612ascii_to_fbtEPKcm(m, l0, v101, v100)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L29
	} else {
		goto L42
	}
L40:
	;
	v115 = F__ZN5Inet612ascii_to_fbtEPKcm(m, l0, v106, v113)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L29
	} else {
		goto L41
	}
L41:
	;
	v119 = v115
	goto L36
L42:
	;
	v119 = v117
	goto L36
L43:
	;
	if v119 == int32(0) {
		v266 = v119
		goto L32
	} else {
		goto L44
	}
L44:
	;
	v124 = m.G1
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124+int32(372))), 0, 4)))
	goto L45
L45:
	;
	v128 = int32(1)
	v131 = base.AtomicLoad32_8u(m, int32(27748728), int32(0))
	if v131&v128 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748720, 0, 4)))
	v151 = v95 + int32(36)
	v153 = int32(512)
	base.MemoryFill(m, v151, int32(0), v153)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 32, 4))) = int32(16058220)
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 548, 4))) = v157
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 552, 4))) = v159
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 556, 4))) = v161
	v164 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v151, v153, v157, v159, v161)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L29
	} else {
		goto L51
	}
L47:
	;
	v135 = F___cxa_guard_acquire(m, int32(27748728))
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L29
	} else {
		goto L48
	}
L48:
	;
	if v135 == int32(0) {
		goto L46
	} else {
		goto L49
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748716, 0, 4))) = int32(16916312)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748720, 0, 8))) = int64(0)
	F___cxa_guard_release(m, int32(27748728))
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L29
	} else {
		goto L50
	}
L50:
	;
	goto L46
L51:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519940, 0, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 40, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 2516, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 2100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 16, 4))) = v149
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 20, 4))) = v151
	v180 = m.T0[v168].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v95+int32(560), int32(512), v171, v95+int32(16))
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L29
	} else {
		goto L52
	}
L52:
	;
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v127, int32(1), int32(1292), v95+int32(560))
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L29
	} else {
		goto L53
	}
L53:
	;
	v266 = v128
	goto L32
L54:
	;
	v191 = int32(1)
	if l2 == int32(0) {
		v266 = v191
		goto L32
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
	v256 = int32(0)
	base.Simd_p_fx0(m, v255, l0)
	v266 = v256
	goto L32
L57:
	;
	v194 = m.G1
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194+int32(372))), 0, 4)))
	goto L58
L58:
	;
	v200 = base.AtomicLoad32_8u(m, int32(27748728), int32(0))
	if v200&int32(1) != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748720, 0, 4)))
	v220 = v95 + int32(36)
	v222 = int32(512)
	base.MemoryFill(m, v220, int32(0), v222)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 32, 4))) = int32(16058220)
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 548, 4))) = v226
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 552, 4))) = v228
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 556, 4))) = v230
	v233 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v220, v222, v226, v228, v230)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L29
	} else {
		goto L64
	}
L60:
	;
	v204 = F___cxa_guard_acquire(m, int32(27748728))
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L29
	} else {
		goto L61
	}
L61:
	;
	if v204 == int32(0) {
		goto L59
	} else {
		goto L62
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748716, 0, 4))) = int32(16916312)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748720, 0, 8))) = int64(0)
	F___cxa_guard_release(m, int32(27748728))
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L29
	} else {
		goto L63
	}
L63:
	;
	goto L59
L64:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519940, 0, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 40, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 2516, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 2100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = v218
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4))) = v220
	v247 = m.T0[v237].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v95+int32(560), int32(512), v240, v95)
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L29
	} else {
		goto L65
	}
L65:
	;
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v197, int32(1), int32(1292), v95+int32(560))
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L29
	} else {
		goto L66
	}
L66:
	;
	v266 = v191
	goto L32
L67:
	;
	v286 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 1))) = uint8(v286)
	goto L70
L68:
	;
	goto L69
L69:
	;
	{
		m.ExcTag = uint32(v279)
		m.ExcVals[0] = uint64(v280)
		m.ExcPending = 1
	}
	goto L1
L70:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	F_my_free(m, v288)
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	goto L69
L72:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L1
	} else {
		goto L74
	}
L73:
	;
	goto L71
L74:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L75:
	;
	v309 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 1))) = uint8(v309)
	goto L76
L76:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	F_my_free(m, v311)
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L1
	} else {
		goto L80
	}
L79:
	;
	v342 = v299
	goto L8
L80:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L81:
	;
	v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 1))))
	if v327 != int32(1) {
		v342 = v54
		goto L8
	} else {
		goto L84
	}
L82:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v320 == l0 {
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v322 = int32(0)
	base.Simd_p_fx0(m, v320, l0)
	goto L81
L84:
	;
	v330 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 1))) = uint8(v330)
	goto L85
L85:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	F_my_free(m, v332)
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	v342 = v54
	goto L8
L87:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v340 = m.ExcPending
	if v340 != 0 {
		goto L1
	} else {
		goto L89
	}
L88:
	;
	goto L86
L89:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE6in_fbt7cmp_fbtEPvPKvS6_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int64
	_ = v8
	var v9 int64
	_ = v9
	var v11 int64
	_ = v11
	var v13 int64
	_ = v13
	var v16 int64
	_ = v16
	var v18 int64
	_ = v18
	var v20 int64
	_ = v20
	var v22 int64
	_ = v22
	var v43 int64
	_ = v43
	var v44 int64
	_ = v44
	var v79 int64
	_ = v79
	var v81 int64
	_ = v81
	var v116 int64
	_ = v116
	var v117 int64
	_ = v117
	var v152 int64
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	v9 = int64(56)
	v11 = int64(65280)
	v13 = int64(40)
	v16 = int64(16711680)
	v18 = int64(24)
	v20 = int64(4278190080)
	v22 = int64(8)
	v43 = v8<<(uint(v9)%64) | v8&v11<<(uint(v13)%64) | (v8&v16<<(uint(v18)%64) | v8&v20<<(uint(v22)%64)) | (int64(base.Ui64(v8)>>(uint(v22)%64))&v20 | int64(base.Ui64(v8)>>(uint(v18)%64))&v16 | (int64(base.Ui64(v8)>>(uint(v13)%64))&v11 | int64(base.Ui64(v8)>>(uint(v9)%64))))
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
	v79 = v44<<(uint(v9)%64) | v44&v11<<(uint(v13)%64) | (v44&v16<<(uint(v18)%64) | v44&v20<<(uint(v22)%64)) | (int64(base.Ui64(v44)>>(uint(v22)%64))&v20 | int64(base.Ui64(v44)>>(uint(v18)%64))&v16 | (int64(base.Ui64(v44)>>(uint(v13)%64))&v11 | int64(base.Ui64(v44)>>(uint(v9)%64))))
	v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v116 = v81<<(uint(v9)%64) | v81&v11<<(uint(v13)%64) | (v81&v16<<(uint(v18)%64) | v81&v20<<(uint(v22)%64)) | (int64(base.Ui64(v81)>>(uint(v22)%64))&v20 | int64(base.Ui64(v81)>>(uint(v18)%64))&v16 | (int64(base.Ui64(v81)>>(uint(v13)%64))&v11 | int64(base.Ui64(v81)>>(uint(v9)%64))))
	v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v152 = v117<<(uint(v9)%64) | v117&v11<<(uint(v13)%64) | (v117&v16<<(uint(v18)%64) | v117&v20<<(uint(v22)%64)) | (int64(base.Ui64(v117)>>(uint(v22)%64))&v20 | int64(base.Ui64(v117)>>(uint(v18)%64))&v16 | (int64(base.Ui64(v117)>>(uint(v13)%64))&v11 | int64(base.Ui64(v117)>>(uint(v9)%64))))
	v154 = base.B2i32(v152 == v116)
	if v152 == v116 {
		v155 = base.B2i32(base.Ui64(v79) < base.Ui64(v43))
	} else {
		v155 = base.B2i32(base.Ui64(v152) < base.Ui64(v116))
	}
	if v152 == v116 {
		v158 = base.B2i32(base.Ui64(v43) < base.Ui64(v79))
	} else {
		v158 = base.B2i32(base.Ui64(v116) < base.Ui64(v152))
	}
	return v155 - v158
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE6in_fbt9get_valueEP4Item(m *base.Module, l0 int32, l1 int32) int32 {
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v12 = F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m, v7+int32(15), l1, int32(1))
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 == int32(0) {
			v20 = int32(28)
			base.Simd_p_fx474(m, v7, l0)
			v24 = l0 + v20
		} else {
			v24 = int32(0)
		}
		m.G0 = v7 + int32(32)
		return v24
	}
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32) {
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
	var v17 int32
	_ = v17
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
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int64
	_ = v40
	var v45 int32
	_ = v45
	var v48 int64
	_ = v48
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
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
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	v11 = m.G0
	v13 = v11 - int32(544)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v15 != 0 {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
		v21 = v16
	} else {
		v17 = m.G1
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(372))), 0, 4)))
		v21 = v20
	}
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 10364, 4)))
	if int32(2) <= v22 {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
		v29 = base.AtomicLoad32_8u(m, int32(27748740), int32(0))
		if v29&int32(1) != 0 {
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v54 != 0 {
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 32, 4)))
				v60 = v55
			} else {
				v56 = m.G1
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(372))), 0, 4)))
				v60 = v59
			}
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748732, 0, 4)))
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
			m.T0[v66].(func(*base.Module, int32, int32))(m, v13+int32(32), l1)
			mBase = m.M
			v68 = m.ExcPending
			if v68 != 0 {
				return
			} else {
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
				if v26 != 0 {
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 344, 4)))
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 352, 4)))
					v73 = v72
					v74 = v71
				} else {
					v73 = int32(0)
					v74 = int32(0)
				}
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519940, 0, 4)))
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 40, 4)))
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 2516, 4)))
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 1464, 4)))
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16248, 4)))
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 688, 4)))
				v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 64, 4)))
				v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(16))), 0, 4))) = v86
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(20))), 0, 4))) = v83
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v62
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v69
				if v74 != 0 {
					v94 = v74
				} else {
					v94 = int32(8951523)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v94
				if v73 != 0 {
					v97 = v73
				} else {
					v97 = int32(8951523)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v97
				v103 = m.T0[v77].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v13+int32(32), int32(512), v80, v13)
				mBase = m.M
				v104 = m.ExcPending
				if v104 != 0 {
					return
				} else {
					F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v60, int32(1), int32(1292), v13+int32(32))
					mBase = m.M
					v110 = m.ExcPending
					if v110 != 0 {
						return
					} else {
						m.G0 = v13 + int32(544)
						return
					}
				}
			}
		} else {
			v33 = F___cxa_guard_acquire(m, int32(27748740))
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return
			} else {
				if v33 == int32(0) {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					if v54 != 0 {
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 32, 4)))
						v60 = v55
					} else {
						v56 = m.G1
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(372))), 0, 4)))
						v60 = v59
					}
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748732, 0, 4)))
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
					m.T0[v66].(func(*base.Module, int32, int32))(m, v13+int32(32), l1)
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
						return
					} else {
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
						if v26 != 0 {
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 344, 4)))
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 352, 4)))
							v73 = v72
							v74 = v71
						} else {
							v73 = int32(0)
							v74 = int32(0)
						}
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519940, 0, 4)))
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 40, 4)))
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 2516, 4)))
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 1464, 4)))
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16248, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 688, 4)))
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 64, 4)))
						v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(16))), 0, 4))) = v86
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(20))), 0, 4))) = v83
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v62
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v69
						if v74 != 0 {
							v94 = v74
						} else {
							v94 = int32(8951523)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v94
						if v73 != 0 {
							v97 = v73
						} else {
							v97 = int32(8951523)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v97
						v103 = m.T0[v77].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v13+int32(32), int32(512), v80, v13)
						mBase = m.M
						v104 = m.ExcPending
						if v104 != 0 {
							return
						} else {
							F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v60, int32(1), int32(1292), v13+int32(32))
							mBase = m.M
							v110 = m.ExcPending
							if v110 != 0 {
								return
							} else {
								m.G0 = v13 + int32(544)
								return
							}
						}
					}
				} else {
					v37 = F__ZL5inet6v(m)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						v39 = int32(m.ExcTag)
						v40 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v13
						F___cxa_guard_abort(m, int32(27748740))
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
						} else {
							{
								m.ExcTag = uint32(v39)
								m.ExcVals[0] = uint64(v40)
								m.ExcPending = 1
							}
						}
						return
					} else {
						v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748732, 0, 8))) = v48
						F___cxa_guard_release(m, int32(27748740))
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return
						} else {
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							if v54 != 0 {
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 32, 4)))
								v60 = v55
							} else {
								v56 = m.G1
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(372))), 0, 4)))
								v60 = v59
							}
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748732, 0, 4)))
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
							m.T0[v66].(func(*base.Module, int32, int32))(m, v13+int32(32), l1)
							mBase = m.M
							v68 = m.ExcPending
							if v68 != 0 {
								return
							} else {
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
								if v26 != 0 {
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 344, 4)))
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 352, 4)))
									v73 = v72
									v74 = v71
								} else {
									v73 = int32(0)
									v74 = int32(0)
								}
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519940, 0, 4)))
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 40, 4)))
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 2516, 4)))
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 1464, 4)))
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16248, 4)))
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 688, 4)))
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 64, 4)))
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(16))), 0, 4))) = v86
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(20))), 0, 4))) = v83
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v62
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v69
								if v74 != 0 {
									v94 = v74
								} else {
									v94 = int32(8951523)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v94
								if v73 != 0 {
									v97 = v73
								} else {
									v97 = int32(8951523)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v97
								v103 = m.T0[v77].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v13+int32(32), int32(512), v80, v13)
								mBase = m.M
								v104 = m.ExcPending
								if v104 != 0 {
									return
								} else {
									F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v60, int32(1), int32(1292), v13+int32(32))
									mBase = m.M
									v110 = m.ExcPending
									if v110 != 0 {
										return
									} else {
										m.G0 = v13 + int32(544)
										return
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		m.G0 = v13 + int32(544)
		return
	}
}

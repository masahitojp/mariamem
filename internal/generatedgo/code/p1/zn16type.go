package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE13Item_copy_fbtD2Ev(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16930744)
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
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE14Item_cache_fbtD0Ev(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16928700)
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
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE17Item_typecast_fbt18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18522012)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(281474976710692)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item(m, v10)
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
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE6in_fbt7cmp_fbtEPvPKvS7_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v16 int32
	_ = v16
	v4 = m.G0
	v5 = int32(16)
	v6 = v4 - v5
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = l2
	v16 = F__ZN4UUIDILb0EE3cmpERK25st_mysql_const_lex_stringS3_(m, v6+int32(8), v6)
	mBase = m.M
	m.G0 = v6 + v5
	return v16
}
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt12store_nativeERK6Native(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66, v66__h uint64
	_, _ = v66, v66__h
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 6, 1))))
	if base.Ui32(int32(94)) < base.Ui32((v6-int32(1))&int32(255)) {
		v65 = int32(0)
		v66, v66__h = base.Simd_p_fx119(m, v5, v65, v4)
		return int32(0)
	} else {
		v13 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 1))))
		if int32(0) <= v13 {
			v65 = int32(0)
			v66, v66__h = base.Simd_p_fx119(m, v5, v65, v4)
			return int32(0)
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765688, 0, 4)))
			if v17 != 0 {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765684, 0, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765680, 0, 4)))
				base.MemoryCopy(m, v4+v19, v5+v22, v17)
			} else {
			}
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765700, 0, 4)))
			if v26 != 0 {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765696, 0, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765692, 0, 4)))
				base.MemoryCopy(m, v4+v28, v5+v31, v26)
			} else {
			}
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765712, 0, 4)))
			if v35 != 0 {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765708, 0, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765704, 0, 4)))
				base.MemoryCopy(m, v4+v37, v5+v40, v35)
			} else {
			}
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765724, 0, 4)))
			if v44 != 0 {
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765720, 0, 4)))
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765716, 0, 4)))
				base.MemoryCopy(m, v4+v46, v5+v49, v44)
			} else {
			}
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765736, 0, 4)))
			if v53 == int32(0) {
				return int32(0)
			} else {
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765732, 0, 4)))
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765728, 0, 4)))
				base.MemoryCopy(m, v4+v57, v5+v60, v53)
				return int32(0)
			}
		}
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt13store_decimalEPK10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23, v23__h uint64
	_, _ = v23, v23__h
	v4 = m.G0
	v6 = v4 - int32(528)
	m.G0 = v6
	base.MemoryFill(m, v6+int32(12), int32(0), int32(512))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 524, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = int32(16060672)
	F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, v6+int32(8))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v23, v23__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v22, int32(0), v23, v23__h)
		m.G0 = v6 + int32(528)
		return int32(1)
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt6unpackEPhPKhS7_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v90, v90__h uint64
	_, _ = v90, v90__h
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v10 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(18521900)
	v18 = F__ZNK10StringPack6unpackEPhPKhS2_j(m, v8+int32(8), v8+v10, l2, l3, l4)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 22, 1))))
		if base.Ui32(int32(94)) < base.Ui32((v22-int32(1))&int32(255)) {
			v90, v90__h = base.Simd_p_fx302(m, v8, l1)
		} else {
			v29 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))))
			if int32(0) <= v29 {
				v90, v90__h = base.Simd_p_fx302(m, v8, l1)
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765688, 0, 4)))
				if v33 != 0 {
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765684, 0, 4)))
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765680, 0, 4)))
					base.MemoryCopy(m, l1+v35, v38+(v8+int32(16)), v33)
				} else {
				}
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765700, 0, 4)))
				if v44 != 0 {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765696, 0, 4)))
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765692, 0, 4)))
					base.MemoryCopy(m, l1+v46, v49+(v8+int32(16)), v44)
				} else {
				}
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765712, 0, 4)))
				if v55 != 0 {
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765708, 0, 4)))
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765704, 0, 4)))
					base.MemoryCopy(m, l1+v57, v60+(v8+int32(16)), v55)
				} else {
				}
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765724, 0, 4)))
				if v66 != 0 {
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765720, 0, 4)))
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765716, 0, 4)))
					base.MemoryCopy(m, l1+v68, v71+(v8+int32(16)), v66)
				} else {
				}
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765736, 0, 4)))
				if v77 == int32(0) {
				} else {
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765732, 0, 4)))
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765728, 0, 4)))
					base.MemoryCopy(m, l1+v81, v84+(v8+int32(16)), v77)
				}
			}
		}
		m.G0 = v8 + int32(32)
		return v18
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE14Item_cache_fbtD2Ev(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16937756)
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
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE17Item_typecast_fbt5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v41 int32
	_ = v41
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
	var v54 int32
	_ = v54
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v11 = F__ZN6String6appendEPKcm(m, l1, int32(8897171), int32(5))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 296, 4)))
		m.T0[v16].(func(*base.Module, int32, int32, int32))(m, v14, l1, l2)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			v21 = F__ZN6String6appendEPKcm(m, l1, int32(8919266), int32(4))
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return
			} else {
				v25 = base.AtomicLoad32_8u(m, int32(27751144), int32(0))
				if v25&int32(1) != 0 {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751136, 0, 4)))
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751140, 0, 4)))
					v46 = F__ZN6String6appendEPKcm(m, l1, v43, v45)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return
					} else {
						v48 = int32(41)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v48)
						v53 = F__ZN6String6appendEPKcm(m, l1, v7+int32(15), int32(1))
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							return
						} else {
							m.G0 = v7 + int32(16)
							return
						}
					}
				} else {
					v29 = F___cxa_guard_acquire(m, int32(27751144))
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						return
					} else {
						if v29 == int32(0) {
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751136, 0, 4)))
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751140, 0, 4)))
							v46 = F__ZN6String6appendEPKcm(m, l1, v43, v45)
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return
							} else {
								v48 = int32(41)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v48)
								v53 = F__ZN6String6appendEPKcm(m, l1, v7+int32(15), int32(1))
								mBase = m.M
								v54 = m.ExcPending
								if v54 != 0 {
									return
								} else {
									m.G0 = v7 + int32(16)
									return
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751132, 0, 4))) = int32(16935240)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751136, 0, 8))) = int64(0)
							F___cxa_guard_release(m, int32(27751144))
							mBase = m.M
							v41 = m.ExcPending
							if v41 != 0 {
								return
							} else {
								v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751136, 0, 4)))
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751140, 0, 4)))
								v46 = F__ZN6String6appendEPKcm(m, l1, v43, v45)
								mBase = m.M
								v47 = m.ExcPending
								if v47 != 0 {
									return
								} else {
									v48 = int32(41)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v48)
									v53 = F__ZN6String6appendEPKcm(m, l1, v7+int32(15), int32(1))
									mBase = m.M
									v54 = m.ExcPending
									if v54 != 0 {
										return
									} else {
										m.G0 = v7 + int32(16)
										return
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
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt10val_nativeEP6Native(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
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
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v5) <= base.Ui32(int32(15)) {
		v10 = F__ZN13Binary_string10real_allocEm(m, l1, int32(16))
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			if v10 != 0 {
				v70 = int32(1)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(16)
				v17 = int32(0)
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765800, 0, 4)))
				if v21 != 0 {
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765792, 0, 4)))
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765796, 0, 4)))
					base.MemoryCopy(m, v18+v23, v19+v26, v21)
				} else {
				}
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765812, 0, 4)))
				if v30 != 0 {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765804, 0, 4)))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765808, 0, 4)))
					base.MemoryCopy(m, v18+v32, v19+v35, v30)
				} else {
				}
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765824, 0, 4)))
				if v39 != 0 {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765816, 0, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765820, 0, 4)))
					base.MemoryCopy(m, v18+v41, v19+v44, v39)
				} else {
				}
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765836, 0, 4)))
				if v48 != 0 {
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765828, 0, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765832, 0, 4)))
					base.MemoryCopy(m, v18+v50, v19+v53, v48)
				} else {
				}
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765848, 0, 4)))
				if v57 == int32(0) {
					v70 = v17
				} else {
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765840, 0, 4)))
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765844, 0, 4)))
					base.MemoryCopy(m, v18+v61, v19+v64, v57)
					v70 = v17
				}
			}
			return v70
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(16)
		v17 = int32(0)
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765800, 0, 4)))
		if v21 != 0 {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765792, 0, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765796, 0, 4)))
			base.MemoryCopy(m, v18+v23, v19+v26, v21)
		} else {
		}
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765812, 0, 4)))
		if v30 != 0 {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765804, 0, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765808, 0, 4)))
			base.MemoryCopy(m, v18+v32, v19+v35, v30)
		} else {
		}
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765824, 0, 4)))
		if v39 != 0 {
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765816, 0, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765820, 0, 4)))
			base.MemoryCopy(m, v18+v41, v19+v44, v39)
		} else {
		}
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765836, 0, 4)))
		if v48 != 0 {
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765828, 0, 4)))
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765832, 0, 4)))
			base.MemoryCopy(m, v18+v50, v19+v53, v48)
		} else {
		}
		v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765848, 0, 4)))
		if v57 == int32(0) {
			v70 = v17
		} else {
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765840, 0, 4)))
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765844, 0, 4)))
			base.MemoryCopy(m, v18+v61, v19+v64, v57)
			v70 = v17
		}
		return v70
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE12cmp_item_fbt12cmp_not_nullEPK5Value(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v40 int32
	_ = v40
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
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v69 int32
	_ = v69
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v142 int32
	_ = v142
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v171 int32
	_ = v171
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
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
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v256 int32
	_ = v256
	v6 = m.G0
	v8 = v6 - int32(48)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 13, 1))))
	if v13&int32(32) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9, 4)))
	m.G0 = v8 + int32(48)
	v237 = int32(16)
	v240 = int32(-16711936)
	v242 = int32(8)
	v246 = int32(base.Ui32((v233^base.I32_rotr(v233, v237))&v240)>>(uint(v242)%32)) ^ base.I32_rotr(v233, v242)
	v256 = int32(base.Ui32((v232^base.I32_rotr(v232, v237))&v240)>>(uint(v242)%32)) ^ base.I32_rotr(v232, v242)
	return base.B2i32(base.Ui32(v256) < base.Ui32(v246)) - base.B2i32(base.Ui32(v246) < base.Ui32(v256))
L2:
	;
	v17 = v8 + int32(15)
	v19 = v8 + int32(32)
	v26 = F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m, v8+int32(20), int32(18522012), v19, int32(16), v12, v11, v10, v10)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v131 = v8 + int32(15)
	v132 = int32(0)
	if base.Ui32(v10-int32(16)) < base.Ui32(int32(-9)) {
		goto L34
	} else {
		goto L35
	}
L5:
	;
	return int32(0)
L6:
	;
	v30 = int32(0)
	if base.Ui32(v26-int32(16)) < base.Ui32(int32(-9)) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L1
L8:
	;
	goto L7
L9:
	;
	goto L10
L10:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	if v40 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L7
L12:
	;
	if v101&int32(255) == int32(46) {
		goto L29
	} else {
		goto L30
	}
L13:
	;
	v99 = v30
	v100 = v30
	v101 = v30
	goto L12
L14:
	;
	goto L15
L15:
	;
	v48 = int32(0)
	v49 = v8 + int32(33)
	v50 = v40
	v51 = v30
	v52 = v30
	goto L16
L16:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+v56)), 1, 1))))
	if v58&int32(4) != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	v99 = v88
	v100 = v89
	v101 = v50
	goto L12
L18:
	;
	if base.Ui32(v19+v26) <= base.Ui32(v49) {
		v99 = v88
		v100 = v89
		v101 = v50
		goto L12
	} else {
		goto L27
	}
L19:
	;
	if int32(2) < v48 {
		goto L11
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	if v50 != int32(46) {
		goto L11
	} else {
		goto L24
	}
L22:
	;
	v69 = base.I32_extend8_s(v50) + v51*int32(10) - int32(48)
	if int32(255) < v69 {
		goto L11
	} else {
		goto L23
	}
L23:
	;
	v88 = v69
	v89 = v52
	v90 = v48 + int32(1)
	goto L18
L24:
	;
	if v48 == int32(0) {
		goto L11
	} else {
		goto L25
	}
L25:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v52)), 0, 1))) = uint8(v51)
	if int32(2) < v52 {
		goto L11
	} else {
		goto L26
	}
L26:
	;
	v85 = int32(0)
	v88 = v85
	v89 = v52 + int32(1)
	v90 = v85
	goto L18
L27:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	if v92 != 0 {
		v48 = v90
		v49 = v49 + int32(1)
		v50 = v92
		v51 = v88
		v52 = v89
		goto L16
	} else {
		goto L28
	}
L28:
	;
	goto L17
L29:
	;
	goto L7
L30:
	;
	goto L31
L31:
	;
	if v100 != int32(3) {
		goto L11
	} else {
		goto L32
	}
L32:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 3, 1))) = uint8(v99)
	goto L11
L33:
	;
	goto L1
L34:
	;
	goto L33
L35:
	;
	goto L36
L36:
	;
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
	if v142 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	goto L33
L38:
	;
	if v203&int32(255) == int32(46) {
		goto L55
	} else {
		goto L56
	}
L39:
	;
	v201 = v132
	v202 = v132
	v203 = v132
	goto L38
L40:
	;
	goto L41
L41:
	;
	v150 = int32(0)
	v151 = v11 + int32(1)
	v152 = v142
	v153 = v132
	v154 = v132
	goto L42
L42:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+v158)), 1, 1))))
	if v160&int32(4) != 0 {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	v201 = v190
	v202 = v191
	v203 = v152
	goto L38
L44:
	;
	if base.Ui32(v11+v10) <= base.Ui32(v151) {
		v201 = v190
		v202 = v191
		v203 = v152
		goto L38
	} else {
		goto L53
	}
L45:
	;
	if int32(2) < v150 {
		goto L37
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	if v152 != int32(46) {
		goto L37
	} else {
		goto L50
	}
L48:
	;
	v171 = base.I32_extend8_s(v152) + v153*int32(10) - int32(48)
	if int32(255) < v171 {
		goto L37
	} else {
		goto L49
	}
L49:
	;
	v190 = v171
	v191 = v154
	v192 = v150 + int32(1)
	goto L44
L50:
	;
	if v150 == int32(0) {
		goto L37
	} else {
		goto L51
	}
L51:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v154)), 0, 1))) = uint8(v153)
	if int32(2) < v154 {
		goto L37
	} else {
		goto L52
	}
L52:
	;
	v187 = int32(0)
	v190 = v187
	v191 = v154 + int32(1)
	v192 = v187
	goto L44
L53:
	;
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))))
	if v194 != 0 {
		v150 = v192
		v151 = v151 + int32(1)
		v152 = v194
		v153 = v190
		v154 = v191
		goto L42
	} else {
		goto L54
	}
L54:
	;
	goto L43
L55:
	;
	goto L33
L56:
	;
	goto L57
L57:
	;
	if v202 != int32(3) {
		goto L37
	} else {
		goto L58
	}
L58:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 3, 1))) = uint8(v201)
	goto L37
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE13Item_copy_fbt8get_dateEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v13 int32
	_ = v13
	v6, v6__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l2, int32(16), v6, v6__h)
	base.Simd_p_v128_store(m, l2, int32(0), v6, v6__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(2)
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	return v13
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE14Item_cache_fbt7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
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
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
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
	var v42 int32
	_ = v42
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v9 != 0 {
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v16 != 0 {
			v42 = v3
			m.G0 = v7 + int32(16)
			return v42
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
			if v17 != int32(4) {
				v42 = v3
				m.G0 = v7 + int32(16)
				return v42
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
				v24 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 1))) = uint8(v24)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v21
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				if base.Ui32(v27) <= base.Ui32(int32(15)) {
					v33 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), int32(16))
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return int32(0)
					} else {
						if v33 != 0 {
							v42 = v3
							m.G0 = v7 + int32(16)
							return v42
						} else {
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v38 = F__ZNK5Inet49to_stringEPcm(m, v7+int32(8), v37)
							mBase = m.M
							v39 = m.ExcPending
							if v39 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v38
								v42 = l1
								m.G0 = v7 + int32(16)
								return v42
							}
						}
					}
				} else {
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v38 = F__ZNK5Inet49to_stringEPcm(m, v7+int32(8), v37)
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v38
						v42 = l1
						m.G0 = v7 + int32(16)
						return v42
					}
				}
			}
		}
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 876, 4)))
		v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			if v12 != 0 {
				v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
				if v16 != 0 {
					v42 = v3
					m.G0 = v7 + int32(16)
					return v42
				} else {
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
					if v17 != int32(4) {
						v42 = v3
						m.G0 = v7 + int32(16)
						return v42
					} else {
						v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
						v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
						v24 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 1))) = uint8(v24)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v21
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
						if base.Ui32(v27) <= base.Ui32(int32(15)) {
							v33 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), int32(16))
							mBase = m.M
							v34 = m.ExcPending
							if v34 != 0 {
								return int32(0)
							} else {
								if v33 != 0 {
									v42 = v3
									m.G0 = v7 + int32(16)
									return v42
								} else {
									v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									v38 = F__ZNK5Inet49to_stringEPcm(m, v7+int32(8), v37)
									mBase = m.M
									v39 = m.ExcPending
									if v39 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v38
										v42 = l1
										m.G0 = v7 + int32(16)
										return v42
									}
								}
							}
						} else {
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v38 = F__ZNK5Inet49to_stringEPcm(m, v7+int32(8), v37)
							mBase = m.M
							v39 = m.ExcPending
							if v39 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v38
								v42 = l1
								m.G0 = v7 + int32(16)
								return v42
							}
						}
					}
				}
			} else {
				v42 = v3
				m.G0 = v7 + int32(16)
				return v42
			}
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE14Item_cache_fbtD2Ev(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16915112)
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
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE6in_fbt9get_valueEP4Item(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v12 = F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m, v7+int32(8), l1, int32(1))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 == int32(0) {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v18
			v22 = l0 + int32(28)
		} else {
			v22 = int32(0)
		}
		m.G0 = v7 + int32(16)
		return v22
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt13store_decimalEPK10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	v4 = m.G0
	v6 = v4 - int32(528)
	m.G0 = v6
	base.MemoryFill(m, v6+int32(12), int32(0), int32(512))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 524, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = int32(16060672)
	F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, v6+int32(8))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(0)
		m.G0 = v6 + int32(528)
		return int32(1)
	}
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE16Item_literal_fbt8val_boolEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	v8 = int32(0)
	goto L1
L1:
	;
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+(l0+int32(84)))), 0, 1))))
	if v13 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	return base.B2i32(v13 != int32(0))
L3:
	;
	if v8 != int32(15) {
		v8 = v8 + int32(1)
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	goto L2
L6:
	;
	goto L5
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt29do_field_fbt_native_to_binaryEPK10Copy_field(m *base.Module, l0 int32) {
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
	v6 = v4 - int32(48)
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4))) = v2
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 2))) = uint16(v2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 8))) = int64(73014444032)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v6 + int32(30)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 136, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32, int32) int32)(m, v17, v6+int32(12))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		v33 = int32(m.ExcTag)
		v34 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v6
		v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))))
		if v37 == int32(1) {
			v40 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v40)
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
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
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 4)))
		v30 = m.T0[v29].(func(*base.Module, int32, int32, int32, int32) int32)(m, v24, v25, v26, int32(18521900))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			v33 = int32(m.ExcTag)
			v34 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v6
			v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))))
			if v37 == int32(1) {
				v40 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v40)
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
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
			v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))))
			if v52 == int32(1) {
				v55 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v55)
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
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
					m.G0 = v6 + int32(48)
					return
				}
			} else {
				m.G0 = v6 + int32(48)
				return
			}
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt5storeExb(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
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
	var v25, v25__h uint64
	_, _ = v25, v25__h
	v3 = l2
	v5 = m.G0
	v7 = v5 - int32(544)
	m.G0 = v7
	v10 = v7 + int32(8)
	base.MemoryFill(m, v10, int32(0), int32(516))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 536, 1))) = uint8(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 528, 8))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = int32(16060548)
	F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, v10)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v25, v25__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v24, int32(0), v25, v25__h)
		m.G0 = v7 + int32(544)
		return int32(1)
	}
}

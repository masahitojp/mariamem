package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK16Type_handler_bit32Column_definition_prepare_stage2EP17Column_definitionP7handlery(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int64
	_ = v14
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	if l3&int64(268435456) == int64(0) {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
		v10 = int32(4096)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v9 | v10
		v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
		if v23&v10 != 0 {
			v26 = base.I32_wrap_i64(int64(base.Ui64(v14+int64(7)) >> (uint(int64(3)) % 64)))
		} else {
			v26 = int32(base.Ui32(base.I32_wrap_i64(v14)) >> (uint(int32(3)) % 32))
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4))) = v26
	} else {
	}
	return int32(0)
}
func F__ZNK16Type_handler_bit34Item_func_round_fix_length_and_decEP15Item_func_round(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18519836)
	v10 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))) = uint8(v10)
	if base.Ui32(int32(32)) < base.Ui32(v5) {
		v16 = int32(18767636)
	} else {
		v16 = int32(18767612)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = v16
	v18 = int32(64)
	if base.Ui32(v18) <= base.Ui32(v5) {
		v21 = v18
	} else {
		v21 = v5
	}
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21<<(uint(int32(2))%32))), 16949840, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v24
	return int32(0)
}
func F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE15type_collectionEv(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	v4 = base.AtomicLoad32_8u(m, int32(27748924), int32(0))
	if v4&int32(1) != 0 {
		return int32(18763564)
	} else {
		v8 = F___cxa_guard_acquire(m, int32(27748924))
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v8 == int32(0) {
				return int32(18763564)
			} else {
				F___cxa_guard_release(m, int32(27748924))
				v16 = m.ExcPending
				if v16 != 0 {
					return int32(0)
				} else {
					return int32(18763564)
				}
			}
		}
	}
}
func F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE17Item_typecast_fbt17func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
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
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v23 int32
	_ = v23
	var v26 int64
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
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
	var v44 int64
	_ = v44
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	v4 = m.G0
	v7 = base.AtomicLoad32_8u(m, int32(27748948), int32(0))
	if v7&int32(1) != 0 {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748944, 0, 4)))
		v34 = m.G1
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(372))), 0, 4)))
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4)))
		v40 = v33 + int32(10)
		v41 = F_alloc_root(m, v38, v40)
		mBase = m.M
		v42 = m.ExcPending
		if v42 != 0 {
			return
		} else {
			v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8714156, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 8))) = v44
			v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8714164, 0, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 1))) = uint8(v47)
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748940, 0, 4)))
			v53 = F___stpcpy(m, v41+int32(8), v52)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v40
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v41
			return
		}
	} else {
		v11 = F___cxa_guard_acquire(m, int32(27748948))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return
		} else {
			if v11 == int32(0) {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748944, 0, 4)))
				v34 = m.G1
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(372))), 0, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4)))
				v40 = v33 + int32(10)
				v41 = F_alloc_root(m, v38, v40)
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					return
				} else {
					v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8714156, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 8))) = v44
					v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8714164, 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 1))) = uint8(v47)
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748940, 0, 4)))
					v53 = F___stpcpy(m, v41+int32(8), v52)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v40
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v41
					return
				}
			} else {
				v15 = F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9singletonEv(m)
				mBase = m.M
				v16 = m.ExcPending
				if v16 != 0 {
					v17 = int32(m.ExcTag)
					v18 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v4
					F___cxa_guard_abort(m, int32(27748948))
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
					} else {
						{
							m.ExcTag = uint32(v17)
							m.ExcVals[0] = uint64(v18)
							m.ExcPending = 1
						}
					}
					return
				} else {
					v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748940, 0, 8))) = v26
					F___cxa_guard_release(m, int32(27748948))
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						return
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748944, 0, 4)))
						v34 = m.G1
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(372))), 0, 4)))
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4)))
						v40 = v33 + int32(10)
						v41 = F_alloc_root(m, v38, v40)
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return
						} else {
							v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8714156, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 8))) = v44
							v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8714164, 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 1))) = uint8(v47)
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748940, 0, 4)))
							v53 = F___stpcpy(m, v41+int32(8), v52)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v40
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v41
							return
						}
					}
				}
			}
		}
	}
}
func F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE28max_display_length_for_fieldERK11Conv_source(m *base.Module, l0 int32, l1 int32) int32 {
	return int32(36)
}
func F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE32Column_definition_fix_attributesEP17Column_definition(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(36)
	return int32(0)
}
func F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt8sql_typeER6String(m *base.Module, l0 int32, l1 int32) {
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
	v6 = base.AtomicLoad32_8u(m, int32(27748904), int32(0))
	if v6&int32(1) != 0 {
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748896, 0, 4)))
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748900, 0, 4)))
		F__ZN6String9set_asciiEPKcm(m, l1, v32, v34)
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			return
		} else {
			return
		}
	} else {
		v10 = F___cxa_guard_acquire(m, int32(27748904))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return
		} else {
			if v10 == int32(0) {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748896, 0, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748900, 0, 4)))
				F__ZN6String9set_asciiEPKcm(m, l1, v32, v34)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return
				} else {
					return
				}
			} else {
				v14 = F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9singletonEv(m)
				mBase = m.M
				v15 = m.ExcPending
				if v15 != 0 {
					v16 = int32(m.ExcTag)
					v17 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v3
					F___cxa_guard_abort(m, int32(27748904))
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
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748896, 0, 8))) = v25
					F___cxa_guard_release(m, int32(27748904))
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return
					} else {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748896, 0, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748900, 0, 4)))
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
func F__ZNK16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE13make_cmp_itemEP3THDPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v19 int32
	_ = v19
	var v23, v23__h uint64
	_, _ = v23, v23__h
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(28))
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(18519724)
			v19 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 1))) = uint8(v19)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16938576)
			v23, v23__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v7, int32(9), v23, v23__h)
		} else {
		}
		return v7
	}
}
func F__ZNK16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE17Item_typecast_fbt12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v63 int64
	_ = v63
	var v67 int32
	_ = v67
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(128))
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16258368)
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
			v43 = int32(60)
			base.Simd_p_fx114(m, l0, v9)
			v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v47)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16277044)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v51
			v53 = int32(84)
			base.Simd_p_fx115(m, l0, v9)
			v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = v57
			v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 1))) = uint8(v59)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16360184)
			v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16936564)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v63
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v67
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v9
		} else {
		}
		return v9
	}
}
func F__ZNK16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt4packEPhPKh(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763624, 0, 4)))
	if v10 != 0 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763616, 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763620, 0, 4)))
		base.MemoryCopy(m, v12+(v7+int32(16)), l2+v17, v10)
	} else {
	}
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763636, 0, 4)))
	if v21 != 0 {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763628, 0, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763632, 0, 4)))
		base.MemoryCopy(m, v23+(v7+int32(16)), l2+v28, v21)
	} else {
	}
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763648, 0, 4)))
	if v32 != 0 {
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763640, 0, 4)))
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763644, 0, 4)))
		base.MemoryCopy(m, v34+(v7+int32(16)), l2+v39, v32)
	} else {
	}
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763660, 0, 4)))
	if v43 != 0 {
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763652, 0, 4)))
		v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763656, 0, 4)))
		base.MemoryCopy(m, v45+(v7+int32(16)), l2+v50, v43)
	} else {
	}
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763672, 0, 4)))
	if v54 != 0 {
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763664, 0, 4)))
		v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763668, 0, 4)))
		base.MemoryCopy(m, v56+(v7+int32(16)), l2+v61, v54)
	} else {
	}
	v64 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v64
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = int32(18519724)
	v72 = F__ZNK10StringPack4packEPhPKh(m, v7+int32(8), l1, v7+v64)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		return int32(0)
	} else {
		m.G0 = v7 + int32(32)
		return v72
	}
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE15type_collectionEv(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	v4 = base.AtomicLoad32_8u(m, int32(27748656), int32(0))
	if v4&int32(1) != 0 {
		return int32(18763084)
	} else {
		v8 = F___cxa_guard_acquire(m, int32(27748656))
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v8 == int32(0) {
				return int32(18763084)
			} else {
				F___cxa_guard_release(m, int32(27748656))
				v16 = m.ExcPending
				if v16 != 0 {
					return int32(0)
				} else {
					return int32(18763084)
				}
			}
		}
	}
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE18Item_save_in_fieldEP4ItemP5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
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
	var v36 int32
	_ = v36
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
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int64
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	v6 = m.G0
	v8 = v6 - int32(784)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 236, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 == l0 {
			v17 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v17
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 2))) = uint16(v17)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 8))) = int64(3289944948736)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v8 + int32(18)
			v26 = m.G1
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(372))), 0, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 152, 4)))
			v32 = m.T0[v31].(func(*base.Module, int32, int32, int32) int32)(m, l1, v29, v8)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				v53 = int32(m.ExcTag)
				v54 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))))
				if v57 == int32(1) {
					v60 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))) = uint8(v60)
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
					F_my_free(m, v62)
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v70 = m.ExcPending
						if v70 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v53)
							m.ExcVals[0] = uint64(v54)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v53)
						m.ExcVals[0] = uint64(v54)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				if v32 == int32(0) {
					v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
					if v36 != int32(1) {
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						if v41 != 0 {
							v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
							v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 102, 1))))
							v46 = v42 & (v43 ^ int32(-1))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))) = uint8(v46)
						} else {
						}
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 88, 4)))
						v50 = m.T0[v49].(func(*base.Module, int32, int32) int32)(m, l2, v8)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							v53 = int32(m.ExcTag)
							v54 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))))
							if v57 == int32(1) {
								v60 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))) = uint8(v60)
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
								F_my_free(m, v62)
								mBase = m.M
								v64 = m.ExcPending
								if v64 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v70 = m.ExcPending
									if v70 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v53)
										m.ExcVals[0] = uint64(v54)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v53)
									m.ExcVals[0] = uint64(v54)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							v75 = v50
							v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))))
							if v76 != int32(1) {
								v91 = v75
								m.G0 = v8 + int32(784)
								return v91
							} else {
								v79 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))) = uint8(v79)
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
								F_my_free(m, v81)
								mBase = m.M
								v83 = m.ExcPending
								if v83 != 0 {
									m.ExcPending = 0
									m.G0 = v8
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
									v91 = v75
									m.G0 = v8 + int32(784)
									return v91
								}
							}
						}
					} else {
						v39 = F__Z34set_field_to_null_with_conversionsP5Fieldb(m, l2, l3)
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
							v53 = int32(m.ExcTag)
							v54 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))))
							if v57 == int32(1) {
								v60 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))) = uint8(v60)
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
								F_my_free(m, v62)
								mBase = m.M
								v64 = m.ExcPending
								if v64 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v70 = m.ExcPending
									if v70 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v53)
										m.ExcVals[0] = uint64(v54)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v53)
									m.ExcVals[0] = uint64(v54)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							v75 = v39
							v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))))
							if v76 != int32(1) {
								v91 = v75
								m.G0 = v8 + int32(784)
								return v91
							} else {
								v79 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))) = uint8(v79)
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
								F_my_free(m, v81)
								mBase = m.M
								v83 = m.ExcPending
								if v83 != 0 {
									m.ExcPending = 0
									m.G0 = v8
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
									v91 = v75
									m.G0 = v8 + int32(784)
									return v91
								}
							}
						}
					}
				} else {
					v39 = F__Z34set_field_to_null_with_conversionsP5Fieldb(m, l2, l3)
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						v53 = int32(m.ExcTag)
						v54 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))))
						if v57 == int32(1) {
							v60 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))) = uint8(v60)
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
							F_my_free(m, v62)
							mBase = m.M
							v64 = m.ExcPending
							if v64 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v70 = m.ExcPending
								if v70 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v53)
									m.ExcVals[0] = uint64(v54)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v53)
								m.ExcVals[0] = uint64(v54)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						v75 = v39
						v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))))
						if v76 != int32(1) {
							v91 = v75
							m.G0 = v8 + int32(784)
							return v91
						} else {
							v79 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))) = uint8(v79)
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
							F_my_free(m, v81)
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								m.ExcPending = 0
								m.G0 = v8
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
								v91 = v75
								m.G0 = v8 + int32(784)
								return v91
							}
						}
					}
				}
			}
		} else {
			v72 = F__ZN4Item17save_str_in_fieldEP5Fieldb(m, l1, l2, l3)
			mBase = m.M
			v73 = m.ExcPending
			if v73 != 0 {
				return int32(0)
			} else {
				v91 = v72
				m.G0 = v8 + int32(784)
				return v91
			}
		}
	}
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE20charset_for_protocolEPK4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	return v3
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE21Item_param_val_nativeEP3THDP10Item_paramP6Native(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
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
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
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
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v140 int32
	_ = v140
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v170 int32
	_ = v170
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v246 int32
	_ = v246
	var v259 int32
	_ = v259
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v274 int64
	_ = v274
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v310 int32
	_ = v310
	v5 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(80)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 2))) = uint16(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v8 + int32(34)
	goto L2
L1:
	;
	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 1))))
	if v297 == int32(1) {
		goto L78
	} else {
		goto L79
	}
L2:
	;
	v21 = F__ZNK10Item_param16can_return_valueEv(m, l2)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v294 = v268
	goto L1
L4:
	;
	v273 = int32(m.ExcTag)
	v274 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v8
	v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 1))))
	if v277 == int32(1) {
		goto L69
	} else {
		goto L70
	}
L5:
	;
	v23 = int32(1)
	if v21 == int32(0) {
		v294 = v23
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v32 = F__ZN10Item_param6PValue7val_strEP6StringPK19Type_std_attributes(m, l2+int32(120), v8+int32(12), l2+int32(4))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	if v32 == int32(0) {
		v294 = v23
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 13, 1))))
	if v39&int32(32) != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v268 = F__ZN13Binary_string4copyEPKcm(m, l3, v8+int32(7), int32(4))
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L4
	} else {
		goto L68
	}
L10:
	;
	v43 = v8 + int32(7)
	v45 = v8 - int32(-64)
	v52 = F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m, v8+int32(52), int32(18519836), v45, int32(16), v38, v37, v36, v36)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L4
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v159 = v8 + int32(7)
	v160 = int32(0)
	if base.Ui32(v36-int32(16)) < base.Ui32(int32(-9)) {
		goto L42
	} else {
		goto L43
	}
L13:
	;
	v54 = int32(0)
	if base.Ui32(v52-int32(16)) < base.Ui32(int32(-9)) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 11, 1))) = uint8(v153)
	if v153 == int32(0) {
		goto L9
	} else {
		goto L40
	}
L15:
	;
	v153 = int32(1)
	goto L14
L16:
	;
	goto L17
L17:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
	if v64 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	v153 = v140
	goto L14
L19:
	;
	if v125&int32(255) == int32(46) {
		goto L36
	} else {
		goto L37
	}
L20:
	;
	v123 = v54
	v124 = v54
	v125 = v54
	goto L19
L21:
	;
	goto L22
L22:
	;
	v72 = int32(0)
	v73 = v45 + int32(1)
	v74 = v64
	v75 = v54
	v76 = v54
	goto L23
L23:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+v80)), 1, 1))))
	if v82&int32(4) != 0 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	v123 = v112
	v124 = v113
	v125 = v74
	goto L19
L25:
	;
	if base.Ui32(v45+v52) <= base.Ui32(v73) {
		v123 = v112
		v124 = v113
		v125 = v74
		goto L19
	} else {
		goto L34
	}
L26:
	;
	v85 = int32(1)
	if int32(2) < v72 {
		v140 = v85
		goto L18
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v98 = int32(1)
	if v74 != int32(46) {
		v140 = v98
		goto L18
	} else {
		goto L31
	}
L29:
	;
	v93 = base.I32_extend8_s(v74) + v75*int32(10) - int32(48)
	if int32(255) < v93 {
		v140 = v85
		goto L18
	} else {
		goto L30
	}
L30:
	;
	v112 = v93
	v113 = v76
	v114 = v72 + int32(1)
	goto L25
L31:
	;
	if v72 == int32(0) {
		v140 = v98
		goto L18
	} else {
		goto L32
	}
L32:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v76)), 0, 1))) = uint8(v75)
	if int32(2) < v76 {
		v140 = v98
		goto L18
	} else {
		goto L33
	}
L33:
	;
	v109 = int32(0)
	v112 = v109
	v113 = v76 + int32(1)
	v114 = v109
	goto L25
L34:
	;
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
	if v116 != 0 {
		v72 = v114
		v73 = v73 + int32(1)
		v74 = v116
		v75 = v112
		v76 = v113
		goto L23
	} else {
		goto L35
	}
L35:
	;
	goto L24
L36:
	;
	v153 = int32(1)
	goto L14
L37:
	;
	goto L38
L38:
	;
	if v124 != int32(3) {
		v140 = int32(1)
		goto L18
	} else {
		goto L39
	}
L39:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 3, 1))) = uint8(v123)
	v140 = int32(0)
	goto L18
L40:
	;
	v294 = int32(1)
	goto L1
L41:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 11, 1))) = uint8(v259)
	if v259 == int32(0) {
		goto L9
	} else {
		goto L67
	}
L42:
	;
	v259 = int32(1)
	goto L41
L43:
	;
	goto L44
L44:
	;
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	if v170 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	v259 = v246
	goto L41
L46:
	;
	if v231&int32(255) == int32(46) {
		goto L63
	} else {
		goto L64
	}
L47:
	;
	v229 = v160
	v230 = v160
	v231 = v160
	goto L46
L48:
	;
	goto L49
L49:
	;
	v178 = int32(0)
	v179 = v37 + int32(1)
	v180 = v170
	v181 = v160
	v182 = v160
	goto L50
L50:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v186)), 1, 1))))
	if v188&int32(4) != 0 {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	v229 = v218
	v230 = v219
	v231 = v180
	goto L46
L52:
	;
	if base.Ui32(v37+v36) <= base.Ui32(v179) {
		v229 = v218
		v230 = v219
		v231 = v180
		goto L46
	} else {
		goto L61
	}
L53:
	;
	v191 = int32(1)
	if int32(2) < v178 {
		v246 = v191
		goto L45
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v204 = int32(1)
	if v180 != int32(46) {
		v246 = v204
		goto L45
	} else {
		goto L58
	}
L56:
	;
	v199 = base.I32_extend8_s(v180) + v181*int32(10) - int32(48)
	if int32(255) < v199 {
		v246 = v191
		goto L45
	} else {
		goto L57
	}
L57:
	;
	v218 = v199
	v219 = v182
	v220 = v178 + int32(1)
	goto L52
L58:
	;
	if v178 == int32(0) {
		v246 = v204
		goto L45
	} else {
		goto L59
	}
L59:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+v182)), 0, 1))) = uint8(v181)
	if int32(2) < v182 {
		v246 = v204
		goto L45
	} else {
		goto L60
	}
L60:
	;
	v215 = int32(0)
	v218 = v215
	v219 = v182 + int32(1)
	v220 = v215
	goto L52
L61:
	;
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))))
	if v222 != 0 {
		v178 = v220
		v179 = v179 + int32(1)
		v180 = v222
		v181 = v218
		v182 = v219
		goto L50
	} else {
		goto L62
	}
L62:
	;
	goto L51
L63:
	;
	v259 = int32(1)
	goto L41
L64:
	;
	goto L65
L65:
	;
	if v230 != int32(3) {
		v246 = int32(1)
		goto L45
	} else {
		goto L66
	}
L66:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 3, 1))) = uint8(v229)
	v246 = int32(0)
	goto L45
L67:
	;
	v294 = int32(1)
	goto L1
L68:
	;
	goto L3
L69:
	;
	v280 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 1))) = uint8(v280)
	goto L72
L70:
	;
	goto L71
L71:
	;
	{
		m.ExcTag = uint32(v273)
		m.ExcVals[0] = uint64(v274)
		m.ExcPending = 1
	}
	goto L76
L72:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	F_my_free(m, v282)
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	goto L71
L74:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	goto L73
L76:
	;
	return int32(0)
L77:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L78:
	;
	v300 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 1))) = uint8(v300)
	goto L81
L79:
	;
	goto L80
L80:
	;
	m.G0 = v8 + int32(80)
	return v294
L81:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	F_my_free(m, v302)
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	goto L80
L83:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L76
	} else {
		goto L85
	}
L84:
	;
	goto L82
L85:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE21partition_field_checkERK25st_mysql_const_lex_stringP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 92, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4)))
		v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, v6)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			if v12 != 0 {
				v15 = int32(0)
				F_my_error(m, int32(1654), v15, v15)
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return int32(0)
				} else {
					return base.B2i32(v12 != int32(0))
				}
			} else {
				return base.B2i32(v12 != int32(0))
			}
		}
	}
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE22Item_update_null_valueEP4Item(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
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
	var v27 int64
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	v3 = m.G0
	v5 = v3 - int32(32)
	m.G0 = v5
	v7 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 20, 4))) = v7
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 24, 2))) = uint16(v7)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 8))) = int64(21474836480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4))) = v5 + int32(26)
	v16 = m.G1
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(372))), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 152, 4)))
	v24 = m.T0[v23].(func(*base.Module, int32, int32, int32) int32)(m, l1, v19, v5+int32(8))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		v26 = int32(m.ExcTag)
		v27 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v5
		v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 24, 1))))
		if v30 == int32(1) {
			v33 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 24, 1))) = uint8(v33)
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4)))
			F_my_free(m, v35)
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				m.ExcPending = 0
				m.G0 = v5
				F__ZSt9terminatev(m)
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v26)
					m.ExcVals[0] = uint64(v27)
					m.ExcPending = 1
				}
				return
			}
		} else {
			{
				m.ExcTag = uint32(v26)
				m.ExcVals[0] = uint64(v27)
				m.ExcPending = 1
			}
			return
		}
	} else {
		v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 24, 1))))
		if v45 == int32(1) {
			v48 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 24, 1))) = uint8(v48)
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4)))
			F_my_free(m, v50)
			mBase = m.M
			v52 = m.ExcPending
			if v52 != 0 {
				m.ExcPending = 0
				m.G0 = v5
				F__ZSt9terminatev(m)
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				m.G0 = v5 + int32(32)
				return
			}
		} else {
			m.G0 = v5 + int32(32)
			return
		}
	}
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE25make_packed_sort_key_partEPhP4ItemPK15SORT_FIELD_ATTRP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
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
				v68 = v56
			} else {
				v59 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v59)
				v63 = l1 + v59
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = v65
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				v68 = v67
			}
		} else {
			v63 = l1
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = v65
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			v68 = v67
		}
		v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))))
		if v69 == int32(1) {
			v72 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v72)
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
			F_my_free(m, v74)
			mBase = m.M
			v76 = m.ExcPending
			if v76 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v82 = m.ExcPending
				if v82 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				m.G0 = v8 + int32(32)
				return v68
			}
		} else {
			m.G0 = v8 + int32(32)
			return v68
		}
	}
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE27make_conversion_table_fieldEP11st_mem_rootP5TABLEjPK5Field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v35 int64
	_ = v35
	var v70 int32
	_ = v70
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
	v10 = F_alloc_root(m, v8, int32(136))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		m.ExcPending = 0
		m.G0 = v6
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
		if v10 != 0 {
			v20 = int32(0)
			v22 = int32(8951523)
			v23 = int32(1)
			v26, v26__h = 0x0, 0x0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v20
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16038456)
			v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8))) = v35
			base.Simd_p_v128_store(m, v10, int32(40), v26, v26__h)
			base.Simd_p_v128_store(m, v10, int32(56), v26, v26__h)
			base.Simd_p_v128_store(m, v10, int32(72), v26, v26__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 103, 1))) = uint8(v20)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 102, 1))) = uint8(v23)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 4))) = int32(15)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 89, 1))) = uint8(v20)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 1))) = uint8(v20)
			base.Simd_p_v128_store(m, v10, int32(116), v26, v26__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 132, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 96, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 112, 4))) = v20
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 104, 8))) = int64(4607182418800017408)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 2))) = uint16(v20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16911268)
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 96, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 96, 4))) = v70 | int32(160)
		} else {
		}
		return v10
	}
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE30Item_append_extended_type_infoEP28Send_field_extended_metadataPK4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v4
	return int32(0)
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE31Item_hybrid_func_fix_attributesEP3THDRK25st_mysql_const_lex_stringP30Type_handler_hybrid_field_typeP19Type_all_attributesPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 8))) = int64(281474976710671)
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
	v42 = F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item(m, v38)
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
	v60 = F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item(m, v59)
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
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt21memcpy_field_possibleEPK5Field(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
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
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 236, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 236, 4)))
		v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l1)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			return base.B2i32(v5 == v11)
		}
	}
}
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt8is_equalERK17Column_definition(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v9 int32
	_ = v9
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 236, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return base.B2i32(v3 == v6)
	}
}
func F__ZNK16Type_handler_fbtI5Inet620Type_collection_inetE13Item_val_boolEP4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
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
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(48)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v3
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 2))) = uint16(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = int64(73014444032)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v8 + int32(30)
	goto L1
L1:
	;
	v19 = m.G1
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(372))), 0, 4)))
	goto L4
L2:
	;
	if v27 != 0 {
		v72 = v3
		goto L15
	} else {
		goto L16
	}
L3:
	;
	v29 = int32(m.ExcTag)
	v30 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v8
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
	if v33 == int32(1) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 152, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32, int32, int32) int32)(m, l1, v22, v8+int32(12))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	goto L2
L6:
	;
	v36 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v36)
	goto L9
L7:
	;
	goto L8
L8:
	;
	{
		m.ExcTag = uint32(v29)
		m.ExcVals[0] = uint64(v30)
		m.ExcPending = 1
	}
	goto L13
L9:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	F_my_free(m, v38)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L8
L11:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L10
L13:
	;
	return int32(0)
L14:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L15:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
	if v73 == int32(1) {
		goto L22
	} else {
		goto L23
	}
L16:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	if v50 == int32(0) {
		v72 = v3
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	v57 = v53
	v59 = v50 - int32(1)
	goto L18
L18:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	v63 = base.B2i32(v61 != int32(0))
	if v61 != 0 {
		v72 = v63
		goto L15
	} else {
		goto L20
	}
L19:
	;
	v72 = v63
	goto L15
L20:
	;
	v64 = int32(1)
	if v59 != 0 {
		v57 = v57 + v64
		v59 = v59 - v64
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	v76 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v76)
	goto L25
L23:
	;
	goto L24
L24:
	;
	m.G0 = v8 + int32(48)
	return v72
L25:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	F_my_free(m, v78)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	goto L24
L27:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L13
	} else {
		goto L29
	}
L28:
	;
	goto L26
L29:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNK16Type_handler_fbtI5Inet620Type_collection_inetE14Item_get_cacheEP3THDPK4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
			v20 = base.AtomicLoad32_8u(m, int32(27748728), int32(0))
			if v20&int32(1) != 0 {
				v37 = F__ZN4ItemC2EP3THD(m, v7, l1)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 80, 4))) = int32(27748716)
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
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(16918816)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 124, 2))) = uint16(v69)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 112, 8))) = int64(73014444032)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 108, 4))) = v37 + int32(126)
					return v7
				}
			} else {
				v24 = F___cxa_guard_acquire(m, int32(27748728))
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					if v24 == int32(0) {
						v37 = F__ZN4ItemC2EP3THD(m, v7, l1)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 80, 4))) = int32(27748716)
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
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(16918816)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 124, 2))) = uint16(v69)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 112, 8))) = int64(73014444032)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 108, 4))) = v37 + int32(126)
							return v7
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748716, 0, 4))) = int32(16916312)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748720, 0, 8))) = int64(0)
						F___cxa_guard_release(m, int32(27748728))
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return int32(0)
						} else {
							v37 = F__ZN4ItemC2EP3THD(m, v7, l1)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 80, 4))) = int32(27748716)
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
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(16918816)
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
func F__ZNK16Type_handler_fbtI5Inet620Type_collection_inetE16print_item_valueEP3THDP4ItemP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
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
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int64
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	v5 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(128)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 2))) = uint16(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = int64(442381631488)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v8 + int32(22)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 148, 4)))
	v24 = m.T0[v23].(func(*base.Module, int32, int32) int32)(m, l2, v8)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		v55 = int32(m.ExcTag)
		v56 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v8
		v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))))
		if v59 == int32(1) {
			v62 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))) = uint8(v62)
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
			F_my_free(m, v64)
			mBase = m.M
			v66 = m.ExcPending
			if v66 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v74 = m.ExcPending
				if v74 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v55)
					m.ExcVals[0] = uint64(v56)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v55)
				m.ExcVals[0] = uint64(v56)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		if v24 == int32(0) {
			v78 = v5
			v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))))
			if v81 == int32(1) {
				v84 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))) = uint8(v84)
				v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
				F_my_free(m, v86)
				mBase = m.M
				v88 = m.ExcPending
				if v88 != 0 {
					m.ExcPending = 0
					m.G0 = v8
					F__ZSt9terminatev(m)
					mBase = m.M
					v94 = m.ExcPending
					if v94 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v8 + int32(128)
					return v78
				}
			} else {
				m.G0 = v8 + int32(128)
				return v78
			}
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
			v33 = F__ZN13Binary_string11realloc_rawEm(m, l3+int32(4), v30+int32(3))
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				v55 = int32(m.ExcTag)
				v56 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))))
				if v59 == int32(1) {
					v62 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))) = uint8(v62)
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
					F_my_free(m, v64)
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v74 = m.ExcPending
						if v74 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v55)
							m.ExcVals[0] = uint64(v56)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v55)
						m.ExcVals[0] = uint64(v56)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				if v33 != 0 {
					v78 = v5
					v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))))
					if v81 == int32(1) {
						v84 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))) = uint8(v84)
						v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
						F_my_free(m, v86)
						mBase = m.M
						v88 = m.ExcPending
						if v88 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v94 = m.ExcPending
							if v94 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v8 + int32(128)
							return v78
						}
					} else {
						m.G0 = v8 + int32(128)
						return v78
					}
				} else {
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
					v39 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+v30+int32(2))), 0, 1))) = uint8(v39)
					v43 = F__ZN6String6appendEPKcm(m, l3, int32(8911146), int32(1))
					mBase = m.M
					v44 = m.ExcPending
					if v44 != 0 {
						v55 = int32(m.ExcTag)
						v56 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))))
						if v59 == int32(1) {
							v62 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))) = uint8(v62)
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
							F_my_free(m, v64)
							mBase = m.M
							v66 = m.ExcPending
							if v66 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v74 = m.ExcPending
								if v74 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v55)
									m.ExcVals[0] = uint64(v56)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v55)
								m.ExcVals[0] = uint64(v56)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						if v43 != 0 {
							v78 = v5
							v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))))
							if v81 == int32(1) {
								v84 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))) = uint8(v84)
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
								F_my_free(m, v86)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v8 + int32(128)
									return v78
								}
							} else {
								m.G0 = v8 + int32(128)
								return v78
							}
						} else {
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
							v47 = F__ZN6String6appendEPKcm(m, l3, v45, v46)
							mBase = m.M
							v48 = m.ExcPending
							if v48 != 0 {
								v55 = int32(m.ExcTag)
								v56 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))))
								if v59 == int32(1) {
									v62 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))) = uint8(v62)
									v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
									F_my_free(m, v64)
									mBase = m.M
									v66 = m.ExcPending
									if v66 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v74 = m.ExcPending
										if v74 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v55)
											m.ExcVals[0] = uint64(v56)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v55)
										m.ExcVals[0] = uint64(v56)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								if v47 != 0 {
									v78 = v5
									v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))))
									if v81 == int32(1) {
										v84 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))) = uint8(v84)
										v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
										F_my_free(m, v86)
										mBase = m.M
										v88 = m.ExcPending
										if v88 != 0 {
											m.ExcPending = 0
											m.G0 = v8
											F__ZSt9terminatev(m)
											mBase = m.M
											v94 = m.ExcPending
											if v94 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v8 + int32(128)
											return v78
										}
									} else {
										m.G0 = v8 + int32(128)
										return v78
									}
								} else {
									v51 = F__ZN6String6appendEPKcm(m, l3, int32(8911146), int32(1))
									mBase = m.M
									v52 = m.ExcPending
									if v52 != 0 {
										v55 = int32(m.ExcTag)
										v56 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v8
										v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))))
										if v59 == int32(1) {
											v62 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))) = uint8(v62)
											v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
											F_my_free(m, v64)
											mBase = m.M
											v66 = m.ExcPending
											if v66 != 0 {
												m.ExcPending = 0
												m.G0 = v8
												F__ZSt9terminatev(m)
												mBase = m.M
												v74 = m.ExcPending
												if v74 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v55)
													m.ExcVals[0] = uint64(v56)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											{
												m.ExcTag = uint32(v55)
												m.ExcVals[0] = uint64(v56)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										if v51 != 0 {
											v77 = int32(0)
										} else {
											v77 = l3
										}
										v78 = v77
										v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))))
										if v81 == int32(1) {
											v84 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))) = uint8(v84)
											v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
											F_my_free(m, v86)
											mBase = m.M
											v88 = m.ExcPending
											if v88 != 0 {
												m.ExcPending = 0
												m.G0 = v8
												F__ZSt9terminatev(m)
												mBase = m.M
												v94 = m.ExcPending
												if v94 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												m.G0 = v8 + int32(128)
												return v78
											}
										} else {
											m.G0 = v8 + int32(128)
											return v78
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
func F__ZNK16Type_handler_fbtI5Inet620Type_collection_inetE17Item_typecast_fbt17func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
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
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v23 int32
	_ = v23
	var v26 int64
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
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
	var v44 int64
	_ = v44
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	v4 = m.G0
	v7 = base.AtomicLoad32_8u(m, int32(27748780), int32(0))
	if v7&int32(1) != 0 {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748776, 0, 4)))
		v34 = m.G1
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(372))), 0, 4)))
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4)))
		v40 = v33 + int32(10)
		v41 = F_alloc_root(m, v38, v40)
		mBase = m.M
		v42 = m.ExcPending
		if v42 != 0 {
			return
		} else {
			v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8714156, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 8))) = v44
			v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8714164, 0, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 1))) = uint8(v47)
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748772, 0, 4)))
			v53 = F___stpcpy(m, v41+int32(8), v52)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v40
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v41
			return
		}
	} else {
		v11 = F___cxa_guard_acquire(m, int32(27748780))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return
		} else {
			if v11 == int32(0) {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748776, 0, 4)))
				v34 = m.G1
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(372))), 0, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4)))
				v40 = v33 + int32(10)
				v41 = F_alloc_root(m, v38, v40)
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					return
				} else {
					v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8714156, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 8))) = v44
					v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8714164, 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 1))) = uint8(v47)
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748772, 0, 4)))
					v53 = F___stpcpy(m, v41+int32(8), v52)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v40
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v41
					return
				}
			} else {
				v15 = F__ZL5inet6v(m)
				mBase = m.M
				v16 = m.ExcPending
				if v16 != 0 {
					v17 = int32(m.ExcTag)
					v18 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v4
					F___cxa_guard_abort(m, int32(27748780))
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
					} else {
						{
							m.ExcTag = uint32(v17)
							m.ExcVals[0] = uint64(v18)
							m.ExcPending = 1
						}
					}
					return
				} else {
					v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748772, 0, 8))) = v26
					F___cxa_guard_release(m, int32(27748780))
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						return
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748776, 0, 4)))
						v34 = m.G1
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(372))), 0, 4)))
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4)))
						v40 = v33 + int32(10)
						v41 = F_alloc_root(m, v38, v40)
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return
						} else {
							v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8714156, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 8))) = v44
							v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8714164, 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 1))) = uint8(v47)
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748772, 0, 4)))
							v53 = F___stpcpy(m, v41+int32(8), v52)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v40
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v41
							return
						}
					}
				}
			}
		}
	}
}
func F__ZNK16Type_handler_fbtI5Inet620Type_collection_inetE25Item_func_min_max_val_strEP17Item_func_min_maxP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v12 = F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m, v7+int32(15), l1, int32(1))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 31, 1))) = uint8(v12)
		v17 = int32(0)
		if v12 != 0 {
			v34 = v17
			m.G0 = v7 + int32(32)
			return v34
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18519836)
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
			if base.Ui32(v20) <= base.Ui32(int32(39)) {
				v26 = F__ZN13Binary_string10real_allocEm(m, l2+int32(4), int32(40))
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					if v26 != 0 {
						v34 = v17
						m.G0 = v7 + int32(32)
						return v34
					} else {
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						v31 = F__ZNK5Inet69to_stringEPcm(m, v7+int32(15), v30)
						mBase = m.M
						v32 = m.ExcPending
						if v32 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v31
							v34 = l2
							m.G0 = v7 + int32(32)
							return v34
						}
					}
				}
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v31 = F__ZNK5Inet69to_stringEPcm(m, v7+int32(15), v30)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v31
					v34 = l2
					m.G0 = v7 + int32(32)
					return v34
				}
			}
		}
	}
}
func F__ZNK16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt11dtcollationEv(m *base.Module, l0 int32) int32 {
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
	v4 = base.AtomicLoad32_8u(m, int32(27748768), int32(0))
	if v4&int32(1) != 0 {
		return int32(27748756)
	} else {
		v8 = F___cxa_guard_acquire(m, int32(27748768))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v8 == int32(0) {
				return int32(27748756)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748760, 0, 8))) = int64(957777707015)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748756, 0, 4))) = int32(18519836)
				F___cxa_guard_release(m, int32(27748768))
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return int32(0)
				} else {
					return int32(27748756)
				}
			}
		}
	}
}
func F__ZNK16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt16binlog_type_infoEv(m *base.Module, l0 int32, l1 int32) {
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
		v28 = v10 ^ v8 | int32(4096)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v28)
		return
	}
}
func F__ZNK16Type_handler_row13make_cmp_itemEP3THDPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(16))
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
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16213792)
		} else {
		}
		return v7
	}
}
func F__ZNK16Type_handler_row16print_item_valueEP3THDP4ItemP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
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
	var v83 int32
	_ = v83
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
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v146 int32
	_ = v146
	var v147 int64
	_ = v147
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v165 int32
	_ = v165
	v5 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(112)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v13 + int32(26)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v15
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 2))) = uint16(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 8))) = int64(343597383680)
	goto L2
L1:
	;
	m.G0 = v13 + int32(112)
	return l3
L2:
	;
	v28 = F__ZN6String6appendEPKcm(m, l3, int32(8895735), int32(4))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v146 = int32(m.ExcTag)
	v147 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 1))))
	if v150 == int32(1) {
		goto L43
	} else {
		goto L44
	}
L5:
	;
	v37 = int32(0)
	goto L6
L6:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 684, 4)))
	v45 = m.T0[v44].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	if base.Ui32(v45) <= base.Ui32(v37) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v48 = int32(41)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 111, 1))) = uint8(v48)
	v53 = F__ZN6String6appendEPKcm(m, l3, v13+int32(111), int32(1))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L4
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	if v37 != 0 {
		goto L19
	} else {
		goto L20
	}
L12:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 1))))
	if v55 != int32(1) {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v58 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 1))) = uint8(v58)
	goto L14
L14:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	F_my_free(m, v60)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L4
	} else {
		goto L18
	}
L17:
	;
	goto L1
L18:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L19:
	;
	v69 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 111, 1))) = uint8(v69)
	v74 = F__ZN6String6appendEPKcm(m, l3, v13+int32(111), int32(1))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L4
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 688, 4)))
	v78 = m.T0[v77].(func(*base.Module, int32, int32) int32)(m, l2, v37)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L4
	} else {
		goto L24
	}
L22:
	;
	goto L21
L23:
	;
	v37 = v37 + int32(1)
	goto L6
L24:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 92, 4)))
	v82 = m.T0[v81].(func(*base.Module, int32) int32)(m, v78)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L4
	} else {
		goto L25
	}
L25:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 488, 4)))
	v88 = m.T0[v87].(func(*base.Module, int32, int32, int32, int32) int32)(m, v82, l1, v78, v13+int32(4))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L4
	} else {
		goto L26
	}
L26:
	;
	if v88 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 4)))
	if v90 == int32(0) {
		goto L23
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16784376, 0, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16784380, 0, 4)))
	v128 = F__ZN6String6appendEPKcm(m, l3, v125, v127)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L4
	} else {
		goto L42
	}
L30:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v95 = v94 + v90
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	if base.Ui32(v96) <= base.Ui32(v95) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	if base.Ui32(v98) <= base.Ui32(int32(4095)) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L33
L33:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v113 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+v95)), 0, 1))) = uint8(v113)
	if v90 != 0 {
		goto L39
	} else {
		goto L40
	}
L34:
	;
	v104 = v98<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4))) = v104
	v106 = v104
	goto L36
L35:
	;
	v106 = v98
	goto L36
L36:
	;
	v108 = F__ZN13Binary_string11realloc_rawEm(m, l3+int32(4), v95+v106)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L4
	} else {
		goto L37
	}
L37:
	;
	if v108 != 0 {
		goto L23
	} else {
		goto L38
	}
L38:
	;
	goto L33
L39:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	base.MemoryCopy(m, v115+v116, v93, v90)
	goto L41
L40:
	;
	goto L41
L41:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v119 + v90
	v37 = v37 + int32(1)
	goto L6
L42:
	;
	goto L23
L43:
	;
	v153 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 1))) = uint8(v153)
	goto L46
L44:
	;
	goto L45
L45:
	;
	{
		m.ExcTag = uint32(v146)
		m.ExcVals[0] = uint64(v147)
		m.ExcPending = 1
	}
	goto L50
L46:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	F_my_free(m, v155)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	goto L45
L48:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	goto L47
L50:
	;
	return int32(0)
L51:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNK16Type_handler_row44Item_func_in_fix_comparator_compatible_typesEP3THDP12Item_func_in(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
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
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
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
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v229, v229__h uint64
	_, _ = v229, v229__h
	var v244 int32
	_ = v244
	var v256 int32
	_ = v256
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v305 int32
	_ = v305
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v436 int32
	_ = v436
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v470 int32
	_ = v470
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v515 int32
	_ = v515
	v4 = int32(0)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
	v17 = v15 - int32(1)
	if v17 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v421 = int32(0)
	v423 = m.G0
	v425 = v423 - int32(16)
	m.G0 = v425
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 156, 4)))
	if v427 != 0 {
		goto L76
	} else {
		goto L77
	}
L2:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v21 = v18 + int32(4)
	v24 = v17
	goto L5
L3:
	;
	goto L4
L4:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 1))))
	if v66&int32(64) != 0 {
		goto L14
	} else {
		goto L15
	}
L5:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 284, 4)))
	v38 = m.T0[v37].(func(*base.Module, int32) int32)(m, v35)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	return int32(0)
L8:
	;
	if v38 == int32(0) {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 800, 4)))
	v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, v35)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	if v46 != 0 {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v51 = v24 - int32(1)
	if v51 != 0 {
		v21 = v21 + int32(4)
		v24 = v51
		goto L5
	} else {
		goto L12
	}
L12:
	;
	goto L6
L13:
	;
	v141 = m.G0
	v143 = v141 - int32(16)
	m.G0 = v143
	goto L29
L14:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 1))))
	if v69 != int32(1) {
		goto L13
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
	if v72 == int32(1) {
		v112 = v4
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L16
L18:
	;
	if v112 != 0 {
		goto L1
	} else {
		goto L27
	}
L19:
	;
	v77 = int32(4)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v82 = v79 + v77
	v87 = v72<<(uint(int32(2))%32) - v77
	goto L20
L20:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 700, 4)))
	v99 = m.T0[v98].(func(*base.Module, int32) int32)(m, v96)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L7
	} else {
		goto L22
	}
L21:
	;
	v112 = int32(1)
	goto L18
L22:
	;
	if v99 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v103 = int32(4)
	v106 = v87 - v103
	if v106 != 0 {
		v82 = v82 + v103
		v87 = v106
		goto L20
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	goto L21
L26:
	;
	v112 = v4
	goto L18
L27:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 68, 2))))
	if v124&int32(1) != 0 {
		goto L1
	} else {
		goto L28
	}
L28:
	;
	goto L13
L29:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v147 = F_alloc_root(m, v145, int32(44))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	if v147 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L31:
	;
	m.ExcPending = 0
	m.G0 = v143
	F__ZSt9terminatev(m)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L7
	} else {
		goto L33
	}
L32:
	;
	goto L30
L33:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L34:
	;
	m.G0 = v143 + int32(16)
	return v392
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4))) = int32(0)
	v392 = int32(1)
	goto L34
L36:
	;
	goto L37
L37:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 32, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = int32(16213612)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 36, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 28, 4))) = int32(16213792)
	v170 = v160 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 20, 4))) = v170
	goto L38
L38:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v174 = int32(4)
	if base.Ui32(int32(268435455)) < base.Ui32(v170) {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	if v181 == int32(0) {
		v305 = v4
		goto L46
	} else {
		goto L47
	}
L40:
	;
	m.ExcPending = 0
	m.G0 = v143
	F__ZSt9terminatev(m)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L7
	} else {
		goto L45
	}
L41:
	;
	v180 = int32(-1)
	goto L43
L42:
	;
	v180 = v170<<(uint(v174)%32) | v174
	goto L43
L43:
	;
	v181 = F_alloc_root(m, v172, v180)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L40
	} else {
		goto L44
	}
L44:
	;
	goto L39
L45:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 24, 4))) = v170
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 12, 4))) = int32(3369)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 8, 4))) = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 4, 4))) = v305
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 16, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4))) = v147
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 860, 4)))
	m.T0[v320].(func(*base.Module, int32, int32))(m, v143+int32(8), l2)
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L7
	} else {
		goto L59
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4))) = v170
	v194 = int32(4)
	v196 = v181 + v194
	if v170 == int32(0) {
		v305 = v196
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v202 = (v160 + int32(268435454)) & int32(268435455)
	if base.Ui32(int32(3)) <= base.Ui32(v202) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v205 = int32(4)
	v208 = v202 + int32(1)
	v210 = v208 & int32(536870908)
	v215 = v210
	v218 = v181 + v205
	goto L52
L50:
	;
	v256 = v194
	goto L51
L51:
	;
	v266 = v256 - v160<<(uint(int32(4))%32) + int32(12)
	v269 = v181 + v256
	goto L56
L52:
	;
	v229, v229__h = 0x11a96ac00f76720, 0x0
	base.Simd_p_v128_store(m, v218, int32(48), v229, v229__h)
	base.Simd_p_v128_store(m, v218, int32(32), v229, v229__h)
	base.Simd_p_v128_store(m, v218, int32(16), v229, v229__h)
	base.Simd_p_v128_store(m, v218, int32(0), v229, v229__h)
	v244 = v215 - int32(4)
	if v244 != 0 {
		v215 = v244
		v218 = v218 - int32(-64)
		goto L52
	} else {
		goto L54
	}
L53:
	;
	if v210 == v208 {
		v305 = v196
		goto L46
	} else {
		goto L55
	}
L54:
	;
	goto L53
L55:
	;
	v256 = v210<<(uint(v205)%32) | v205
	goto L51
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4))) = int32(16213792)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+int32(8))), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+int32(4))), 0, 4))) = int32(18519724)
	v290 = int32(16)
	v293 = v266 + v290
	if v293 != 0 {
		v266 = v293
		v269 = v269 + v290
		goto L56
	} else {
		goto L58
	}
L57:
	;
	v305 = v196
	goto L46
L58:
	;
	goto L57
L59:
	;
	v329 = F__ZN12cmp_item_row19prepare_comparatorsEP3THDRK25st_mysql_const_lex_stringPK9Item_argsj(m, v147+int32(28), l1, v143+int32(8), l2+int32(84), int32(0))
	mBase = m.M
	v330 = m.ExcPending
	if v330 != 0 {
		goto L7
	} else {
		goto L60
	}
L60:
	;
	if v329 != 0 {
		v392 = int32(1)
		goto L34
	} else {
		goto L61
	}
L61:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
	if base.Ui32(v331) <= base.Ui32(int32(1)) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v334 = int32(0)
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 24, 4))) = v334
	v392 = v334
	goto L34
L63:
	;
	goto L64
L64:
	;
	v341 = int32(0)
	v344 = int32(4)
	v345 = int32(1)
	goto L65
L65:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356+v344)), 0, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 4)))
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 8, 4)))
	v361 = m.T0[v360].(func(*base.Module, int32, int32, int32) int32)(m, v355, v341, v358)
	mBase = m.M
	v362 = m.ExcPending
	if v362 != 0 {
		goto L7
	} else {
		goto L68
	}
L66:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 24, 4))) = v369
	v378 = int32(0)
	if v369 == v378 {
		v392 = v378
		goto L34
	} else {
		goto L73
	}
L67:
	;
	v373 = v345 + int32(1)
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
	if base.Ui32(v373) < base.Ui32(v374) {
		v341 = v369
		v344 = v344 + int32(4)
		v345 = v373
		goto L65
	} else {
		goto L72
	}
L68:
	;
	if v361 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v369 = v341 + int32(1)
	goto L67
L70:
	;
	goto L71
L71:
	;
	v367 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 172, 1))) = uint8(v367)
	v369 = v341
	goto L67
L72:
	;
	goto L66
L73:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 4, 4)))
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 24, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 8, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 12, 4)))
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 16, 4)))
	F_my_qsort2(m, v382, v383, v384, v385, v386)
	mBase = m.M
	v388 = m.ExcPending
	if v388 != 0 {
		goto L7
	} else {
		goto L74
	}
L74:
	;
	v392 = v378
	goto L34
L75:
	;
	m.G0 = v425 + int32(16)
	return v515
L76:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 136, 4)))
	v429 = v421
	v432 = v421
	v436 = v427
	goto L79
L77:
	;
	goto L78
L78:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 152, 4)))
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 4, 4)))
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 860, 4)))
	m.T0[v491].(func(*base.Module, int32, int32))(m, v425+int32(8), l2)
	mBase = m.M
	v493 = m.ExcPending
	if v493 != 0 {
		goto L7
	} else {
		goto L87
	}
L79:
	;
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 152, 4)))
	v444 = v443 + v429
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4)))
	if v445 == int32(0) {
		v466 = v436
		goto L81
	} else {
		goto L82
	}
L80:
	;
	goto L78
L81:
	;
	v470 = v432 + int32(1)
	if base.Ui32(v470) < base.Ui32(v466) {
		v429 = v429 + int32(16)
		v432 = v470
		v436 = v466
		goto L79
	} else {
		goto L86
	}
L82:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444+int32(12))), 0, 4)))
	if v432 != v450 {
		v466 = v436
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 4)))
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 672, 4)))
	v454 = m.T0[v453].(func(*base.Module, int32, int32, int32) int32)(m, v445, l1, v428)
	mBase = m.M
	v455 = m.ExcPending
	if v455 != 0 {
		goto L7
	} else {
		goto L84
	}
L84:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456+v429+int32(4))), 0, 4))) = v454
	if v454 == int32(0) {
		v515 = int32(1)
		goto L75
	} else {
		goto L85
	}
L85:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 156, 4)))
	v466 = v464
	goto L81
L86:
	;
	goto L80
L87:
	;
	v499 = F__ZN12cmp_item_row19prepare_comparatorsEP3THDRK25st_mysql_const_lex_stringPK9Item_argsj(m, v487, l1, v425+int32(8), l2+int32(84), int32(0))
	mBase = m.M
	v500 = m.ExcPending
	if v500 != 0 {
		goto L7
	} else {
		goto L88
	}
L88:
	;
	v515 = v499
	goto L75
}
func F__ZNK16Type_handler_row8get_itemEP3THDPK10Item_fieldRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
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
	var v38 int32
	_ = v38
	v5 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	if l2 != 0 {
		v15 = F___dynamic_cast(m, l2, int32(16277932), int32(16893044), int32(0))
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			v19 = v15
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 768, 4)))
			v24 = m.T0[v23].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, v19, l3, v10+int32(12))
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				if v24 == int32(0) {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 688, 4)))
					v31 = m.T0[v30].(func(*base.Module, int32, int32) int32)(m, v19, v28)
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						return int32(0)
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 712, 4)))
						v35 = m.T0[v34].(func(*base.Module, int32) int32)(m, v31)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return int32(0)
						} else {
							v38 = v35
							m.G0 = v10 + int32(16)
							return v38
						}
					}
				} else {
					v38 = v5
					m.G0 = v10 + int32(16)
					return v38
				}
			}
		}
	} else {
		v19 = v5
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 768, 4)))
		v24 = m.T0[v23].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, v19, l3, v10+int32(12))
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			if v24 == int32(0) {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 688, 4)))
				v31 = m.T0[v30].(func(*base.Module, int32, int32) int32)(m, v19, v28)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 712, 4)))
					v35 = m.T0[v34].(func(*base.Module, int32) int32)(m, v31)
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						return int32(0)
					} else {
						v38 = v35
						m.G0 = v10 + int32(16)
						return v38
					}
				}
			} else {
				v38 = v5
				m.G0 = v10 + int32(16)
				return v38
			}
		}
	}
}
func F__ZNK16Type_handler_set15calc_key_lengthERK17Column_definition(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v3 = int32(8)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v9 = base.I32_div_s(v5+int32(7), v3)
	if base.Ui32(int32(4)) < base.Ui32(v9) {
		v12 = v3
	} else {
		v12 = v9
	}
	return v12
}
func F__ZNK16Type_handler_set27make_conversion_table_fieldEP11st_mem_rootP5TABLEjPK5Field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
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
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45, v45__h uint64
	_, _ = v45, v45__h
	var v54 int64
	_ = v54
	var v93 int32
	_ = v93
	var v95 int64
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v110 int32
	_ = v110
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v12 = F_alloc_root(m, l1, int32(160))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		m.ExcPending = 0
		m.G0 = v9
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
		if v12 != 0 {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 148, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 92, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 444, 4)))
			v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, l4)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(2)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v26
				v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 13, 1))))
				if v33&int32(16) != 0 {
					v36 = int32(223)
				} else {
					v36 = int32(255)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v36
				v38 = int32(0)
				v39 = int32(8951523)
				v40 = int32(1)
				v44 = v9 + int32(4)
				v45, v45__h = 0x0, 0x0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v38
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v39
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v38
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(16038456)
				v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8))) = v54
				base.Simd_p_v128_store(m, v12, int32(40), v45, v45__h)
				base.Simd_p_v128_store(m, v12, int32(56), v45, v45__h)
				base.Simd_p_v128_store(m, v12, int32(72), v45, v45__h)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 103, 1))) = uint8(v38)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 102, 1))) = uint8(v40)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4))) = v23
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 89, 1))) = uint8(v38)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 1))) = uint8(v38)
				base.Simd_p_v128_store(m, v12, int32(116), v45, v45__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 132, 4))) = v38
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 112, 4))) = v38
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 104, 8))) = int64(4607182418800017408)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 100, 2))) = uint16(v38)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = v38
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v39
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 8))) = int64(1095216660481)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4))) = int32(18519724)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(16039048)
				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4))) = v93
				v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 8))) = v95
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
				v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 12, 1))))
				if v98&int32(16) != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 4))) = int32(128)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 152, 4))) = l3 & int32(255)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 148, 4))) = v22
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(16056948)
				v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 4))) = v110&int32(-2305) | int32(2048)
				m.G0 = v9 + int32(16)
				return v12
			}
		} else {
			m.G0 = v9 + int32(16)
			return v12
		}
	}
}

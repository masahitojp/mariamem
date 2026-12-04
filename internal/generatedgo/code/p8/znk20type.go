package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK20Type_collection_uuid13find_in_arrayEPK12Type_handlerS2_i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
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
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int64
	_ = v84
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	v7 = m.G0
	if l1 == l2 {
		v117 = l1
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v117
L2:
	;
	v11 = base.AtomicLoad32_8u(m, int32(27751216), int32(0))
	if v11&int32(1) != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v30 = int32(27751204)
	if l1 == v30 {
		goto L10
	} else {
		goto L11
	}
L4:
	;
	v15 = F___cxa_guard_acquire(m, int32(27751216))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	if v15 == int32(0) {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751204, 0, 4))) = int32(16926180)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751208, 0, 8))) = int64(0)
	F___cxa_guard_release(m, int32(27751216))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	goto L3
L9:
	;
	v42 = int32(0)
	v45 = base.AtomicLoad32_8u(m, int32(27751016), v42)
	if v45&int32(1) != 0 {
		goto L20
	} else {
		goto L21
	}
L10:
	;
	v40 = l2
	v41 = v30
	goto L9
L11:
	;
	goto L12
L12:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v35 = m.T0[v34].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L5
	} else {
		goto L13
	}
L13:
	;
	v37 = base.B2i32(v35 == l0)
	if v35 == l0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v38 = l1
	goto L16
L15:
	;
	v38 = l2
	goto L16
L16:
	;
	if v35 == l0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v39 = l2
	goto L19
L18:
	;
	v39 = l1
	goto L19
L19:
	;
	v40 = v38
	v41 = v39
	goto L9
L20:
	;
	v98 = l3 << (uint(int32(2)) % 32)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+int32(27750976))), 0, 4)))
	if v101 == v41 {
		v117 = v42
		goto L1
	} else {
		goto L31
	}
L21:
	;
	v49 = F___cxa_guard_acquire(m, int32(27751016))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L5
	} else {
		goto L22
	}
L22:
	;
	if v49 == int32(0) {
		goto L20
	} else {
		goto L23
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751004, 0, 4))) = int32(18770124)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751000, 0, 4))) = int32(18769668)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750996, 0, 4))) = int32(18770076)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750992, 0, 4))) = int32(18770112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750988, 0, 4))) = int32(18770136)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750984, 0, 4))) = int32(18770100)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750980, 0, 4))) = int32(18770040)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750976, 0, 4))) = int32(18770064)
	goto L24
L24:
	;
	v78 = F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9singletonEv(m)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751012, 0, 4))) = v81
	F___cxa_guard_release(m, int32(27751016))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L5
	} else {
		goto L30
	}
L26:
	;
	v83 = int32(m.ExcTag)
	v84 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v7
	F___cxa_guard_abort(m, int32(27751016))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L5
	} else {
		goto L29
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751008, 0, 4))) = v78
	v81 = F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9singletonEv(m)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	goto L25
L29:
	;
	{
		m.ExcTag = uint32(v83)
		m.ExcVals[0] = uint64(v84)
		m.ExcPending = 1
	}
	goto L5
L30:
	;
	goto L20
L31:
	;
	v107 = v101
	v108 = v98 + int32(27750980)
	goto L32
L32:
	;
	if v40 != v107 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v117 = v41
	goto L1
L34:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	if v112 != v41 {
		v107 = v112
		v108 = v108 + int32(4)
		goto L32
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	goto L33
L37:
	;
	v117 = v42
	goto L1
}
func F__ZNK20Type_handler_longstr12is_supertypeERK19Type_std_attributesRK21Type_extra_attributesPK12Type_handlerS2_S5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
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
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	v7 = int32(0)
	if l3 == v7 {
		v34 = v7
		return v34
	} else {
		v13 = F___dynamic_cast(m, l3, int32(16952276), int32(16764956), int32(0))
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			if v13 == int32(0) {
				v34 = v7
				return v34
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 764, 4)))
				v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return int32(0)
				} else {
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 764, 4)))
					v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v13)
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return int32(0)
					} else {
						if v21 != v25 {
							v34 = v7
						} else {
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							if v28 != v29 {
								v34 = v7
							} else {
								v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
								v34 = base.B2i32(base.Ui32(v32) <= base.Ui32(v31))
							}
						}
						return v34
					}
				}
			}
		}
	}
}
func F__ZNK20Type_handler_numeric13default_valueEv(m *base.Module, l0 int32) int32 {
	return int32(18770284)
}
func F__ZNK20Type_handler_numeric26Item_func_min_max_get_dateEP3THDP17Item_func_min_maxP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v6 = F__ZNK12Type_handler23Item_get_date_with_warnEP3THDP4ItemP13st_mysql_time11date_mode_t(m, l0, l1, l2, l3, l4)
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZNK20Type_handler_polygon21make_constructor_itemEP3THDP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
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
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	v4 = int32(0)
	v5 = m.G0
	if l2 == v4 {
		v31 = v4
		return v31
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v11 = F_alloc_root(m, v9, int32(136))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			m.ExcPending = 0
			m.G0 = v5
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
				v31 = v4
				return v31
			} else {
				v23 = F__ZN9Item_funcC2EP3THDR4ListI4ItemE(m, v11, l1, l2)
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return int32(0)
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 128, 8))) = int64(8589934595)
					v27 = int32(39)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 2))) = uint16(v27)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(17004340)
					v31 = v23
					return v31
				}
			}
		}
	}
}
func F__ZNK20Type_handler_varchar16make_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP11TABLE_SHARE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33, v33__h uint64
	_, _ = v33, v33__h
	var v42 int64
	_ = v42
	var v63 int32
	_ = v63
	var v81 int32
	_ = v81
	var v83 int64
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	v8 = m.G0
	v10 = F_alloc_root(m, l1, int32(152))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		m.ExcPending = 0
		m.G0 = v8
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
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 1))))
			if v22 != 0 {
				v27 = int32(1) << (uint(v24) % 32)
			} else {
				v27 = int32(0)
			}
			v29 = v27 & int32(255)
			v30 = int32(0)
			v32 = l4 + int32(12)
			v33, v33__h = 0x0, 0x0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v30
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16040584)
			v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8))) = v42
			base.Simd_p_v128_store(m, v10, int32(40), v33, v33__h)
			base.Simd_p_v128_store(m, v10, int32(56), v33, v33__h)
			base.Simd_p_v128_store(m, v10, int32(72), v33, v33__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 103, 1))) = uint8(v30)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 102, 1))) = uint8(v29)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 4))) = v21
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 89, 1))) = uint8(v30)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 1))) = uint8(v30)
			base.Simd_p_v128_store(m, v10, int32(116), v33, v33__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 132, 4))) = v30
			v63 = base.B2i32(v22 == v30)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 96, 4))) = v63
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 112, 4))) = v30
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 104, 8))) = int64(4607182418800017408)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 2))) = uint16(v30)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v30
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = int32(8953159)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 140, 8))) = int64(1095216660481)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 136, 4))) = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16041176)
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 144, 4))) = v81
			v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 136, 8))) = v83
			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
			v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 1))))
			if v86&int32(16) != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 96, 4))) = v63 | int32(128)
			} else {
			}
			if base.Ui32(v21) < base.Ui32(int32(256)) {
				v96 = int32(1)
			} else {
				v96 = int32(2)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 148, 4))) = v96
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16056460)
			v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 612, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 612, 4))) = v100 + int32(1)
		} else {
		}
		return v10
	}
}
func F__ZNK20Type_handler_varchar22type_code_for_protocolEv(m *base.Module, l0 int32) int32 {
	return int32(253)
}
func F__ZNK20Type_handler_varchar32Column_definition_prepare_stage2EP17Column_definitionP7handlery(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = int32(base.Ui32(v6)>>(uint(int32(4))%32)) & int32(1)
	return int32(0)
}
func F__ZNK20Type_handler_xmltype20create_typecast_itemEP3THDP4ItemRK20Type_cast_attributes(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v48 int64
	_ = v48
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v69, v69__h uint64
	_, _ = v69, v69__h
	var v79 int32
	_ = v79
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v10 == int32(0) {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2500, 4)))
		v14 = v13
	} else {
		v14 = v10
	}
	if v14 == int32(18521900) {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(8412746)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v17
		v21 = int32(0)
		F_my_error(m, int32(4079), v21, v8)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			v79 = v21
			m.G0 = v8 + int32(16)
			return v79
		}
	} else {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v30 = F_alloc_root(m, v28, int32(176))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			m.ExcPending = 0
			m.G0 = v8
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
			if v30 == int32(0) {
				v79 = int32(0)
			} else {
				v41 = F__ZN4ItemC2EP3THD(m, v30, l1)
				mBase = m.M
				v42 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 96, 4))) = v42
				v44 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 80, 4))) = v44
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 112, 1))) = uint8(v42)
				v48 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 104, 8))) = v48
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 88, 4))) = l2
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 120, 8))) = v48
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = int32(16362360)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 84, 4))) = v41 + int32(88)
				v58 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 68, 2))))
				v60 = v58 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 68, 2))) = uint16(v60)
				v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 148, 4))) = int32(18521900)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 136, 4))) = v14
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 128, 8))) = int64(-4294967296)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 70, 2))) = uint16(v62)
				v69, v69__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v41, int32(152), v69, v69__h)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 168, 2))) = uint16(v44)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 172, 1))) = uint8(v44)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = int32(16942720)
				v79 = v41
			}
			m.G0 = v8 + int32(16)
			return v79
		}
	}
}
func F__ZNK20Type_handler_xmltype26type_handler_for_tmp_tableEPK4Item(m *base.Module, l0 int32, l1 int32) int32 {
	return int32(18765856)
}
func F__ZNK20Type_handler_xmltype31Item_sum_avg_fix_length_and_decEP12Item_sum_avg(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int64
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16941208, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 8))) = v8
	v12 = F__ZNK12Type_handler30Item_func_or_sum_illegal_paramERK25st_mysql_const_lex_string(m, l0, v5+int32(8))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		m.G0 = v5 + int32(16)
		return v12
	}
}
func F__ZNK20Type_handler_xmltype31Item_sum_sum_fix_length_and_decEP12Item_sum_sum(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int64
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16941200, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 8))) = v8
	v12 = F__ZNK12Type_handler30Item_func_or_sum_illegal_paramERK25st_mysql_const_lex_string(m, l0, v5+int32(8))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		m.G0 = v5 + int32(16)
		return v12
	}
}

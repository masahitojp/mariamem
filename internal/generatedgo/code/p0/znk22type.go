package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK22Type_collection_cursor20aggregate_for_resultEPK12Type_handlerS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	if l1 == l2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return l1
L2:
	;
	goto L3
L3:
	;
	v11 = base.AtomicLoad32_8u(m, int32(27750552), int32(0))
	if v11&int32(1) != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750536, 0, 4)))
	if v35 == int32(0) {
		v73 = int32(0)
		goto L10
	} else {
		goto L11
	}
L5:
	;
	v15 = F___cxa_guard_acquire(m, int32(27750552))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(0)
L7:
	;
	if v15 == int32(0) {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750532, 0, 4))) = int32(18769668)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750528, 0, 4))) = int32(18763528)
	v28, v28__h = 0x11e4f08, 0x0
	base.Simd_p_v128_store(m, int32(27750536), int32(0), v28, v28__h)
	F___cxa_guard_release(m, int32(27750552))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L4
L10:
	;
	return v73
L11:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750532, 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750528, 0, 4)))
	if v41 != l1 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	if l2 == v41 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	if l2 != v39 {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	return v35
L15:
	;
	if l1 == v39 {
		v73 = v35
		goto L10
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v49 = int32(27750548)
	goto L19
L18:
	;
	goto L17
L19:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	if v55 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v73 = int32(0)
	goto L10
L21:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49-int32(8))), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49-int32(4))), 0, 4)))
	if base.B2i32(l1 == v58)&base.B2i32(v62 == l2) != 0 {
		v73 = v55
		goto L10
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	goto L20
L24:
	;
	v66 = v49 + int32(12)
	if l2 != v58 {
		v49 = v66
		goto L19
	} else {
		goto L25
	}
L25:
	;
	if l1 != v62 {
		v49 = v66
		goto L19
	} else {
		goto L26
	}
L26:
	;
	v73 = v55
	goto L10
}
func F__ZNK22Type_handler_composite11dyncol_typeEPK19Type_all_attributes(m *base.Module, l0 int32, l1 int32) int32 {
	var v6 int32
	_ = v6
	F_abort(m)
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func F__ZNK22Type_handler_timestamp16make_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP11TABLE_SHARE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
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
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v65 int64
	_ = v65
	var v67, v67__h uint64
	_, _ = v67, v67__h
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v135 int64
	_ = v135
	var v137, v137__h uint64
	_, _ = v137, v137__h
	v11 = m.G0
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 1))))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if v16 != 0 {
		v17 = int32(1) << (uint(v13) % 32)
	} else {
		v17 = int32(0)
	}
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 2))))
	if v19 == int32(0) {
		v23 = F_alloc_root(m, l1, int32(136))
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			m.ExcPending = 0
			m.G0 = v11
			F__ZSt9terminatev(m)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v23 == int32(0) {
				return int32(0)
			} else {
				v125 = v17 & int32(255)
				v126 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4))) = v126
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = v16
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v18
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(16040584)
				v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 8))) = v135
				v137, v137__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v23, int32(40), v137, v137__h)
				base.Simd_p_v128_store(m, v23, int32(56), v137, v137__h)
				base.Simd_p_v128_store(m, v23, int32(72), v137, v137__h)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 103, 1))) = uint8(v126)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 102, 1))) = uint8(v125)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 92, 4))) = int32(19)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 89, 1))) = uint8(v126)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 88, 1))) = uint8(v126)
				base.Simd_p_v128_store(m, v23, int32(116), v137, v137__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 132, 4))) = v126
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 112, 4))) = v126
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 104, 8))) = int64(4607182418800017408)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 100, 2))) = uint16(v126)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 36, 4))) = v126
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4))) = int32(8953159)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 96, 4))) = base.B2i32(v16 == v126) | int32(160)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(16946888)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(16048740)
				return v23
			}
		}
	} else {
		v34 = F_alloc_root(m, l1, int32(144))
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			m.ExcPending = 0
			m.G0 = v11
			F__ZSt9terminatev(m)
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v34 == int32(0) {
				return int32(0)
			} else {
				if base.Ui32(int32(30)) < base.Ui32(v19) {
					v49 = int32(6)
				} else {
					v49 = v19
				}
				v55 = v17 & int32(255)
				v56 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4))) = v56
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4))) = v16
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4))) = v18
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = int32(16040584)
				v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 8))) = v65
				v67, v67__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v34, int32(40), v67, v67__h)
				base.Simd_p_v128_store(m, v34, int32(56), v67, v67__h)
				base.Simd_p_v128_store(m, v34, int32(72), v67, v67__h)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 103, 1))) = uint8(v56)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 102, 1))) = uint8(v55)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 92, 4))) = (v49 + int32(20)) & int32(65535)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 89, 1))) = uint8(v56)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 88, 1))) = uint8(v56)
				base.Simd_p_v128_store(m, v34, int32(116), v67, v67__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 132, 4))) = v56
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 112, 4))) = v56
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 104, 8))) = int64(4607182418800017408)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 100, 2))) = uint16(v56)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 36, 4))) = v56
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 32, 4))) = int32(8953159)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 96, 4))) = base.B2i32(v16 == v56) | int32(160)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = int32(16946888)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = int32(16049408)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 136, 2))) = uint16(v49)
				return v34
			}
		}
	}
}
func F__ZNK22Type_handler_ulonglong15type_limits_intEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v28 int32
	_ = v28
	v4 = base.AtomicLoad32_8u(m, int32(27751848), int32(0))
	if v4&int32(1) != 0 {
		return int32(27751816)
	} else {
		v8 = F___cxa_guard_acquire(m, int32(27751848))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v8 == int32(0) {
				return int32(27751816)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751840, 0, 8))) = int64(85899345940)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751832, 0, 8))) = int64(-1)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751824, 0, 8))) = int64(9223372036854775807)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751816, 0, 8))) = int64(-9223372036854775807 - 1)
				F___cxa_guard_release(m, int32(27751848))
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					return int32(27751816)
				}
			}
		}
	}
}

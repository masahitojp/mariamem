package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK18Type_handler_float17make_schema_fieldEP11st_mem_rootP5TABLERK11Record_addrRK13ST_FIELD_INFO(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int64
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66, v66__h uint64
	_, _ = v66, v66__h
	var v75 int64
	_ = v75
	var v96 int32
	_ = v96
	var v119 int32
	_ = v119
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = v11
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	if base.Ui32(int32(100)) <= base.Ui32(v14) {
		v18 = base.I32_rem_u_s(v14, int32(10))
		v21 = int32(65)
		v22 = int32(100)
		v23 = base.I32_div_u_s(v14, v22)
		v25 = base.I32_rem_u_s(v23, v22)
		if base.Ui32(v21) <= base.Ui32(v25) {
			v28 = v21
		} else {
			v28 = v25
		}
		v33 = base.B2i32(v18 != int32(0)) + v28 + base.B2i32(v25 != int32(0))
		v34 = v18
	} else {
		v33 = v14
		v34 = int32(39)
	}
	v36 = F_alloc_root(m, l1, int32(144))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		m.ExcPending = 0
		m.G0 = v9
		F__ZSt9terminatev(m)
		mBase = m.M
		v45 = m.ExcPending
		if v45 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v36 != 0 {
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
			v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 1))))
			if v47 != 0 {
				v52 = int32(1) << (uint(v49) % 32)
			} else {
				v52 = int32(0)
			}
			v54 = v52 & int32(255)
			v55 = int32(0)
			v60 = base.B2i32(base.Ui32(int32(30)) < base.Ui32(v34))
			if base.Ui32(int32(30)) < base.Ui32(v34) {
				v61 = int32(39)
			} else {
				v61 = v34
			}
			v62 = int32(0)
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
			v65 = base.B2i32(v63 != v62)
			v66, v66__h = 0x0, 0x0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 20, 4))) = v62
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4))) = v47
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4))) = v46
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = int32(16040584)
			v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(8))), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 24, 8))) = v75
			base.Simd_p_v128_store(m, v36, int32(40), v66, v66__h)
			base.Simd_p_v128_store(m, v36, int32(56), v66, v66__h)
			base.Simd_p_v128_store(m, v36, int32(72), v66, v66__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 103, 1))) = uint8(v62)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 102, 1))) = uint8(v54)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 92, 4))) = v33
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 89, 1))) = uint8(v62)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 88, 1))) = uint8(v55)
			base.Simd_p_v128_store(m, v36, int32(116), v66, v66__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 132, 4))) = v62
			v96 = base.B2i32(v47 == v62)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 96, 4))) = v96
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 112, 4))) = v62
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 104, 8))) = int64(4607182418800017408)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 100, 2))) = uint16(v62)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 36, 4))) = v62
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 4))) = int32(8953159)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 139, 1))) = uint8(v65)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 138, 1))) = uint8(v62)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 136, 2))) = uint16(v61)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = int32(16039992)
			if v62|v65 != 0 {
				if v63 != v62 {
					v119 = v96 | int32(32)
				} else {
					v119 = v96
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 96, 4))) = v119
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = int32(16047428)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 140, 1))) = uint8(v60)
		} else {
		}
		m.G0 = v9 + int32(16)
		return v36
	}
}
func F__ZNK18Type_handler_float18max_display_lengthEPK4Item(m *base.Module, l0 int32, l1 int32) int32 {
	return int32(25)
}
func F__ZNK18Type_handler_float34make_num_distinct_aggregator_fieldEP11st_mem_rootPK4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34, v34__h uint64
	_, _ = v34, v34__h
	var v43 int64
	_ = v43
	var v64 int32
	_ = v64
	var v87 int32
	_ = v87
	v4 = m.G0
	v6 = F_alloc_root(m, l1, int32(144))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v4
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
			v16 = int32(0)
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
			v22 = v20 & int32(1)
			if v22 != 0 {
				v23 = int32(8953159)
			} else {
				v23 = v16
			}
			v24 = int32(0)
			v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 1))))
			v30 = base.B2i32(base.Ui32(int32(30)) < base.Ui32(v28))
			if base.Ui32(int32(30)) < base.Ui32(v28) {
				v31 = int32(39)
			} else {
				v31 = v28
			}
			v32 = int32(0)
			v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))))
			v34, v34__h = 0x0, 0x0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = v32
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = v23
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = v16
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16040584)
			v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(52))), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 8))) = v43
			base.Simd_p_v128_store(m, v6, int32(40), v34, v34__h)
			base.Simd_p_v128_store(m, v6, int32(56), v34, v34__h)
			base.Simd_p_v128_store(m, v6, int32(72), v34, v34__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 103, 1))) = uint8(v32)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 102, 1))) = uint8(v22)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 92, 4))) = v17
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 89, 1))) = uint8(v32)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 88, 1))) = uint8(v24)
			base.Simd_p_v128_store(m, v6, int32(116), v34, v34__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 132, 4))) = v32
			v64 = base.B2i32(v23 == v32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 96, 4))) = v64
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 112, 4))) = v32
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 104, 8))) = int64(4607182418800017408)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 100, 2))) = uint16(v32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 36, 4))) = v32
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4))) = int32(8953159)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 139, 1))) = uint8(v33)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 138, 1))) = uint8(v32)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 136, 2))) = uint16(v31)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16039992)
			if v32|v33 != 0 {
				if v33 != 0 {
					v87 = v64 | int32(32)
				} else {
					v87 = v64
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 96, 4))) = v87
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16047428)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 140, 1))) = uint8(v30)
		} else {
		}
		return v6
	}
}
func F__ZNK18Type_handler_short15type_limits_intEv(m *base.Module, l0 int32) int32 {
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
	v4 = base.AtomicLoad32_8u(m, int32(27751568), int32(0))
	if v4&int32(1) != 0 {
		return int32(27751536)
	} else {
		v8 = F___cxa_guard_acquire(m, int32(27751568))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v8 == int32(0) {
				return int32(27751536)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751560, 0, 8))) = int64(25769803781)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751552, 0, 8))) = int64(65535)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751544, 0, 8))) = int64(32767)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751536, 0, 8))) = int64(-32768)
				F___cxa_guard_release(m, int32(27751568))
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					return int32(27751536)
				}
			}
		}
	}
}
func F__ZNK18Type_handler_short25Item_param_set_param_funcEP10Item_paramPPhm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	v6 = m.G1
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(372))), 0, 4)))
	if base.Ui32(l3) <= base.Ui32(int32(1)) {
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))))
		if v12&int32(1) != 0 {
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v16 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))))
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))))
			if v19 != 0 {
				v20 = v16 & int64(65535)
			} else {
				v20 = v16
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4))) = int32(2)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 8))) = v20
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
			v29 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))) = uint16(v29)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(6)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v29)
			v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))))
			v36 = v34 & int32(65534)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))) = uint16(v36)
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v38 + int32(2)
		}
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v16 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))))
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))))
		if v19 != 0 {
			v20 = v16 & int64(65535)
		} else {
			v20 = v16
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4))) = int32(2)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 8))) = v20
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
		v29 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))) = uint16(v29)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(6)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v29)
		v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))))
		v36 = v34 & int32(65534)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))) = uint16(v36)
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v38 + int32(2)
	}
	return
}

package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK21Type_handler_geometry23type_handler_frm_unpackEPKh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 1))))
	v8 = (v4 - int32(1)) & int32(255)
	if base.Ui32(v8) <= base.Ui32(int32(6)) {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8<<(uint(int32(2))%32))), 17015688, 4)))
		v14 = v13
	} else {
		v14 = int32(18770448)
	}
	return v14
}
func F__ZNK21Type_handler_geometry31Item_sum_sum_fix_length_and_decEP12Item_sum_sum(m *base.Module, l0 int32, l1 int32) int32 {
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
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 17002352, 0, 8)))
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
func F__ZNK21Type_handler_long_ge032Item_func_abs_fix_length_and_decEP13Item_func_abs(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, v4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))) = uint8(v11)
		v14 = v7 + int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v14
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 88, 4)))
		v18 = base.I32_div_u_s(v14, v17)
		if base.Ui32(v18) < base.Ui32(int32(10)) {
			v27 = int32(18769716)
		} else {
			v27 = int32(18769752)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = v27
		return int32(0)
	}
}
func F__ZNK21Type_handler_longlong15type_limits_intEv(m *base.Module, l0 int32) int32 {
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
	v4 = base.AtomicLoad32_8u(m, int32(27751808), int32(0))
	if v4&int32(1) != 0 {
		return int32(27751776)
	} else {
		v8 = F___cxa_guard_acquire(m, int32(27751808))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v8 == int32(0) {
				return int32(27751776)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751800, 0, 8))) = int64(85899345939)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751792, 0, 8))) = int64(-1)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751784, 0, 8))) = int64(9223372036854775807)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751776, 0, 8))) = int64(-9223372036854775807 - 1)
				F___cxa_guard_release(m, int32(27751808))
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					return int32(27751776)
				}
			}
		}
	}
}
func F__ZNK21Type_handler_longlong27make_conversion_table_fieldEP11st_mem_rootP5TABLEjPK5Field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v38 int64
	_ = v38
	var v59 int32
	_ = v59
	var v82 int32
	_ = v82
	v6 = m.G0
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 139, 1))))
	v9 = F_alloc_root(m, l1, int32(144))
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
			v19 = int32(0)
			v21 = int32(8953159)
			v22 = int32(1)
			v28 = v7 & v22
			v29, v29__h = 0x0, 0x0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v19
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16040584)
			v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 8))) = v38
			base.Simd_p_v128_store(m, v9, int32(40), v29, v29__h)
			base.Simd_p_v128_store(m, v9, int32(56), v29, v29__h)
			base.Simd_p_v128_store(m, v9, int32(72), v29, v29__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 103, 1))) = uint8(v19)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 102, 1))) = uint8(v22)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4))) = int32(20)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 89, 1))) = uint8(v19)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 1))) = uint8(v19)
			base.Simd_p_v128_store(m, v9, int32(116), v29, v29__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4))) = v19
			v59 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 4))) = v59
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 4))) = v19
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = int64(4607182418800017408)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 100, 2))) = uint16(v19)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v21
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 139, 1))) = uint8(v28)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 138, 1))) = uint8(v19)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 2))) = uint16(v19)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16039992)
			if v19|v28 != 0 {
				if v28 != 0 {
					v82 = int32(32)
				} else {
					v82 = v59
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 4))) = v82
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16046172)
		} else {
		}
		return v9
	}
}

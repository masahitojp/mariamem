package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK22Type_handler_composite24stored_field_cmp_to_itemEP3THDP5FieldP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v8 int32
	_ = v8
	F_abort(m)
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func F__ZNK22Type_handler_composite25Item_func_between_val_intEP17Item_func_between(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v3)
	return int64(0)
}
func F__ZNK22Type_handler_composite25Item_param_set_from_valueEP3THDP10Item_paramPK19Type_all_attributesPK8st_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int64
	_ = v30
	var v32 int32
	_ = v32
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(18521900)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
	if v17&int32(4096) != 0 {
		v20 = int32(223)
	} else {
		v20 = int32(255)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v20
	v23 = v8 + int32(4)
	v24 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))) = uint16(v24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v24
	v28 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v28)
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 8))) = v30
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 120, 4))) = int32(18769668)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 108, 4))) = v28
	m.G0 = v8 + int32(16)
	return int32(1)
}
func F__ZNK22Type_handler_timestamp27make_conversion_table_fieldEP11st_mem_rootP5TABLEjPK5Field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v60 int64
	_ = v60
	var v62, v62__h uint64
	_, _ = v62, v62__h
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v132 int64
	_ = v132
	var v134, v134__h uint64
	_, _ = v134, v134__h
	v7 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 304, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l4)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 == int32(0) {
			v18 = F_alloc_root(m, l1, int32(136))
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v18 == int32(0) {
					return int32(0)
				} else {
					v118 = int32(0)
					v120 = int32(8953159)
					v121 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = v118
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v120
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v118
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16040584)
					v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 8))) = v132
					v134, v134__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v18, int32(40), v134, v134__h)
					base.Simd_p_v128_store(m, v18, int32(56), v134, v134__h)
					base.Simd_p_v128_store(m, v18, int32(72), v134, v134__h)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 103, 1))) = uint8(v118)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 102, 1))) = uint8(v121)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 92, 4))) = int32(19)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 89, 1))) = uint8(v118)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 1))) = uint8(v118)
					base.Simd_p_v128_store(m, v18, int32(116), v134, v134__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 132, 4))) = v118
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 4))) = v118
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 8))) = int64(4607182418800017408)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 100, 2))) = uint16(v118)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4))) = v118
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = v120
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 4))) = int32(160)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16946888)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16048740)
					return v18
				}
			}
		} else {
			v27 = F_alloc_root(m, l1, int32(144))
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v27 == int32(0) {
					return int32(0)
				} else {
					if base.Ui32(int32(30)) < base.Ui32(v11) {
						v42 = int32(6)
					} else {
						v42 = v11
					}
					v47 = int32(0)
					v48 = int32(8953159)
					v49 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4))) = v47
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = v48
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v47
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = int32(16040584)
					v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 8))) = v60
					v62, v62__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v27, int32(40), v62, v62__h)
					base.Simd_p_v128_store(m, v27, int32(56), v62, v62__h)
					base.Simd_p_v128_store(m, v27, int32(72), v62, v62__h)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 103, 1))) = uint8(v47)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 102, 1))) = uint8(v49)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 92, 4))) = (v42 + int32(20)) & int32(65535)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 89, 1))) = uint8(v47)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 88, 1))) = uint8(v47)
					base.Simd_p_v128_store(m, v27, int32(116), v62, v62__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 132, 4))) = v47
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 112, 4))) = v47
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 104, 8))) = int64(4607182418800017408)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 100, 2))) = uint16(v47)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 36, 4))) = v47
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 32, 4))) = v48
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 96, 4))) = int32(160)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = int32(16946888)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = int32(16049408)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 136, 2))) = uint16(v42)
					return v27
				}
			}
		}
	}
}

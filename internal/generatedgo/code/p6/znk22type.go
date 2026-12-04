package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK22Type_handler_composite13default_valueEv(m *base.Module, l0 int32) int32 {
	return int32(18770348)
}
func F__ZNK22Type_handler_composite18key_to_lex_cstringEP3THDRK16sp_rcontext_addrPP4ItemP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	return
}
func F__ZNK22Type_handler_composite18make_sort_key_partEPhP4ItemPK15SORT_FIELD_ATTRP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var v7 int32
	_ = v7
	F_abort(m)
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func F__ZNK22Type_handler_datetime227make_conversion_table_fieldEP11st_mem_rootP5TABLEjPK5Field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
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
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30, v30__h uint64
	_, _ = v30, v30__h
	var v39 int64
	_ = v39
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	v4 = l3
	v6 = m.G0
	v8 = F_alloc_root(m, l1, int32(144))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v6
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
			v18 = int32(0)
			v20 = v4 & int32(65535)
			v26 = int32(8953159)
			v27 = int32(1)
			v30, v30__h = 0x0, 0x0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16040584)
			v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8))) = v39
			base.Simd_p_v128_store(m, v8, int32(40), v30, v30__h)
			base.Simd_p_v128_store(m, v8, int32(56), v30, v30__h)
			base.Simd_p_v128_store(m, v8, int32(72), v30, v30__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 103, 1))) = uint8(v18)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 102, 1))) = uint8(v27)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 92, 4))) = v20 + base.B2i32(v20 != v18) + int32(19)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 89, 1))) = uint8(v18)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 88, 1))) = uint8(v18)
			base.Simd_p_v128_store(m, v8, int32(116), v30, v30__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 132, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 96, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 112, 4))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 104, 8))) = int64(4607182418800017408)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 100, 2))) = uint16(v18)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4))) = v26
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 96, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 96, 4))) = v72 | int32(128)
			v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 88, 1))))
			if v76&int32(254) == int32(22) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 96, 4))) = v72 | int32(8320)
			} else {
			}
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 136, 2))) = uint16(v4)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16055204)
		} else {
		}
		return v8
	}
}
func F__ZNK22Type_handler_tiny_blob10field_typeEv(m *base.Module, l0 int32) int32 {
	return int32(249)
}
func F__ZNK22Type_handler_tiny_blob28max_display_length_for_fieldERK11Conv_source(m *base.Module, l0 int32, l1 int32) int32 {
	return int32(255)
}

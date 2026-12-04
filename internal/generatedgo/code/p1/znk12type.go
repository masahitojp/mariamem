package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK12Type_handler15type_collectionEv(m *base.Module, l0 int32) int32 {
	return int32(18770180)
}
func F__ZNK12Type_handler25create_boolean_false_itemEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	v6 = F_alloc_root(m, v4, int32(96))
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
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = int32(18522012)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 88, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 4))) = int32(16267728)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(16266852)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = int32(11)
		} else {
		}
		return v6
	}
}
func F__ZNK12Type_handler39Column_definition_prepare_stage2_legacyEP17Column_definition16enum_field_types(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1 << (uint(int32(3)) % 32)
	return int32(0)
}
func F__ZNK12Type_handler42Column_definition_implicit_upgrade_to_thisEP17Column_definition(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = l0
	return
}
func F__ZNK12Type_handler43Item_bool_rowready_func2_fix_length_and_decEP3THDP24Item_bool_rowready_func2(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v4 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 164, 1))) = uint8(v4)
	v12 = F__ZN14Arg_comparator12set_cmp_funcEP3THDP16Item_func_or_sumPK12Type_handlerPP4ItemS9_(m, l2+int32(136), l1, l2, l0, l2+int32(88), l2+int32(92))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		return base.B2i32(v12 != int32(0))
	}
}

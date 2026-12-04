package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK19Type_collection_row24aggregate_for_comparisonEPK12Type_handlerS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v21 int32
	_ = v21
	v4 = int32(0)
	v5 = int32(18770360)
	v7 = base.B2i32(l1 == v5)
	if base.B2i32(v7 == v4)&base.B2i32(l1 != int32(18769668)) == v4 {
		if l2 == int32(18770360) {
			v21 = v5
		} else {
			if v7&base.B2i32(l2 == int32(18769668)) != 0 {
				v21 = v5
			} else {
				v21 = int32(0)
			}
		}
	} else {
		v21 = int32(0)
	}
	return v21
}
func F__ZNK19Type_handler_string21Key_part_spec_init_ftEP13Key_part_specRK17Column_definition(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v6 == int32(18521900) {
		return int32(1)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 84, 4)))
		return base.B2i32(v11 != int32(1))
	}
}
func F__ZNK19Type_handler_string32Column_definition_fix_attributesEP17Column_definition(m *base.Module, l0 int32, l1 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZNK17Column_definition12check_lengthEjj(m, l1, int32(1074), int32(255))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZNK19Type_handler_ushort15type_limits_intEv(m *base.Module, l0 int32) int32 {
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
	v4 = base.AtomicLoad32_8u(m, int32(27751608), int32(0))
	if v4&int32(1) != 0 {
		return int32(27751576)
	} else {
		v8 = F___cxa_guard_acquire(m, int32(27751608))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v8 == int32(0) {
				return int32(27751576)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751600, 0, 8))) = int64(21474836485)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751592, 0, 8))) = int64(65535)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751584, 0, 8))) = int64(32767)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751576, 0, 8))) = int64(-32768)
				F___cxa_guard_release(m, int32(27751608))
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					return int32(27751576)
				}
			}
		}
	}
}

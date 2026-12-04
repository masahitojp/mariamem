package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK43Type_handler_general_purpose_string_to_jsonI19Type_handler_stringL_Z19type_handler_stringEE15type_collectionEv(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	v4 = base.AtomicLoad32_8u(m, int32(27751892), int32(0))
	if v4&int32(1) != 0 {
		return int32(18770444)
	} else {
		v8 = F___cxa_guard_acquire(m, int32(27751892))
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v8 == int32(0) {
				return int32(18770444)
			} else {
				F___cxa_guard_release(m, int32(27751892))
				v16 = m.ExcPending
				if v16 != 0 {
					return int32(0)
				} else {
					return int32(18770444)
				}
			}
		}
	}
}
func F__ZNK43Type_handler_general_purpose_string_to_jsonI19Type_handler_stringL_Z19type_handler_stringEE30Item_append_extended_type_infoEP28Send_field_extended_metadataPK4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16997216, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v5
	return int32(0)
}

package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN19Field_sys_refcursor18expr_event_handlerEP3THD12expr_event_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	if l2&int32(31) != 0 {
		v6 = F__ZN19Field_sys_refcursor14update_to_nullEb(m, l0)
		v7 = m.ExcPending
		if v7 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F__ZN19Field_time_with_dec15make_send_fieldEP10Send_field(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	F__ZN5Field15make_send_fieldEP10Send_field(m, l0, l1)
	mBase = m.M
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		v5 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))) = uint16(v5)
		return
	}
}

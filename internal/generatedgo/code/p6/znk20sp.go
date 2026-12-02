package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK20Sp_handler_procedure11sqlcom_dropEv(m *base.Module, l0 int32) int32 {
	return int32(89)
}
func F__ZNK20sp_instr_jump_if_not10is_invalidEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	return base.B2i32(v2 == int32(0))
}

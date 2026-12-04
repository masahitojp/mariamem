package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN26sp_instr_destruct_variable12get_psi_infoEv(m *base.Module, l0 int32) int32 {
	return int32(18771344)
}
func F__ZN26sp_instr_set_trigger_field10invalidateEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = int32(0)
	return
}

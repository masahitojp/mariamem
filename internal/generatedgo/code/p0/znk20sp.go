package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK20Sp_handler_procedure22empty_body_lex_cstringEy(m *base.Module, l0 int32, l1 int32, l2 int64) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	if l2&int64(512) == int64(0) {
		v10 = int32(16768560)
	} else {
		v10 = int32(16768568)
	}
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v11
	return
}
func F__ZNK20Sp_handler_procedure32show_create_routine_col1_captionEv(m *base.Module, l0 int32) int32 {
	return int32(8629772)
}

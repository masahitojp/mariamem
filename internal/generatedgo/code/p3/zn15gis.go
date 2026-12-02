package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN15Gis_read_stream13set_error_msgEPKc(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412512, 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v10 = F_strlen(m, l1)
	mBase = m.M
	v12 = v10 + int32(1)
	v14 = F_my_realloc(m, v9, v12, int32(64))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v14
		if v12 != 0 {
			base.MemoryCopy(m, v14, l1, v12)
		} else {
		}
		return
	}
}

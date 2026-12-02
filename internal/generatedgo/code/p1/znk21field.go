package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK21Field_blob_compressed7size_ofEv(m *base.Module, l0 int32) int32 {
	return int32(208)
}
func F__ZNK21Field_blob_compressed8sql_typeER6String(m *base.Module, l0 int32, l1 int32) {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	F__ZNK10Field_blob8sql_typeER6String(m, l0, l1)
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		v7 = F__ZN6String6appendEPKcm(m, l1, int32(8825317), int32(24))
		v8 = m.ExcPending
		if v8 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZNK21Field_timestamp_hires11pack_lengthEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	v2 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(2))%32))), 18768016, 4)))
	return v5 + int32(4)
}

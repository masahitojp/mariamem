package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__28ios_base7failureC2EPKcRKNS_10error_codeE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int64
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = v10
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v10
	v13 = F__ZNSt3__212system_errorC2ENS_10error_codeEPKc(m, l0, v8, l1)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(16489060)
		m.G0 = v8 + int32(16)
		return v13
	}
}

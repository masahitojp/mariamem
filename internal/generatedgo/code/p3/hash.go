package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_CalcHashId(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(112)
	m.G0 = v8
	v12 = F_wc_InitSha_ex(m, v8, v4, int32(-2))
	if v12 == v4 {
		v15 = F_wc_ShaUpdate(m, v8, l0, l1)
		if v15 == int32(0) {
			v18 = F_wc_ShaFinal(m, v8, l2)
			v19 = v18
		} else {
			v19 = v15
		}
		v20 = v19
	} else {
		v20 = v12
	}
	m.G0 = v8 + int32(112)
	return v20
}
func F_ConvertHashPss(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	switch l0 - int32(4) {
	case 0:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(6)
		if l2 == int32(0) {
		} else {
			v23 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v23
		}
		v26 = int32(0)
	case 1:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(7)
		if l2 == int32(0) {
		} else {
			v23 = int32(2)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v23
		}
		v26 = int32(0)
	case 2:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(8)
		if l2 == int32(0) {
		} else {
			v23 = int32(3)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v23
		}
		v26 = int32(0)
	default:
		v26 = int32(-173)
	}
	return v26
}

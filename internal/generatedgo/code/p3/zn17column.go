package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Column_definition43create_length_to_internal_length_newdecimalEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v51 int32
	_ = v51
	v4 = int32(1)
	v5 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))))
	v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 2))))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v17 = v5 + (base.B2i32(v6 != int32(0)) ^ int32(-1)) + int32(base.Ui32(v12)>>(uint(int32(5))%32))&v4
	if v17 <= v4 {
		v20 = v4
	} else {
		v20 = v17
	}
	v22 = v20 & int32(65535)
	if base.Ui32(int32(65)) <= base.Ui32(v22) {
		v25 = int32(65)
	} else {
		v25 = v22
	}
	v27 = v25 - v6
	v28 = int32(9)
	v29 = base.I32_div_s(v27, v28)
	v30 = int32(-36)
	v32 = int32(2)
	v35 = int32(16035104)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29*v30+v27<<(uint(v32)%32)+v35)), 0, 4)))
	v39 = base.I32_div_u_s(v6, v28)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39*v30+v6<<(uint(v32)%32)+v35)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v37 + (v29+v39)<<(uint(v32)%32) + v51
	return
}

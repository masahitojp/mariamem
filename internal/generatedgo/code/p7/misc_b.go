package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_Base64_Char2Val_CT(m *base.Module, l0 int32) int32 {
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	v10 = int32(8)
	v16 = l0 - int32(48)
	return ((l0+int32(20))&int32(base.Ui32(l0+int32(65493)^(l0+int32(65492)))>>(uint(v10)%32)) | ((l0+int32(5))&int32(base.Ui32(v16^(l0+int32(131014)))>>(uint(v10)%32)) | ((l0-int32(70))&((l0-int32(97)^(l0-int32(123)))>>(uint(v10)%32)) | (l0+int32(-64))&((l0-int32(65)^(l0-int32(91)))>>(uint(v10)%32))) | (l0+int32(17))&int32(base.Ui32(l0+int32(131025)^v16)>>(uint(v10)%32))) - int32(1)) & int32(255)
}
func F_buf_pool_clock_callback(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v14 int64
	_ = v14
	var v26 int64
	_ = v26
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	v7 = m.G0
	v8 = int32(16)
	v9 = v7 - v8
	m.G0 = v9
	v12 = F___clock_gettime(m, int32(1), v9)
	mBase = m.M
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8)))
	v14 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))))
	m.G0 = v9 + v8
	v26 = base.I64_div_u_s(v14+v13*int64(1000000000), int64(1000000000))
	v27 = base.I32_wrap_i64(v26)
	v34 = int32(base.Ui32(v27&int32(65535)-int32(1))>>(uint(int32(31))%32)) | v27
	base.AtomicStore32_16(m, int32(18740032), int32(0), v34)
	return
}

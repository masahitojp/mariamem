package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_use_certificate_ASN1(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	if l0 == v4 {
		v33 = v4
		m.G0 = v8 + int32(16)
		return v33
	} else {
		if l1 == int32(0) {
			v33 = v4
			m.G0 = v8 + int32(16)
			return v33
		} else {
			v14 = int32(0)
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
			v27 = F_ProcessBuffer(m, v14, l1, l2, int32(2), v14, l0, v8+int32(12), v14, int32(base.Ui32(v20^int32(-1))>>(uint(int32(11))%32))&int32(1), l0)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				v33 = base.B2i32(v27 == int32(1))
				m.G0 = v8 + int32(16)
				return v33
			}
		}
	}
}

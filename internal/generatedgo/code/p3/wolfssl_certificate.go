package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_use_certificate(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	if l0 == v3 {
		v38 = v3
		m.G0 = v7 + int32(16)
		return v38
	} else {
		if l1 == int32(0) {
			v38 = v3
			m.G0 = v7 + int32(16)
			return v38
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
			if v13 == int32(0) {
				v38 = v3
				m.G0 = v7 + int32(16)
				return v38
			} else {
				v16 = int32(0)
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
				v31 = F_ProcessBuffer(m, v16, v17, v18, int32(2), v16, l0, v7+int32(12), v16, int32(base.Ui32(v24^int32(-1))>>(uint(int32(11))%32))&int32(1), l0)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					v38 = base.B2i32(v31 == int32(1))
					m.G0 = v7 + int32(16)
					return v38
				}
			}
		}
	}
}

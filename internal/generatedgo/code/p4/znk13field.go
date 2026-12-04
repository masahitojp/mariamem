package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK13Field_decimal12type_handlerEv(m *base.Module, l0 int32) int32 {
	return int32(18769872)
}
func F__ZNK13Field_decimal8sql_typeER6String(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 104, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
	v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v20 - (v21 ^ int32(1)) - base.B2i32(v22 != int32(0))
	v32 = m.T0[v19].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v17, v16, v15, int32(8827004), v13)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v32
		v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
		if v35 == int32(1) {
			v40 = F__ZN6String6appendEPKcm(m, l1, int32(8682285), int32(9))
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				return
			} else {
				v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 1))))
				if v42 == int32(1) {
					v47 = F__ZN6String6appendEPKcm(m, l1, int32(8575453), int32(9))
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						return
					} else {
						m.G0 = v13 + int32(16)
						return
					}
				} else {
					m.G0 = v13 + int32(16)
					return
				}
			}
		} else {
			v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 1))))
			if v42 == int32(1) {
				v47 = F__ZN6String6appendEPKcm(m, l1, int32(8575453), int32(9))
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					return
				} else {
					m.G0 = v13 + int32(16)
					return
				}
			} else {
				m.G0 = v13 + int32(16)
				return
			}
		}
	}
}

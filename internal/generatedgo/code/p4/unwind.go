package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Unwind_DeleteException(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = F_logAPIs(m)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		if v8 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = l0
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954336, 0, 4)))
			v14 = F_fprintf(m, v12, int32(8951462), v6)
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return
			} else {
				v16 = F_fflush(m, v12)
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					return
				} else {
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v19 != 0 {
						m.T0[v19].(func(*base.Module, int32, int32))(m, int32(1), l0)
						mBase = m.M
						v22 = m.ExcPending
						if v22 != 0 {
							return
						} else {
							m.G0 = v6 + int32(16)
							return
						}
					} else {
						m.G0 = v6 + int32(16)
						return
					}
				}
			}
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v19 != 0 {
				m.T0[v19].(func(*base.Module, int32, int32))(m, int32(1), l0)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return
				} else {
					m.G0 = v6 + int32(16)
					return
				}
			} else {
				m.G0 = v6 + int32(16)
				return
			}
		}
	}
}

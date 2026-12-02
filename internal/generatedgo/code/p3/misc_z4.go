package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z47opt_trace_disable_if_no_stored_proc_func_accessP3THDP7sp_head(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1872, 1))))
	if v9&int32(1) == int32(0) {
		m.G0 = v7 + int32(16)
		return
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10348, 4)))
		if v14 != 0 {
			m.G0 = v7 + int32(16)
			return
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
			if v15 == int32(0) {
				m.G0 = v7 + int32(16)
				return
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4)))
				if v18 != 0 {
					m.G0 = v7 + int32(16)
					return
				} else {
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4))) = l0 + int32(5440)
					v25 = F__Z25check_show_routine_accessP3THDP7sp_headPb(m, l0, l1, v7+int32(15))
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4))) = v19
						if v25 == int32(0) {
							v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))))
							if v30&int32(1) != 0 {
							} else {
								v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
								if v33 == int32(0) {
								} else {
									v36 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 1))) = uint8(v36)
								}
							}
						} else {
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
							if v33 == int32(0) {
							} else {
								v36 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 1))) = uint8(v36)
							}
						}
						m.G0 = v7 + int32(16)
						return
					}
				}
			}
		}
	}
}

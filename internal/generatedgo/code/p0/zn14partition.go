package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN14partition_info14vers_set_limitEybPKc(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	v3 = l2
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	if l1 == int64(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(8728715)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = l3
		F_my_error(m, int32(4127), int32(0), v8)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			m.G0 = v8 + int32(16)
			return base.B2i32(l1 == int64(0))
		}
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 64, 8))) = l1
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 72, 1))) = uint8(v3)
		m.G0 = v8 + int32(16)
		return base.B2i32(l1 == int64(0))
	}
}
func F__ZN14partition_info32set_up_defaults_for_partitioningEP3THDP7handlerP14HA_CREATE_INFOj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 1))))
	if v6 != 0 {
		return int32(0)
	} else {
		v9 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 1))) = uint8(v9)
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 1))))
		if v12 == v9 {
			v16 = F__ZN14partition_info25set_up_default_partitionsEP3THDP7handlerP14HA_CREATE_INFOj(m, l0, l1, l2, int32(0), l3)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				if v16 != 0 {
					v32 = v9
					return v32
				} else {
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
					if v20 == int32(0) {
						return int32(0)
					} else {
						v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 374, 1))))
						if v26 != int32(1) {
							v32 = int32(0)
							return v32
						} else {
							v30 = F__ZN14partition_info28set_up_default_subpartitionsEP3THDP7handlerP14HA_CREATE_INFO(m, l0, l1, l2, int32(0))
							mBase = m.M
							v31 = m.ExcPending
							if v31 != 0 {
								return int32(0)
							} else {
								v32 = v30
								return v32
							}
						}
					}
				}
			}
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
			if v20 == int32(0) {
				return int32(0)
			} else {
				v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 374, 1))))
				if v26 != int32(1) {
					v32 = int32(0)
					return v32
				} else {
					v30 = F__ZN14partition_info28set_up_default_subpartitionsEP3THDP7handlerP14HA_CREATE_INFO(m, l0, l1, l2, int32(0))
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return int32(0)
					} else {
						v32 = v30
						return v32
					}
				}
			}
		}
	}
}

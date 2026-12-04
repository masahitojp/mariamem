package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN4DateC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61, v61__h uint64
	_, _ = v61, v61__h
	var v65, v65__h uint64
	_, _ = v65, v65__h
	var v68 int32
	_ = v68
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v77 int32
	_ = v77
	var v80, v80__h uint64
	_, _ = v80, v80__h
	var v84, v84__h uint64
	_, _ = v84, v84__h
	v7 = m.G0
	v9 = v7 - int32(80)
	m.G0 = v9
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 4)))
	v15 = v13 & int32(58720256)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 92, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 4)))
		v24 = m.T0[v23].(func(*base.Module, int32) int32)(m, v18)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			if v24 == int32(11) {
				v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1888, 1))))
				if v29&int32(4) == int32(0) {
					v35 = int32(16951912)
				} else {
					v35 = int32(16951908)
				}
			} else {
				v35 = int32(16951908)
			}
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 332, 4)))
			v42 = m.T0[v41].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, l1, v9+int32(8), v15|v36|int32(32))
			mBase = m.M
			v43 = m.ExcPending
			if v43 != 0 {
				return int32(0)
			} else {
				if v42 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = int32(-2)
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v77
					v80, v80__h, v84, v84__h = base.Simd_p_fx202(m, v9, l0)
					m.G0 = v9 + int32(80)
					return l0
				} else {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
					if v46 != int32(2) {
						v68 = v46
						if v68 != int32(1) {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = int32(0)
							v73, v73__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v9, int32(20), v73, v73__h)
						}
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v77
						v80, v80__h, v84, v84__h = base.Simd_p_fx202(m, v9, l0)
						m.G0 = v9 + int32(80)
						return l0
					} else {
						v53 = F__Z26time_to_datetime_with_warnP3THDPK13st_mysql_timePS1_16date_conv_mode_t(m, l1, v9+int32(8), v9+int32(44), v15)
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							return int32(0)
						} else {
							if v53 != 0 {
								v55 = int32(-2)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v55
								v68 = v55
							} else {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v58
								base.Simd_p_fx128(m, v9)
								v68 = v58
							}
							if v68 != int32(1) {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = int32(0)
								v73, v73__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v9, int32(20), v73, v73__h)
							}
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v77
							v80, v80__h, v84, v84__h = base.Simd_p_fx202(m, v9, l0)
							m.G0 = v9 + int32(80)
							return l0
						}
					}
				}
			}
		}
	}
}

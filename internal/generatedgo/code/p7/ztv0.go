package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZTv0_n12_NSt3__214basic_ifstreamIcNS_11char_traitsIcEEED0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int64
	_ = v29
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2-int32(12))), 0, 4)))
	v6 = l0 + v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 108, 4))) = int32(16855592)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16855572)
	v13 = F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEED2Ev(m, v6+int32(8))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		v17 = F__ZNSt3__28ios_baseD2Ev(m, v6+int32(108))
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			if v6 == int32(0) {
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v22 == int32(0) {
				} else {
					v26 = F_malloc_usable_size(m, v6)
					mBase = m.M
					v29 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v26))
				}
			}
			F_dlfree(m, v6)
			mBase = m.M
			return
		}
	}
}
func F__ZTv0_n12_NSt3__214basic_ofstreamIcNS_11char_traitsIcEEED1Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2-int32(12))), 0, 4)))
	v6 = l0 + v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 104, 4))) = int32(16855748)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16855728)
	v13 = F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEED2Ev(m, v6+int32(4))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		v19 = F__ZNSt3__28ios_baseD2Ev(m, v6+int32(104))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			return v6
		}
	}
}

package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__214basic_ifstreamIcNS_11char_traitsIcEEED0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int64
	_ = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = int32(16855592)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16855572)
	v8 = F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEED2Ev(m, l0+int32(8))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		v12 = F__ZNSt3__28ios_baseD2Ev(m, l0+int32(108))
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return
		} else {
			if l0 == int32(0) {
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v17 == int32(0) {
				} else {
					v21 = F_malloc_usable_size(m, l0)
					mBase = m.M
					v24 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v21))
				}
			}
			F_dlfree(m, l0)
			mBase = m.M
			return
		}
	}
}
func F__ZNSt3__214basic_ifstreamIcNS_11char_traitsIcEEED1Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = int32(16855592)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16855572)
	v8 = F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEED2Ev(m, l0+int32(8))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v14 = F__ZNSt3__28ios_baseD2Ev(m, l0+int32(108))
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			return l0
		}
	}
}

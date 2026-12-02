package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZTv0_n12_NSt3__219basic_istringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEED1Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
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
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3-int32(12))), 0, 4)))
	v7 = l0 + v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 60, 4))) = int32(16855412)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16855392)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = int32(16853964)
	v14 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 51, 1))))
	if v14 < int32(0) {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 48, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4)))
		if v18 == int32(0) {
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v22 == int32(0) {
			} else {
				v26 = F_malloc_usable_size(m, v18)
				mBase = m.M
				v29 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v26))
			}
		}
		F_dlfree(m, v18)
		mBase = m.M
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = int32(16853556)
	v37 = F__ZNSt3__26localeD1Ev(m, v7+int32(12))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		return int32(0)
	} else {
		v41 = F__ZNSt3__28ios_baseD2Ev(m, v7+int32(60))
		mBase = m.M
		v42 = m.ExcPending
		if v42 != 0 {
			return int32(0)
		} else {
			return v7
		}
	}
}
func F__ZTv0_n12_NSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEED0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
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
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int64
	_ = v51
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3-int32(12))), 0, 4)))
	v7 = l0 + v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 56, 4))) = int32(16855232)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16855212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(16853964)
	v14 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 47, 1))))
	if v14 < int32(0) {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 4)))
		if v18 == int32(0) {
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v22 == int32(0) {
			} else {
				v26 = F_malloc_usable_size(m, v18)
				mBase = m.M
				v29 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v26))
			}
		}
		F_dlfree(m, v18)
		mBase = m.M
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(16853556)
	v37 = F__ZNSt3__26localeD1Ev(m, v7+int32(8))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		return
	} else {
		v39 = F__ZNSt3__28ios_baseD2Ev(m, v7+int32(56))
		mBase = m.M
		v40 = m.ExcPending
		if v40 != 0 {
			return
		} else {
			if v7 == int32(0) {
			} else {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v44 == int32(0) {
				} else {
					v48 = F_malloc_usable_size(m, v7)
					mBase = m.M
					v51 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v48))
				}
			}
			F_dlfree(m, v7)
			mBase = m.M
			return
		}
	}
}

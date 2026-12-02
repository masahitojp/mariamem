package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZNK8MDL_lock15MDL_object_lock33incompatible_waiting_types_bitmapEv(m *base.Module, l0 int32) int32 {
	return int32(16941792)
}
func F__ZNK8MDL_lock15MDL_scoped_lock17conflicting_locksEPK10MDL_ticket(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	return base.B2i32(v3 == int32(0))
}
func F__ZNK8MDL_lock9Fast_road5closeE13enum_mdl_type(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
	if int32(base.Ui32(v8)>>(uint(l1)%32))&int32(1) != 0 {
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v12 == int32(0) {
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749044, 0, 4)))
			if v16 == int32(0) {
			} else {
				v23 = int32(0)
				for {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v29 = v26 + v23<<(uint(int32(6))%32)
					v30 = F___pthread_mutex_lock(m, v29)
					mBase = m.M
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4))) = v31 + int32(1)
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 4)))
					v37 = v29 + int32(28)
					if v35 != v37 {
						v40 = v35
						for {
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v47
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = v46
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 40, 4)))
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 488, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = v40
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 488, 4))) = v40
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = v50 + int32(484)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4))) = v51
							v58 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 492, 2))))
							v59 = int32(1)
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 32, 4)))
							v62 = v58 | v59<<(uint(v60)%32)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 492, 2))) = uint16(v62)
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 32, 4)))
							v67 = v50 + v64<<(uint(int32(2))%32)
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 496, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 496, 4))) = v68 + v59
							v72 = int32(0)
							atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v40, int32(28), 4))), uint32(v72))
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
							if v75 != v37 {
								v40 = v75
								continue
							} else {
								break
							}
							break
						}
					} else {
					}
					v84 = F___pthread_mutex_unlock(m, v29)
					mBase = m.M
					v86 = v23 + int32(1)
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749044, 0, 4)))
					if base.Ui32(v86) < base.Ui32(v88) {
						v23 = v86
						continue
					} else {
						break
					}
					break
				}
			}
		}
	}
	return
}

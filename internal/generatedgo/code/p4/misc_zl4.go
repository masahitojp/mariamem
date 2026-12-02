package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL41queue_binlog_background_gtid_index_updateP17Gtid_index_writerjP8rpl_gtidj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	v8 = F___pthread_mutex_lock(m, int32(27467376))
	mBase = m.M
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27469832, 0, 4)))
	if v10 != 0 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27469832, 0, 4))) = v12
		v23 = v10
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = l0
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 8))) = int64(4294967296)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = l3
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = l2
		v31 = int32(0)
		v32 = int32(18558304)
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18558304, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v23
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18558304, 0, 4))) = v23 + int32(16)
		v39 = int32(27467404)
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467404, 0, 4)))
		if v41 == v31 {
			v45 = F___private_cond_signal(m, v39, int32(1))
			mBase = m.M
		} else {
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467404, 12, 4)))
			if v46 != 0 {
				v48 = int32(27467412)
				for {
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467412, 0, 4)))
					v55 = base.AtomicRmwCmpxchg32(m, v48, int32(0), v51, v51+int32(1))
					if v51 != v55 {
						continue
					} else {
						break
					}
					break
				}
				F___wasilibc_futex_wake_wasix(m, v48, int32(1))
				mBase = m.M
			} else {
			}
		}
		v66 = v31
		v68 = F___pthread_mutex_unlock(m, int32(27467376))
		mBase = m.M
		return v66
	} else {
		v17 = F_my_malloc(m, int32(24), int32(16))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			if v17 == int32(0) {
				v66 = int32(1)
			} else {
				v23 = v17
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = l0
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 8))) = int64(4294967296)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = l2
				v31 = int32(0)
				v32 = int32(18558304)
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18558304, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v23
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18558304, 0, 4))) = v23 + int32(16)
				v39 = int32(27467404)
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467404, 0, 4)))
				if v41 == v31 {
					v45 = F___private_cond_signal(m, v39, int32(1))
					mBase = m.M
				} else {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467404, 12, 4)))
					if v46 != 0 {
						v48 = int32(27467412)
						for {
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467412, 0, 4)))
							v55 = base.AtomicRmwCmpxchg32(m, v48, int32(0), v51, v51+int32(1))
							if v51 != v55 {
								continue
							} else {
								break
							}
							break
						}
						F___wasilibc_futex_wake_wasix(m, v48, int32(1))
						mBase = m.M
					} else {
					}
				}
				v66 = v31
			}
			v68 = F___pthread_mutex_unlock(m, int32(27467376))
			mBase = m.M
			return v66
		}
	}
}

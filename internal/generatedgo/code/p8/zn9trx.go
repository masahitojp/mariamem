package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN9trx_sys_t23any_active_transactionsEPm(m *base.Module, l0 int32) int32 {
	var __spinGuard uint32
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int64
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	v2 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v2
	v14 = F___pthread_mutex_lock(m, int32(18640064))
	mBase = m.M
	v15 = int32(18640128)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18640128, 0, 4)))
	if v16 != v15 {
		v21 = v16
		for {
			__spinGuard++
			if __spinGuard&8191 == 0 {
				base.SpinRelax()
			}
			v24 = v7 + int32(12)
			v26 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v21, int32(112), 4)))))
			switch v26 - int32(2) {
			case 0:
				v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 8)))
				if v29 != int64(0) {
					v34 = v24
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v35 + int32(1)
				} else {
				}
			case 1, 2:
				v34 = v7 + int32(8)
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v35 + int32(1)
			case 3:
				v34 = v24
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v35 + int32(1)
			default:
			}
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
			if v40 != int32(18640128) {
				v21 = v40
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	v48 = F___pthread_mutex_unlock(m, int32(18640064))
	mBase = m.M
	if l0 != 0 {
		v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v49
	} else {
	}
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
	m.G0 = v7 + int32(16)
	return v51
}

package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL27innodb_ft_cache_size_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27568136), int32(0), 4))), uint32(v6))
	return
}
func F__ZL27innodb_status_output_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742912, 0, 4)))
	if v6 != 0 {
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v7)
		v10 = F___pthread_mutex_unlock(m, int32(27404240))
		mBase = m.M
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742912, 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		m.T0[v16].(func(*base.Module, int32, int32, int32))(m, v12, int32(0), int32(15000))
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			v20 = F___pthread_mutex_lock(m, int32(27404240))
			mBase = m.M
			return
		}
	} else {
		return
	}
}

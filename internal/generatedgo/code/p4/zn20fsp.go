package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN20fsp_binlog_page_fifo12release_pageEP21fsp_binlog_page_entry(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	v4 = F___pthread_mutex_lock(m, l0)
	mBase = m.M
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v5 != 0 {
		v7 = v5 - int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v7
		if v7 != 0 {
		} else {
			v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))))
			if v9 == int32(0) {
				v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 1))))
				if v12 != int32(1) {
				} else {
					v16 = l0 + int32(28)
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
					if v18 == int32(0) {
						v22 = F___private_cond_signal(m, v16, int32(-1))
						mBase = m.M
					} else {
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
						if v23 != 0 {
							v25 = l0 + int32(36)
							for {
								v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
								v32 = base.AtomicRmwCmpxchg32(m, v25, int32(0), v28, v28+int32(1))
								if v28 != v32 {
									continue
								} else {
									break
								}
								break
							}
							F___wasilibc_futex_wake_wasix(m, v25, int32(2147483647))
							mBase = m.M
						} else {
						}
					}
				}
			} else {
				v16 = l0 + int32(28)
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
				if v18 == int32(0) {
					v22 = F___private_cond_signal(m, v16, int32(-1))
					mBase = m.M
				} else {
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
					if v23 != 0 {
						v25 = l0 + int32(36)
						for {
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
							v32 = base.AtomicRmwCmpxchg32(m, v25, int32(0), v28, v28+int32(1))
							if v28 != v32 {
								continue
							} else {
								break
							}
							break
						}
						F___wasilibc_futex_wake_wasix(m, v25, int32(2147483647))
						mBase = m.M
					} else {
					}
				}
			}
		}
		v42 = F___pthread_mutex_unlock(m, l0)
		mBase = m.M
		return
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824623), int32(8704502), int32(277))
		mBase = m.M
		v47 = m.ExcPending
		if v47 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}

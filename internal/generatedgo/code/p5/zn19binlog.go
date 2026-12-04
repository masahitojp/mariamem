package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN19binlog_chunk_readerD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v74 int32
	_ = v74
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v7 != 0 {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589600, 0, 4)))
		v10 = F___pthread_mutex_lock(m, v9)
		mBase = m.M
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		if v11 == int32(0) {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824623), int32(8704502), int32(277))
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				m.ExcPending = 0
				m.G0 = v6
				F__ZSt9terminatev(m)
				mBase = m.M
				v74 = m.ExcPending
				if v74 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v20 = v11 - int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v20
			if v20 != 0 {
			} else {
				v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 5, 1))))
				if v22 == int32(0) {
					v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 7, 1))))
					if v25 != int32(1) {
					} else {
						v29 = v9 + int32(28)
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
						if v31 == int32(0) {
							v35 = F___private_cond_signal(m, v29, int32(-1))
							mBase = m.M
						} else {
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4)))
							if v36 != 0 {
								v38 = v9 + int32(36)
								for {
									v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
									v45 = base.AtomicRmwCmpxchg32(m, v38, int32(0), v41, v41+int32(1))
									if v41 != v45 {
										continue
									} else {
										break
									}
									break
								}
								F___wasilibc_futex_wake_wasix(m, v38, int32(2147483647))
								mBase = m.M
							} else {
							}
						}
					}
				} else {
					v29 = v9 + int32(28)
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
					if v31 == int32(0) {
						v35 = F___private_cond_signal(m, v29, int32(-1))
						mBase = m.M
					} else {
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4)))
						if v36 != 0 {
							v38 = v9 + int32(36)
							for {
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
								v45 = base.AtomicRmwCmpxchg32(m, v38, int32(0), v41, v41+int32(1))
								if v41 != v45 {
									continue
								} else {
									break
								}
								break
							}
							F___wasilibc_futex_wake_wasix(m, v38, int32(2147483647))
							mBase = m.M
						} else {
						}
					}
				}
			}
			v55 = F___pthread_mutex_unlock(m, v9)
			mBase = m.M
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = int64(0)
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			if v60 < int32(0) {
				return
			} else {
				v64 = F_my_close(m, v60, int32(0))
				mBase = m.M
				v65 = m.ExcPending
				if v65 != 0 {
					m.ExcPending = 0
					m.G0 = v6
					F__ZSt9terminatev(m)
					mBase = m.M
					v74 = m.ExcPending
					if v74 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			}
		}
	} else {
		v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
		if v60 < int32(0) {
			return
		} else {
			v64 = F_my_close(m, v60, int32(0))
			mBase = m.M
			v65 = m.ExcPending
			if v65 != 0 {
				m.ExcPending = 0
				m.G0 = v6
				F__ZSt9terminatev(m)
				mBase = m.M
				v74 = m.ExcPending
				if v74 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return
			}
		}
	}
}

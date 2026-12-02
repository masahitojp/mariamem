package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN20fsp_binlog_page_fifo18start_flush_threadEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int64
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int64
	_ = v56
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int64
	_ = v66
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	v2 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 157, 2))) = uint16(v2)
	v12 = F__Znwm(m, int32(4))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		v16 = v2
		v17 = int32(m.ExcTag)
		v18 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		if v16 == int32(0) {
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v24 == int32(0) {
			} else {
				v28 = F_malloc_usable_size(m, v16)
				mBase = m.M
				v31 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v28))
			}
		}
		F_dlfree(m, v16)
		mBase = m.M
		{
			m.ExcTag = uint32(v17)
			m.ExcVals[0] = uint64(v18)
			m.ExcPending = 1
		}
		return
	} else {
		v14 = F__ZNSt3__215__thread_structC2Ev(m, v12)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			v16 = v12
			v17 = int32(m.ExcTag)
			v18 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			if v16 == int32(0) {
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v24 == int32(0) {
				} else {
					v28 = F_malloc_usable_size(m, v16)
					mBase = m.M
					v31 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v28))
				}
			}
			F_dlfree(m, v16)
			mBase = m.M
			{
				m.ExcTag = uint32(v17)
				m.ExcVals[0] = uint64(v18)
				m.ExcPending = 1
			}
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v14
			v36 = F__Znwm(m, int32(8))
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				v65 = int32(m.ExcTag)
				v66 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev(m, v7+int32(12))
				mBase = m.M
				v72 = m.ExcPending
				if v72 != 0 {
				} else {
					{
						m.ExcTag = uint32(v65)
						m.ExcVals[0] = uint64(v66)
						m.ExcPending = 1
					}
				}
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4))) = l0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v14
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v36
				v47 = F___wrap_pthread_create(m, v7+int32(4), int32(0), int32(12468), v36)
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					v55 = int32(m.ExcTag)
					v56 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev(m, v7+int32(8))
					mBase = m.M
					v62 = m.ExcPending
					if v62 != 0 {
					} else {
						{
							m.ExcTag = uint32(v55)
							m.ExcVals[0] = uint64(v56)
							m.ExcPending = 1
						}
					}
					v65 = int32(m.ExcTag)
					v66 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev(m, v7+int32(12))
					mBase = m.M
					v72 = m.ExcPending
					if v72 != 0 {
					} else {
						{
							m.ExcTag = uint32(v65)
							m.ExcVals[0] = uint64(v66)
							m.ExcPending = 1
						}
					}
					return
				} else {
					if v47 == int32(0) {
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
						if v74 == int32(0) {
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v77
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(0)
							v83 = F__ZNSt3__26threadD2Ev(m, v7+int32(4))
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return
							} else {
								v85 = F___pthread_mutex_lock(m, l0)
								mBase = m.M
								v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 157, 1))))
								if v86 == int32(0) {
									for {
										v96 = F___pthread_cond_timedwait(m, l0+int32(28), l0, int32(0))
										mBase = m.M
										v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 157, 1))))
										if v97 != int32(1) {
											continue
										} else {
											break
										}
										break
									}
								} else {
								}
								v104 = F___pthread_mutex_unlock(m, l0)
								mBase = m.M
								m.G0 = v7 + int32(16)
								return
							}
						} else {
							F__ZSt9terminatev(m)
							mBase = m.M
							v109 = m.ExcPending
							if v109 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						}
					} else {
						F__ZNSt3__220__throw_system_errorEiPKc(m, v47, int32(8683714))
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							v55 = int32(m.ExcTag)
							v56 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev(m, v7+int32(8))
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
							} else {
								{
									m.ExcTag = uint32(v55)
									m.ExcVals[0] = uint64(v56)
									m.ExcPending = 1
								}
							}
							v65 = int32(m.ExcTag)
							v66 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev(m, v7+int32(12))
							mBase = m.M
							v72 = m.ExcPending
							if v72 != 0 {
							} else {
								{
									m.ExcTag = uint32(v65)
									m.ExcVals[0] = uint64(v66)
									m.ExcPending = 1
								}
							}
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					}
				}
			}
		}
	}
}

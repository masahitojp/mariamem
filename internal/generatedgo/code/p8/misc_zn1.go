package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN10IndexPurgeC2EP5trx_tP12dict_index_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v30 int64
	_ = v30
	var v32, v32__h uint64
	_, _ = v32, v32__h
	var v42 int32
	_ = v42
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int64
	_ = v71
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int64
	_ = v79
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	v4 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(144)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = l1
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = l0 + int32(32)
	v23 = l0 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v23
	v26 = l0 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v23
	v30 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 752, 8))) = v30
	v32, v32__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(736), v32, v32__h)
	base.Simd_p_v128_store(m, l0, int32(720), v32, v32__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 768, 8))) = v30
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 8))) = int64(34359738368)
	v42 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = v42
	base.Simd_p_v128_store(m, l0, int32(784), v32, v32__h)
	base.Simd_p_v128_store(m, l0, int32(800), v32, v32__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 816, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 824, 4))) = l2
	base.MemoryFill(m, v7, v42, int32(140))
	v58 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v7)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		v78 = int32(m.ExcTag)
		v79 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		F__ZN5mtr_tD2Ev(m, l0)
		mBase = m.M
		v85 = m.ExcPending
		if v85 != 0 {
		} else {
			{
				m.ExcTag = uint32(v78)
				m.ExcVals[0] = uint64(v79)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 140, 4))) = int32(8915914)
		v64 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v58, v7+int32(140))
		mBase = m.M
		v65 = m.ExcPending
		if v65 != 0 {
			v70 = int32(m.ExcTag)
			v71 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			F__ZN2ib4infoD2Ev(m, v58)
			mBase = m.M
			v75 = m.ExcPending
			if v75 != 0 {
			} else {
				{
					m.ExcTag = uint32(v70)
					m.ExcVals[0] = uint64(v71)
					m.ExcPending = 1
				}
			}
			v78 = int32(m.ExcTag)
			v79 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			F__ZN5mtr_tD2Ev(m, l0)
			mBase = m.M
			v85 = m.ExcPending
			if v85 != 0 {
			} else {
				{
					m.ExcTag = uint32(v78)
					m.ExcVals[0] = uint64(v79)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			v68 = F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m, v64, l2+int32(12))
			mBase = m.M
			v69 = m.ExcPending
			if v69 != 0 {
				v70 = int32(m.ExcTag)
				v71 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				F__ZN2ib4infoD2Ev(m, v58)
				mBase = m.M
				v75 = m.ExcPending
				if v75 != 0 {
				} else {
					{
						m.ExcTag = uint32(v70)
						m.ExcVals[0] = uint64(v71)
						m.ExcPending = 1
					}
				}
				v78 = int32(m.ExcTag)
				v79 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				F__ZN5mtr_tD2Ev(m, l0)
				mBase = m.M
				v85 = m.ExcPending
				if v85 != 0 {
				} else {
					{
						m.ExcTag = uint32(v78)
						m.ExcVals[0] = uint64(v79)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				F__ZN2ib4infoD2Ev(m, v58)
				mBase = m.M
				v88 = m.ExcPending
				if v88 != 0 {
					return int32(0)
				} else {
					m.G0 = v7 + int32(144)
					return l0
				}
			}
		}
	}
}
func F__ZN10MDL_ticket14downgrade_lockE13enum_mdl_type(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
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
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v8 == l1 {
		return
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 632, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, v11)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			v17 = int32(1)
			v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v16<<(uint(v17)%32))), 0, 2))))
			v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+l1<<(uint(v17)%32))), 0, 2))))
			if (v20^int32(-1))&v26 != 0 {
				return
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
				v30 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(32), 4)))))
				if v30 != 0 {
					v31 = F___pthread_mutex_lock(m, v30)
					mBase = m.M
					v33 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(32), 4)))))
					if v33 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = l1
						v35 = F___pthread_mutex_unlock(m, v30)
						mBase = m.M
						return
					} else {
						v36 = F___pthread_mutex_unlock(m, v30)
						mBase = m.M
						v38 = v28 + int32(396)
						v40 = F___pthread_mutex_lock(m, v38)
						mBase = m.M
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 72, 4)))
						if v41 != 0 {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 76, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 76, 4))) = v42 + int32(1)
							for {
								v50 = F_pthread_cond_wait(m, v28+int32(420), v38)
								mBase = m.M
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 72, 4)))
								if v51 != 0 {
									continue
								} else {
									break
								}
								break
							}
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 76, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 76, 4))) = v52 - int32(1)
						} else {
						}
						v58 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 80, 1))) = uint8(v58)
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v61
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4))) = v60
						v65 = v28 + int32(496)
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
						v69 = v65 + v66<<(uint(int32(2))%32)
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
						v72 = v70 - int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v72
						v75 = l0 + int32(4)
						if v72 == int32(0) {
							v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 492, 2))))
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
							v82 = v78 & base.I32_rotl(int32(-2), v80)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 492, 2))) = uint16(v82)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = l1
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 488, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = v75
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 488, 4))) = v75
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v28 + int32(484)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v85
						v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 492, 2))))
						v93 = int32(1)
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
						v96 = v92 | v93<<(uint(v94)%32)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 492, 2))) = uint16(v96)
						v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
						v101 = v65 + v98<<(uint(int32(2))%32)
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v102 + v93
						F__ZN8MDL_lock18reschedule_waitersEv(m, v28)
						mBase = m.M
						v107 = m.ExcPending
						if v107 != 0 {
							return
						} else {
							v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 80, 1))))
							if v109 != 0 {
								v110 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 80, 1))) = uint8(v110)
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 76, 4)))
								if v112 != 0 {
									v124 = F_pthread_cond_signal(m, v28+int32(420))
									mBase = m.M
								} else {
								}
							} else {
								v113 = F___pthread_mutex_lock(m, v38)
								mBase = m.M
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 72, 4)))
								v116 = v114 - int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 72, 4))) = v116
								if v116 != 0 {
								} else {
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 76, 4)))
									if v118 == int32(0) {
									} else {
										v124 = F_pthread_cond_signal(m, v28+int32(420))
										mBase = m.M
									}
								}
							}
							v126 = F___pthread_mutex_unlock(m, v38)
							mBase = m.M
							return
						}
					}
				} else {
					v38 = v28 + int32(396)
					v40 = F___pthread_mutex_lock(m, v38)
					mBase = m.M
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 72, 4)))
					if v41 != 0 {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 76, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 76, 4))) = v42 + int32(1)
						for {
							v50 = F_pthread_cond_wait(m, v28+int32(420), v38)
							mBase = m.M
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 72, 4)))
							if v51 != 0 {
								continue
							} else {
								break
							}
							break
						}
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 76, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 76, 4))) = v52 - int32(1)
					} else {
					}
					v58 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 80, 1))) = uint8(v58)
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v61
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4))) = v60
					v65 = v28 + int32(496)
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
					v69 = v65 + v66<<(uint(int32(2))%32)
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
					v72 = v70 - int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v72
					v75 = l0 + int32(4)
					if v72 == int32(0) {
						v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 492, 2))))
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
						v82 = v78 & base.I32_rotl(int32(-2), v80)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 492, 2))) = uint16(v82)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = l1
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 488, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = v75
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 488, 4))) = v75
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v28 + int32(484)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v85
					v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 492, 2))))
					v93 = int32(1)
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
					v96 = v92 | v93<<(uint(v94)%32)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 492, 2))) = uint16(v96)
					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
					v101 = v65 + v98<<(uint(int32(2))%32)
					v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v102 + v93
					F__ZN8MDL_lock18reschedule_waitersEv(m, v28)
					mBase = m.M
					v107 = m.ExcPending
					if v107 != 0 {
						return
					} else {
						v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 80, 1))))
						if v109 != 0 {
							v110 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 80, 1))) = uint8(v110)
							v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 76, 4)))
							if v112 != 0 {
								v124 = F_pthread_cond_signal(m, v28+int32(420))
								mBase = m.M
							} else {
							}
						} else {
							v113 = F___pthread_mutex_lock(m, v38)
							mBase = m.M
							v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 72, 4)))
							v116 = v114 - int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 72, 4))) = v116
							if v116 != 0 {
							} else {
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 76, 4)))
								if v118 == int32(0) {
								} else {
									v124 = F_pthread_cond_signal(m, v28+int32(420))
									mBase = m.M
								}
							}
						}
						v126 = F___pthread_mutex_unlock(m, v38)
						mBase = m.M
						return
					}
				}
			}
		}
	}
}
func F__ZN10fil_node_t10read_page0EPKhb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int64
	_ = v53
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var __phi127 int32
	_ = __phi127
	var v130 int32
	_ = v130
	var __phi130 int32
	_ = __phi130
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v250 int32
	_ = v250
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v280 int32
	_ = v280
	var v288 int32
	_ = v288
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v353 int32
	_ = v353
	var v361 int32
	_ = v361
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v380 int32
	_ = v380
	var v385 int32
	_ = v385
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v465 int32
	_ = v465
	var v469 int32
	_ = v469
	var v472 int64
	_ = v472
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v494 int32
	_ = v494
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v519 int32
	_ = v519
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v549 int32
	_ = v549
	var v554 int32
	_ = v554
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v581 int32
	_ = v581
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v600 int64
	_ = v600
	var v605 int32
	_ = v605
	var v609 int32
	_ = v609
	var v613 int64
	_ = v613
	var v617 int64
	_ = v617
	var v620 int64
	_ = v620
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v628 int32
	_ = v628
	var v634 int32
	_ = v634
	var v662 int32
	_ = v662
	var v686 int32
	_ = v686
	var v690 int32
	_ = v690
	var v693 int64
	_ = v693
	var v716 int32
	_ = v716
	v21 = m.G0
	v23 = v21 - int32(224)
	m.G0 = v23
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 192, 4)))
	if v26&int32(16) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	goto L9
L2:
	;
	v33 = v26&int32(15) - int32(3)
	if base.Ui32(int32(5)) <= base.Ui32(v33) {
		v49 = int32(0)
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v43 = int32(base.Ui32(v26)>>(uint(int32(1))%32)) & int32(7)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v43 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33<<(uint(int32(2))%32))), 16874288, 4)))
	v49 = v38
	goto L1
L6:
	;
	v47 = int32(512) << (uint(v43) % 32)
	goto L8
L7:
	;
	v47 = v46
	goto L8
L8:
	;
	v49 = v47
	goto L1
L9:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v53 = F___lseek(m, v50, int64(0), int32(2))
	mBase = m.M
	goto L10
L10:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 64, 8))) = v53
	if v53 == int64(-1) {
		v716 = int32(0)
		goto L12
	} else {
		goto L13
	}
L12:
	;
	m.G0 = v23 + int32(224)
	return v716
L13:
	;
	v62 = v49 << (uint(int32(2)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 60, 4))) = v62
	goto L15
L14:
	;
	if v119 == int32(0) {
		goto L196
	} else {
		goto L197
	}
L15:
	;
	if base.Ui64(v53) < base.Ui64(base.I64_extend_i32_u(v62)) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L14
L17:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v662 = m.ExcPending
	if v662 != 0 {
		goto L193
	} else {
		goto L194
	}
L18:
	;
	v67 = v23 + int32(80)
	base.MemoryFill(m, v67, int32(0), int32(140))
	v73 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v67)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L17
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v108&int32(32) != 0 {
		goto L30
	} else {
		goto L31
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 76, 4))) = int32(8921910)
	v79 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v73, v23+int32(76))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L17
	} else {
		goto L22
	}
L22:
	;
	v83 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v79, l0+int32(4))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L17
	} else {
		goto L23
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 76, 4))) = int32(8915366)
	v89 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v83, v23+int32(76))
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L17
	} else {
		goto L24
	}
L24:
	;
	v93 = F__ZN2ib6loggerlsIyEERS0_RKT_(m, v89, v23-int32(-64))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L17
	} else {
		goto L25
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 76, 4))) = int32(8916280)
	v99 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v93, v23+int32(76))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L17
	} else {
		goto L26
	}
L26:
	;
	v103 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v99, v23+int32(60))
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L17
	} else {
		goto L27
	}
L27:
	;
	F__ZN2ib5errorD2Ev(m, v73)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L17
	} else {
		goto L28
	}
L28:
	;
	v716 = int32(0)
	goto L12
L29:
	;
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4))) = v628
	F__Z15sql_print_errorPKcz(m, int32(8510738), v23+int32(48))
	mBase = m.M
	v634 = m.ExcPending
	if v634 != 0 {
		goto L17
	} else {
		goto L192
	}
L30:
	;
	v540 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	v542 = v540 & int32(-7)
	v544 = v542 | int32(2)
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 192, 4)))
	if v546&int32(224) != 0 {
		goto L166
	} else {
		goto L167
	}
L31:
	;
	v113 = F___wrap_posix_memalign(m, v23+int32(80), v49, v49)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L17
	} else {
		goto L32
	}
L32:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 80, 4)))
	if v113 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v119 = int32(0)
	goto L35
L34:
	;
	v119 = v118
	goto L35
L35:
	;
	v122 = F__Z17os_file_read_funcRK9IORequestiPvymPm(m, int32(16874272), v116, v119, int64(0), v49, int32(0))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L17
	} else {
		goto L36
	}
L36:
	;
	if v122 != 0 {
		goto L29
	} else {
		goto L37
	}
L37:
	;
	__phi127 = l1
	__phi130 = v119
	v127 = __phi127
	v130 = __phi130
	goto L38
L38:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 34, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 38, 4)))
	if v147 == v148 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 192, 4)))
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 4))) = v511
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 36, 4))) = v188
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4))) = v510
	F__Z15sql_print_errorPKcz(m, int32(8510783), v23+int32(32))
	mBase = m.M
	v519 = m.ExcPending
	if v519 != 0 {
		goto L17
	} else {
		goto L165
	}
L40:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 34, 4)))
	v156 = int32(8)
	v162 = int32(base.Ui32((v150^base.I32_rotr(v150, int32(16)))&int32(-16711936))>>(uint(v156)%32)) ^ base.I32_rotr(v150, v156)
	goto L42
L41:
	;
	v162 = int32(-1)
	goto L42
L42:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130+int32(46))), 0, 4)))
	v166 = int32(16)
	v169 = int32(-16711936)
	v171 = int32(8)
	v175 = int32(base.Ui32((v165^base.I32_rotr(v165, v166))&v169)>>(uint(v171)%32)) ^ base.I32_rotr(v165, v171)
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130+int32(54))), 0, 4)))
	v188 = int32(base.Ui32((v178^base.I32_rotr(v178, v166))&v169)>>(uint(v171)%32)) ^ base.I32_rotr(v178, v171)
	v189 = int32(0)
	if v127 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	if v188|v162|v175 == int32(0) {
		__phi127 = v189
		__phi130 = v127
		v127 = __phi127
		v130 = __phi130
		goto L38
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130+int32(50))), 0, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 62, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v188&int32(16) != 0 {
		goto L54
	} else {
		goto L55
	}
L46:
	;
	goto L45
L47:
	;
	if v127 != 0 {
		__phi127 = v189
		__phi130 = v127
		v127 = __phi127
		v130 = __phi130
		goto L38
	} else {
		goto L164
	}
L48:
	;
	v421 = F__Z21buf_page_is_corruptedbPKhj(m, l2^int32(1), v130, v417)
	mBase = m.M
	v422 = m.ExcPending
	if v422 != 0 {
		goto L17
	} else {
		goto L139
	}
L49:
	;
	v417 = v188
	goto L48
L50:
	;
	if v407&int32(15) != v406 {
		goto L47
	} else {
		goto L138
	}
L51:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 192, 4)))
	if v380&int32(134216703) == v188 {
		goto L49
	} else {
		goto L125
	}
L52:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 192, 4)))
	if v361&int32(134216703) == v188&int32(-1041) {
		goto L49
	} else {
		goto L119
	}
L53:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 192, 4)))
	v316 = v314 ^ v315
	if v316&int32(134216703) == int32(0) {
		v417 = v314
		goto L48
	} else {
		goto L100
	}
L54:
	;
	if base.Ui32(v188) <= base.Ui32(int32(223)) {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	goto L56
L56:
	;
	if v178 == int32(0) {
		goto L52
	} else {
		goto L62
	}
L57:
	;
	v205 = v188 & int32(15)
	if base.Ui32(v205-int32(3)) < base.Ui32(int32(5)) {
		goto L51
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	if v178 != int32(-1) {
		v314 = v188
		goto L53
	} else {
		goto L61
	}
L60:
	;
	goto L59
L61:
	;
	goto L47
L62:
	;
	v216 = v188 & int32(33)
	if v188&int32(-67584) != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	if base.Ui32(int32(262143)) < base.Ui32(v188) {
		goto L47
	} else {
		goto L82
	}
L64:
	;
	if v216 == int32(32) {
		goto L63
	} else {
		goto L65
	}
L65:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 32, 4)))
	v225 = int32(base.Ui32(v188)>>(uint(int32(6))%32)) & int32(15)
	if int32(1)<<(uint(v225)%32)&int32(38) != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v233 = base.B2i32(base.Ui32(v225) <= base.Ui32(int32(5)))
	goto L68
L67:
	;
	v233 = int32(0)
	goto L68
L68:
	;
	if v233 != 0 {
		goto L63
	} else {
		goto L69
	}
L69:
	;
	if v188&int32(512) != 0 {
		goto L63
	} else {
		goto L70
	}
L70:
	;
	v239 = int32(base.Ui32(v188)>>(uint(int32(1))%32)) & int32(7)
	if v239 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	if v216 != int32(33) {
		goto L63
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	if v225 == int32(0) {
		goto L52
	} else {
		goto L79
	}
L74:
	;
	if v225 != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v243 = v225
	goto L77
L76:
	;
	v243 = int32(5)
	goto L77
L77:
	;
	if base.Ui32(v243) < base.Ui32(v239) {
		goto L63
	} else {
		goto L78
	}
L78:
	;
	goto L73
L79:
	;
	if v221 == int32(0) {
		goto L52
	} else {
		goto L80
	}
L80:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v250 != int32(16384) {
		goto L52
	} else {
		goto L81
	}
L81:
	;
	goto L63
L82:
	;
	if v216 == int32(32) {
		goto L47
	} else {
		goto L83
	}
L83:
	;
	v260 = int32(6144)
	if v188&v260 == v260 {
		goto L47
	} else {
		goto L84
	}
L84:
	;
	v265 = int32(base.Ui32(v188) >> (uint(int32(6)) % 32))
	v269 = int32(base.Ui32(v188)>>(uint(int32(7))%32)) & int32(15)
	if (v265^base.B2i32(v269 != int32(0)))&int32(1) != 0 {
		goto L47
	} else {
		goto L85
	}
L85:
	;
	if base.Ui32(int32(9)) < base.Ui32(v269) {
		goto L47
	} else {
		goto L86
	}
L86:
	;
	v280 = int32(base.Ui32(v188)>>(uint(int32(13))%32)) & int32(15)
	if int32(1)<<(uint(v280)%32)&int32(38) != 0 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v288 = base.B2i32(base.Ui32(v280) <= base.Ui32(int32(5)))
	goto L89
L88:
	;
	v288 = int32(0)
	goto L89
L89:
	;
	if v288 != 0 {
		goto L47
	} else {
		goto L90
	}
L90:
	;
	if v188&int32(65536) != 0 {
		goto L47
	} else {
		goto L91
	}
L91:
	;
	v294 = int32(base.Ui32(v188)>>(uint(int32(1))%32)) & int32(7)
	if v294 != 0 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	if v216 != int32(33) {
		goto L47
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	v314 = v265<<(uint(int32(16))%32)&int32(65536) | (v188&int32(47) | v280<<(uint(int32(6))%32))
	goto L53
L95:
	;
	if v280 != 0 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v298 = v280
	goto L98
L97:
	;
	v298 = int32(5)
	goto L98
L98:
	;
	if base.Ui32(v298) < base.Ui32(v294) {
		goto L47
	} else {
		goto L99
	}
L99:
	;
	goto L94
L100:
	;
	v321 = int32(16)
	v322 = v315 & v321
	if v314&v321 != 0 {
		goto L103
	} else {
		goto L104
	}
L101:
	;
	if v315&int32(15) != v353 {
		goto L47
	} else {
		goto L118
	}
L102:
	;
	if v316&int32(15) == int32(0) {
		v417 = v314
		goto L48
	} else {
		goto L117
	}
L103:
	;
	if v322 != 0 {
		goto L102
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	if v322 == int32(0) {
		goto L47
	} else {
		goto L112
	}
L106:
	;
	v325 = int32(15)
	v330 = int32(base.Ui32(v315)>>(uint(int32(6))%32)) & v325
	if v330 != 0 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v332 = v330
	goto L109
L108:
	;
	v332 = int32(5)
	goto L109
L109:
	;
	v333 = base.B2i32(v314&v325 == v332)
	if v314&v325 == v332 {
		v417 = v314
		goto L48
	} else {
		goto L110
	}
L110:
	;
	if v333 == int32(0) {
		goto L47
	} else {
		goto L111
	}
L111:
	;
	v417 = v314
	goto L48
L112:
	;
	v341 = int32(base.Ui32(v314)>>(uint(int32(6))%32)) & int32(15)
	if v341 != 0 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v343 = v341
	goto L115
L114:
	;
	v343 = int32(5)
	goto L115
L115:
	;
	if v343 != v315&int32(15) {
		v353 = v343
		goto L101
	} else {
		goto L116
	}
L116:
	;
	v417 = v314
	goto L48
L117:
	;
	v353 = v314 & int32(15)
	goto L101
L118:
	;
	v417 = v314
	goto L48
L119:
	;
	if v361&int32(16) == int32(0) {
		goto L47
	} else {
		goto L120
	}
L120:
	;
	v374 = int32(base.Ui32(v188)>>(uint(int32(6))%32)) & int32(15)
	if v374 != 0 {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v376 = v374
	goto L123
L122:
	;
	v376 = int32(5)
	goto L123
L123:
	;
	if v376 == v361&int32(15) {
		goto L49
	} else {
		goto L124
	}
L124:
	;
	v406 = v376
	v407 = v361
	goto L50
L125:
	;
	v385 = v380 & int32(16)
	if v385 != 0 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v395 = v380 & int32(15)
	goto L128
L127:
	;
	v391 = int32(base.Ui32(v380)>>(uint(int32(6))%32)) & int32(15)
	if v391 != 0 {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	if v395 == v205 {
		goto L49
	} else {
		goto L132
	}
L129:
	;
	v393 = v391
	goto L131
L130:
	;
	v393 = int32(5)
	goto L131
L131:
	;
	v395 = v393
	goto L128
L132:
	;
	if v385 != 0 {
		v406 = v205
		v407 = v380
		goto L50
	} else {
		goto L133
	}
L133:
	;
	v397 = int32(15)
	v402 = int32(base.Ui32(v380)>>(uint(int32(6))%32)) & v397
	if v402 != 0 {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v404 = v402
	goto L136
L135:
	;
	v404 = int32(5)
	goto L136
L136:
	;
	if v188&v397 != v404 {
		goto L47
	} else {
		goto L137
	}
L137:
	;
	goto L49
L138:
	;
	goto L49
L139:
	;
	if v421 != 0 {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	if v127 != 0 {
		__phi127 = v189
		__phi130 = v127
		v127 = __phi127
		v130 = __phi130
		goto L38
	} else {
		goto L143
	}
L141:
	;
	goto L142
L142:
	;
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 32, 4)))
	if v431 != v162 {
		goto L145
	} else {
		goto L146
	}
L143:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))) = v423
	F__Z15sql_print_errorPKcz(m, int32(8672300), v23+int32(16))
	mBase = m.M
	v429 = m.ExcPending
	if v429 != 0 {
		goto L17
	} else {
		goto L144
	}
L144:
	;
	goto L14
L145:
	;
	if v127 != 0 {
		__phi127 = v189
		__phi130 = v127
		v127 = __phi127
		v130 = __phi130
		goto L38
	} else {
		goto L148
	}
L146:
	;
	goto L147
L147:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 132, 4)))
	if v440 == int32(0) {
		goto L150
	} else {
		goto L151
	}
L148:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = v433
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v431
	F__Z15sql_print_errorPKcz(m, int32(8510852), v23)
	mBase = m.M
	v439 = m.ExcPending
	if v439 != 0 {
		goto L17
	} else {
		goto L149
	}
L149:
	;
	goto L14
L150:
	;
	if v417&int32(16) != 0 {
		goto L153
	} else {
		goto L154
	}
L151:
	;
	goto L152
L152:
	;
	if v119 == int32(0) {
		goto L161
	} else {
		goto L162
	}
L153:
	;
	v455 = int32(0)
	goto L155
L154:
	;
	v450 = int32(base.Ui32(v417)>>(uint(int32(1))%32)) & int32(7)
	if v450 != 0 {
		goto L156
	} else {
		goto L157
	}
L155:
	;
	v456 = F__Z25fil_space_read_crypt_datamPKh(m, v455, v130)
	mBase = m.M
	v457 = m.ExcPending
	if v457 != 0 {
		goto L17
	} else {
		goto L159
	}
L156:
	;
	v453 = int32(512) << (uint(v450) % 32)
	goto L158
L157:
	;
	v453 = int32(0)
	goto L158
L158:
	;
	v455 = v453
	goto L155
L159:
	;
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 132, 4))) = v456
	goto L152
L160:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 192, 4))) = v475&int32(-134217728) | v417
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 68, 4))) = v175
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v483 = int32(16)
	v486 = int32(-16711936)
	v488 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 76, 4))) = int32(base.Ui32((v197^base.I32_rotr(v197, v483))&v486)>>(uint(v488)%32)) ^ base.I32_rotr(v197, v488)
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 72, 4))) = int32(base.Ui32((v198^base.I32_rotr(v198, v483))&v486)>>(uint(v488)%32)) ^ base.I32_rotr(v198, v488)
	goto L30
L161:
	;
	F_dlfree(m, v119)
	mBase = m.M
	goto L160
L162:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v465 == int32(0) {
		goto L161
	} else {
		goto L163
	}
L163:
	;
	v469 = F_malloc_usable_size(m, v119)
	mBase = m.M
	v472 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v469))
	goto L161
L164:
	;
	goto L39
L165:
	;
	goto L14
L166:
	;
	v549 = v544
	goto L168
L167:
	;
	v549 = v542
	goto L168
L168:
	;
	if int32(base.Ui32(v546&int32(16))>>(uint(int32(4))%32)) != 0 {
		goto L169
	} else {
		goto L170
	}
L169:
	;
	v554 = v549
	goto L171
L170:
	;
	v554 = v542
	goto L171
L171:
	;
	if int32(base.Ui32(v546&int32(65536))>>(uint(int32(16))%32)) != 0 {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v559 = v544
	goto L174
L173:
	;
	v559 = v554
	goto L174
L174:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(v559)
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 32, 4)))
	if v561 == int32(-2) {
		goto L176
	} else {
		goto L177
	}
L175:
	;
	v600 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 64, 8)))
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	if base.Ui32(int32(14)) <= base.Ui32(v605) {
		goto L186
	} else {
		goto L187
	}
L176:
	;
	v565 = v559 | int32(9)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(v565)
	goto L175
L177:
	;
	goto L178
L178:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v568 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 138, 1))))
	if v568 != int32(1) {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	v589 = F_fstat(m, v567, v23+int32(80))
	mBase = m.M
	if v589 == int32(0) {
		goto L183
	} else {
		goto L184
	}
L180:
	;
	v572 = v559 | int32(9)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(v572)
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 192, 4)))
	if v574&int32(65536) != 0 {
		goto L179
	} else {
		goto L181
	}
L181:
	;
	v581 = int32(0)
	if int32(base.Ui32(v574)>>(uint(int32(4))%32))&base.B2i32(v574&int32(224) != v581) == v581 {
		goto L175
	} else {
		goto L182
	}
L182:
	;
	goto L179
L183:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v592
	goto L185
L184:
	;
	goto L185
L185:
	;
	v594 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	v596 = v594 & int32(247)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(v596)
	goto L175
L186:
	;
	v609 = int32(64)
	goto L188
L187:
	;
	v609 = int32(base.Ui32(int32(1048576)) >> (uint(v605) % 32))
	goto L188
L188:
	;
	v613 = base.I64_extend_i32_u(v609*v49 - int32(1))
	if base.Ui64(v600) <= base.Ui64(v613) {
		goto L189
	} else {
		goto L190
	}
L189:
	;
	v617 = int64(-1)
	goto L191
L190:
	;
	v617 = v613 ^ int64(-1)
	goto L191
L191:
	;
	v620 = base.I64_div_u_s(v600&v617, base.I64_extend_i32_u(v49))
	v621 = base.I32_wrap_i64(v620)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v621
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 64, 4))) = v621
	base.AtomicStore64_32(m, v623, int32(88), v620)
	v716 = int32(1)
	goto L12
L192:
	;
	goto L16
L193:
	;
	return int32(0)
L194:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L195:
	;
	v716 = int32(0)
	goto L12
L196:
	;
	F_dlfree(m, v119)
	mBase = m.M
	goto L195
L197:
	;
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v686 == int32(0) {
		goto L196
	} else {
		goto L198
	}
L198:
	;
	v690 = F_malloc_usable_size(m, v119)
	mBase = m.M
	v693 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v690))
	goto L196
}
func F__ZN10fil_node_t26prepare_to_close_or_detachEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	v3 = m.G0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v4 == int32(-1) {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8893122), int32(8704066), int32(498))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v60 = m.ExcPending
			if v60 != 0 {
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
		v13 = base.AtomicLoad32_8u(m, l0, int32(24))
		if v13 == int32(1) {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8691375), int32(8704066), int32(499))
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v60 = m.ExcPending
				if v60 != 0 {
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
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v23 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v21, int32(92), 4)))))
			if v23&int32(805306367) == int32(536870912) {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739456, 0, 4)))
				if v48 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739456, 0, 4))) = v48 - int32(1)
					return
				} else {
					F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822598), int32(8704066), int32(503))
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v60 = m.ExcPending
						if v60 != 0 {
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
				}
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 4)))
				if v29 == int32(-2) {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739456, 0, 4)))
					if v48 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739456, 0, 4))) = v48 - int32(1)
						return
					} else {
						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822598), int32(8704066), int32(503))
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							m.ExcPending = 0
							m.G0 = v3
							F__ZSt9terminatev(m)
							mBase = m.M
							v60 = m.ExcPending
							if v60 != 0 {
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
					}
				} else {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742736, 0, 4)))
					if v33 == int32(2) {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739456, 0, 4)))
						if v48 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739456, 0, 4))) = v48 - int32(1)
							return
						} else {
							F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822598), int32(8704066), int32(503))
							mBase = m.M
							v53 = m.ExcPending
							if v53 != 0 {
								m.ExcPending = 0
								m.G0 = v3
								F__ZSt9terminatev(m)
								mBase = m.M
								v60 = m.ExcPending
								if v60 != 0 {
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
						}
					} else {
						v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744382, 0, 1))))
						if v37&int32(1) == int32(0) {
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739456, 0, 4)))
							if v48 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739456, 0, 4))) = v48 - int32(1)
								return
							} else {
								F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822598), int32(8704066), int32(503))
								mBase = m.M
								v53 = m.ExcPending
								if v53 != 0 {
									m.ExcPending = 0
									m.G0 = v3
									F__ZSt9terminatev(m)
									mBase = m.M
									v60 = m.ExcPending
									if v60 != 0 {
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
							}
						} else {
							F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8671253), int32(8704066), int32(501))
							mBase = m.M
							v46 = m.ExcPending
							if v46 != 0 {
								m.ExcPending = 0
								m.G0 = v3
								F__ZSt9terminatev(m)
								mBase = m.M
								v60 = m.ExcPending
								if v60 != 0 {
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
						}
					}
				}
			}
		}
	}
}
func F__ZN11FVectorNode16load_from_recordEP5TABLE(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v34, v34__h uint64
	_, _ = v34, v34__h
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63, v63__h uint64
	_, _ = v63, v63__h
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 float32
	_ = v170
	var v176 int32
	_ = v176
	var v184, v184__h uint64
	_, _ = v184, v184__h
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194, v194__h uint64
	_, _ = v194, v194__h
	var v195, v195__h uint64
	_, _ = v195, v195__h
	var v200, v200__h uint64
	_, _ = v200, v200__h
	var v201, v201__h uint64
	_, _ = v201, v201__h
	var v206, v206__h uint64
	_, _ = v206, v206__h
	var v207, v207__h uint64
	_, _ = v207, v207__h
	var v212, v212__h uint64
	_, _ = v212, v212__h
	var v213, v213__h uint64
	_, _ = v213, v213__h
	var v218, v218__h uint64
	_, _ = v218, v218__h
	var v220 int32
	_ = v220
	var v230 float32
	_ = v230
	var v237 float32
	_ = v237
	var v245 int32
	_ = v245
	var v249 float32
	_ = v249
	var v256 float32
	_ = v256
	var v257 int32
	_ = v257
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v279, v279__h uint64
	_, _ = v279, v279__h
	var v284, v284__h uint64
	_, _ = v284, v284__h
	var v285, v285__h uint64
	_, _ = v285, v285__h
	var v287, v287__h uint64
	_, _ = v287, v287__h
	var v291 int32
	_ = v291
	var v296 int64
	_ = v296
	var v303 int32
	_ = v303
	var v311 int64
	_ = v311
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v338 int64
	_ = v338
	var v343 int64
	_ = v343
	var v345 int64
	_ = v345
	var v349 int32
	_ = v349
	var v363 int64
	_ = v363
	var v388 float32
	_ = v388
	var v390 float32
	_ = v390
	var v392 float32
	_ = v392
	var v395 int32
	_ = v395
	var v398 float32
	_ = v398
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int64
	_ = v404
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v500 int32
	_ = v500
	var v502 int32
	_ = v502
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v568 int32
	_ = v568
	var v587 int32
	_ = v587
	var v588 int64
	_ = v588
	var v591 int32
	_ = v591
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v604 int32
	_ = v604
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v619 int32
	_ = v619
	var v625 int32
	_ = v625
	var v630 int32
	_ = v630
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v654 int32
	_ = v654
	var v660 int32
	_ = v660
	v3 = int32(0)
	v12, v12__h = 0x0, 0x0
	v19 = m.G0
	v21 = v19 - int32(48)
	m.G0 = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = l0
	v25 = int32(16)
	v26 = v21 + v25
	base.Simd_p_fx328(m, v26)
	goto L1
L1:
	;
	v40 = int32(4)
	F_my_hash_sort_utf16_nopad_bin(m, v21+int32(16), int32(0), v21+v40, v40)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L2
	} else {
		goto L3
	}
L2:
	;
	return int32(0)
L3:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4)))
	v49 = v47 & int32(7)
	v55 = F___pthread_mutex_lock(m, v23+v49*int32(28)+int32(32))
	mBase = m.M
	v56 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 1))) = uint8(v56)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = l0
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v60 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	m.G0 = v21 + int32(48)
	return v660
L5:
	;
	v63, v63__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v21, int32(20), v63, v63__h)
	v66 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 36, 2))) = uint16(v66)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4))) = int32(18519724)
	goto L9
L6:
	;
	v630 = v3
	goto L7
L7:
	;
	goto L118
L8:
	;
	v625 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 1))))
	if v625 != int32(1) {
		v660 = v554
		goto L4
	} else {
		goto L117
	}
L9:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
	v73 = v21 + int32(16)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 132, 4)))
	v78 = m.T0[v77].(func(*base.Module, int32, int32, int32) int32)(m, v71, v73, v73)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L8
L11:
	;
	v587 = int32(m.ExcTag)
	v588 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	v591 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 36, 1))))
	if v591 == int32(1) {
		goto L103
	} else {
		goto L104
	}
L12:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4)))
	if v87 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v95 = v93 & int32(255)
	if v95 != 0 {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 102, 1))))
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))))
	v93 = v88 & v89
	goto L13
L15:
	;
	goto L16
L16:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 12, 4)))
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 506, 1))))
	v93 = v92
	goto L13
L17:
	;
	v96 = int32(2)
	goto L19
L18:
	;
	v96 = int32(0)
	goto L19
L19:
	;
	v97 = v80&int32(253) | v96
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))) = uint8(v97)
	if v95 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v555 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 36, 1))))
	if v555 != int32(1) {
		goto L8
	} else {
		goto L97
	}
L21:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
	v123 = v21 + int32(16)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 132, 4)))
	v128 = m.T0[v127].(func(*base.Module, int32, int32, int32) int32)(m, v121, v123, v123)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L11
	} else {
		goto L28
	}
L22:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 8, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 472, 4)))
	if v99 != v101 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v103 = m.G1
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+int32(368))), 0, 4)))
	goto L26
L24:
	;
	goto L25
L25:
	;
	if v99 == int32(0) {
		goto L21
	} else {
		goto L27
	}
L26:
	;
	v107 = int32(126)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = v107
	v554 = v107
	goto L20
L27:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 476, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4)))
	base.MemoryCopy(m, l0+v112+int32(14), v116, v99)
	goto L21
L28:
	;
	if v128 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v132 = m.G1
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+int32(368))), 0, 4)))
	goto L32
L30:
	;
	goto L31
L31:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 8, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 460, 4)))
	if v139 != v141<<(uint(int32(1))%32)+int32(4) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v136 = int32(126)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = v136
	v554 = v136
	goto L20
L33:
	;
	v147 = m.G1
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+int32(368))), 0, 4)))
	goto L36
L34:
	;
	goto L35
L35:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 472, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 476, 4)))
	v157 = v154 + (l0 + v155)
	v159 = v157 + int32(22)
	if v139 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v151 = int32(126)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4))) = v151
	v554 = v151
	goto L20
L37:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 4, 4)))
	base.MemoryCopy(m, v159, v160, v139)
	goto L39
L38:
	;
	goto L39
L39:
	;
	v163 = v157 + int32(14)
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 460, 4)))
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 488, 1))))
	if v165 == int32(1) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	if v245 != 0 {
		goto L47
	} else {
		goto L48
	}
L41:
	;
	v170 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	v176 = int32(-384)
	v184, v184__h = v12, v12__h
	goto L44
L42:
	;
	goto L43
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 4, 4))) = int32(0)
	v237 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 8, 4)))
	v245 = v164
	v249 = v237
	v256 = float32(0)
	v257 = int32(12)
	goto L40
L44:
	;
	v190 = v176 + (l0 + (v154 + v155))
	v193 = int32(0)
	v194, v194__h = base.Simd_p_v128_load32_zero(m, v190+int32(422), v193)
	v195, v195__h = base.Simd_p_i32x4_extend_low_i16x8_s(v194, v194__h)
	v200, v200__h = base.Simd_p_v128_load32_zero(m, v190+int32(418), v193)
	v201, v201__h = base.Simd_p_i32x4_extend_low_i16x8_s(v200, v200__h)
	v206, v206__h = base.Simd_p_v128_load32_zero(m, v190+int32(414), v193)
	v207, v207__h = base.Simd_p_i32x4_extend_low_i16x8_s(v206, v206__h)
	v212, v212__h = base.Simd_p_v128_load32_zero(m, v190+int32(410), v193)
	v213, v213__h = base.Simd_p_i32x4_extend_low_i16x8_s(v212, v212__h)
	__sv1, __sv1__h = base.Simd_p_i64x2_extmul_low_i32x4_s(v195, v195__h, v195, v195__h)
	__sv3, __sv3__h = base.Simd_p_i64x2_extmul_low_i32x4_s(v201, v201__h, v201, v201__h)
	__sv5, __sv5__h = base.Simd_p_i64x2_extmul_low_i32x4_s(v207, v207__h, v207, v207__h)
	__sv7, __sv7__h = base.Simd_p_i64x2_extmul_low_i32x4_s(v213, v213__h, v213, v213__h)
	__sv6, __sv6__h = base.Simd_p_i64x2_add(__sv7, __sv7__h, v184, v184__h)
	__sv4, __sv4__h = base.Simd_p_i64x2_add(__sv5, __sv5__h, __sv6, __sv6__h)
	__sv2, __sv2__h = base.Simd_p_i64x2_add(__sv3, __sv3__h, __sv4, __sv4__h)
	v218, v218__h = base.Simd_p_i64x2_add(__sv1, __sv1__h, __sv2, __sv2__h)
	v220 = v176 + int32(16)
	if v220 != 0 {
		v176 = v220
		v184, v184__h = v218, v218__h
		goto L44
	} else {
		goto L46
	}
L45:
	;
	__sv8, __sv8__h = base.Simd_p_fx62(m, v218, v218__h)
	v230 = base.F32_mul(base.F32_mul(base.F32_mul(v170, v170), base.F32_convert_i64_u(base.Simd_p_i64x2_extract_lane(__sv8, __sv8__h, int32(0)))), float32(0.5))
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 4, 4))) = v230
	v245 = v164 - int32(192)
	v249 = v170
	v256 = v230
	v257 = int32(396)
	goto L40
L46:
	;
	goto L45
L47:
	;
	if v245 == int32(1) {
		goto L52
	} else {
		goto L53
	}
L48:
	;
	v388 = float32(0)
	goto L49
L49:
	;
	v390 = float32(0.5)
	v392 = base.F32_add(v256, base.F32_mul(base.F32_mul(base.F32_mul(v249, v249), v388), v390))
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4))) = v392
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 484, 4)))
	if v395 == int32(1) {
		goto L62
	} else {
		goto L63
	}
L50:
	;
	v388 = base.F32_convert_i64_u(v363)
	goto L49
L51:
	;
	v327 = v257 + v154 + v155 + v303<<(uint(int32(1))%32) + l0 + int32(14)
	v329 = v245 - v303
	v338 = v311
	goto L59
L52:
	;
	v303 = int32(0)
	v311 = int64(0)
	goto L51
L53:
	;
	goto L54
L54:
	;
	v264 = v245 & int32(-2)
	v267 = v257 + v163
	v269 = v264
	v279, v279__h = v12, v12__h
	goto L55
L55:
	;
	v284, v284__h = base.Simd_p_v128_load32_zero(m, v267, int32(0))
	v285, v285__h = base.Simd_p_i32x4_extend_low_i16x8_s(v284, v284__h)
	__sv9, __sv9__h = base.Simd_p_i64x2_extmul_low_i32x4_s(v285, v285__h, v285, v285__h)
	v287, v287__h = base.Simd_p_i64x2_add(__sv9, __sv9__h, v279, v279__h)
	v291 = v269 - int32(2)
	if v291 != 0 {
		v267 = v267 + int32(4)
		v269 = v291
		v279, v279__h = v287, v287__h
		goto L55
	} else {
		goto L57
	}
L56:
	;
	__sv11, __sv11__h = base.Simd_p_i8x16_shuffle(v287, v287__h, v285, v285__h, 0xf0e0d0c0b0a0908, 0x706050403020100)
	__sv10, __sv10__h = base.Simd_p_i64x2_add(v287, v287__h, __sv11, __sv11__h)
	v296 = base.Simd_p_i64x2_extract_lane(__sv10, __sv10__h, int32(0))
	if v264 == v245 {
		v363 = v296
		goto L50
	} else {
		goto L58
	}
L57:
	;
	goto L56
L58:
	;
	v303 = v264
	v311 = v296
	goto L51
L59:
	;
	v343 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 2))))
	v345 = v338 + v343*v343
	v349 = v329 - int32(1)
	if v349 != 0 {
		v327 = v327 + int32(2)
		v329 = v349
		v338 = v345
		goto L59
	} else {
		goto L61
	}
L60:
	;
	v363 = v345
	goto L50
L61:
	;
	goto L60
L62:
	;
	v398 = v390
	goto L64
L63:
	;
	v398 = v392
	goto L64
L64:
	;
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4))) = v398
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 0, 4)))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 116, 4)))
	v404 = m.T0[v403].(func(*base.Module, int32) int64)(m, v401)
	mBase = m.M
	v405 = m.ExcPending
	if v405 != 0 {
		goto L11
	} else {
		goto L65
	}
L65:
	;
	if int64(101) <= v404 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v408 = m.G1
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408+int32(368))), 0, 4)))
	goto L69
L67:
	;
	goto L68
L68:
	;
	F__ZN11FVectorNode18alloc_neighborhoodEh(m, l0, base.I32_wrap_i64(v404)&int32(255))
	mBase = m.M
	v419 = m.ExcPending
	if v419 != 0 {
		goto L11
	} else {
		goto L70
	}
L69:
	;
	v412 = int32(126)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 0, 4))) = v412
	v554 = v412
	goto L20
L70:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 12, 4)))
	v423 = v21 + int32(16)
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 4)))
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 132, 4)))
	v428 = m.T0[v427].(func(*base.Module, int32, int32, int32) int32)(m, v421, v423, v423)
	mBase = m.M
	v429 = m.ExcPending
	if v429 != 0 {
		goto L11
	} else {
		goto L71
	}
L71:
	;
	if v428 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v432 = m.G1
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432+int32(368))), 0, 4)))
	goto L75
L73:
	;
	goto L74
L74:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 4, 4)))
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 8, 4)))
	v441 = v439 + v440
	v447 = v439
	v449 = int32(0)
	goto L76
L75:
	;
	v436 = int32(126)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 4))) = v436
	v554 = v436
	goto L20
L76:
	;
	v461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if base.Ui32(v449) <= base.Ui32(v461) {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v163
	v554 = int32(0)
	goto L20
L78:
	;
	if base.Ui32(v441) <= base.Ui32(v447) {
		goto L81
	} else {
		goto L82
	}
L79:
	;
	goto L80
L80:
	;
	goto L77
L81:
	;
	v464 = m.G1
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464+int32(368))), 0, 4)))
	goto L84
L82:
	;
	goto L83
L83:
	;
	v471 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 1))))
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 480, 4)))
	if base.Ui32(v471) <= base.Ui32(v473<<(uint(base.B2i32(v449 == int32(0)))%32)) {
		goto L86
	} else {
		goto L87
	}
L84:
	;
	v468 = int32(126)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 0, 4))) = v468
	v554 = v468
	goto L20
L85:
	;
	v493 = v449 << (uint(int32(3)) % 32)
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493+v494)), 4, 4))) = v471
	v500 = int32(0)
	v502 = v479
	goto L91
L86:
	;
	v479 = v447 + int32(1)
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 476, 4)))
	if base.Ui32(v479+v480*v471) <= base.Ui32(v441) {
		goto L85
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v485 = m.G1
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485+int32(368))), 0, 4)))
	goto L90
L89:
	;
	goto L88
L90:
	;
	v489 = int32(126)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 4))) = v489
	v554 = v489
	goto L20
L91:
	;
	if base.Ui32(v500) < base.Ui32(v471) {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	v447 = v502
	v449 = v449 + int32(1)
	goto L76
L93:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v518 = F__ZN11MHNSW_Share8get_nodeEPKv(m, v517, v502)
	mBase = m.M
	v519 = m.ExcPending
	if v519 != 0 {
		goto L11
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	goto L92
L96:
	;
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520+v493)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522+v500<<(uint(int32(2))%32))), 0, 4))) = v518
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 476, 4)))
	v500 = v500 + int32(1)
	v502 = v502 + v530
	goto L91
L97:
	;
	v558 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 36, 1))) = uint8(v558)
	goto L98
L98:
	;
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4)))
	F_my_free(m, v560)
	mBase = m.M
	v562 = m.ExcPending
	if v562 != 0 {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	goto L10
L100:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v568 = m.ExcPending
	if v568 != 0 {
		goto L11
	} else {
		goto L102
	}
L101:
	;
	goto L99
L102:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L103:
	;
	v594 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 36, 1))) = uint8(v594)
	goto L106
L104:
	;
	goto L105
L105:
	;
	v606 = v21 + int32(4)
	v607 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 8, 1))))
	if v607 == int32(1) {
		goto L111
	} else {
		goto L112
	}
L106:
	;
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4)))
	F_my_free(m, v596)
	mBase = m.M
	v598 = m.ExcPending
	if v598 != 0 {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	goto L105
L108:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v604 = m.ExcPending
	if v604 != 0 {
		goto L2
	} else {
		goto L110
	}
L109:
	;
	goto L107
L110:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L111:
	;
	goto L114
L112:
	;
	goto L113
L113:
	;
	{
		m.ExcTag = uint32(v587)
		m.ExcVals[0] = uint64(v588)
		m.ExcPending = 1
	}
	goto L2
L114:
	;
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 0, 4)))
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v611)), 0, 4)))
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 4, 4)))
	v619 = F___pthread_mutex_unlock(m, v612+v613*int32(28)+int32(32))
	mBase = m.M
	goto L115
L115:
	;
	goto L113
L117:
	;
	v630 = v554
	goto L7
L118:
	;
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 0, 4)))
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	v654 = F___pthread_mutex_unlock(m, v647+v648*int32(28)+int32(32))
	mBase = m.M
	goto L119
L119:
	;
	v660 = v630
	goto L4
}
func F__ZN11FVectorNode7get_keyEPKvPmc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 476, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v5
	return l0 + int32(14)
}
func F__ZN11Foreign_key8validateER4ListI12Create_fieldE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int64
	_ = v39
	var v41 int64
	_ = v41
	var v44 int64
	_ = v44
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	v3 = int32(0)
	v9 = m.G0
	v11 = v9 + int32(-64)
	m.G0 = v11
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 71, 1))))
	if v13 != 0 {
		v109 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 - int32(-64)
	return v109
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	if v15 == int32(0) {
		v109 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v22 = v15
	v24 = v14
	goto L4
L4:
	;
	v29 = l1
	goto L7
L5:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v99
	F_my_error(m, int32(1072), int32(0), v11)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L10
	} else {
		goto L25
	}
L6:
	;
	goto L5
L7:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	if v35 == int32(0) {
		goto L6
	} else {
		goto L9
	}
L8:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v57 != int32(6) {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 40, 8)))
	v41 = int64(32)
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v39), base.I32_wrap_i64(int64(base.Ui64(v39)>>(uint(v41)%64))), base.I32_wrap_i64(v44), base.I32_wrap_i64(int64(base.Ui64(v44)>>(uint(v41)%64))), int32(0))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	if v53 != 0 {
		v29 = v34
		goto L7
	} else {
		goto L12
	}
L12:
	;
	goto L8
L13:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4)))
	if v98 != 0 {
		v22 = v98
		v24 = v97
		goto L4
	} else {
		goto L24
	}
L14:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 96, 4)))
	if v60 == int32(0) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v63 == int32(4) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(8759526)
	F_my_error(m, int32(1905), int32(0), v9+int32(-48))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L10
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	switch v75 - int32(3) {
	case 0:
		goto L20
	case 1:
		goto L21
	default:
		goto L13
	}
L19:
	;
	v109 = int32(1)
	goto L1
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4))) = int32(8783822)
	F_my_error(m, int32(1905), int32(0), v9+int32(-16))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L10
	} else {
		goto L23
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = int32(8759546)
	F_my_error(m, int32(1905), int32(0), v9+int32(-32))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L10
	} else {
		goto L22
	}
L22:
	;
	v109 = int32(1)
	goto L1
L23:
	;
	v109 = int32(1)
	goto L1
L24:
	;
	v109 = int32(0)
	goto L1
L25:
	;
	v109 = int32(1)
	goto L1
}
func F__ZN11Gis_polygon13init_from_wkbEPKcjN8Geometry12wkbByteOrderEP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v90 float64
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v98 float64
	_ = v98
	var v102 float64
	_ = v102
	var v105 float64
	_ = v105
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	if base.Ui32(l2) < base.Ui32(int32(4)) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	if l3 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v29 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v29 = v16
	goto L4
L6:
	;
	goto L7
L7:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v23 = int32(8)
	v29 = int32(base.Ui32((v17^base.I32_rotr(v17, int32(16)))&int32(-16711936))>>(uint(v23)%32)) ^ base.I32_rotr(v17, v23)
	goto L4
L8:
	;
	return int32(0)
L9:
	;
	goto L10
L10:
	;
	v34 = int32(4)
	v38 = F__ZN13Binary_string7reserveEmm(m, l4+v34, v34, int32(512))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	if v38 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(0)
L14:
	;
	goto L15
L15:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v45)), 0, 4))) = v29
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v49 = int32(4)
	v50 = v48 + v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v50
	v56 = v50
	v58 = l1 + v49
	v62 = v29
	v63 = l2 - v49
	goto L17
L16:
	;
	return v117
L17:
	;
	v67 = F__ZN15Gis_line_string13init_from_wkbEPKcjN8Geometry12wkbByteOrderEP6String(m, l4, v58, v63, l3, l4)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L11
	} else {
		goto L19
	}
L18:
	;
	v117 = v111 - l1
	goto L16
L19:
	;
	if v67 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	return int32(0)
L21:
	;
	goto L22
L22:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	if base.Ui32(v73) < base.Ui32(v56+int32(4)) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	return int32(0)
L24:
	;
	goto L25
L25:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v80 = v79 + v56
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	switch v81 {
	case 0:
		v117 = v81
		goto L16
	case 1:
		goto L26
	default:
		goto L27
	}
L26:
	;
	v111 = v58 + v67
	v113 = v62 - int32(1)
	if v113 != 0 {
		v56 = v73
		v58 = v111
		v62 = v113
		v63 = v63 - v67
		goto L17
	} else {
		goto L35
	}
L27:
	;
	v83 = int32(4)
	if base.Ui32(int32(base.Ui32(v73-v56-v83)>>(uint(v83)%32))) < base.Ui32(v81) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	return int32(0)
L29:
	;
	goto L30
L30:
	;
	v90 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 8)))
	v91 = int32(4)
	v95 = v80 + v91 + v81<<(uint(v91)%32)
	v98 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95-int32(16))), 0, 8)))
	if base.F64_ne(v90, v98) != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	return int32(0)
L32:
	;
	goto L33
L33:
	;
	v102 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 8)))
	v105 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95-int32(8))), 0, 8)))
	if base.F64_eq(v102, v105) != 0 {
		goto L26
	} else {
		goto L34
	}
L34:
	;
	return int32(0)
L35:
	;
	goto L18
}
func F__ZN11MyCTX_nopad6finishEPhPj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v42 int32
	_ = v42
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v75 int32
	_ = v75
	v4 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v13 == v4 {
		v65 = v4
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v65
		v75 = v4
		m.G0 = v11 + int32(32)
		return v75
	} else {
		v16 = int32(0)
		v20 = int32(16)
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v29 = F_my_aes_crypt(m, v16, int32(3), l0+int32(20), v20, v11+v20, v11+int32(12), v25, v26, v16, v16)
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return int32(0)
		} else {
			if v29 != 0 {
				v75 = v29
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				if v33 == int32(0) {
					v65 = v4
				} else {
					v42 = int32(0)
					for {
						v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(16)+v42)), 0, 1))))
						v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+(l0+int32(36)))), 0, 1))))
						v54 = v51 ^ v53
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v42)), 0, 1))) = uint8(v54)
						v57 = v42 + int32(1)
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						if base.Ui32(v57) < base.Ui32(v58) {
							v42 = v57
							continue
						} else {
							break
						}
						break
					}
					v65 = v58
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v65
				v75 = v4
			}
			m.G0 = v11 + int32(32)
			return v75
		}
	}
}
func F__ZN11Sys_var_bit13global_updateEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v16 int64
	_ = v16
	var v20 int64
	_ = v20
	var v24 int64
	_ = v24
	v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 1))))
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
	if v9 != base.B2i32(v10 != int64(0)) {
		v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(27400680))), 0, 8)))
		v24 = v16 | v5
	} else {
		v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(27400680))), 0, 8)))
		v24 = v20 & (v5 ^ int64(-1))
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(27400680))), 0, 8))) = v24
	return int32(0)
}
func F__ZN11TABLE_SHARE14usable_indexesEP3THD(m *base.Module, l0 int32) int64 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h uint64
	_, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h
	mBase := m.M
	_ = mBase
	var v10 int64
	_ = v10
	var v11 int64
	_ = v11
	var v14 int64
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int64
	_ = v18
	var v19 int64
	_ = v19
	var v20 int64
	_ = v20
	var v30 int64
	_ = v30
	var v33 int64
	_ = v33
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v36, v36__h uint64
	_, _ = v36, v36__h
	var v41 int64
	_ = v41
	var v47 int32
	_ = v47
	var v52, v52__h uint64
	_, _ = v52, v52__h
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v56 int64
	_ = v56
	var v63 int64
	_ = v63
	var v66 int64
	_ = v66
	var v67 int64
	_ = v67
	var v75 int64
	_ = v75
	var v76 int64
	_ = v76
	var v83 int64
	_ = v83
	var v85 int64
	_ = v85
	var v87 int64
	_ = v87
	var v90 int64
	_ = v90
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 8)))
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8)))
	v14 = v10 & (v11 ^ int64(-1))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4)))
	if base.Ui32(v16) <= base.Ui32(v15) {
		v90 = v14
	} else {
		v18 = base.I64_extend_i32_u(v16)
		v19 = base.I64_extend_i32_u(v15)
		v20 = v18 - v19
		if base.Ui64(int64(2)) <= base.Ui64(v20) {
			v30 = v20 & int64(-2)
			v33 = v30
			__sv1, __sv1__h = base.Simd_p_i64x2_splat(v19)
			v35, v35__h = base.Simd_p_i64x2_add(__sv1, __sv1__h, 0x0, 0x1)
			v36, v36__h = base.Simd_p_i64x2_replace_lane(0x0, 0x0, int32(0), v14)
			for {
				v41 = int64(1)
				v47 = int32(1)
				__sv3, __sv3__h = base.Simd_p_i64x2_splat(v41 << (uint(base.Simd_p_i64x2_extract_lane(v35, v35__h, int32(0))) % 64))
				__sv2, __sv2__h = base.Simd_p_i64x2_replace_lane(__sv3, __sv3__h, v47, v41<<(uint(base.Simd_p_i64x2_extract_lane(v35, v35__h, v47))%64))
				v52, v52__h = base.Simd_p_v128_or(__sv2, __sv2__h, v36, v36__h)
				v54, v54__h = base.Simd_p_i64x2_add(v35, v35__h, 0x2, 0x2)
				v56 = v33 - int64(2)
				if v56 != int64(0) {
					v33 = v56
					v35, v35__h = v54, v54__h
					v36, v36__h = v52, v52__h
					continue
				} else {
					break
				}
				break
			}
			__sv4, __sv4__h = base.Simd_p_fx295(m, v52, v52__h, v54, v54__h)
			v63 = base.Simd_p_i64x2_extract_lane(__sv4, __sv4__h, int32(0))
			if v20 == v30 {
				v90 = v63
			} else {
				v66 = v63
				v67 = v30 + v19
				v75 = v66
				v76 = v67
				for {
					v83 = int64(1)
					v85 = v83<<(uint(v76)%64) | v75
					v87 = v76 + v83
					if v18 != v87 {
						v75 = v85
						v76 = v87
						continue
					} else {
						break
					}
					break
				}
				v90 = v85
			}
		} else {
			v66 = v14
			v67 = v19
			v75 = v66
			v76 = v67
			for {
				v83 = int64(1)
				v85 = v83<<(uint(v76)%64) | v75
				v87 = v76 + v83
				if v18 != v87 {
					v75 = v85
					v76 = v87
					continue
				} else {
					break
				}
				break
			}
			v90 = v85
		}
	}
	return v90
}
func F__ZN11TC_LOG_MMAP4openEPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v73 int64
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int64
	_ = v81
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int64
	_ = v98
	var v99 int32
	_ = v99
	var v104 int64
	_ = v104
	var v105 int64
	_ = v105
	var v109 int64
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v162 int32
	_ = v162
	var v164 int64
	_ = v164
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v188 int64
	_ = v188
	var v192 int64
	_ = v192
	var v196 int64
	_ = v196
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v218 int64
	_ = v218
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v238 int64
	_ = v238
	var v242 int64
	_ = v242
	var v246 int64
	_ = v246
	var v250 int64
	_ = v250
	var v254 int64
	_ = v254
	var v258 int64
	_ = v258
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v275 int32
	_ = v275
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v374 int32
	_ = v374
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v393 int64
	_ = v393
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v414 int32
	_ = v414
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v449 int32
	_ = v449
	var v463 int32
	_ = v463
	var v468 int32
	_ = v468
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v516 int64
	_ = v516
	var v519 int32
	_ = v519
	var v524 int64
	_ = v524
	var v528 int64
	_ = v528
	var v532 int64
	_ = v532
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v550 int64
	_ = v550
	var v553 int32
	_ = v553
	var v558 int64
	_ = v558
	var v562 int64
	_ = v562
	var v566 int64
	_ = v566
	var v579 int32
	_ = v579
	var v581 int32
	_ = v581
	var v583 int32
	_ = v583
	var v584 int64
	_ = v584
	var v587 int32
	_ = v587
	var v592 int64
	_ = v592
	var v596 int64
	_ = v596
	var v600 int64
	_ = v600
	var v613 int32
	_ = v613
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v618 int64
	_ = v618
	var v621 int32
	_ = v621
	var v626 int64
	_ = v626
	var v630 int64
	_ = v630
	var v634 int64
	_ = v634
	var v649 int32
	_ = v649
	var v651 int32
	_ = v651
	var v653 int32
	_ = v653
	var v654 int64
	_ = v654
	var v657 int32
	_ = v657
	var v661 int32
	_ = v661
	var v665 int32
	_ = v665
	var v669 int32
	_ = v669
	var v674 int64
	_ = v674
	var v678 int64
	_ = v678
	var v682 int64
	_ = v682
	var v686 int64
	_ = v686
	var v690 int64
	_ = v690
	var v694 int64
	_ = v694
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v711 int32
	_ = v711
	var v712 int64
	_ = v712
	var v715 int32
	_ = v715
	var v719 int32
	_ = v719
	var v723 int32
	_ = v723
	var v727 int32
	_ = v727
	var v732 int64
	_ = v732
	var v736 int64
	_ = v736
	var v740 int64
	_ = v740
	var v744 int64
	_ = v744
	var v748 int64
	_ = v748
	var v752 int64
	_ = v752
	var v765 int32
	_ = v765
	var v767 int32
	_ = v767
	var v769 int32
	_ = v769
	var v770 int64
	_ = v770
	var v773 int32
	_ = v773
	var v777 int32
	_ = v777
	var v781 int32
	_ = v781
	var v785 int32
	_ = v785
	var v790 int64
	_ = v790
	var v794 int64
	_ = v794
	var v798 int64
	_ = v798
	var v802 int64
	_ = v802
	var v806 int64
	_ = v806
	var v810 int64
	_ = v810
	var v813 int32
	_ = v813
	var v821 int32
	_ = v821
	var v823 int32
	_ = v823
	var v826 int32
	_ = v826
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v846 int32
	_ = v846
	var v849 int32
	_ = v849
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v17 = F_sysconf(m, int32(30))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468976, 0, 4))) = v17
	v19 = int32(4)
	v20 = l0 + v19
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126852, 0, 4)))
	v25 = F_fn_format(m, v20, l1, v22, int32(8951523), v19)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v31 = F_my_open(m, v20, int32(1409286144), int32(0))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = v31
	if v31 < int32(0) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	m.G0 = v13 + int32(16)
	return v849
L5:
	;
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v843)), 12, 4)))
	m.T0[v844].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v846 = m.ExcPending
	if v846 != 0 {
		goto L1
	} else {
		goto L114
	}
L6:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
	v114 = F___wrap_mmap(m, base.I32_wrap_i64(v109), int32(3), int32(1), v113)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L1
	} else {
		goto L34
	}
L7:
	;
	v36 = m.G1
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(368))), 0, 4)))
	goto L10
L8:
	;
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 532, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = l1
	F__Z21sql_print_informationPKcz(m, int32(8510163), v13)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L1
	} else {
		goto L26
	}
L10:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	if v40 != int32(44) {
		goto L5
	} else {
		goto L11
	}
L11:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395804, 0, 4)))
	if v44 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	F__Z21sql_print_informationPKcz(m, int32(8656235), int32(0))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L1
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v65 = F_my_create(m, v20, int32(0), int32(1409286144), int32(16))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L1
	} else {
		goto L22
	}
L15:
	;
	v49 = int32(0)
	v51 = F__Z10ha_recoverP7st_hashP11st_mem_root(m, v49, v49)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L1
	} else {
		goto L16
	}
L16:
	;
	if v51 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	F__Z15sql_print_errorPKcz(m, int32(8683000), int32(0))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L1
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	F__Z21sql_print_informationPKcz(m, int32(8528359), int32(0))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L1
	} else {
		goto L21
	}
L20:
	;
	goto L19
L21:
	;
	v849 = int32(1)
	goto L4
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = v65
	if v65 < int32(0) {
		goto L5
	} else {
		goto L23
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 532, 4))) = int32(1)
	v73 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27468968, 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 8))) = v73
	v77 = F_my_chsize(m, v65, v73, int32(0), int32(16))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L1
	} else {
		goto L24
	}
L24:
	;
	if int32(0) < v77 {
		goto L5
	} else {
		goto L25
	}
L25:
	;
	v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 8)))
	v109 = v81
	goto L6
L26:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395804, 0, 4)))
	if v89 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	F__Z15sql_print_errorPKcz(m, int32(8677271), int32(0))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L1
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
	v98 = F_my_seek(m, v94, int64(0), int32(2), int32(24))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L1
	} else {
		goto L31
	}
L30:
	;
	goto L5
L31:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 8))) = v98
	if v98 == int64(-1) {
		goto L5
	} else {
		goto L32
	}
L32:
	;
	v104 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27468976, 0, 4))))
	v105 = base.I64_rem_u_s(v98, v104)
	if v105 != int64(0) {
		goto L5
	} else {
		goto L33
	}
L33:
	;
	v109 = v98
	goto L6
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 4))) = v114
	if v114 == int32(-1) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v119 = m.G1
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	v121 = m.G1
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+int32(368))), 0, 4)))
	goto L38
L36:
	;
	goto L37
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 532, 4))) = int32(2)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468976, 0, 4)))
	v131 = base.I32_div_u_s(v128, v130)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 528, 4))) = v131
	if base.Ui32(v131) < base.Ui32(int32(3)) {
		goto L5
	} else {
		goto L39
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4))) = v120
	goto L5
L39:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412568, 0, 4)))
	v140 = F_my_malloc(m, v131*int32(112), int32(48))
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L1
	} else {
		goto L40
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 540, 4))) = v140
	if v140 == int32(0) {
		goto L5
	} else {
		goto L41
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 532, 4))) = int32(3)
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 528, 4)))
	if v147 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v305 = int32(3)
	v306 = int32(base.Ui32(v295-int32(5)) >> (uint(v305) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 20, 4))) = v306
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 540, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 16, 4))) = v306
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 540, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 8, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 4, 4))) = v311 - v312<<(uint(v305)%32)
	v317 = int32(0)
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 540, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 528, 4)))
	v320 = int32(112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318+v319*v320-v320)), 0, 4))) = v317
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 532, 4))) = int32(4)
	if v317 <= v31 {
		goto L54
	} else {
		goto L55
	}
L43:
	;
	v149 = v140
	v155 = int32(0)
	goto L46
L44:
	;
	goto L45
L45:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468976, 0, 4)))
	v294 = v140
	v295 = v292
	goto L42
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(56))), 0, 4))) = int32(0)
	v162 = int32(24)
	v164 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v162)), 0, 8))) = v164
	v167 = v149 + int32(112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4))) = v167
	v169 = int32(32)
	v175 = m.G0
	v177 = v175 - v169
	v179 = v177 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 8))) = v164
	v183 = v177 + v162
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 8))) = v164
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 8, 8))) = v164
	v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v169)), 0, 8))) = v188
	v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(40))), 0, 8))) = v192
	v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(48))), 0, 8))) = v196
	goto L50
L47:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 540, 4)))
	v294 = v290
	v295 = v265
	goto L42
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(108))), 0, 4))) = int32(0)
	v213 = m.G0
	v215 = v213 - int32(48)
	v217 = v215 + int32(8)
	v218 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 8))) = v218
	v221 = v215 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 8))) = v218
	v225 = v215 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 8))) = v218
	v229 = v215 + int32(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 8))) = v218
	v233 = v215 + int32(40)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 8))) = v218
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 8))) = v218
	v238 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(60))), 0, 8))) = v238
	v242 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(68))), 0, 8))) = v242
	v246 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(76))), 0, 8))) = v246
	v250 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(84))), 0, 8))) = v250
	v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(92))), 0, 8))) = v254
	v258 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(100))), 0, 8))) = v258
	goto L52
L50:
	;
	goto L51
L51:
	;
	goto L48
L52:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468976, 0, 4)))
	v267 = int32(base.Ui32(v265) >> (uint(int32(3)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(20))), 0, 4))) = v267
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(16))), 0, 4))) = v267
	v275 = v261 + v265*v155
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(12))), 0, 4))) = v275
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(4))), 0, 4))) = v275
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(8))), 0, 4))) = v275 + v265&int32(-8)
	v287 = v155 + int32(1)
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 528, 4)))
	if base.Ui32(v287) < base.Ui32(v288) {
		v149 = v167
		v155 = v287
		goto L46
	} else {
		goto L53
	}
L53:
	;
	goto L47
L54:
	;
	v331 = m.G0
	v333 = v331 + int32(-64)
	m.G0 = v333
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 4)))
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4)))
	if v336 != int32(1946493950) {
		goto L59
	} else {
		goto L60
	}
L55:
	;
	goto L56
L56:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 4))) = int32(1946493950)
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 4)))
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458372, 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 4, 1))) = uint8(v493)
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 4)))
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468976, 0, 4)))
	v499 = F_my_msync(m, v495, v496, v498)
	mBase = m.M
	v500 = m.ExcPending
	if v500 != 0 {
		goto L1
	} else {
		goto L94
	}
L57:
	;
	m.G0 = v333 - int32(-64)
	if v468 != 0 {
		goto L5
	} else {
		goto L93
	}
L58:
	;
	F__Z15sql_print_errorPKcz(m, int32(8407147), int32(0))
	mBase = m.M
	v463 = m.ExcPending
	if v463 != 0 {
		goto L1
	} else {
		goto L92
	}
L59:
	;
	F__Z15sql_print_errorPKcz(m, int32(8598690), int32(0))
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L1
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 528, 4)))
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 540, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458372, 0, 4)))
	v347 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 4, 1))))
	if base.Ui32(v346) < base.Ui32(v347) {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	goto L58
L63:
	;
	F__Z15sql_print_errorPKcz(m, int32(8913868), int32(0))
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L1
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	v353 = int32(0)
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468976, 0, 4)))
	v359 = base.I32_div_u_s(v357, int32(3))
	v365 = F_my_hash_init2(m, v353, v333, v353, int32(18519724), v359, v353, int32(8), v353, v353, v353)
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L1
	} else {
		goto L67
	}
L66:
	;
	goto L65
L67:
	;
	if v365 != 0 {
		goto L58
	} else {
		goto L68
	}
L68:
	;
	if v343 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	F_my_hash_free(m, v333)
	mBase = m.M
	v449 = m.ExcPending
	if v449 != 0 {
		goto L1
	} else {
		goto L91
	}
L70:
	;
	v374 = v344
	goto L73
L71:
	;
	goto L72
L72:
	;
	v426 = int32(0)
	v428 = F__Z10ha_recoverP7st_hashP11st_mem_root(m, v333, v426)
	mBase = m.M
	v429 = m.ExcPending
	if v429 != 0 {
		goto L1
	} else {
		goto L87
	}
L73:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 4, 4)))
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 8, 4)))
	if base.Ui32(v380) < base.Ui32(v381) {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	goto L72
L75:
	;
	v385 = v381
	v386 = v380
	goto L78
L76:
	;
	goto L77
L77:
	;
	v414 = v374 + int32(112)
	if base.Ui32(v414) < base.Ui32(v344+v343*int32(112)) {
		v374 = v414
		goto L73
	} else {
		goto L86
	}
L78:
	;
	v393 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 8)))
	if v393 != int64(0) {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	goto L77
L80:
	;
	v396 = F_my_hash_insert(m, v333, v386)
	mBase = m.M
	v397 = m.ExcPending
	if v397 != 0 {
		goto L1
	} else {
		goto L83
	}
L81:
	;
	v399 = v385
	goto L82
L82:
	;
	v401 = v386 + int32(8)
	if base.Ui32(v401) < base.Ui32(v399) {
		v385 = v399
		v386 = v401
		goto L78
	} else {
		goto L85
	}
L83:
	;
	if v396 != 0 {
		goto L69
	} else {
		goto L84
	}
L84:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 8, 4)))
	v399 = v398
	goto L82
L85:
	;
	goto L79
L86:
	;
	goto L74
L87:
	;
	if v428 != 0 {
		goto L69
	} else {
		goto L88
	}
L88:
	;
	F_my_hash_free(m, v333)
	mBase = m.M
	v431 = m.ExcPending
	if v431 != 0 {
		goto L1
	} else {
		goto L89
	}
L89:
	;
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 4)))
	if v432 == int32(0) {
		v468 = v426
		goto L57
	} else {
		goto L90
	}
L90:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 4)))
	base.MemoryFill(m, v435, int32(0), v432)
	v468 = v426
	goto L57
L91:
	;
	goto L58
L92:
	;
	v468 = int32(1)
	goto L57
L93:
	;
	goto L56
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 532, 4))) = int32(5)
	v511 = m.G0
	v513 = v511 - int32(32)
	v515 = v513 + int32(16)
	v516 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 0, 8))) = v516
	v519 = v513 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 8))) = v516
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 8, 8))) = v516
	v524 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(616))), 0, 8))) = v524
	v528 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(624))), 0, 8))) = v528
	v532 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(632))), 0, 8))) = v532
	goto L97
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 584, 4))) = int32(0)
	v545 = m.G0
	v547 = v545 - int32(32)
	v549 = v547 + int32(16)
	v550 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 8))) = v550
	v553 = v547 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 0, 8))) = v550
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 8, 8))) = v550
	v558 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(560))), 0, 8))) = v558
	v562 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(568))), 0, 8))) = v562
	v566 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(576))), 0, 8))) = v566
	goto L101
L97:
	;
	goto L98
L98:
	;
	goto L95
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 612, 4))) = int32(0)
	v579 = m.G0
	v581 = v579 - int32(32)
	v583 = v581 + int32(16)
	v584 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 8))) = v584
	v587 = v581 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 0, 8))) = v584
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 8, 8))) = v584
	v592 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(588))), 0, 8))) = v592
	v596 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(596))), 0, 8))) = v596
	v600 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(604))), 0, 8))) = v600
	goto L105
L101:
	;
	goto L102
L102:
	;
	goto L99
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 668, 4))) = int32(0)
	v613 = m.G0
	v615 = v613 - int32(32)
	v617 = v615 + int32(16)
	v618 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 0, 8))) = v618
	v621 = v615 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 0, 8))) = v618
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v615)), 8, 8))) = v618
	v626 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v615)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(644))), 0, 8))) = v626
	v630 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(652))), 0, 8))) = v630
	v634 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(660))), 0, 8))) = v634
	goto L109
L105:
	;
	goto L106
L106:
	;
	goto L103
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4))) = int32(0)
	v649 = m.G0
	v651 = v649 - int32(48)
	v653 = v651 + int32(8)
	v654 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 0, 8))) = v654
	v657 = v651 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 0, 8))) = v654
	v661 = v651 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 0, 8))) = v654
	v665 = v651 + int32(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 0, 8))) = v654
	v669 = v651 + int32(40)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 0, 8))) = v654
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 0, 8))) = v654
	v674 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(724))), 0, 8))) = v674
	v678 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(732))), 0, 8))) = v678
	v682 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(740))), 0, 8))) = v682
	v686 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(748))), 0, 8))) = v686
	v690 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(756))), 0, 8))) = v690
	v694 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(764))), 0, 8))) = v694
	goto L111
L109:
	;
	goto L110
L110:
	;
	goto L107
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 720, 4))) = int32(0)
	v707 = m.G0
	v709 = v707 - int32(48)
	v711 = v709 + int32(8)
	v712 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 8))) = v712
	v715 = v709 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 0, 8))) = v712
	v719 = v709 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 8))) = v712
	v723 = v709 + int32(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 0, 8))) = v712
	v727 = v709 + int32(40)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v727)), 0, 8))) = v712
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 0, 8))) = v712
	v732 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(672))), 0, 8))) = v732
	v736 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(680))), 0, 8))) = v736
	v740 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(688))), 0, 8))) = v740
	v744 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(696))), 0, 8))) = v744
	v748 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(704))), 0, 8))) = v748
	v752 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v727)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(712))), 0, 8))) = v752
	goto L112
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 4))) = int32(0)
	v765 = m.G0
	v767 = v765 - int32(48)
	v769 = v767 + int32(8)
	v770 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 0, 8))) = v770
	v773 = v767 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 0, 8))) = v770
	v777 = v767 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 0, 8))) = v770
	v781 = v767 + int32(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781)), 0, 8))) = v770
	v785 = v767 + int32(40)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 0, 8))) = v770
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 0, 8))) = v770
	v790 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(780))), 0, 8))) = v790
	v794 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(788))), 0, 8))) = v794
	v798 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(796))), 0, 8))) = v798
	v802 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(804))), 0, 8))) = v802
	v806 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(812))), 0, 8))) = v806
	v810 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(820))), 0, 8))) = v810
	goto L113
L113:
	;
	v813 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v813
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 532, 4))) = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v813)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = v813
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 540, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4))) = v821
	v823 = int32(112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = v821 + v823
	v826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 528, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4))) = v821 + v826*v823 - v823
	v849 = v317
	goto L4
L114:
	;
	v849 = int32(1)
	goto L4
}
func F__ZN11page_recv_t6recs_t5clearEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v86 int32
	_ = v86
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v7 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822287), int32(8594848), int32(333))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L19
	} else {
		goto L22
	}
L2:
	;
	v9 = v7
	goto L5
L3:
	;
	goto L4
L4:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	return
L5:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20<<(uint(int32(2))%32)+int32(16874736))), 0, 4)))
	v30 = v9&int32(-2097152) + int32(base.Ui32(v9&int32(2097151)-v25)>>(uint(v20)%32))*int32(224)
	goto L7
L6:
	;
	goto L4
L7:
	;
	v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 2))))
	v33 = v31 - int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 2))) = uint16(v33)
	if v33&int32(65535) == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v39 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4))) = v39
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739348, 0, 4)))
	if v42 == v39 {
		goto L1
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	if v14 != 0 {
		v9 = v14
		goto L5
	} else {
		goto L21
	}
L11:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739360, 0, 4)))
	v47 = v30 + v46
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	if v48 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v55 != 0 {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v46)), 0, 4))) = v50
	v55 = v50
	goto L12
L14:
	;
	goto L15
L15:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739356, 0, 4))) = v53
	v55 = v53
	goto L12
L16:
	;
	v58 = v55 + v46
	goto L18
L17:
	;
	v58 = int32(18739348)
	goto L18
L18:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4))) = v59
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8))) = int64(0)
	v63 = int32(18739348)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739348, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739348, 0, 4))) = v65 - int32(1)
	F__ZN10buf_pool_t10free_blockEP11buf_block_t(m, v30)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	return
L20:
	;
	goto L10
L21:
	;
	goto L6
L22:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN12in_timestamp3setEjP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	v7 = m.G0
	v9 = v7 + int32(-64)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v14 = v11 + l1*int32(24)
	v17 = m.G1
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(372))), 0, 4)))
	v22 = F__ZN38Timestamp_or_zero_datetime_native_nullC2EP3THDP4Itemb(m, v7+int32(-44), v20, l2, int32(1))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 26, 1))))
		if v26 == int32(1) {
			v29 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 1))) = uint8(v29)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = int64(0)
		} else {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
			if v35 != 0 {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
				v41 = v39 - int32(5)
				if base.Ui32(v41) < base.Ui32(int32(3)) {
					v49 = v41<<(uint(int32(1))%32) + int32(2)
				} else {
					v49 = int32(0)
				}
				F__Z24my_timestamp_from_binaryP10my_timevalPKhj(m, v7+int32(-16), v38, v49)
				mBase = m.M
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
				v62 = base.B2i32(v59 == int32(0))
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 4))) = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 8))) = int64(0)
				v62 = int32(1)
			}
			v65 = int32(0)
			base.Simd_p_fx1017(m, v9, v14)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 1))) = uint8(v62)
		}
		v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 1))))
		if v72 == int32(1) {
			v75 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 1))) = uint8(v75)
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
			F_my_free(m, v77)
			mBase = m.M
			v79 = m.ExcPending
			if v79 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v85 = m.ExcPending
				if v85 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				m.G0 = v9 - int32(-64)
				return v26
			}
		} else {
			m.G0 = v9 - int32(-64)
			return v26
		}
	}
}
func F__ZN13Statement_map5eraseEP9Statement(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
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
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v3 == l1 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = int32(0)
	} else {
	}
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	if v7 != 0 {
		v10 = F_my_hash_delete(m, l0-int32(-64), l1)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return
		} else {
			v12 = F_my_hash_delete(m, l0, l1)
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return
			} else {
				v14 = int32(27404520)
				v15 = F___pthread_mutex_lock(m, v14)
				mBase = m.M
				v16 = int32(27396176)
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396176, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396176, 0, 4))) = v18 - int32(1)
				v23 = F___pthread_mutex_unlock(m, v14)
				mBase = m.M
				return
			}
		}
	} else {
		v12 = F_my_hash_delete(m, l0, l1)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return
		} else {
			v14 = int32(27404520)
			v15 = F___pthread_mutex_lock(m, v14)
			mBase = m.M
			v16 = int32(27396176)
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396176, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396176, 0, 4))) = v18 - int32(1)
			v23 = F___pthread_mutex_unlock(m, v14)
			mBase = m.M
			return
		}
	}
}
func F__ZN13SysTablespaceD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v62 int64
	_ = v62
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int64
	_ = v78
	v5 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16856580)
	goto L1
L1:
	;
	F__ZN10Tablespace8shutdownEv(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = int64(0)
	v18 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 37, 1))) = uint8(v18)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16856648)
	goto L7
L3:
	;
	m.ExcPending = 0
	m.G0 = v5
	F__ZSt9terminatev(m)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L2
L5:
	;
	return
L6:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L7:
	;
	F__ZN10Tablespace8shutdownEv(m, l0)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v30 != 0 {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	m.ExcPending = 0
	m.G0 = v5
	F__ZSt9terminatev(m)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L5
	} else {
		goto L11
	}
L10:
	;
	goto L8
L11:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L12:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v30 != v31 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	if l0 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L15:
	;
	v36 = v31 - int32(208)
	goto L18
L16:
	;
	v48 = v30
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v30
	if v48 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L18:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v41 = m.T0[v40].(func(*base.Module, int32) int32)(m, v36)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L5
	} else {
		goto L20
	}
L19:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v48 = v46
	goto L17
L20:
	;
	if v36 != v30 {
		v36 = v36 - int32(208)
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	goto L14
L23:
	;
	F_dlfree(m, v48)
	mBase = m.M
	goto L22
L24:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v55 == int32(0) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v59 = F_malloc_usable_size(m, v48)
	mBase = m.M
	v62 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v59))
	goto L23
L26:
	;
	return
L27:
	;
	F_dlfree(m, l0)
	mBase = m.M
	goto L26
L28:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v71 == int32(0) {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v75 = F_malloc_usable_size(m, l0)
	mBase = m.M
	v78 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v75))
	goto L27
}
func F__ZN13SysTablespaceD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v64 int64
	_ = v64
	v5 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16856580)
	goto L1
L1:
	;
	F__ZN10Tablespace8shutdownEv(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = int64(0)
	v20 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 37, 1))) = uint8(v20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16856648)
	goto L7
L3:
	;
	m.ExcPending = 0
	m.G0 = v5
	F__ZSt9terminatev(m)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L2
L5:
	;
	return int32(0)
L6:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L7:
	;
	F__ZN10Tablespace8shutdownEv(m, l0)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v32 != 0 {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	m.ExcPending = 0
	m.G0 = v5
	F__ZSt9terminatev(m)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L5
	} else {
		goto L11
	}
L10:
	;
	goto L8
L11:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L12:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v32 != v33 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	return l0
L15:
	;
	v38 = v33 - int32(208)
	goto L18
L16:
	;
	v50 = v32
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v32
	if v50 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L18:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v43 = m.T0[v42].(func(*base.Module, int32) int32)(m, v38)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L5
	} else {
		goto L20
	}
L19:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v50 = v48
	goto L17
L20:
	;
	if v38 != v32 {
		v38 = v38 - int32(208)
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	goto L14
L23:
	;
	F_dlfree(m, v50)
	mBase = m.M
	goto L22
L24:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v57 == int32(0) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v61 = F_malloc_usable_size(m, v50)
	mBase = m.M
	v64 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v61))
	goto L23
}
func F__ZN14Query_fragmentC2EP3THDP7sp_headPKcS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2340, 4)))
	if v7 != 0 {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4)))
		v23 = l4 - l3
		v24 = l3 - v10
	} else {
		if l2 != 0 {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 224, 4)))
			if v12 == int32(0) {
				v15 = int32(0)
				v23 = v15
				v24 = v15
			} else {
				v23 = l4 - l3
				v24 = l3 - v12
			}
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
			v23 = l4 - l3
			v24 = l3 - v20
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v24
	return l0
}
func F__ZN14Rand_log_event13get_data_sizeEv(m *base.Module, l0 int32) int32 {
	return int32(16)
}
func F__ZN14Rand_log_event5writeEP16Log_event_writer(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	v6 = m.G0
	v7 = int32(16)
	v8 = v6 - v7
	m.G0 = v8
	base.Simd_p_fx818(m, l0, v8)
	v16 = F__ZN9Log_event12write_headerEP16Log_event_writerm(m, l0, l1, v7)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		if v16 != 0 {
			v47 = int32(1)
			m.G0 = v8 + int32(16)
			return v47
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			if v20 != 0 {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
				v23 = F_crc32_z(m, v21, v8, int32(16))
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v23
			} else {
			}
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v26 = int32(1)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v30 = l1 + v27>>(uint(v26)%32)
			if v27&v26 != 0 {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v25)), 0, 4)))
				v37 = v36
			} else {
				v37 = v25
			}
			v38 = m.T0[v37].(func(*base.Module, int32, int32, int32) int32)(m, v30, v8, int32(16))
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return int32(0)
			} else {
				if v38 != 0 {
					v47 = v26
					m.G0 = v8 + int32(16)
					return v47
				} else {
					v40 = F__ZN16Log_event_writer12write_footerEv(m, l1)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return int32(0)
					} else {
						v47 = base.B2i32(v40 != int32(0))
						m.G0 = v8 + int32(16)
						return v47
					}
				}
			}
		}
	}
}
func F__ZN14RemoteDatafile16delete_link_fileEN3st_4spanIKcEE(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int64
	_ = v20
	v2 = int32(0)
	v5 = F__Z21fil_make_filepath_lowPKcRKN3st_4spanIS_EE12ib_extentionb(m, v2, l0, int32(2), v2)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		if v5 != 0 {
			v8 = F__Z29os_file_delete_if_exists_funcPKcPb(m, v5, int32(0))
			mBase = m.M
			v9 = m.ExcPending
			if v9 != 0 {
				return
			} else {
				if v5 == int32(0) {
				} else {
					v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v13 == int32(0) {
					} else {
						v17 = F_malloc_usable_size(m, v5)
						mBase = m.M
						v20 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v17))
					}
				}
				F_dlfree(m, v5)
				mBase = m.M
				return
			}
		} else {
			return
		}
	}
}
func F__ZN14UndorecApplier11get_old_recERK8dtuple_tP12dict_index_tPPKhPPt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int64
	_ = v16
	var v21 int32
	_ = v21
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v108 int64
	_ = v108
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v138 int32
	_ = v138
	v6 = int32(0)
	v7, v7__h = 0x0, 0x0
	v12 = m.G0
	v14 = v12 - int32(112)
	m.G0 = v14
	v16 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 8))) = v16
	base.Simd_p_v128_store(m, v14, int32(24), v7, v7__h)
	v21 = int32(8)
	base.Simd_p_v128_store(m, v14, v21, v7, v7__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 8))) = v16
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 8))) = int64(34359738368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4))) = v6
	base.Simd_p_v128_store(m, v14, int32(72), v7, v7__h)
	base.Simd_p_v128_store(m, v14, int32(88), v7, v7__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 104, 4))) = v6
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v40 = l0 + int32(32)
	v41 = F__Z21row_search_on_row_refP10btr_pcur_t14btr_latch_modePK12dict_table_tPK8dtuple_tP5mtr_t(m, v14+v21, int32(2), v38, l1, v40)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v41 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v45
	v48 = l0 + int32(28)
	v50 = v45
	goto L6
L4:
	;
	goto L5
L5:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8663012), int32(8704478), int32(3827))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L1
	} else {
		goto L15
	}
L6:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v67 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v50, l2, v60, int32(base.Ui32(v61)>>(uint(int32(20))%32))&int32(1023), int32(-1), v48)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L1
	} else {
		goto L9
	}
L7:
	;
	m.G0 = v14 + int32(112)
	return v129
L8:
	;
	goto L7
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v67
	v70 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 2))))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(base.Ui32(v71)>>(uint(int32(9))%32))&int32(2046))), 6, 2))))
	v80 = v50 + v77&int32(16383)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 3, 4)))
	v87 = int32(8)
	v91 = int32(base.Ui32((v81^base.I32_rotr(v81, int32(16)))&int32(-16711936))>>(uint(v87)%32)) ^ base.I32_rotr(v81, v87)
	if v70 != v91&int32(65535) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v118 = int32(0)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v125 = F__Z27trx_undo_prev_version_buildPKhP12dict_index_tPtP16mem_block_info_tPPhP5mtr_tmS5_PP8dtuple_t(m, v50, l2, v67, v119, v14+int32(4), v40, v118, v118, v118)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L1
	} else {
		goto L13
	}
L11:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 2))))
	v98 = int32(8)
	v108 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+int32(2))), 0, 1))))
	if v95 != base.I32_wrap_i64(int64(base.Ui64(base.I64_extend_i32_u(v91)|(base.I64_extend_i32_u(v97<<(uint(v98)%32)|int32(base.Ui32(v97)>>(uint(v98)%32)))<<(uint(int64(40))%64)|v108<<(uint(int64(32))%64)))>>(uint(int64(16))%64))) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v129 = v50
	goto L8
L13:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	if v127 != 0 {
		v50 = v127
		goto L6
	} else {
		goto L14
	}
L14:
	;
	v129 = v118
	goto L8
L15:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN15Alter_table_ctxC2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v24 int64
	_ = v24
	v3 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4))) = v3
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 582, 1))) = uint8(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1504, 4))) = v3
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1108, 1))) = uint8(v3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1308, 1))) = uint8(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 584, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 591, 4))) = v3
	v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8))) = v24
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v24
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8))) = v24
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 8))) = v24
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 8))) = v24
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = v24
	return l0
}
func F__ZN15Cached_item_str13cmp_read_onlyEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int64
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	v2 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(18519724)
	v12, v12__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v8, int32(12), v12, v12__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 2))) = uint16(v2)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 148, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32, int32) int32)(m, v17, l0+int32(40))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		v62 = int32(m.ExcTag)
		v63 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v8
		v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
		if v66 == int32(1) {
			v69 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v69)
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			F_my_free(m, v71)
			mBase = m.M
			v73 = m.ExcPending
			if v73 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v81 = m.ExcPending
				if v81 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v62)
					m.ExcVals[0] = uint64(v63)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v62)
				m.ExcVals[0] = uint64(v63)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		if v22 != 0 {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v25
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if base.Ui32(v24) < base.Ui32(v31) {
				v33 = v24
			} else {
				v33 = v31
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v33
		} else {
		}
		v38 = int32(1)
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 74, 1))))
		v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
		if v41 == v38 {
			v97 = int32(0) - (v40^int32(1))&int32(255)
			m.G0 = v8 + int32(32)
			return v97
		} else {
			if v40&int32(1) != 0 {
				v97 = v38
				m.G0 = v8 + int32(32)
				return v97
			} else {
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4)))
				v57 = F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st(m, l0+int32(20), v8+int32(12), v56)
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					v62 = int32(m.ExcTag)
					v63 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
					if v66 == int32(1) {
						v69 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v69)
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						F_my_free(m, v71)
						mBase = m.M
						v73 = m.ExcPending
						if v73 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v81 = m.ExcPending
							if v81 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v62)
								m.ExcVals[0] = uint64(v63)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v62)
							m.ExcVals[0] = uint64(v63)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
					if v83 != int32(1) {
						v97 = v57
						m.G0 = v8 + int32(32)
						return v97
					} else {
						v86 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v86)
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						F_my_free(m, v88)
						mBase = m.M
						v90 = m.ExcPending
						if v90 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v96 = m.ExcPending
							if v96 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v97 = v57
							m.G0 = v8 + int32(32)
							return v97
						}
					}
				}
			}
		}
	}
}
func F__ZN15Dep_value_table23get_next_unbound_moduleEP20Dep_analysis_contextPc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v4 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v38
L2:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 1))))
	if v34 != 0 {
		v38 = int32(0)
		goto L1
	} else {
		goto L12
	}
L3:
	;
	v7 = v4
	goto L4
L4:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32, int32, int32) int32)(m, v7, l1, l2)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L2
L6:
	;
	return int32(0)
L7:
	;
	if v12 != 0 {
		v38 = v12
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v17
	if v17 == int32(0) {
		goto L2
	} else {
		goto L9
	}
L9:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32, int32) int32)(m, v17, l2)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v25 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v25
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v29 != 0 {
		v7 = v29
		goto L4
	} else {
		goto L11
	}
L11:
	;
	goto L5
L12:
	;
	v35 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 1))) = uint8(v35)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 276, 4)))
	v38 = v37
	goto L1
}
func F__ZN15Partition_shareD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int64
	_ = v14
	v2 = F__ZN15Partition_shareD2Ev(m, l0)
	mBase = m.M
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		if v2 == int32(0) {
		} else {
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v7 == int32(0) {
			} else {
				v11 = F_malloc_usable_size(m, v2)
				mBase = m.M
				v14 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v11))
			}
		}
		F_dlfree(m, v2)
		mBase = m.M
		return
	}
}
func F__ZN15Partition_shareD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v72 int64
	_ = v72
	v6 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16069644)
	goto L2
L1:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v35 != 0 {
		goto L17
	} else {
		goto L18
	}
L2:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(8))), 0, 4)))
	goto L6
L3:
	;
	goto L1
L4:
	;
	m.ExcPending = 0
	m.G0 = v6
	F__ZSt9terminatev(m)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L15
	} else {
		goto L16
	}
L5:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v17 != 0 {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	goto L8
L8:
	;
	goto L5
L9:
	;
	F_my_free(m, v17)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L4
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
	if v20 != int32(1) {
		goto L1
	} else {
		goto L13
	}
L12:
	;
	goto L11
L13:
	;
	F_my_hash_free(m, l0+int32(52))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L4
	} else {
		goto L14
	}
L14:
	;
	goto L3
L15:
	;
	return int32(0)
L16:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L17:
	;
	v38 = int32(0)
	v40 = v35
	v41 = int32(0)
	goto L20
L18:
	;
	goto L19
L19:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	if v61 != 0 {
		goto L27
	} else {
		goto L28
	}
L20:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v38)), 0, 4)))
	if v44 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L19
L22:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
	m.T0[v46].(func(*base.Module, int32))(m, v44)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L15
	} else {
		goto L25
	}
L23:
	;
	v50 = v40
	goto L24
L24:
	;
	v54 = v41 + int32(1)
	if base.Ui32(v54) < base.Ui32(v50) {
		v38 = v38 + int32(4)
		v40 = v50
		v41 = v54
		goto L20
	} else {
		goto L26
	}
L25:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v50 = v49
	goto L24
L26:
	;
	goto L21
L27:
	;
	if v61 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L28:
	;
	goto L29
L29:
	;
	return l0
L30:
	;
	goto L29
L31:
	;
	F_dlfree(m, v61)
	mBase = m.M
	goto L30
L32:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v65 == int32(0) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v69 = F_malloc_usable_size(m, v61)
	mBase = m.M
	v72 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v69))
	goto L31
}
func F__ZN15Query_log_event8is_beginEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8755551, 0, 1))))
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 1))))
	if v7 == int32(0) {
		v30 = v6
		v31 = v7
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return base.B2i32(v31-v30 == int32(0))
L2:
	;
	goto L1
L3:
	;
	if v6 != v7 {
		v30 = v6
		v31 = v7
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v15 = v2 + int32(1)
	v16 = int32(8755552)
	goto L5
L5:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	if v20 == int32(0) {
		v30 = v19
		v31 = v20
		goto L2
	} else {
		goto L7
	}
L6:
	;
	v30 = v19
	v31 = v20
	goto L2
L7:
	;
	v23 = int32(1)
	if v19 == v20 {
		v15 = v15 + v23
		v16 = v16 + v23
		goto L5
	} else {
		goto L8
	}
L8:
	;
	goto L6
}
func F__ZN15Query_log_eventD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16752132)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v7 != 0 {
		F_my_free(m, v7)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			m.ExcPending = 0
			m.G0 = v4
			F__ZSt9terminatev(m)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16749940)
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			if v20 == int32(0) {
				return l0
			} else {
				v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
				if v23&int32(1) == int32(0) {
					return l0
				} else {
					F_my_free(m, v20)
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return l0
					}
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16749940)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		if v20 == int32(0) {
			return l0
		} else {
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
			if v23&int32(1) == int32(0) {
				return l0
			} else {
				F_my_free(m, v20)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			}
		}
	}
}
func F__ZN15select_unit_ext13change_selectEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 48, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2320, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 588, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 48, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2320, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v13
	switch v13 - int32(2) {
	case 0:
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v22
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v9
		v27 = int32(5)
		v28 = int32(1)
	case 1:
		v27 = v13
		v28 = int32(-1)
	default:
		v18 = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v18
		v27 = v18
		v28 = v18
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v28
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 48, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 2320, 4)))
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 41, 1))))
	if v33&int32(1) == int32(0) {
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v38 + int32(1)
	} else {
	}
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 116, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v45 = int32(2)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v44<<(uint(v45)%32)-int32(4))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v50
	if v44 == v45 {
		v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 116, 4)))
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
		v57 = v56
	} else {
		v57 = int32(0)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4))) = v57
	return
}
func F__ZN15select_unit_ext28force_enable_index_if_neededEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 1))) = uint8(v2)
	return v2
}
func F__ZN15select_unit_ext9send_dataER4ListI4ItemE(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int64
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int64
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int64
	_ = v116
	var v117 int32
	_ = v117
	var v118 int64
	_ = v118
	var v119 int64
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int64
	_ = v140
	var v141 int32
	_ = v141
	var v142 int64
	_ = v142
	var v143 int64
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int64
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int64
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int64
	_ = v191
	var v193 int64
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int64
	_ = v200
	var v201 int32
	_ = v201
	var v202 int64
	_ = v202
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 507, 1))))
	if v7 == int32(1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 508, 1))) = uint8(v10)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v13 = v12
	goto L3
L2:
	;
	v13 = v6
	goto L3
L3:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 116, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v20 = int32(1)
	v23 = F__Z11fill_recordP3THDP5TABLEPP5FieldR4ListI4ItemEbbb(m, v14, v13, v15+v16<<(uint(int32(2))%32), l1, v20, int32(0), v20)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v27 != int32(1) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16248, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 556, 4)))
	if v50 == int32(5) {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 72, 4)))
	v35 = m.T0[v34].(func(*base.Module, int32, int64, int32) int32)(m, v30, int64(1), int32(1))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	if v37 != int32(6) {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 72, 4)))
	v45 = m.T0[v44].(func(*base.Module, int32, int64, int32) int32)(m, v40, int64(0), int32(1))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L4
	} else {
		goto L10
	}
L10:
	;
	goto L6
L11:
	;
	return int32(1)
L12:
	;
	goto L13
L13:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 507, 1))))
	if v56 != int32(1) {
		v69 = v55
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v70 = int32(0)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	switch v71 - int32(1) {
	case 0:
		goto L22
	case 1:
		goto L25
	case 2:
		goto L21
	case 3:
		goto L24
	case 4:
		goto L20
	case 5:
		goto L23
	default:
		v229 = v70
		goto L17
	}
L15:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 508, 1))))
	v61 = v59 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 508, 1))) = uint8(v61)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 508, 1))))
	if v64 == int32(0) {
		v69 = v63
		goto L14
	} else {
		goto L16
	}
L16:
	;
	return int32(0)
L17:
	;
	return v229
L18:
	;
	if v215 == int32(0) {
		v229 = v218
		goto L17
	} else {
		goto L75
	}
L19:
	;
	v215 = v213
	v218 = v213
	goto L18
L20:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 36, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 832, 4)))
	v181 = m.T0[v180].(func(*base.Module, int32, int32, int32) int32)(m, v176, v177, int32(0))
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L4
	} else {
		goto L61
	}
L21:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 36, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 832, 4)))
	v167 = m.T0[v166].(func(*base.Module, int32, int32, int32) int32)(m, v162, v163, int32(0))
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L4
	} else {
		goto L56
	}
L22:
	;
	v155 = F__ZN11select_unit12write_recordEv(m, l0)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L4
	} else {
		goto L52
	}
L23:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 36, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 832, 4)))
	v135 = m.T0[v134].(func(*base.Module, int32, int32, int32) int32)(m, v130, v131, int32(0))
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L4
	} else {
		goto L46
	}
L24:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 36, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 832, 4)))
	v111 = m.T0[v110].(func(*base.Module, int32, int32, int32) int32)(m, v106, v107, int32(0))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L4
	} else {
		goto L38
	}
L25:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 1))))
	if v74 == int32(1) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 116, 4)))
	v97 = m.T0[v96].(func(*base.Module, int32) int64)(m, v94)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L4
	} else {
		goto L36
	}
L27:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 36, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 832, 4)))
	v82 = m.T0[v81].(func(*base.Module, int32, int32, int32) int32)(m, v77, v78, int32(0))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L4
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v87 = F__ZN11select_unit12write_recordEv(m, l0)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L4
	} else {
		goto L32
	}
L30:
	;
	if v82 == int32(0) {
		goto L26
	} else {
		goto L31
	}
L31:
	;
	goto L29
L32:
	;
	if v87 != int32(-2) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v92 = v87
	goto L35
L34:
	;
	v92 = int32(0)
	goto L35
L35:
	;
	return v92
L36:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v100 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))))
	v102 = F__ZN11select_unit14update_counterEP5Fieldx(m, l0, v99, v97+v100)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L4
	} else {
		goto L37
	}
L37:
	;
	v215 = v102
	v218 = base.B2i32(v102 != int32(0))
	goto L18
L38:
	;
	if v111 != 0 {
		v229 = v70
		goto L17
	} else {
		goto L39
	}
L39:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 116, 4)))
	v116 = m.T0[v115].(func(*base.Module, int32) int64)(m, v113)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L4
	} else {
		goto L40
	}
L40:
	;
	v118 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))))
	v119 = v116 + v118
	if v119 == int64(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v122 = F__ZN11select_unit13delete_recordEv(m, l0)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L4
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v126 = F__ZN11select_unit14update_counterEP5Fieldx(m, l0, v125, v119)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L4
	} else {
		goto L45
	}
L44:
	;
	return v122
L45:
	;
	v215 = v126
	v218 = base.B2i32(v126 != int32(0))
	goto L18
L46:
	;
	if v135 != 0 {
		v229 = v70
		goto L17
	} else {
		goto L47
	}
L47:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 116, 4)))
	v140 = m.T0[v139].(func(*base.Module, int32) int64)(m, v137)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L4
	} else {
		goto L48
	}
L48:
	;
	v142 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))))
	v143 = v140 + v142
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 116, 4)))
	v147 = m.T0[v146].(func(*base.Module, int32) int64)(m, v144)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L4
	} else {
		goto L49
	}
L49:
	;
	if v147 < v143 {
		v229 = v70
		goto L17
	} else {
		goto L50
	}
L50:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v151 = F__ZN11select_unit14update_counterEP5Fieldx(m, l0, v150, v143)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L4
	} else {
		goto L51
	}
L51:
	;
	v215 = v151
	v218 = base.B2i32(v151 != int32(0))
	goto L18
L52:
	;
	if v155 != int32(-2) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v160 = v155
	goto L55
L54:
	;
	v160 = int32(0)
	goto L55
L55:
	;
	return v160
L56:
	;
	if v167 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v171 = F__ZN11select_unit13delete_recordEv(m, l0)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L4
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v213 = base.B2i32(v167 != int32(1))
	goto L19
L60:
	;
	return v171
L61:
	;
	if v181 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 116, 4)))
	v188 = m.T0[v187].(func(*base.Module, int32) int64)(m, v185)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L4
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v213 = base.B2i32(v181 != int32(1))
	goto L19
L65:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	v191 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))))
	if v191 == v188 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v193 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))))
	v194 = F__ZN11select_unit14update_counterEP5Fieldx(m, l0, v190, v193)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L4
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 116, 4)))
	v200 = m.T0[v199].(func(*base.Module, int32) int64)(m, v190)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L4
	} else {
		goto L70
	}
L69:
	;
	v215 = v194
	v218 = base.B2i32(v194 != int32(0))
	goto L18
L70:
	;
	v202 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))))
	if v200 == v202 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	return int32(0)
L72:
	;
	goto L73
L73:
	;
	v206 = F__ZN11select_unit13delete_recordEv(m, l0)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L4
	} else {
		goto L74
	}
L74:
	;
	return v206
L75:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 4, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 40, 4)))
	m.T0[v225].(func(*base.Module, int32, int32, int32))(m, v222, v215, int32(0))
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L4
	} else {
		goto L76
	}
L76:
	;
	v229 = v218
	goto L17
}
func F__ZN15store_key_field10copy_innerEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v4 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		base.MemoryFill(m, v5, int32(0), v4)
	} else {
	}
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	m.T0[v10].(func(*base.Module, int32))(m, l0+int32(20))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
		if v16 != 0 {
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 102, 1))))
			v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
			v22 = v17 & v18
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
			v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 506, 1))))
			v22 = v21
		}
		v25 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(base.B2i32(v22&int32(255) != v25))
		v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
		return base.B2i32(v28 != v25)
	}
}
func F__ZN16Diagnostics_area13set_ok_statusEyyPKc(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4)))
	switch v6 - int32(3) {
	case 0:
		goto L4
	default:
		goto L3
	case 2, 3:
		goto L1
	}
L1:
	;
	return
L2:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 8))) = l2
	v33 = l0 + int32(18)
	if l3 != 0 {
		goto L9
	} else {
		goto L10
	}
L3:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = v18
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 8))) = l1
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 1))))
	if v23 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4)))
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 8))) = v11 + l1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = v10 + v14
	goto L2
L5:
	;
	v24 = int32(3)
	goto L7
L6:
	;
	v24 = int32(1)
	goto L7
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4))) = v24
	if v23 == int32(0) {
		goto L2
	} else {
		goto L8
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4))) = int32(3)
	goto L2
L9:
	;
	goto L14
L10:
	;
	goto L11
L11:
	;
	v60 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))) = uint8(v60)
	goto L1
L12:
	;
	return
L13:
	;
	goto L12
L14:
	;
	v36 = v33
	v37 = l3
	v38 = int32(511)
	goto L17
L16:
	;
	v54 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))) = uint8(v54)
	goto L13
L17:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))) = uint8(v40)
	if v40 == int32(0) {
		goto L13
	} else {
		goto L19
	}
L18:
	;
	goto L16
L19:
	;
	v44 = int32(1)
	v45 = v36 + v44
	v49 = v38 - v44
	if v49 != 0 {
		v36 = v45
		v37 = v37 + v44
		v38 = v49
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
}
func F__ZN16Diagnostics_area16set_error_statusEj(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	v5 = m.G1
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(372))), 0, 4)))
	goto L1
L1:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2516, 4)))
	v10 = int32(1000)
	v13 = base.I32_div_u_s(l1-v10, v10)
	v14 = int32(2)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+v13<<(uint(v14)%32))), 0, 4)))
	v19 = base.I32_rem_u_s(l1, v10)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v19<<(uint(v14)%32))), 0, 4)))
	v30 = int32(0)
	v31 = int32(268)
	goto L3
L2:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4)))
	if v55 != int32(6) {
		goto L15
	} else {
		goto L16
	}
L3:
	;
	v35 = int32(1)
	v36 = int32(base.Ui32(v30+v31) >> (uint(v35) % 32))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36*int32(12))), 18625744, 4)))
	v42 = base.B2i32(base.Ui32(v41) < base.Ui32(l1))
	if base.Ui32(v41) < base.Ui32(l1) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v48 = v43 * int32(12)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 18625744, 4)))
	if l1 == v49 {
		goto L12
	} else {
		goto L13
	}
L5:
	;
	v43 = v36 + v35
	goto L7
L6:
	;
	v43 = v30
	goto L7
L7:
	;
	if base.Ui32(v41) < base.Ui32(l1) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v44 = v31
	goto L10
L9:
	;
	v44 = v36
	goto L10
L10:
	;
	if v43 != v44 {
		v30 = v43
		v31 = v44
		goto L3
	} else {
		goto L11
	}
L11:
	;
	goto L4
L12:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(18625744))), 4, 4)))
	v54 = v53
	goto L14
L13:
	;
	v54 = int32(8820700)
	goto L14
L14:
	;
	goto L2
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l1
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v59
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v61)
	v63 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v63
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))) = uint8(v63)
	goto L20
L16:
	;
	goto L17
L17:
	;
	return
L18:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 80, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4))) = int32(5)
	goto L17
L19:
	;
	goto L18
L20:
	;
	v71 = l0 + int32(18)
	v72 = v23
	v73 = int32(511)
	goto L23
L22:
	;
	v89 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))) = uint8(v89)
	goto L19
L23:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))) = uint8(v75)
	if v75 == int32(0) {
		goto L19
	} else {
		goto L25
	}
L24:
	;
	goto L22
L25:
	;
	v79 = int32(1)
	v80 = v71 + v79
	v84 = v73 - v79
	if v84 != 0 {
		v71 = v80
		v72 = v72 + v79
		v73 = v84
		goto L23
	} else {
		goto L26
	}
L26:
	;
	goto L24
}
func F__ZN16Intvar_log_event5writeEP16Log_event_writer(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int64
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 7, 1))) = uint8(v10)
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = v12
	v16 = F__ZN9Log_event12write_headerEP16Log_event_writerm(m, l0, l1, int32(9))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		if v16 != 0 {
			v51 = int32(1)
			m.G0 = v8 + int32(16)
			return v51
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			if v20 != 0 {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
				v25 = F_crc32_z(m, v21, v8+int32(7), int32(9))
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v25
			} else {
			}
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v28 = int32(1)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v32 = l1 + v29>>(uint(v28)%32)
			if v29&v28 != 0 {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v27)), 0, 4)))
				v41 = v40
			} else {
				v41 = v27
			}
			v42 = m.T0[v41].(func(*base.Module, int32, int32, int32) int32)(m, v32, v8+int32(7), int32(9))
			mBase = m.M
			v43 = m.ExcPending
			if v43 != 0 {
				return int32(0)
			} else {
				if v42 != 0 {
					v51 = v28
					m.G0 = v8 + int32(16)
					return v51
				} else {
					v44 = F__ZN16Log_event_writer12write_footerEv(m, l1)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						return int32(0)
					} else {
						v51 = base.B2i32(v44 != int32(0))
						m.G0 = v8 + int32(16)
						return v51
					}
				}
			}
		}
	}
}
func F__ZN16Master_info_file22Heartbeat_period_value12from_decimalERjRK12st_decimal_tRb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int64
	_ = v28
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int64
	_ = v54
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v230 int32
	_ = v230
	var v238 int32
	_ = v238
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v358 int64
	_ = v358
	var v359 int64
	_ = v359
	var v360 int64
	_ = v360
	var v361 int64
	_ = v361
	var v362 int64
	_ = v362
	var v370 int32
	_ = v370
	var v371 int64
	_ = v371
	var v374 int64
	_ = v374
	var v378 int32
	_ = v378
	var v379 int64
	_ = v379
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int64
	_ = v390
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v407 int64
	_ = v407
	var v409 int64
	_ = v409
	var v410 int64
	_ = v410
	var v413 int32
	_ = v413
	var v414 int64
	_ = v414
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v437 int32
	_ = v437
	var v442 int32
	_ = v442
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v495 int32
	_ = v495
	var v500 int32
	_ = v500
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v533 int32
	_ = v533
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v565 int32
	_ = v565
	var v569 int32
	_ = v569
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v601 int32
	_ = v601
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v623 int32
	_ = v623
	var v626 int32
	_ = v626
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v636 int32
	_ = v636
	var v638 int32
	_ = v638
	var v664 int32
	_ = v664
	var v666 int32
	_ = v666
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v690 int32
	_ = v690
	var v691, v691__h uint64
	_, _ = v691, v691__h
	var v694 int32
	_ = v694
	var v699 int32
	_ = v699
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v708 int32
	_ = v708
	var v725 int32
	_ = v725
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v749 int32
	_ = v749
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v754 int32
	_ = v754
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v758 int32
	_ = v758
	var v764 int32
	_ = v764
	var v780 int32
	_ = v780
	var v781 int32
	_ = v781
	var v787 int32
	_ = v787
	var v801 int32
	_ = v801
	var v803 int32
	_ = v803
	var v807 int32
	_ = v807
	var v809 int32
	_ = v809
	var v813 int32
	_ = v813
	var v815 int32
	_ = v815
	var v819 int32
	_ = v819
	var v821 int32
	_ = v821
	var v825 int32
	_ = v825
	var v827 int32
	_ = v827
	var v831 int32
	_ = v831
	var v833 int32
	_ = v833
	var v837 int32
	_ = v837
	var v839 int32
	_ = v839
	var v843 int32
	_ = v843
	var v845 int32
	_ = v845
	var v850 int32
	_ = v850
	var v876 int32
	_ = v876
	var v894 int32
	_ = v894
	var v896 int64
	_ = v896
	var v901 int32
	_ = v901
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v912 int32
	_ = v912
	var v915 int64
	_ = v915
	var v916 int32
	_ = v916
	var v922 int32
	_ = v922
	var v925 int32
	_ = v925
	var v932 int32
	_ = v932
	var v934 int32
	_ = v934
	var v938 int64
	_ = v938
	var v939 int32
	_ = v939
	var v940 int32
	_ = v940
	var v946 int64
	_ = v946
	var v947 int32
	_ = v947
	var v954 int32
	_ = v954
	var v959 int32
	_ = v959
	var v962 int32
	_ = v962
	var v967 int32
	_ = v967
	var v970 int32
	_ = v970
	var v972 int32
	_ = v972
	var v976 int32
	_ = v976
	var v979 int32
	_ = v979
	var v1001 int32
	_ = v1001
	var v1014 int32
	_ = v1014
	var v1017 int64
	_ = v1017
	var v1020 int32
	_ = v1020
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	v12 = base.AtomicLoad32_8u(m, int32(27750508), int32(0))
	if v12&int32(1) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v40 = base.AtomicLoad32_8u(m, int32(27750568), int32(0))
	if v40&int32(1) != 0 {
		goto L12
	} else {
		goto L13
	}
L2:
	;
	v16 = F___cxa_guard_acquire(m, int32(27750508))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v16 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	goto L6
L6:
	;
	F__ZZN16Master_info_file22Heartbeat_period_value12from_decimalERjRK12st_decimal_tRbEN16Decimal_from_strC2EPKcm(m, int32(27750452), int32(17555802), int32(11))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	F___cxa_guard_release(m, int32(27750508))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L3
	} else {
		goto L11
	}
L8:
	;
	v27 = int32(m.ExcTag)
	v28 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v8
	F___cxa_guard_abort(m, int32(27750508))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L3
	} else {
		goto L10
	}
L9:
	;
	goto L7
L10:
	;
	{
		m.ExcTag = uint32(v27)
		m.ExcVals[0] = uint64(v28)
		m.ExcPending = 1
	}
	goto L3
L11:
	;
	goto L1
L12:
	;
	v64 = int32(1)
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	if v65 != 0 {
		v1020 = v64
		goto L22
	} else {
		goto L23
	}
L13:
	;
	v44 = F___cxa_guard_acquire(m, int32(27750568))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L3
	} else {
		goto L14
	}
L14:
	;
	if v44 == int32(0) {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L16
L16:
	;
	F__ZZN16Master_info_file22Heartbeat_period_value12from_decimalERjRK12st_decimal_tRbEN16Decimal_from_strC2EPKcm(m, int32(27750512), int32(8820839), int32(4))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	F___cxa_guard_release(m, int32(27750568))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L3
	} else {
		goto L21
	}
L18:
	;
	v53 = int32(m.ExcTag)
	v54 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v8
	F___cxa_guard_abort(m, int32(27750568))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L3
	} else {
		goto L20
	}
L19:
	;
	goto L17
L20:
	;
	{
		m.ExcTag = uint32(v53)
		m.ExcVals[0] = uint64(v54)
		m.ExcPending = 1
	}
	goto L3
L21:
	;
	goto L12
L22:
	;
	m.G0 = v8 - int32(-64)
	return v1020
L23:
	;
	v66 = int32(27750452)
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27750452, 12, 1))))
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	if v69 == v70 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	if v80 < int32(0) {
		v1020 = v64
		goto L22
	} else {
		goto L31
	}
L25:
	;
	v73 = F_do_sub(m, v66, l1, int32(0))
	mBase = m.M
	v80 = v73
	goto L24
L26:
	;
	goto L27
L27:
	;
	if base.I32_extend8_s(v70) < base.I32_extend8_s(v69) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v79 = int32(-1)
	goto L30
L29:
	;
	v79 = int32(1)
	goto L30
L30:
	;
	v80 = v79
	goto L24
L31:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(base.B2i32(int32(3) < v83))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v6 + int32(-44)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(9)
	v92 = int32(27750512)
	v93 = int32(0)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750512, 0, 4)))
	if v93 < v113 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if v876 != 0 {
		v1020 = v64
		goto L22
	} else {
		goto L166
	}
L33:
	;
	v116 = int32(8)
	goto L35
L34:
	;
	v116 = v93
	goto L35
L35:
	;
	v119 = base.I32_div_s(v116+v113, int32(9))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750512, 16, 4)))
	v124 = int32(0)
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v124 < v125 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v128 = int32(8)
	goto L38
L37:
	;
	v128 = v124
	goto L38
L38:
	;
	v131 = base.I32_div_s(v128+v125, int32(9))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v136 = int32(0)
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750512, 4, 4)))
	if v136 < v137 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v140 = int32(8)
	goto L41
L40:
	;
	v140 = v136
	goto L41
L41:
	;
	v143 = base.I32_div_s(v140+v137, int32(9))
	v145 = int32(0)
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v145 < v146 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v149 = int32(8)
	goto L44
L43:
	;
	v149 = v145
	goto L44
L44:
	;
	v152 = base.I32_div_s(v149+v146, int32(9))
	v153 = v143 + v152
	v155 = int32(0)
	v156 = v113 + v125
	if v155 < v156 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v159 = int32(8)
	goto L47
L46:
	;
	v159 = v155
	goto L47
L47:
	;
	v162 = base.I32_div_s(v159+v156, int32(9))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
	v166 = base.B2i32(v162+v153 <= v164)
	if v162+v153 <= v164 {
		v172 = v162
		v173 = v153
		v174 = int32(0)
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v175 = v119<<(uint(int32(2))%32) + v122
	v176 = v131<<(uint(int32(2))%32) + v134
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27750512, 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 1))) = uint8(base.B2i32(v177 != v178))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750512, 4, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v172 * int32(9)
	v186 = v182 + v181
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v186
	if v162+v153 <= v164 {
		v261 = v152
		v263 = v131
		v268 = v143
		v272 = v119
		goto L53
	} else {
		goto L54
	}
L49:
	;
	if v164 < v162 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v172 = v164
	v173 = int32(0)
	v174 = int32(2)
	goto L48
L51:
	;
	goto L52
L52:
	;
	v172 = v162
	v173 = v164 - v162
	v174 = int32(1)
	goto L48
L53:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	v280 = (v172 + v173) << (uint(int32(2)) % 32)
	if v280 != 0 {
		goto L76
	} else {
		goto L77
	}
L54:
	;
	v189 = v173 * int32(9)
	if v189 < v186 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v189
	goto L57
L56:
	;
	goto L57
L57:
	;
	if v172 < v162 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v193 = v162 - v172
	v196 = int32(base.Ui32(v193) >> (uint(int32(1)) % 32))
	v199 = int32(0)
	v261 = v199
	v263 = v131 - v196
	v268 = v199
	v272 = v119 - v193 + v196
	goto L53
L59:
	;
	goto L60
L60:
	;
	if v153 <= v173 {
		v261 = v152
		v263 = v131
		v268 = v143
		v272 = v119
		goto L53
	} else {
		goto L61
	}
L61:
	;
	v202 = int32(4)
	v211 = v152
	v212 = v153
	v218 = v143
	goto L62
L62:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176-v202+v211<<(uint(int32(2))%32))), 0, 4)))
	if v230 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	v261 = v251
	v263 = v131
	v268 = v252
	v272 = v119
	goto L53
L64:
	;
	v254 = v212 - int32(1)
	if v173 < v254 {
		v211 = v251
		v212 = v254
		v218 = v252
		goto L62
	} else {
		goto L75
	}
L65:
	;
	v251 = v211 - int32(1)
	v252 = v218
	goto L64
L66:
	;
	goto L67
L67:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175-v202+v218<<(uint(int32(2))%32))), 0, 4)))
	if v238 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v251 = v211
	v252 = v218 - int32(1)
	goto L64
L69:
	;
	if v218 < v211 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v251 = v211 - int32(1)
	v252 = v218
	goto L64
L71:
	;
	goto L72
L72:
	;
	if v211 < v218 {
		goto L68
	} else {
		goto L73
	}
L73:
	;
	if v238 <= v230 {
		goto L68
	} else {
		goto L74
	}
L74:
	;
	v251 = v211 - int32(1)
	v252 = v218
	goto L64
L75:
	;
	goto L63
L76:
	;
	base.MemoryFill(m, v277, int32(0), v280)
	goto L78
L77:
	;
	goto L78
L78:
	;
	v283 = int32(2)
	v287 = v176 + v261<<(uint(v283)%32) - int32(4)
	v290 = v176 - v263<<(uint(v283)%32)
	if base.Ui32(v290) <= base.Ui32(v287) {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	goto L32
L80:
	;
	v292 = int32(2)
	v293 = v272 << (uint(v292) % 32)
	v296 = v173 << (uint(v292) % 32)
	v298 = v172 << (uint(v292) % 32)
	v306 = v268 << (uint(v292) % 32)
	v309 = v175 + v306 - int32(4)
	v320 = v296 + (v277 + v298)
	v322 = v287
	v326 = v298 + v296 + v277 - int32(16)
	goto L83
L81:
	;
	goto L82
L82:
	;
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	v524 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 1))))
	if v524 == int32(0) {
		v569 = v523
		goto L125
	} else {
		goto L126
	}
L83:
	;
	if v306 <= int32(0)-v293 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	goto L82
L85:
	;
	v495 = int32(4)
	v500 = v322 - v495
	if base.Ui32(v290) <= base.Ui32(v500) {
		v320 = v320 - v495
		v322 = v500
		v326 = v326 - v495
		goto L83
	} else {
		goto L124
	}
L86:
	;
	v334 = int32(0)
	v336 = v334
	v339 = v334
	v340 = v326
	goto L87
L87:
	;
	v358 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336+v309)), 0, 4))))
	v359 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4))))
	v360 = v358 * v359
	v361 = int64(1000000000)
	v362 = base.I64_div_s(v360, v361)
	v370 = v336 + v320 - int32(4)
	v371 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 4))))
	v374 = base.I64_extend32_s(v362*int64(3294967296)+v360) + (v371 + base.I64_extend_i32_s(v339))
	v378 = base.B2i32(int64(999999999) < v374)
	if int64(999999999) < v374 {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	if v394 == int32(0) {
		goto L85
	} else {
		goto L99
	}
L89:
	;
	v379 = v374 - v361
	goto L91
L90:
	;
	v379 = v374
	goto L91
L91:
	;
	if int64(1000000000) <= v379 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	if int64(999999999) < v374 {
		goto L95
	} else {
		goto L96
	}
L93:
	;
	v389 = v378
	v390 = v379
	goto L94
L94:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 4))) = uint32(v390)
	v392 = int32(4)
	v394 = v389 + base.I32_wrap_i64(v362)
	v396 = v336 - v392
	if base.Ui32(v175-v293) <= base.Ui32(v309+v396) {
		v336 = v396
		v339 = v394
		v340 = v340 - v392
		goto L87
	} else {
		goto L98
	}
L95:
	;
	v388 = int32(2)
	goto L97
L96:
	;
	v388 = int32(1)
	goto L97
L97:
	;
	v389 = v388
	v390 = v379 - int64(1000000000)
	goto L94
L98:
	;
	goto L88
L99:
	;
	v401 = int32(2)
	v402 = v396 + v320
	v404 = v402 - int32(4)
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	if base.Ui32(v404) < base.Ui32(v405) {
		v876 = v401
		goto L79
	} else {
		goto L100
	}
L100:
	;
	v407 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 4))))
	v409 = v407 + base.I64_extend_i32_s(v394)
	v410 = int64(1000000000)
	v413 = base.B2i32(v409 < v410)
	if v409 < v410 {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	v428 = v402 - int32(8)
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	if base.Ui32(v428) < base.Ui32(v429) {
		v876 = v401
		goto L79
	} else {
		goto L112
	}
L102:
	;
	v414 = v409
	goto L104
L103:
	;
	v414 = v409 - v410
	goto L104
L104:
	;
	if int64(1000000000) <= v414 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 4))) = base.I32_wrap_i64(v414) - int32(1000000000)
	if v409 < v410 {
		goto L108
	} else {
		goto L109
	}
L106:
	;
	goto L107
L107:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 4))) = uint32(v414)
	if v409 < v410 {
		goto L85
	} else {
		goto L111
	}
L108:
	;
	v423 = int32(1)
	goto L110
L109:
	;
	v423 = int32(2)
	goto L110
L110:
	;
	v426 = v423
	goto L101
L111:
	;
	v426 = int32(1)
	goto L101
L112:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 4)))
	v432 = v431 + v426
	if int32(999999999) < v432 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v437 = v432 - int32(1000000000)
	goto L115
L114:
	;
	v437 = v432
	goto L115
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 4))) = v437
	if v432 < int32(1000000000) {
		goto L85
	} else {
		goto L116
	}
L116:
	;
	v442 = v340
	goto L117
L117:
	;
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	if base.Ui32(v442) < base.Ui32(v462) {
		v876 = v401
		goto L79
	} else {
		goto L119
	}
L118:
	;
	goto L85
L119:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 4)))
	v468 = base.B2i32(int32(999999998) < v464)
	if int32(999999998) < v464 {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v469 = int32(-999999999)
	goto L122
L121:
	;
	v469 = int32(1)
	goto L122
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 4))) = v464 + v469
	if int32(999999998) < v464 {
		v442 = v442 - int32(4)
		goto L117
	} else {
		goto L123
	}
L123:
	;
	goto L118
L124:
	;
	goto L84
L125:
	;
	v588 = int32(0)
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	if v588 < v589 {
		goto L131
	} else {
		goto L132
	}
L126:
	;
	v527 = int32(2)
	v533 = int32(0)
	goto L127
L127:
	;
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533+v523)), 0, 4)))
	if v555 != 0 {
		v569 = v523
		goto L125
	} else {
		goto L129
	}
L128:
	;
	v559 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 0, 4))) = v559
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 1))) = uint8(v559)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = int64(1)
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	v569 = v565
	goto L125
L129:
	;
	v557 = v533 + int32(4)
	if v172<<(uint(v527)%32)+v173<<(uint(v527)%32) != v557 {
		v533 = v557
		goto L127
	} else {
		goto L130
	}
L130:
	;
	goto L128
L131:
	;
	v592 = int32(8)
	goto L133
L132:
	;
	v592 = v588
	goto L133
L133:
	;
	v595 = base.I32_div_s(v592+v589, int32(9))
	v596 = v595 + v172
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 0, 4)))
	if v597 != 0 {
		goto L135
	} else {
		goto L136
	}
L134:
	;
	if base.Ui32(v636) <= base.Ui32(v569) {
		goto L145
	} else {
		goto L146
	}
L135:
	;
	v636 = v569
	v638 = v596
	goto L134
L136:
	;
	goto L137
L137:
	;
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	if v598 < int32(10) {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v636 = v569
	v638 = v596
	goto L134
L139:
	;
	goto L140
L140:
	;
	v601 = v598
	v605 = v569
	v607 = v596
	goto L141
L141:
	;
	v623 = v601 - int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v623
	v626 = v607 - int32(1)
	v628 = v605 + int32(4)
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 4)))
	if v629 != 0 {
		v636 = v628
		v638 = v626
		goto L134
	} else {
		goto L143
	}
L142:
	;
	v636 = v628
	v638 = v626
	goto L134
L143:
	;
	if int32(18) < v601 {
		v601 = v623
		v605 = v628
		v607 = v626
		goto L141
	} else {
		goto L144
	}
L144:
	;
	goto L142
L145:
	;
	v876 = v174
	goto L79
L146:
	;
	if v638 == int32(0) {
		goto L145
	} else {
		goto L147
	}
L147:
	;
	if base.Ui32(v638) < base.Ui32(int32(4)) {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	v725 = v708 & int32(7)
	if v725 != 0 {
		goto L156
	} else {
		goto L157
	}
L149:
	;
	v701 = v569
	v702 = v636
	v708 = v638
	goto L148
L150:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v636-v569) {
		goto L149
	} else {
		goto L151
	}
L151:
	;
	v664 = v638 & int32(-4)
	v666 = v664 << (uint(int32(2)) % 32)
	v672 = v569
	v673 = v636
	v674 = v664
	goto L152
L152:
	;
	v690 = int32(0)
	base.Simd_p_fx0(m, v673, v672)
	v694 = int32(16)
	v699 = v674 - int32(4)
	if v699 != 0 {
		v672 = v672 + v694
		v673 = v673 + v694
		v674 = v699
		goto L152
	} else {
		goto L154
	}
L153:
	;
	if v638 == v664 {
		goto L145
	} else {
		goto L155
	}
L154:
	;
	goto L153
L155:
	;
	v701 = v666 + v569
	v702 = v636 + v666
	v708 = v638 & int32(3)
	goto L148
L156:
	;
	v728 = v701
	v729 = v702
	v731 = v725
	goto L159
L157:
	;
	v757 = v701
	v758 = v702
	v764 = v708
	goto L158
L158:
	;
	if base.Ui32(v708-int32(1)) < base.Ui32(int32(7)) {
		goto L145
	} else {
		goto L162
	}
L159:
	;
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728)), 0, 4))) = v749
	v751 = int32(4)
	v752 = v729 + v751
	v754 = v728 + v751
	v756 = v731 - int32(1)
	if v756 != 0 {
		v728 = v754
		v729 = v752
		v731 = v756
		goto L159
	} else {
		goto L161
	}
L160:
	;
	v757 = v754
	v758 = v752
	v764 = v708 & int32(-8)
	goto L158
L161:
	;
	goto L160
L162:
	;
	v780 = v757
	v781 = v758
	v787 = v764
	goto L163
L163:
	;
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 0, 4))) = v801
	v803 = int32(4)
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781+v803)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780+v803)), 0, 4))) = v807
	v809 = int32(8)
	v813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781+v809)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780+v809)), 0, 4))) = v813
	v815 = int32(12)
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781+v815)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780+v815)), 0, 4))) = v819
	v821 = int32(16)
	v825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781+v821)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780+v821)), 0, 4))) = v825
	v827 = int32(20)
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781+v827)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780+v827)), 0, 4))) = v831
	v833 = int32(24)
	v837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781+v833)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780+v833)), 0, 4))) = v837
	v839 = int32(28)
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781+v839)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780+v839)), 0, 4))) = v843
	v845 = int32(32)
	v850 = v787 - v809
	if v850 != 0 {
		v780 = v780 + v845
		v781 = v781 + v845
		v787 = v850
		goto L163
	} else {
		goto L165
	}
L164:
	;
	goto L145
L165:
	;
	goto L164
L166:
	;
	v894 = v6 + int32(-8)
	v896 = int64(0)
	v901 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 1))))
	if v901 != 0 {
		goto L168
	} else {
		goto L169
	}
L167:
	;
	if int32(1) < v1014 {
		v1020 = v64
		goto L22
	} else {
		goto L204
	}
L168:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894)), 0, 8))) = int64(0)
	v1014 = int32(2)
	goto L167
L169:
	;
	goto L170
L170:
	;
	v905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	if v907 <= int32(0) {
		goto L172
	} else {
		goto L173
	}
L171:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894)), 0, 8))) = v946
	if v905 <= int32(0) {
		v1001 = v905
		goto L186
	} else {
		goto L187
	}
L172:
	;
	v946 = v896
	v947 = v906
	goto L171
L173:
	;
	goto L174
L174:
	;
	v912 = v907 + int32(9)
	v915 = v896
	v916 = v906
	goto L175
L175:
	;
	if base.Ui64(v915) <= base.Ui64(int64(18446744072)) {
		goto L178
	} else {
		goto L179
	}
L176:
	;
	v946 = v938
	v947 = v934
	goto L171
L177:
	;
	v934 = v916 + int32(4)
	v938 = base.I64_extend_i32_s(v932) + v915*int64(1000000000)
	v939 = int32(9)
	v940 = v912 - v939
	if v939 < v940 {
		v912 = v940
		v915 = v938
		v916 = v934
		goto L175
	} else {
		goto L185
	}
L178:
	;
	v922 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v916)), 0, 4)))
	v932 = v922
	goto L177
L179:
	;
	goto L180
L180:
	;
	if v915 == int64(18446744073) {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	v925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v916)), 0, 4)))
	if v925 < int32(709551616) {
		v932 = v925
		goto L177
	} else {
		goto L184
	}
L182:
	;
	goto L183
L183:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894)), 0, 8))) = int64(-1)
	v1014 = int32(2)
	goto L167
L184:
	;
	goto L183
L185:
	;
	goto L176
L186:
	;
	v1014 = base.B2i32(int32(0) < v1001)
	goto L167
L187:
	;
	v954 = v947
	v959 = v905
	goto L188
L188:
	;
	v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954)), 0, 4)))
	if v962 == int32(0) {
		goto L190
	} else {
		goto L191
	}
L189:
	;
	switch int32(1) {
	case 0:
		goto L196
	case 1:
		goto L197
	case 2:
		goto L195
	default:
		v1001 = v972
		goto L186
	}
L190:
	;
	v967 = int32(9)
	v970 = v959 - v967
	if v967 < v959 {
		v954 = v954 + int32(4)
		v959 = v970
		goto L188
	} else {
		goto L193
	}
L191:
	;
	v972 = v959
	goto L192
L192:
	;
	goto L189
L193:
	;
	v972 = v970
	goto L192
L194:
	;
	if v946 == int64(-1) {
		goto L201
	} else {
		goto L202
	}
L195:
	;
	if v962 == int32(0) {
		v1001 = v972
		goto L186
	} else {
		goto L200
	}
L196:
	;
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v947)), 0, 4)))
	if (int32(6)-base.I32_wrap_i64(v946)&int32(1))*int32(100000000) <= v979 {
		goto L194
	} else {
		goto L199
	}
L197:
	;
	v976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v947)), 0, 4)))
	if int32(499999999) < v976 {
		goto L194
	} else {
		goto L198
	}
L198:
	;
	v1001 = v972
	goto L186
L199:
	;
	v1001 = v972
	goto L186
L200:
	;
	goto L194
L201:
	;
	v1014 = int32(2)
	goto L167
L202:
	;
	goto L203
L203:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894)), 0, 8))) = v946 + int64(1)
	v1001 = v972
	goto L186
L204:
	;
	v1017 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = uint32(v1017)
	v1020 = int32(0)
	goto L22
}
func F__ZN16Protocol_discard12store_doubleEdj(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
	return int32(0)
}
func F__ZN16Query_arena_stmtC2EP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	v3 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16780264)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v9 == int32(5) {
		v32 = v3
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
		if v13 == int32(3) {
			v32 = v3
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
			if v16 == v17 {
				v32 = v3
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v16
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v20
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v22
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v24
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v26
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v28
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
				v32 = v30
			}
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v32
	return l0
}
func F__ZN16Transparent_file9get_valueEy(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int64
	_ = v6
	var v8 int64
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int64
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	v3 = int32(0)
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	if base.Ui64(l1) < base.Ui64(v6) {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v18 = int32(0)
		v20 = F_my_seek(m, v17, l1, v18, v18)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v28 = F_my_read(m, v24, v25, v26, int32(0))
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				if v28 == int32(-1) {
					v40 = v3
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = l1
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = l1 + base.I64_extend_i32_u(v28)
					if v28 == int32(0) {
						v40 = v3
					} else {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v39 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
						v40 = v39
					}
				}
				return base.I32_extend8_s(v40)
			}
		}
	} else {
		v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
		if base.Ui64(v8) <= base.Ui64(l1) {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v18 = int32(0)
			v20 = F_my_seek(m, v17, l1, v18, v18)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v28 = F_my_read(m, v24, v25, v26, int32(0))
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return int32(0)
				} else {
					if v28 == int32(-1) {
						v40 = v3
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = l1
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = l1 + base.I64_extend_i32_u(v28)
						if v28 == int32(0) {
							v40 = v3
						} else {
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v39 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
							v40 = v39
						}
					}
					return base.I32_extend8_s(v40)
				}
			}
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+base.I32_wrap_i64(l1-v6))), 0, 1))))
			return base.I32_extend8_s(v14)
		}
	}
}
func F__ZN17Gis_multi_polygon18init_from_opresultEP6StringPKcj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v85 int32
	_ = v85
	v5 = int32(0)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v11 = int32(4)
	v12 = l1 + v11
	v15 = F__ZN13Binary_string7reserveEmm(m, v12, v11, int32(512))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v85
L2:
	;
	return int32(0)
L3:
	;
	if v15 != 0 {
		v85 = v5
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v20)), 0, 4))) = int32(0)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v24 + int32(4)
	if l3 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v28 = l2
	v31 = l3
	v32 = v5
	goto L8
L6:
	;
	v66 = l2
	v70 = v5
	goto L7
L7:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+v10)), 0, 4))) = v70
	v85 = v66 - l2
	goto L1
L8:
	;
	v39 = F__ZN13Binary_string7reserveEmm(m, v12, int32(5), int32(512))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L2
	} else {
		goto L10
	}
L9:
	;
	v66 = v64
	v70 = v63
	goto L7
L10:
	;
	if v39 != 0 {
		v85 = v5
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v42 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v41 + v42
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v45)), 0, 1))) = uint8(v42)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+v50)), 0, 4))) = int32(3)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v54 + int32(4)
	v58 = F__ZN11Gis_polygon18init_from_opresultEP6StringPKcj(m, l1, l1, v28, v31)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L2
	} else {
		goto L12
	}
L12:
	;
	if v58 == int32(0) {
		v85 = v5
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v63 = v32 + int32(1)
	v64 = v28 + v58
	v65 = v31 - v58
	if v65 != 0 {
		v28 = v64
		v31 = v65
		v32 = v63
		goto L8
	} else {
		goto L14
	}
L14:
	;
	goto L9
}
func F__ZN17Opt_trace_context13delete_tracesEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int64
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v64 int64
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v6 = m.G0
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if v12 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
	if v13 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v67 = int32(0)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v72 = v70 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v72
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v76 = (v72 - v67) * v75
	if v76 != 0 {
		goto L38
	} else {
		goto L39
	}
L9:
	;
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 124, 1))))
	if v14 == int32(1) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 1))))
	if v40 == int32(1) {
		goto L25
	} else {
		goto L26
	}
L12:
	;
	v17 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 124, 1))) = uint8(v17)
	goto L15
L13:
	;
	goto L14
L14:
	;
	if v13 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L15:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 108, 4)))
	F_my_free(m, v19)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L14
L17:
	;
	m.ExcPending = 0
	m.G0 = v6
	F__ZSt9terminatev(m)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L16
L19:
	;
	return
L20:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L21:
	;
	goto L11
L22:
	;
	F_dlfree(m, v13)
	mBase = m.M
	goto L21
L23:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v31 == int32(0) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v35 = F_malloc_usable_size(m, v13)
	mBase = m.M
	v38 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v35))
	goto L22
L25:
	;
	v43 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 1))) = uint8(v43)
	goto L28
L26:
	;
	goto L27
L27:
	;
	if v12 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L28:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	F_my_free(m, v45)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L27
L30:
	;
	m.ExcPending = 0
	m.G0 = v6
	F__ZSt9terminatev(m)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L19
	} else {
		goto L32
	}
L31:
	;
	goto L29
L32:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L33:
	;
	goto L8
L34:
	;
	F_dlfree(m, v12)
	mBase = m.M
	goto L33
L35:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v57 == int32(0) {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v61 = F_malloc_usable_size(m, v12)
	mBase = m.M
	v64 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v61))
	goto L34
L37:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v83 != 0 {
		goto L4
	} else {
		goto L41
	}
L38:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v79 = v77 + v67*v75
	base.MemoryCopy(m, v79, v79+v75, v76)
	goto L40
L39:
	;
	goto L40
L40:
	;
	goto L37
L41:
	;
	goto L5
}
func F__ZN17QUICK_SELECT_DESCC2EP18QUICK_RANGE_SELECTj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v16 int32
	_ = v16
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v20 int32
	_ = v20
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v26 int32
	_ = v26
	var v37 int64
	_ = v37
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16755104)
	v12 = int32(4)
	base.Simd_p_fx113(m, l1, l0)
	v16 = int32(20)
	v17, v17__h = base.Simd_p_v128_load(m, l1, v16)
	base.Simd_p_v128_store(m, l0, v16, v17, v17__h)
	v20 = int32(36)
	base.Simd_p_fx958(m, l1, l0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16755188)
	v26 = int32(52)
	base.MemoryCopy(m, l0+v26, l1+v26, int32(156))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16755552)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4))) = l2
	v37 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 8))) = v37
	v40 = l0 + int32(208)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = int32(18584248)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 8))) = v37
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v48 | int32(64)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v52 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v53 = m.G0
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v60 = v56
	v62 = v52 << (uint(int32(2)) % 32)
	goto L4
L2:
	;
	v103 = v40
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4))) = v103
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = v109
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4))) = v109
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
	if v112 != 0 {
		goto L20
	} else {
		goto L21
	}
L4:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	goto L6
L5:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	v103 = v98
	goto L3
L6:
	;
	v67 = m.G1
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(372))), 0, 4)))
	goto L9
L7:
	;
	if v72 != 0 {
		goto L13
	} else {
		goto L14
	}
L8:
	;
	m.ExcPending = 0
	m.G0 = v53
	F__ZSt9terminatev(m)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v72 = F_thd_alloc(m, v70, int32(8))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	goto L7
L11:
	;
	return int32(0)
L12:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L13:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4))) = v66
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = v82
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
	if v40 == v85 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	v94 = int32(4)
	v97 = v62 - v94
	if v97 != 0 {
		v60 = v60 + v94
		v62 = v97
		goto L4
	} else {
		goto L19
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v72
	goto L18
L17:
	;
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = v72
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = v89 + int32(1)
	goto L15
L19:
	;
	goto L5
L20:
	;
	v115 = v109
	v116 = v112
	goto L23
L21:
	;
	goto L22
L22:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = v155
	v157 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 1))) = uint8(v157)
	return l0
L23:
	;
	v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 12, 2))))
	if v122&int32(32) == int32(0) {
		v140 = v115
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L22
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4))) = v140
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = v142
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4))) = v142
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
	if v145 != 0 {
		v115 = v142
		v116 = v145
		goto L23
	} else {
		goto L28
	}
L26:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 112, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+v129*int32(120))), 12, 4)))
	v134 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 10, 2))))
	if v133 == v134 {
		v140 = v115
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v137 = v122 & int32(65503)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 12, 2))) = uint16(v137)
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	v140 = v139
	goto L25
L28:
	;
	goto L24
}
func F__ZN17cmp_item_datetime11store_valueEP4Item(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	v3 = m.G1
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+int32(372))), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 336, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32, int32) int64)(m, l1, v6)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v9
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v12)
		return
	}
}
func F__ZN17cmp_item_datetime3cmpEP4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v7 = m.G1
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(372))), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 336, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32, int32) int64)(m, l1, v10)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
		if v18 != 0 {
			v23 = int32(-1)
		} else {
			v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
			if v21 != 0 {
				v22 = int32(-1)
			} else {
				v22 = base.B2i32(v6 != v13)
			}
			v23 = v22
		}
		return v23
	}
}
func F__ZN17group_commit_lock7releaseEy(m *base.Module, l0 int32, l1 int64) int64 {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	var v3 int32
	_ = v3
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int64
	_ = v24
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v57 int64
	_ = v57
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int64
	_ = v85
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v121 int64
	_ = v121
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v154 int64
	_ = v154
	var v159 int64
	_ = v159
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v218 int32
	_ = v218
	var v219, v219__h uint64
	_, _ = v219, v219__h
	var v222 int32
	_ = v222
	var v227, v227__h uint64
	_, _ = v227, v227__h
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v250 int64
	_ = v250
	var v252 int32
	_ = v252
	var v256 int64
	_ = v256
	var v258 int32
	_ = v258
	var v262 int64
	_ = v262
	var v264 int32
	_ = v264
	var v268 int64
	_ = v268
	var v270 int32
	_ = v270
	var v274 int64
	_ = v274
	var v276 int32
	_ = v276
	var v280 int64
	_ = v280
	var v282 int32
	_ = v282
	var v286 int64
	_ = v286
	var v288 int32
	_ = v288
	var v292 int64
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v302 int32
	_ = v302
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v325 int32
	_ = v325
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v347 int32
	_ = v347
	var v351 int64
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v379 int64
	_ = v379
	var v381 int32
	_ = v381
	var v382 int64
	_ = v382
	var v383 int32
	_ = v383
	var v391 int32
	_ = v391
	var v403 int32
	_ = v403
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v447 int32
	_ = v447
	var v455 int32
	_ = v455
	var v456 int64
	_ = v456
	var v460 int32
	_ = v460
	v2 = l1
	v3 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(7600)
	m.G0 = v15
	F__ZNSt3__25mutex4lockEv(m, l0)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int64(0)
L2:
	;
	v21 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))) = uint8(v21)
	goto L3
L3:
	;
	v24 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(24), 8)))))
	if base.Ui64(v2) < base.Ui64(v24) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v455 = int32(m.ExcTag)
	v456 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	if v447 != 0 {
		goto L104
	} else {
		goto L105
	}
L6:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8893372), int32(8705802), int32(294))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		v447 = int32(1)
		goto L5
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(24), 8))), uint64(v2))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v38 = v35
	v42 = v3
	goto L11
L9:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L10:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v106 == v107 {
		v128 = v106
		goto L36
	} else {
		goto L37
	}
L11:
	;
	if v38 == v34 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v74 = v49
	v76 = int32(0)
	v79 = v3
	goto L25
L13:
	;
	goto L12
L14:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v49 != 0 {
		goto L13
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 8)))
	if base.Ui64(v50) <= base.Ui64(v2) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v101 = v3
	goto L10
L18:
	;
	if base.Ui32(v42) <= base.Ui32(int32(949)) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	v38 = v38 + int32(16)
	goto L11
L21:
	;
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v42<<(uint(int32(3))%32))), 0, 8))) = v57
	v38 = v38 + int32(16)
	v42 = v42 + int32(1)
	goto L11
L22:
	;
	goto L23
L23:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
	m.T0[v65].(func(*base.Module, int32))(m, v64)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		v447 = int32(1)
		goto L5
	} else {
		goto L24
	}
L24:
	;
	goto L20
L25:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 84, 4)))
	v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8)))
	if base.Ui64(v2) < base.Ui64(v85) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	v101 = v93
	goto L10
L27:
	;
	if v84 != 0 {
		v74 = v84
		v76 = v92
		v79 = v93
		goto L25
	} else {
		goto L35
	}
L28:
	;
	v92 = v74
	v93 = v79
	goto L27
L29:
	;
	goto L30
L30:
	;
	if v76 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 84, 4))) = v79
	v92 = v76
	v93 = v74
	goto L27
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v84
	goto L31
L33:
	;
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 84, 4))) = v84
	goto L31
L35:
	;
	goto L26
L36:
	;
	if v128 == v107 {
		v171 = v128
		v173 = v106
		v174 = v107
		goto L42
	} else {
		goto L43
	}
L37:
	;
	v111 = v106
	goto L38
L38:
	;
	v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 8)))
	if base.Ui64(v121) <= base.Ui64(v2) {
		v128 = v111
		goto L36
	} else {
		goto L40
	}
L39:
	;
	v128 = v124
	goto L36
L40:
	;
	v124 = v111 + int32(16)
	if v124 != v107 {
		v111 = v124
		goto L38
	} else {
		goto L41
	}
L41:
	;
	goto L39
L42:
	;
	if v171 != v174 {
		goto L51
	} else {
		goto L52
	}
L43:
	;
	v140 = v128 + int32(16)
	if v140 == v107 {
		v171 = v128
		v173 = v106
		v174 = v107
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v144 = v128
	v145 = v140
	goto L45
L45:
	;
	v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 8)))
	if base.Ui64(v2) < base.Ui64(v154) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v171 = v163
	v173 = v167
	v174 = v168
	goto L42
L47:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 8))) = v154
	v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+int32(8))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 8))) = v159
	v163 = v144 + int32(16)
	goto L49
L48:
	;
	v163 = v144
	goto L49
L49:
	;
	v165 = v145 + int32(16)
	if v165 != v107 {
		v144 = v163
		v145 = v165
		goto L45
	} else {
		goto L50
	}
L50:
	;
	goto L46
L51:
	;
	v183 = v171 + (v174 - v171)
	if v174 == v183 {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	v331 = v173
	v332 = v174
	goto L53
L53:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v331 == v332 {
		goto L76
	} else {
		goto L77
	}
L54:
	;
	v325 = v171 + (v315 - v171)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v325
	v331 = v316
	v332 = v325
	goto L53
L55:
	;
	v315 = v171
	v316 = v173
	goto L54
L56:
	;
	goto L57
L57:
	;
	v185 = int32(8)
	v186 = v174 - v185
	v189 = v171 - v185
	if base.B2i32(base.Ui32(v171) < base.Ui32(v186))&base.B2i32(base.Ui32(v183) < base.Ui32(v189)) != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v315 = v302
	v316 = v311
	goto L54
L59:
	;
	v241 = v171
	v242 = v174
	goto L67
L60:
	;
	v194 = v174 + int32(8)
	if base.B2i32(base.Ui32(v171) < base.Ui32(v183))&base.B2i32(base.Ui32(v194) < base.Ui32(v189)) != 0 {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v198 = v171 + int32(8)
	if base.B2i32(base.Ui32(v198) < base.Ui32(v186))&base.B2i32(base.Ui32(v183) < base.Ui32(v171)) != 0 {
		goto L59
	} else {
		goto L62
	}
L62:
	;
	if base.B2i32(base.Ui32(v198) < base.Ui32(v183))&base.B2i32(base.Ui32(v194) < base.Ui32(v171)) != 0 {
		goto L59
	} else {
		goto L63
	}
L63:
	;
	v209 = v183
	v210 = v171
	v211 = int32(268435456)
	goto L64
L64:
	;
	v218 = int32(0)
	base.Simd_p_fx0(m, v209, v210)
	v222 = int32(16)
	base.Simd_p_fx858(m, v209, v210)
	v230 = int32(32)
	v235 = v211 - int32(2)
	if v235 != 0 {
		v209 = v209 + v230
		v210 = v210 + v230
		v211 = v235
		goto L64
	} else {
		goto L66
	}
L65:
	;
	v302 = v171
	goto L58
L66:
	;
	goto L65
L67:
	;
	v250 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 8))) = v250
	v252 = int32(8)
	v256 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v252)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v252)), 0, 8))) = v256
	v258 = int32(16)
	v262 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v258)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v258)), 0, 8))) = v262
	v264 = int32(24)
	v268 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v264)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v264)), 0, 8))) = v268
	v270 = int32(32)
	v274 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v270)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v270)), 0, 8))) = v274
	v276 = int32(40)
	v280 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v276)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v276)), 0, 8))) = v280
	v282 = int32(48)
	v286 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v282)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v282)), 0, 8))) = v286
	v288 = int32(56)
	v292 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v288)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v288)), 0, 8))) = v292
	v294 = int32(-64)
	v295 = v241 - v294
	v297 = v242 - v294
	if v297 != v174 {
		v241 = v295
		v242 = v297
		goto L67
	} else {
		goto L69
	}
L68:
	;
	v302 = v295
	goto L58
L69:
	;
	goto L68
L70:
	;
	v391 = int32(0)
	goto L91
L71:
	;
	F__ZNSt3__25mutex6unlockEv(m, v376)
	mBase = m.M
	v381 = m.ExcPending
	if v381 != 0 {
		v447 = v377
		goto L5
	} else {
		goto L90
	}
L72:
	;
	v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 88, 1))))
	if v358 != int32(1) {
		goto L85
	} else {
		goto L86
	}
L73:
	;
	v353 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 88, 1))) = uint8(v353)
	F__ZNSt3__25mutex6unlockEv(m, l0)
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		v447 = v331
		goto L5
	} else {
		goto L84
	}
L74:
	;
	if v101 != 0 {
		v352 = v101
		goto L73
	} else {
		goto L83
	}
L75:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v347
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 84, 4))) = v101
	v352 = v339
	goto L73
L76:
	;
	if v339 != 0 {
		goto L75
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	if v339 == int32(0) {
		goto L74
	} else {
		goto L82
	}
L79:
	;
	F__ZNSt3__25mutex6unlockEv(m, l0)
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		v447 = v331
		goto L5
	} else {
		goto L80
	}
L80:
	;
	if v101 != 0 {
		v357 = v101
		goto L72
	} else {
		goto L81
	}
L81:
	;
	v382 = int64(0)
	v383 = int32(0)
	goto L70
L82:
	;
	goto L75
L83:
	;
	v351 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 8)))
	v375 = int32(0)
	v376 = l0
	v377 = v331
	v379 = v351
	goto L71
L84:
	;
	v357 = v352
	goto L72
L85:
	;
	v382 = int64(0)
	v383 = v357
	goto L70
L86:
	;
	goto L87
L87:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 84, 4)))
	v363 = int32(0)
	v365 = v357 + int32(8)
	F__ZNSt3__25mutex4lockEv(m, v365)
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		v447 = v363
		goto L5
	} else {
		goto L88
	}
L88:
	;
	v368 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 80, 1))) = uint8(v368)
	F__ZNSt3__218condition_variable10notify_oneEv(m, v357+int32(32))
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		v447 = v363
		goto L5
	} else {
		goto L89
	}
L89:
	;
	v375 = v362
	v376 = v365
	v377 = v363
	v379 = int64(0)
	goto L71
L90:
	;
	v382 = v379
	v383 = v375
	goto L70
L91:
	;
	if base.Ui32(v42) <= base.Ui32(v391) {
		goto L94
	} else {
		goto L95
	}
L92:
	;
	m.G0 = v15 + int32(7600)
	return v382
L93:
	;
	goto L92
L94:
	;
	v403 = v383
	goto L97
L95:
	;
	goto L96
L96:
	;
	v432 = v15 + v391<<(uint(int32(3))%32)
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 4, 4)))
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 4)))
	m.T0[v434].(func(*base.Module, int32))(m, v433)
	mBase = m.M
	v436 = m.ExcPending
	if v436 != 0 {
		v447 = int32(0)
		goto L5
	} else {
		goto L103
	}
L97:
	;
	if v403 == int32(0) {
		goto L93
	} else {
		goto L99
	}
L99:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 84, 4)))
	v416 = int32(0)
	v418 = v403 + int32(8)
	F__ZNSt3__25mutex4lockEv(m, v418)
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		v447 = v416
		goto L5
	} else {
		goto L100
	}
L100:
	;
	v421 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 80, 1))) = uint8(v421)
	F__ZNSt3__218condition_variable10notify_oneEv(m, v403+int32(32))
	mBase = m.M
	v426 = m.ExcPending
	if v426 != 0 {
		v447 = v416
		goto L5
	} else {
		goto L101
	}
L101:
	;
	F__ZNSt3__25mutex6unlockEv(m, v418)
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		v447 = v416
		goto L5
	} else {
		goto L102
	}
L102:
	;
	v403 = v415
	goto L97
L103:
	;
	v391 = v391 + int32(1)
	goto L91
L104:
	;
	F__ZNSt3__25mutex6unlockEv(m, l0)
	mBase = m.M
	v460 = m.ExcPending
	if v460 != 0 {
		goto L1
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	{
		m.ExcTag = uint32(v455)
		m.ExcVals[0] = uint64(v456)
		m.ExcPending = 1
	}
	goto L1
L107:
	;
	goto L106
}
func F__ZN17ibb_file_oob_refs11oob_ref_decEyP7LF_PINSb(m *base.Module, l0 int64, l1 int32, l2 int32) int64 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int64
	_ = v22
	var v24 int64
	_ = v24
	var v26 int64
	_ = v26
	var v27 int64
	_ = v27
	var v29 int64
	_ = v29
	var v32 int64
	_ = v32
	var v33 int32
	_ = v33
	var v38 int64
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int64
	_ = v56
	var v57 int32
	_ = v57
	var v64 int64
	_ = v64
	var v65 int64
	_ = v65
	var v68 int64
	_ = v68
	var v78 int64
	_ = v78
	var v82 int64
	_ = v82
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v96 int64
	_ = v96
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = l0
	v15 = F_lf_hash_search(m, int32(27587432), l1, v10, int32(8))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return v96
L2:
	;
	return int64(0)
L3:
	;
	if v15 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v96 = int64(-1)
	goto L1
L5:
	;
	goto L6
L6:
	;
	v22 = int64(1)
	v24 = base.AtomicRmwSub64(m, v15, int32(8), v22)
	v26 = v24 - v22
	if l2 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v27 = int64(1)
	v29 = base.AtomicRmwSub64(m, v15, int32(16), v27)
	v32 = v29 - v27
	goto L9
L8:
	;
	v32 = v26
	goto L9
L9:
	;
	v33 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(8), 4))), uint32(v33))
	if v26 != int64(0) {
		v96 = v32
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v38
	v41 = int32(8)
	v44 = F_lf_hash_search(m, int32(27587432), l1, v10+v41, v41)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L2
	} else {
		goto L11
	}
L11:
	;
	if v44 == int32(0) {
		v96 = v32
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v52 = v44
	goto L13
L13:
	;
	v55 = int32(8)
	v56 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v52, int32(8), 8)))))
	v57 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(8), 4))), uint32(v57))
	if v56 != int64(0) {
		v96 = v32
		goto L1
	} else {
		goto L15
	}
L14:
	;
	v96 = v32
	goto L1
L15:
	;
	v64 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587336), int32(0), 8)))))
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
	if base.Ui64(v64) <= base.Ui64(v65) {
		v96 = v32
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v68 = v65 + int64(1)
	goto L17
L17:
	;
	v78 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587552), int32(0), 8)))))
	if v65 == v78 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v68
	v86 = int32(8)
	v89 = F_lf_hash_search(m, int32(27587432), l1, v10+v86, v86)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L2
	} else {
		goto L23
	}
L19:
	;
	v82 = base.AtomicRmwCmpxchg64(m, int32(27587432), int32(120), v65, v68)
	if v82 != v65 {
		goto L17
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	goto L18
L22:
	;
	goto L21
L23:
	;
	if v89 != 0 {
		v52 = v89
		goto L13
	} else {
		goto L24
	}
L24:
	;
	goto L14
}
func F__ZN17ibb_file_oob_refs22update_earliest_xa_refEyP7LF_PINS(m *base.Module, l0 int64, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int64
	_ = v13
	var v17 int64
	_ = v17
	var v19 int64
	_ = v19
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int64
	_ = v34
	var v35 int32
	_ = v35
	var v41 int64
	_ = v41
	var v43 int64
	_ = v43
	var v46 int64
	_ = v46
	var v51 int64
	_ = v51
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v13 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587560), int32(0), 8)))))
	if base.Ui64(l0) <= base.Ui64(v13) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v17 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587336), int32(0), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = l0
	v19 = int64(-1)
	if base.Ui64(v17) < base.Ui64(l0) {
		v51 = v19
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	m.G0 = v9 + int32(16)
	return
L4:
	;
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587560), int32(0), 8))), uint64(v51))
	goto L3
L5:
	;
	goto L6
L6:
	;
	v28 = int32(8)
	v31 = F_lf_hash_search(m, int32(27587432), l1, v9+v28, v28)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8)))
	v51 = v46
	goto L4
L8:
	;
	goto L7
L9:
	;
	return
L10:
	;
	if v31 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v34 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v31, int32(16), 8)))))
	v35 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(8), 4))), uint32(v35))
	if v34 != int64(0) {
		goto L8
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8)))
	v43 = v41 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = v43
	if base.Ui64(v43) <= base.Ui64(v17) {
		goto L6
	} else {
		goto L15
	}
L14:
	;
	goto L13
L15:
	;
	v51 = v19
	goto L4
}
func F__ZN18Explain_basic_join13print_explainEP13Explain_queryP18select_result_sinkhb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	v6 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v7 == v6 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v14 = int32(0)
	v18 = v6
	goto L5
L4:
	;
	return int32(1)
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v14)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v24 = int32(0)
	v26 = F__ZN20Explain_table_access13print_explainEP18select_result_sinkhbjPKcbb(m, v21, l2, l3, l4, v22, int32(8788224), v24, v24)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	return int32(0)
L7:
	;
	return int32(0)
L8:
	;
	if v26 != 0 {
		goto L4
	} else {
		goto L9
	}
L9:
	;
	v33 = v18 + int32(1)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if base.Ui32(v33) < base.Ui32(v34) {
		v14 = v14 + int32(4)
		v18 = v33
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
}
func F__ZN18Explain_basic_join26print_explain_json_internsEP13Explain_queryP11Json_writerb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 float64
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int64
	_ = v108
	var v111 int64
	_ = v111
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int64
	_ = v119
	var v122 int64
	_ = v122
	var v125 int64
	_ = v125
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int64
	_ = v136
	var v140 int64
	_ = v140
	var v146 float64
	_ = v146
	var v148 int32
	_ = v148
	var v150 float64
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 float64
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v192 int32
	_ = v192
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int64
	_ = v242
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int64
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v291 int64
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v301 int32
	_ = v301
	var v327 int32
	_ = v327
	var v352 int32
	_ = v352
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v431 int32
	_ = v431
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v518 int32
	_ = v518
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v541 int32
	_ = v541
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v576 int32
	_ = v576
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v603 int64
	_ = v603
	var v606 int32
	_ = v606
	var v609 int32
	_ = v609
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v619 int32
	_ = v619
	var v621 int32
	_ = v621
	var v624 int32
	_ = v624
	var v626 int32
	_ = v626
	var v628 int32
	_ = v628
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v663 int32
	_ = v663
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v686 int32
	_ = v686
	var v687 int32
	_ = v687
	var v693 int32
	_ = v693
	var v711 int32
	_ = v711
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v723 int32
	_ = v723
	var v743 int32
	_ = v743
	var v751 int32
	_ = v751
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v759 int32
	_ = v759
	var v761 int32
	_ = v761
	var v763 int32
	_ = v763
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v770 int32
	_ = v770
	var v771 int32
	_ = v771
	var v777 int32
	_ = v777
	var v795 int32
	_ = v795
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v800 int32
	_ = v800
	var v824 int32
	_ = v824
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v832 int32
	_ = v832
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v836 int64
	_ = v836
	var v838 int32
	_ = v838
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v842 float64
	_ = v842
	var v846 int32
	_ = v846
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v854 int32
	_ = v854
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v859 int64
	_ = v859
	var v861 int32
	_ = v861
	var v863 int32
	_ = v863
	var v864 int32
	_ = v864
	var v865 int32
	_ = v865
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v874 float64
	_ = v874
	var v876 int32
	_ = v876
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	var v880 int32
	_ = v880
	var v881 int32
	_ = v881
	var v884 int32
	_ = v884
	var v886 int32
	_ = v886
	var v887 int32
	_ = v887
	var v888 int32
	_ = v888
	var v889 int64
	_ = v889
	var v894 int64
	_ = v894
	var v898 int32
	_ = v898
	var v902 int32
	_ = v902
	var v905 float64
	_ = v905
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v911 float64
	_ = v911
	var v913 int32
	_ = v913
	var v916 int64
	_ = v916
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v921 int32
	_ = v921
	var v922 int32
	_ = v922
	var v925 int64
	_ = v925
	var v928 int32
	_ = v928
	var v929 int32
	_ = v929
	var v931 int32
	_ = v931
	var v934 int32
	_ = v934
	var v938 int32
	_ = v938
	var v939 int32
	_ = v939
	var v940 int64
	_ = v940
	var v942 int32
	_ = v942
	var v945 int64
	_ = v945
	var v946 int32
	_ = v946
	var v949 int32
	_ = v949
	var v952 int32
	_ = v952
	var v955 int64
	_ = v955
	var v960 int32
	_ = v960
	var v963 int32
	_ = v963
	var v964 int32
	_ = v964
	var v970 float64
	_ = v970
	var v972 int32
	_ = v972
	var v974 int32
	_ = v974
	var v975 int32
	_ = v975
	var v981 float64
	_ = v981
	var v982 float64
	_ = v982
	var v984 int32
	_ = v984
	var v987 float64
	_ = v987
	var v988 int32
	_ = v988
	var v989 float64
	_ = v989
	var v991 int32
	_ = v991
	var v993 int32
	_ = v993
	var v994 int32
	_ = v994
	var v995 int32
	_ = v995
	var v996 int64
	_ = v996
	var v999 int64
	_ = v999
	var v1004 int32
	_ = v1004
	var v1006 int32
	_ = v1006
	var v1007 int64
	_ = v1007
	var v1010 int64
	_ = v1010
	var v1015 int32
	_ = v1015
	var v1017 int32
	_ = v1017
	var v1021 float64
	_ = v1021
	var v1022 int32
	_ = v1022
	var v1023 float64
	_ = v1023
	var v1025 int32
	_ = v1025
	var v1026 float64
	_ = v1026
	var v1030 int32
	_ = v1030
	var v1031 int32
	_ = v1031
	var v1032 float64
	_ = v1032
	var v1034 int32
	_ = v1034
	var v1035 int64
	_ = v1035
	var v1038 int64
	_ = v1038
	var v1043 int64
	_ = v1043
	var v1044 float64
	_ = v1044
	var v1045 float64
	_ = v1045
	var v1046 int32
	_ = v1046
	var v1047 int32
	_ = v1047
	var v1048 int64
	_ = v1048
	var v1054 float64
	_ = v1054
	var v1056 int32
	_ = v1056
	var v1057 int32
	_ = v1057
	var v1059 int32
	_ = v1059
	var v1061 int32
	_ = v1061
	var v1062 int32
	_ = v1062
	var v1063 int64
	_ = v1063
	var v1068 int64
	_ = v1068
	var v1072 int32
	_ = v1072
	var v1074 float64
	_ = v1074
	var v1076 int32
	_ = v1076
	var v1078 int32
	_ = v1078
	var v1080 float64
	_ = v1080
	var v1082 int32
	_ = v1082
	var v1086 int32
	_ = v1086
	var v1087 int32
	_ = v1087
	var v1088 float64
	_ = v1088
	var v1090 int32
	_ = v1090
	var v1091 int32
	_ = v1091
	var v1094 int32
	_ = v1094
	var v1095 int64
	_ = v1095
	var v1098 int32
	_ = v1098
	var v1099 int64
	_ = v1099
	var v1103 int64
	_ = v1103
	var v1109 int64
	_ = v1109
	var v1112 int32
	_ = v1112
	var v1113 int64
	_ = v1113
	var v1117 int64
	_ = v1117
	var v1124 float64
	_ = v1124
	var v1125 int32
	_ = v1125
	var v1126 int64
	_ = v1126
	var v1128 int64
	_ = v1128
	var v1132 int64
	_ = v1132
	var v1135 int64
	_ = v1135
	var v1140 float64
	_ = v1140
	var v1147 float64
	_ = v1147
	var v1149 int32
	_ = v1149
	var v1150 int32
	_ = v1150
	var v1153 int32
	_ = v1153
	var v1155 int32
	_ = v1155
	var v1156 int32
	_ = v1156
	var v1159 float64
	_ = v1159
	var v1162 int32
	_ = v1162
	var v1167 int32
	_ = v1167
	var v1168 int32
	_ = v1168
	var v1169 int32
	_ = v1169
	var v1170 int32
	_ = v1170
	var v1171 int32
	_ = v1171
	var v1173 int32
	_ = v1173
	var v1176 int32
	_ = v1176
	var v1179 int32
	_ = v1179
	var v1182 int32
	_ = v1182
	var v1185 int64
	_ = v1185
	var v1189 int64
	_ = v1189
	var v1195 float64
	_ = v1195
	var v1197 int32
	_ = v1197
	var v1198 int32
	_ = v1198
	var v1200 int32
	_ = v1200
	var v1207 int32
	_ = v1207
	var v1208 int32
	_ = v1208
	var v1210 int32
	_ = v1210
	var v1212 int32
	_ = v1212
	var v1213 int32
	_ = v1213
	var v1215 int32
	_ = v1215
	var v1219 int32
	_ = v1219
	var v1220 int32
	_ = v1220
	var v1222 int32
	_ = v1222
	var v1224 int32
	_ = v1224
	var v1231 int32
	_ = v1231
	var v1249 int32
	_ = v1249
	var v1251 int32
	_ = v1251
	var v1253 int32
	_ = v1253
	var v1254 int32
	_ = v1254
	var v1256 int32
	_ = v1256
	var v1257 int32
	_ = v1257
	var v1261 int32
	_ = v1261
	var v1263 int32
	_ = v1263
	var v1264 int32
	_ = v1264
	var v1267 int32
	_ = v1267
	var v1268 int32
	_ = v1268
	var v1270 int32
	_ = v1270
	var v1272 int32
	_ = v1272
	var v1273 int32
	_ = v1273
	var v1274 int64
	_ = v1274
	var v1276 int32
	_ = v1276
	var v1278 int32
	_ = v1278
	var v1279 int32
	_ = v1279
	var v1280 int32
	_ = v1280
	var v1282 int32
	_ = v1282
	var v1283 int32
	_ = v1283
	var v1285 int32
	_ = v1285
	var v1286 int32
	_ = v1286
	var v1290 int32
	_ = v1290
	var v1291 int32
	_ = v1291
	var v1293 int32
	_ = v1293
	var v1294 int32
	_ = v1294
	var v1295 int32
	_ = v1295
	var v1297 int32
	_ = v1297
	var v1301 int32
	_ = v1301
	var v1302 int32
	_ = v1302
	var v1303 int64
	_ = v1303
	var v1305 int32
	_ = v1305
	var v1307 int32
	_ = v1307
	var v1308 int32
	_ = v1308
	var v1309 int64
	_ = v1309
	var v1312 int64
	_ = v1312
	var v1316 int32
	_ = v1316
	var v1320 int32
	_ = v1320
	var v1324 int32
	_ = v1324
	var v1325 int32
	_ = v1325
	var v1328 int32
	_ = v1328
	var v1330 int32
	_ = v1330
	var v1331 int32
	_ = v1331
	var v1334 int32
	_ = v1334
	var v1336 int32
	_ = v1336
	var v1337 int32
	_ = v1337
	var v1340 int32
	_ = v1340
	var v1342 int32
	_ = v1342
	var v1343 int32
	_ = v1343
	var v1346 int32
	_ = v1346
	var v1348 int32
	_ = v1348
	var v1349 int32
	_ = v1349
	var v1352 int32
	_ = v1352
	var v1354 int32
	_ = v1354
	var v1355 int32
	_ = v1355
	var v1358 int32
	_ = v1358
	var v1360 int32
	_ = v1360
	var v1361 int32
	_ = v1361
	var v1364 int32
	_ = v1364
	var v1366 int32
	_ = v1366
	var v1367 int32
	_ = v1367
	var v1371 int32
	_ = v1371
	var v1373 int32
	_ = v1373
	var v1374 int32
	_ = v1374
	var v1377 int32
	_ = v1377
	var v1379 int32
	_ = v1379
	var v1380 int32
	_ = v1380
	var v1384 int32
	_ = v1384
	var v1386 int32
	_ = v1386
	var v1387 int32
	_ = v1387
	var v1388 int32
	_ = v1388
	var v1393 int32
	_ = v1393
	var v1396 int32
	_ = v1396
	var v1398 int32
	_ = v1398
	var v1399 int32
	_ = v1399
	var v1402 int32
	_ = v1402
	var v1404 int32
	_ = v1404
	var v1405 int32
	_ = v1405
	var v1408 int32
	_ = v1408
	var v1410 int32
	_ = v1410
	var v1411 int32
	_ = v1411
	var v1414 int32
	_ = v1414
	var v1416 int32
	_ = v1416
	var v1417 int32
	_ = v1417
	var v1420 int32
	_ = v1420
	var v1422 int32
	_ = v1422
	var v1423 int32
	_ = v1423
	var v1426 int32
	_ = v1426
	var v1428 int32
	_ = v1428
	var v1429 int32
	_ = v1429
	var v1432 int32
	_ = v1432
	var v1434 int32
	_ = v1434
	var v1435 int32
	_ = v1435
	var v1438 int32
	_ = v1438
	var v1441 int64
	_ = v1441
	var v1447 float64
	_ = v1447
	var v1449 int32
	_ = v1449
	var v1451 int32
	_ = v1451
	var v1454 int32
	_ = v1454
	var v1455 int32
	_ = v1455
	var v1456 int64
	_ = v1456
	var v1461 int64
	_ = v1461
	var v1465 int32
	_ = v1465
	var v1467 int32
	_ = v1467
	var v1468 int32
	_ = v1468
	var v1469 int64
	_ = v1469
	var v1474 int64
	_ = v1474
	var v1478 int32
	_ = v1478
	var v1480 int32
	_ = v1480
	var v1481 int32
	_ = v1481
	var v1482 int64
	_ = v1482
	var v1485 int64
	_ = v1485
	var v1490 int32
	_ = v1490
	var v1492 int32
	_ = v1492
	var v1494 int32
	_ = v1494
	var v1496 int32
	_ = v1496
	var v1497 int32
	_ = v1497
	var v1499 int32
	_ = v1499
	var v1500 int32
	_ = v1500
	var v1501 int32
	_ = v1501
	var v1503 int32
	_ = v1503
	var v1507 int32
	_ = v1507
	var v1509 int32
	_ = v1509
	var v1513 int32
	_ = v1513
	var v1514 int32
	_ = v1514
	var v1515 int32
	_ = v1515
	var v1516 int32
	_ = v1516
	var v1517 int32
	_ = v1517
	var v1518 int32
	_ = v1518
	var v1521 int32
	_ = v1521
	var v1525 int32
	_ = v1525
	var v1526 int32
	_ = v1526
	var v1529 int32
	_ = v1529
	var v1530 int32
	_ = v1530
	var v1531 int32
	_ = v1531
	var v1533 int32
	_ = v1533
	var v1535 int32
	_ = v1535
	var v1538 int32
	_ = v1538
	var v1540 int32
	_ = v1540
	var v1541 int32
	_ = v1541
	var v1543 int32
	_ = v1543
	var v1545 int32
	_ = v1545
	var v1546 int32
	_ = v1546
	var v1549 int32
	_ = v1549
	var v1550 int32
	_ = v1550
	var v1551 int32
	_ = v1551
	var v1553 int32
	_ = v1553
	var v1557 int32
	_ = v1557
	var v1559 int32
	_ = v1559
	var v1563 int32
	_ = v1563
	var v1564 int32
	_ = v1564
	var v1567 int32
	_ = v1567
	var v1568 int32
	_ = v1568
	var v1570 int32
	_ = v1570
	var v1572 int32
	_ = v1572
	var v1575 int32
	_ = v1575
	var v1577 int32
	_ = v1577
	var v1578 int32
	_ = v1578
	var v1580 int32
	_ = v1580
	var v1582 int32
	_ = v1582
	var v1583 int32
	_ = v1583
	var v1586 int32
	_ = v1586
	var v1587 int32
	_ = v1587
	var v1588 int32
	_ = v1588
	var v1589 int32
	_ = v1589
	var v1591 int32
	_ = v1591
	var v1593 int32
	_ = v1593
	var v1595 int32
	_ = v1595
	var v1597 int32
	_ = v1597
	var v1599 int32
	_ = v1599
	var v1601 int32
	_ = v1601
	var v1625 int32
	_ = v1625
	var v1626 int64
	_ = v1626
	var v1629 int32
	_ = v1629
	var v1632 int32
	_ = v1632
	var v1634 int32
	_ = v1634
	var v1636 int32
	_ = v1636
	var v1642 int32
	_ = v1642
	var v1667 int32
	_ = v1667
	var v1668 int64
	_ = v1668
	var v1673 int32
	_ = v1673
	var v1674 int32
	_ = v1674
	var v1676 int32
	_ = v1676
	var v1679 int32
	_ = v1679
	var v1681 int32
	_ = v1681
	var v1683 int32
	_ = v1683
	var v1689 int32
	_ = v1689
	var v1690 int32
	_ = v1690
	var v1693 int32
	_ = v1693
	var v1697 int32
	_ = v1697
	var v1703 int32
	_ = v1703
	var v1707 int32
	_ = v1707
	var v1709 int32
	_ = v1709
	var v1710 int32
	_ = v1710
	var v1714 int32
	_ = v1714
	var v1716 int32
	_ = v1716
	var v1740 int32
	_ = v1740
	var v1741 int64
	_ = v1741
	var v1744 int32
	_ = v1744
	var v1745 int32
	_ = v1745
	var v1750 int32
	_ = v1750
	var v1751 int32
	_ = v1751
	var v1777 int32
	_ = v1777
	var v1783 int32
	_ = v1783
	var v1785 int32
	_ = v1785
	v5 = int32(0)
	v24 = m.G0
	v26 = v24 - int32(16)
	m.G0 = v26
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 1))) = uint8(v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(16762568)
	if l2 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v35 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8538941))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v39 != 0 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	return
L5:
	;
	F__ZN11Json_writer11start_arrayEv(m, l2)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	goto L3
L7:
	;
	v55 = v5
	v62 = v5
	goto L10
L8:
	;
	goto L9
L9:
	;
	if l2 != 0 {
		goto L570
	} else {
		goto L571
	}
L10:
	;
	goto L13
L11:
	;
	goto L9
L12:
	;
	v1750 = v62 + int32(1)
	v1751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if base.Ui32(v1750) < base.Ui32(v1751) {
		v55 = v55 + int32(4)
		v62 = v1750
		goto L10
	} else {
		goto L569
	}
L13:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+v55)), 0, 4)))
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 512, 1))))
	if v66 == int32(1) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L12
L15:
	;
	v1740 = int32(m.ExcTag)
	v1741 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v1744 = F__ZN17Json_writer_arrayD2Ev(m, v26)
	mBase = m.M
	v1745 = m.ExcPending
	if v1745 != 0 {
		goto L4
	} else {
		goto L568
	}
L16:
	;
	F__ZN11Json_writer12start_objectEv(m, l2)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L15
	} else {
		goto L19
	}
L17:
	;
	v79 = v65
	goto L18
L18:
	;
	v80 = float64(0)
	v81 = int32(0)
	v85 = m.G0
	v87 = v85 - int32(112)
	m.G0 = v87
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 108, 1))) = uint8(v81)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 104, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 100, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 96, 4))) = int32(16257352)
	if l2 != 0 {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	v72 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8577814))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L15
	} else {
		goto L20
	}
L20:
	;
	F__ZN11Json_writer11start_arrayEv(m, l2)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L15
	} else {
		goto L21
	}
L21:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v55)), 0, 4)))
	v79 = v78
	goto L18
L22:
	;
	F__ZN11Json_writer12start_objectEv(m, l2)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L15
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	goto L26
L25:
	;
	goto L24
L26:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 532, 4)))
	if v97 != 0 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	v1676 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 28, 1))))
	if v1676 == int32(1) {
		goto L549
	} else {
		goto L550
	}
L28:
	;
	v1667 = int32(m.ExcTag)
	v1668 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v87
	v1673 = F__ZN18Json_writer_objectD2Ev(m, v87+int32(96))
	mBase = m.M
	v1674 = m.ExcPending
	if v1674 != 0 {
		goto L15
	} else {
		goto L548
	}
L29:
	;
	v99 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8639161))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L28
	} else {
		goto L32
	}
L30:
	;
	v160 = v80
	goto L31
L31:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 416, 4)))
	if v161 != 0 {
		goto L54
	} else {
		goto L55
	}
L32:
	;
	F__ZN11Json_writer12start_objectEv(m, v99)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L28
	} else {
		goto L33
	}
L33:
	;
	if l3 == int32(0) {
		v150 = v80
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v152 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8441106))
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L28
	} else {
		goto L51
	}
L35:
	;
	v106 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8458267))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L28
	} else {
		goto L36
	}
L36:
	;
	v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 536, 8)))
	if v108 != int64(0) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 536, 8)))
	if v119 == int64(0) {
		v150 = v80
		goto L34
	} else {
		goto L43
	}
L38:
	;
	v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 544, 8)))
	F__ZN11Json_writer10add_doubleEd(m, l2, base.F64_div(base.F64_convert_i64_u(v111), base.F64_convert_i64_u(v108)))
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L28
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	F__ZN11Json_writer8add_nullEv(m, l2)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L28
	} else {
		goto L42
	}
L41:
	;
	goto L37
L42:
	;
	goto L37
L43:
	;
	v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 544, 8)))
	if v122 == int64(0) {
		v150 = v80
		goto L34
	} else {
		goto L44
	}
L44:
	;
	v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 552, 8)))
	if base.F64_lt(base.F64_div(base.F64_convert_i64_u(v125), base.F64_convert_i64_u(v122)), float64(1)) == int32(0) {
		v150 = v80
		goto L34
	} else {
		goto L45
	}
L45:
	;
	v134 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8680583))
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L28
	} else {
		goto L46
	}
L46:
	;
	v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 544, 8)))
	if v136 == int64(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v146 = float64(100)
	goto L49
L48:
	;
	v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 552, 8)))
	v146 = base.F64_mul(base.F64_div(base.F64_convert_i64_u(v140), base.F64_convert_i64_u(v136)), float64(100))
	goto L49
L49:
	;
	F__ZN11Json_writer10add_doubleEd(m, l2, v146)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L28
	} else {
		goto L50
	}
L50:
	;
	v150 = v146
	goto L34
L51:
	;
	F__ZN11Json_writer12start_objectEv(m, v152)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L28
	} else {
		goto L52
	}
L52:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 532, 4)))
	F__ZN21Explain_aggr_filesort18print_json_membersEP11Json_writerb(m, v156, l2, l3)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L28
	} else {
		goto L53
	}
L53:
	;
	v160 = v150
	goto L31
L54:
	;
	v163 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8562769))
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L28
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 400, 4)))
	if v167 != 0 {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	F__ZN11Json_writer12start_objectEv(m, v163)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L28
	} else {
		goto L58
	}
L58:
	;
	goto L56
L59:
	;
	v169 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8660823))
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L28
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 404, 1))))
	if v399 == int32(1) {
		goto L103
	} else {
		goto L104
	}
L62:
	;
	F__ZN11Json_writer12start_objectEv(m, v169)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L28
	} else {
		goto L63
	}
L63:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 4, 4)))
	if v173 != int32(18584248) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v177 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8458000))
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L28
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	if l3 != 0 {
		goto L76
	} else {
		goto L77
	}
L67:
	;
	F__ZN11Json_writer11start_arrayEv(m, v177)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L28
	} else {
		goto L68
	}
L68:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 4, 4)))
	v192 = v181
	goto L69
L69:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 4, 4)))
	if v205 != 0 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	F__ZN11Json_writer9end_arrayEv(m, l2)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L28
	} else {
		goto L75
	}
L71:
	;
	F__ZN11Json_writer7add_strEPKc(m, l2, v205)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L28
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	goto L70
L74:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
	v192 = v208
	goto L69
L75:
	;
	goto L66
L76:
	;
	v235 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8457432))
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L28
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	goto L61
L79:
	;
	F__ZN11Json_writer12start_objectEv(m, v235)
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L28
	} else {
		goto L80
	}
L80:
	;
	v240 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8570112))
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L28
	} else {
		goto L81
	}
L81:
	;
	v242 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 24, 8)))
	F__ZN11Json_writer6add_llEx(m, v240, v242)
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L28
	} else {
		goto L82
	}
L82:
	;
	v246 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8651826))
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L28
	} else {
		goto L83
	}
L83:
	;
	v248 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 32, 8)))
	F__ZN11Json_writer6add_llEx(m, v246, v248)
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L28
	} else {
		goto L84
	}
L84:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 40, 4)))
	if v251 != 0 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v253 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8652527))
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L28
	} else {
		goto L88
	}
L86:
	;
	goto L87
L87:
	;
	F__ZN11Json_writer10end_objectEv(m, l2)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L28
	} else {
		goto L102
	}
L88:
	;
	F__ZN11Json_writer12start_objectEv(m, v253)
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L28
	} else {
		goto L89
	}
L89:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 48, 4)))
	if v257 != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v258 = int32(0)
	v268 = v258
	v271 = v258
	v274 = v258
	v279 = v257
	goto L93
L91:
	;
	goto L92
L92:
	;
	F__ZN11Json_writer10end_objectEv(m, l2)
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L28
	} else {
		goto L101
	}
L93:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 44, 4)))
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284+v271)), 0, 4)))
	if v286 != 0 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	goto L92
L95:
	;
	v287 = F__ZN11Json_writer10add_memberEPKc(m, l2, v286)
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L28
	} else {
		goto L98
	}
L96:
	;
	v295 = v279
	goto L97
L97:
	;
	v301 = v268 + int32(1)
	if base.Ui32(v301) < base.Ui32(v295) {
		v268 = v301
		v271 = v271 + int32(4)
		v274 = v274 + int32(8)
		v279 = v295
		goto L93
	} else {
		goto L100
	}
L98:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 40, 4)))
	v291 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289+v274)), 0, 8)))
	F__ZN11Json_writer6add_llEx(m, v287, v291)
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L28
	} else {
		goto L99
	}
L99:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 48, 4)))
	v295 = v294
	goto L97
L100:
	;
	goto L94
L101:
	;
	goto L87
L102:
	;
	goto L78
L103:
	;
	v403 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8415961))
	mBase = m.M
	v404 = m.ExcPending
	if v404 != 0 {
		goto L28
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	v408 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8647193))
	mBase = m.M
	v409 = m.ExcPending
	if v409 != 0 {
		goto L28
	} else {
		goto L108
	}
L106:
	;
	F__ZN11Json_writer12start_objectEv(m, v403)
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L28
	} else {
		goto L107
	}
L107:
	;
	goto L105
L108:
	;
	F__ZN11Json_writer12start_objectEv(m, v408)
	mBase = m.M
	v411 = m.ExcPending
	if v411 != 0 {
		goto L28
	} else {
		goto L109
	}
L109:
	;
	v413 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8637282))
	mBase = m.M
	v414 = m.ExcPending
	if v414 != 0 {
		goto L28
	} else {
		goto L110
	}
L110:
	;
	F__ZN11Json_writer7add_strERK6String(m, v413, v79)
	mBase = m.M
	v416 = m.ExcPending
	if v416 != 0 {
		goto L28
	} else {
		goto L111
	}
L111:
	;
	v417 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 248, 1))))
	if v417 != int32(1) {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v496 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8630799))
	mBase = m.M
	v497 = m.ExcPending
	if v497 != 0 {
		goto L28
	} else {
		goto L128
	}
L113:
	;
	v421 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8471369))
	mBase = m.M
	v422 = m.ExcPending
	if v422 != 0 {
		goto L28
	} else {
		goto L114
	}
L114:
	;
	F__ZN11Json_writer11start_arrayEv(m, v421)
	mBase = m.M
	v424 = m.ExcPending
	if v424 != 0 {
		goto L28
	} else {
		goto L115
	}
L115:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 112, 4)))
	v431 = v425
	goto L116
L116:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 4, 4)))
	if v449 != 0 {
		goto L118
	} else {
		goto L119
	}
L117:
	;
	F__ZN11Json_writer9end_arrayEv(m, l2)
	mBase = m.M
	v454 = m.ExcPending
	if v454 != 0 {
		goto L28
	} else {
		goto L122
	}
L118:
	;
	F__ZN11Json_writer7add_strEPKc(m, l2, v449)
	mBase = m.M
	v451 = m.ExcPending
	if v451 != 0 {
		goto L28
	} else {
		goto L121
	}
L119:
	;
	goto L120
L120:
	;
	goto L117
L121:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 4)))
	v431 = v452
	goto L116
L122:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 600, 4)))
	if v455 == int32(0) {
		goto L112
	} else {
		goto L123
	}
L123:
	;
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 0, 4)))
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 820, 4)))
	v460 = m.T0[v459].(func(*base.Module, int32) int32)(m, v455)
	mBase = m.M
	v461 = m.ExcPending
	if v461 != 0 {
		goto L28
	} else {
		goto L124
	}
L124:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460<<(uint(int32(2))%32))), 18767440, 4)))
	if v464 == int32(0) {
		goto L112
	} else {
		goto L125
	}
L125:
	;
	v468 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8662096))
	mBase = m.M
	v469 = m.ExcPending
	if v469 != 0 {
		goto L28
	} else {
		goto L126
	}
L126:
	;
	F__ZN11Json_writer7add_strEPKc(m, v468, v464)
	mBase = m.M
	v471 = m.ExcPending
	if v471 != 0 {
		goto L28
	} else {
		goto L127
	}
L127:
	;
	goto L112
L128:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 244, 4)))
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498<<(uint(int32(2))%32))), 18621488, 4)))
	F__ZN11Json_writer7add_strEPKc(m, v496, v501)
	mBase = m.M
	v503 = m.ExcPending
	if v503 != 0 {
		goto L28
	} else {
		goto L129
	}
L129:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 252, 4)))
	if v504 != int32(18584248) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v508 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8457467))
	mBase = m.M
	v509 = m.ExcPending
	if v509 != 0 {
		goto L28
	} else {
		goto L133
	}
L131:
	;
	goto L132
L132:
	;
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 396, 4)))
	if v565 != 0 {
		goto L143
	} else {
		goto L144
	}
L133:
	;
	F__ZN11Json_writer11start_arrayEv(m, v508)
	mBase = m.M
	v511 = m.ExcPending
	if v511 != 0 {
		goto L28
	} else {
		goto L134
	}
L134:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 252, 4)))
	v518 = v512
	goto L135
L135:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 4, 4)))
	if v536 != 0 {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	F__ZN11Json_writer9end_arrayEv(m, l2)
	mBase = m.M
	v541 = m.ExcPending
	if v541 != 0 {
		goto L28
	} else {
		goto L141
	}
L137:
	;
	F__ZN11Json_writer7add_strEPKc(m, l2, v536)
	mBase = m.M
	v538 = m.ExcPending
	if v538 != 0 {
		goto L28
	} else {
		goto L140
	}
L138:
	;
	goto L139
L139:
	;
	goto L136
L140:
	;
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 0, 4)))
	v518 = v539
	goto L135
L141:
	;
	goto L132
L142:
	;
	v636 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 24, 4))) = v636
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 28, 2))) = uint16(v636)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 8))) = int64(274877906944)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4))) = v87 + int32(30)
	goto L170
L143:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 0, 4)))
	if base.Ui32(int32(7)) < base.Ui32(v566) {
		goto L142
	} else {
		goto L146
	}
L144:
	;
	goto L145
L145:
	;
	v576 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 24, 4))) = v576
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 28, 2))) = uint16(v576)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 8))) = int64(274877906944)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4))) = v87 + int32(30)
	goto L149
L146:
	;
	if int32(1)<<(uint(v566)%32)&int32(137) == int32(0) {
		goto L142
	} else {
		goto L147
	}
L147:
	;
	goto L145
L148:
	;
	v621 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 28, 1))))
	if v621 != int32(1) {
		goto L142
	} else {
		goto L164
	}
L149:
	;
	F__ZNK20Explain_table_access12fill_key_strEP6Stringb(m, v79, v87+int32(8), int32(1))
	mBase = m.M
	v591 = m.ExcPending
	if v591 != 0 {
		goto L151
	} else {
		goto L152
	}
L150:
	;
	goto L148
L151:
	;
	v602 = int32(m.ExcTag)
	v603 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v87
	v606 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 28, 1))))
	if v606 == int32(1) {
		goto L156
	} else {
		goto L157
	}
L152:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4)))
	if v592 == int32(0) {
		goto L148
	} else {
		goto L153
	}
L153:
	;
	v596 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8416957))
	mBase = m.M
	v597 = m.ExcPending
	if v597 != 0 {
		goto L151
	} else {
		goto L154
	}
L154:
	;
	F__ZN11Json_writer7add_strERK6String(m, v596, v87+int32(8))
	mBase = m.M
	v601 = m.ExcPending
	if v601 != 0 {
		goto L151
	} else {
		goto L155
	}
L155:
	;
	goto L150
L156:
	;
	v609 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 28, 1))) = uint8(v609)
	goto L159
L157:
	;
	goto L158
L158:
	;
	{
		m.ExcTag = uint32(v602)
		m.ExcVals[0] = uint64(v603)
		m.ExcPending = 1
	}
	goto L28
L159:
	;
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
	F_my_free(m, v611)
	mBase = m.M
	v613 = m.ExcPending
	if v613 != 0 {
		goto L161
	} else {
		goto L162
	}
L160:
	;
	goto L158
L161:
	;
	m.ExcPending = 0
	m.G0 = v87
	F__ZSt9terminatev(m)
	mBase = m.M
	v619 = m.ExcPending
	if v619 != 0 {
		goto L28
	} else {
		goto L163
	}
L162:
	;
	goto L160
L163:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L164:
	;
	v624 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 28, 1))) = uint8(v624)
	goto L165
L165:
	;
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
	F_my_free(m, v626)
	mBase = m.M
	v628 = m.ExcPending
	if v628 != 0 {
		goto L167
	} else {
		goto L168
	}
L166:
	;
	goto L142
L167:
	;
	m.ExcPending = 0
	m.G0 = v87
	F__ZSt9terminatev(m)
	mBase = m.M
	v634 = m.ExcPending
	if v634 != 0 {
		goto L28
	} else {
		goto L169
	}
L168:
	;
	goto L166
L169:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L170:
	;
	F__ZNK20Explain_table_access16fill_key_len_strEP6Stringb(m, v79, v87+int32(8), int32(1))
	mBase = m.M
	v651 = m.ExcPending
	if v651 != 0 {
		goto L172
	} else {
		goto L173
	}
L171:
	;
	goto L27
L172:
	;
	v1625 = int32(m.ExcTag)
	v1626 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v87
	v1629 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 28, 1))))
	if v1629 == int32(1) {
		goto L540
	} else {
		goto L541
	}
L173:
	;
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4)))
	if v652 != 0 {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v654 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8589816))
	mBase = m.M
	v655 = m.ExcPending
	if v655 != 0 {
		goto L172
	} else {
		goto L177
	}
L175:
	;
	goto L176
L176:
	;
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 396, 4)))
	if v660 == int32(0) {
		goto L180
	} else {
		goto L181
	}
L177:
	;
	F__ZN11Json_writer7add_strERK6String(m, v654, v87+int32(8))
	mBase = m.M
	v659 = m.ExcPending
	if v659 != 0 {
		goto L172
	} else {
		goto L178
	}
L178:
	;
	goto L176
L179:
	;
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678)), 0, 4)))
	if v679 != int32(18584248) {
		goto L184
	} else {
		goto L185
	}
L180:
	;
	v678 = v79 + int32(284)
	goto L179
L181:
	;
	v663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 0, 4)))
	if base.Ui32(int32(7)) < base.Ui32(v663) {
		goto L180
	} else {
		goto L182
	}
L182:
	;
	if int32(1)<<(uint(v663)%32)&int32(137) == int32(0) {
		goto L180
	} else {
		goto L183
	}
L183:
	;
	v678 = v660 + int32(20)
	goto L179
L184:
	;
	v683 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8461564))
	mBase = m.M
	v684 = m.ExcPending
	if v684 != 0 {
		goto L172
	} else {
		goto L187
	}
L185:
	;
	v723 = v660
	goto L186
L186:
	;
	if v723 == int32(0) {
		goto L196
	} else {
		goto L197
	}
L187:
	;
	F__ZN11Json_writer11start_arrayEv(m, v683)
	mBase = m.M
	v686 = m.ExcPending
	if v686 != 0 {
		goto L172
	} else {
		goto L188
	}
L188:
	;
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678)), 0, 4)))
	v693 = v687
	goto L189
L189:
	;
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 4, 4)))
	if v711 != 0 {
		goto L191
	} else {
		goto L192
	}
L190:
	;
	F__ZN11Json_writer9end_arrayEv(m, l2)
	mBase = m.M
	v716 = m.ExcPending
	if v716 != 0 {
		goto L172
	} else {
		goto L195
	}
L191:
	;
	F__ZN11Json_writer7add_strEPKc(m, l2, v711)
	mBase = m.M
	v713 = m.ExcPending
	if v713 != 0 {
		goto L172
	} else {
		goto L194
	}
L192:
	;
	goto L193
L193:
	;
	goto L190
L194:
	;
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 0, 4)))
	v693 = v714
	goto L189
L195:
	;
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 396, 4)))
	v723 = v717
	goto L186
L196:
	;
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 324, 4)))
	if v763 != int32(18584248) {
		goto L206
	} else {
		goto L207
	}
L197:
	;
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 0, 4)))
	if int32(1)<<(uint(v743)%32)&int32(137) != 0 {
		goto L198
	} else {
		goto L199
	}
L198:
	;
	v751 = base.B2i32(base.Ui32(v743) <= base.Ui32(int32(7)))
	goto L200
L199:
	;
	v751 = int32(0)
	goto L200
L200:
	;
	if v751 != 0 {
		goto L196
	} else {
		goto L201
	}
L201:
	;
	v753 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8651826))
	mBase = m.M
	v754 = m.ExcPending
	if v754 != 0 {
		goto L172
	} else {
		goto L202
	}
L202:
	;
	F__ZN11Json_writer12start_objectEv(m, v753)
	mBase = m.M
	v756 = m.ExcPending
	if v756 != 0 {
		goto L172
	} else {
		goto L203
	}
L203:
	;
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 396, 4)))
	F__ZN20Explain_quick_select10print_jsonEP11Json_writer(m, v757, l2)
	mBase = m.M
	v759 = m.ExcPending
	if v759 != 0 {
		goto L172
	} else {
		goto L204
	}
L204:
	;
	F__ZN11Json_writer10end_objectEv(m, l2)
	mBase = m.M
	v761 = m.ExcPending
	if v761 != 0 {
		goto L172
	} else {
		goto L205
	}
L205:
	;
	goto L196
L206:
	;
	v767 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8609810))
	mBase = m.M
	v768 = m.ExcPending
	if v768 != 0 {
		goto L172
	} else {
		goto L209
	}
L207:
	;
	goto L208
L208:
	;
	v824 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 680, 4)))
	if v824 != 0 {
		goto L218
	} else {
		goto L219
	}
L209:
	;
	F__ZN11Json_writer11start_arrayEv(m, v767)
	mBase = m.M
	v770 = m.ExcPending
	if v770 != 0 {
		goto L172
	} else {
		goto L210
	}
L210:
	;
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 324, 4)))
	v777 = v771
	goto L211
L211:
	;
	v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 4, 4)))
	if v795 != 0 {
		goto L213
	} else {
		goto L214
	}
L212:
	;
	F__ZN11Json_writer9end_arrayEv(m, l2)
	mBase = m.M
	v800 = m.ExcPending
	if v800 != 0 {
		goto L172
	} else {
		goto L217
	}
L213:
	;
	F__ZN11Json_writer7add_strEPKc(m, l2, v795)
	mBase = m.M
	v797 = m.ExcPending
	if v797 != 0 {
		goto L172
	} else {
		goto L216
	}
L214:
	;
	goto L215
L215:
	;
	goto L212
L216:
	;
	v798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 0, 4)))
	v777 = v798
	goto L211
L217:
	;
	goto L208
L218:
	;
	v826 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8529866))
	mBase = m.M
	v827 = m.ExcPending
	if v827 != 0 {
		goto L172
	} else {
		goto L221
	}
L219:
	;
	goto L220
L220:
	;
	v905 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 360, 8)))
	if base.F64_ne(v905, float64(0)) != 0 {
		goto L245
	} else {
		goto L246
	}
L221:
	;
	F__ZN11Json_writer12start_objectEv(m, v826)
	mBase = m.M
	v829 = m.ExcPending
	if v829 != 0 {
		goto L172
	} else {
		goto L222
	}
L222:
	;
	v830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 0, 4)))
	F__ZN20Explain_quick_select10print_jsonEP11Json_writer(m, v830, l2)
	mBase = m.M
	v832 = m.ExcPending
	if v832 != 0 {
		goto L172
	} else {
		goto L223
	}
L223:
	;
	v834 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8458825))
	mBase = m.M
	v835 = m.ExcPending
	if v835 != 0 {
		goto L172
	} else {
		goto L224
	}
L224:
	;
	v836 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 8, 8)))
	F__ZN11Json_writer6add_llEx(m, v834, v836)
	mBase = m.M
	v838 = m.ExcPending
	if v838 != 0 {
		goto L172
	} else {
		goto L225
	}
L225:
	;
	v840 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8455399))
	mBase = m.M
	v841 = m.ExcPending
	if v841 != 0 {
		goto L172
	} else {
		goto L226
	}
L226:
	;
	v842 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 16, 8)))
	F__ZN11Json_writer10add_doubleEd(m, v840, base.F64_mul(v842, float64(100)))
	mBase = m.M
	v846 = m.ExcPending
	if v846 != 0 {
		goto L172
	} else {
		goto L227
	}
L227:
	;
	if l3 != 0 {
		goto L228
	} else {
		goto L229
	}
L228:
	;
	v848 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8458267))
	mBase = m.M
	v849 = m.ExcPending
	if v849 != 0 {
		goto L172
	} else {
		goto L231
	}
L229:
	;
	goto L230
L230:
	;
	F__ZN11Json_writer10end_objectEv(m, l2)
	mBase = m.M
	v902 = m.ExcPending
	if v902 != 0 {
		goto L172
	} else {
		goto L244
	}
L231:
	;
	v850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 24, 4)))
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v850)), 36, 4)))
	F__ZN11Json_writer10add_doubleEd(m, v848, base.F64_convert_i32_u(v851))
	mBase = m.M
	v854 = m.ExcPending
	if v854 != 0 {
		goto L172
	} else {
		goto L232
	}
L232:
	;
	v856 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8468561))
	mBase = m.M
	v857 = m.ExcPending
	if v857 != 0 {
		goto L172
	} else {
		goto L233
	}
L233:
	;
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 24, 4)))
	v859 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 40, 4))))
	F__ZN11Json_writer6add_llEx(m, v856, v859)
	mBase = m.M
	v861 = m.ExcPending
	if v861 != 0 {
		goto L172
	} else {
		goto L234
	}
L234:
	;
	v863 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8455397))
	mBase = m.M
	v864 = m.ExcPending
	if v864 != 0 {
		goto L172
	} else {
		goto L235
	}
L235:
	;
	v865 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 24, 4)))
	v866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 40, 4)))
	if v866 != 0 {
		goto L236
	} else {
		goto L237
	}
L236:
	;
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 44, 4)))
	v874 = base.F64_mul(base.F64_div(base.F64_convert_i32_u(v867), base.F64_convert_i32_u(v866)), float64(100))
	goto L238
L237:
	;
	v874 = float64(0)
	goto L238
L238:
	;
	F__ZN11Json_writer10add_doubleEd(m, v863, v874)
	mBase = m.M
	v876 = m.ExcPending
	if v876 != 0 {
		goto L172
	} else {
		goto L239
	}
L239:
	;
	v878 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8610546))
	mBase = m.M
	v879 = m.ExcPending
	if v879 != 0 {
		goto L172
	} else {
		goto L240
	}
L240:
	;
	v880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 24, 4)))
	v881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 32, 4)))
	F__ZN11Json_writer10add_doubleEd(m, v878, base.F64_convert_i32_u(v881))
	mBase = m.M
	v884 = m.ExcPending
	if v884 != 0 {
		goto L172
	} else {
		goto L241
	}
L241:
	;
	v886 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8478208))
	mBase = m.M
	v887 = m.ExcPending
	if v887 != 0 {
		goto L172
	} else {
		goto L242
	}
L242:
	;
	v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 24, 4)))
	v889 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 8, 8)))
	v894 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395216, 0, 8)))
	F__ZN11Json_writer10add_doubleEd(m, v886, base.F64_div(base.F64_mul(base.F64_convert_i64_u(v889), float64(1000)), base.F64_convert_i64_u(v894)))
	mBase = m.M
	v898 = m.ExcPending
	if v898 != 0 {
		goto L172
	} else {
		goto L243
	}
L243:
	;
	goto L230
L244:
	;
	goto L220
L245:
	;
	v909 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8468925))
	mBase = m.M
	v910 = m.ExcPending
	if v910 != 0 {
		goto L172
	} else {
		goto L248
	}
L246:
	;
	goto L247
L247:
	;
	if l3 == int32(0) {
		goto L250
	} else {
		goto L251
	}
L248:
	;
	v911 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 360, 8)))
	F__ZN11Json_writer10add_doubleEd(m, v909, v911)
	mBase = m.M
	v913 = m.ExcPending
	if v913 != 0 {
		goto L172
	} else {
		goto L249
	}
L249:
	;
	goto L247
L250:
	;
	v934 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 264, 1))))
	if v934 == int32(1) {
		goto L258
	} else {
		goto L259
	}
L251:
	;
	v916 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 536, 8)))
	v918 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8468744))
	mBase = m.M
	v919 = m.ExcPending
	if v919 != 0 {
		goto L172
	} else {
		goto L252
	}
L252:
	;
	F__ZN11Json_writer6add_llEx(m, v918, v916)
	mBase = m.M
	v921 = m.ExcPending
	if v921 != 0 {
		goto L172
	} else {
		goto L253
	}
L253:
	;
	v922 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 244, 4)))
	if v922 != int32(3) {
		goto L250
	} else {
		goto L254
	}
L254:
	;
	v925 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 560, 8)))
	if v925 == v916 {
		goto L250
	} else {
		goto L255
	}
L255:
	;
	v928 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8468891))
	mBase = m.M
	v929 = m.ExcPending
	if v929 != 0 {
		goto L172
	} else {
		goto L256
	}
L256:
	;
	F__ZN11Json_writer6add_llEx(m, v928, v925)
	mBase = m.M
	v931 = m.ExcPending
	if v931 != 0 {
		goto L172
	} else {
		goto L257
	}
L257:
	;
	goto L250
L258:
	;
	v938 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8458825))
	mBase = m.M
	v939 = m.ExcPending
	if v939 != 0 {
		goto L172
	} else {
		goto L261
	}
L259:
	;
	goto L260
L260:
	;
	if l3 == int32(0) {
		v1021 = v160
		v1022 = v81
		v1023 = v80
		v1025 = v81
		goto L263
	} else {
		goto L264
	}
L261:
	;
	v940 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 336, 8)))
	F__ZN11Json_writer7add_ullEy(m, v938, v940)
	mBase = m.M
	v942 = m.ExcPending
	if v942 != 0 {
		goto L172
	} else {
		goto L262
	}
L262:
	;
	goto L260
L263:
	;
	v1026 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 352, 8)))
	if base.F64_ne(v1026, float64(0)) != 0 {
		goto L291
	} else {
		goto L292
	}
L264:
	;
	v945 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 536, 8)))
	v946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 600, 4)))
	if v946 == int32(0) {
		goto L267
	} else {
		goto L268
	}
L265:
	;
	v993 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8458267))
	mBase = m.M
	v994 = m.ExcPending
	if v994 != 0 {
		goto L172
	} else {
		goto L277
	}
L266:
	;
	v974 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8458211))
	mBase = m.M
	v975 = m.ExcPending
	if v975 != 0 {
		goto L172
	} else {
		goto L272
	}
L267:
	;
	v960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 680, 4)))
	if v960 == int32(0) {
		v987 = v160
		v988 = v81
		v989 = v80
		v991 = v81
		goto L265
	} else {
		goto L271
	}
L268:
	;
	v949 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v946)), 256, 4)))
	if v949 == int32(0) {
		goto L267
	} else {
		goto L269
	}
L269:
	;
	v952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v946)), 1068, 4)))
	if v952 == int32(0) {
		goto L267
	} else {
		goto L270
	}
L270:
	;
	v955 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v949)), 56, 8)))
	v970 = base.F64_convert_i64_u(v955)
	v972 = base.B2i32(v955 == int64(0))
	goto L266
L271:
	;
	v963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v960)), 24, 4)))
	v964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963)), 40, 4)))
	v970 = base.F64_convert_i32_u(v964)
	v972 = base.B2i32(v964 == int32(0))
	goto L266
L272:
	;
	if v945 == int64(0) {
		goto L273
	} else {
		goto L274
	}
L273:
	;
	v981 = float64(1)
	goto L275
L274:
	;
	v981 = base.F64_convert_i64_u(v945)
	goto L275
L275:
	;
	v982 = base.F64_div(v970, v981)
	F__ZN11Json_writer10add_doubleEd(m, v974, v982)
	mBase = m.M
	v984 = m.ExcPending
	if v984 != 0 {
		goto L172
	} else {
		goto L276
	}
L276:
	;
	v987 = v970
	v988 = int32(1)
	v989 = v982
	v991 = v972
	goto L265
L277:
	;
	v995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 532, 4)))
	if v995 != 0 {
		goto L278
	} else {
		goto L279
	}
L278:
	;
	v996 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v995)), 32, 8)))
	if v996 != int64(0) {
		goto L281
	} else {
		goto L282
	}
L279:
	;
	goto L280
L280:
	;
	v1007 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 536, 8)))
	if v1007 != int64(0) {
		goto L286
	} else {
		goto L287
	}
L281:
	;
	v999 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v995)), 80, 8)))
	F__ZN11Json_writer10add_doubleEd(m, l2, base.F64_div(base.F64_convert_i64_u(v999), base.F64_convert_i64_u(v996)))
	mBase = m.M
	v1004 = m.ExcPending
	if v1004 != 0 {
		goto L172
	} else {
		goto L284
	}
L282:
	;
	goto L283
L283:
	;
	F__ZN11Json_writer8add_nullEv(m, l2)
	mBase = m.M
	v1006 = m.ExcPending
	if v1006 != 0 {
		goto L172
	} else {
		goto L285
	}
L284:
	;
	v1021 = v987
	v1022 = v988
	v1023 = v989
	v1025 = v991
	goto L263
L285:
	;
	v1021 = v987
	v1022 = v988
	v1023 = v989
	v1025 = v991
	goto L263
L286:
	;
	v1010 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 544, 8)))
	F__ZN11Json_writer10add_doubleEd(m, l2, base.F64_div(base.F64_convert_i64_u(v1010), base.F64_convert_i64_u(v1007)))
	mBase = m.M
	v1015 = m.ExcPending
	if v1015 != 0 {
		goto L172
	} else {
		goto L289
	}
L287:
	;
	goto L288
L288:
	;
	F__ZN11Json_writer8add_nullEv(m, l2)
	mBase = m.M
	v1017 = m.ExcPending
	if v1017 != 0 {
		goto L172
	} else {
		goto L290
	}
L289:
	;
	v1021 = v987
	v1022 = v988
	v1023 = v989
	v1025 = v991
	goto L263
L290:
	;
	v1021 = v987
	v1022 = v988
	v1023 = v989
	v1025 = v991
	goto L263
L291:
	;
	v1030 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8436255))
	mBase = m.M
	v1031 = m.ExcPending
	if v1031 != 0 {
		goto L172
	} else {
		goto L294
	}
L292:
	;
	goto L293
L293:
	;
	if l3 != 0 {
		goto L296
	} else {
		goto L297
	}
L294:
	;
	v1032 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 352, 8)))
	F__ZN11Json_writer10add_doubleEd(m, v1030, v1032)
	mBase = m.M
	v1034 = m.ExcPending
	if v1034 != 0 {
		goto L172
	} else {
		goto L295
	}
L295:
	;
	goto L293
L296:
	;
	v1035 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 560, 8)))
	if v1035 != int64(0) {
		goto L299
	} else {
		goto L300
	}
L297:
	;
	v1080 = v1021
	goto L298
L298:
	;
	v1082 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 265, 1))))
	if v1082 == int32(1) {
		goto L310
	} else {
		goto L311
	}
L299:
	;
	v1038 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 568, 8)))
	v1043 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395216, 0, 8)))
	v1044 = base.F64_convert_i64_u(v1043)
	v1045 = base.F64_div(base.F64_mul(base.F64_convert_i64_u(v1038), float64(1000)), v1044)
	v1046 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 680, 4)))
	if v1046 != 0 {
		goto L302
	} else {
		goto L303
	}
L300:
	;
	v1074 = v1021
	goto L301
L301:
	;
	v1076 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 600, 4)))
	F__ZL18trace_engine_statsP7handlerP11Json_writer(m, v1076, l2)
	mBase = m.M
	v1078 = m.ExcPending
	if v1078 != 0 {
		goto L172
	} else {
		goto L309
	}
L302:
	;
	v1047 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1046)), 24, 4)))
	v1048 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 8, 8)))
	v1054 = base.F64_add(v1045, base.F64_div(base.F64_mul(base.F64_convert_i64_u(v1048), float64(1000)), v1044))
	goto L304
L303:
	;
	v1054 = v1045
	goto L304
L304:
	;
	v1056 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8478226))
	mBase = m.M
	v1057 = m.ExcPending
	if v1057 != 0 {
		goto L172
	} else {
		goto L305
	}
L305:
	;
	F__ZN11Json_writer10add_doubleEd(m, v1056, v1054)
	mBase = m.M
	v1059 = m.ExcPending
	if v1059 != 0 {
		goto L172
	} else {
		goto L306
	}
L306:
	;
	v1061 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8478159))
	mBase = m.M
	v1062 = m.ExcPending
	if v1062 != 0 {
		goto L172
	} else {
		goto L307
	}
L307:
	;
	v1063 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 592, 8)))
	v1068 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395216, 0, 8)))
	F__ZN11Json_writer10add_doubleEd(m, v1061, base.F64_div(base.F64_mul(base.F64_convert_i64_u(v1063), float64(1000)), base.F64_convert_i64_u(v1068)))
	mBase = m.M
	v1072 = m.ExcPending
	if v1072 != 0 {
		goto L172
	} else {
		goto L308
	}
L308:
	;
	v1074 = v1054
	goto L301
L309:
	;
	v1080 = v1074
	goto L298
L310:
	;
	v1086 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8680629))
	mBase = m.M
	v1087 = m.ExcPending
	if v1087 != 0 {
		goto L172
	} else {
		goto L313
	}
L311:
	;
	goto L312
L312:
	;
	v1091 = int32(0)
	if l3 == v1091 {
		v1156 = v1091
		v1159 = v1080
		goto L315
	} else {
		goto L316
	}
L313:
	;
	v1088 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 344, 8)))
	F__ZN11Json_writer10add_doubleEd(m, v1086, v1088)
	mBase = m.M
	v1090 = m.ExcPending
	if v1090 != 0 {
		goto L172
	} else {
		goto L314
	}
L314:
	;
	goto L312
L315:
	;
	v1162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 524, 4)))
	if v1162 == int32(0) {
		goto L345
	} else {
		goto L346
	}
L316:
	;
	v1094 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 532, 4)))
	if v1094 != 0 {
		goto L318
	} else {
		goto L319
	}
L317:
	;
	if v1022 != 0 {
		goto L330
	} else {
		goto L331
	}
L318:
	;
	v1095 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1094)), 32, 8)))
	if v1095 == int64(0) {
		v1124 = v1080
		v1125 = v81
		goto L317
	} else {
		goto L321
	}
L319:
	;
	goto L320
L320:
	;
	v1109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 536, 8)))
	if v1109 == int64(0) {
		v1124 = v1080
		v1125 = v81
		goto L317
	} else {
		goto L325
	}
L321:
	;
	v1098 = int32(1)
	v1099 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1094)), 80, 8)))
	if v1099 == int64(0) {
		goto L322
	} else {
		goto L323
	}
L322:
	;
	v1124 = float64(100)
	v1125 = v1098
	goto L317
L323:
	;
	goto L324
L324:
	;
	v1103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1094)), 88, 8)))
	v1124 = base.F64_mul(base.F64_div(base.F64_convert_i64_u(v1103), base.F64_convert_i64_u(v1099)), float64(100))
	v1125 = v1098
	goto L317
L325:
	;
	v1112 = int32(1)
	v1113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 544, 8)))
	if v1113 == int64(0) {
		goto L326
	} else {
		goto L327
	}
L326:
	;
	v1124 = float64(100)
	v1125 = v1112
	goto L317
L327:
	;
	goto L328
L328:
	;
	v1117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 552, 8)))
	v1124 = base.F64_mul(base.F64_div(base.F64_convert_i64_u(v1117), base.F64_convert_i64_u(v1113)), float64(100))
	v1125 = v1112
	goto L317
L329:
	;
	v1149 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8680609))
	mBase = m.M
	v1150 = m.ExcPending
	if v1150 != 0 {
		goto L172
	} else {
		goto L339
	}
L330:
	;
	if v1094 != 0 {
		goto L334
	} else {
		goto L335
	}
L331:
	;
	goto L332
L332:
	;
	v1147 = v1124
	goto L329
L333:
	;
	if v1025 != 0 {
		v1147 = float64(100)
		goto L329
	} else {
		goto L338
	}
L334:
	;
	v1126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1094)), 96, 8)))
	v1128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1094)), 32, 8)))
	v1140 = base.F64_div(base.F64_convert_i64_u(v1126), base.F64_convert_i64_u(v1128))
	goto L333
L335:
	;
	goto L336
L336:
	;
	v1132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 536, 8)))
	if v1132 == int64(0) {
		v1140 = float64(0)
		goto L333
	} else {
		goto L337
	}
L337:
	;
	v1135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 552, 8)))
	v1140 = base.F64_div(base.F64_convert_i64_u(v1135), base.F64_convert_i64_u(v1132))
	goto L333
L338:
	;
	v1147 = base.F64_div(base.F64_mul(v1140, float64(100)), v1023)
	goto L329
L339:
	;
	if v1125 != 0 {
		goto L340
	} else {
		goto L341
	}
L340:
	;
	F__ZN11Json_writer10add_doubleEd(m, l2, v1147)
	mBase = m.M
	v1153 = m.ExcPending
	if v1153 != 0 {
		goto L172
	} else {
		goto L343
	}
L341:
	;
	goto L342
L342:
	;
	F__ZN11Json_writer8add_nullEv(m, l2)
	mBase = m.M
	v1155 = m.ExcPending
	if v1155 != 0 {
		goto L172
	} else {
		goto L344
	}
L343:
	;
	v1156 = int32(1)
	v1159 = v1124
	goto L315
L344:
	;
	v1156 = v1091
	v1159 = v1124
	goto L315
L345:
	;
	v1207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 416, 4)))
	if v1207 != 0 {
		goto L361
	} else {
		goto L362
	}
L346:
	;
	v1167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 420, 1))))
	if v1167 != 0 {
		goto L347
	} else {
		goto L348
	}
L347:
	;
	v1168 = int32(8712338)
	goto L349
L348:
	;
	v1168 = int32(8549079)
	goto L349
L349:
	;
	v1169 = F__ZN11Json_writer10add_memberEPKc(m, l2, v1168)
	mBase = m.M
	v1170 = m.ExcPending
	if v1170 != 0 {
		goto L172
	} else {
		goto L350
	}
L350:
	;
	v1171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 524, 4)))
	F__ZL10write_itemP11Json_writerP4Item(m, l2, v1171)
	mBase = m.M
	v1173 = m.ExcPending
	if v1173 != 0 {
		goto L172
	} else {
		goto L351
	}
L351:
	;
	if l3 == int32(0) {
		goto L345
	} else {
		goto L352
	}
L352:
	;
	v1176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 600, 4)))
	if v1176 == int32(0) {
		goto L345
	} else {
		goto L353
	}
L353:
	;
	v1179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1176)), 256, 4)))
	if v1179 == int32(0) {
		goto L345
	} else {
		goto L354
	}
L354:
	;
	v1182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1176)), 1068, 4)))
	if v1182 == int32(0) {
		goto L345
	} else {
		goto L355
	}
L355:
	;
	v1185 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1179)), 56, 8)))
	if v1185 == int64(0) {
		goto L356
	} else {
		goto L357
	}
L356:
	;
	v1195 = float64(0)
	goto L358
L357:
	;
	v1189 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1179)), 64, 8)))
	v1195 = base.F64_mul(base.F64_div(base.F64_convert_i64_u(v1189), base.F64_convert_i64_u(v1185)), float64(100))
	goto L358
L358:
	;
	v1197 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8680594))
	mBase = m.M
	v1198 = m.ExcPending
	if v1198 != 0 {
		goto L172
	} else {
		goto L359
	}
L359:
	;
	F__ZN11Json_writer10add_doubleEd(m, v1197, v1195)
	mBase = m.M
	v1200 = m.ExcPending
	if v1200 != 0 {
		goto L172
	} else {
		goto L360
	}
L360:
	;
	goto L345
L361:
	;
	v1208 = int32(520)
	goto L363
L362:
	;
	v1208 = int32(516)
	goto L363
L363:
	;
	v1210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+v1208)), 0, 4)))
	if v1210 != 0 {
		goto L364
	} else {
		goto L365
	}
L364:
	;
	v1212 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8549262))
	mBase = m.M
	v1213 = m.ExcPending
	if v1213 != 0 {
		goto L172
	} else {
		goto L367
	}
L365:
	;
	goto L366
L366:
	;
	if l3 == int32(0) {
		goto L369
	} else {
		goto L370
	}
L367:
	;
	F__ZL10write_itemP11Json_writerP4Item(m, l2, v1210)
	mBase = m.M
	v1215 = m.ExcPending
	if v1215 != 0 {
		goto L172
	} else {
		goto L368
	}
L368:
	;
	goto L366
L369:
	;
	v1231 = int32(0)
	goto L381
L370:
	;
	v1219 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8680583))
	mBase = m.M
	v1220 = m.ExcPending
	if v1220 != 0 {
		goto L172
	} else {
		goto L371
	}
L371:
	;
	if v1156 != 0 {
		goto L372
	} else {
		goto L373
	}
L372:
	;
	F__ZN11Json_writer10add_doubleEd(m, l2, v1159)
	mBase = m.M
	v1222 = m.ExcPending
	if v1222 != 0 {
		goto L172
	} else {
		goto L375
	}
L373:
	;
	goto L374
L374:
	;
	F__ZN11Json_writer8add_nullEv(m, l2)
	mBase = m.M
	v1224 = m.ExcPending
	if v1224 != 0 {
		goto L172
	} else {
		goto L376
	}
L375:
	;
	goto L369
L376:
	;
	goto L369
L377:
	;
	v1494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 236, 4)))
	if v1494 != 0 {
		goto L493
	} else {
		goto L494
	}
L378:
	;
	v1454 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8478191))
	mBase = m.M
	v1455 = m.ExcPending
	if v1455 != 0 {
		goto L172
	} else {
		goto L483
	}
L379:
	;
	F__ZN11Json_writer8add_nullEv(m, l2)
	mBase = m.M
	v1451 = m.ExcPending
	if v1451 != 0 {
		goto L172
	} else {
		goto L482
	}
L380:
	;
	F__ZN11Json_writer10add_doubleEd(m, l2, v1447)
	mBase = m.M
	v1449 = m.ExcPending
	if v1449 != 0 {
		goto L172
	} else {
		goto L481
	}
L381:
	;
	v1249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 372, 4)))
	if v1249 <= v1231 {
		goto L384
	} else {
		goto L385
	}
L382:
	;
	v1441 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 624, 8)))
	v1447 = base.F64_mul(base.F64_div(base.F64_convert_i64_u(v1441), base.F64_convert_i64_u(v1312)), float64(100))
	goto L380
L383:
	;
	goto L382
L384:
	;
	v1251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 404, 1))))
	if v1251 != 0 {
		goto L387
	} else {
		goto L388
	}
L385:
	;
	goto L386
L386:
	;
	v1316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 368, 4)))
	v1320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1316+v1231<<(uint(int32(2))%32))), 0, 4)))
	switch v1320 - int32(5) {
	case 0:
		goto L426
	default:
		goto L422
	case 2:
		goto L425
	case 3:
		goto L434
	case 5:
		goto L436
	case 6:
		goto L435
	case 7:
		goto L440
	case 8:
		goto L439
	case 9:
		goto L438
	case 10:
		goto L437
	case 11:
		goto L430
	case 12:
		goto L431
	case 13:
		goto L424
	case 14:
		goto L432
	case 17:
		goto L433
	case 19:
		goto L429
	case 20:
		goto L428
	case 21:
		goto L427
	case 22:
		goto L423
	}
L387:
	;
	F__ZN11Json_writer10end_objectEv(m, l2)
	mBase = m.M
	v1253 = m.ExcPending
	if v1253 != 0 {
		goto L172
	} else {
		goto L390
	}
L388:
	;
	goto L389
L389:
	;
	v1254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 400, 4)))
	if v1254 != 0 {
		goto L391
	} else {
		goto L392
	}
L390:
	;
	goto L389
L391:
	;
	F__ZN11Json_writer10end_objectEv(m, l2)
	mBase = m.M
	v1256 = m.ExcPending
	if v1256 != 0 {
		goto L172
	} else {
		goto L394
	}
L392:
	;
	goto L393
L393:
	;
	v1257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 416, 4)))
	if v1257 == int32(0) {
		goto L377
	} else {
		goto L395
	}
L394:
	;
	goto L393
L395:
	;
	F__ZN11Json_writer10end_objectEv(m, l2)
	mBase = m.M
	v1261 = m.ExcPending
	if v1261 != 0 {
		goto L172
	} else {
		goto L396
	}
L396:
	;
	v1263 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8630836))
	mBase = m.M
	v1264 = m.ExcPending
	if v1264 != 0 {
		goto L172
	} else {
		goto L397
	}
L397:
	;
	v1267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 412, 1))))
	if v1267 != 0 {
		goto L398
	} else {
		goto L399
	}
L398:
	;
	v1268 = int32(8578398)
	goto L400
L399:
	;
	v1268 = int32(8456889)
	goto L400
L400:
	;
	F__ZN11Json_writer7add_strEPKc(m, v1263, v1268)
	mBase = m.M
	v1270 = m.ExcPending
	if v1270 != 0 {
		goto L172
	} else {
		goto L401
	}
L401:
	;
	v1272 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8610698))
	mBase = m.M
	v1273 = m.ExcPending
	if v1273 != 0 {
		goto L172
	} else {
		goto L402
	}
L402:
	;
	v1274 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 408, 4))))
	F__ZN11Json_writer8add_sizeEx(m, v1272, v1274)
	mBase = m.M
	v1276 = m.ExcPending
	if v1276 != 0 {
		goto L172
	} else {
		goto L403
	}
L403:
	;
	v1278 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8630900))
	mBase = m.M
	v1279 = m.ExcPending
	if v1279 != 0 {
		goto L172
	} else {
		goto L404
	}
L404:
	;
	v1280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 416, 4)))
	F__ZN11Json_writer7add_strEPKc(m, v1278, v1280)
	mBase = m.M
	v1282 = m.ExcPending
	if v1282 != 0 {
		goto L172
	} else {
		goto L405
	}
L405:
	;
	v1283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 432, 4)))
	if v1283 != 0 {
		goto L406
	} else {
		goto L407
	}
L406:
	;
	v1285 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8630811))
	mBase = m.M
	v1286 = m.ExcPending
	if v1286 != 0 {
		goto L172
	} else {
		goto L409
	}
L407:
	;
	goto L408
L408:
	;
	v1291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 516, 4)))
	if v1291 != 0 {
		goto L411
	} else {
		goto L412
	}
L409:
	;
	F__ZN11Json_writer7add_strERK6String(m, v1285, v79+int32(424))
	mBase = m.M
	v1290 = m.ExcPending
	if v1290 != 0 {
		goto L172
	} else {
		goto L410
	}
L410:
	;
	goto L408
L411:
	;
	v1293 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8549262))
	mBase = m.M
	v1294 = m.ExcPending
	if v1294 != 0 {
		goto L172
	} else {
		goto L414
	}
L412:
	;
	goto L413
L413:
	;
	if l3 == int32(0) {
		goto L377
	} else {
		goto L416
	}
L414:
	;
	v1295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 516, 4)))
	F__ZL10write_itemP11Json_writerP4Item(m, l2, v1295)
	mBase = m.M
	v1297 = m.ExcPending
	if v1297 != 0 {
		goto L172
	} else {
		goto L415
	}
L415:
	;
	goto L413
L416:
	;
	v1301 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8468744))
	mBase = m.M
	v1302 = m.ExcPending
	if v1302 != 0 {
		goto L172
	} else {
		goto L417
	}
L417:
	;
	v1303 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 672, 8)))
	F__ZN11Json_writer6add_llEx(m, v1301, v1303)
	mBase = m.M
	v1305 = m.ExcPending
	if v1305 != 0 {
		goto L172
	} else {
		goto L418
	}
L418:
	;
	v1307 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8680583))
	mBase = m.M
	v1308 = m.ExcPending
	if v1308 != 0 {
		goto L172
	} else {
		goto L419
	}
L419:
	;
	v1309 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 608, 8)))
	if v1309 == int64(0) {
		goto L379
	} else {
		goto L420
	}
L420:
	;
	v1312 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 616, 8)))
	if v1312 != int64(0) {
		goto L383
	} else {
		goto L421
	}
L421:
	;
	v1447 = float64(100)
	goto L380
L422:
	;
	v1231 = v1231 + int32(1)
	goto L381
L423:
	;
	v1434 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8549675))
	mBase = m.M
	v1435 = m.ExcPending
	if v1435 != 0 {
		goto L172
	} else {
		goto L479
	}
L424:
	;
	v1428 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8455546))
	mBase = m.M
	v1429 = m.ExcPending
	if v1429 != 0 {
		goto L172
	} else {
		goto L477
	}
L425:
	;
	v1422 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8460401))
	mBase = m.M
	v1423 = m.ExcPending
	if v1423 != 0 {
		goto L172
	} else {
		goto L475
	}
L426:
	;
	v1416 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8549245))
	mBase = m.M
	v1417 = m.ExcPending
	if v1417 != 0 {
		goto L172
	} else {
		goto L473
	}
L427:
	;
	v1410 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8549125))
	mBase = m.M
	v1411 = m.ExcPending
	if v1411 != 0 {
		goto L172
	} else {
		goto L471
	}
L428:
	;
	v1404 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8662287))
	mBase = m.M
	v1405 = m.ExcPending
	if v1405 != 0 {
		goto L172
	} else {
		goto L469
	}
L429:
	;
	v1398 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8662267))
	mBase = m.M
	v1399 = m.ExcPending
	if v1399 != 0 {
		goto L172
	} else {
		goto L467
	}
L430:
	;
	v1386 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8417907))
	mBase = m.M
	v1387 = m.ExcPending
	if v1387 != 0 {
		goto L172
	} else {
		goto L461
	}
L431:
	;
	v1379 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8630811))
	mBase = m.M
	v1380 = m.ExcPending
	if v1380 != 0 {
		goto L172
	} else {
		goto L459
	}
L432:
	;
	v1373 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8570193))
	mBase = m.M
	v1374 = m.ExcPending
	if v1374 != 0 {
		goto L172
	} else {
		goto L457
	}
L433:
	;
	v1366 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8593336))
	mBase = m.M
	v1367 = m.ExcPending
	if v1367 != 0 {
		goto L172
	} else {
		goto L455
	}
L434:
	;
	v1360 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8419696))
	mBase = m.M
	v1361 = m.ExcPending
	if v1361 != 0 {
		goto L172
	} else {
		goto L453
	}
L435:
	;
	v1354 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8414108))
	mBase = m.M
	v1355 = m.ExcPending
	if v1355 != 0 {
		goto L172
	} else {
		goto L451
	}
L436:
	;
	v1348 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8643075))
	mBase = m.M
	v1349 = m.ExcPending
	if v1349 != 0 {
		goto L172
	} else {
		goto L449
	}
L437:
	;
	v1342 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8486352))
	mBase = m.M
	v1343 = m.ExcPending
	if v1343 != 0 {
		goto L172
	} else {
		goto L447
	}
L438:
	;
	v1336 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8486352))
	mBase = m.M
	v1337 = m.ExcPending
	if v1337 != 0 {
		goto L172
	} else {
		goto L445
	}
L439:
	;
	v1330 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8486352))
	mBase = m.M
	v1331 = m.ExcPending
	if v1331 != 0 {
		goto L172
	} else {
		goto L443
	}
L440:
	;
	v1324 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8643131))
	mBase = m.M
	v1325 = m.ExcPending
	if v1325 != 0 {
		goto L172
	} else {
		goto L441
	}
L441:
	;
	F__ZN11Json_writer8add_boolEb(m, v1324, int32(1))
	mBase = m.M
	v1328 = m.ExcPending
	if v1328 != 0 {
		goto L172
	} else {
		goto L442
	}
L442:
	;
	goto L422
L443:
	;
	F__ZN11Json_writer6add_llEx(m, v1330, int64(0))
	mBase = m.M
	v1334 = m.ExcPending
	if v1334 != 0 {
		goto L172
	} else {
		goto L444
	}
L444:
	;
	goto L422
L445:
	;
	F__ZN11Json_writer6add_llEx(m, v1336, int64(1))
	mBase = m.M
	v1340 = m.ExcPending
	if v1340 != 0 {
		goto L172
	} else {
		goto L446
	}
L446:
	;
	goto L422
L447:
	;
	F__ZN11Json_writer7add_strEPKc(m, v1342, int32(8576305))
	mBase = m.M
	v1346 = m.ExcPending
	if v1346 != 0 {
		goto L172
	} else {
		goto L448
	}
L448:
	;
	goto L422
L449:
	;
	F__ZN11Json_writer8add_boolEb(m, v1348, int32(1))
	mBase = m.M
	v1352 = m.ExcPending
	if v1352 != 0 {
		goto L172
	} else {
		goto L450
	}
L450:
	;
	goto L422
L451:
	;
	F__ZN11Json_writer8add_boolEb(m, v1354, int32(1))
	mBase = m.M
	v1358 = m.ExcPending
	if v1358 != 0 {
		goto L172
	} else {
		goto L452
	}
L452:
	;
	goto L422
L453:
	;
	F__ZN11Json_writer8add_boolEb(m, v1360, int32(1))
	mBase = m.M
	v1364 = m.ExcPending
	if v1364 != 0 {
		goto L172
	} else {
		goto L454
	}
L454:
	;
	goto L422
L455:
	;
	F__ZN11Json_writer7add_strERK6String(m, v1366, v79+int32(180))
	mBase = m.M
	v1371 = m.ExcPending
	if v1371 != 0 {
		goto L172
	} else {
		goto L456
	}
L456:
	;
	goto L422
L457:
	;
	F__ZN11Json_writer8add_boolEb(m, v1373, int32(1))
	mBase = m.M
	v1377 = m.ExcPending
	if v1377 != 0 {
		goto L172
	} else {
		goto L458
	}
L458:
	;
	goto L422
L459:
	;
	F__ZN11Json_writer7add_strERK6String(m, v1379, v79+int32(124))
	mBase = m.M
	v1384 = m.ExcPending
	if v1384 != 0 {
		goto L172
	} else {
		goto L460
	}
L460:
	;
	goto L422
L461:
	;
	v1388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 266, 1))))
	if v1388 == int32(1) {
		goto L462
	} else {
		goto L463
	}
L462:
	;
	F__ZN11Json_writer7add_strEPKc(m, l2, int32(8604101))
	mBase = m.M
	v1393 = m.ExcPending
	if v1393 != 0 {
		goto L172
	} else {
		goto L465
	}
L463:
	;
	goto L464
L464:
	;
	F__ZN11Json_writer8add_boolEb(m, l2, int32(1))
	mBase = m.M
	v1396 = m.ExcPending
	if v1396 != 0 {
		goto L172
	} else {
		goto L466
	}
L465:
	;
	goto L422
L466:
	;
	goto L422
L467:
	;
	F__ZN11Json_writer8add_boolEb(m, v1398, int32(1))
	mBase = m.M
	v1402 = m.ExcPending
	if v1402 != 0 {
		goto L172
	} else {
		goto L468
	}
L468:
	;
	goto L422
L469:
	;
	F__ZN11Json_writer8add_boolEb(m, v1404, int32(1))
	mBase = m.M
	v1408 = m.ExcPending
	if v1408 != 0 {
		goto L172
	} else {
		goto L470
	}
L470:
	;
	goto L422
L471:
	;
	F__ZN11Json_writer8add_boolEb(m, v1410, int32(1))
	mBase = m.M
	v1414 = m.ExcPending
	if v1414 != 0 {
		goto L172
	} else {
		goto L472
	}
L472:
	;
	goto L422
L473:
	;
	F__ZN11Json_writer8add_boolEb(m, v1416, int32(1))
	mBase = m.M
	v1420 = m.ExcPending
	if v1420 != 0 {
		goto L172
	} else {
		goto L474
	}
L474:
	;
	goto L422
L475:
	;
	F__ZN11Json_writer8add_boolEb(m, v1422, int32(1))
	mBase = m.M
	v1426 = m.ExcPending
	if v1426 != 0 {
		goto L172
	} else {
		goto L476
	}
L476:
	;
	goto L422
L477:
	;
	F__ZN11Json_writer8add_boolEb(m, v1428, int32(1))
	mBase = m.M
	v1432 = m.ExcPending
	if v1432 != 0 {
		goto L172
	} else {
		goto L478
	}
L478:
	;
	goto L422
L479:
	;
	F__ZN11Json_writer7add_strEPKc(m, v1434, int32(8643064))
	mBase = m.M
	v1438 = m.ExcPending
	if v1438 != 0 {
		goto L172
	} else {
		goto L480
	}
L480:
	;
	goto L422
L481:
	;
	goto L378
L482:
	;
	goto L378
L483:
	;
	v1456 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 640, 8)))
	v1461 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395216, 0, 8)))
	F__ZN11Json_writer10add_doubleEd(m, l2, base.F64_div(base.F64_mul(base.F64_convert_i64_u(v1456), float64(1000)), base.F64_convert_i64_u(v1461)))
	mBase = m.M
	v1465 = m.ExcPending
	if v1465 != 0 {
		goto L172
	} else {
		goto L484
	}
L484:
	;
	v1467 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8478159))
	mBase = m.M
	v1468 = m.ExcPending
	if v1468 != 0 {
		goto L172
	} else {
		goto L485
	}
L485:
	;
	v1469 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 664, 8)))
	v1474 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395216, 0, 8)))
	F__ZN11Json_writer10add_doubleEd(m, v1467, base.F64_div(base.F64_mul(base.F64_convert_i64_u(v1469), float64(1000)), base.F64_convert_i64_u(v1474)))
	mBase = m.M
	v1478 = m.ExcPending
	if v1478 != 0 {
		goto L172
	} else {
		goto L486
	}
L486:
	;
	v1480 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8458330))
	mBase = m.M
	v1481 = m.ExcPending
	if v1481 != 0 {
		goto L172
	} else {
		goto L487
	}
L487:
	;
	v1482 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 672, 8)))
	if v1482 != int64(0) {
		goto L488
	} else {
		goto L489
	}
L488:
	;
	v1485 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 616, 8)))
	F__ZN11Json_writer10add_doubleEd(m, l2, base.F64_div(base.F64_convert_i64_u(v1485), base.F64_convert_i64_u(v1482)))
	mBase = m.M
	v1490 = m.ExcPending
	if v1490 != 0 {
		goto L172
	} else {
		goto L491
	}
L489:
	;
	goto L490
L490:
	;
	F__ZN11Json_writer8add_nullEv(m, l2)
	mBase = m.M
	v1492 = m.ExcPending
	if v1492 != 0 {
		goto L172
	} else {
		goto L492
	}
L491:
	;
	goto L377
L492:
	;
	goto L377
L493:
	;
	v1496 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8668145))
	mBase = m.M
	v1497 = m.ExcPending
	if v1497 != 0 {
		goto L172
	} else {
		goto L496
	}
L494:
	;
	goto L495
L495:
	;
	v1538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 240, 4)))
	if v1538 != 0 {
		goto L511
	} else {
		goto L512
	}
L496:
	;
	F__ZN11Json_writer12start_objectEv(m, v1496)
	mBase = m.M
	v1499 = m.ExcPending
	if v1499 != 0 {
		goto L172
	} else {
		goto L497
	}
L497:
	;
	v1500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 236, 4)))
	v1501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v1500) < base.Ui32(v1501) {
		goto L499
	} else {
		goto L500
	}
L498:
	;
	v1515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1514)), 0, 4)))
	v1516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1515)), 0, 4)))
	v1517 = m.T0[v1516].(func(*base.Module, int32) int32)(m, v1514)
	mBase = m.M
	v1518 = m.ExcPending
	if v1518 != 0 {
		goto L172
	} else {
		goto L504
	}
L499:
	;
	v1503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v1507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1503+v1500<<(uint(int32(2))%32))), 0, 4)))
	if v1507 != 0 {
		v1514 = v1507
		goto L498
	} else {
		goto L502
	}
L500:
	;
	goto L501
L501:
	;
	v1509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v1513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1509+v1500<<(uint(int32(2))%32))), 0, 4)))
	v1514 = v1513
	goto L498
L502:
	;
	goto L501
L503:
	;
	v1530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1514)), 0, 4)))
	v1531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1530)), 12, 4)))
	m.T0[v1531].(func(*base.Module, int32, int32, int32, int32))(m, v1514, l1, l2, l3)
	mBase = m.M
	v1533 = m.ExcPending
	if v1533 != 0 {
		goto L172
	} else {
		goto L509
	}
L504:
	;
	if v1517 != int32(1) {
		goto L503
	} else {
		goto L505
	}
L505:
	;
	v1521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1514)), 64, 1))))
	if v1521 != int32(1) {
		goto L503
	} else {
		goto L506
	}
L506:
	;
	v1525 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8578460))
	mBase = m.M
	v1526 = m.ExcPending
	if v1526 != 0 {
		goto L172
	} else {
		goto L507
	}
L507:
	;
	F__ZN11Json_writer6add_llEx(m, v1525, int64(1))
	mBase = m.M
	v1529 = m.ExcPending
	if v1529 != 0 {
		goto L172
	} else {
		goto L508
	}
L508:
	;
	goto L503
L509:
	;
	F__ZN11Json_writer10end_objectEv(m, l2)
	mBase = m.M
	v1535 = m.ExcPending
	if v1535 != 0 {
		goto L172
	} else {
		goto L510
	}
L510:
	;
	goto L495
L511:
	;
	v1540 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8668145))
	mBase = m.M
	v1541 = m.ExcPending
	if v1541 != 0 {
		goto L172
	} else {
		goto L514
	}
L512:
	;
	goto L513
L513:
	;
	v1575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 528, 4)))
	if v1575 != 0 {
		goto L525
	} else {
		goto L526
	}
L514:
	;
	F__ZN11Json_writer12start_objectEv(m, v1540)
	mBase = m.M
	v1543 = m.ExcPending
	if v1543 != 0 {
		goto L172
	} else {
		goto L515
	}
L515:
	;
	v1545 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8616524))
	mBase = m.M
	v1546 = m.ExcPending
	if v1546 != 0 {
		goto L172
	} else {
		goto L516
	}
L516:
	;
	F__ZN11Json_writer6add_llEx(m, v1545, int64(1))
	mBase = m.M
	v1549 = m.ExcPending
	if v1549 != 0 {
		goto L172
	} else {
		goto L517
	}
L517:
	;
	v1550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 240, 4)))
	v1551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v1550) < base.Ui32(v1551) {
		goto L519
	} else {
		goto L520
	}
L518:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1564)), 12, 4))) = int32(2)
	v1567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1564)), 0, 4)))
	v1568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1567)), 12, 4)))
	m.T0[v1568].(func(*base.Module, int32, int32, int32, int32))(m, v1564, l1, l2, l3)
	mBase = m.M
	v1570 = m.ExcPending
	if v1570 != 0 {
		goto L172
	} else {
		goto L523
	}
L519:
	;
	v1553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v1557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1553+v1550<<(uint(int32(2))%32))), 0, 4)))
	if v1557 != 0 {
		v1564 = v1557
		goto L518
	} else {
		goto L522
	}
L520:
	;
	goto L521
L521:
	;
	v1559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v1563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1559+v1550<<(uint(int32(2))%32))), 0, 4)))
	v1564 = v1563
	goto L518
L522:
	;
	goto L521
L523:
	;
	F__ZN11Json_writer10end_objectEv(m, l2)
	mBase = m.M
	v1572 = m.ExcPending
	if v1572 != 0 {
		goto L172
	} else {
		goto L524
	}
L524:
	;
	goto L513
L525:
	;
	v1577 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8668145))
	mBase = m.M
	v1578 = m.ExcPending
	if v1578 != 0 {
		goto L172
	} else {
		goto L528
	}
L526:
	;
	goto L527
L527:
	;
	v1595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 532, 4)))
	if v1595 != 0 {
		goto L534
	} else {
		goto L535
	}
L528:
	;
	F__ZN11Json_writer12start_objectEv(m, v1577)
	mBase = m.M
	v1580 = m.ExcPending
	if v1580 != 0 {
		goto L172
	} else {
		goto L529
	}
L529:
	;
	v1582 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8616524))
	mBase = m.M
	v1583 = m.ExcPending
	if v1583 != 0 {
		goto L172
	} else {
		goto L530
	}
L530:
	;
	F__ZN11Json_writer6add_llEx(m, v1582, int64(1))
	mBase = m.M
	v1586 = m.ExcPending
	if v1586 != 0 {
		goto L172
	} else {
		goto L531
	}
L531:
	;
	v1587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 528, 4)))
	v1588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1587)), 0, 4)))
	v1589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1588)), 12, 4)))
	m.T0[v1589].(func(*base.Module, int32, int32, int32, int32))(m, v1587, l1, l2, l3)
	mBase = m.M
	v1591 = m.ExcPending
	if v1591 != 0 {
		goto L172
	} else {
		goto L532
	}
L532:
	;
	F__ZN11Json_writer10end_objectEv(m, l2)
	mBase = m.M
	v1593 = m.ExcPending
	if v1593 != 0 {
		goto L172
	} else {
		goto L533
	}
L533:
	;
	goto L527
L534:
	;
	F__ZN11Json_writer10end_objectEv(m, l2)
	mBase = m.M
	v1597 = m.ExcPending
	if v1597 != 0 {
		goto L172
	} else {
		goto L537
	}
L535:
	;
	goto L536
L536:
	;
	F__ZN11Json_writer10end_objectEv(m, l2)
	mBase = m.M
	v1601 = m.ExcPending
	if v1601 != 0 {
		goto L172
	} else {
		goto L539
	}
L537:
	;
	F__ZN11Json_writer10end_objectEv(m, l2)
	mBase = m.M
	v1599 = m.ExcPending
	if v1599 != 0 {
		goto L172
	} else {
		goto L538
	}
L538:
	;
	goto L536
L539:
	;
	goto L171
L540:
	;
	v1632 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 28, 1))) = uint8(v1632)
	goto L543
L541:
	;
	goto L542
L542:
	;
	{
		m.ExcTag = uint32(v1625)
		m.ExcVals[0] = uint64(v1626)
		m.ExcPending = 1
	}
	goto L28
L543:
	;
	v1634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
	F_my_free(m, v1634)
	mBase = m.M
	v1636 = m.ExcPending
	if v1636 != 0 {
		goto L545
	} else {
		goto L546
	}
L544:
	;
	goto L542
L545:
	;
	m.ExcPending = 0
	m.G0 = v87
	F__ZSt9terminatev(m)
	mBase = m.M
	v1642 = m.ExcPending
	if v1642 != 0 {
		goto L28
	} else {
		goto L547
	}
L546:
	;
	goto L544
L547:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L548:
	;
	{
		m.ExcTag = uint32(v1667)
		m.ExcVals[0] = uint64(v1668)
		m.ExcPending = 1
	}
	goto L15
L549:
	;
	v1679 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 28, 1))) = uint8(v1679)
	goto L552
L550:
	;
	goto L551
L551:
	;
	v1690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 100, 4)))
	if v1690 == int32(0) {
		goto L557
	} else {
		goto L558
	}
L552:
	;
	v1681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
	F_my_free(m, v1681)
	mBase = m.M
	v1683 = m.ExcPending
	if v1683 != 0 {
		goto L554
	} else {
		goto L555
	}
L553:
	;
	goto L551
L554:
	;
	m.ExcPending = 0
	m.G0 = v87
	F__ZSt9terminatev(m)
	mBase = m.M
	v1689 = m.ExcPending
	if v1689 != 0 {
		goto L15
	} else {
		goto L556
	}
L555:
	;
	goto L553
L556:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L557:
	;
	m.G0 = v87 + int32(112)
	v1707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v1709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1707+v55)), 0, 4)))
	v1710 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1709)), 513, 1))))
	if v1710 != int32(1) {
		goto L12
	} else {
		goto L565
	}
L558:
	;
	v1693 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 108, 1))))
	if v1693&int32(1) != 0 {
		goto L557
	} else {
		goto L559
	}
L559:
	;
	goto L560
L560:
	;
	F__ZN11Json_writer10end_objectEv(m, v1690)
	mBase = m.M
	v1697 = m.ExcPending
	if v1697 != 0 {
		goto L562
	} else {
		goto L563
	}
L561:
	;
	goto L557
L562:
	;
	m.ExcPending = 0
	m.G0 = v87
	F__ZSt9terminatev(m)
	mBase = m.M
	v1703 = m.ExcPending
	if v1703 != 0 {
		goto L15
	} else {
		goto L564
	}
L563:
	;
	goto L561
L564:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L565:
	;
	F__ZN11Json_writer9end_arrayEv(m, l2)
	mBase = m.M
	v1714 = m.ExcPending
	if v1714 != 0 {
		goto L15
	} else {
		goto L566
	}
L566:
	;
	F__ZN11Json_writer10end_objectEv(m, l2)
	mBase = m.M
	v1716 = m.ExcPending
	if v1716 != 0 {
		goto L15
	} else {
		goto L567
	}
L567:
	;
	goto L14
L568:
	;
	{
		m.ExcTag = uint32(v1740)
		m.ExcVals[0] = uint64(v1741)
		m.ExcPending = 1
	}
	goto L4
L569:
	;
	goto L11
L570:
	;
	goto L573
L571:
	;
	goto L572
L572:
	;
	F__ZN12Explain_node31print_explain_json_for_childrenEP13Explain_queryP11Json_writerb(m, l0, l1, l2, l3)
	mBase = m.M
	v1785 = m.ExcPending
	if v1785 != 0 {
		goto L4
	} else {
		goto L578
	}
L573:
	;
	F__ZN11Json_writer9end_arrayEv(m, l2)
	mBase = m.M
	v1777 = m.ExcPending
	if v1777 != 0 {
		goto L575
	} else {
		goto L576
	}
L574:
	;
	goto L572
L575:
	;
	m.ExcPending = 0
	m.G0 = v26
	F__ZSt9terminatev(m)
	mBase = m.M
	v1783 = m.ExcPending
	if v1783 != 0 {
		goto L4
	} else {
		goto L577
	}
L576:
	;
	goto L574
L577:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L578:
	;
	m.G0 = v26 + int32(16)
	return
}
func F__ZN18Incident_log_eventD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16753616)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v7 != 0 {
		F_my_free(m, v7)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			m.ExcPending = 0
			m.G0 = v4
			F__ZSt9terminatev(m)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16749940)
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			if v20 == int32(0) {
				return l0
			} else {
				v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
				if v23&int32(1) == int32(0) {
					return l0
				} else {
					F_my_free(m, v20)
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return l0
					}
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16749940)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		if v20 == int32(0) {
			return l0
		} else {
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
			if v23&int32(1) == int32(0) {
				return l0
			} else {
				F_my_free(m, v20)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			}
		}
	}
}
func F__ZN18Range_rowid_filter5buildEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	v2 = int32(0)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 472, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 372, 1))))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1072, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1068, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 472, 4))) = v2
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 372, 1))) = uint8(v2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1068, 8))) = int64(274877906944)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	F__ZN5TABLE20prepare_for_positionEv(m, v28)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 392, 4)))
	if base.Ui32(v34) <= base.Ui32(int32(63)) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 392, 4))) = int32(64)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 340, 4)))
	v42 = m.T0[v41].(func(*base.Module, int32, int32) int32)(m, v17, int32(8))
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L1
	} else {
		goto L6
	}
L4:
	;
	v44 = int32(64)
	goto L5
L5:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 392, 4))) = v45
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 344, 4)))
	v50 = m.T0[v49].(func(*base.Module, int32, int32, int32) int32)(m, v17, int32(7), v45)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L1
	} else {
		goto L7
	}
L6:
	;
	v44 = v34
	goto L5
L7:
	;
	v52 = int32(2)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	v55 = m.T0[v54].(func(*base.Module, int32) int32)(m, v16)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L1
	} else {
		goto L9
	}
L8:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 20, 4)))
	m.T0[v119].(func(*base.Module, int32))(m, v16)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L1
	} else {
		goto L32
	}
L9:
	;
	if v55 != 0 {
		v112 = v52
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4)))
	v59 = m.T0[v58].(func(*base.Module, int32) int32)(m, v16)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	if v59 != 0 {
		v112 = v52
		goto L8
	} else {
		goto L12
	}
L12:
	;
	goto L14
L13:
	;
	F__ZN3THD17send_kill_messageEv(m, v23)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L1
	} else {
		goto L31
	}
L14:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 16, 4)))
	v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v16)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L1
	} else {
		goto L16
	}
L15:
	;
	v112 = int32(1)
	goto L8
L16:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 10404, 4)))
	if v79 != 0 {
		goto L13
	} else {
		goto L17
	}
L17:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 10632, 4)))
	if v80 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	F__ZN10Apc_target20process_apc_requestsEb(m, v23+int32(10624), int32(0))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L1
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	if v77 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L20
L22:
	;
	if v77 != int32(137) {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	goto L24
L24:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 316, 4)))
	m.T0[v91].(func(*base.Module, int32, int32))(m, v17, v89)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L1
	} else {
		goto L28
	}
L25:
	;
	v88 = int32(2)
	goto L27
L26:
	;
	v88 = int32(0)
	goto L27
L27:
	;
	v112 = v88
	goto L8
L28:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 124, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 8, 4)))
	v99 = m.T0[v98].(func(*base.Module, int32, int32, int32) int32)(m, v94, int32(0), v96)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L1
	} else {
		goto L29
	}
L29:
	;
	if v99 == int32(0) {
		goto L14
	} else {
		goto L30
	}
L30:
	;
	goto L15
L31:
	;
	v112 = v52
	goto L8
L32:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 392, 4)))
	if base.Ui32(v122) <= base.Ui32(int32(63)) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 392, 4))) = int32(64)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 340, 4)))
	v130 = m.T0[v129].(func(*base.Module, int32, int32) int32)(m, v17, int32(8))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L1
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	if v44 != int32(64) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	goto L35
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 392, 4))) = v44
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 344, 4)))
	v138 = m.T0[v137].(func(*base.Module, int32, int32, int32) int32)(m, v17, int32(7), v44)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L1
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 472, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1072, 4))) = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1068, 4))) = v20
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 372, 1))) = uint8(v18)
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 16, 4)))
	v149 = m.T0[v148].(func(*base.Module, int32) int32)(m, v146)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L1
	} else {
		goto L41
	}
L40:
	;
	goto L39
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 36, 4))) = v149
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 36, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 396, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 32, 4))) = int32(base.Ui32(v153*v154) >> (uint(int32(3)) % 32))
	if v112 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 20, 4)))
	m.T0[v164].(func(*base.Module, int32, int32, int32))(m, v161, int32(9633), v17)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L1
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	return v112
L45:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 4, 4)))
	v169 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 1080, 1))) = uint8(v169)
	goto L44
}
func F__ZN18Range_rowid_filter5checkEPc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	v3 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) int32)(m, v5)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if v8 == int32(0) {
			v34 = v3
			return v34
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
			v18 = m.T0[v17].(func(*base.Module, int32, int32, int32) int32)(m, v14, v15, l1)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4))) = v21 + int32(1)
				if v18 == int32(0) {
					v34 = v3
				} else {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4)))
					v28 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4))) = v27 + v28
					v34 = v28
				}
				return v34
			}
		}
	}
}
func F__ZN18cmp_item_timestamp3cmpEP4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v95 int64
	_ = v95
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v115 int32
	_ = v115
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v11 = m.G1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(372))), 0, 4)))
	v16 = F__ZN38Timestamp_or_zero_datetime_native_nullC2EP3THDP4Itemb(m, v7+int32(4), v14, l1, int32(1))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		v20 = int32(-1)
		v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
		if v21 != 0 {
			v129 = v20
		} else {
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 26, 1))))
			if v22&int32(1) != 0 {
				v129 = v20
			} else {
				v27 = l0 + int32(12)
				v28 = int32(0)
				v34 = m.G0
				v36 = v34 - int32(16)
				m.G0 = v36
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
				if v38 == v39 {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
					v43 = F_memcmp(m, v41, v42, v38)
					mBase = m.M
					v115 = v43
				} else {
					if v38 != 0 {
						v44 = int32(1)
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
						v47 = v38 - int32(5)
						if base.Ui32(v47) < base.Ui32(int32(3)) {
							v55 = v47<<(uint(v44)%32) + int32(2)
						} else {
							v55 = int32(0)
						}
						F__Z24my_timestamp_from_binaryP10my_timevalPKhj(m, v36, v45, v55)
						mBase = m.M
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
						if v58 == int32(0) {
							if v57 != 0 {
								v115 = v44
							} else {
								v107 = v28
								v115 = int32(0) - v107
							}
						} else {
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
							v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 8)))
							v71 = v61
							v72 = v58
							v73 = v62
							v74 = base.B2i32(v57 == int32(0))
							v75 = int32(1)
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
							v78 = v72 - int32(5)
							if base.Ui32(v78) < base.Ui32(int32(3)) {
								v86 = v78<<(uint(v75)%32) + int32(2)
							} else {
								v86 = int32(0)
							}
							F__Z24my_timestamp_from_binaryP10my_timevalPKhj(m, v36, v76, v86)
							mBase = m.M
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
							if v74 == int32(0) {
								if v88 == int32(0) {
									v115 = v75
								} else {
									v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 8)))
									if v73 < v95 {
										v115 = int32(-1)
									} else {
										if v95 < v73 {
											v115 = v75
										} else {
											v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
											if base.Ui32(v71) < base.Ui32(v100) {
												v115 = int32(-1)
											} else {
												v115 = base.B2i32(base.Ui32(v100) < base.Ui32(v71))
											}
										}
									}
								}
							} else {
								v107 = base.B2i32(v88 != int32(0))
								v115 = int32(0) - v107
							}
						}
					} else {
						if v39 == int32(0) {
							v107 = v28
							v115 = int32(0) - v107
						} else {
							v71 = v28
							v72 = v39
							v73 = int64(0)
							v74 = int32(1)
							v75 = int32(1)
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
							v78 = v72 - int32(5)
							if base.Ui32(v78) < base.Ui32(int32(3)) {
								v86 = v78<<(uint(v75)%32) + int32(2)
							} else {
								v86 = int32(0)
							}
							F__Z24my_timestamp_from_binaryP10my_timevalPKhj(m, v36, v76, v86)
							mBase = m.M
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
							if v74 == int32(0) {
								if v88 == int32(0) {
									v115 = v75
								} else {
									v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 8)))
									if v73 < v95 {
										v115 = int32(-1)
									} else {
										if v95 < v73 {
											v115 = v75
										} else {
											v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
											if base.Ui32(v71) < base.Ui32(v100) {
												v115 = int32(-1)
											} else {
												v115 = base.B2i32(base.Ui32(v100) < base.Ui32(v71))
											}
										}
									}
								}
							} else {
								v107 = base.B2i32(v88 != int32(0))
								v115 = int32(0) - v107
							}
						}
					}
				}
				m.G0 = v36 + int32(16)
				v129 = base.B2i32(v115 != int32(0))
			}
		}
		v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 1))))
		if v130 == int32(1) {
			v133 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 1))) = uint8(v133)
			v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
			F_my_free(m, v135)
			mBase = m.M
			v137 = m.ExcPending
			if v137 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v143 = m.ExcPending
				if v143 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				m.G0 = v7 + int32(32)
				return v129
			}
		} else {
			m.G0 = v7 + int32(32)
			return v129
		}
	}
}
func F__ZN19Dummy_error_handler16handle_conditionEP3THDjPKcPN21Sql_state_errno_level18enum_warning_levelES3_PP13Sql_condition(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v8 + int32(1)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v12 == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = l2
	} else {
	}
	return int32(1)
}
func F__ZN19Interval_DDhhmmssff37push_warning_wrong_or_truncated_valueEP3THDRK7ErrConvi(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	v6 = m.G0
	v8 = v6 - int32(560)
	m.G0 = v8
	if l2&int32(2) != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
		m.T0[v15].(func(*base.Module, int32, int32))(m, v8+int32(48), l1)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519940, 0, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2100, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4))) = int32(8785753)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4))) = v18
			v34 = m.T0[v21].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v8+int32(48), int32(512), v24, v8+int32(32))
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return
			} else {
				F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l0, int32(1), int32(1292), v8+int32(48))
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return
				} else {
					m.G0 = v8 + int32(560)
					return
				}
			}
		}
	} else {
		if l2&int32(13) != 0 {
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
			m.T0[v47].(func(*base.Module, int32, int32))(m, v8+int32(48), l1)
			mBase = m.M
			v49 = m.ExcPending
			if v49 != 0 {
				return
			} else {
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4)))
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519940, 0, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 40, 4)))
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 1168, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = int32(8785753)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v50
				v66 = m.T0[v53].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v8+int32(48), int32(512), v56, v8+int32(16))
				mBase = m.M
				v67 = m.ExcPending
				if v67 != 0 {
					return
				} else {
					F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l0, int32(1), int32(1292), v8+int32(48))
					mBase = m.M
					v73 = m.ExcPending
					if v73 != 0 {
						return
					} else {
						m.G0 = v8 + int32(560)
						return
					}
				}
			}
		} else {
			if l2&int32(16) == int32(0) {
				m.G0 = v8 + int32(560)
				return
			} else {
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4)))
				m.T0[v81].(func(*base.Module, int32, int32))(m, v8+int32(48), l1)
				mBase = m.M
				v83 = m.ExcPending
				if v83 != 0 {
					return
				} else {
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4)))
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519940, 0, 4)))
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 40, 4)))
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 1168, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(8785753)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v84
					v98 = m.T0[v87].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v8+int32(48), int32(512), v90, v8)
					mBase = m.M
					v99 = m.ExcPending
					if v99 != 0 {
						return
					} else {
						F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l0, int32(0), int32(1292), v8+int32(48))
						mBase = m.M
						v105 = m.ExcPending
						if v105 != 0 {
							return
						} else {
							m.G0 = v8 + int32(560)
							return
						}
					}
				}
			}
		}
	}
}
func F__ZN19Materialized_cursor16export_structureEP3THDP19Row_definition_list(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v35 int64
	_ = v35
	var v37 int64
	_ = v37
	var v40 int64
	_ = v40
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int64
	_ = v81
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v136 int32
	_ = v136
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 116, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v15 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v136
L2:
	;
	v19 = v15
	v22 = v14
	goto L5
L3:
	;
	goto L4
L4:
	;
	v136 = int32(0)
	goto L1
L5:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v25 = v24
	goto L9
L6:
	;
	goto L4
L7:
	;
	v74 = int32(1)
	if v58 == int32(0) {
		v136 = v74
		goto L1
	} else {
		goto L23
	}
L8:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v67
	F_my_error(m, int32(1060), int32(0), v12)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L14
	} else {
		goto L22
	}
L9:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	if v33 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L17
L11:
	;
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 40, 8)))
	v37 = int64(32)
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 8)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	v49 = m.T0[v48].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v35), base.I32_wrap_i64(int64(base.Ui64(v35)>>(uint(v37)%64))), base.I32_wrap_i64(v40), base.I32_wrap_i64(int64(base.Ui64(v40)>>(uint(v37)%64))), int32(0))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	goto L10
L14:
	;
	return int32(0)
L15:
	;
	if v49 == int32(0) {
		goto L8
	} else {
		goto L16
	}
L16:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v25 = v55
	goto L9
L17:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v58 = F_alloc_root(m, v56, int32(136))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L14
	} else {
		goto L21
	}
L20:
	;
	goto L7
L21:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L22:
	;
	v136 = int32(1)
	goto L1
L23:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v79 = F__ZN17Column_definitionC2EP3THDP5FieldS3_(m, v58, l1, v77, int32(0))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L14
	} else {
		goto L24
	}
L24:
	;
	v81 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 116, 8))) = v81
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 128, 8))) = v81
	v85 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 124, 1))) = uint8(v85)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 68, 4))) = v87 & int32(-2)
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v92 = F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root(m, v79, l1, v91)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L14
	} else {
		goto L25
	}
L25:
	;
	if v92 != 0 {
		v136 = v74
		goto L1
	} else {
		goto L26
	}
L26:
	;
	goto L27
L27:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v96 = F_alloc_root(m, v94, int32(8))
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v96 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L29:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L14
	} else {
		goto L31
	}
L30:
	;
	goto L28
L31:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L32:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = int32(0)
	v136 = v74
	goto L1
L33:
	;
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4))) = v79
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4))) = int32(18584248)
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v96
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v115
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v117 + int32(1)
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v121 != 0 {
		v19 = v121
		v22 = v22 + int32(4)
		goto L5
	} else {
		goto L35
	}
L35:
	;
	goto L6
}
func F__ZN19Materialized_cursor5closeEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	F__ZN11Query_arena10free_itemsEv(m, l0)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1568, 1))))
		if v8 == int32(1) {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
			v13 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 352, 4))) = v13
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 404, 4))) = v13
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 644, 4)))
			v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, v12)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 592, 4)))
				v25, v25__h = base.Simd_p_v128_load_rng(m, v22, int32(576), int32(560), int32(32))
				v27, v27__h = base.Simd_p_v128_load_nc(m, v22, int32(560))
				v28 = int32(20)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l0 + v28
				base.Simd_p_v128_store(m, l0, v28, v27, v27__h)
				base.Simd_p_v128_store(m, l0, int32(36), v25, v25__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v23
				v36 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 568, 4))) = v36
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 564, 4))) = v36
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 560, 4))) = v36
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 572, 4))) = v36
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4)))
				F__Z14free_tmp_tableP3THDP5TABLE(m, v48, v47)
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4))) = int32(0)
					return
				}
			}
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 592, 4)))
			v25, v25__h = base.Simd_p_v128_load_rng(m, v22, int32(576), int32(560), int32(32))
			v27, v27__h = base.Simd_p_v128_load_nc(m, v22, int32(560))
			v28 = int32(20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l0 + v28
			base.Simd_p_v128_store(m, l0, v28, v27, v27__h)
			base.Simd_p_v128_store(m, l0, int32(36), v25, v25__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v23
			v36 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 568, 4))) = v36
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 564, 4))) = v36
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 560, 4))) = v36
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 572, 4))) = v36
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4)))
			F__Z14free_tmp_tableP3THDP5TABLE(m, v48, v47)
			mBase = m.M
			v50 = m.ExcPending
			if v50 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4))) = int32(0)
				return
			}
		}
	}
}
func F__ZN19Row_definition_list37adjust_formal_params_to_actual_paramsEP3THDP4ListI4ItemE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	v6 = l0
	v7 = l1
	goto L2
L1:
	;
	return v31
L2:
	;
	v11 = int32(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	if v13 == v11 {
		v31 = v11
		goto L1
	} else {
		goto L4
	}
L3:
	;
	v31 = int32(1)
	goto L1
L4:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	if v17 == int32(0) {
		v31 = v11
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 180, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32, int32, int32) int32)(m, v20, v13, v17)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(0)
L7:
	;
	if v23 == int32(0) {
		v6 = v12
		v7 = v16
		goto L2
	} else {
		goto L8
	}
L8:
	;
	goto L3
}
func F__ZN19Sql_cmd_grant_proxy7executeEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v42 int32
	_ = v42
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10064, 8))) = int64(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
	if v6 != 0 {
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 564, 1))))
		if v7 != 0 {
		} else {
			v8 = int64(0)
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 556, 4)))
			switch v12 - int32(3) {
			case 0:
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 688, 4)))
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 60, 4)))
				v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 536, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 536, 8))) = v17 + v8
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 552, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 552, 4))) = v16 + v20
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 544, 8))) = v8
				v42 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(18))), 0, 1))) = uint8(v42)
			default:
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 688, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 60, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 552, 4))) = v24
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 536, 8))) = v8
				v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 564, 1))))
				if v29 != 0 {
					v30 = int32(3)
				} else {
					v30 = int32(1)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 556, 4))) = v30
				if v29 == int32(0) {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 560, 4))) = int32(3)
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 544, 8))) = v8
				v42 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(18))), 0, 1))) = uint8(v42)
			case 2, 3:
			}
		}
	} else {
		v8 = int64(0)
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 556, 4)))
		switch v12 - int32(3) {
		case 0:
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 688, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 60, 4)))
			v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 536, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 536, 8))) = v17 + v8
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 552, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 552, 4))) = v16 + v20
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 544, 8))) = v8
			v42 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(18))), 0, 1))) = uint8(v42)
		default:
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 688, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 60, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 552, 4))) = v24
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 536, 8))) = v8
			v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 564, 1))))
			if v29 != 0 {
				v30 = int32(3)
			} else {
				v30 = int32(1)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 556, 4))) = v30
			if v29 == int32(0) {
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 560, 4))) = int32(3)
			}
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 544, 8))) = v8
			v42 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(18))), 0, 1))) = uint8(v42)
		case 2, 3:
		}
	}
	return int32(0)
}
func F__ZN19TRP_INDEX_INTERSECT10make_quickEP5PARAMbP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v73 int64
	_ = v73
	var v78 int64
	_ = v78
	var v80 float64
	_ = v80
	var v82 int64
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	v9 = m.G0
	v11 = F__Znwm(m, int32(216))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v15 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = v15
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 1))) = uint8(v15)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16755276)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 168, 4))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 112, 4))) = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4))) = int32(18584248)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 8))) = int64(64)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 108, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4))) = v11 + int32(56)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v38
	goto L3
L3:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412684, 0, 4)))
	v45 = v11 + int32(72)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 2284, 4)))
	F__Z14init_sql_allocjP11st_mem_rootjjm(m, v43, v45, v46, int32(0), int32(65536))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16761920)
	v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = v78
	v80 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = v80
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 208, 8))) = v82
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v84 == v85 {
		v156 = v11
		goto L16
	} else {
		goto L17
	}
L5:
	;
	v51 = int32(m.ExcTag)
	v52 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v9
	goto L7
L6:
	;
	goto L4
L7:
	;
	F__Z15end_read_recordP11READ_RECORD(m, v11+int32(112))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v11 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L1
	} else {
		goto L11
	}
L10:
	;
	goto L8
L11:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L12:
	;
	{
		m.ExcTag = uint32(v51)
		m.ExcVals[0] = uint64(v52)
		m.ExcPending = 1
	}
	goto L1
L13:
	;
	F_dlfree(m, v11)
	mBase = m.M
	goto L12
L14:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v66 == int32(0) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v70 = F_malloc_usable_size(m, v11)
	mBase = m.M
	v73 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v70))
	goto L13
L16:
	;
	return v156
L17:
	;
	v91 = v84
	goto L18
L18:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v99 = m.T0[v98].(func(*base.Module, int32, int32, int32, int32) int32)(m, v95, l1, int32(0), v45)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L1
	} else {
		goto L21
	}
L19:
	;
	v156 = v11
	goto L16
L20:
	;
	v151 = v91 + int32(4)
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v151 != v152 {
		v91 = v151
		goto L18
	} else {
		goto L38
	}
L21:
	;
	if v99 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 112, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 28, 4)))
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+v105*int32(120))), 9, 1))))
	if v109&int32(2) != 0 {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	goto L24
L24:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
	m.T0[v145].(func(*base.Module, int32))(m, v11)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L1
	} else {
		goto L37
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 68, 4))) = v99
	goto L20
L26:
	;
	goto L27
L27:
	;
	goto L28
L28:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 108, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 20, 4)))
	v116 = F_alloc_root(m, v114, int32(8))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v116 != 0 {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L1
	} else {
		goto L32
	}
L31:
	;
	goto L29
L32:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4, 4))) = v99
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = int32(18584248)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4))) = v116
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4))) = v130
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 4))) = v132 + int32(1)
	goto L20
L34:
	;
	goto L35
L35:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4))) = int32(0)
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 4, 4)))
	m.T0[v140].(func(*base.Module, int32))(m, v99)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L1
	} else {
		goto L36
	}
L36:
	;
	goto L24
L37:
	;
	v156 = int32(0)
	goto L16
L38:
	;
	goto L19
}
func F__ZN19Virtual_column_info8fix_exprEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int64
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	v7 = m.G0
	v9 = v7 - int32(800)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = int32(1)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v16 = l0 + int32(12)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32, int32, int32) int32)(m, v14, l1, v16)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v11
		if v19 == int32(0) {
			m.G0 = v9 + int32(800)
			return v19
		} else {
			v26 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(18519724)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 2))) = uint16(v26)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 8))) = int64(3289944948736)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v9 + int32(34)
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
			F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m, v37, v9+int32(12), int32(41625), int32(0))
			mBase = m.M
			v43 = m.ExcPending
			if v43 != 0 {
				v53 = int32(m.ExcTag)
				v54 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))))
				if v57 == int32(1) {
					v60 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))) = uint8(v60)
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
					F_my_free(m, v62)
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v70 = m.ExcPending
						if v70 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v53)
							m.ExcVals[0] = uint64(v54)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v53)
						m.ExcVals[0] = uint64(v54)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v46 = F__ZN13Binary_string10c_ptr_safeEv(m, v9+int32(16))
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					v53 = int32(m.ExcTag)
					v54 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))))
					if v57 == int32(1) {
						v60 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))) = uint8(v60)
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
						F_my_free(m, v62)
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v70 = m.ExcPending
							if v70 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v53)
								m.ExcVals[0] = uint64(v54)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v53)
							m.ExcVals[0] = uint64(v54)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v46
					F_my_error(m, int32(4027), int32(0), v9)
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						v53 = int32(m.ExcTag)
						v54 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))))
						if v57 == int32(1) {
							v60 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))) = uint8(v60)
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
							F_my_free(m, v62)
							mBase = m.M
							v64 = m.ExcPending
							if v64 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v70 = m.ExcPending
								if v70 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v53)
									m.ExcVals[0] = uint64(v54)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v53)
								m.ExcVals[0] = uint64(v54)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))))
						if v72 != int32(1) {
							m.G0 = v9 + int32(800)
							return v19
						} else {
							v75 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))) = uint8(v75)
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
							F_my_free(m, v77)
							mBase = m.M
							v79 = m.ExcPending
							if v79 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v9 + int32(800)
								return v19
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN19sequence_definition16check_and_adjustEP3THDbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v28 int64
	_ = v28
	var v31 int64
	_ = v31
	var v36 int64
	_ = v36
	var v38 int64
	_ = v38
	var v39 int32
	_ = v39
	var v44 int64
	_ = v44
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v81 int64
	_ = v81
	var v85 int64
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v176 int64
	_ = v176
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v187 int64
	_ = v187
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v273 int64
	_ = v273
	var v279 int64
	_ = v279
	var v283 int64
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v322 int64
	_ = v322
	var v324 int32
	_ = v324
	var v327 int64
	_ = v327
	var v328 int32
	_ = v328
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v436 int64
	_ = v436
	var v445 int32
	_ = v445
	var v452 int64
	_ = v452
	var v455 int32
	_ = v455
	var v457 int64
	_ = v457
	var v460 int64
	_ = v460
	var v461 int32
	_ = v461
	var v462 int64
	_ = v462
	var v467 int64
	_ = v467
	var v468 int64
	_ = v468
	var v470 int64
	_ = v470
	var v475 int64
	_ = v475
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v485 int64
	_ = v485
	var v486 int32
	_ = v486
	var v490 int64
	_ = v490
	var v496 int64
	_ = v496
	var v497 int64
	_ = v497
	var v499 int64
	_ = v499
	var v504 int64
	_ = v504
	var v506 int64
	_ = v506
	var v507 int64
	_ = v507
	var v509 int64
	_ = v509
	var v513 int64
	_ = v513
	var v520 int64
	_ = v520
	var v522 int64
	_ = v522
	var v527 int32
	_ = v527
	var v528 int64
	_ = v528
	var v531 int64
	_ = v531
	var v536 int64
	_ = v536
	var v539 int64
	_ = v539
	var v541 int64
	_ = v541
	var v542 int32
	_ = v542
	var v546 int64
	_ = v546
	var v551 int64
	_ = v551
	var v556 int64
	_ = v556
	var v560 int64
	_ = v560
	var v565 int64
	_ = v565
	var v570 int64
	_ = v570
	var v574 int32
	_ = v574
	var v583 int32
	_ = v583
	v14 = m.G0
	v16 = v14 - int32(32)
	m.G0 = v16
	v18 = int32(1)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if base.Ui32(int32(9)) < base.Ui32(v19) {
		v583 = v18
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v16 + int32(32)
	return v583
L2:
	;
	if int32(1)<<(uint(v19)%32)&int32(782) == int32(0) {
		v583 = v18
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	if v28 < int64(0) {
		v574 = v18
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v583 = v574
	goto L1
L5:
	;
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8))) = v31
	if v31 == int64(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v36 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27400996, 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8))) = v36
	v38 = v36
	goto L8
L7:
	;
	v38 = v31
	goto L8
L8:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 133, 1))))
	if v39&int32(2) == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 133, 1))))
	if v181&int32(4) == int32(0) {
		goto L55
	} else {
		goto L56
	}
L10:
	;
	v44 = int64(1)
	if int64(0) <= v38 {
		v81 = v44
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	v85 = F__ZN19sequence_definition14truncate_valueERK15Longlong_hybrid(m, l0, l0+int32(32))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L23
	} else {
		goto L26
	}
L13:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v81
	goto L9
L14:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	if v47 != 0 {
		v81 = v44
		goto L13
	} else {
		goto L15
	}
L15:
	;
	if base.Ui32(v19) <= base.Ui32(int32(255)) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	if v56 == int32(1) {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19<<(uint(int32(2))%32))), 16990664, 4)))
	v55 = v54
	goto L19
L18:
	;
	v55 = int32(18767864)
	goto L19
L19:
	;
	goto L16
L20:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 140, 4)))
	v61 = m.T0[v60].(func(*base.Module, int32) int32)(m, v55)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	v65 = v55
	goto L22
L22:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 440, 4)))
	v70 = m.T0[v69].(func(*base.Module, int32, int32) int32)(m, v65, int32(0))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L23
	} else {
		goto L25
	}
L23:
	;
	return int32(0)
L24:
	;
	v65 = v61
	goto L22
L25:
	;
	v81 = int64(-1)<<(uint(base.I64_extend_i32_u(v70<<(uint(int32(3))%32)-int32(1)))%64) | int64(1)
	goto L13
L26:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v85
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	if base.B2i32(v85 == int64(0))&(v90&int32(1)) == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	if v90&int32(1) != 0 {
		goto L9
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 1168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = int32(8772865)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = int32(8744223)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(0), int32(1292), v131, v16+int32(16))
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L23
	} else {
		goto L41
	}
L30:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if base.Ui32(v98) <= base.Ui32(int32(255)) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	if v107 == int32(1) {
		goto L35
	} else {
		goto L36
	}
L32:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98<<(uint(int32(2))%32))), 16990664, 4)))
	v106 = v105
	goto L34
L33:
	;
	v106 = int32(18767864)
	goto L34
L34:
	;
	goto L31
L35:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 140, 4)))
	v112 = m.T0[v111].(func(*base.Module, int32) int32)(m, v106)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L23
	} else {
		goto L38
	}
L36:
	;
	v114 = v106
	goto L37
L37:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 440, 4)))
	v119 = m.T0[v118].(func(*base.Module, int32, int32) int32)(m, v114, int32(0))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L23
	} else {
		goto L39
	}
L38:
	;
	v114 = v112
	goto L37
L39:
	;
	if int64(-1)<<(uint(base.I64_extend_i32_u(v119<<(uint(int32(3))%32)-int32(1)))%64) < v85 {
		goto L9
	} else {
		goto L40
	}
L40:
	;
	goto L29
L41:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	if v143 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v176 = int64(1)
	goto L44
L43:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if base.Ui32(v144) <= base.Ui32(int32(255)) {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v176
	goto L9
L45:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	if v153 == int32(1) {
		goto L49
	} else {
		goto L50
	}
L46:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144<<(uint(int32(2))%32))), 16990664, 4)))
	v152 = v151
	goto L48
L47:
	;
	v152 = int32(18767864)
	goto L48
L48:
	;
	goto L45
L49:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 140, 4)))
	v158 = m.T0[v157].(func(*base.Module, int32) int32)(m, v152)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L23
	} else {
		goto L52
	}
L50:
	;
	v160 = v152
	goto L51
L51:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 440, 4)))
	v165 = m.T0[v164].(func(*base.Module, int32, int32) int32)(m, v160, int32(0))
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L23
	} else {
		goto L53
	}
L52:
	;
	v160 = v158
	goto L51
L53:
	;
	v176 = int64(-1)<<(uint(base.I64_extend_i32_u(v165<<(uint(int32(3))%32)-int32(1)))%64) | int64(1)
	goto L44
L54:
	;
	v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 1))))
	if v445&int32(4) == int32(0) {
		goto L142
	} else {
		goto L143
	}
L55:
	;
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8)))
	if v187 <= int64(0) {
		goto L63
	} else {
		goto L64
	}
L56:
	;
	goto L57
L57:
	;
	v283 = F__ZN19sequence_definition14truncate_valueERK15Longlong_hybrid(m, l0, l0+int32(48))
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L23
	} else {
		goto L88
	}
L58:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v279
	goto L54
L59:
	;
	v279 = v273 - int64(2)
	goto L58
L60:
	;
	if base.Ui32(v203) <= base.Ui32(int32(255)) {
		goto L80
	} else {
		goto L81
	}
L61:
	;
	if base.Ui32(v214) <= base.Ui32(int32(255)) {
		goto L71
	} else {
		goto L72
	}
L62:
	;
	v214 = v195
	v215 = l0 + int32(140)
	goto L61
L63:
	;
	if v186&int32(1) == int32(0) {
		v279 = int64(-1)
		goto L58
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	v200 = l0 + int32(140)
	v202 = v186 & int32(1)
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if v202&base.B2i32(v203 != int32(8)) != 0 {
		v214 = v203
		v215 = v200
		goto L61
	} else {
		goto L68
	}
L66:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if v195 != int32(8) {
		goto L62
	} else {
		goto L67
	}
L67:
	;
	v273 = int64(0)
	goto L59
L68:
	;
	if v202 == int32(0) {
		goto L60
	} else {
		goto L69
	}
L69:
	;
	v273 = int64(0)
	goto L59
L70:
	;
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 1))))
	if v224 == int32(1) {
		goto L74
	} else {
		goto L75
	}
L71:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214<<(uint(int32(2))%32))), 16990664, 4)))
	v223 = v222
	goto L73
L72:
	;
	v223 = int32(18767864)
	goto L73
L73:
	;
	goto L70
L74:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 140, 4)))
	v229 = m.T0[v228].(func(*base.Module, int32) int32)(m, v223)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L23
	} else {
		goto L77
	}
L75:
	;
	v231 = v223
	goto L76
L76:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 440, 4)))
	v236 = m.T0[v235].(func(*base.Module, int32, int32) int32)(m, v231, int32(0))
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L23
	} else {
		goto L78
	}
L77:
	;
	v231 = v229
	goto L76
L78:
	;
	v273 = int64(1) << (uint(base.I64_extend_i32_u(v236<<(uint(int32(3))%32))) % 64)
	goto L59
L79:
	;
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))))
	if v250 == int32(1) {
		goto L83
	} else {
		goto L84
	}
L80:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203<<(uint(int32(2))%32))), 16990664, 4)))
	v249 = v248
	goto L82
L81:
	;
	v249 = int32(18767864)
	goto L82
L82:
	;
	goto L79
L83:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 140, 4)))
	v255 = m.T0[v254].(func(*base.Module, int32) int32)(m, v249)
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L23
	} else {
		goto L86
	}
L84:
	;
	v257 = v249
	goto L85
L85:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 440, 4)))
	v262 = m.T0[v261].(func(*base.Module, int32, int32) int32)(m, v257, int32(0))
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L23
	} else {
		goto L87
	}
L86:
	;
	v257 = v255
	goto L85
L87:
	;
	v273 = int64(1) << (uint(base.I64_extend_i32_u(v262<<(uint(int32(3))%32)-int32(1))) % 64)
	goto L59
L88:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v283
	v286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	if v286 == int32(1) {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 1168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = int32(8772841)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(8744223)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(0), int32(1292), v365, v16)
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		goto L23
	} else {
		goto L117
	}
L90:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if v290 != int32(8) {
		goto L93
	} else {
		goto L94
	}
L91:
	;
	goto L92
L92:
	;
	v327 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if base.Ui32(v328) <= base.Ui32(int32(255)) {
		goto L108
	} else {
		goto L109
	}
L93:
	;
	if base.Ui32(v290) <= base.Ui32(int32(255)) {
		goto L97
	} else {
		goto L98
	}
L94:
	;
	v322 = int64(-1)
	goto L95
L95:
	;
	if base.Ui64(v322) <= base.Ui64(v283) {
		goto L89
	} else {
		goto L105
	}
L96:
	;
	v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	if v301 == int32(1) {
		goto L100
	} else {
		goto L101
	}
L97:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290<<(uint(int32(2))%32))), 16990664, 4)))
	v300 = v299
	goto L99
L98:
	;
	v300 = int32(18767864)
	goto L99
L99:
	;
	goto L96
L100:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 140, 4)))
	v306 = m.T0[v305].(func(*base.Module, int32) int32)(m, v300)
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L23
	} else {
		goto L103
	}
L101:
	;
	v308 = v300
	goto L102
L102:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 440, 4)))
	v313 = m.T0[v312].(func(*base.Module, int32, int32) int32)(m, v308, int32(0))
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L23
	} else {
		goto L104
	}
L103:
	;
	v308 = v306
	goto L102
L104:
	;
	v322 = int64(-1)<<(uint(base.I64_extend_i32_u(v313<<(uint(int32(3))%32)))%64) ^ int64(-1)
	goto L95
L105:
	;
	v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	if v324 != 0 {
		goto L54
	} else {
		goto L106
	}
L106:
	;
	goto L92
L107:
	;
	v337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	if v337 == int32(1) {
		goto L111
	} else {
		goto L112
	}
L108:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328<<(uint(int32(2))%32))), 16990664, 4)))
	v336 = v335
	goto L110
L109:
	;
	v336 = int32(18767864)
	goto L110
L110:
	;
	goto L107
L111:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4)))
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 140, 4)))
	v342 = m.T0[v341].(func(*base.Module, int32) int32)(m, v336)
	mBase = m.M
	v343 = m.ExcPending
	if v343 != 0 {
		goto L23
	} else {
		goto L114
	}
L112:
	;
	v344 = v336
	goto L113
L113:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 440, 4)))
	v349 = m.T0[v348].(func(*base.Module, int32, int32) int32)(m, v344, int32(0))
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L23
	} else {
		goto L115
	}
L114:
	;
	v344 = v342
	goto L113
L115:
	;
	if v327 < int64(-1)<<(uint(base.I64_extend_i32_u(v349<<(uint(int32(3))%32)-int32(1)))%64)^int64(-1) {
		goto L54
	} else {
		goto L116
	}
L116:
	;
	goto L89
L117:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	if v375 != int32(1) {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v436 - int64(2)
	goto L54
L119:
	;
	if v375 != 0 {
		v436 = int64(0)
		goto L118
	} else {
		goto L131
	}
L120:
	;
	if v374 == int32(8) {
		goto L119
	} else {
		goto L121
	}
L121:
	;
	if base.Ui32(v374) <= base.Ui32(int32(255)) {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	if v388 == int32(1) {
		goto L126
	} else {
		goto L127
	}
L123:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374<<(uint(int32(2))%32))), 16990664, 4)))
	v387 = v386
	goto L125
L124:
	;
	v387 = int32(18767864)
	goto L125
L125:
	;
	goto L122
L126:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 4)))
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 140, 4)))
	v393 = m.T0[v392].(func(*base.Module, int32) int32)(m, v387)
	mBase = m.M
	v394 = m.ExcPending
	if v394 != 0 {
		goto L23
	} else {
		goto L129
	}
L127:
	;
	v395 = v387
	goto L128
L128:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 440, 4)))
	v400 = m.T0[v399].(func(*base.Module, int32, int32) int32)(m, v395, int32(0))
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L23
	} else {
		goto L130
	}
L129:
	;
	v395 = v393
	goto L128
L130:
	;
	v436 = int64(1) << (uint(base.I64_extend_i32_u(v400<<(uint(int32(3))%32))) % 64)
	goto L118
L131:
	;
	if base.Ui32(v374) <= base.Ui32(int32(255)) {
		goto L133
	} else {
		goto L134
	}
L132:
	;
	v415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	if v415 == int32(1) {
		goto L136
	} else {
		goto L137
	}
L133:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374<<(uint(int32(2))%32))), 16990664, 4)))
	v414 = v413
	goto L135
L134:
	;
	v414 = int32(18767864)
	goto L135
L135:
	;
	goto L132
L136:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 4)))
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 140, 4)))
	v420 = m.T0[v419].(func(*base.Module, int32) int32)(m, v414)
	mBase = m.M
	v421 = m.ExcPending
	if v421 != 0 {
		goto L23
	} else {
		goto L139
	}
L137:
	;
	v422 = v414
	goto L138
L138:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 4)))
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 440, 4)))
	v427 = m.T0[v426].(func(*base.Module, int32, int32) int32)(m, v422, int32(0))
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		goto L23
	} else {
		goto L140
	}
L139:
	;
	v422 = v420
	goto L138
L140:
	;
	v436 = int64(1) << (uint(base.I64_extend_i32_u(v427<<(uint(int32(3))%32)-int32(1))) % 64)
	goto L118
L141:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v462
	if l2 != 0 {
		goto L149
	} else {
		goto L150
	}
L142:
	;
	v452 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8)))
	if v452 < int64(0) {
		goto L145
	} else {
		goto L146
	}
L143:
	;
	goto L144
L144:
	;
	v460 = F__ZN19sequence_definition14truncate_valueERK15Longlong_hybrid(m, l0, l0-int32(-64))
	mBase = m.M
	v461 = m.ExcPending
	if v461 != 0 {
		goto L23
	} else {
		goto L148
	}
L145:
	;
	v455 = int32(16)
	goto L147
L146:
	;
	v455 = int32(8)
	goto L147
L147:
	;
	v457 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v455)), 0, 8)))
	v462 = v457
	goto L141
L148:
	;
	v462 = v460
	goto L141
L149:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v462
	goto L151
L150:
	;
	goto L151
L151:
	;
	if l3 == int32(0) {
		goto L153
	} else {
		goto L154
	}
L152:
	;
	v527 = int32(1)
	v528 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	v531 = v522 >> (uint(int64(63)) % 64)
	if v522 == int64(0) {
		goto L171
	} else {
		goto L172
	}
L153:
	;
	v467 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8)))
	v522 = v467
	goto L152
L154:
	;
	goto L155
L155:
	;
	v468 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8))) = v468
	v470 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8))) = v470
	if v470 != int64(0) {
		v522 = v470
		goto L152
	} else {
		goto L156
	}
L156:
	;
	v475 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27400996, 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8))) = v475
	if v475 != int64(1) {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401000, 0, 4)))
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400996, 0, 4)))
	v483 = base.I32_rem_u_s(v480, v482)
	v485 = base.I64_extend_i32_u(v483)
	goto L159
L158:
	;
	v485 = int64(0)
	goto L159
L159:
	;
	v486 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	if v486 == int32(0) {
		goto L162
	} else {
		goto L163
	}
L160:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8))) = v520
	v522 = v475
	goto L152
L161:
	;
	v520 = v513 + int64(1)
	goto L160
L162:
	;
	v490 = base.I64_rem_s(v468, v475)
	v496 = base.I64_rem_s(v475+v485-(v490+v490>>(uint(int64(63))%64)&v475), v475)
	v497 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	if v497 < v468 {
		v513 = v497
		goto L161
	} else {
		goto L165
	}
L163:
	;
	goto L164
L164:
	;
	v504 = base.I64_rem_u_s(v468, v475)
	v506 = base.I64_rem_s(v475+v485-v504, v475)
	v507 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	if base.Ui64(v507) < base.Ui64(v468) {
		v513 = v507
		goto L161
	} else {
		goto L168
	}
L165:
	;
	v499 = v468 + v496
	if v497 < v499 {
		v513 = v497
		goto L161
	} else {
		goto L166
	}
L166:
	;
	if v497-v496 < v468 {
		v513 = v497
		goto L161
	} else {
		goto L167
	}
L167:
	;
	v520 = v499
	goto L160
L168:
	;
	v509 = v468 + v506
	if base.Ui64(v507) < base.Ui64(v509) {
		v513 = v507
		goto L161
	} else {
		goto L169
	}
L169:
	;
	if base.Ui64(v468) <= base.Ui64(v507-v506) {
		v520 = v509
		goto L160
	} else {
		goto L170
	}
L170:
	;
	v513 = v507
	goto L161
L171:
	;
	v536 = int64(65535)
	goto L173
L172:
	;
	v536 = v522 ^ v531 - v531
	goto L173
L173:
	;
	v539 = base.I64_div_u_s(v536^int64(9223372036854775807), v536)
	if v539 <= v528 {
		v583 = v527
		goto L1
	} else {
		goto L174
	}
L174:
	;
	v541 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v542 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	if v542 == int32(1) {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	if base.Ui64(v541) < base.Ui64(v462) {
		v574 = v527
		goto L4
	} else {
		goto L178
	}
L176:
	;
	goto L177
L177:
	;
	if v541 < v462 {
		v574 = v527
		goto L4
	} else {
		goto L187
	}
L178:
	;
	v546 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	if base.Ui64(v541) <= base.Ui64(v546) {
		v574 = v527
		goto L4
	} else {
		goto L179
	}
L179:
	;
	if base.Ui64(v462) < base.Ui64(v546) {
		v574 = v527
		goto L4
	} else {
		goto L180
	}
L180:
	;
	if int64(0) < v522 {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	v551 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(v551) < base.Ui64(v546) {
		v574 = v527
		goto L4
	} else {
		goto L184
	}
L182:
	;
	goto L183
L183:
	;
	if int64(0) <= v522 {
		v574 = v527
		goto L4
	} else {
		goto L185
	}
L184:
	;
	v583 = int32(0)
	goto L1
L185:
	;
	v556 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(v541) < base.Ui64(v556) {
		v574 = v527
		goto L4
	} else {
		goto L186
	}
L186:
	;
	v583 = int32(0)
	goto L1
L187:
	;
	v560 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	if v541 <= v560 {
		v574 = v527
		goto L4
	} else {
		goto L188
	}
L188:
	;
	if v462 < v560 {
		v574 = v527
		goto L4
	} else {
		goto L189
	}
L189:
	;
	if int64(0) < v522 {
		goto L190
	} else {
		goto L191
	}
L190:
	;
	v565 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if v565 < v560 {
		v574 = v527
		goto L4
	} else {
		goto L193
	}
L191:
	;
	goto L192
L192:
	;
	if int64(0) <= v522 {
		v574 = v527
		goto L4
	} else {
		goto L194
	}
L193:
	;
	v583 = int32(0)
	goto L1
L194:
	;
	v570 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if v541 < v570 {
		v574 = v527
		goto L4
	} else {
		goto L195
	}
L195:
	;
	v583 = int32(0)
	goto L1
}

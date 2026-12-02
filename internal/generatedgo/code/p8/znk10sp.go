package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK10Sp_handler24sp_find_and_drop_routineEP3THDP5TABLEPK23Database_qualified_name(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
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
	var v20 int32
	_ = v20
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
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
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v11 = F__ZNK10Sp_handler19db_find_routine_auxEP3THDPK23Database_qualified_nameP5TABLE(m, l0, l3, l2)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 != 0 {
			v56 = int32(-1)
			m.G0 = v8 + int32(16)
			return v56
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
			v18 = F__ZN7handler13ha_delete_rowEPKh(m, v16, v17)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				if v18 != 0 {
					v56 = int32(-4)
					m.G0 = v8 + int32(16)
					return v56
				} else {
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 340, 4)))
					v24 = m.T0[v23].(func(*base.Module, int32, int32) int32)(m, v20, int32(22))
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return int32(0)
					} else {
						v26 = int32(27471064)
						v27 = F___pthread_mutex_lock(m, v26)
						mBase = m.M
						v28 = int32(18559224)
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559224, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559224, 0, 4))) = v30 + int32(1)
						v35 = F___pthread_mutex_unlock(m, v26)
						mBase = m.M
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 52, 4)))
						v38 = m.T0[v37].(func(*base.Module, int32, int32) int32)(m, l0, l1)
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							return int32(0)
						} else {
							v40 = F__Z15sp_cache_lookupPP8sp_cachePK23Database_qualified_name(m, v38, l3)
							mBase = m.M
							v41 = m.ExcPending
							if v41 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v40
								if v40 == int32(0) {
									v56 = int32(0)
									m.G0 = v8 + int32(16)
									return v56
								} else {
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
									v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 4)))
									v47 = m.T0[v46].(func(*base.Module, int32) int32)(m, v40)
									mBase = m.M
									v48 = m.ExcPending
									if v48 != 0 {
										return int32(0)
									} else {
										if v47 != 0 {
											v56 = int32(0)
											m.G0 = v8 + int32(16)
											return v56
										} else {
											F__Z15sp_cache_removePP8sp_cachePP7sp_head(m, v38, v8+int32(12))
											mBase = m.M
											v52 = m.ExcPending
											if v52 != 0 {
												return int32(0)
											} else {
												v56 = int32(0)
												m.G0 = v8 + int32(16)
												return v56
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}

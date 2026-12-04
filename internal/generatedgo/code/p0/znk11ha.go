package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK11ha_innobase17compare_key_partsERK5FieldRK17Column_definitionRK16st_key_part_infoS8_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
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
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int64
	_ = v97
	var v98 int64
	_ = v98
	var v101 int32
	_ = v101
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 484, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 444, 4)))
		v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, l1)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
			if v16 == int32(0) {
				v27 = int32(3)
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 840, 4)))
				v32 = m.T0[v31].(func(*base.Module, int32, int32, int32) int32)(m, v29, l1, l2)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					if v32 == int32(0) {
						v101 = v27
						m.G0 = v12 + int32(16)
						return v101
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v22
						v39 = int32(0)
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(12))), 0, 4)))
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4)))
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 20, 4)))
						v48 = F_strncmp(m, v45, v46, v47)
						mBase = m.M
						if v48 == v39 {
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 28, 4)))
							v54 = v52 - v47
							v55 = v47 + v45
						} else {
							v54 = v39
							v55 = v39
						}
						v56 = int32(0)
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4)))
						v60 = F_strncmp(m, v57, v58, v59)
						mBase = m.M
						if v60 == v56 {
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 4)))
							v66 = v64 - v59
							v67 = v59 + v57
						} else {
							v66 = v56
							v67 = v39
						}
						v68 = int32(0)
						if v54 == v68 {
							v75 = v68
						} else {
							if v66 != v54 {
								v75 = v68
							} else {
								v72 = F_memcmp(m, v55, v67, v54)
								mBase = m.M
								v75 = base.B2i32(v72 == int32(0))
							}
						}
						if v75 == int32(0) {
							v101 = v27
							m.G0 = v12 + int32(16)
							return v101
						} else {
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 88, 4)))
							v83 = base.I32_div_u_s(v81, v82)
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 88, 4)))
							v86 = base.I32_div_u_s(v84, v85)
							if v83 == v86 {
								v101 = int32(0)
								m.G0 = v12 + int32(16)
								return v101
							} else {
								v88 = int32(3)
								if base.Ui32(v84) <= base.Ui32(v81) {
									v101 = v88
									m.G0 = v12 + int32(16)
									return v101
								} else {
									v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
									if v81 != v90 {
										v101 = v88
										m.G0 = v12 + int32(16)
										return v101
									} else {
										v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 228, 4)))
										v94 = m.T0[v93].(func(*base.Module, int32) int32)(m, l1)
										mBase = m.M
										v95 = m.ExcPending
										if v95 != 0 {
											return int32(0)
										} else {
											if v94 == v81 {
												v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
												v98 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))))
												if v97 != v98 {
													v101 = v88
												} else {
													v101 = int32(1)
												}
											} else {
												v101 = int32(1)
											}
											m.G0 = v12 + int32(16)
											return v101
										}
									}
								}
							}
						}
					}
				}
			} else {
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 88, 4)))
				v83 = base.I32_div_u_s(v81, v82)
				v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 88, 4)))
				v86 = base.I32_div_u_s(v84, v85)
				if v83 == v86 {
					v101 = int32(0)
					m.G0 = v12 + int32(16)
					return v101
				} else {
					v88 = int32(3)
					if base.Ui32(v84) <= base.Ui32(v81) {
						v101 = v88
						m.G0 = v12 + int32(16)
						return v101
					} else {
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
						if v81 != v90 {
							v101 = v88
							m.G0 = v12 + int32(16)
							return v101
						} else {
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 228, 4)))
							v94 = m.T0[v93].(func(*base.Module, int32) int32)(m, l1)
							mBase = m.M
							v95 = m.ExcPending
							if v95 != 0 {
								return int32(0)
							} else {
								if v94 == v81 {
									v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
									v98 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))))
									if v97 != v98 {
										v101 = v88
									} else {
										v101 = int32(1)
									}
								} else {
									v101 = int32(1)
								}
								m.G0 = v12 + int32(16)
								return v101
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNK11ha_innobase29autoinc_lock_mode_stmt_unsafeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746724, 0, 4)))
	return base.B2i32(v3 == int32(2))
}

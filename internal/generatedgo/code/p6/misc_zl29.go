package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL29innobase_fts_retrieve_rankingP10st_ft_info(m *base.Module, l0 int32) float32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	var v7 float32
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 88, 8))) = v5
	v7 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 24, 4)))
	return v7
}
func F__ZL29innodb_read_io_threads_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619128, 0, 4))) = v6
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619132, 0, 4)))
	F__Z13os_aio_resizemm(m, v6, v9)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return
	} else {
		return
	}
}
func F__ZL29mysql_derived_optimize_stage2P3THDP3LEXP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 244, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 180, 4)))
	if v9 != 0 {
		v13 = v9 + int32(120)
	} else {
		v13 = v12
	}
	v14 = int32(0)
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 663, 1))))
	if v15 != 0 {
		v60 = v14
		return v60
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		if v18 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4)))
			if base.Ui32(int32(3)) <= base.Ui32(v19-int32(1)) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4))) = v17
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1412, 4)))
				if v26 == int32(0) {
					v57 = v14
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4))) = v16
					v60 = v57
					return v60
				} else {
					v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 481, 1))))
					if v29&int32(4) != 0 {
						v57 = v14
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4))) = v16
						v60 = v57
						return v60
					} else {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 144, 4)))
						if v32 == int32(0) {
							v57 = v14
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4))) = v16
							v60 = v57
							return v60
						} else {
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 880, 4)))
							if v35 != int32(2) {
								v57 = v14
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4))) = v16
								v60 = v57
								return v60
							} else {
								v39 = F__ZN4JOIN15optimize_stage2Ev(m, v32)
								mBase = m.M
								v42 = m.ExcPending
								if v42 != 0 {
									return int32(0)
								} else {
									if v39 == int32(0) {
										v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 892, 4)))
										if v46 != int32(2) {
											v49 = F__ZN4JOIN13build_explainEv(m, v32)
											mBase = m.M
											v50 = m.ExcPending
											if v50 != 0 {
												return int32(0)
											} else {
												v51 = v49
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 880, 4))) = int32(3)
												v54 = v51
												v57 = base.B2i32(v54 != int32(0))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4))) = v16
												v60 = v57
												return v60
											}
										} else {
											v51 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 880, 4))) = int32(3)
											v54 = v51
											v57 = base.B2i32(v54 != int32(0))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4))) = v16
											v60 = v57
											return v60
										}
									} else {
										v54 = int32(1)
										v57 = base.B2i32(v54 != int32(0))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4))) = v16
										v60 = v57
										return v60
									}
								}
							}
						}
					}
				}
			} else {
				v60 = v14
				return v60
			}
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 152, 4)))
			if v24 != 0 {
				v60 = v14
				return v60
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4))) = v17
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1412, 4)))
				if v26 == int32(0) {
					v57 = v14
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4))) = v16
					v60 = v57
					return v60
				} else {
					v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 481, 1))))
					if v29&int32(4) != 0 {
						v57 = v14
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4))) = v16
						v60 = v57
						return v60
					} else {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 144, 4)))
						if v32 == int32(0) {
							v57 = v14
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4))) = v16
							v60 = v57
							return v60
						} else {
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 880, 4)))
							if v35 != int32(2) {
								v57 = v14
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4))) = v16
								v60 = v57
								return v60
							} else {
								v39 = F__ZN4JOIN15optimize_stage2Ev(m, v32)
								mBase = m.M
								v42 = m.ExcPending
								if v42 != 0 {
									return int32(0)
								} else {
									if v39 == int32(0) {
										v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 892, 4)))
										if v46 != int32(2) {
											v49 = F__ZN4JOIN13build_explainEv(m, v32)
											mBase = m.M
											v50 = m.ExcPending
											if v50 != 0 {
												return int32(0)
											} else {
												v51 = v49
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 880, 4))) = int32(3)
												v54 = v51
												v57 = base.B2i32(v54 != int32(0))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4))) = v16
												v60 = v57
												return v60
											}
										} else {
											v51 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 880, 4))) = int32(3)
											v54 = v51
											v57 = base.B2i32(v54 != int32(0))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4))) = v16
											v60 = v57
											return v60
										}
									} else {
										v54 = int32(1)
										v57 = base.B2i32(v54 != int32(0))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4))) = v16
										v60 = v57
										return v60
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
func F__ZL29native_password_make_scramblePKcmPcPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	if l1 == int32(0) {
		v7 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v7
		return v7
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(41)
		F_my_make_scrambled_password_2(m, l2, l0, l1)
		mBase = m.M
		return int32(0)
	}
}

package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN12Sys_var_path14session_updateEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	if v13 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(8765255)
		F_my_error(m, int32(1765), int32(0), v11)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
			if v22 == int32(0) {
				m.G0 = v11 + int32(16)
				return base.B2i32(v13 != int32(0))
			} else {
				F__ZN8Sql_path4freeEv(m, v22)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					m.G0 = v11 + int32(16)
					return base.B2i32(v13 != int32(0))
				}
			}
		}
	} else {
		v28 = l1 + int32(2648)
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
		if v29 == int32(0) {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 128, 4)))
			if v32 != 0 {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
				F_my_free(m, v33)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					v36 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 128, 4))) = v36
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401656, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 128, 4))) = v39
					if v39 == v36 {
						m.G0 = v11 + int32(16)
						return base.B2i32(v13 != int32(0))
					} else {
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412560, 0, 4)))
						v45 = int32(27401528)
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401528, 0, 4)))
						v50 = v39<<(uint(int32(3))%32) + v45
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50-int32(8))), 0, 4)))
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50-int32(4))), 0, 4)))
						v62 = F_my_memdup(m, v46, v53+v56-v46+int32(1), int32(16))
						mBase = m.M
						v63 = m.ExcPending
						if v63 != 0 {
							return int32(0)
						} else {
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401656, 0, 4)))
							if v65 == int32(0) {
							} else {
								v70 = v28
								v71 = int32(27401528)
								v72 = int32(0)
								for {
									v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
									v78 = int32(4)
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v78)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+v78)), 0, 4))) = v82
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = v62 + (v77 - v46)
									v87 = int32(8)
									v92 = v72 + int32(1)
									v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401656, 0, 4)))
									if base.Ui32(v92) < base.Ui32(v94) {
										v70 = v70 + v87
										v71 = v71 + v87
										v72 = v92
										continue
									} else {
										break
									}
									break
								}
							}
							m.G0 = v11 + int32(16)
							return base.B2i32(v13 != int32(0))
						}
					}
				}
			} else {
				v36 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 128, 4))) = v36
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401656, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 128, 4))) = v39
				if v39 == v36 {
					m.G0 = v11 + int32(16)
					return base.B2i32(v13 != int32(0))
				} else {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412560, 0, 4)))
					v45 = int32(27401528)
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401528, 0, 4)))
					v50 = v39<<(uint(int32(3))%32) + v45
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50-int32(8))), 0, 4)))
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50-int32(4))), 0, 4)))
					v62 = F_my_memdup(m, v46, v53+v56-v46+int32(1), int32(16))
					mBase = m.M
					v63 = m.ExcPending
					if v63 != 0 {
						return int32(0)
					} else {
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401656, 0, 4)))
						if v65 == int32(0) {
						} else {
							v70 = v28
							v71 = int32(27401528)
							v72 = int32(0)
							for {
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
								v78 = int32(4)
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v78)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+v78)), 0, 4))) = v82
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = v62 + (v77 - v46)
								v87 = int32(8)
								v92 = v72 + int32(1)
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401656, 0, 4)))
								if base.Ui32(v92) < base.Ui32(v94) {
									v70 = v70 + v87
									v71 = v71 + v87
									v72 = v92
									continue
								} else {
									break
								}
								break
							}
						}
						m.G0 = v11 + int32(16)
						return base.B2i32(v13 != int32(0))
					}
				}
			}
		} else {
			v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
			F__ZN8Sql_path3setEOS_(m, v28, v104)
			mBase = m.M
			v106 = m.ExcPending
			if v106 != 0 {
				return int32(0)
			} else {
				v107 = int32(27471064)
				v108 = F___pthread_mutex_lock(m, v107)
				mBase = m.M
				v109 = int32(18559224)
				v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559224, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559224, 0, 4))) = v111 + int32(1)
				v116 = F___pthread_mutex_unlock(m, v107)
				mBase = m.M
				m.G0 = v11 + int32(16)
				return base.B2i32(v13 != int32(0))
			}
		}
	}
}
func F__ZN12Sys_var_path7cleanupEv(m *base.Module, l0 int32) {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	F__ZN8Sql_path4freeEv(m, int32(27401528))
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		F__ZN8Sql_path4freeEv(m, int32(27402512))
		v7 = m.ExcPending
		if v7 != 0 {
			return
		} else {
			return
		}
	}
}

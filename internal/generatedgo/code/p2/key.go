package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_write_key_1(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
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
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v10
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(24))), 0, 4)))
	if v14 == int32(0) {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 612, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4)))
		if v21 == int32(0) {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
			v46 = v25
		} else {
			v27 = v17 + int32(40)
			v28 = F___pthread_mutex_lock(m, v27)
			mBase = m.M
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v30<<(uint(int32(2))%32))), 0, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4)))
			if v30 != v38 {
				v40 = v30 + int32(1)
			} else {
				v40 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))) = v40
			v42 = F___pthread_mutex_unlock(m, v27)
			mBase = m.M
			v46 = v34
		}
		v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
		v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 84, 4)))
		v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 100852, 4)))
		v52 = F_open_cached_file(m, l2, v46, int32(8724403), int32(524288), v51)
		mBase = m.M
		v55 = m.ExcPending
		if v55 != 0 {
			return int32(0)
		} else {
			if v52 != 0 {
				v94 = int32(1)
				m.G0 = v8 + int32(16)
				return v94
			} else {
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
				if base.Ui32(v57+int32(4)) <= base.Ui32(v56) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4))) = v10
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
					v64 = v62 + int32(4)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4))) = v64
					v73 = v64
					v74 = v10
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
					if base.Ui32(v73+v74) <= base.Ui32(v75) {
						if v74 == int32(0) {
						} else {
							if v74 != 0 {
								base.MemoryCopy(m, v73, l1, v74)
							} else {
							}
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4))) = v81 + v74
						}
						v94 = int32(0)
						m.G0 = v8 + int32(16)
						return v94
					} else {
						v84 = F__my_b_write(m, l2, l1, v74)
						mBase = m.M
						v85 = m.ExcPending
						if v85 != 0 {
							return int32(0)
						} else {
							if v84 == int32(0) {
								v94 = int32(0)
							} else {
								v94 = int32(1)
							}
							m.G0 = v8 + int32(16)
							return v94
						}
					}
				} else {
					v69 = F__my_b_write(m, l2, v8+int32(12), int32(4))
					mBase = m.M
					v70 = m.ExcPending
					if v70 != 0 {
						return int32(0)
					} else {
						if v69 != 0 {
							v94 = int32(1)
							m.G0 = v8 + int32(16)
							return v94
						} else {
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							v73 = v71
							v74 = v72
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
							if base.Ui32(v73+v74) <= base.Ui32(v75) {
								if v74 == int32(0) {
								} else {
									if v74 != 0 {
										base.MemoryCopy(m, v73, l1, v74)
									} else {
									}
									v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4))) = v81 + v74
								}
								v94 = int32(0)
								m.G0 = v8 + int32(16)
								return v94
							} else {
								v84 = F__my_b_write(m, l2, l1, v74)
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									return int32(0)
								} else {
									if v84 == int32(0) {
										v94 = int32(0)
									} else {
										v94 = int32(1)
									}
									m.G0 = v8 + int32(16)
									return v94
								}
							}
						}
					}
				}
			}
		}
	} else {
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
		v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
		if base.Ui32(v57+int32(4)) <= base.Ui32(v56) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4))) = v10
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
			v64 = v62 + int32(4)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4))) = v64
			v73 = v64
			v74 = v10
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
			if base.Ui32(v73+v74) <= base.Ui32(v75) {
				if v74 == int32(0) {
				} else {
					if v74 != 0 {
						base.MemoryCopy(m, v73, l1, v74)
					} else {
					}
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4))) = v81 + v74
				}
				v94 = int32(0)
				m.G0 = v8 + int32(16)
				return v94
			} else {
				v84 = F__my_b_write(m, l2, l1, v74)
				mBase = m.M
				v85 = m.ExcPending
				if v85 != 0 {
					return int32(0)
				} else {
					if v84 == int32(0) {
						v94 = int32(0)
					} else {
						v94 = int32(1)
					}
					m.G0 = v8 + int32(16)
					return v94
				}
			}
		} else {
			v69 = F__my_b_write(m, l2, v8+int32(12), int32(4))
			mBase = m.M
			v70 = m.ExcPending
			if v70 != 0 {
				return int32(0)
			} else {
				if v69 != 0 {
					v94 = int32(1)
					m.G0 = v8 + int32(16)
					return v94
				} else {
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
					v73 = v71
					v74 = v72
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
					if base.Ui32(v73+v74) <= base.Ui32(v75) {
						if v74 == int32(0) {
						} else {
							if v74 != 0 {
								base.MemoryCopy(m, v73, l1, v74)
							} else {
							}
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4))) = v81 + v74
						}
						v94 = int32(0)
						m.G0 = v8 + int32(16)
						return v94
					} else {
						v84 = F__my_b_write(m, l2, l1, v74)
						mBase = m.M
						v85 = m.ExcPending
						if v85 != 0 {
							return int32(0)
						} else {
							if v84 == int32(0) {
								v94 = int32(0)
							} else {
								v94 = int32(1)
							}
							m.G0 = v8 + int32(16)
							return v94
						}
					}
				}
			}
		}
	}
}

package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___wrap_close(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	v5 = m.G1
	v6 = m.Wasi_snapshot_preview1.Fd_close(m, l0)
	mBase = m.M
	v8 = v6 & int32(65535)
	if v8 != 0 {
		v9 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v8
		v13 = int32(-1)
	} else {
		v13 = int32(0)
	}
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	if base.Ui32(int32(4095)) < base.Ui32(l0) {
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
		if v18 == int32(0) {
		} else {
			if v8 != 0 {
			} else {
				v21 = int32(18771932)
				v22 = F___pthread_mutex_lock(m, v21)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0<<(uint(int32(2))%32))), 18871616, 4))) = int32(-1)
				v28 = F___pthread_mutex_unlock(m, v21)
				mBase = m.M
			}
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = v14
	return v13
}
func F___wrap_munmap(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v95 int64
	_ = v95
	if l0&int32(65535) != 0 {
		v10 = int32(0)
	} else {
		v10 = l1
	}
	if v10 == int32(0) {
		v13 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(28)
		v87 = int32(-1)
		v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
		if v89 == int32(0) {
		} else {
			if v87 != 0 {
			} else {
				v95 = base.AtomicRmwSub64(m, int32(0), int32(18829336), base.I64_extend_i32_u(l1))
			}
		}
		return v87
	} else {
		v20 = (l1 + int32(65535)) & int32(-65536)
		if base.Ui32(l1) <= base.Ui32(v20) {
			v22 = l0 + v20
			if base.Ui32(v20) <= base.Ui32(v22) {
				v30 = F___pthread_mutex_lock(m, int32(18916904))
				mBase = m.M
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18916932, 0, 4)))
				v34 = v32 + int32(2)
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18916936, 0, 4)))
				if base.Ui32(v36) < base.Ui32(v34) {
					if v36 != 0 {
						v41 = v36 << (uint(int32(1)) % 32)
					} else {
						v41 = int32(16)
					}
					v45 = v41
					for {
						if base.Ui32(v45) < base.Ui32(v34) {
							v45 = v45 << (uint(int32(1)) % 32)
							continue
						} else {
							break
						}
						break
					}
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18916928, 0, 4)))
					v55 = F___wrap_realloc(m, v52, v45*int32(48))
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
						return int32(0)
					} else {
						if v55 == int32(0) {
							v76 = F___pthread_mutex_unlock(m, int32(18916904))
							mBase = m.M
							v77 = m.G1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = int32(48)
							v87 = int32(-1)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18916936, 0, 4))) = v45
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18916928, 0, 4))) = v55
							F_unmap_range(m, l0, v22)
							mBase = m.M
							v73 = F___pthread_mutex_unlock(m, int32(18916904))
							mBase = m.M
							v87 = int32(0)
						}
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v89 == int32(0) {
						} else {
							if v87 != 0 {
							} else {
								v95 = base.AtomicRmwSub64(m, int32(0), int32(18829336), base.I64_extend_i32_u(l1))
							}
						}
						return v87
					}
				} else {
					F_unmap_range(m, l0, v22)
					mBase = m.M
					v73 = F___pthread_mutex_unlock(m, int32(18916904))
					mBase = m.M
					v87 = int32(0)
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v89 == int32(0) {
					} else {
						if v87 != 0 {
						} else {
							v95 = base.AtomicRmwSub64(m, int32(0), int32(18829336), base.I64_extend_i32_u(l1))
						}
					}
					return v87
				}
			} else {
				v25 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = int32(28)
				v87 = int32(-1)
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v89 == int32(0) {
				} else {
					if v87 != 0 {
					} else {
						v95 = base.AtomicRmwSub64(m, int32(0), int32(18829336), base.I64_extend_i32_u(l1))
					}
				}
				return v87
			}
		} else {
			v25 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = int32(28)
			v87 = int32(-1)
			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v89 == int32(0) {
			} else {
				if v87 != 0 {
				} else {
					v95 = base.AtomicRmwSub64(m, int32(0), int32(18829336), base.I64_extend_i32_u(l1))
				}
			}
			return v87
		}
	}
}
func F___wrap_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int64
	_ = v33
	var v34 int64
	_ = v34
	var v35 int64
	_ = v35
	var v39 int64
	_ = v39
	var v44 int32
	_ = v44
	var v49 int64
	_ = v49
	var v52 int64
	_ = v52
	var v54 int64
	_ = v54
	var v57 int64
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int64
	_ = v111
	var v112 int64
	_ = v112
	var v113 int64
	_ = v113
	var v117 int64
	_ = v117
	var v122 int32
	_ = v122
	var v126 int64
	_ = v126
	var v127 int64
	_ = v127
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v139 int64
	_ = v139
	var v143 int64
	_ = v143
	var v147 int64
	_ = v147
	var v152 int64
	_ = v152
	var v158 int32
	_ = v158
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v15 != 0 {
		v20 = m.G0
		v22 = v20 - int32(16)
		m.G0 = v22
		v27 = F___wasi_clock_time_get(m, int32(1), int64(1), v22+int32(8))
		mBase = m.M
		if v27 != 0 {
			v28 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v27
			v44 = int32(-1)
		} else {
			v31 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v31
			v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 8)))
			v34 = int64(1000000000)
			v35 = base.I64_div_u_s(v33, v34)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v35
			v39 = v33 - v35*v34
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = uint32(v39)
			v44 = v31
		}
		m.G0 = v22 + int32(16)
		v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
		v52 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))))
		if v44 != 0 {
			v54 = int64(0)
		} else {
			v54 = v49*int64(-1000000000) - v52
		}
		v57 = v54
	} else {
		v57 = int64(0)
	}
	v58 = m.G0
	v60 = v58 - int32(16)
	m.G0 = v60
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4))) = l1
	v69 = F___wasi_fd_write(m, l0, v60+int32(8), int32(1), v60+int32(4))
	mBase = m.M
	if v69 != 0 {
		v70 = m.G1
		if v69 == int32(76) {
			v74 = int32(8)
		} else {
			v74 = v69
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = v74
		v78 = int32(-1)
	} else {
		v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
		v78 = v77
	}
	m.G0 = v60 + int32(16)
	v82 = m.G1
	if v78 < int32(0) {
	} else {
		v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
		if v86 == int32(0) {
		} else {
			v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(344))), 0, 4)))
			if v91 != 0 {
			} else {
				v92 = m.G1
				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
				v98 = m.G0
				v100 = v98 - int32(16)
				m.G0 = v100
				v105 = F___wasi_clock_time_get(m, int32(1), int64(1), v100+int32(8))
				mBase = m.M
				if v105 != 0 {
					v106 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = v105
					v122 = int32(-1)
				} else {
					v109 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v109
					v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 8)))
					v112 = int64(1000000000)
					v113 = base.I64_div_u_s(v111, v112)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v113
					v117 = v111 - v113*v112
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = uint32(v117)
					v122 = v109
				}
				m.G0 = v100 + int32(16)
				v126 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))))
				v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
				v129 = F___pthread_mutex_lock(m, int32(18771932))
				mBase = m.M
				if base.Ui32(int32(4095)) < base.Ui32(l0) {
				} else {
					v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0<<(uint(int32(2))%32))), 18871616, 4)))
					if v134 < int32(0) {
					} else {
						v138 = v134 * int32(440)
						v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 18829768, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 18829768, 8))) = v139 + base.I64_extend_i32_u(v78)
						v143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 18829784, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 18829784, 8))) = v143 + int64(1)
						v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 18829792, 8)))
						if v122 != 0 {
							v152 = int64(0)
						} else {
							v152 = v127*int64(1000000000) + v126
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 18829792, 8))) = v147 + (v152 + v57)
					}
				}
				v158 = F___pthread_mutex_unlock(m, int32(18771932))
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = v93
			}
		}
	}
	m.G0 = v12 + int32(16)
	return v78
}

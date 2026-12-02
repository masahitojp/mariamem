package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___wrap_calloc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v39 int64
	_ = v39
	var v45 int64
	_ = v45
	v4 = F_calloc(m, l0, l1)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
		if v9 == int32(0) {
		} else {
			if v4 == int32(0) {
			} else {
				v14 = int32(0)
				if v4 == v14 {
					v36 = int32(0)
				} else {
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4-int32(4))), 0, 4)))
					v22 = v20 & int32(3)
					if v22 == int32(1) {
						v36 = int32(0)
					} else {
						v25 = int32(-8)
						if v22 != 0 {
							v29 = int32(-4)
						} else {
							v29 = v25
						}
						v36 = v20&v25 + v29
					}
				}
				v39 = base.AtomicRmwAdd64(m, v14, int32(18829328), base.I64_extend_i32_u(v36))
				v45 = base.AtomicRmwAdd64(m, int32(0), int32(18829344), base.I64_extend_i32_u(l1)*base.I64_extend_i32_u(l0))
			}
		}
		return v4
	}
}
func F___wrap_read(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v69 = F___wasi_fd_read(m, l0, v60+int32(8), int32(1), v60+int32(4))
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
						v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 18829760, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 18829760, 8))) = v139 + base.I64_extend_i32_u(v78)
						v143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 18829776, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 18829776, 8))) = v143 + int64(1)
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

package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___wrap_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v33 int64
	_ = v33
	if l0 == int32(0) {
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
		if v5 == int32(0) {
		} else {
			v8 = int32(0)
			if l0 == v8 {
				v30 = int32(0)
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(4))), 0, 4)))
				v16 = v14 & int32(3)
				if v16 == int32(1) {
					v30 = int32(0)
				} else {
					v19 = int32(-8)
					if v16 != 0 {
						v23 = int32(-4)
					} else {
						v23 = v19
					}
					v30 = v14&v19 + v23
				}
			}
			v33 = base.AtomicRmwSub64(m, v8, int32(18831504), base.I64_extend_i32_u(v30))
		}
	}
	F_dlfree(m, l0)
	mBase = m.M
	return
}
func F___wrap_pread(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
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
	var v64 int32
	_ = v64
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v129 int64
	_ = v129
	var v130 int64
	_ = v130
	var v131 int64
	_ = v131
	var v135 int64
	_ = v135
	var v140 int32
	_ = v140
	var v144 int64
	_ = v144
	var v145 int64
	_ = v145
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v157 int64
	_ = v157
	var v161 int64
	_ = v161
	var v165 int64
	_ = v165
	var v170 int64
	_ = v170
	var v176 int32
	_ = v176
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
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
	v60 = v58 - int32(48)
	m.G0 = v60
	if l3 < int64(0) {
		v64 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = int32(28)
		v96 = int32(-1)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 44, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 40, 4))) = l1
		v75 = m.Wasi_snapshot_preview1.Fd_pread(m, l0, v60+int32(40), int32(1), l3, v60+int32(36))
		mBase = m.M
		v77 = v75 & int32(65535)
		if v77 != 0 {
			if v77 != int32(76) {
				v90 = v77
			} else {
				v83 = F___wasi_fd_fdstat_get(m, l0, v60+int32(8))
				mBase = m.M
				if v83 != 0 {
					v90 = int32(76)
				} else {
					v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 1))))
					if v86&int32(2) != 0 {
						v89 = int32(70)
					} else {
						v89 = int32(8)
					}
					v90 = v89
				}
			}
			v91 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4))) = v90
			v96 = int32(-1)
		} else {
			v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 36, 4)))
			v96 = v94
		}
	}
	m.G0 = v60 + int32(48)
	v100 = m.G1
	if v96 < int32(0) {
	} else {
		v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
		if v104 == int32(0) {
		} else {
			v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(344))), 0, 4)))
			if v109 != 0 {
			} else {
				v110 = m.G1
				v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
				v116 = m.G0
				v118 = v116 - int32(16)
				m.G0 = v118
				v123 = F___wasi_clock_time_get(m, int32(1), int64(1), v118+int32(8))
				mBase = m.M
				if v123 != 0 {
					v124 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4))) = v123
					v140 = int32(-1)
				} else {
					v127 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v127
					v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 8)))
					v130 = int64(1000000000)
					v131 = base.I64_div_u_s(v129, v130)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v131
					v135 = v129 - v131*v130
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = uint32(v135)
					v140 = v127
				}
				m.G0 = v118 + int32(16)
				v144 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))))
				v145 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
				v147 = F___pthread_mutex_lock(m, int32(18774108))
				mBase = m.M
				if base.Ui32(int32(4095)) < base.Ui32(l0) {
				} else {
					v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0<<(uint(int32(2))%32))), 18873792, 4)))
					if v152 < int32(0) {
					} else {
						v156 = v152 * int32(440)
						v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 18831936, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 18831936, 8))) = v157 + base.I64_extend_i32_u(v96)
						v161 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 18831952, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 18831952, 8))) = v161 + int64(1)
						v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 18831968, 8)))
						if v140 != 0 {
							v170 = int64(0)
						} else {
							v170 = v145*int64(1000000000) + v144
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 18831968, 8))) = v165 + (v170 + v57)
					}
				}
				v176 = F___pthread_mutex_unlock(m, int32(18774108))
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = v111
			}
		}
	}
	m.G0 = v12 + int32(16)
	return v96
}

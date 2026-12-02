package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL11acquire_thdPPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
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
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v46 int64
	_ = v46
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int64
	_ = v60
	var v62 int32
	_ = v62
	var v63 int64
	_ = v63
	var v66 int64
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92 int64
	_ = v92
	var v99 int32
	_ = v99
	v7 = m.G0
	F__ZNSt3__25mutex4lockEv(m, int32(27743736))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27743732, 0, 4)))
		if v14 == int32(0) {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8892566), int32(8701563), int32(1499))
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				v91 = int32(m.ExcTag)
				v92 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				if v14 == int32(0) {
					F__ZNSt3__25mutex6unlockEv(m, int32(27743736))
					mBase = m.M
					v99 = m.ExcPending
					if v99 != 0 {
					} else {
						{
							m.ExcTag = uint32(v91)
							m.ExcVals[0] = uint64(v92)
							m.ExcPending = 1
						}
					}
				} else {
					{
						m.ExcTag = uint32(v91)
						m.ExcVals[0] = uint64(v92)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27743728, 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4))) = v26
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v28
			v30 = int32(27743732)
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27743732, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27743732, 0, 4))) = v32 - int32(1)
			if v23 == int32(0) {
			} else {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v39 == int32(0) {
				} else {
					v43 = F_malloc_usable_size(m, v23)
					mBase = m.M
					v46 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v43))
				}
			}
			F_dlfree(m, v23)
			mBase = m.M
			F__ZNSt3__25mutex6unlockEv(m, int32(27743736))
			mBase = m.M
			v50 = m.ExcPending
			if v50 != 0 {
				v91 = int32(m.ExcTag)
				v92 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				if v14 == int32(0) {
					F__ZNSt3__25mutex6unlockEv(m, int32(27743736))
					mBase = m.M
					v99 = m.ExcPending
					if v99 != 0 {
					} else {
						{
							m.ExcTag = uint32(v91)
							m.ExcVals[0] = uint64(v92)
							m.ExcPending = 1
						}
					}
				} else {
					{
						m.ExcTag = uint32(v91)
						m.ExcVals[0] = uint64(v92)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				v54 = F__my_thread_var(m)
				mBase = m.M
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 7396, 4)))
				F_set_mysys_var(m, v55)
				mBase = m.M
				F__Z15set_current_thdP3THD(m, v24)
				mBase = m.M
				v58 = F__my_thread_var(m)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 7396, 4))) = v58
				v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 10312, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 120, 8))) = v60
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 7396, 4)))
				v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 10320, 8)))
				if v63 == int64(0) {
					v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 128, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 10320, 8))) = v66
					v70 = v62
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 128, 8))) = v63
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 7396, 4)))
					v70 = v69
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 10328, 4))) = int32(0)
				v73 = F___pthread_self_internal(m)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 10308, 4))) = v73
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519696, 0, 4)))
				F_my_get_stack_bounds(m, v24+int32(5428), v70+int32(108), v80)
				mBase = m.M
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 576, 4)))
				if v82 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 660, 4))) = v24
				} else {
				}
				v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 7396, 4)))
				F_thr_lock_info_init(m, v24+int32(5192), v86)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v54
				return v24
			}
		}
	}
}
func F__ZL11sec_to_TIMEP13st_mysql_timell(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	v6 = int32(86400)
	v7 = base.I32_div_s(l1, v6)
	v11 = l1 - v7*v6 + l2
	if v11 < int32(0) {
		v14 = int32(-86400)
		if base.Ui32(v11) <= base.Ui32(v14) {
			v17 = v14
		} else {
			v17 = v11
		}
		v19 = base.B2i32(base.Ui32(v11) < base.Ui32(int32(-86400)))
		v22 = int32(86400)
		v23 = base.I32_div_u_s(v17-(v11+v19), v22)
		v24 = v23 + v19
		v33 = v11 + v24*v22 + v22
		v35 = v7 + (v24 ^ int32(-1))
	} else {
		v33 = v11
		v35 = v7
	}
	if base.Ui32(int32(86400)) <= base.Ui32(v33) {
		v38 = int32(172799)
		if v38 <= v33 {
			v41 = v38
		} else {
			v41 = v33
		}
		v45 = int32(86400)
		v46 = base.I32_div_u_s(v33-v41+int32(86399), v45)
		v55 = v33 + v46*int32(-86400) - v45
		v57 = v35 + v46 + int32(1)
	} else {
		v55 = v33
		v57 = v35
	}
	v58 = int32(3600)
	v59 = base.I32_div_u_s(v55, v58)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v59
	v63 = v55 - v59*v58
	v64 = int32(65535)
	v66 = int32(60)
	v67 = base.I32_div_u_s(v63&v64, v66)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = (v63 - v67*v66) & v64
	v77 = int32(1970)
	v79 = v57
	for {
		if int32(0) <= v79 {
		} else {
			v101 = int32(1)
			v102 = v77 - v101
			v104 = base.I32_div_s(v102, int32(4))
			v107 = base.I32_div_s(v102, int32(-100))
			v110 = base.I32_div_s(v102, int32(400))
			v113 = base.I32_div_s(v79, int32(365))
			v116 = v79 >> (uint(int32(31)) % 32)
			v117 = v113 + v77 + v116
			v119 = v117 - v101
			v121 = base.I32_div_s(v119, int32(-4))
			v124 = base.I32_div_s(v119, int32(100))
			v127 = base.I32_div_s(v119, int32(-400))
			v77 = v117
			v79 = v104 + v79 + v107 + v110 + v121 + v124 + v127 + (v116+v113)*int32(-365)
			continue
		}
		if v77&int32(3) != 0 {
			v95 = int32(0)
		} else {
			v88 = base.I32_rem_s(v77, int32(100))
			if v88 != 0 {
				v95 = int32(1)
			} else {
				if v77 != 0 {
					v90 = base.I32_rem_s(v77, int32(400))
					v92 = v90
				} else {
					v92 = int32(1)
				}
				v95 = base.B2i32(v92 == int32(0))
			}
		}
		v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95<<(uint(int32(2))%32))), 16843136, 4)))
		if v79 < v98 {
			break
		} else {
			v101 = int32(1)
			v102 = v77 - v101
			v104 = base.I32_div_s(v102, int32(4))
			v107 = base.I32_div_s(v102, int32(-100))
			v110 = base.I32_div_s(v102, int32(400))
			v113 = base.I32_div_s(v79, int32(365))
			v116 = v79 >> (uint(int32(31)) % 32)
			v117 = v113 + v77 + v116
			v119 = v117 - v101
			v121 = base.I32_div_s(v119, int32(-4))
			v124 = base.I32_div_s(v119, int32(100))
			v127 = base.I32_div_s(v119, int32(-400))
			v77 = v117
			v79 = v104 + v79 + v107 + v110 + v121 + v124 + v127 + (v116+v113)*int32(-365)
			continue
		}
		break
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v77
	v135 = v95 * int32(48)
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 16843152, 4)))
	if v79 < v136 {
		v157 = v79
		v158 = int32(1)
	} else {
		v143 = v136
		v144 = v135 + int32(16843156)
		v145 = v79
		v146 = int32(1)
		for {
			v148 = v146 + int32(1)
			v149 = v145 - v143
			v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
			if v150 <= v149 {
				v143 = v150
				v144 = v144 + int32(4)
				v145 = v149
				v146 = v148
				continue
			} else {
				break
			}
			break
		}
		v157 = v149
		v158 = v148
	}
	v159 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v159)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v158
	v162 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v159
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v157 + v162
	return
}

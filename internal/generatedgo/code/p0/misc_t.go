package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_TraditionalEnc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32 {
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v16 = F_TraditionalEnc_ex(m, l0, l1, l2, l3, l4, l5, l6, l7, l8, l9, l10, l11, int32(0), l12, l13)
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		return v16
	}
}
func F___tl_unlock(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889920, 0, 4)))
	if v3 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889920, 0, 4))) = v3 - int32(1)
		return
	} else {
		v8 = base.AtomicFence(m)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18888808, 0, 4))) = int32(0)
		v12 = base.AtomicFence(m)
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889924, 0, 4)))
		if v14 != 0 {
			F___wasilibc_futex_wake_wasix(m, int32(18888808), int32(1))
			mBase = m.M
		} else {
		}
		return
	}
}
func F___tm_to_secs(m *base.Module, l0 int32) int64 {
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
	var v17 int64
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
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
	var v35 int32
	_ = v35
	var v42 int64
	_ = v42
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v79 int64
	_ = v79
	var v80 int64
	_ = v80
	var v81 int64
	_ = v81
	var v84 int64
	_ = v84
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v156 int64
	_ = v156
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int64
	_ = v170
	var v171 int64
	_ = v171
	var v172 int64
	_ = v172
	v2 = int32(0)
	v13 = m.G0
	v14 = int32(16)
	v15 = v13 - v14
	m.G0 = v15
	v17 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))))
	v18 = int32(12)
	v19 = v15 + v18
	v20 = m.G0
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if base.Ui32(v18) <= base.Ui32(v23) {
		v26 = int32(12)
		v27 = base.I32_div_s(v23, v26)
		v30 = v23 - v27*v26
		if v30 < int32(0) {
			v35 = v30 + v26
		} else {
			v35 = v30
		}
		v42 = base.I64_extend_i32_s(v27+v30>>(uint(int32(31))%32)) + v17
		v43 = v35
	} else {
		v42 = v17
		v43 = v23
	}
	if base.Ui64(v42-int64(2)) <= base.Ui64(int64(136)) {
		v49 = base.I32_wrap_i64(v42)
		v53 = (v49 - int32(68)) >> (uint(int32(2)) % 32)
		if v49&int32(3) == int32(0) {
			v59 = v53 - int32(1)
			if v19 == int32(0) {
				v69 = v59
			} else {
				v66 = v59
				v67 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v67
				v69 = v66
			}
		} else {
			if v19 == int32(0) {
				v69 = v53
			} else {
				v66 = v53
				v67 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v67
				v69 = v66
			}
		}
		v156 = base.I64_extend_i32_s(v49*int32(31536000) + v69*int32(86400) + int32(2087447296))
	} else {
		v79 = v42 - int64(100)
		v80 = int64(400)
		v81 = base.I64_div_s(v79, v80)
		v84 = v79 - v81*v80
		if v19 != 0 {
			v92 = v19
		} else {
			v92 = v20 - v14 + int32(12)
		}
		v93 = base.I32_wrap_i64(v84)
		if v84 < int64(0) {
			v98 = v93 + int32(400)
		} else {
			v98 = v93
		}
		if v98 == int32(0) {
			v130 = int32(0)
			v131 = v2
			v132 = int32(1)
		} else {
			if int32(200) <= v98 {
				if base.Ui32(int32(300)) <= base.Ui32(v98) {
					v119 = int32(3)
					v120 = v98 - int32(300)
				} else {
					v119 = int32(2)
					v120 = v98 - int32(200)
				}
			} else {
				v117 = base.B2i32(int32(99) < v98)
				if int32(99) < v98 {
					v118 = v98 - int32(100)
				} else {
					v118 = v98
				}
				v119 = v117
				v120 = v118
			}
			if v120 == int32(0) {
				v130 = v119
				v131 = v2
				v132 = int32(0)
			} else {
				v130 = v119
				v131 = int32(base.Ui32(v120) >> (uint(int32(2)) % 32))
				v132 = base.B2i32(v120&int32(3) == int32(0))
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = v132
		v156 = v79*int64(31536000) + base.I64_extend_i32_s(v130*int32(24)+(base.I32_wrap_i64(v84>>(uint(int64(63))%64))+base.I32_wrap_i64(v81))*int32(97)+v131-v132)*int64(86400) + int64(946771200)
	}
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43<<(uint(int32(2))%32)+int32(15919696))), 0, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	if v164 != 0 {
		v165 = v161 + int32(86400)
	} else {
		v165 = v161
	}
	if int32(1) < v43 {
		v168 = v165
	} else {
		v168 = v161
	}
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v170 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))))
	v171 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))))
	v172 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))))
	m.G0 = v15 + int32(16)
	return v172 + (v156 + base.I64_extend_i32_s(v168) + base.I64_extend_i32_s(v169-int32(1))*int64(86400) + v170*int64(3600) + v171*int64(60))
}
func F_timer_handler(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int64
	_ = v38
	var v39 int64
	_ = v39
	var v46 int64
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v53 int64
	_ = v53
	var v55 int64
	_ = v55
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v74 int64
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int64
	_ = v85
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int64
	_ = v97
	var v98 int64
	_ = v98
	var v105 int64
	_ = v105
	var v107 int32
	_ = v107
	var v109 int64
	_ = v109
	var v112 int64
	_ = v112
	var v113 int64
	_ = v113
	var v114 int64
	_ = v114
	var v118 int64
	_ = v118
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int64
	_ = v128
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v141 int32
	_ = v141
	var v142, v142__h uint64
	_, _ = v142, v142__h
	var v147, v147__h uint64
	_, _ = v147, v147__h
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = F_my_thread_init(m)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v18 = F___pthread_mutex_lock(m, int32(27394528))
	mBase = m.M
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27394672, 0, 1))))
	if v20 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	goto L6
L4:
	;
	goto L5
L5:
	;
	v164 = F___pthread_mutex_unlock(m, int32(27394528))
	mBase = m.M
	v165 = int32(0)
	v167 = m.G1
	v169 = v167 + int32(368)
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4))) = v165
	if v170 == v165 {
		goto L29
	} else {
		goto L30
	}
L6:
	;
	v32 = m.G0
	v33 = int32(16)
	v34 = v32 - v33
	m.G0 = v34
	v37 = F___clock_gettime(m, int32(0), v34)
	mBase = m.M
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8)))
	v39 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4))))
	m.G0 = v34 + v33
	v46 = base.I64_div_u_s(v39, int64(1000))
	goto L8
L7:
	;
	goto L5
L8:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394492, 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 8)))
	v53 = (v38*int64(1000000) + v46) * int64(1000)
	v55 = base.I64_div_u_s(v53, int64(1000000000))
	if v55 < v51 {
		v133 = v50
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v141 = int32(0)
	base.Simd_p_fx106(m, v133, v11)
	v152 = F___pthread_cond_timedwait(m, int32(27394556), int32(27394528), v11)
	mBase = m.M
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27394672, 0, 1))))
	if v154 != 0 {
		goto L6
	} else {
		goto L27
	}
L10:
	;
	v60 = base.I32_wrap_i64(v53 - v55*int64(1000000000))
	if v51 == v55 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
	if v60 < v62 {
		v133 = v50
		goto L9
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v64 = v50
	goto L15
L14:
	;
	goto L13
L15:
	;
	v72 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 32, 1))) = uint8(v72)
	v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 8)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 44, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 40, 4)))
	v79 = F_queue_remove(m, int32(27394492), v72)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L1
	} else {
		goto L17
	}
L16:
	;
	v133 = v127
	goto L9
L17:
	;
	m.T0[v76].(func(*base.Module, int32))(m, v75)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L1
	} else {
		goto L18
	}
L18:
	;
	if v74 == int64(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394492, 0, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 4)))
	v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 8)))
	if v55 < v128 {
		v133 = v127
		goto L9
	} else {
		goto L24
	}
L20:
	;
	v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 8)))
	if v85 == int64(0) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v91 = m.G0
	v92 = int32(16)
	v93 = v91 - v92
	m.G0 = v93
	v96 = F___clock_gettime(m, int32(0), v93)
	mBase = m.M
	v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 8)))
	v98 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 4))))
	m.G0 = v93 + v92
	v105 = base.I64_div_u_s(v98, int64(1000))
	goto L22
L22:
	;
	v107 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 32, 1))) = uint8(v107)
	v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 8)))
	v112 = (v97*int64(1000000) + v105 + v109) * int64(1000)
	v113 = int64(1000000000)
	v114 = base.I64_div_u_s(v112, v113)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 8))) = v114
	v118 = v112 - v114*v113
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = uint32(v118)
	F_queue_insert(m, int32(27394492), v64)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L1
	} else {
		goto L23
	}
L23:
	;
	goto L19
L24:
	;
	if v128 != v55 {
		v64 = v127
		goto L15
	} else {
		goto L25
	}
L25:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 8, 4)))
	if v131 <= v60 {
		v64 = v127
		goto L15
	} else {
		goto L26
	}
L26:
	;
	goto L16
L27:
	;
	goto L7
L28:
	;
	m.G0 = v11 + int32(16)
	return int32(0)
L29:
	;
	goto L28
L30:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 144, 1))))
	if v175 == int32(0) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v180 = F_pthread_mutex_destroy(m, v170+int32(56))
	mBase = m.M
	v183 = F_pthread_cond_destroy(m, v170+int32(4))
	mBase = m.M
	v185 = F___pthread_mutex_lock(m, int32(18966624))
	mBase = m.M
	v186 = int32(18966424)
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966424, 0, 4)))
	v190 = v188 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966424, 0, 4))) = v190
	if v190 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v195 = F_pthread_cond_signal(m, int32(18966680))
	mBase = m.M
	goto L34
L33:
	;
	goto L34
L34:
	;
	v197 = F___pthread_mutex_unlock(m, int32(18966624))
	mBase = m.M
	F___wrap_free(m, v170)
	mBase = m.M
	goto L29
}
func F_tpool_wait_end(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	v2 = m.G1
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2+int32(376))), 0, 4)))
	if v5 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
		m.T0[v7].(func(*base.Module, int32))(m, v5)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}

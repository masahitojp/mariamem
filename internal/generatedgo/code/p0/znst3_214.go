package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__214__thread_proxyB8ne200100INS_5tupleIJNS_10unique_ptrINS_15__thread_structENS_14default_deleteIS3_EEEEMN5tpool19thread_pool_genericEFvPNS7_11worker_dataEEPS8_SA_EEEEEPvSF_(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int64
	_ = v78
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v90 int64
	_ = v90
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = l0
	v11 = F__ZNSt3__219__thread_local_dataEv(m)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		v52 = int32(m.ExcTag)
		v53 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v8
		F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev(m, v8+int32(12))
		mBase = m.M
		v61 = m.ExcPending
		if v61 != 0 {
		} else {
			{
				m.ExcTag = uint32(v52)
				m.ExcVals[0] = uint64(v53)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v18 = m.G1
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(4))), 0, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 4)))
		v25 = v22 + v16<<(uint(int32(2))%32)
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
		if v13 != v26 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v13
			v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 38, 1))))
			v31 = v29 | int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 38, 1))) = uint8(v31)
		} else {
		}
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v37 = int32(1)
		v39 = v35 + v36>>(uint(v37)%32)
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		if v36&v37 != 0 {
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v34)), 0, 4)))
			v46 = v45
		} else {
			v46 = v34
		}
		m.T0[v46].(func(*base.Module, int32, int32))(m, v39, v40)
		mBase = m.M
		v48 = m.ExcPending
		if v48 != 0 {
			v52 = int32(m.ExcTag)
			v53 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v8
			F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev(m, v8+int32(12))
			mBase = m.M
			v61 = m.ExcPending
			if v61 != 0 {
			} else {
				{
					m.ExcTag = uint32(v52)
					m.ExcVals[0] = uint64(v53)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
			if v63 != 0 {
				v66 = F__ZNSt3__215__thread_structD2Ev(m, v63)
				mBase = m.M
				v67 = m.ExcPending
				if v67 != 0 {
					return int32(0)
				} else {
					if v66 == int32(0) {
					} else {
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v71 == int32(0) {
						} else {
							v75 = F_malloc_usable_size(m, v66)
							mBase = m.M
							v78 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v75))
						}
					}
					F_dlfree(m, v66)
					mBase = m.M
					if l0 == int32(0) {
					} else {
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v83 == int32(0) {
						} else {
							v87 = F_malloc_usable_size(m, l0)
							mBase = m.M
							v90 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v87))
						}
					}
					F_dlfree(m, l0)
					mBase = m.M
					m.G0 = v8 + int32(16)
					return int32(0)
				}
			} else {
				if l0 == int32(0) {
				} else {
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v83 == int32(0) {
					} else {
						v87 = F_malloc_usable_size(m, l0)
						mBase = m.M
						v90 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v87))
					}
				}
				F_dlfree(m, l0)
				mBase = m.M
				m.G0 = v8 + int32(16)
				return int32(0)
			}
		}
	}
}
func F__ZNSt3__214__thread_proxyB8ne200100INS_5tupleIJNS_10unique_ptrINS_15__thread_structENS_14default_deleteIS3_EEEEZN20fsp_binlog_page_fifo18start_flush_threadEvE3_x24_0EEEEEPvSA_(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v81 int64
	_ = v81
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v106 int64
	_ = v106
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v171 int32
	_ = v171
	var v179 int32
	_ = v179
	var v180 int64
	_ = v180
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v205 int64
	_ = v205
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v217 int64
	_ = v217
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = l0
	goto L1
L1:
	;
	v13 = F__ZNSt3__219__thread_local_dataEv(m)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	if v190 != 0 {
		goto L48
	} else {
		goto L49
	}
L3:
	;
	v179 = int32(m.ExcTag)
	v180 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev(m, v10+int32(12))
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L46
	} else {
		goto L47
	}
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v20 = m.G1
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(4))), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 68, 4)))
	v27 = v24 + v18<<(uint(int32(2))%32)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	if v15 != v28 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
	v39 = F___pthread_mutex_lock(m, v38)
	mBase = m.M
	v40 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 157, 1))) = uint8(v40)
	v43 = v38 + int32(28)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	if v45 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v15
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 38, 1))))
	v33 = v31 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 38, 1))) = uint8(v33)
	goto L8
L7:
	;
	goto L8
L8:
	;
	goto L5
L9:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 158, 1))))
	if v69 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L10:
	;
	v49 = F___private_cond_signal(m, v43, int32(-1))
	mBase = m.M
	goto L9
L11:
	;
	goto L12
L12:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 4)))
	if v50 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v52 = v38 + int32(36)
	goto L16
L14:
	;
	goto L15
L15:
	;
	goto L9
L16:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v59 = base.AtomicRmwCmpxchg32(m, v52, int32(0), v55, v55+int32(1))
	if v55 != v59 {
		goto L16
	} else {
		goto L18
	}
L17:
	;
	F___wasilibc_futex_wake_wasix(m, v52, int32(2147483647))
	mBase = m.M
	goto L15
L18:
	;
	goto L17
L19:
	;
	v73 = v38 + int32(88)
	goto L22
L20:
	;
	goto L21
L21:
	;
	v144 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 157, 1))) = uint8(v144)
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	if v147 == v144 {
		goto L37
	} else {
		goto L38
	}
L22:
	;
	v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 80, 8)))
	if v81 == int64(-1) {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	goto L21
L24:
	;
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 158, 1))))
	if v134 != int32(1) {
		goto L22
	} else {
		goto L35
	}
L25:
	;
	v131 = F___pthread_cond_timedwait(m, v43, v38, int32(0))
	mBase = m.M
	goto L34
L26:
	;
	v89 = v73 + base.I32_wrap_i64(v81)&int32(1)*int32(28)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
	if v90 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v106 = v81 + int64(1)
	v112 = v73 + base.I32_wrap_i64(v106)&int32(1)*int32(28)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 8, 4)))
	if v113 == int32(0) {
		goto L25
	} else {
		goto L31
	}
L28:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v94<<(uint(int32(2))%32))), 0, 4)))
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 5, 1))))
	if v99 != int32(1) {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	F__ZN20fsp_binlog_page_fifo14flush_one_pageEyb(m, v38, v81, int32(0))
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L3
	} else {
		goto L30
	}
L30:
	;
	goto L24
L31:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 12, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+v117<<(uint(int32(2))%32))), 0, 4)))
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 5, 1))))
	if v122 != int32(1) {
		goto L25
	} else {
		goto L32
	}
L32:
	;
	F__ZN20fsp_binlog_page_fifo14flush_one_pageEyb(m, v38, v106, int32(0))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L3
	} else {
		goto L33
	}
L33:
	;
	goto L24
L34:
	;
	goto L24
L35:
	;
	goto L23
L36:
	;
	v171 = F___pthread_mutex_unlock(m, v38)
	mBase = m.M
	goto L2
L37:
	;
	v151 = F___private_cond_signal(m, v43, int32(-1))
	mBase = m.M
	goto L36
L38:
	;
	goto L39
L39:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 4)))
	if v152 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v154 = v38 + int32(36)
	goto L43
L41:
	;
	goto L42
L42:
	;
	goto L36
L43:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	v161 = base.AtomicRmwCmpxchg32(m, v154, int32(0), v157, v157+int32(1))
	if v157 != v161 {
		goto L43
	} else {
		goto L45
	}
L44:
	;
	F___wasilibc_futex_wake_wasix(m, v154, int32(2147483647))
	mBase = m.M
	goto L42
L45:
	;
	goto L44
L46:
	;
	return int32(0)
L47:
	;
	{
		m.ExcTag = uint32(v179)
		m.ExcVals[0] = uint64(v180)
		m.ExcPending = 1
	}
	goto L46
L48:
	;
	v193 = F__ZNSt3__215__thread_structD2Ev(m, v190)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L46
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	if l0 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L51:
	;
	if v193 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	goto L50
L53:
	;
	F_dlfree(m, v193)
	mBase = m.M
	goto L52
L54:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v198 == int32(0) {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v202 = F_malloc_usable_size(m, v193)
	mBase = m.M
	v205 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v202))
	goto L53
L56:
	;
	m.G0 = v10 + int32(16)
	return int32(0)
L57:
	;
	F_dlfree(m, l0)
	mBase = m.M
	goto L56
L58:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v210 == int32(0) {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v214 = F_malloc_usable_size(m, l0)
	mBase = m.M
	v217 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v214))
	goto L57
}
func F__ZNSt3__214__thread_proxyB8ne200100INS_5tupleIJNS_10unique_ptrINS_15__thread_structENS_14default_deleteIS3_EEEEZN7Manager12scheduleKillERKNS_10shared_ptrI7SessionEEEUlvE_EEEEEPvSF_(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int64
	_ = v40
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int64
	_ = v65
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int64
	_ = v77
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l0
	v10 = F__ZNSt3__219__thread_local_dataEv(m)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		v39 = int32(m.ExcTag)
		v40 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev(m, v7+int32(12))
		mBase = m.M
		v48 = m.ExcPending
		if v48 != 0 {
		} else {
			{
				m.ExcTag = uint32(v39)
				m.ExcVals[0] = uint64(v40)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
		v17 = m.G1
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(4))), 0, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 4)))
		v24 = v21 + v15<<(uint(int32(2))%32)
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
		if v12 != v25 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v12
			v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 38, 1))))
			v30 = v28 | int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 38, 1))) = uint8(v30)
		} else {
		}
		F__ZZN7Manager12scheduleKillERKNSt3__210shared_ptrI7SessionEEENKUlvE_clEv(m, l0+int32(4))
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			v39 = int32(m.ExcTag)
			v40 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev(m, v7+int32(12))
			mBase = m.M
			v48 = m.ExcPending
			if v48 != 0 {
			} else {
				{
					m.ExcTag = uint32(v39)
					m.ExcVals[0] = uint64(v40)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
			if v50 != 0 {
				v53 = F__ZNSt3__215__thread_structD2Ev(m, v50)
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					return int32(0)
				} else {
					if v53 == int32(0) {
					} else {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v58 == int32(0) {
						} else {
							v62 = F_malloc_usable_size(m, v53)
							mBase = m.M
							v65 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v62))
						}
					}
					F_dlfree(m, v53)
					mBase = m.M
					if l0 == int32(0) {
					} else {
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v70 == int32(0) {
						} else {
							v74 = F_malloc_usable_size(m, l0)
							mBase = m.M
							v77 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v74))
						}
					}
					F_dlfree(m, l0)
					mBase = m.M
					m.G0 = v7 + int32(16)
					return int32(0)
				}
			} else {
				if l0 == int32(0) {
				} else {
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v70 == int32(0) {
					} else {
						v74 = F_malloc_usable_size(m, l0)
						mBase = m.M
						v77 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v74))
					}
				}
				F_dlfree(m, l0)
				mBase = m.M
				m.G0 = v7 + int32(16)
				return int32(0)
			}
		}
	}
}

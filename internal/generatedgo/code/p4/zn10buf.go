package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN10buf_pool_t22insert_into_flush_listEP10buf_page_tP11buf_block_ty(m *base.Module, l0 int32, l1 int32, l2 int64) {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v8 int32
	_ = v8
	var v10 int64
	_ = v10
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	v3 = l2
	v8 = m.G0
	v10 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8)))))
	if base.Ui64(v10) <= base.Ui64(int64(1)) {
		if base.I32_wrap_i64(v10) == int32(1) {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742560, 0, 4)))
			if v17 == l1 {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 184, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742560, 0, 4))) = v20
			} else {
			}
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 0, 4)))
			if v23 != 0 {
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742580, 0, 4)))
				v51 = l1 + v50
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
				if v52 != 0 {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+v52)), 0, 4))) = v54
					v59 = v54
				} else {
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742576, 0, 4))) = v57
					v59 = v57
				}
				if v59 != 0 {
					v62 = v50 + v59
				} else {
					v62 = int32(18742568)
				}
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4))) = v63
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 8))) = int64(0)
				v67 = int32(18742568)
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 0, 4))) = v69 - int32(1)
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742580, 0, 4)))
				if l0 != 0 {
					v78 = l1 + v77
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4))) = l0
					v80 = l0 + v77
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4))) = v81
					if v81 != 0 {
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742580, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v84)), 0, 4))) = l1
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4))) = l1
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742576, 0, 4)))
					if v89 == l0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742576, 0, 4))) = l1
					} else {
					}
				} else {
					v91 = l1 + v77
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4))) = int32(0)
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742572, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4))) = v95
					if v95 != 0 {
						v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742580, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v98)), 0, 4))) = l1
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742572, 0, 4))) = l1
					v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742576, 0, 4)))
					if v104 != 0 {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742576, 0, 4))) = l1
					}
				}
				v115 = int32(18742568)
				v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 0, 4))) = v117 + int32(1)
				atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8))), uint64(v3))
				return
			} else {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824017), int32(8594867), int32(333))
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					m.ExcPending = 0
					m.G0 = v8
					F__ZSt9terminatev(m)
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		} else {
			v38 = base.AtomicLoad32_16u(m, l1, int32(178))
			v40 = v38 & int32(7)
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
			if v40 != 0 {
				v44 = int32(512) << (uint(v40) % 32)
			} else {
				v44 = v43
			}
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742564, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742564, 0, 4))) = v44 + v46
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742580, 0, 4)))
			if l0 != 0 {
				v78 = l1 + v77
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4))) = l0
				v80 = l0 + v77
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4))) = v81
				if v81 != 0 {
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742580, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v84)), 0, 4))) = l1
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4))) = l1
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742576, 0, 4)))
				if v89 == l0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742576, 0, 4))) = l1
				} else {
				}
			} else {
				v91 = l1 + v77
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4))) = int32(0)
				v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742572, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4))) = v95
				if v95 != 0 {
					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742580, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v98)), 0, 4))) = l1
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742572, 0, 4))) = l1
				v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742576, 0, 4)))
				if v104 != 0 {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742576, 0, 4))) = l1
				}
			}
			v115 = int32(18742568)
			v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 0, 4))) = v117 + int32(1)
			atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8))), uint64(v3))
			return
		}
	} else {
		return
	}
}
func F__ZN10buf_pool_t8allocateEv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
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
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	v6 = m.G0
	goto L3
L1:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	return v13
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742776, 0, 4)))
	if v13 == int32(0) {
		goto L2
	} else {
		goto L5
	}
L4:
	;
	v68 = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v13, int32(180), 4))), uint32(v68))
	goto L2
L5:
	;
	goto L7
L6:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742784, 0, 4)))
	v42 = v13 + v41
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	if v43 != 0 {
		goto L19
	} else {
		goto L20
	}
L7:
	;
	v17 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v13, int32(180), 4)))))
	if base.Ui32(int32(3)) <= base.Ui32(v17) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	m.ExcPending = 0
	m.G0 = v6
	F__ZSt9terminatev(m)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L16
	} else {
		goto L17
	}
L10:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8895197), int32(8704841), int32(1286))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 0, 4)))
	if v26 != 0 {
		goto L6
	} else {
		goto L14
	}
L13:
	;
	goto L1
L14:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824017), int32(8594867), int32(333))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L9
	} else {
		goto L15
	}
L15:
	;
	goto L1
L16:
	;
	return int32(0)
L17:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L18:
	;
	if v50 != 0 {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v41)), 0, 4))) = v45
	v50 = v45
	goto L18
L20:
	;
	goto L21
L21:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742780, 0, 4))) = v48
	v50 = v48
	goto L18
L22:
	;
	v53 = v50 + v41
	goto L24
L23:
	;
	v53 = int32(18742772)
	goto L24
L24:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = v54
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 8))) = int64(0)
	v58 = int32(18742772)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 0, 4))) = v60 - int32(1)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742032, 0, 4)))
	if v65 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v66 = F__ZN10buf_pool_t8withdrawER10buf_page_t(m, v13)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L16
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	goto L4
L28:
	;
	if v66 != 0 {
		goto L3
	} else {
		goto L29
	}
L29:
	;
	goto L27
}
func F__ZN10buf_pool_t8get_infoEP15buf_pool_info_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v54 int64
	_ = v54
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v60 int64
	_ = v60
	var v66 int64
	_ = v66
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v104 float64
	_ = v104
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v211 int64
	_ = v211
	var v214 int32
	_ = v214
	var v215 int64
	_ = v215
	var v217 int64
	_ = v217
	var v229 int64
	_ = v229
	var v233 int32
	_ = v233
	var v234, v234__h uint64
	_, _ = v234, v234__h
	var v240, v240__h uint64
	_, _ = v240, v240__h
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v254 int32
	_ = v254
	v7 = m.G0
	v9 = F___pthread_mutex_lock(m, int32(18742272))
	mBase = m.M
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742028, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v11
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v14
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742872, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v17
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v20
	v23 = F___pthread_mutex_lock(m, int32(18742528))
	mBase = m.M
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v25
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742876, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v28
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618856, 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v32
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742588, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(base.Ui32(v35) >> (uint(int32(1)) % 32))
	v39 = F__Z21os_aio_pending_writesv(m)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		m.ExcPending = 0
		m.G0 = v7
		F__ZSt9terminatev(m)
		mBase = m.M
		v254 = m.ExcPending
		if v254 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v39
		v43 = F___pthread_mutex_unlock(m, int32(18742528))
		mBase = m.M
		v47 = m.G0
		v49 = v47 - int32(16)
		m.G0 = v49
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 8))) = int64(0)
		v54 = int64(1000000000)
		v57 = F___wasi_clock_time_get(m, int32(0), v54, v49+int32(8))
		mBase = m.M
		v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 8)))
		v60 = base.I64_div_u_s(v58, v54)
		m.G0 = v49 + int32(16)
		v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18742320, 0, 8)))
		v71 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18742052), int32(0), 4)))))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v71
		v73 = int32(18742056)
		v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742056, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v74
		v76 = int32(18742060)
		v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742060, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v77
		v79 = int32(18742064)
		v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742064, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v80
		v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742068, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v83
		v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742072, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v86
		v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742076, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v89
		v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742080, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v92
		v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742084, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v95
		v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742056, 0, 4)))
		v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742100, 0, 4)))
		v104 = base.F64_add(base.F64_convert_i64_s(v60-v66), float64(0.001))
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = base.F64_div(base.F64_convert_i32_u(v98-v100), v104)
		v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742064, 0, 4)))
		v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742108, 0, 4)))
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = base.F64_div(base.F64_convert_i32_u(v108-v110), v104)
		v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742060, 0, 4)))
		v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742104, 0, 4)))
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = base.F64_div(base.F64_convert_i32_u(v116-v118), v104)
		v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742096, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v71 - v124
		if v71 != v124 {
			v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742056, 0, 4)))
			v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742100, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v129 - v131
			v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742080, 0, 4)))
			v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742124, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v135 - v137
			v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742084, 0, 4)))
			v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742128, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v141 - v143
		} else {
		}
		v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742080, 0, 4)))
		v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742124, 0, 4)))
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = base.F64_div(base.F64_convert_i32_u(v147-v149), v104)
		v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742084, 0, 4)))
		v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742128, 0, 4)))
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = base.F64_div(base.F64_convert_i32_u(v155-v157), v104)
		v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742068, 0, 4)))
		v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742112, 0, 4)))
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 8))) = base.F64_div(base.F64_convert_i32_u(v163-v165), v104)
		v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742072, 0, 4)))
		v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742116, 0, 4)))
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8))) = base.F64_div(base.F64_convert_i32_u(v171-v173), v104)
		v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742076, 0, 4)))
		v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742120, 0, 4)))
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8))) = base.F64_div(base.F64_convert_i32_u(v179-v181), v104)
		v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742876, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v187
		v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619584, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v190
		v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619576, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v193
		v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619588, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v196
		v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619580, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v199
		v204 = m.G0
		v206 = v204 - int32(16)
		m.G0 = v206
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 8, 8))) = int64(0)
		v211 = int64(1000000000)
		v214 = F___wasi_clock_time_get(m, int32(0), v211, v206+int32(8))
		mBase = m.M
		v215 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 8, 8)))
		v217 = base.I64_div_u_s(v215, v211)
		m.G0 = v206 + int32(16)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18742320, 0, 8))) = v217
		v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18742052, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18742096, 0, 8))) = v229
		v233 = int32(0)
		base.Simd_p_fx681(m)
		v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742092, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742136, 0, 4))) = v245
		v248 = F___pthread_mutex_unlock(m, int32(18742272))
		mBase = m.M
		return
	}
}

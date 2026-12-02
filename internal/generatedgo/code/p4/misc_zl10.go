package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL10MYSQLerrorP3THDPKc(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	v9 = m.G0
	v11 = v9 - int32(544)
	m.G0 = v11
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8522866, 0, 1))))
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v17 == int32(0) {
		v40 = v16
		v41 = v17
		goto L4
	} else {
		goto L5
	}
L1:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10560, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	if v87 < int32(0) {
		goto L21
	} else {
		goto L22
	}
L2:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 596, 4)))
	v82 = v81
	v83 = v80
	goto L1
L3:
	;
	if v41-v40 == int32(0) {
		goto L2
	} else {
		goto L11
	}
L4:
	;
	goto L3
L5:
	;
	if v16 != v17 {
		v40 = v16
		v41 = v17
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v25 = l1 + int32(1)
	v26 = int32(8522867)
	goto L7
L7:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	if v30 == int32(0) {
		v40 = v29
		v41 = v30
		goto L4
	} else {
		goto L9
	}
L8:
	;
	v40 = v29
	v41 = v30
	goto L4
L9:
	;
	v33 = int32(1)
	if v29 == v30 {
		v25 = v25 + v33
		v26 = v26 + v33
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8520520, 0, 1))))
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v49 == int32(0) {
		v72 = v48
		v73 = v49
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v73-v72 == int32(0) {
		goto L2
	} else {
		goto L20
	}
L13:
	;
	goto L12
L14:
	;
	if v48 != v49 {
		v72 = v48
		v73 = v49
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v57 = l1 + int32(1)
	v58 = int32(8520521)
	goto L16
L16:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	if v62 == int32(0) {
		v72 = v61
		v73 = v62
		goto L13
	} else {
		goto L18
	}
L17:
	;
	v72 = v61
	v73 = v62
	goto L13
L18:
	;
	v65 = int32(1)
	if v61 == v62 {
		v57 = v57 + v65
		v58 = v58 + v65
		goto L16
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	v82 = l1
	v83 = v78
	goto L1
L21:
	;
	v90 = int32(16)
	goto L23
L22:
	;
	v90 = int32(28)
	goto L23
L23:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+v90)), 0, 4)))
	if v92 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v94 = v92
	goto L26
L25:
	;
	v94 = int32(8951523)
	goto L26
L26:
	;
	v95 = F_strlen(m, v94)
	mBase = m.M
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v98 = v11 + int32(20)
	v100 = int32(512)
	base.MemoryFill(m, v98, int32(0), v100)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 540, 4))) = v96
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 536, 4))) = v95
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 532, 4))) = v94
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(16058220)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 256, 4)))
	v109 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v98, v100, v94, v95, v96)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	return
L28:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v111
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v98
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v82
	F_my_printf_error(m, int32(1064), v107, int32(0), v11)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	m.G0 = v11 + int32(544)
	return
}
func F__ZL10log_writerv(m *base.Module) int64 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int64
	_ = v18
	var v21 int64
	_ = v21
	var v24 int64
	_ = v24
	var v26 int64
	_ = v26
	var v28 int32
	_ = v28
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v79 int64
	_ = v79
	var v81 int64
	_ = v81
	var v83 int64
	_ = v83
	var v86 int64
	_ = v86
	var v89 int64
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int64
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v113 int64
	_ = v113
	var v119 int32
	_ = v119
	var v121 int64
	_ = v121
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v198 int64
	_ = v198
	var v204 int64
	_ = v204
	var v205 int64
	_ = v205
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v220 int64
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	v1 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v18 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744008), int32(0), 8)))))
	v21 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744000), int32(0), 8)))))
	v24 = v18 + v21&int64(8589934591)
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744144, 0, 8)))
	if base.Ui64(v24) <= base.Ui64(v26) {
		v28 = int32(27744040)
		for {
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
			v40 = int32(1)
			v44 = v39 & int32(2147483647)
			if v44 != v40 {
				v47 = v39 - v40
			} else {
				v47 = int32(0)
			}
			if v44 != int32(2147483647) {
				v51 = v47
			} else {
				v51 = int32(0)
			}
			v53 = base.AtomicRmwCmpxchg32(m, v28, int32(0), v39, v51)
			if v53 != v39 {
				continue
			} else {
				break
			}
			break
		}
		if v51 != 0 {
		} else {
			v55 = int32(0)
			if base.B2i32(v38 == v55)&base.B2i32(v55 <= v39) != 0 {
			} else {
				F___wasilibc_futex_wake_wasix(m, v28, v44)
				mBase = m.M
			}
		}
		m.G0 = v14 + int32(16)
		return v24
	} else {
		F__ZN17group_commit_lock11set_pendingEy(m, int32(27743936), v24)
		mBase = m.M
		v66 = m.ExcPending
		if v66 != 0 {
			m.ExcPending = 0
			m.G0 = v14
			F__ZSt9terminatev(m)
			mBase = m.M
			v74 = m.ExcPending
			if v74 != 0 {
				return int64(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744224, 0, 4)))
			v79 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744008), int32(0), 8)))))
			v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744144, 0, 8)))
			v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744216, 0, 8)))
			v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744032, 0, 8)))
			v89 = base.I64_rem_u_s(v81-v83, v86-int64(12288))
			v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
			v93 = v76 - int32(1)
			v95 = base.I32_wrap_i64(v24 - v79)
			if base.Ui32(v95) <= base.Ui32(v93) {
				v98 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v91)), 0, 1))) = uint8(v98)
				v151 = v76
			} else {
				v100 = int32(27744000)
				v101 = int32(0)
				v102 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v100, int32(0), 8)))))
				v103 = int32(27744132)
				v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744132, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744132, 0, 4))) = v105 + base.I32_wrap_i64(int64(base.Ui64(v102)>>(uint(int64(34))%64)))
				v112 = v95 & v93
				v113 = base.I64_extend_i32_u(v112)
				atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v100, int32(0), 8))), uint64(v113))
				v119 = v95 & (v101 - v76)
				v121 = v79 + base.I64_extend_i32_u(v119)
				atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744008), int32(0), 8))), uint64(v121))
				if v112 != 0 {
					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
					v127 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+v95)), 0, 1))) = uint8(v127)
					v132 = (v112 + int32(15)) & int32(-16)
					if v132 != 0 {
						v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744152, 0, 4)))
						v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
						base.MemoryCopy(m, v134, v136+v119, v132)
					} else {
					}
					v141 = v76 + v119
				} else {
					v141 = v95
				}
				v142 = int32(27744152)
				v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744152, 0, 4)))
				v145 = int32(27744128)
				v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744152, 0, 4))) = v146
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4))) = v143
				v151 = v141
			}
			v155 = int32(27744136)
			v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744136, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744136, 0, 4))) = v157 + int32(1)
			v161 = int32(27744040)
			for {
				v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
				v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
				v173 = int32(1)
				v177 = v172 & int32(2147483647)
				if v177 != v173 {
					v180 = v172 - v173
				} else {
					v180 = int32(0)
				}
				if v177 != int32(2147483647) {
					v184 = v180
				} else {
					v184 = int32(0)
				}
				v186 = base.AtomicRmwCmpxchg32(m, v161, int32(0), v172, v184)
				if v186 != v172 {
					continue
				} else {
					break
				}
				break
			}
			if v184 != 0 {
			} else {
				v188 = int32(0)
				if base.B2i32(v171 == v188)&base.B2i32(v188 <= v172) != 0 {
				} else {
					F___wasilibc_futex_wake_wasix(m, v161, v177)
					mBase = m.M
				}
			}
			v198 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744032, 0, 8)))
			v204 = (v89 + int64(12288)) & (base.I64_extend_i32_u(v93) ^ int64(-1))
			v205 = v198 - v204
			if base.Ui64(v205) < base.Ui64(base.I64_extend_i32_u(v151)) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v91
				v209 = base.I32_wrap_i64(v205)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v209
				F__ZN10log_file_t5writeEyN3st_4spanIKhEE(m, int32(27744180), v204, v14+int32(8))
				mBase = m.M
				v215 = m.ExcPending
				if v215 != 0 {
					return int64(0)
				} else {
					v220 = int64(12288)
					v221 = v209 + v91
					v222 = v151 - v209
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v222
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v221
					F__ZN10log_file_t5writeEyN3st_4spanIKhEE(m, int32(27744180), v220, v14)
					mBase = m.M
					v227 = m.ExcPending
					if v227 != 0 {
						return int64(0)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744144, 0, 8))) = v24
						m.G0 = v14 + int32(16)
						return v24
					}
				}
			} else {
				v220 = v204
				v221 = v91
				v222 = v151
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v222
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v221
				F__ZN10log_file_t5writeEyN3st_4spanIKhEE(m, int32(27744180), v220, v14)
				mBase = m.M
				v227 = m.ExcPending
				if v227 != 0 {
					return int64(0)
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744144, 0, 8))) = v24
					m.G0 = v14 + int32(16)
					return v24
				}
			}
		}
	}
}
func F__ZL10spike_readP6st_vioPhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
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
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32, int32) int32)(m, v5, l1, l2)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 == int32(-1) {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
			v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, v13)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				v18 = v16
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v18
				return v7
			}
		} else {
			v18 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v18
			return v7
		}
	}
}

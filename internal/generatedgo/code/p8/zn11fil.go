package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN11fil_space_t12try_to_closeEPS_b(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v67 int64
	_ = v67
	var v70 int32
	_ = v70
	var v71 int64
	_ = v71
	var v73 int64
	_ = v73
	var v79 int64
	_ = v79
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v175 int32
	_ = v175
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v13 = int32(18739480)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739480, 0, 4)))
	if v14 == v13 {
		v175 = int32(0)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(32)
	return v175
L2:
	;
	v18 = l1
	v19 = v14
	goto L3
L3:
	;
	if v19-int32(16) == l0 {
		v162 = v18
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v175 = int32(0)
	goto L1
L5:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v167 != int32(18739480) {
		v18 = v162
		v19 = v167
		goto L3
	} else {
		goto L52
	}
L6:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 122, 1))))
	if v28 != 0 {
		v162 = v18
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
	switch v29 + int32(2) {
	case 0, 2:
		v162 = v18
		goto L5
	default:
		goto L8
	}
L8:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744376, 0, 4)))
	if base.Ui32(v33-int32(1)) < base.Ui32(v29) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619036, 0, 4)))
	if base.Ui32(v29) < base.Ui32(v38+v33) {
		v162 = v18
		goto L5
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
	if v42 == int32(-1) {
		v162 = v18
		goto L5
	} else {
		goto L13
	}
L12:
	;
	goto L11
L13:
	;
	v47 = base.AtomicRmwOr32(m, v19, int32(76), int32(536870912))
	if base.Ui32(int32(1073741823)) < base.Ui32(v47) {
		v162 = v18
		goto L5
	} else {
		goto L14
	}
L14:
	;
	if v47&int32(536870911) != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v54 = int32(0)
	if v18&int32(1) == v54 {
		v162 = v54
		goto L5
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	F__ZN10fil_node_t26prepare_to_close_or_detachEv(m, v41)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L36
	} else {
		goto L38
	}
L18:
	;
	goto L19
L19:
	;
	v60 = m.G0
	v62 = v60 - int32(16)
	m.G0 = v62
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 8))) = int64(0)
	v67 = int64(1000000000)
	v70 = F___wasi_clock_time_get(m, int32(0), v67, v62+int32(8))
	mBase = m.M
	v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 8)))
	v73 = base.I64_div_u_s(v71, v67)
	goto L24
L21:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L36
	} else {
		goto L37
	}
L22:
	;
	v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739464, 0, 8)))
	if v73-v79 < int64(5) {
		v162 = v54
		goto L5
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	m.G0 = v62 + int32(16)
	goto L22
L26:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739464, 0, 8))) = v73
	v86 = v47 & int32(268435455)
	if v86 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	if v47&int32(268435456) != 0 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L29
L29:
	;
	if v47&int32(268435456) == int32(0) {
		v162 = v54
		goto L5
	} else {
		goto L34
	}
L30:
	;
	v92 = int32(8698861)
	goto L32
L31:
	;
	v92 = int32(8951523)
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v92
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v87
	F__Z21sql_print_informationPKcz(m, int32(8505483), v11+int32(16))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L21
	} else {
		goto L33
	}
L33:
	;
	v162 = v54
	goto L5
L34:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v105
	F__Z21sql_print_informationPKcz(m, int32(8698807), v11)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L21
	} else {
		goto L35
	}
L35:
	;
	v162 = v54
	goto L5
L36:
	;
	return int32(0)
L37:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L38:
	;
	goto L41
L39:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4))) = int32(-1)
	v137 = int32(1)
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739476, 0, 4)))
	if v139 != 0 {
		v175 = v137
		goto L1
	} else {
		goto L48
	}
L41:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
	v122 = F__Z18os_file_close_funci(m, v121)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L36
	} else {
		goto L47
	}
L44:
	;
	if v122 != 0 {
		goto L40
	} else {
		goto L45
	}
L45:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8454260), int32(8704066), int32(480))
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L43
	} else {
		goto L46
	}
L46:
	;
	goto L39
L47:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L48:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v142 = v140 + int32(16)
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 20, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739392, 0, 4)))
	if v140 == v145 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739392, 0, 4))) = v143 - int32(16)
	goto L51
L50:
	;
	goto L51
L51:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v151
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 4, 4))) = v143
	v154 = int32(18739484)
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739484, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = v142
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739484, 0, 4))) = v142
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 16, 4))) = int32(18739480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 20, 4))) = v155
	v175 = v137
	goto L1
L52:
	;
	goto L4
}
func F__ZN11fil_space_t3addEPKc13pfs_os_file_tjbbj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	v11 = m.G0
	v14 = F___wrap_calloc(m, int32(1), int32(40))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = l2
		v19 = F_strlen(m, l1)
		mBase = m.M
		v21 = v19 + int32(1)
		v22 = F___wrap_malloc(m, v21)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			if v21 != 0 {
				base.MemoryCopy(m, v22, l1, v21)
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v22
			if l4 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = l6
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = l0
				if l4 != 0 {
					v46 = int32(16)
				} else {
					v46 = int32(0)
				}
				if l5 != 0 {
					v49 = int32(8)
				} else {
					v49 = int32(0)
				}
				v50 = v46 | v49
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 1))) = uint8(v50)
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v52 + l3
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
				v56 = v14 + v55
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4))) = int32(0)
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v59
				if v59 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v59)), 4, 4))) = v14
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v14
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
				if v64 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v14
				} else {
				}
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v68 + int32(1)
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
				if v72 == int32(-1) {
					return v14
				} else {
					v77 = base.AtomicRmwAnd32(m, l0, int32(92), int32(-536870913))
					v78 = int32(18739456)
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739456, 0, 4)))
					v82 = v80 + int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739456, 0, 4))) = v82
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619144, 0, 4)))
					if base.Ui32(v82) < base.Ui32(v85) {
						return v14
					} else {
						v87 = int32(1)
						v89 = base.AtomicRmwAdd32(m, l0, int32(92), v87)
						v91 = F__ZN11fil_space_t12try_to_closeEPS_b(m, l0, v87)
						mBase = m.M
						v92 = m.ExcPending
						if v92 != 0 {
							return int32(0)
						} else {
							v95 = base.AtomicRmwSub32(m, l0, int32(92), int32(1))
							return v14
						}
					}
				}
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744372, 0, 4)))
				if v29 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = l6
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = l3
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = l0
					if l4 != 0 {
						v46 = int32(16)
					} else {
						v46 = int32(0)
					}
					if l5 != 0 {
						v49 = int32(8)
					} else {
						v49 = int32(0)
					}
					v50 = v46 | v49
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 1))) = uint8(v50)
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v52 + l3
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
					v56 = v14 + v55
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4))) = int32(0)
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v59
					if v59 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v59)), 4, 4))) = v14
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v14
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
					if v64 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v14
					} else {
					}
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v68 + int32(1)
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
					if v72 == int32(-1) {
						return v14
					} else {
						v77 = base.AtomicRmwAnd32(m, l0, int32(92), int32(-536870913))
						v78 = int32(18739456)
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739456, 0, 4)))
						v82 = v80 + int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739456, 0, 4))) = v82
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619144, 0, 4)))
						if base.Ui32(v82) < base.Ui32(v85) {
							return v14
						} else {
							v87 = int32(1)
							v89 = base.AtomicRmwAdd32(m, l0, int32(92), v87)
							v91 = F__ZN11fil_space_t12try_to_closeEPS_b(m, l0, v87)
							mBase = m.M
							v92 = m.ExcPending
							if v92 != 0 {
								return int32(0)
							} else {
								v95 = base.AtomicRmwSub32(m, l0, int32(92), int32(1))
								return v14
							}
						}
					}
				} else {
					F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8624880), int32(8704066), int32(295))
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
							return int32(0)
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
			}
		}
	}
}
func F__ZN11fil_space_t4openEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v100 int64
	_ = v100
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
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
	v3 = int32(0)
	if l1 != 0 {
		goto L6
	} else {
		goto L7
	}
L1:
	;
	v190 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	return v187
L2:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(88), 4))), uint32(v181))
	v187 = v179
	goto L1
L3:
	;
	v165 = int32(18739456)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739456, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739456, 0, 4))) = v167 - int32(1)
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 4)))
	v172 = F__Z18os_file_close_funci(m, v171)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L15
	} else {
		goto L59
	}
L4:
	;
	if l1 != 0 {
		v187 = v162
		goto L1
	} else {
		goto L58
	}
L5:
	;
	v162 = int32(1)
	goto L4
L6:
	;
	v7 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v8 == int32(0) {
		goto L5
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v100 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))))
	v104 = int32(0)
	v106 = F__ZNK12recv_dblwr_t9find_pageE9page_id_tyPK11fil_space_tPh(m, int32(18739312), v100<<(uint(int64(32))%64), int64(-1), v104, v104)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L15
	} else {
		goto L38
	}
L9:
	;
	v13 = v8
	goto L10
L10:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	if v16 == int32(-1) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L5
L12:
	;
	v19 = int32(0)
	v21 = F__ZL22fil_node_open_file_lowP10fil_node_tPKhb(m, v13, v19, v19)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	v31 = m.G0
	v33 = v31 - int32(144)
	m.G0 = v33
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 192, 4)))
	if v36&int32(65536) != 0 {
		goto L20
	} else {
		goto L21
	}
L15:
	;
	return int32(0)
L16:
	;
	if v21 == int32(0) {
		v162 = v3
		goto L4
	} else {
		goto L17
	}
L17:
	;
	goto L14
L18:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
	if v98 != 0 {
		v13 = v98
		goto L10
	} else {
		goto L37
	}
L19:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 1))) = uint8(v56)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 4)))
	if v58 == int32(-2) {
		goto L27
	} else {
		goto L28
	}
L20:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 1))))
	goto L24
L21:
	;
	if int32(base.Ui32(v36)>>(uint(int32(4))%32))&base.B2i32(v36&int32(224) != int32(0)) != 0 {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 1))))
	v56 = v46 & int32(-7)
	goto L19
L24:
	;
	goto L25
L25:
	;
	v56 = v49&int32(-7) | int32(2)
	goto L19
L26:
	;
	m.G0 = v33 + int32(144)
	goto L18
L27:
	;
	v62 = v56 | int32(9)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 1))) = uint8(v62)
	goto L26
L28:
	;
	goto L29
L29:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 138, 1))))
	if v65 != int32(1) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v84 = F_fstat(m, v64, v33)
	mBase = m.M
	if v84 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	v69 = v56 | int32(9)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 1))) = uint8(v69)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 192, 4)))
	if v71&int32(65536) != 0 {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v78 = int32(0)
	if int32(base.Ui32(v71)>>(uint(int32(4))%32))&base.B2i32(v71&int32(224) != v78) == v78 {
		goto L26
	} else {
		goto L33
	}
L33:
	;
	goto L30
L34:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = v87
	goto L36
L35:
	;
	goto L36
L36:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 1))))
	v91 = v89 & int32(247)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 1))) = uint8(v91)
	goto L26
L37:
	;
	goto L11
L38:
	;
	v109 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v110 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v179 = int32(1)
	goto L2
L40:
	;
	goto L41
L41:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 4)))
	if v114 == int32(-1) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v119 = F__ZL22fil_node_open_file_lowP10fil_node_tPKhb(m, v110, v106, base.B2i32(v106 != int32(0)))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L15
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v123 = int32(1)
	v125 = F__ZN10fil_node_t10read_page0EPKhb(m, v110, v106, v123)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L15
	} else {
		goto L47
	}
L45:
	;
	if v119 == int32(0) {
		v179 = v3
		goto L2
	} else {
		goto L46
	}
L46:
	;
	goto L44
L47:
	;
	if v125 == int32(0) {
		goto L3
	} else {
		goto L48
	}
L48:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 32, 4)))
	if v129 == int32(0) {
		v179 = v123
		goto L2
	} else {
		goto L49
	}
L49:
	;
	v134 = v129
	goto L50
L50:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 8, 4)))
	if v137 == int32(-1) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	goto L5
L52:
	;
	v140 = int32(0)
	v143 = F__ZL22fil_node_open_file_lowP10fil_node_tPKhb(m, v134, v140, v140)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L15
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v148 + v149
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 32, 4)))
	if v152 != 0 {
		v134 = v152
		goto L50
	} else {
		goto L57
	}
L55:
	;
	if v143 == int32(0) {
		v162 = v140
		goto L4
	} else {
		goto L56
	}
L56:
	;
	goto L54
L57:
	;
	goto L51
L58:
	;
	v179 = v162
	goto L2
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 4))) = int32(-1)
	v179 = int32(0)
	goto L2
}
func F__ZN11fil_space_t6createEjjbP17fil_space_crypt_t16fil_encryption_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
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
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v55 int32
	_ = v55
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int64
	_ = v71
	var v73 int32
	_ = v73
	var v76, v76__h uint64
	_, _ = v76, v76__h
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int64
	_ = v125
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v137 int64
	_ = v137
	var v141 int64
	_ = v141
	var v145 int64
	_ = v145
	var v149 int64
	_ = v149
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v206 int32
	_ = v206
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	v3 = l2
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	goto L2
L1:
	;
	m.G0 = v13 + int32(16)
	return v69
L2:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739436, 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739432, 0, 4)))
	v19 = base.I32_rem_u_s(l0, v18)
	v22 = v16 + v19<<(uint(int32(2))%32)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	if v23 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	if v227 == int32(0) {
		goto L1
	} else {
		goto L49
	}
L4:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L47
	} else {
		goto L48
	}
L5:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
	if l0 != v24 {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v66 = v22
	goto L7
L7:
	;
	v69 = F___wrap_malloc(m, int32(200))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L4
	} else {
		goto L17
	}
L8:
	;
	v66 = v33 + int32(36)
	goto L7
L9:
	;
	v33 = v23
	goto L12
L10:
	;
	goto L11
L11:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8530048), int32(8704066), int32(978))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L4
	} else {
		goto L16
	}
L12:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 36, 4)))
	if v36 == int32(0) {
		goto L8
	} else {
		goto L14
	}
L13:
	;
	goto L11
L14:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 4)))
	if v39 != l0 {
		v33 = v36
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L17:
	;
	v71 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 64, 8))) = v71
	v73 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 36, 4))) = v73
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 32, 4))) = l0
	v76, v76__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v69, int32(72), v76, v76__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 168, 8))) = v71
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 138, 1))) = uint8(v3)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 136, 2))) = uint16(v73)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 132, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 128, 4))) = v73
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 88, 8))) = int64(2305843009213693952)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 139, 8))) = v71
	base.Simd_p_v128_store(m, v69, int32(147), v76, v76__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 163, 1))) = uint8(v73)
	base.Simd_p_v128_store(m, v69, int32(176), v76, v76__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 192, 4))) = l1
	base.Simd_p_v128_store(m, v69, int32(40), v76, v76__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 56, 8))) = int64(120259084288)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 164, 4))) = v69 + int32(168)
	base.Simd_p_v128_store(m, v69, int32(112), v76, v76__h)
	base.Simd_p_v128_store(m, v69, int32(96), v76, v76__h)
	goto L18
L18:
	;
	v120 = m.G0
	v122 = v120 - int32(32)
	v124 = v122 + int32(8)
	v125 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 8))) = v125
	v128 = v122 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 8))) = v125
	v132 = v122 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 8))) = v125
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 8))) = v125
	v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(96))), 0, 8))) = v137
	v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(104))), 0, 8))) = v141
	v145 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(112))), 0, 8))) = v145
	v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(120))), 0, 8))) = v149
	goto L21
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = v69
	if l5 != 0 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	goto L19
L22:
	;
	switch l0 + int32(2) {
	case 0:
		goto L31
	default:
		goto L30
	case 2:
		goto L32
	}
L23:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739392, 0, 4)))
	if v157 != 0 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L25
L25:
	;
	v172 = int32(18739484)
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739484, 0, 4)))
	v175 = v69 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4))) = v175
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 20, 4))) = v173
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739484, 0, 4))) = v175
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 16, 4))) = int32(18739480)
	goto L22
L26:
	;
	v161 = v157 + int32(16)
	goto L28
L27:
	;
	v161 = int32(18739480)
	goto L28
L28:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 4, 4)))
	v165 = v69 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4))) = v165
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 4, 4))) = v165
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739392, 0, 4))) = v69
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 16, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 20, 4))) = v163
	goto L22
L29:
	;
	if base.Ui32(int32(2)) <= base.Ui32(l4-int32(1)) {
		goto L39
	} else {
		goto L40
	}
L30:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739472, 0, 4)))
	if base.Ui32(l0) <= base.Ui32(v192) {
		goto L29
	} else {
		goto L33
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739428, 0, 4))) = v69
	goto L1
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739424, 0, 4))) = v69
	goto L29
L33:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742784, 0, 4)))
	if v195 == int32(2) {
		goto L29
	} else {
		goto L34
	}
L34:
	;
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18739504, 0, 1))))
	if v199 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v192
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = l0
	F__Z17sql_print_warningPKcz(m, int32(8430023), v13)
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L4
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739472, 0, 4))) = l0
	goto L29
L38:
	;
	goto L37
L39:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586848, 0, 4)))
	if v215 == int32(0) {
		goto L1
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 138, 1))))
	if v218 != 0 {
		goto L1
	} else {
		goto L43
	}
L42:
	;
	goto L41
L43:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586860, 0, 4)))
	if v220 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v223 = base.AtomicLoad32_8u(m, int32(27586864), int32(0))
	v227 = v223 ^ int32(1)
	goto L46
L45:
	;
	v227 = int32(1)
	goto L46
L46:
	;
	goto L3
L47:
	;
	return int32(0)
L48:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L49:
	;
	v248 = int32(18739500)
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739500, 0, 4)))
	v251 = v69 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4))) = v251
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 12, 4))) = v249
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739500, 0, 4))) = v251
	v256 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 137, 1))) = uint8(v256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 4))) = int32(18739496)
	goto L1
}

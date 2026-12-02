package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL17alloc_oob_contextj(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	var v41 int32
	_ = v41
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v9 = F___wrap_malloc(m, int32(392))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		if v9 != 0 {
			v14 = F_lf_pinbox_get_pins(m, int32(27587452))
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v14
				if v14 == int32(0) {
					v19 = int32(0)
					F_my_error(m, int32(1041), v19, v19)
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						return int32(0)
					} else {
						if v9 == int32(0) {
						} else {
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v28 == int32(0) {
							} else {
								v32 = F_malloc_usable_size(m, v9)
								mBase = m.M
								v35 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v32))
							}
						}
						F_dlfree(m, v9)
						mBase = m.M
						v52 = v19
						m.G0 = v6 + int32(16)
						return v52
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4))) = int32(10)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = int64(-1)
					v41 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 64, 2))) = uint16(v41)
					v43, v43__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v9, int32(44), v43, v43__h)
					v52 = v9
					m.G0 = v6 + int32(16)
					return v52
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(392)
			F_my_error(m, int32(1037), int32(0), v6)
			mBase = m.M
			v51 = m.ExcPending
			if v51 != 0 {
				return int32(0)
			} else {
				v52 = int32(0)
				m.G0 = v6 + int32(16)
				return v52
			}
		}
	}
}
func F__ZL17alter_table_flagsy(m *base.Module, l0 int64) int64 {
	return int64(12288)
}
func F__ZL17dict_foreign_findP12dict_table_tP14dict_foreign_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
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
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	if v8 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v197
L2:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	if v102 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L3:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v13 = l0 + int32(184)
	v16 = v8
	v17 = v13
	goto L4
L4:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	if v26 == int32(0) {
		v49 = v25
		v50 = v26
		goto L7
	} else {
		goto L8
	}
L5:
	;
	if v54 == v13 {
		goto L2
	} else {
		goto L18
	}
L6:
	;
	if v51 < int32(0) {
		goto L14
	} else {
		goto L15
	}
L7:
	;
	v51 = v50 - v49
	goto L6
L8:
	;
	if v25 != v26 {
		v49 = v25
		v50 = v26
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v30 = int32(1)
	v34 = v22 + v30
	v35 = v11 + v30
	goto L10
L10:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
	if v39 == int32(0) {
		v49 = v38
		v50 = v39
		goto L7
	} else {
		goto L12
	}
L11:
	;
	v49 = v38
	v50 = v39
	goto L7
L12:
	;
	v42 = int32(1)
	if v38 == v39 {
		v34 = v34 + v42
		v35 = v35 + v42
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	v54 = v17
	goto L16
L15:
	;
	v54 = v16
	goto L16
L16:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(base.Ui32(v51)>>(uint(int32(29))%32))&int32(4))), 0, 4)))
	if v60 != 0 {
		v16 = v60
		v17 = v54
		goto L4
	} else {
		goto L17
	}
L17:
	;
	goto L5
L18:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
	if v67 == int32(0) {
		v90 = v66
		v91 = v67
		goto L20
	} else {
		goto L21
	}
L19:
	;
	if int32(0) <= v91-v90 {
		v197 = v62
		goto L1
	} else {
		goto L27
	}
L20:
	;
	goto L19
L21:
	;
	if v66 != v67 {
		v90 = v66
		v91 = v67
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v71 = int32(1)
	v75 = v11 + v71
	v76 = v63 + v71
	goto L23
L23:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	if v80 == int32(0) {
		v90 = v79
		v91 = v80
		goto L20
	} else {
		goto L25
	}
L24:
	;
	v90 = v79
	v91 = v80
	goto L20
L25:
	;
	v83 = int32(1)
	if v79 == v80 {
		v75 = v75 + v83
		v76 = v76 + v83
		goto L23
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	goto L2
L28:
	;
	return int32(0)
L29:
	;
	goto L30
L30:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v109 = l0 + int32(196)
	v112 = v102
	v113 = v109
	goto L31
L31:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 16, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 1))))
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))))
	if v122 == int32(0) {
		v145 = v121
		v146 = v122
		goto L34
	} else {
		goto L35
	}
L32:
	;
	if v109 == v150 {
		goto L45
	} else {
		goto L46
	}
L33:
	;
	if v147 < int32(0) {
		goto L41
	} else {
		goto L42
	}
L34:
	;
	v147 = v146 - v145
	goto L33
L35:
	;
	if v121 != v122 {
		v145 = v121
		v146 = v122
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v126 = int32(1)
	v130 = v118 + v126
	v131 = v107 + v126
	goto L37
L37:
	;
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 1))))
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))))
	if v135 == int32(0) {
		v145 = v134
		v146 = v135
		goto L34
	} else {
		goto L39
	}
L38:
	;
	v145 = v134
	v146 = v135
	goto L34
L39:
	;
	v138 = int32(1)
	if v134 == v135 {
		v130 = v130 + v138
		v131 = v131 + v138
		goto L37
	} else {
		goto L40
	}
L40:
	;
	goto L38
L41:
	;
	v150 = v113
	goto L43
L42:
	;
	v150 = v112
	goto L43
L43:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(base.Ui32(v147)>>(uint(int32(29))%32))&int32(4))), 0, 4)))
	if v156 != 0 {
		v112 = v156
		v113 = v150
		goto L31
	} else {
		goto L44
	}
L44:
	;
	goto L32
L45:
	;
	return int32(0)
L46:
	;
	goto L47
L47:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 16, 4)))
	v161 = int32(0)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 4, 4)))
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))))
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 1))))
	if v166 == v161 {
		v189 = v165
		v190 = v166
		goto L49
	} else {
		goto L50
	}
L48:
	;
	if int32(0) <= v190-v189 {
		goto L56
	} else {
		goto L57
	}
L49:
	;
	goto L48
L50:
	;
	if v165 != v166 {
		v189 = v165
		v190 = v166
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v170 = int32(1)
	v174 = v107 + v170
	v175 = v162 + v170
	goto L52
L52:
	;
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))))
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 1))))
	if v179 == int32(0) {
		v189 = v178
		v190 = v179
		goto L49
	} else {
		goto L54
	}
L53:
	;
	v189 = v178
	v190 = v179
	goto L49
L54:
	;
	v182 = int32(1)
	if v178 == v179 {
		v174 = v174 + v182
		v175 = v175 + v182
		goto L52
	} else {
		goto L55
	}
L55:
	;
	goto L53
L56:
	;
	v194 = v160
	goto L58
L57:
	;
	v194 = v161
	goto L58
L58:
	;
	v197 = v194
	goto L1
}
func F__ZL17dropdb_handlertonP3THDP13st_plugin_intPv(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(36))), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 112, 4)))
	if v7 != 0 {
		m.T0[v7].(func(*base.Module, int32, int32))(m, v6, l2)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	} else {
		return int32(0)
	}
}
func F__ZL17emb_insert_paramsP18Prepared_statementP6String(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v91 int64
	_ = v91
	var v93 int32
	_ = v93
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v153 int32
	_ = v153
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	if v13 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v11 + int32(16)
	return v153
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 540, 4)))
	v22 = v19
	v24 = v14
	goto L5
L3:
	;
	goto L4
L4:
	;
	v153 = int32(0)
	goto L1
L5:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v30 = v22 + int32(57)
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 10, 1))) = uint8(base.B2i32(v31 != int32(0)))
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(52))), 0, 1))))
	if base.Ui32(v37) <= base.Ui32(int32(255)) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	goto L4
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 104, 4))) = v58
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 456, 4)))
	m.T0[v61].(func(*base.Module, int32, int32, int32))(m, v58, v18, v28)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L16
	} else {
		goto L18
	}
L8:
	;
	if v45 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37<<(uint(int32(2))%32))), 16990664, 4)))
	v45 = v44
	goto L11
L10:
	;
	v45 = int32(18767864)
	goto L11
L11:
	;
	goto L8
L12:
	;
	v58 = int32(18767864)
	goto L7
L13:
	;
	goto L14
L14:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 10, 1))))
	if v49 != int32(1) {
		v58 = v45
		goto L7
	} else {
		goto L15
	}
L15:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
	v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v45)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	return int32(0)
L17:
	;
	v58 = v54
	goto L7
L18:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 108, 4)))
	if v64 != int32(3) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(4))), 0, 4)))
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
	if v70 != 0 {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	goto L21
L21:
	;
	v129 = F__ZN10Item_param17convert_str_valueEP3THD(m, v28, v18)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L16
	} else {
		goto L36
	}
L22:
	;
	F__ZN10Item_param11sync_clonesEv(m, v28)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L16
	} else {
		goto L35
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = int32(18519724)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
	if v78&int32(4096) != 0 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L25
L25:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(8))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v101
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 10, 1))) = uint8(base.B2i32(v103 != int32(0)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	if v107 != 0 {
		goto L30
	} else {
		goto L31
	}
L26:
	;
	v81 = int32(223)
	goto L28
L27:
	;
	v81 = int32(255)
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v81
	v84 = v11 + int32(4)
	v85 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 2))) = uint16(v85)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4))) = v85
	v89 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 74, 1))) = uint8(v89)
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 8))) = v91
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4))) = v93
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 120, 4))) = int32(18767492)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 108, 4))) = v89
	goto L29
L29:
	;
	goto L22
L30:
	;
	v110 = v107
	goto L32
L31:
	;
	v110 = v22 + int32(32)
	goto L32
L32:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 120, 4))) = v112
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 460, 4)))
	m.T0[v117].(func(*base.Module, int32, int32, int32, int32))(m, v112, v28, v11+int32(4), v111)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L16
	} else {
		goto L33
	}
L33:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 108, 4)))
	if v120 != 0 {
		goto L22
	} else {
		goto L34
	}
L34:
	;
	v153 = int32(1)
	goto L1
L35:
	;
	goto L21
L36:
	;
	if v129 != 0 {
		v153 = int32(1)
		goto L1
	} else {
		goto L37
	}
L37:
	;
	v134 = v24 + int32(4)
	if base.Ui32(v134) < base.Ui32(v14+v13<<(uint(int32(2))%32)) {
		v22 = v22 - int32(-64)
		v24 = v134
		goto L5
	} else {
		goto L38
	}
L38:
	;
	goto L6
}
func F__ZL17innodb_locks_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(12585)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18742304)
	return int32(0)
}
func F__ZL17show_status_arrayP3THDPKcP17st_mysql_show_var13enum_var_typeP17system_status_varRK25st_mysql_const_lex_stringP5TABLEbP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v244 int32
	_ = v244
	var v253 int32
	_ = v253
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v285 int64
	_ = v285
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v362 int32
	_ = v362
	var v369 int32
	_ = v369
	var v376 int32
	_ = v376
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v411 int32
	_ = v411
	var v417 int32
	_ = v417
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427, v427__h uint64
	_, _ = v427, v427__h
	var v428 int32
	_ = v428
	var v430, v430__h uint64
	_, _ = v430, v430__h
	var v431, v431__h uint64
	_, _ = v431, v431__h
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v437, v437__h uint64
	_, _ = v437, v437__h
	var v441, v441__h uint64
	_, _ = v441, v441__h
	var v442, v442__h uint64
	_, _ = v442, v442__h
	var v446 int32
	_ = v446
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v463 int32
	_ = v463
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v477 int32
	_ = v477
	var v489 int32
	_ = v489
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v531 int32
	_ = v531
	var v543 int64
	_ = v543
	var v544 int64
	_ = v544
	var v547 int64
	_ = v547
	var v548 int64
	_ = v548
	var v551 int64
	_ = v551
	var v552 int64
	_ = v552
	var v555 int64
	_ = v555
	var v556 int64
	_ = v556
	var v559 int64
	_ = v559
	var v560 int64
	_ = v560
	var v563 int64
	_ = v563
	var v564 int64
	_ = v564
	var v567 int64
	_ = v567
	var v568 int64
	_ = v568
	var v571 int64
	_ = v571
	var v572 int64
	_ = v572
	var v575 int64
	_ = v575
	var v576 int64
	_ = v576
	var v579 int64
	_ = v579
	var v580 int64
	_ = v580
	var v583 int64
	_ = v583
	var v584 int64
	_ = v584
	var v587 int64
	_ = v587
	var v588 int64
	_ = v588
	var v591 int64
	_ = v591
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v601 int64
	_ = v601
	var v605 int64
	_ = v605
	var v607 int64
	_ = v607
	var v610 int64
	_ = v610
	var v611 int64
	_ = v611
	var v615 int64
	_ = v615
	var v616 int64
	_ = v616
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v624 int32
	_ = v624
	var v645 int32
	_ = v645
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v661 int32
	_ = v661
	var v664 int32
	_ = v664
	var v668 int32
	_ = v668
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v717 int32
	_ = v717
	var v718 float64
	_ = v718
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v735 int32
	_ = v735
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v751 int32
	_ = v751
	var v754 int32
	_ = v754
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v763 int32
	_ = v763
	var v765 int32
	_ = v765
	var v770 int32
	_ = v770
	var v777 int32
	_ = v777
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v793 int32
	_ = v793
	var v794 int64
	_ = v794
	var v800 int32
	_ = v800
	var v802 int32
	_ = v802
	var v815 int32
	_ = v815
	var v821 int32
	_ = v821
	var v824 int32
	_ = v824
	var v827 int64
	_ = v827
	var v830 int32
	_ = v830
	var v835 int32
	_ = v835
	var v837 int64
	_ = v837
	var v842 int32
	_ = v842
	var v848 int64
	_ = v848
	var v851 int32
	_ = v851
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v864 int32
	_ = v864
	var v866 int32
	_ = v866
	var v872 int32
	_ = v872
	var v879 int32
	_ = v879
	var v887 int32
	_ = v887
	var v888 int32
	_ = v888
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v900 int32
	_ = v900
	var v905 int64
	_ = v905
	var v911 int32
	_ = v911
	var v913 int32
	_ = v913
	var v926 int32
	_ = v926
	var v932 int32
	_ = v932
	var v935 int32
	_ = v935
	var v938 int64
	_ = v938
	var v941 int32
	_ = v941
	var v946 int32
	_ = v946
	var v948 int64
	_ = v948
	var v953 int32
	_ = v953
	var v959 int64
	_ = v959
	var v962 int32
	_ = v962
	var v969 int32
	_ = v969
	var v970 int32
	_ = v970
	var v975 int32
	_ = v975
	var v977 int32
	_ = v977
	var v983 int32
	_ = v983
	var v990 int32
	_ = v990
	var v998 int32
	_ = v998
	var v999 int32
	_ = v999
	var v1003 int32
	_ = v1003
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1011 int32
	_ = v1011
	var v1018 int32
	_ = v1018
	var v1019 int32
	_ = v1019
	var v1025 int32
	_ = v1025
	var v1030 int32
	_ = v1030
	var v1035 int32
	_ = v1035
	var v1037 int32
	_ = v1037
	var v1042 int32
	_ = v1042
	var v1047 int32
	_ = v1047
	var v1049 int32
	_ = v1049
	var v1054 int32
	_ = v1054
	var v1058 int32
	_ = v1058
	var v1059 int32
	_ = v1059
	var v1061 int32
	_ = v1061
	var v1066 int32
	_ = v1066
	var v1074 int32
	_ = v1074
	var v1075 int32
	_ = v1075
	var v1079 int32
	_ = v1079
	var v1082 int32
	_ = v1082
	var v1086 int32
	_ = v1086
	var v1087 int32
	_ = v1087
	var v1088 int32
	_ = v1088
	var v1091 int32
	_ = v1091
	var v1092 int32
	_ = v1092
	var v1095 int32
	_ = v1095
	var v1096 int32
	_ = v1096
	var v1099 int32
	_ = v1099
	var v1103 int32
	_ = v1103
	var v1104 int32
	_ = v1104
	var v1105 int32
	_ = v1105
	var v1116 int32
	_ = v1116
	var v1117 int32
	_ = v1117
	var v1118 int32
	_ = v1118
	var v1119 int32
	_ = v1119
	var v1120 int32
	_ = v1120
	var v1127 int32
	_ = v1127
	var v1132 int32
	_ = v1132
	var v1135 int32
	_ = v1135
	var v1136 int32
	_ = v1136
	var v1142 int32
	_ = v1142
	var v1147 int32
	_ = v1147
	var v1152 int32
	_ = v1152
	var v1154 int32
	_ = v1154
	var v1159 int32
	_ = v1159
	var v1164 int32
	_ = v1164
	var v1166 int32
	_ = v1166
	var v1171 int32
	_ = v1171
	var v1175 int32
	_ = v1175
	var v1176 int32
	_ = v1176
	var v1178 int32
	_ = v1178
	var v1183 int32
	_ = v1183
	var v1191 int32
	_ = v1191
	var v1192 int32
	_ = v1192
	var v1196 int32
	_ = v1196
	var v1199 int32
	_ = v1199
	var v1203 int32
	_ = v1203
	var v1204 int32
	_ = v1204
	var v1205 int32
	_ = v1205
	var v1208 int32
	_ = v1208
	var v1209 int32
	_ = v1209
	var v1212 int32
	_ = v1212
	var v1213 int32
	_ = v1213
	var v1216 int32
	_ = v1216
	var v1220 int32
	_ = v1220
	var v1221 int32
	_ = v1221
	var v1222 int32
	_ = v1222
	var v1233 int32
	_ = v1233
	var v1234 int32
	_ = v1234
	var v1235 int32
	_ = v1235
	var v1236 int32
	_ = v1236
	var v1237 int32
	_ = v1237
	var v1244 int32
	_ = v1244
	var v1249 int32
	_ = v1249
	var v1251 int32
	_ = v1251
	var v1252 int32
	_ = v1252
	var v1256 int32
	_ = v1256
	var v1258 int32
	_ = v1258
	var v1262 int32
	_ = v1262
	var v1268 int32
	_ = v1268
	var v1269 int32
	_ = v1269
	var v1270 int32
	_ = v1270
	var v1272 int32
	_ = v1272
	var v1273 int32
	_ = v1273
	var v1278 int32
	_ = v1278
	var v1281 int32
	_ = v1281
	var v1286 int32
	_ = v1286
	var v1287 int32
	_ = v1287
	var v1290 int32
	_ = v1290
	var v1292 int32
	_ = v1292
	var v1297 int32
	_ = v1297
	var v1304 int32
	_ = v1304
	var v1310 int32
	_ = v1310
	var v1311 int32
	_ = v1311
	var v1313 int32
	_ = v1313
	var v1314 int32
	_ = v1314
	var v1315 int32
	_ = v1315
	var v1319 int32
	_ = v1319
	var v1323 int32
	_ = v1323
	var v1325 int32
	_ = v1325
	var v1329 int32
	_ = v1329
	var v1335 int32
	_ = v1335
	var v1336 int32
	_ = v1336
	var v1337 int32
	_ = v1337
	var v1339 int32
	_ = v1339
	var v1340 int32
	_ = v1340
	var v1345 int32
	_ = v1345
	var v1348 int32
	_ = v1348
	var v1353 int32
	_ = v1353
	var v1354 int32
	_ = v1354
	var v1357 int32
	_ = v1357
	var v1359 int32
	_ = v1359
	var v1364 int32
	_ = v1364
	var v1371 int32
	_ = v1371
	var v1377 int32
	_ = v1377
	var v1378 int32
	_ = v1378
	var v1380 int32
	_ = v1380
	var v1381 int32
	_ = v1381
	var v1382 int32
	_ = v1382
	var v1386 int32
	_ = v1386
	var v1390 int32
	_ = v1390
	var v1392 int32
	_ = v1392
	var v1396 int32
	_ = v1396
	var v1402 int32
	_ = v1402
	var v1403 int32
	_ = v1403
	var v1404 int32
	_ = v1404
	var v1406 int32
	_ = v1406
	var v1407 int32
	_ = v1407
	var v1412 int32
	_ = v1412
	var v1415 int32
	_ = v1415
	var v1420 int32
	_ = v1420
	var v1421 int32
	_ = v1421
	var v1424 int32
	_ = v1424
	var v1426 int32
	_ = v1426
	var v1431 int32
	_ = v1431
	var v1438 int32
	_ = v1438
	var v1444 int32
	_ = v1444
	var v1445 int32
	_ = v1445
	var v1447 int32
	_ = v1447
	var v1448 int32
	_ = v1448
	var v1449 int32
	_ = v1449
	var v1453 int64
	_ = v1453
	var v1459 int32
	_ = v1459
	var v1461 int32
	_ = v1461
	var v1466 int32
	_ = v1466
	var v1474 int32
	_ = v1474
	var v1478 int64
	_ = v1478
	var v1479 int32
	_ = v1479
	var v1480 int32
	_ = v1480
	var v1483 int32
	_ = v1483
	var v1486 int64
	_ = v1486
	var v1489 int32
	_ = v1489
	var v1494 int32
	_ = v1494
	var v1496 int64
	_ = v1496
	var v1501 int32
	_ = v1501
	var v1507 int64
	_ = v1507
	var v1510 int32
	_ = v1510
	var v1517 int32
	_ = v1517
	var v1518 int32
	_ = v1518
	var v1523 int32
	_ = v1523
	var v1525 int32
	_ = v1525
	var v1531 int32
	_ = v1531
	var v1538 int32
	_ = v1538
	var v1546 int32
	_ = v1546
	var v1547 int32
	_ = v1547
	var v1551 int32
	_ = v1551
	var v1552 int32
	_ = v1552
	var v1553 int32
	_ = v1553
	var v1559 int32
	_ = v1559
	var v1565 int64
	_ = v1565
	var v1570 int32
	_ = v1570
	var v1571 int32
	_ = v1571
	var v1573 int32
	_ = v1573
	var v1578 int32
	_ = v1578
	var v1579 int32
	_ = v1579
	var v1582 int32
	_ = v1582
	var v1583 int32
	_ = v1583
	var v1585 int32
	_ = v1585
	var v1587 int32
	_ = v1587
	var v1588 int32
	_ = v1588
	var v1590 int32
	_ = v1590
	var v1593 int32
	_ = v1593
	var v1595 int32
	_ = v1595
	var v1597 int32
	_ = v1597
	var v1598 int32
	_ = v1598
	var v1602 int32
	_ = v1602
	var v1604 int32
	_ = v1604
	var v1608 int32
	_ = v1608
	var v1614 int32
	_ = v1614
	var v1615 int32
	_ = v1615
	var v1616 int32
	_ = v1616
	var v1618 int32
	_ = v1618
	var v1619 int32
	_ = v1619
	var v1624 int32
	_ = v1624
	var v1627 int32
	_ = v1627
	var v1632 int32
	_ = v1632
	var v1633 int32
	_ = v1633
	var v1636 int32
	_ = v1636
	var v1638 int32
	_ = v1638
	var v1643 int32
	_ = v1643
	var v1650 int32
	_ = v1650
	var v1656 int32
	_ = v1656
	var v1657 int32
	_ = v1657
	var v1659 int32
	_ = v1659
	var v1660 int32
	_ = v1660
	var v1661 int32
	_ = v1661
	var v1665 int32
	_ = v1665
	var v1667 int32
	_ = v1667
	var v1670 int32
	_ = v1670
	var v1671 int32
	_ = v1671
	var v1672 int32
	_ = v1672
	var v1675 int32
	_ = v1675
	var v1676 int32
	_ = v1676
	var v1677 int32
	_ = v1677
	var v1678 int32
	_ = v1678
	var v1679 int32
	_ = v1679
	var v1680 int32
	_ = v1680
	var v1681 int32
	_ = v1681
	var v1682 int32
	_ = v1682
	var v1683 int32
	_ = v1683
	var v1686 int32
	_ = v1686
	var v1687 int32
	_ = v1687
	var v1688 int32
	_ = v1688
	var v1689 int32
	_ = v1689
	var v1690 int32
	_ = v1690
	var v1693 int32
	_ = v1693
	var v1698 int32
	_ = v1698
	var v1699 int32
	_ = v1699
	var v1700 int32
	_ = v1700
	var v1702 int32
	_ = v1702
	var v1703 int32
	_ = v1703
	var v1704 int32
	_ = v1704
	var v1728 int32
	_ = v1728
	var v1743 int32
	_ = v1743
	v10 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(1120)
	m.G0 = v21
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 1))) = uint8(v10)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4))) = v10
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v28
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	if v30 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 104, 4)))
	if l7 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v70 = v10
	goto L3
L3:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v71 == int32(0) {
		v1743 = v10
		goto L12
	} else {
		goto L13
	}
L4:
	;
	v38 = int32(32)
	goto L6
L5:
	;
	v38 = int32(36)
	goto L6
L6:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+v38)), 0, 4)))
	v41 = m.T0[v40].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v28, v31, v30, v21+int32(24), int32(64))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4))) = v41
	v49 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+(v21+int32(24)))), 0, 1))) = uint8(v49)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4)))
	v53 = base.B2i32(v51 != int32(64))
	if v51 != int32(64) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	base.MemoryCopy(m, v21+int32(24)+v51, int32(8714276), v53)
	goto L11
L10:
	;
	goto L11
L11:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4)))
	v60 = v59 + v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4))) = v60
	v65 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(24)+v60)), 0, 1))) = uint8(v65)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4)))
	v70 = v67
	goto L3
L12:
	;
	m.G0 = v21 + int32(1120)
	return v1743
L13:
	;
	v79 = l2
	v82 = v71
	goto L14
L14:
	;
	v95 = F_strlen(m, v82)
	mBase = m.M
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4)))
	if base.Ui32(v70) < base.Ui32(v96) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v1743 = int32(0)
	goto L12
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4))) = v70
	v99 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(24)+v70)), 0, 1))) = uint8(v99)
	goto L18
L17:
	;
	goto L18
L18:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4)))
	v103 = int32(64) - v102
	v106 = v21 + int32(24) + v102
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 104, 4)))
	if l7 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 424, 4)))
	if v146 != 0 {
		goto L27
	} else {
		goto L28
	}
L20:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 32, 4)))
	v111 = m.T0[v110].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v108, v82, v95, v106, v103)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L7
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 36, 4)))
	v122 = m.T0[v121].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v108, v82, v95, v106, v103)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L7
	} else {
		goto L24
	}
L23:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4)))
	v114 = v111 + v113
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4))) = v114
	v119 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(24)+v114)), 0, 1))) = uint8(v119)
	goto L19
L24:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4)))
	v125 = v122 + v124
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4))) = v125
	v130 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(24)+v125)), 0, 1))) = uint8(v130)
	if l4 == v130 {
		goto L19
	} else {
		goto L25
	}
L25:
	;
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 1))))
	if base.Ui32(int32(25)) < base.Ui32((v134-int32(97))&int32(255)) {
		goto L19
	} else {
		goto L26
	}
L26:
	;
	v142 = v134 - int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 1))) = uint8(v142)
	goto L19
L27:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 36, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 288, 4)))
	base.MemoryCopy(m, v147, v148, v146)
	goto L29
L28:
	;
	goto L29
L29:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 116, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 48, 4)))
	v159 = m.T0[v158].(func(*base.Module, int32, int32, int32, int32) int32)(m, v151, v21+int32(24), v154, v156)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L7
	} else {
		goto L30
	}
L30:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
	v163 = v161 - int32(7)
	if l1 == int32(0) {
		v177 = v161
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v1728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 12, 4)))
	if v1728 != 0 {
		v79 = v79 + int32(12)
		v82 = v1728
		goto L14
	} else {
		goto L389
	}
L32:
	;
	switch v177 - int32(7) {
	case 0:
		v223 = v79
		goto L39
	case 1, 6:
		goto L40
	default:
		v244 = v177
		v253 = v79
		goto L37
	}
L33:
	;
	if base.Ui32(v163) < base.Ui32(int32(2)) {
		v177 = v161
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v168 == int32(0) {
		v177 = v161
		goto L32
	} else {
		goto L35
	}
L35:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v175 = F__Z17wild_case_comparePK15charset_info_stPKcS3_(m, v172, v21+int32(24), l1)
	mBase = m.M
	if v175 != 0 {
		goto L31
	} else {
		goto L36
	}
L36:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
	v177 = v176
	goto L32
L37:
	;
	if l1 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L38:
	;
	v244 = v205
	v253 = v21 + int32(12)
	goto L37
L39:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 4, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v230
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v21 + int32(24)
	v235 = F__ZL17show_status_arrayP3THDPKcP17st_mysql_show_var13enum_var_typeP17system_status_varRK25st_mysql_const_lex_stringP5TABLEbP4Item(m, l0, l1, v229, l3, l4, v21, l6, l7, l8)
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L7
	} else {
		goto L46
	}
L40:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
	v186 = v180
	goto L41
L41:
	;
	v203 = m.T0[v186].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v21+int32(12), v21+int32(96), l4, l3)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L7
	} else {
		goto L44
	}
L42:
	;
	v223 = v21 + int32(12)
	goto L39
L43:
	;
	goto L42
L44:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4)))
	switch v205 - int32(7) {
	case 0:
		goto L43
	case 1, 6:
		goto L45
	default:
		goto L38
	}
L45:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4)))
	v186 = v208
	goto L41
L46:
	;
	goto L31
L47:
	;
	if l8 != 0 {
		goto L52
	} else {
		goto L53
	}
L48:
	;
	if base.Ui32(int32(1)) < base.Ui32(v163) {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v261 == int32(0) {
		goto L47
	} else {
		goto L50
	}
L50:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v268 = F__Z17wild_case_comparePK15charset_info_stPKcS3_(m, v265, v21+int32(24), l1)
	mBase = m.M
	if v268 != 0 {
		goto L31
	} else {
		goto L51
	}
L51:
	;
	goto L47
L52:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 172, 4)))
	v271 = m.T0[v270].(func(*base.Module, int32) int32)(m, l8)
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L7
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v276 = base.B2i32(v244 != int32(19))
	if v276 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L55:
	;
	if v271 == int32(0) {
		goto L31
	} else {
		goto L56
	}
L56:
	;
	goto L54
L57:
	;
	v699 = v21 + int32(96)
	v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 4, 4)))
	if v244 != int32(19) {
		goto L135
	} else {
		goto L136
	}
L58:
	;
	v280 = F___pthread_mutex_lock(m, int32(27404240))
	mBase = m.M
	goto L57
L59:
	;
	goto L60
L60:
	;
	if l3 != int32(2) {
		goto L57
	} else {
		goto L61
	}
L61:
	;
	if v244 < int32(24) {
		goto L57
	} else {
		goto L62
	}
L62:
	;
	v285 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1136, 8)))
	if v285 != int64(0) {
		goto L57
	} else {
		goto L63
	}
L63:
	;
	v288 = int32(27404044)
	v289 = F___pthread_mutex_lock(m, v288)
	mBase = m.M
	base.MemoryCopy(m, l4, int32(27402648), int32(1160))
	v294 = F___pthread_mutex_unlock(m, v288)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1136, 8))) = int64(0)
	v297 = int32(27400632)
	v300 = F___pthread_rwlock_tryrdlock(m, v297)
	mBase = m.M
	if v300 != int32(10) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400616, 0, 4)))
	if v369 == int32(27400620) {
		goto L89
	} else {
		goto L90
	}
L65:
	;
	goto L64
L66:
	;
	v305 = int32(-100)
	goto L67
L67:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 0, 4)))
	if v307 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	v320 = F___pthread_rwlock_tryrdlock(m, v297)
	mBase = m.M
	if v320 != int32(10) {
		goto L65
	} else {
		goto L75
	}
L69:
	;
	goto L68
L70:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	if v310 != 0 {
		goto L69
	} else {
		goto L71
	}
L71:
	;
	v311 = base.AtomicFence(m)
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 0, 4)))
	if v312 == int32(0) {
		goto L69
	} else {
		goto L72
	}
L72:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	if v315 != 0 {
		goto L69
	} else {
		goto L73
	}
L73:
	;
	v316 = base.AtomicFence(m)
	v318 = v305 + int32(2)
	if v318 != 0 {
		v305 = v318
		goto L67
	} else {
		goto L74
	}
L74:
	;
	goto L69
L75:
	;
	goto L76
L76:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 0, 4)))
	v327 = int32(2147483647)
	if v326&v327 != v327 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	goto L65
L78:
	;
	v362 = F___pthread_rwlock_tryrdlock(m, v297)
	mBase = m.M
	if v362 == int32(10) {
		goto L76
	} else {
		goto L88
	}
L79:
	;
	goto L80
L80:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	v338 = base.AtomicRmwCmpxchg32(m, v297, int32(4), v334, v334+int32(1))
	if v334 != v338 {
		goto L80
	} else {
		goto L82
	}
L81:
	;
	v340 = int32(-1)
	v342 = base.AtomicRmwCmpxchg32(m, v297, int32(0), v326, v340)
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 8, 4)))
	v345 = F___timedwait(m, v297, v340)
	mBase = m.M
	goto L83
L82:
	;
	goto L81
L83:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	v353 = base.AtomicRmwCmpxchg32(m, v297, int32(4), v349, v349-int32(1))
	if v349 != v353 {
		goto L83
	} else {
		goto L85
	}
L84:
	;
	if v345 == int32(0) {
		goto L78
	} else {
		goto L86
	}
L85:
	;
	goto L84
L86:
	;
	if v345 != int32(27) {
		goto L65
	} else {
		goto L87
	}
L87:
	;
	goto L78
L88:
	;
	goto L77
L89:
	;
	v645 = int32(27400632)
	goto L122
L90:
	;
	if v369 == int32(0) {
		goto L89
	} else {
		goto L91
	}
L91:
	;
	v376 = v369
	goto L92
L92:
	;
	v392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 7544, 1))))
	if v392 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	goto L89
L94:
	;
	v396 = v376 + int32(2784)
	v397 = int32(0)
	v411 = base.B2i32(base.Ui32(v376+int32(3784)) <= base.Ui32(l4)) | base.B2i32(base.Ui32(l4+int32(1000)) <= base.Ui32(v396))
	if v411 != 0 {
		goto L98
	} else {
		goto L99
	}
L95:
	;
	goto L96
L96:
	;
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 7404, 4)))
	if v619 != 0 {
		goto L116
	} else {
		goto L117
	}
L97:
	;
	v615 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 3920, 8)))
	v616 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1136, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1136, 8))) = v615 + v616
	goto L96
L98:
	;
	v417 = v397
	goto L101
L99:
	;
	v454 = v397
	v456 = v396
	goto L100
L100:
	;
	v459 = l4 + v454
	v463 = v397
	goto L104
L101:
	;
	v425 = l4 + v417
	v426 = int32(0)
	v428 = v396 + v417
	v434 = int32(16)
	base.Simd_p_fx589(m, v425, v396, v417, v428)
	v446 = v417 + int32(32)
	if v446 != int32(992) {
		v417 = v446
		goto L101
	} else {
		goto L103
	}
L102:
	;
	v454 = int32(992)
	v456 = v376 + int32(3776)
	goto L100
L103:
	;
	goto L102
L104:
	;
	v470 = v463 + v459
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 0, 4)))
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463+v456)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 0, 4))) = v471 + v473
	v477 = v463 + int32(4)
	if v477 != int32(8) {
		v463 = v477
		goto L104
	} else {
		goto L106
	}
L105:
	;
	if v411 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	goto L105
L107:
	;
	v489 = v477 - int32(1000)
	goto L110
L108:
	;
	goto L109
L109:
	;
	v543 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1000, 8)))
	v544 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 1000, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1000, 8))) = v543 + v544
	v547 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1008, 8)))
	v548 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 1008, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1008, 8))) = v547 + v548
	v551 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1016, 8)))
	v552 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 1016, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1016, 8))) = v551 + v552
	v555 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1024, 8)))
	v556 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 1024, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1024, 8))) = v555 + v556
	v559 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1032, 8)))
	v560 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 1032, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1032, 8))) = v559 + v560
	v563 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1040, 8)))
	v564 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 1040, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1040, 8))) = v563 + v564
	v567 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1072, 8)))
	v568 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 1072, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1072, 8))) = v567 + v568
	v571 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1080, 8)))
	v572 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 1080, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1080, 8))) = v571 + v572
	v575 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1048, 8)))
	v576 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 1048, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1048, 8))) = v575 + v576
	v579 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1056, 8)))
	v580 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 1056, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1056, 8))) = v579 + v580
	v583 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1064, 8)))
	v584 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 1064, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1064, 8))) = v583 + v584
	v587 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1088, 8)))
	v588 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 1088, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1088, 8))) = v587 + v588
	v591 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 1144, 8)))
	if l4 == int32(27402648) {
		goto L113
	} else {
		goto L114
	}
L110:
	;
	v496 = v489 + v459
	v497 = int32(1000)
	v498 = v496 + v497
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 0, 4)))
	v500 = v489 + v456
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500+v497)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 0, 4))) = v499 + v503
	v506 = int32(1004)
	v507 = v496 + v506
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 0, 4)))
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500+v506)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 0, 4))) = v508 + v511
	v514 = int32(1008)
	v515 = v496 + v514
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 0, 4)))
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500+v514)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 0, 4))) = v516 + v519
	v522 = int32(1012)
	v523 = v496 + v522
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 0, 4)))
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500+v522)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 0, 4))) = v524 + v527
	v531 = v489 + int32(16)
	if int32(0)-v454 != v531 {
		v489 = v531
		goto L110
	} else {
		goto L112
	}
L111:
	;
	goto L109
L112:
	;
	goto L111
L113:
	;
	v594 = m.G0
	v596 = v594 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 12, 4))) = int32(27403792)
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 12, 4)))
	v600 = int32(0)
	v601 = base.AtomicRmwAdd64(m, v599, v600, v591)
	v605 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27395872), int32(0), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27403776, 0, 8))) = v605
	goto L97
L114:
	;
	goto L115
L115:
	;
	v607 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1144, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1144, 8))) = v607 + v591
	v610 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1128, 8)))
	v611 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 1128, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1128, 8))) = v610 + v611
	goto L97
L116:
	;
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1104, 4))) = v620 + int32(1)
	goto L118
L117:
	;
	goto L118
L118:
	;
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 8, 4)))
	if v624 == int32(27400620) {
		goto L89
	} else {
		goto L119
	}
L119:
	;
	if v624 != 0 {
		v376 = v624
		goto L92
	} else {
		goto L120
	}
L120:
	;
	goto L93
L121:
	;
	goto L57
L122:
	;
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 0, 4)))
	v657 = int32(1)
	v661 = v656 & int32(2147483647)
	if v661 != v657 {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	if v668 != 0 {
		goto L131
	} else {
		goto L132
	}
L124:
	;
	v664 = v656 - v657
	goto L126
L125:
	;
	v664 = int32(0)
	goto L126
L126:
	;
	if v661 != int32(2147483647) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v668 = v664
	goto L129
L128:
	;
	v668 = int32(0)
	goto L129
L129:
	;
	v670 = base.AtomicRmwCmpxchg32(m, v645, int32(0), v656, v668)
	if v670 != v656 {
		goto L122
	} else {
		goto L130
	}
L130:
	;
	goto L123
L131:
	;
	goto L121
L132:
	;
	v672 = int32(0)
	if base.B2i32(v655 == v672)&base.B2i32(v672 <= v656) != 0 {
		goto L131
	} else {
		goto L133
	}
L133:
	;
	F___wasilibc_futex_wake_wasix(m, v645, v661)
	mBase = m.M
	goto L131
L134:
	;
	switch v712 - int32(1) {
	case 0:
		goto L153
	case 1:
		v1251 = v713
		goto L150
	case 2, 13, 19:
		v724 = v713
		goto L157
	case 3:
		v793 = v713
		goto L155
	case 4:
		goto L144
	case 5:
		goto L143
	default:
		v1665 = v699
		v1667 = v699
		goto L140
	case 8:
		v717 = v713
		goto L159
	case 9:
		goto L149
	case 10:
		goto L148
	case 11, 20:
		goto L147
	case 15:
		goto L145
	case 16:
		goto L152
	case 17:
		goto L154
	case 21:
		goto L142
	case 22:
		goto L141
	case 23:
		goto L158
	case 24:
		goto L160
	case 25:
		goto L156
	case 26:
		goto L151
	case 27:
		goto L146
	}
L135:
	;
	v712 = v244
	v713 = v700
	goto L134
L136:
	;
	goto L137
L137:
	;
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 108, 4)))
	v705 = F__ZNK7sys_var9value_ptrEP3THD13enum_var_typePK25st_mysql_const_lex_string(m, v700, l0, l3, int32(16784344))
	mBase = m.M
	v706 = m.ExcPending
	if v706 != 0 {
		goto L7
	} else {
		goto L138
	}
L138:
	;
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 0, 4)))
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 16, 4)))
	v709 = m.T0[v708].(func(*base.Module, int32, int32) int32)(m, v700, l0)
	mBase = m.M
	v710 = m.ExcPending
	if v710 != 0 {
		goto L7
	} else {
		goto L139
	}
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(8))), 0, 4))) = v709
	v712 = v703
	v713 = v705
	goto L134
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v1665 - v1667
	v1670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 116, 4)))
	v1671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1670)), 4, 4)))
	v1672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1671)), 92, 4)))
	if v1672 != 0 {
		goto L375
	} else {
		goto L376
	}
L141:
	;
	v1597 = int32(0)
	v1598 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v713, int32(0), 4)))))
	v1602 = m.G0
	v1604 = v1602 - int32(80)
	if v1598&int32(10) < v1597 {
		goto L363
	} else {
		goto L364
	}
L142:
	;
	v1590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 4)))
	if v1590 == int32(0) {
		goto L359
	} else {
		goto L360
	}
L143:
	;
	v1585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 4)))
	if v1585 != 0 {
		goto L355
	} else {
		goto L356
	}
L144:
	;
	if v713 != 0 {
		goto L351
	} else {
		goto L352
	}
L145:
	;
	v1573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 4)))
	v1578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573<<(uint(int32(2))%32)+int32(18544848))), 0, 4)))
	v1579 = F_strlen(m, v1578)
	mBase = m.M
	goto L350
L146:
	;
	v1565 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v713)), 0, 8)))
	v1570 = F_my_fcvt(m, base.F64_div(base.F64_convert_i64_u(v1565), float64(1e+06)), int32(6), v699)
	mBase = m.M
	v1571 = m.ExcPending
	if v1571 != 0 {
		goto L7
	} else {
		goto L349
	}
L147:
	;
	v1453 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 8)))
	v1459 = m.G0
	v1461 = v1459 - int32(80)
	if int64(0) <= v1453 {
		goto L331
	} else {
		goto L332
	}
L148:
	;
	v1386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 4)))
	v1390 = m.G0
	v1392 = v1390 - int32(80)
	if v1386&int32(-10) < int32(0) {
		goto L316
	} else {
		goto L317
	}
L149:
	;
	v1319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 4)))
	v1323 = m.G0
	v1325 = v1323 - int32(80)
	if v1319&int32(-10) < int32(0) {
		goto L303
	} else {
		goto L304
	}
L150:
	;
	v1252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1251)), 0, 4)))
	v1256 = m.G0
	v1258 = v1256 - int32(80)
	if v1252&int32(10) < int32(0) {
		goto L290
	} else {
		goto L291
	}
L151:
	;
	v1251 = l4 + v713
	goto L150
L152:
	;
	v1135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 1))))
	if v1135 != 0 {
		goto L253
	} else {
		goto L254
	}
L153:
	;
	v1018 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 1))))
	if v1018 != 0 {
		goto L217
	} else {
		goto L218
	}
L154:
	;
	v905 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 8)))
	v911 = m.G0
	v913 = v911 - int32(80)
	if int64(0) <= v905 {
		goto L199
	} else {
		goto L200
	}
L155:
	;
	v794 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 0, 8)))
	v800 = m.G0
	v802 = v800 - int32(80)
	if int64(0) <= v794 {
		goto L178
	} else {
		goto L179
	}
L156:
	;
	v793 = l4 + v713
	goto L155
L157:
	;
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 0, 4)))
	v729 = m.G0
	v731 = v729 - int32(80)
	if v725&int32(10) < int32(0) {
		goto L163
	} else {
		goto L164
	}
L158:
	;
	v724 = l4 + v713
	goto L157
L159:
	;
	v718 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v717)), 0, 8)))
	v720 = F_my_fcvt(m, v718, int32(6), v699)
	mBase = m.M
	v721 = m.ExcPending
	if v721 != 0 {
		goto L7
	} else {
		goto L161
	}
L160:
	;
	v717 = l4 + v713
	goto L159
L161:
	;
	v1665 = v720 + v699
	v1667 = v699
	goto L140
L162:
	;
	v1665 = v787
	v1667 = v699
	goto L140
L163:
	;
	v735 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 0, 1))) = uint8(v735)
	v741 = int32(0) - v725
	v742 = v21 + int32(97)
	goto L165
L164:
	;
	v741 = v725
	v742 = v699
	goto L165
L165:
	;
	v743 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 64, 1))) = uint8(v743)
	v745 = int32(10)
	v746 = base.I32_div_u_s(v741, v745)
	v751 = v746*int32(246) + v741 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 63, 1))) = uint8(v751)
	v754 = v731 + int32(63)
	if base.Ui32(v745) <= base.Ui32(v741) {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v759 = v746
	v760 = v754
	goto L169
L167:
	;
	v777 = v754
	goto L168
L168:
	;
	v783 = v742 - int32(1)
	v784 = v777
	goto L172
L169:
	;
	v763 = v760 - int32(1)
	v765 = base.I32_div_u_s(v759, int32(10))
	v770 = v765*int32(246) + v759 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v763)), 0, 1))) = uint8(v770)
	if base.Ui32(int32(9)) < base.Ui32(v759) {
		v759 = v765
		v760 = v763
		goto L169
	} else {
		goto L171
	}
L170:
	;
	v777 = v763
	goto L168
L171:
	;
	goto L170
L172:
	;
	v786 = int32(1)
	v787 = v783 + v786
	v788 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v784)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v787)), 0, 1))) = uint8(v788)
	if v788 != 0 {
		v783 = v787
		v784 = v784 + v786
		goto L172
	} else {
		goto L174
	}
L173:
	;
	goto L162
L174:
	;
	goto L173
L175:
	;
	v1665 = v900
	v1667 = v699
	goto L140
L176:
	;
	goto L175
L177:
	;
	v821 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802)), 64, 1))) = uint8(v821)
	v824 = v802 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v794) {
		goto L183
	} else {
		goto L184
	}
L178:
	;
	if v794 != int64(0) {
		goto L177
	} else {
		goto L181
	}
L179:
	;
	goto L178
L181:
	;
	v815 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 0, 2))) = uint16(v815)
	v900 = v21 + int32(97)
	goto L176
L182:
	;
	v887 = v699 - int32(1)
	v888 = v879
	goto L193
L183:
	;
	v827 = v794
	v830 = v824
	goto L186
L184:
	;
	v848 = v794
	v851 = v824
	goto L185
L185:
	;
	v858 = base.I32_wrap_i64(v848)
	v859 = v851
	goto L190
L186:
	;
	v835 = v830 - int32(1)
	v837 = base.I64_div_u_s(v827, int64(10))
	v842 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v827+v837*int64(4294967286)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v835)), 0, 1))) = uint8(v842)
	if base.Ui64(int64(21474836479)) < base.Ui64(v827) {
		v827 = v837
		v830 = v835
		goto L186
	} else {
		goto L188
	}
L187:
	;
	if base.Ui64(v827) < base.Ui64(int64(10)) {
		v879 = v835
		goto L182
	} else {
		goto L189
	}
L188:
	;
	goto L187
L189:
	;
	v848 = v837
	v851 = v835
	goto L185
L190:
	;
	v864 = v859 - int32(1)
	v866 = base.I32_div_u_s(v858, int32(10))
	v872 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v866*int32(246)+v858)&int32(255))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v864)), 0, 1))) = uint8(v872)
	if base.Ui32(int32(9)) < base.Ui32(v858) {
		v858 = v866
		v859 = v864
		goto L190
	} else {
		goto L192
	}
L191:
	;
	v879 = v864
	goto L182
L192:
	;
	goto L191
L193:
	;
	v892 = int32(1)
	v893 = v887 + v892
	v894 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893)), 0, 1))) = uint8(v894)
	if v894 != 0 {
		v887 = v893
		v888 = v888 + v892
		goto L193
	} else {
		goto L195
	}
L194:
	;
	v900 = v893
	goto L176
L195:
	;
	goto L194
L196:
	;
	v1665 = v1011
	v1667 = v699
	goto L140
L197:
	;
	goto L196
L198:
	;
	v932 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 64, 1))) = uint8(v932)
	v935 = v913 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v905) {
		goto L204
	} else {
		goto L205
	}
L199:
	;
	if v905 != int64(0) {
		goto L198
	} else {
		goto L202
	}
L200:
	;
	goto L199
L202:
	;
	v926 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 0, 2))) = uint16(v926)
	v1011 = v21 + int32(97)
	goto L197
L203:
	;
	v998 = v699 - int32(1)
	v999 = v990
	goto L214
L204:
	;
	v938 = v905
	v941 = v935
	goto L207
L205:
	;
	v959 = v905
	v962 = v935
	goto L206
L206:
	;
	v969 = base.I32_wrap_i64(v959)
	v970 = v962
	goto L211
L207:
	;
	v946 = v941 - int32(1)
	v948 = base.I64_div_u_s(v938, int64(10))
	v953 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v938+v948*int64(4294967286)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v946)), 0, 1))) = uint8(v953)
	if base.Ui64(int64(21474836479)) < base.Ui64(v938) {
		v938 = v948
		v941 = v946
		goto L207
	} else {
		goto L209
	}
L208:
	;
	if base.Ui64(v938) < base.Ui64(int64(10)) {
		v990 = v946
		goto L203
	} else {
		goto L210
	}
L209:
	;
	goto L208
L210:
	;
	v959 = v948
	v962 = v946
	goto L206
L211:
	;
	v975 = v970 - int32(1)
	v977 = base.I32_div_u_s(v969, int32(10))
	v983 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v977*int32(246)+v969)&int32(255))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 0, 1))) = uint8(v983)
	if base.Ui32(int32(9)) < base.Ui32(v969) {
		v969 = v977
		v970 = v975
		goto L211
	} else {
		goto L213
	}
L212:
	;
	v990 = v975
	goto L203
L213:
	;
	goto L212
L214:
	;
	v1003 = int32(1)
	v1004 = v998 + v1003
	v1005 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v999)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 0, 1))) = uint8(v1005)
	if v1005 != 0 {
		v998 = v1004
		v999 = v999 + v1003
		goto L214
	} else {
		goto L216
	}
L215:
	;
	v1011 = v1004
	goto L197
L216:
	;
	goto L215
L217:
	;
	v1019 = int32(8754702)
	goto L219
L218:
	;
	v1019 = int32(8769236)
	goto L219
L219:
	;
	if (v699^v1019)&int32(3) != 0 {
		goto L223
	} else {
		goto L224
	}
L220:
	;
	v1665 = v1132
	v1667 = v699
	goto L140
L221:
	;
	v1132 = v1127
	goto L220
L222:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1103)), 0, 1))) = uint8(v1105)
	if v1105&int32(255) == int32(0) {
		goto L247
	} else {
		goto L248
	}
L223:
	;
	v1025 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1019)), 0, 1))))
	v1103 = v699
	v1104 = v1019
	v1105 = v1025
	goto L222
L224:
	;
	goto L225
L225:
	;
	if v1019&int32(3) == int32(0) {
		v1074 = v699
		v1075 = v1019
		goto L226
	} else {
		goto L227
	}
L226:
	;
	v1079 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075)), 0, 4)))
	v1082 = int32(-2139062144)
	if (int32(16843008)-v1079|v1079)&v1082 != v1082 {
		v1103 = v1074
		v1104 = v1075
		v1105 = v1079
		goto L222
	} else {
		goto L243
	}
L227:
	;
	v1030 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1019)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 0, 1))) = uint8(v1030)
	if v1030 == int32(0) {
		goto L228
	} else {
		goto L229
	}
L228:
	;
	v1132 = v699
	goto L220
L229:
	;
	goto L230
L230:
	;
	v1035 = v21 + int32(97)
	v1037 = v1019 + int32(1)
	if v1037&int32(3) == int32(0) {
		goto L231
	} else {
		goto L232
	}
L231:
	;
	v1074 = v1035
	v1075 = v1037
	goto L226
L232:
	;
	goto L233
L233:
	;
	v1042 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1037)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1035)), 0, 1))) = uint8(v1042)
	if v1042 == int32(0) {
		v1127 = v1035
		goto L221
	} else {
		goto L234
	}
L234:
	;
	v1047 = v21 + int32(98)
	v1049 = v1019 + int32(2)
	if v1049&int32(3) == int32(0) {
		goto L235
	} else {
		goto L236
	}
L235:
	;
	v1074 = v1047
	v1075 = v1049
	goto L226
L236:
	;
	goto L237
L237:
	;
	v1054 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1049)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 0, 1))) = uint8(v1054)
	if v1054 == int32(0) {
		v1127 = v1047
		goto L221
	} else {
		goto L238
	}
L238:
	;
	v1058 = int32(3)
	v1059 = v21 + int32(99)
	v1061 = v1019 + v1058
	if v1061&v1058 == int32(0) {
		goto L239
	} else {
		goto L240
	}
L239:
	;
	v1074 = v1059
	v1075 = v1061
	goto L226
L240:
	;
	goto L241
L241:
	;
	v1066 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1059)), 0, 1))) = uint8(v1066)
	if v1066 == int32(0) {
		v1127 = v1059
		goto L221
	} else {
		goto L242
	}
L242:
	;
	v1074 = v21 + int32(100)
	v1075 = v1019 + int32(4)
	goto L226
L243:
	;
	v1086 = v1074
	v1087 = v1075
	v1088 = v1079
	goto L244
L244:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1086)), 0, 4))) = v1088
	v1091 = int32(4)
	v1092 = v1086 + v1091
	v1095 = v1087 + v1091
	v1096 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1095)), 0, 4)))
	v1099 = int32(-2139062144)
	if (int32(16843008)-v1096|v1096)&v1099 == v1099 {
		v1086 = v1092
		v1087 = v1095
		v1088 = v1096
		goto L244
	} else {
		goto L246
	}
L245:
	;
	v1103 = v1092
	v1104 = v1095
	v1105 = v1096
	goto L222
L246:
	;
	goto L245
L247:
	;
	v1132 = v1103
	goto L220
L248:
	;
	goto L249
L249:
	;
	v1116 = v1104 + int32(1)
	v1117 = v1103
	goto L250
L250:
	;
	v1118 = int32(1)
	v1119 = v1117 + v1118
	v1120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1116)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1119)), 0, 1))) = uint8(v1120)
	if v1120 != 0 {
		v1116 = v1116 + v1118
		v1117 = v1119
		goto L250
	} else {
		goto L252
	}
L251:
	;
	v1127 = v1119
	goto L221
L252:
	;
	goto L251
L253:
	;
	v1136 = int32(8754702)
	goto L255
L254:
	;
	v1136 = int32(8769236)
	goto L255
L255:
	;
	if (v699^v1136)&int32(3) != 0 {
		goto L259
	} else {
		goto L260
	}
L256:
	;
	v1665 = v1249
	v1667 = v699
	goto L140
L257:
	;
	v1249 = v1244
	goto L256
L258:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1220)), 0, 1))) = uint8(v1222)
	if v1222&int32(255) == int32(0) {
		goto L283
	} else {
		goto L284
	}
L259:
	;
	v1142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1136)), 0, 1))))
	v1220 = v699
	v1221 = v1136
	v1222 = v1142
	goto L258
L260:
	;
	goto L261
L261:
	;
	if v1136&int32(3) == int32(0) {
		v1191 = v699
		v1192 = v1136
		goto L262
	} else {
		goto L263
	}
L262:
	;
	v1196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1192)), 0, 4)))
	v1199 = int32(-2139062144)
	if (int32(16843008)-v1196|v1196)&v1199 != v1199 {
		v1220 = v1191
		v1221 = v1192
		v1222 = v1196
		goto L258
	} else {
		goto L279
	}
L263:
	;
	v1147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1136)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 0, 1))) = uint8(v1147)
	if v1147 == int32(0) {
		goto L264
	} else {
		goto L265
	}
L264:
	;
	v1249 = v699
	goto L256
L265:
	;
	goto L266
L266:
	;
	v1152 = v21 + int32(97)
	v1154 = v1136 + int32(1)
	if v1154&int32(3) == int32(0) {
		goto L267
	} else {
		goto L268
	}
L267:
	;
	v1191 = v1152
	v1192 = v1154
	goto L262
L268:
	;
	goto L269
L269:
	;
	v1159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1152)), 0, 1))) = uint8(v1159)
	if v1159 == int32(0) {
		v1244 = v1152
		goto L257
	} else {
		goto L270
	}
L270:
	;
	v1164 = v21 + int32(98)
	v1166 = v1136 + int32(2)
	if v1166&int32(3) == int32(0) {
		goto L271
	} else {
		goto L272
	}
L271:
	;
	v1191 = v1164
	v1192 = v1166
	goto L262
L272:
	;
	goto L273
L273:
	;
	v1171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1166)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1164)), 0, 1))) = uint8(v1171)
	if v1171 == int32(0) {
		v1244 = v1164
		goto L257
	} else {
		goto L274
	}
L274:
	;
	v1175 = int32(3)
	v1176 = v21 + int32(99)
	v1178 = v1136 + v1175
	if v1178&v1175 == int32(0) {
		goto L275
	} else {
		goto L276
	}
L275:
	;
	v1191 = v1176
	v1192 = v1178
	goto L262
L276:
	;
	goto L277
L277:
	;
	v1183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1178)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1176)), 0, 1))) = uint8(v1183)
	if v1183 == int32(0) {
		v1244 = v1176
		goto L257
	} else {
		goto L278
	}
L278:
	;
	v1191 = v21 + int32(100)
	v1192 = v1136 + int32(4)
	goto L262
L279:
	;
	v1203 = v1191
	v1204 = v1192
	v1205 = v1196
	goto L280
L280:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1203)), 0, 4))) = v1205
	v1208 = int32(4)
	v1209 = v1203 + v1208
	v1212 = v1204 + v1208
	v1213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 0, 4)))
	v1216 = int32(-2139062144)
	if (int32(16843008)-v1213|v1213)&v1216 == v1216 {
		v1203 = v1209
		v1204 = v1212
		v1205 = v1213
		goto L280
	} else {
		goto L282
	}
L281:
	;
	v1220 = v1209
	v1221 = v1212
	v1222 = v1213
	goto L258
L282:
	;
	goto L281
L283:
	;
	v1249 = v1220
	goto L256
L284:
	;
	goto L285
L285:
	;
	v1233 = v1221 + int32(1)
	v1234 = v1220
	goto L286
L286:
	;
	v1235 = int32(1)
	v1236 = v1234 + v1235
	v1237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1236)), 0, 1))) = uint8(v1237)
	if v1237 != 0 {
		v1233 = v1233 + v1235
		v1234 = v1236
		goto L286
	} else {
		goto L288
	}
L287:
	;
	v1244 = v1236
	goto L257
L288:
	;
	goto L287
L289:
	;
	v1665 = v1314
	v1667 = v699
	goto L140
L290:
	;
	v1262 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 0, 1))) = uint8(v1262)
	v1268 = int32(0) - v1252
	v1269 = v21 + int32(97)
	goto L292
L291:
	;
	v1268 = v1252
	v1269 = v699
	goto L292
L292:
	;
	v1270 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1258)), 64, 1))) = uint8(v1270)
	v1272 = int32(10)
	v1273 = base.I32_div_u_s(v1268, v1272)
	v1278 = v1273*int32(246) + v1268 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1258)), 63, 1))) = uint8(v1278)
	v1281 = v1258 + int32(63)
	if base.Ui32(v1272) <= base.Ui32(v1268) {
		goto L293
	} else {
		goto L294
	}
L293:
	;
	v1286 = v1273
	v1287 = v1281
	goto L296
L294:
	;
	v1304 = v1281
	goto L295
L295:
	;
	v1310 = v1269 - int32(1)
	v1311 = v1304
	goto L299
L296:
	;
	v1290 = v1287 - int32(1)
	v1292 = base.I32_div_u_s(v1286, int32(10))
	v1297 = v1292*int32(246) + v1286 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1290)), 0, 1))) = uint8(v1297)
	if base.Ui32(int32(9)) < base.Ui32(v1286) {
		v1286 = v1292
		v1287 = v1290
		goto L296
	} else {
		goto L298
	}
L297:
	;
	v1304 = v1290
	goto L295
L298:
	;
	goto L297
L299:
	;
	v1313 = int32(1)
	v1314 = v1310 + v1313
	v1315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1311)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1314)), 0, 1))) = uint8(v1315)
	if v1315 != 0 {
		v1310 = v1314
		v1311 = v1311 + v1313
		goto L299
	} else {
		goto L301
	}
L300:
	;
	goto L289
L301:
	;
	goto L300
L302:
	;
	v1665 = v1381
	v1667 = v699
	goto L140
L303:
	;
	v1329 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 0, 1))) = uint8(v1329)
	v1335 = int32(0) - v1319
	v1336 = v21 + int32(97)
	goto L305
L304:
	;
	v1335 = v1319
	v1336 = v699
	goto L305
L305:
	;
	v1337 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1325)), 64, 1))) = uint8(v1337)
	v1339 = int32(10)
	v1340 = base.I32_div_u_s(v1335, v1339)
	v1345 = v1340*int32(246) + v1335 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1325)), 63, 1))) = uint8(v1345)
	v1348 = v1325 + int32(63)
	if base.Ui32(v1339) <= base.Ui32(v1335) {
		goto L306
	} else {
		goto L307
	}
L306:
	;
	v1353 = v1340
	v1354 = v1348
	goto L309
L307:
	;
	v1371 = v1348
	goto L308
L308:
	;
	v1377 = v1336 - int32(1)
	v1378 = v1371
	goto L312
L309:
	;
	v1357 = v1354 - int32(1)
	v1359 = base.I32_div_u_s(v1353, int32(10))
	v1364 = v1359*int32(246) + v1353 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1357)), 0, 1))) = uint8(v1364)
	if base.Ui32(int32(9)) < base.Ui32(v1353) {
		v1353 = v1359
		v1354 = v1357
		goto L309
	} else {
		goto L311
	}
L310:
	;
	v1371 = v1357
	goto L308
L311:
	;
	goto L310
L312:
	;
	v1380 = int32(1)
	v1381 = v1377 + v1380
	v1382 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1378)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1381)), 0, 1))) = uint8(v1382)
	if v1382 != 0 {
		v1377 = v1381
		v1378 = v1378 + v1380
		goto L312
	} else {
		goto L314
	}
L313:
	;
	goto L302
L314:
	;
	goto L313
L315:
	;
	v1665 = v1448
	v1667 = v699
	goto L140
L316:
	;
	v1396 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 0, 1))) = uint8(v1396)
	v1402 = int32(0) - v1386
	v1403 = v21 + int32(97)
	goto L318
L317:
	;
	v1402 = v1386
	v1403 = v699
	goto L318
L318:
	;
	v1404 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1392)), 64, 1))) = uint8(v1404)
	v1406 = int32(10)
	v1407 = base.I32_div_u_s(v1402, v1406)
	v1412 = v1407*int32(246) + v1402 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1392)), 63, 1))) = uint8(v1412)
	v1415 = v1392 + int32(63)
	if base.Ui32(v1406) <= base.Ui32(v1402) {
		goto L319
	} else {
		goto L320
	}
L319:
	;
	v1420 = v1407
	v1421 = v1415
	goto L322
L320:
	;
	v1438 = v1415
	goto L321
L321:
	;
	v1444 = v1403 - int32(1)
	v1445 = v1438
	goto L325
L322:
	;
	v1424 = v1421 - int32(1)
	v1426 = base.I32_div_u_s(v1420, int32(10))
	v1431 = v1426*int32(246) + v1420 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1424)), 0, 1))) = uint8(v1431)
	if base.Ui32(int32(9)) < base.Ui32(v1420) {
		v1420 = v1426
		v1421 = v1424
		goto L322
	} else {
		goto L324
	}
L323:
	;
	v1438 = v1424
	goto L321
L324:
	;
	goto L323
L325:
	;
	v1447 = int32(1)
	v1448 = v1444 + v1447
	v1449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1445)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1448)), 0, 1))) = uint8(v1449)
	if v1449 != 0 {
		v1444 = v1448
		v1445 = v1445 + v1447
		goto L325
	} else {
		goto L327
	}
L326:
	;
	goto L315
L327:
	;
	goto L326
L328:
	;
	v1665 = v1559
	v1667 = v699
	goto L140
L329:
	;
	goto L328
L330:
	;
	v1480 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1461)), 64, 1))) = uint8(v1480)
	v1483 = v1461 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v1478) {
		goto L336
	} else {
		goto L337
	}
L331:
	;
	if v1453 != int64(0) {
		v1478 = v1453
		v1479 = v699
		goto L330
	} else {
		goto L334
	}
L332:
	;
	goto L333
L333:
	;
	v1466 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 0, 1))) = uint8(v1466)
	v1478 = int64(0) - v1453
	v1479 = v21 + int32(97)
	goto L330
L334:
	;
	v1474 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 0, 2))) = uint16(v1474)
	v1559 = v21 + int32(97)
	goto L329
L335:
	;
	v1546 = v1479 - int32(1)
	v1547 = v1538
	goto L346
L336:
	;
	v1486 = v1478
	v1489 = v1483
	goto L339
L337:
	;
	v1507 = v1478
	v1510 = v1483
	goto L338
L338:
	;
	v1517 = base.I32_wrap_i64(v1507)
	v1518 = v1510
	goto L343
L339:
	;
	v1494 = v1489 - int32(1)
	v1496 = base.I64_div_u_s(v1486, int64(10))
	v1501 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1486+v1496*int64(4294967286)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1494)), 0, 1))) = uint8(v1501)
	if base.Ui64(int64(21474836479)) < base.Ui64(v1486) {
		v1486 = v1496
		v1489 = v1494
		goto L339
	} else {
		goto L341
	}
L340:
	;
	if base.Ui64(v1486) < base.Ui64(int64(10)) {
		v1538 = v1494
		goto L335
	} else {
		goto L342
	}
L341:
	;
	goto L340
L342:
	;
	v1507 = v1496
	v1510 = v1494
	goto L338
L343:
	;
	v1523 = v1518 - int32(1)
	v1525 = base.I32_div_u_s(v1517, int32(10))
	v1531 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v1525*int32(246)+v1517)&int32(255))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1523)), 0, 1))) = uint8(v1531)
	if base.Ui32(int32(9)) < base.Ui32(v1517) {
		v1517 = v1525
		v1518 = v1523
		goto L343
	} else {
		goto L345
	}
L344:
	;
	v1538 = v1523
	goto L335
L345:
	;
	goto L344
L346:
	;
	v1551 = int32(1)
	v1552 = v1546 + v1551
	v1553 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1547)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1552)), 0, 1))) = uint8(v1553)
	if v1553 != 0 {
		v1546 = v1552
		v1547 = v1547 + v1551
		goto L346
	} else {
		goto L348
	}
L347:
	;
	v1559 = v1552
	goto L329
L348:
	;
	goto L347
L349:
	;
	v1665 = v1570 + v699
	v1667 = v699
	goto L140
L350:
	;
	v1665 = v1579 + v1578
	v1667 = v1578
	goto L140
L351:
	;
	v1582 = v713
	goto L353
L352:
	;
	v1582 = int32(8951523)
	goto L353
L353:
	;
	v1583 = F_strlen(m, v1582)
	mBase = m.M
	goto L354
L354:
	;
	v1665 = v1583 + v1582
	v1667 = v1582
	goto L140
L355:
	;
	v1587 = v1585
	goto L357
L356:
	;
	v1587 = int32(8951523)
	goto L357
L357:
	;
	v1588 = F_strlen(m, v1587)
	mBase = m.M
	goto L358
L358:
	;
	v1665 = v1588 + v1587
	v1667 = v1587
	goto L140
L359:
	;
	v1593 = int32(8951523)
	v1665 = v1593
	v1667 = v1593
	goto L140
L360:
	;
	goto L361
L361:
	;
	v1595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 4, 4)))
	v1665 = v1590 + v1595
	v1667 = v1590
	goto L140
L362:
	;
	v1665 = v1660
	v1667 = v699
	goto L140
L363:
	;
	v1608 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 0, 1))) = uint8(v1608)
	v1614 = int32(0) - v1598
	v1615 = v21 + int32(97)
	goto L365
L364:
	;
	v1614 = v1598
	v1615 = v699
	goto L365
L365:
	;
	v1616 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1604)), 64, 1))) = uint8(v1616)
	v1618 = int32(10)
	v1619 = base.I32_div_u_s(v1614, v1618)
	v1624 = v1619*int32(246) + v1614 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1604)), 63, 1))) = uint8(v1624)
	v1627 = v1604 + int32(63)
	if base.Ui32(v1618) <= base.Ui32(v1614) {
		goto L366
	} else {
		goto L367
	}
L366:
	;
	v1632 = v1619
	v1633 = v1627
	goto L369
L367:
	;
	v1650 = v1627
	goto L368
L368:
	;
	v1656 = v1615 - int32(1)
	v1657 = v1650
	goto L372
L369:
	;
	v1636 = v1633 - int32(1)
	v1638 = base.I32_div_u_s(v1632, int32(10))
	v1643 = v1638*int32(246) + v1632 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1636)), 0, 1))) = uint8(v1643)
	if base.Ui32(int32(9)) < base.Ui32(v1632) {
		v1632 = v1638
		v1633 = v1636
		goto L369
	} else {
		goto L371
	}
L370:
	;
	v1650 = v1636
	goto L368
L371:
	;
	goto L370
L372:
	;
	v1659 = int32(1)
	v1660 = v1656 + v1659
	v1661 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1657)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1660)), 0, 1))) = uint8(v1661)
	if v1661 != 0 {
		v1656 = v1660
		v1657 = v1657 + v1659
		goto L372
	} else {
		goto L374
	}
L373:
	;
	goto L362
L374:
	;
	goto L373
L375:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10364, 4))) = int32(2)
	v1675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 116, 4)))
	v1676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1675)), 4, 4)))
	v1677 = v1676
	goto L377
L376:
	;
	v1677 = v1671
	goto L377
L377:
	;
	v1678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v1679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	v1680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1677)), 0, 4)))
	v1681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1680)), 48, 4)))
	v1682 = m.T0[v1681].(func(*base.Module, int32, int32, int32, int32) int32)(m, v1677, v1667, v1678, v1679)
	mBase = m.M
	v1683 = m.ExcPending
	if v1683 != 0 {
		goto L7
	} else {
		goto L378
	}
L378:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10364, 4))) = int32(0)
	v1686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 116, 4)))
	v1687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1686)), 4, 4)))
	v1688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1687)), 8, 4)))
	if v1688 != 0 {
		goto L379
	} else {
		goto L380
	}
L379:
	;
	v1689 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1688)), 0, 1))))
	v1690 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1687)), 102, 1))))
	v1693 = v1689 & (v1690 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1688)), 0, 1))) = uint8(v1693)
	goto L381
L380:
	;
	goto L381
L381:
	;
	if v276 == int32(0) {
		goto L382
	} else {
		goto L383
	}
L382:
	;
	v1698 = F___pthread_mutex_unlock(m, int32(27404240))
	mBase = m.M
	goto L384
L383:
	;
	goto L384
L384:
	;
	v1699 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, l6)
	mBase = m.M
	v1700 = m.ExcPending
	if v1700 != 0 {
		goto L7
	} else {
		goto L385
	}
L385:
	;
	if v1699 != 0 {
		goto L386
	} else {
		goto L387
	}
L386:
	;
	v1743 = int32(1)
	goto L12
L387:
	;
	goto L388
L388:
	;
	v1702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v1703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 688, 4)))
	v1704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1703)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1703)), 64, 4))) = v1704 + int32(1)
	goto L31
L389:
	;
	goto L15
}
func F__ZL17write_io_callbackPv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int64
	_ = v77
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int64
	_ = v163
	var v165 int64
	_ = v165
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int64
	_ = v191
	var v192 int64
	_ = v192
	var v194 int64
	_ = v194
	var v196 int64
	_ = v196
	var v199 int64
	_ = v199
	var v201 int64
	_ = v201
	var v203 int64
	_ = v203
	var v205 int64
	_ = v205
	var v226 int64
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int64
	_ = v229
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v239 int64
	_ = v239
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v248 int64
	_ = v248
	var v249 int64
	_ = v249
	var v252 int32
	_ = v252
	var v257 int32
	_ = v257
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v312 int32
	_ = v312
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v353 int64
	_ = v353
	var v355 int64
	_ = v355
	var v357 int64
	_ = v357
	var v361 int64
	_ = v361
	var v365 int32
	_ = v365
	var v366 int64
	_ = v366
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v402 int32
	_ = v402
	var v403 int64
	_ = v403
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v480 int32
	_ = v480
	var v491 int32
	_ = v491
	var v497 int32
	_ = v497
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v518 int32
	_ = v518
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v565 int32
	_ = v565
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v590 int32
	_ = v590
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v601 int32
	_ = v601
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	v13 = m.G0
	v15 = v13 - int32(144)
	m.G0 = v15
	v18 = l0 - int32(-64)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v19 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	base.MemoryFill(m, v15, int32(0), int32(140))
	v23 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v15)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v90 = int32(0)
	goto L3
L3:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v94 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L4:
	;
	return
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 140, 4))) = int32(8927195)
	goto L6
L6:
	;
	v29 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v23, v15+int32(140))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	F__ZN2ib4infoD2Ev(m, v23)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L4
	} else {
		goto L20
	}
L8:
	;
	v76 = int32(m.ExcTag)
	v77 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	F__ZN2ib4infoD2Ev(m, v23)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L4
	} else {
		goto L19
	}
L9:
	;
	v32 = l0 + int32(36)
	v33 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v29, v32)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 140, 4))) = int32(8920980)
	v39 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v33, v15+int32(140))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L8
	} else {
		goto L11
	}
L11:
	;
	v43 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v39, l0+int32(20))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L8
	} else {
		goto L12
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 140, 4))) = int32(8921797)
	v49 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v43, v15+int32(140))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L8
	} else {
		goto L13
	}
L13:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v54 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v49, v51+int32(4))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L8
	} else {
		goto L14
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 140, 4))) = int32(8896120)
	v60 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v54, v15+int32(140))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L8
	} else {
		goto L15
	}
L15:
	;
	v62 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v60, l0)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L8
	} else {
		goto L16
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 140, 4))) = int32(8924895)
	v68 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v62, v15+int32(140))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L8
	} else {
		goto L17
	}
L17:
	;
	v72 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v68, l0+int32(32))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L8
	} else {
		goto L18
	}
L18:
	;
	goto L7
L19:
	;
	{
		m.ExcTag = uint32(v76)
		m.ExcVals[0] = uint64(v77)
		m.ExcPending = 1
	}
	goto L4
L20:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v90 = v85
	goto L3
L21:
	;
	v583 = base.AtomicRmwSub32(m, v93, int32(92), int32(1))
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616684, 0, 4)))
	F__ZNSt3__25mutex4lockEv(m, v585)
	mBase = m.M
	v587 = m.ExcPending
	if v587 != 0 {
		goto L4
	} else {
		goto L193
	}
L22:
	;
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 32, 4)))
	if v507 == int32(-2) {
		goto L21
	} else {
		goto L178
	}
L23:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	if v97 != int32(25) {
		goto L22
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v274 = base.B2i32(v90 != int32(0))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v277 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v275, int32(180), 4)))))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	if v278 != 0 {
		goto L63
	} else {
		goto L64
	}
L26:
	;
	v101 = m.G0
	v103 = v101 - int32(32)
	m.G0 = v103
	goto L28
L27:
	;
	m.G0 = v103 + int32(32)
	goto L21
L28:
	;
	v106 = F___pthread_mutex_lock(m, int32(27586712))
	mBase = m.M
	v107 = int32(27586796)
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586796, 0, 4)))
	v110 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586796, 0, 4))) = v109 + v110
	v113 = int32(27586792)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586792, 0, 4)))
	v117 = v115 - v110
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586792, 0, 4))) = v117
	if v117 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 8, 4)))
	v141 = F__Z18os_file_flush_funci(m, v140)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L4
	} else {
		goto L37
	}
L31:
	;
	v120 = F___pthread_mutex_unlock(m, int32(27586712))
	mBase = m.M
	goto L27
L32:
	;
	goto L33
L33:
	;
	v121 = int32(27586800)
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586800, 0, 4)))
	v125 = int32(27586804)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586836, 0, 4)))
	v129 = base.B2i32(v127 == v125)
	if v127 == v125 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v130 = int32(27586820)
	goto L36
L35:
	;
	v130 = v125
	goto L36
L36:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586800, 0, 4))) = v123 + v131
	v135 = F___pthread_mutex_unlock(m, int32(27586712))
	mBase = m.M
	goto L29
L37:
	;
	if v127 == v125 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v145 = int32(27586820)
	goto L40
L39:
	;
	v145 = int32(27586804)
	goto L40
L40:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
	if v146 == int32(0) {
		goto L27
	} else {
		goto L41
	}
L41:
	;
	v151 = v146
	v152 = int32(0)
	goto L42
L42:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 12, 4)))
	v162 = v161 + v152
	v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 8))) = v163
	v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 16, 8))) = v165
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 24, 4))) = v167
	v169 = base.I32_wrap_i64(v163)
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 12, 4)))
	if v170 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L43:
	;
	goto L27
L44:
	;
	v191 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 16, 8)))
	v192 = int64(56)
	v194 = int64(65280)
	v196 = int64(40)
	v199 = int64(16711680)
	v201 = int64(24)
	v203 = int64(4278190080)
	v205 = int64(8)
	v226 = v191<<(uint(v192)%64) | v191&v194<<(uint(v196)%64) | (v191&v199<<(uint(v201)%64) | v191&v203<<(uint(v205)%64)) | (int64(base.Ui64(v191)>>(uint(v205)%64))&v203 | int64(base.Ui64(v191)>>(uint(v201)%64))&v199 | (int64(base.Ui64(v191)>>(uint(v196)%64))&v194 | int64(base.Ui64(v191)>>(uint(v192)%64))))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 16, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4)))
	v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 184, 8)))
	if base.Ui64(v229) <= base.Ui64(v226) {
		goto L54
	} else {
		goto L55
	}
L45:
	;
	v182 = base.AtomicLoad32_16u(m, v169, int32(178))
	v184 = v182 & int32(7)
	if v184 != 0 {
		goto L51
	} else {
		goto L52
	}
L46:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 172, 4)))
	if v173 != 0 {
		v179 = v173
		goto L45
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 12, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 172, 4)))
	if v177 != 0 {
		v179 = v176
		goto L45
	} else {
		goto L50
	}
L49:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 168, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 24, 4)))
	v188 = v174
	v190 = v175
	goto L44
L50:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 24, 4)))
	v188 = v176
	v190 = v178
	goto L44
L51:
	;
	v187 = int32(512) << (uint(v184) % 32)
	goto L53
L52:
	;
	v187 = int32(0)
	goto L53
L53:
	;
	v188 = v179
	v190 = v187
	goto L44
L54:
	;
	F__Z15log_write_up_toybPK19completion_callback(m, v226, int32(1), int32(0))
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L4
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v257 = v151 - int32(1)
	if v257 != 0 {
		v151 = v257
		v152 = v152 + int32(20)
		goto L42
	} else {
		goto L62
	}
L57:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 16, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
	v239 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4))))
	v241 = base.AtomicLoad32_16u(m, v169, int32(178))
	v243 = v241 & int32(7)
	v248 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4))))
	if v243 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v249 = base.I64_extend_i32_u(v243 + int32(9))
	goto L60
L59:
	;
	v249 = v248
	goto L60
L60:
	;
	F__ZN11fil_space_t2ioERK9IORequestymPvP10buf_page_t(m, v103, v236, v103+int32(8), v239<<(uint(v249)%64), v190, v188, v169)
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L4
	} else {
		goto L61
	}
L61:
	;
	goto L56
L62:
	;
	goto L43
L63:
	;
	v279 = int32(0)
	base.AtomicStore32_8(m, v278, v279, v279)
	goto L65
L64:
	;
	goto L65
L65:
	;
	v282 = m.G0
	v285 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567288), int32(0), 4)))))
	if v285&int32(65536) != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 172, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 168, 4)))
	if v292 != 0 {
		goto L83
	} else {
		goto L84
	}
L67:
	;
	goto L68
L68:
	;
	v361 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v275, int32(16), 8)))))
	if v361 == int64(2) {
		goto L129
	} else {
		goto L130
	}
L69:
	;
	goto L68
L70:
	;
	v352 = v348*int32(96) + int32(27548464)
	v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 24, 8)))
	v355 = v353 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 24, 8))) = v355
	v357 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 32, 8)))
	if v357 <= v353 {
		goto L124
	} else {
		goto L125
	}
L71:
	;
	goto L122
L72:
	;
	goto L119
L73:
	;
	goto L116
L74:
	;
	goto L113
L75:
	;
	goto L110
L76:
	;
	goto L107
L77:
	;
	goto L104
L78:
	;
	goto L101
L79:
	;
	goto L98
L80:
	;
	goto L95
L81:
	;
	goto L88
L82:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v302-int32(17854)) {
		goto L71
	} else {
		goto L86
	}
L83:
	;
	v294 = v292
	goto L85
L84:
	;
	v294 = v293
	goto L85
L85:
	;
	v295 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 24, 2))))
	v296 = int32(8)
	v302 = (v295<<(uint(v296)%32) | int32(base.Ui32(v295)>>(uint(v296)%32))) & int32(65535)
	switch v302 - int32(2) {
	case 0:
		goto L80
	case 1:
		goto L79
	case 2, 3, 11, 12, 13, 14, 15:
		goto L71
	case 4:
		goto L78
	case 5:
		goto L77
	case 6:
		goto L76
	case 7:
		goto L75
	case 8:
		goto L74
	case 9:
		goto L73
	case 10:
		goto L72
	case 16:
		goto L81
	default:
		goto L82
	}
L86:
	;
	goto L81
L88:
	;
	goto L89
L89:
	;
	v312 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 64, 2))))
	if v312 == int32(0) {
		v348 = int32(93)
		goto L70
	} else {
		goto L90
	}
L90:
	;
	goto L92
L92:
	;
	goto L93
L93:
	;
	v348 = int32(94)
	goto L70
L95:
	;
	goto L96
L96:
	;
	v348 = int32(95)
	goto L70
L98:
	;
	goto L99
L99:
	;
	v348 = int32(96)
	goto L70
L101:
	;
	goto L102
L102:
	;
	v348 = int32(97)
	goto L70
L104:
	;
	goto L105
L105:
	;
	v348 = int32(98)
	goto L70
L107:
	;
	goto L108
L108:
	;
	v348 = int32(99)
	goto L70
L110:
	;
	goto L111
L111:
	;
	v348 = int32(100)
	goto L70
L113:
	;
	goto L114
L114:
	;
	v348 = int32(101)
	goto L70
L116:
	;
	goto L117
L117:
	;
	v348 = int32(102)
	goto L70
L119:
	;
	goto L120
L120:
	;
	v348 = int32(103)
	goto L70
L122:
	;
	goto L123
L123:
	;
	v348 = int32(104)
	goto L70
L124:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 32, 8))) = v355
	goto L126
L125:
	;
	goto L126
L126:
	;
	goto L69
L127:
	;
	goto L22
L128:
	;
	if base.Ui32(int32(-536870913)) < base.Ui32(v277) {
		goto L146
	} else {
		goto L147
	}
L129:
	;
	if v90 != int32(0) {
		goto L128
	} else {
		goto L132
	}
L130:
	;
	goto L131
L131:
	;
	if v90 != int32(0) {
		goto L128
	} else {
		goto L145
	}
L132:
	;
	goto L133
L133:
	;
	v365 = F___pthread_mutex_lock(m, int32(18740096))
	mBase = m.M
	v366 = int64(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v275, int32(16), 8))), uint64(v366))
	if base.Ui32(int32(-536870913)) < base.Ui32(v277) {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	m.ExcPending = 0
	m.G0 = v282
	F__ZSt9terminatev(m)
	mBase = m.M
	v402 = m.ExcPending
	if v402 != 0 {
		goto L4
	} else {
		goto L144
	}
L136:
	;
	v373 = int32(-1610612736)
	goto L138
L137:
	;
	v373 = int32(-2147483648)
	goto L138
L138:
	;
	v375 = base.AtomicRmwSub32(m, v275, int32(180), v373)
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 160, 4)))
	v378 = v376 - int32(65536)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 160, 4))) = v378
	if v378 != 0 {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v393 = F__Z17buf_LRU_free_pageP10buf_page_tb(m, v275, int32(1))
	mBase = m.M
	v394 = m.ExcPending
	if v394 != 0 {
		goto L135
	} else {
		goto L143
	}
L140:
	;
	v380 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v275, int32(164), 4))), uint32(v380))
	v383 = int32(3)
	v385 = base.AtomicRmwSub32(m, v275, int32(32), v383)
	if v385 == v383 {
		goto L139
	} else {
		goto L141
	}
L141:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v275+int32(32))
	mBase = m.M
	v391 = m.ExcPending
	if v391 != 0 {
		goto L135
	} else {
		goto L142
	}
L142:
	;
	goto L139
L143:
	;
	v396 = F___pthread_mutex_unlock(m, int32(18740096))
	mBase = m.M
	goto L127
L144:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L145:
	;
	v403 = int64(1)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v275, int32(16), 8))), uint64(v403))
	goto L128
L146:
	;
	v410 = int32(-1610612736)
	goto L148
L147:
	;
	v410 = int32(-2147483648)
	goto L148
L148:
	;
	v412 = base.AtomicRmwSub32(m, v275, int32(180), v410)
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 160, 4)))
	v415 = v413 - int32(65536)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 160, 4))) = v415
	if v415 != 0 {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 1))))
	if v429&int32(4) == int32(0) {
		goto L127
	} else {
		goto L153
	}
L150:
	;
	v417 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v275, int32(164), 4))), uint32(v417))
	v420 = int32(3)
	v422 = base.AtomicRmwSub32(m, v275, int32(32), v420)
	if v422 == v420 {
		goto L149
	} else {
		goto L151
	}
L151:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v275+int32(32))
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		goto L4
	} else {
		goto L152
	}
L152:
	;
	goto L149
L153:
	;
	v434 = m.G0
	goto L154
L154:
	;
	v436 = F___pthread_mutex_lock(m, int32(27586712))
	mBase = m.M
	v438 = int32(27586804)
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586836, 0, 4)))
	v442 = base.B2i32(v440 == v438)
	if v440 == v438 {
		goto L157
	} else {
		goto L158
	}
L155:
	;
	goto L127
L156:
	;
	m.ExcPending = 0
	m.G0 = v434
	F__ZSt9terminatev(m)
	mBase = m.M
	v497 = m.ExcPending
	if v497 != 0 {
		goto L4
	} else {
		goto L177
	}
L157:
	;
	v443 = int32(27586820)
	goto L159
L158:
	;
	v443 = v438
	goto L159
L159:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 4, 4)))
	v446 = v444 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 4, 4))) = v446
	if v446 == int32(0) {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	v451 = F___pthread_mutex_unlock(m, int32(27586712))
	mBase = m.M
	F__Z21fil_flush_file_spacesv(m)
	mBase = m.M
	v453 = m.ExcPending
	if v453 != 0 {
		goto L156
	} else {
		goto L163
	}
L161:
	;
	goto L162
L162:
	;
	v491 = F___pthread_mutex_unlock(m, int32(27586712))
	mBase = m.M
	goto L155
L163:
	;
	v455 = F___pthread_mutex_lock(m, int32(27586712))
	mBase = m.M
	v457 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27586788, 0, 1))) = uint8(v457)
	if v440 == v438 {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v461 = int32(27586820)
	goto L166
L165:
	;
	v461 = int32(27586804)
	goto L166
L166:
	;
	v462 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 4))) = v462
	v464 = int32(27586740)
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586740, 0, 4)))
	if v466 == v462 {
		goto L168
	} else {
		goto L169
	}
L167:
	;
	goto L162
L168:
	;
	v470 = F___private_cond_signal(m, v464, int32(-1))
	mBase = m.M
	goto L167
L169:
	;
	goto L170
L170:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586740, 12, 4)))
	if v471 != 0 {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	v473 = int32(27586748)
	goto L174
L172:
	;
	goto L173
L173:
	;
	goto L167
L174:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586748, 0, 4)))
	v480 = base.AtomicRmwCmpxchg32(m, v473, int32(0), v476, v476+int32(1))
	if v476 != v480 {
		goto L174
	} else {
		goto L176
	}
L175:
	;
	F___wasilibc_futex_wake_wasix(m, v473, int32(2147483647))
	mBase = m.M
	goto L173
L176:
	;
	goto L175
L177:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L178:
	;
	v510 = int32(1)
	v513 = base.AtomicLoad32_8u(m, int32(18739442), int32(0))
	if v513 != v510 {
		goto L21
	} else {
		goto L179
	}
L179:
	;
	v518 = v510
	goto L180
L180:
	;
	v531 = base.AtomicRmwCmpxchg32(m, v93, int32(92), v518, v518|int32(268435456))
	v532 = base.B2i32(v531 == v518)
	if v532 == int32(0) {
		goto L182
	} else {
		goto L183
	}
L181:
	;
	if v532 == int32(0) {
		goto L21
	} else {
		goto L186
	}
L182:
	;
	if v531&int32(1342177280) == int32(0) {
		v518 = v531
		goto L180
	} else {
		goto L185
	}
L183:
	;
	goto L184
L184:
	;
	goto L181
L185:
	;
	goto L184
L186:
	;
	goto L187
L187:
	;
	v543 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	v544 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 136, 1))))
	if v544 == int32(0) {
		goto L190
	} else {
		goto L191
	}
L188:
	;
	goto L21
L190:
	;
	v547 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 136, 1))) = uint8(v547)
	v549 = int32(18739452)
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739452, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739452, 0, 4))) = v551 + v547
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739444, 0, 4)))
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 0, 4))) = v93
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 4, 4))) = v93
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = v556
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4))) = v557
	goto L192
L191:
	;
	goto L192
L192:
	;
	v565 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	goto L188
L193:
	;
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 100, 4)))
	v590 = v588 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 100, 4))) = v590
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 72, 4)))
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 76, 4)))
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594+v590<<(uint(int32(2))%32))), 0, 4))) = l0
	v601 = base.I32_div_s(v593-v592, int32(80))
	if v601 != v588 {
		goto L195
	} else {
		goto L196
	}
L194:
	;
	F__ZNSt3__25mutex6unlockEv(m, v585)
	mBase = m.M
	v612 = m.ExcPending
	if v612 != 0 {
		goto L4
	} else {
		goto L201
	}
L195:
	;
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 100, 4)))
	if v603 != 0 {
		goto L194
	} else {
		goto L198
	}
L196:
	;
	goto L197
L197:
	;
	F__ZNSt3__218condition_variable10notify_allEv(m, v585+int32(24))
	mBase = m.M
	v610 = m.ExcPending
	if v610 != 0 {
		goto L4
	} else {
		goto L200
	}
L198:
	;
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 96, 4)))
	if v604 == int32(0) {
		goto L194
	} else {
		goto L199
	}
L199:
	;
	goto L197
L200:
	;
	goto L194
L201:
	;
	m.G0 = v15 + int32(144)
	return
}

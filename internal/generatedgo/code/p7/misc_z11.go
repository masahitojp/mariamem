package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z11fill_recordP3THDP5TABLEPP5FieldR4ListI4ItemEbbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v167 int64
	_ = v167
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v201 int32
	_ = v201
	var v219 int32
	_ = v219
	v8 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(32)
	m.G0 = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = v19 + int32(20)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
	if v28 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 100, 2))))
	v31 = v29
	goto L3
L2:
	;
	v31 = int32(-1)
	goto L3
L3:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v32 == int32(0) {
		v219 = v8
		goto L4
	} else {
		goto L5
	}
L4:
	;
	m.G0 = v19 + int32(32)
	return v219
L5:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10460, 1))))
	v36 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 524, 1))) = uint8(v36)
	v40 = l2
	v41 = l3
	goto L8
L6:
	;
	v219 = int32(1)
	goto L4
L7:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10460, 1))) = uint8(v35)
	v201 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 524, 1))) = uint8(v201)
	goto L6
L8:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v57 = v40
	goto L11
L9:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 556, 4)))
	if v173 == int32(5) {
		goto L6
	} else {
		goto L48
	}
L10:
	;
	goto L9
L11:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	if v71 == int32(0) {
		goto L10
	} else {
		goto L13
	}
L12:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
	if l6 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 556, 4)))
	if v74 == int32(5) {
		goto L6
	} else {
		goto L14
	}
L14:
	;
	v78 = v57 + int32(4)
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 89, 1))))
	if v79 != 0 {
		v57 = v78
		goto L11
	} else {
		goto L15
	}
L15:
	;
	goto L12
L16:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 99, 1))))
	if v94&int32(24) == int32(0) {
		goto L23
	} else {
		goto L24
	}
L17:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 260, 4)))
	v86 = m.T0[v85].(func(*base.Module, int32) int32)(m, v81)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	return int32(0)
L19:
	;
	if v86 != 0 {
		goto L16
	} else {
		goto L20
	}
L20:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 28, 4)))
	m.T0[v91].(func(*base.Module, int32))(m, v81)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L7
L22:
	;
	v115 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 100, 2))))
	if v115 == v31 {
		goto L28
	} else {
		goto L29
	}
L23:
	;
	v114 = int32(0)
	goto L22
L24:
	;
	goto L25
L25:
	;
	v100 = int32(1)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 776, 4)))
	if v102 != v100 {
		v114 = v100
		goto L22
	} else {
		goto L26
	}
L26:
	;
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1907, 1))))
	if v105&int32(64) == int32(0) {
		v114 = v100
		goto L22
	} else {
		goto L27
	}
L27:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4080, 4)))
	v114 = base.B2i32(v111 != int32(0))
	goto L22
L28:
	;
	v117 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 524, 1))) = uint8(v117)
	goto L30
L29:
	;
	goto L30
L30:
	;
	v119 = int32(1)
	if l4|(v114^v119) == v119 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	if v114 != 0 {
		v40 = v78
		v41 = v80
		goto L8
	} else {
		goto L40
	}
L32:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 124, 4)))
	if v124 == int32(0) {
		goto L31
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 252, 4)))
	v129 = m.T0[v128].(func(*base.Module, int32) int32)(m, v81)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L18
	} else {
		goto L36
	}
L35:
	;
	goto L34
L36:
	;
	if v129 != 0 {
		goto L31
	} else {
		goto L37
	}
L37:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	if v132 == int32(1) {
		goto L31
	} else {
		goto L38
	}
L38:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 3624, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 24, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v139
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v138
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1906), v137, v19)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L18
	} else {
		goto L39
	}
L39:
	;
	goto L31
L40:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	if l5 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 12, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 352, 4)))
	v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 100, 2))))
	v166 = v160 + int32(base.Ui32(v161)>>(uint(int32(3))%32))&int32(8184)
	v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 8))) = v167 | int64(1)<<(uint(base.I64_extend_i32_u(v161))%64)
	v40 = v78
	v41 = v80
	goto L8
L42:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 184, 4)))
	m.T0[v150].(func(*base.Module, int32, int32))(m, v81, v71)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L18
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 64, 4)))
	v155 = m.T0[v154].(func(*base.Module, int32, int32, int32) int32)(m, v81, v71, int32(0))
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L18
	} else {
		goto L46
	}
L45:
	;
	goto L41
L46:
	;
	if v155 < int32(0) {
		goto L7
	} else {
		goto L47
	}
L47:
	;
	goto L41
L48:
	;
	v176 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10460, 1))) = uint8(v176)
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 124, 4)))
	if v178 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v179 = F__ZN5TABLE21update_default_fieldsEb(m, l1, l4)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L18
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v181 = F__ZL30vers_update_or_validate_fieldsP5TABLE(m, l1)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L18
	} else {
		goto L54
	}
L52:
	;
	if v179 != 0 {
		goto L7
	} else {
		goto L53
	}
L53:
	;
	goto L51
L54:
	;
	if v181 != 0 {
		goto L7
	} else {
		goto L55
	}
L55:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
	if v183 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v186 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, l1, v184, int32(1))
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L18
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10460, 1))) = uint8(v35)
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 556, 4)))
	v219 = base.B2i32(v190 == int32(5))
	goto L4
L59:
	;
	if v186 != 0 {
		goto L7
	} else {
		goto L60
	}
L60:
	;
	goto L58
}
func F__Z11fts_bsearchPyiiy(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v28 int64
	_ = v28
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v52 int64
	_ = v52
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	v4 = int32(0)
	v9 = int32(-1)
	if l1 == v4 {
		v67 = v9
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v67
L2:
	;
	if l1 <= int32(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	if v42 != v43 {
		goto L17
	} else {
		goto L18
	}
L4:
	;
	v42 = l1
	v43 = v4
	goto L3
L5:
	;
	goto L6
L6:
	;
	v17 = l1
	v18 = v4
	goto L7
L7:
	;
	v24 = (v17 + v18) >> (uint(int32(1)) % 32)
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v24<<(uint(int32(3))%32))), 0, 8)))
	if base.Ui64(v28) < base.Ui64(l2) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v42 = v36
	v43 = v37
	goto L3
L9:
	;
	if v37 < v36 {
		v17 = v36
		v18 = v37
		goto L7
	} else {
		goto L16
	}
L10:
	;
	v36 = v17
	v37 = v24 + int32(1)
	goto L9
L11:
	;
	goto L12
L12:
	;
	if base.Ui64(v28) <= base.Ui64(l2) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return v24
L14:
	;
	goto L15
L15:
	;
	v36 = v24 - int32(1)
	v37 = v18
	goto L9
L16:
	;
	goto L8
L17:
	;
	if v43 != 0 {
		goto L24
	} else {
		goto L25
	}
L18:
	;
	if l1 <= v43 {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v42<<(uint(int32(3))%32))), 0, 8)))
	if v52 == l2 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	return v42
L21:
	;
	goto L22
L22:
	;
	if v42 == int32(0) {
		v67 = v9
		goto L1
	} else {
		goto L23
	}
L23:
	;
	goto L17
L24:
	;
	v60 = int32(0) - v43
	goto L26
L25:
	;
	v60 = int32(-1)
	goto L26
L26:
	;
	v67 = v60
	goto L1
}
func F__Z11ib_senderrfP3THD14ib_log_level_tjz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = F_my_get_err_msg(m, l2)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		if l0 != 0 {
			if v11 == int32(0) {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824033), int32(8706011), int32(21416))
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = l3
				if l1 == int32(1) {
					v20 = int32(2048)
				} else {
					v20 = int32(0)
				}
				if l1 != 0 {
					v22 = v20
				} else {
					v22 = int32(1024)
				}
				F_my_printv_error(m, l2, v11, v22, l3)
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return
				} else {
					if l1 == int32(3) {
						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8706011), int32(21439))
						mBase = m.M
						v44 = m.ExcPending
						if v44 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v9 + int32(16)
						return
					}
				}
			}
		} else {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824151), int32(8706011), int32(21413))
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func F__Z11is_key_usedP5TABLEjPK9st_bitmap(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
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
	var v23 int64
	_ = v23
	var v24 int64
	_ = v24
	var v25 int32
	_ = v25
	var v37 int32
	_ = v37
	v5 = l0 + int32(240)
	F__ZN5TABLE18mark_index_columnsEjP9st_bitmap(m, l0, l1, v5)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v16 = v15
	v17 = v14
	goto L4
L3:
	;
	return base.B2i32(v37 != int32(0))
L4:
	;
	if base.Ui32(v13) < base.Ui32(v16) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v37 = int32(1)
	goto L3
L6:
	;
	v37 = int32(0)
	goto L3
L7:
	;
	goto L8
L8:
	;
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8)))
	v25 = int32(8)
	if v23&v24 == int64(0) {
		v16 = v16 + v25
		v17 = v17 + v25
		goto L4
	} else {
		goto L9
	}
L9:
	;
	goto L5
}
func F__Z11make_selectP5TABLEyyP4ItemP9SORT_INFObPi(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v39, v39__h uint64
	_, _ = v39, v39__h
	var v47 int32
	_ = v47
	v7 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v7
	if l3|l4 != 0 {
		v11 = m.G0
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
		v15 = F_alloc_root(m, v13, int32(296))
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			m.ExcPending = 0
			m.G0 = v11
			F__ZSt9terminatev(m)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v15 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(1)
				return int32(0)
			} else {
				v31 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 288, 1))) = uint8(v31)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v31
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v31
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4))) = v31
				v39, v39__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v15, int32(248), v39, v39__h)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 272, 8))) = l2
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 264, 8))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = l0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = l3
				v47 = v15
				return v47
			}
		}
	} else {
		v47 = v7
		return v47
	}
}
func F__Z11unpack_timexP13st_mysql_time25enum_mysql_timestamp_type(m *base.Module, l0 int64, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v9 int64
	_ = v9
	var v10 int64
	_ = v10
	var v13 int64
	_ = v13
	var v15 int64
	_ = v15
	var v17 int64
	_ = v17
	var v19 int64
	_ = v19
	var v20 int64
	_ = v20
	var v21 int64
	_ = v21
	var v22 int64
	_ = v22
	var v25 int64
	_ = v25
	var v27 int64
	_ = v27
	var v31 int64
	_ = v31
	var v34 int64
	_ = v34
	var v37 int32
	_ = v37
	var v40 int64
	_ = v40
	var v43 int32
	_ = v43
	var v46 int64
	_ = v46
	var v49 int32
	_ = v49
	var v62, v62__h uint64
	_, _ = v62, v62__h
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = l2
	v9 = int64(63)
	v10 = int64(base.Ui64(l0) >> (uint(v9) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))) = uint8(v10)
	v13 = l0 >> (uint(v9) % 64)
	v15 = l0 ^ v13 - v13
	v17 = base.I64_div_u_s(v15, int64(35942400000000))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = uint32(v17)
	v19 = int64(1000000)
	v20 = base.I64_div_u_s(v15, v19)
	v21 = int64(60)
	v22 = base.I64_rem_u_s(v20, v21)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = uint32(v22)
	v25 = base.I64_div_u_s(v15, int64(60000000))
	v27 = base.I64_rem_u_s(v25, v21)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = uint32(v27)
	v31 = v15 - v20*v19
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = uint32(v31)
	v34 = base.I64_div_u_s(v15, int64(3600000000))
	v37 = base.I32_rem_u_s(base.I32_wrap_i64(v34), int32(24))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v37
	v40 = base.I64_div_u_s(v15, int64(86400000000))
	v43 = base.I32_wrap_i64(v40) & int32(31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v43
	v46 = base.I64_div_u_s(v15, int64(2764800000000))
	v49 = base.I32_rem_u_s(base.I32_wrap_i64(v46), int32(13))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v49
	switch l2 {
	case 0:
		v62, v62__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l1+int32(12), int32(0), v62, v62__h)
		return
	default:
		return
	case 2:
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = int64(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = (v49<<(uint(int32(5))%32)|v43)*int32(24) + v37
		return
	}
}

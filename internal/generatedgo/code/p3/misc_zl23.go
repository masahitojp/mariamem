package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL23add_server_part_optionsP6StringP17partition_element(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int64
	_ = v14
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v72 int64
	_ = v72
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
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
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 2))))
	if v14 == int64(65535) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v43 = int32(0)
	goto L3
L2:
	;
	v18 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 9, 1))) = uint8(v18)
	v23 = F__ZN6String6appendEPKcm(m, l0, v12+int32(9), int32(1))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
	if v44 != int64(0) {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	return int32(0)
L5:
	;
	v29 = F__ZN6String6appendEPKcm(m, l0, int32(8746908), int32(9))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v33 = F__ZN6String6appendEPKcm(m, l0, int32(8926616), int32(3))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v37 = F__ZN13Binary_string15append_longlongEx(m, l0+int32(4), v14)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	v43 = v37 + (v29 + v23)
	goto L3
L9:
	;
	v47 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 10, 1))) = uint8(v47)
	v52 = F__ZN6String6appendEPKcm(m, l0, v12+int32(10), int32(1))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L4
	} else {
		goto L12
	}
L10:
	;
	v70 = v43
	goto L11
L11:
	;
	v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
	if v72 != int64(0) {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	v56 = F__ZN6String6appendEPKcm(m, l0, int32(8731338), int32(8))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L4
	} else {
		goto L13
	}
L13:
	;
	v60 = F__ZN6String6appendEPKcm(m, l0, int32(8926616), int32(3))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L4
	} else {
		goto L14
	}
L14:
	;
	v64 = F__ZN13Binary_string15append_longlongEx(m, l0+int32(4), v44)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L4
	} else {
		goto L15
	}
L15:
	;
	v70 = v64 + (v56 + (v52 + v43))
	goto L11
L16:
	;
	v75 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 11, 1))) = uint8(v75)
	v80 = F__ZN6String6appendEPKcm(m, l0, v12+int32(11), int32(1))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L4
	} else {
		goto L19
	}
L17:
	;
	v98 = v70
	goto L18
L18:
	;
	v100 = m.G1
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(372))), 0, 4)))
	goto L24
L19:
	;
	v84 = F__ZN6String6appendEPKcm(m, l0, int32(8731392), int32(8))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L4
	} else {
		goto L20
	}
L20:
	;
	v88 = F__ZN6String6appendEPKcm(m, l0, int32(8926616), int32(3))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L4
	} else {
		goto L21
	}
L21:
	;
	v92 = F__ZN13Binary_string15append_longlongEx(m, l0+int32(4), v72)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L4
	} else {
		goto L22
	}
L22:
	;
	v98 = v92 + (v84 + (v80 + v70))
	goto L18
L23:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	if v122 != 0 {
		goto L32
	} else {
		goto L33
	}
L24:
	;
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 1880, 1))))
	if v104&int32(128) != 0 {
		v121 = v98
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	if v107 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v109 = F__ZL16add_keyword_pathP6StringPKcS2_(m, l0, int32(8717793), v107)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L4
	} else {
		goto L29
	}
L27:
	;
	v112 = v98
	goto L28
L28:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
	if v113 == int32(0) {
		v121 = v112
		goto L23
	} else {
		goto L30
	}
L29:
	;
	v112 = v109 + v98
	goto L28
L30:
	;
	v117 = F__ZL16add_keyword_pathP6StringPKcS2_(m, l0, int32(8717777), v113)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L4
	} else {
		goto L31
	}
L31:
	;
	v121 = v117 + v112
	goto L23
L32:
	;
	v123 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 1))) = uint8(v123)
	v128 = F__ZN6String6appendEPKcm(m, l0, v12+int32(12), int32(1))
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L4
	} else {
		goto L35
	}
L33:
	;
	v161 = v121
	goto L34
L34:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	switch v166 {
	case 0:
		v173 = int32(8749509)
		goto L41
	case 1:
		goto L42
	default:
		goto L43
	}
L35:
	;
	v132 = F__ZN6String6appendEPKcm(m, l0, int32(8726770), int32(7))
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L4
	} else {
		goto L36
	}
L36:
	;
	v136 = F__ZN6String6appendEPKcm(m, l0, int32(8926616), int32(3))
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L4
	} else {
		goto L37
	}
L37:
	;
	v138 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 13, 1))) = uint8(v138)
	v143 = F__ZN6String6appendEPKcm(m, l0, v12+int32(13), int32(1))
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L4
	} else {
		goto L38
	}
L38:
	;
	v145 = F_strlen(m, v122)
	mBase = m.M
	v146 = F__ZN6String23append_for_single_quoteEPKcm(m, l0, v122, v145)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L4
	} else {
		goto L39
	}
L39:
	;
	v148 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 1))) = uint8(v148)
	v153 = F__ZN6String6appendEPKcm(m, l0, v12+int32(14), int32(1))
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L4
	} else {
		goto L40
	}
L40:
	;
	v161 = v153 + (v146 + (v143 + (v132 + (v121 + v128))))
	goto L34
L41:
	;
	v174 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))) = uint8(v174)
	v179 = F__ZN6String6appendEPKcm(m, l0, v12+int32(15), int32(1))
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L4
	} else {
		goto L44
	}
L42:
	;
	v173 = int32(8722012)
	goto L41
L43:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167<<(uint(int32(2))%32))), 27458080, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	v173 = v171
	goto L41
L44:
	;
	v183 = F__ZN6String6appendEPKcm(m, l0, int32(8776892), int32(6))
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L4
	} else {
		goto L45
	}
L45:
	;
	v187 = F__ZN6String6appendEPKcm(m, l0, int32(8926616), int32(3))
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L4
	} else {
		goto L46
	}
L46:
	;
	v189 = F_strlen(m, v173)
	mBase = m.M
	v190 = F__ZN6String6appendEPKcm(m, l0, v173, v189)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L4
	} else {
		goto L47
	}
L47:
	;
	m.G0 = v12 + int32(16)
	return v190 + (v183 + (v179 + v161))
}
func F__ZL23check_pseudo_slave_modeP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v8 int32
	_ = v8
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2460, 1))))
	if v8 != 0 {
		if v8 == int32(0) {
			return int32(0)
		} else {
			if v5 != int64(0) {
				return int32(0)
			} else {
				v17 = int32(8844532)
				F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l1, int32(1), int32(1231), v17)
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return int32(0)
				} else {
					return int32(0)
				}
			}
		}
	} else {
		if v5 != int64(0) {
			if v8 == int32(0) {
				return int32(0)
			} else {
				if v5 != int64(0) {
					return int32(0)
				} else {
					v17 = int32(8844532)
					F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l1, int32(1), int32(1231), v17)
					mBase = m.M
					v21 = m.ExcPending
					if v21 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				}
			}
		} else {
			v17 = int32(8844596)
			F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l1, int32(1), int32(1231), v17)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				return int32(0)
			}
		}
	}
}
func F__ZL23get_sel_arg_for_keypartP5FieldP7SEL_ARGPS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	var v184 int32
	_ = v184
	v4 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	if l1 == v4 {
		v184 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v184
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 144, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32, int32) int32)(m, v17, l0)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v20 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l1
	v184 = v4
	goto L1
L6:
	;
	goto L7
L7:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v25 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v27 = l1
	goto L11
L9:
	;
	v170 = v4
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v170
	v184 = v4
	goto L1
L11:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 28, 4)))
	if v36 != int32(18558896) {
		v27 = v36
		goto L11
	} else {
		goto L13
	}
L12:
	;
	v43 = v4
	v46 = v27
	goto L14
L13:
	;
	goto L12
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = int32(0)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 48, 4)))
	if v51 != 0 {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	v170 = v159
	goto L10
L16:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 36, 4)))
	if v164 != 0 {
		v43 = v158
		v46 = v164
		goto L14
	} else {
		goto L59
	}
L17:
	;
	v158 = v153
	v159 = v153
	goto L16
L18:
	;
	v184 = int32(1)
	goto L1
L19:
	;
	v54 = F__ZL23get_sel_arg_for_keypartP5FieldP7SEL_ARGPS2_(m, l0, v51, v13+int32(12))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L3
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	if v46 == v27 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	if v54 != 0 {
		goto L18
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	v153 = v56
	goto L17
L25:
	;
	goto L26
L26:
	;
	v58 = int32(0)
	if v56|v43 == v58 {
		v153 = v58
		goto L17
	} else {
		goto L27
	}
L27:
	;
	v62 = int32(0)
	if base.B2i32(v43 != v62)^base.B2i32(v56 != v62) != 0 {
		goto L18
	} else {
		goto L28
	}
L28:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 56, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 56, 4)))
	if v67 != v68 {
		goto L18
	} else {
		goto L29
	}
L29:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 3, 1))))
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 3, 1))))
	if v70 != v71 {
		goto L18
	} else {
		goto L30
	}
L30:
	;
	if v56 == v43 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v153 = v43
	goto L17
L32:
	;
	goto L33
L33:
	;
	if v67 != int32(3) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v153 = v43
	goto L17
L35:
	;
	goto L36
L36:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 28, 4)))
	if v76 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v110 = v43
	goto L46
L38:
	;
	v80 = v56
	goto L41
L39:
	;
	goto L40
L40:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 28, 4)))
	if v94 != 0 {
		v96 = int32(0)
		goto L37
	} else {
		goto L45
	}
L41:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 28, 4)))
	if v87 != int32(18558896) {
		v80 = v87
		goto L41
	} else {
		goto L43
	}
L42:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 28, 4)))
	if v90 == int32(0) {
		goto L18
	} else {
		goto L44
	}
L43:
	;
	goto L42
L44:
	;
	v96 = v80
	goto L37
L45:
	;
	v153 = v43
	goto L17
L46:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 28, 4)))
	if v115 != int32(18558896) {
		v110 = v115
		goto L46
	} else {
		goto L48
	}
L47:
	;
	if v96 == int32(0) {
		goto L18
	} else {
		goto L49
	}
L48:
	;
	goto L47
L49:
	;
	v121 = v96
	v123 = v110
	goto L50
L50:
	;
	v130 = F__ZNK7SEL_ARG7is_sameEPKS_(m, v123, v121)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L3
	} else {
		goto L52
	}
L51:
	;
	if v136|v134 == int32(0) {
		v158 = v43
		v159 = v43
		goto L16
	} else {
		goto L58
	}
L52:
	;
	if v130 == int32(0) {
		goto L18
	} else {
		goto L53
	}
L53:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 36, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 36, 4)))
	if v136 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v137 = v134
	goto L56
L55:
	;
	v137 = int32(0)
	goto L56
L56:
	;
	if v137 != 0 {
		v121 = v136
		v123 = v134
		goto L50
	} else {
		goto L57
	}
L57:
	;
	goto L51
L58:
	;
	goto L18
L59:
	;
	goto L15
}
func F__ZL23innodb_drop_database_fkPvS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	v3 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	if v13 == int32(-1) {
		v66 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return v66
L2:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if base.Ui32(v13) <= base.Ui32(v16) {
		v66 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v20 = int32(0)
	if v16 == v20 {
		v44 = v20
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v44 != 0 {
		v66 = v3
		goto L1
	} else {
		goto L13
	}
L5:
	;
	goto L4
L6:
	;
	v25 = v18
	v26 = v19
	v27 = v16
	goto L7
L7:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	if v31 == v32 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v44 = v31 - v32
	goto L5
L9:
	;
	v34 = int32(1)
	v39 = v27 - v34
	if v39 != 0 {
		v25 = v25 + v34
		v26 = v26 + v34
		v27 = v39
		goto L7
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	goto L8
L12:
	;
	v44 = v20
	goto L5
L13:
	;
	v47 = int32(1)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(8))), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 20, 4)))
	if v51 == int32(-1) {
		v66 = v47
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v13
	F__Z15sql_print_errorPKcz(m, int32(8505199), v10)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	return int32(0)
L16:
	;
	v66 = v47
	goto L1
}
func F__ZL23innodb_sys_indexes_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(12609)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18750256)
	return int32(0)
}
func F__ZL23rr_unpack_from_tempfileILb0EEiP11READ_RECORD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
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
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
	if base.Ui32(v9+v10) <= base.Ui32(v12) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 208, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	if v28 != 0 {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	if v10 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v18 = F__my_b_read(m, v8, v7, v10)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	base.MemoryCopy(m, v7, v9, v10)
	goto L7
L6:
	;
	goto L7
L7:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v15 + v10
	goto L1
L8:
	;
	return int32(0)
L9:
	;
	if v18 == int32(0) {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	return int32(-1)
L11:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 28, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v32 = v31
	goto L14
L12:
	;
	goto L13
L13:
	;
	return int32(0)
L14:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(16))), 0, 1))))
	if v41 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L13
L16:
	;
	v77 = int32(20)
	v78 = v32 + v77
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 208, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
	if v78 != v80+v81*v77 {
		v32 = v78
		goto L14
	} else {
		goto L25
	}
L17:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
	if v59 != 0 {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(8))), 0, 4)))
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+v46)), 0, 1))))
	if v48&v41 == int32(0) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
	if v52 == int32(0) {
		goto L16
	} else {
		goto L20
	}
L20:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 102, 1))))
	v57 = v55 | v56
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))) = uint8(v57)
	goto L16
L21:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 102, 1))))
	v64 = v60 & (v61 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))) = uint8(v64)
	goto L23
L22:
	;
	goto L23
L23:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(4))), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 412, 4)))
	v74 = m.T0[v73].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v38, v66, v7+v69, v7+v29, int32(0))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L8
	} else {
		goto L24
	}
L24:
	;
	goto L16
L25:
	;
	goto L15
}
func F__ZL23rr_unpack_from_tempfileILb1EEiP11READ_RECORD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
	if base.Ui32(v10+int32(2)) <= base.Ui32(v13) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v31 = v8 + int32(2)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4)))
	v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 20, 4)))
	if base.Ui32(v33+v34) <= base.Ui32(v36) {
		goto L9
	} else {
		goto L10
	}
L2:
	;
	v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v15)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v17 + int32(2)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v22 = F__my_b_read(m, v9, v8, int32(2))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	if v22 == int32(0) {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	return int32(-1)
L8:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 208, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	if v50 != 0 {
		goto L17
	} else {
		goto L18
	}
L9:
	;
	if v34 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v42 = F__my_b_read(m, v32, v31, v34)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L5
	} else {
		goto L15
	}
L12:
	;
	base.MemoryCopy(m, v31, v33, v34)
	goto L14
L13:
	;
	goto L14
L14:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4))) = v39 + v34
	goto L8
L15:
	;
	if v42 == int32(0) {
		goto L8
	} else {
		goto L16
	}
L16:
	;
	return int32(-1)
L17:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 28, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	v56 = v53
	v60 = v8 + v54
	goto L20
L18:
	;
	goto L19
L19:
	;
	return int32(0)
L20:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(16))), 0, 1))))
	if v66 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	goto L19
L22:
	;
	v99 = int32(20)
	v100 = v56 + v99
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 208, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4)))
	if v100 != v102+v103*v99 {
		v56 = v100
		v60 = v98
		goto L20
	} else {
		goto L31
	}
L23:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 4)))
	if v84 != 0 {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(8))), 0, 4)))
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+v71)), 0, 1))))
	if v73&v66 == int32(0) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 4)))
	if v77 == int32(0) {
		v98 = v60
		goto L22
	} else {
		goto L26
	}
L26:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 102, 1))))
	v82 = v80 | v81
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))) = uint8(v82)
	v98 = v60
	goto L22
L27:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 102, 1))))
	v89 = v85 & (v86 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))) = uint8(v89)
	goto L29
L28:
	;
	goto L29
L29:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 412, 4)))
	v95 = m.T0[v94].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v63, v91, v60, v8+v51, int32(0))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L5
	} else {
		goto L30
	}
L30:
	;
	v98 = v95
	goto L22
L31:
	;
	goto L21
}
func F__ZL23thread_pool_thread_initv(m *base.Module) {
	var v1 int32
	_ = v1
	var v2 int32
	_ = v2
	v1 = F_my_thread_init(m)
	v2 = m.ExcPending
	if v2 != 0 {
		return
	} else {
		return
	}
}

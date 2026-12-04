package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL15and_range_treesP15RANGE_OPT_PARAMP8SEL_TREES2_S2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int64
	_ = v8
	var v14 int64
	_ = v14
	var v15 int64
	_ = v15
	var v16 int64
	_ = v16
	var v26 int64
	_ = v26
	var v27 int64
	_ = v27
	var v32 int64
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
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
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int64
	_ = v151
	var v156 int64
	_ = v156
	var v165 int64
	_ = v165
	var v168 int64
	_ = v168
	var v178 int64
	_ = v178
	var v199 int32
	_ = v199
	v8 = int64(0)
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 8)))
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	v16 = v14 | v15
	if v16 == v8 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v199
L2:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 8))) = v178
	v199 = int32(0)
	goto L1
L3:
	;
	v178 = v8
	goto L2
L4:
	;
	goto L5
L5:
	;
	v26 = v8
	v27 = v16
	goto L6
L6:
	;
	v32 = base.I64_ctz(v27)
	v33 = base.I32_wrap_i64(v32)
	v35 = v33 << (uint(int32(2)) % 32)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+v36)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v35)), 0, 4)))
	if v42 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v178 = v165
	goto L2
L8:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
	v50 = base.B2i32(v43 != int32(0)) | base.B2i32(v46 != int32(1))
	goto L10
L9:
	;
	v50 = int32(0)
	goto L10
L10:
	;
	if v38 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v52 = v50 | int32(2)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
	if v53 == int32(1) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v59 = v50
	goto L13
L13:
	;
	if l1 == l3 {
		goto L20
	} else {
		goto L21
	}
L14:
	;
	v56 = v50
	goto L16
L15:
	;
	v56 = v52
	goto L16
L16:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 4)))
	if v57 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v58 = v52
	goto L19
L18:
	;
	v58 = v56
	goto L19
L19:
	;
	v59 = v58
	goto L13
L20:
	;
	v132 = F__ZL7key_andP15RANGE_OPT_PARAMP7SEL_ARGS2_j(m, l0, v42, v38, v59)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L52
	} else {
		goto L53
	}
L21:
	;
	if v42 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v62 = int32(1)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4)))
	if v64 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	goto L24
L24:
	;
	if v38 == int32(0) {
		goto L20
	} else {
		goto L38
	}
L25:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = v92 + int32(1)
	goto L24
L26:
	;
	goto L25
L27:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 4))) = v67 + v62
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 28, 4)))
	if v71 == int32(0) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
	v79 = v70
	goto L29
L29:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 28, 4)))
	if v80 != int32(18561072) {
		v79 = v80
		goto L29
	} else {
		goto L31
	}
L30:
	;
	v83 = v79
	goto L32
L31:
	;
	goto L30
L32:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 48, 4)))
	if v86 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	goto L26
L34:
	;
	F__ZN7SEL_ARG19increment_use_countEl(m, v83, (v74-v62)*v62)
	mBase = m.M
	goto L36
L35:
	;
	goto L36
L36:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 36, 4)))
	if v88 != 0 {
		v83 = v88
		goto L32
	} else {
		goto L37
	}
L37:
	;
	goto L33
L38:
	;
	v98 = int32(1)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 4)))
	if v100 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4))) = v128 + int32(1)
	goto L20
L40:
	;
	goto L39
L41:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4))) = v103 + v98
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 28, 4)))
	if v107 == int32(0) {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 12, 4)))
	v115 = v106
	goto L43
L43:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 28, 4)))
	if v116 != int32(18561072) {
		v115 = v116
		goto L43
	} else {
		goto L45
	}
L44:
	;
	v119 = v115
	goto L46
L45:
	;
	goto L44
L46:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 48, 4)))
	if v122 != 0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	goto L40
L48:
	;
	F__ZN7SEL_ARG19increment_use_countEl(m, v119, (v110-v98)*v98)
	mBase = m.M
	goto L50
L49:
	;
	goto L50
L50:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 36, 4)))
	if v124 != 0 {
		v119 = v124
		goto L46
	} else {
		goto L51
	}
L51:
	;
	goto L47
L52:
	;
	return int32(0)
L53:
	;
	v136 = F__ZL28enforce_sel_arg_weight_limitP15RANGE_OPT_PARAMjP7SEL_ARG(m, l0, v33, v132)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v35)), 0, 4))) = v136
	if v136 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 56, 4)))
	if v141 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L56:
	;
	v165 = v26
	goto L57
L57:
	;
	v168 = v27 & base.I64_rotl(int64(-2), v32)
	if v168 != int64(0) {
		v26 = v165
		v27 = v168
		goto L6
	} else {
		goto L62
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
	v146 = int32(1)
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))))
	if v147 != v146 {
		v199 = v146
		goto L1
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	v165 = int64(1)<<(uint(v32)%64) | v26
	goto L57
L61:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 696, 8)))
	v156 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v33<<(uint(int32(2))%32))), 64, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 696, 8))) = v151 | int64(1)<<(uint(v156)%64)
	return int32(1)
L62:
	;
	goto L7
}
func F__ZL15check_cs_clientP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	v4 = int32(1)
	v5 = F__ZL13check_charsetP7sys_varP3THDP7set_var(m, l2, l1, l2)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		if v5 != 0 {
			v21 = v4
			return v21
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
			if v9 != 0 {
				v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
				v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 348, 4)))
				v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, v9)
				mBase = m.M
				v13 = m.ExcPending
				if v13 != 0 {
					return int32(0)
				} else {
					if v12 != 0 {
						v21 = v4
					} else {
						v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
						v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 84, 4)))
						if v15 != int32(1) {
							v21 = v4
						} else {
							v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
							v21 = base.B2i32(v18 == int32(17))
						}
					}
					return v21
				}
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 84, 4)))
				if v15 != int32(1) {
					v21 = v4
				} else {
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
					v21 = base.B2i32(v18 == int32(17))
				}
				return v21
			}
		}
	}
}
func F__ZL15kill_handlertonP3THDP13st_plugin_intPv(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(36))), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 108, 4)))
	if v7 == int32(0) {
		return int32(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v10<<(uint(int32(5))%32))), 7552, 4)))
		if v14 == int32(0) {
			return int32(0)
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 108, 4)))
			m.T0[v18].(func(*base.Module, int32, int32, int32))(m, v6, l0, v17)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				return int32(0)
			}
		}
	}
}
func F__ZL15my_b_encr_writeP11st_io_cachePKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v33 int64
	_ = v33
	var v35 int64
	_ = v35
	var v37 int32
	_ = v37
	var v39 int64
	_ = v39
	var v42 int32
	_ = v42
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v55 int64
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67, v67__h uint64
	_, _ = v67, v67__h
	var v71 int64
	_ = v71
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v85 int64
	_ = v85
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v99 int64
	_ = v99
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v123 int64
	_ = v123
	var v125 int64
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v136 int64
	_ = v136
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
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
	var v174 int64
	_ = v174
	var v176 int64
	_ = v176
	var v179 int32
	_ = v179
	var v211 int32
	_ = v211
	var v229 int32
	_ = v229
	v16 = m.G0
	v18 = v16 - int32(32)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v22 != l1 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v18 + int32(32)
	return v229
L2:
	;
	v211 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v211
	v229 = v211
	goto L1
L3:
	;
	v229 = int32(0)
	goto L1
L4:
	;
	v24 = base.I32_rem_u_s(l2, v20)
	v25 = l2 - v24
	if v25 == int32(0) {
		goto L3
	} else {
		goto L7
	}
L5:
	;
	v28 = l2
	goto L6
L6:
	;
	v29 = v20 + v21
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v30 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v28 = v25
	goto L6
L8:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v32 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4))))
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v35 = base.I64_div_u_s(v33, base.I64_extend_i32_u(v20))
	v37 = int32(0)
	v39 = F_my_seek(m, v31, v32*v35, v37, v37)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	v51 = v29 + int32(16)
	v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if v52 != int64(0) {
		goto L17
	} else {
		goto L18
	}
L11:
	;
	return int32(0)
L12:
	;
	if v39 == int64(-1) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = int32(-1)
	v229 = int32(1)
	goto L1
L14:
	;
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(0)
	goto L10
L16:
	;
	v75 = v29 + int32(48)
	v79 = l1
	v80 = v28
	v85 = v71
	goto L25
L17:
	;
	v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 8)))
	v71 = v55
	goto L16
L18:
	;
	goto L19
L19:
	;
	v59 = F_my_random_bytes(m, v29+int32(32), int32(16))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L11
	} else {
		goto L20
	}
L20:
	;
	if v59 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v61 = m.G1
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(368))), 0, 4)))
	goto L24
L22:
	;
	goto L23
L23:
	;
	v67, v67__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v51, int32(0), v67, v67__h)
	v71 = int64(0)
	goto L16
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = int32(1)
	goto L2
L25:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if base.Ui32(v93) < base.Ui32(v80) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	goto L3
L27:
	;
	v95 = v93
	goto L29
L28:
	;
	v95 = v80
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4))) = v95
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 8))) = v85
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 8))) = v85
	v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8))) = v99
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752072, 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752076, 0, 4)))
	v108 = F__ZL16encryption_cryptPKhjPhPjS0_jS0_jijj_2(m, v79, v95, v29+int32(56), v18+int32(28), v29+int32(32), v18, int32(1), v105, v107)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L11
	} else {
		goto L30
	}
L30:
	;
	if v108 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v110 = m.G1
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+int32(368))), 0, 4)))
	goto L34
L32:
	;
	goto L33
L33:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4)))
	v118 = v116 + int32(8)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v119 == v95 {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4))) = int32(1)
	goto L2
L35:
	;
	v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v125 = v123 + base.I64_extend_i32_u(v118)
	v126 = int32(0)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	if v127&int32(3145728) == v126 {
		v162 = v126
		goto L39
	} else {
		goto L40
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4))) = v118
	goto L35
L37:
	;
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 4))) = v118
	goto L35
L39:
	;
	if v162 != 0 {
		goto L2
	} else {
		goto L49
	}
L40:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999472, 0, 4)))
	if v133 == int32(0) {
		v162 = v126
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	if base.Ui64(v125) <= base.Ui64(v136) {
		v162 = v126
		goto L39
	} else {
		goto L42
	}
L42:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = v125
	v147 = m.T0[v133].(func(*base.Module, int32, int32) int32)(m, l0+int32(80), int32(base.Ui32(v127^int32(-1))>>(uint(int32(21))%32))&int32(1))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L11
	} else {
		goto L43
	}
L43:
	;
	if v147 == int32(0) {
		v162 = v126
		goto L39
	} else {
		goto L44
	}
L44:
	;
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v151&int32(16) != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v154 = int32(0)
	F_my_error(m, v147, v154, v154)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L11
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = int32(-1)
	v162 = int32(1)
	goto L39
L48:
	;
	goto L47
L49:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v168 = F_my_write(m, v164, v75, v118, v165|int32(4))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L11
	} else {
		goto L50
	}
L50:
	;
	if v168 != 0 {
		goto L2
	} else {
		goto L51
	}
L51:
	;
	v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v170 + base.I64_extend_i32_u(v95)
	v174 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 8)))
	v176 = v174 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 8))) = v176
	v179 = v80 - v95
	if v179 != 0 {
		v79 = v79 + v95
		v80 = v179
		v85 = v176
		goto L25
	} else {
		goto L52
	}
L52:
	;
	goto L26
}
func F__ZL15optimize_rownumP3THDP18st_select_lex_unitP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 112, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	return
L3:
	;
	if v7 == int32(11) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 872, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L2
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	F__ZL32process_direct_rownum_comparisonP3THDP18st_select_lex_unitP4Item(m, l0, l1, l2)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L2
	} else {
		goto L13
	}
L7:
	;
	if v13 != int32(12) {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 132, 4)))
	v20 = v17
	goto L9
L9:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	if v22 == int32(0) {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	F__ZL15optimize_rownumP3THDP18st_select_lex_unitP4Item(m, l0, l1, v22)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L2
	} else {
		goto L12
	}
L12:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v20 = v27
	goto L9
L13:
	;
	goto L1
}
func F__ZL15print_key_valueP6StringPK16st_key_part_infoPKhj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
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
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	v7 = m.G0
	v9 = v7 - int32(160)
	m.G0 = v9
	v13 = F__ZN6String6appendEPKcm(m, l0, int32(8897850), int32(1))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v15 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v9 + int32(30)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v21
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 2))) = uint16(v15)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = int64(549755813888)
	v27 = l2 + l3
	goto L3
L3:
	;
	v29 = l1
	v30 = l2
	goto L6
L4:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
	if v73 == int32(1) {
		goto L25
	} else {
		goto L26
	}
L5:
	;
	v54 = int32(m.ExcTag)
	v55 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v9
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
	if v58 == int32(1) {
		goto L17
	} else {
		goto L18
	}
L6:
	;
	if base.Ui32(v30) < base.Ui32(v27) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v50 = F__ZN6String6appendEPKcm(m, l0, int32(8897159), int32(1))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L5
	} else {
		goto L16
	}
L8:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4)))
	F__ZN5Field20print_key_part_valueEP6StringPKhj(m, v36, l0, v30, v37)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L5
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	goto L7
L11:
	;
	v40 = v30 + v35
	if base.Ui32(v40) < base.Ui32(v27) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v44 = F__ZN6String6appendEPKcm(m, l0, int32(8864757), int32(1))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L5
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v29 = v29 + int32(28)
	v30 = v40
	goto L6
L15:
	;
	goto L14
L16:
	;
	goto L4
L17:
	;
	v61 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v61)
	goto L20
L18:
	;
	goto L19
L19:
	;
	{
		m.ExcTag = uint32(v54)
		m.ExcVals[0] = uint64(v55)
		m.ExcPending = 1
	}
	goto L1
L20:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	F_my_free(m, v63)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L19
L22:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L1
	} else {
		goto L24
	}
L23:
	;
	goto L21
L24:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L25:
	;
	v76 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v76)
	goto L28
L26:
	;
	goto L27
L27:
	;
	m.G0 = v9 + int32(160)
	return
L28:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	F_my_free(m, v78)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L27
L30:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L1
	} else {
		goto L32
	}
L31:
	;
	goto L29
L32:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL15read_rand_seed1P3THD(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	v2 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1776, 4))))
	return v2
}
func F__ZL15user_stats_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(14938)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18767904)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(14939)
	return int32(0)
}

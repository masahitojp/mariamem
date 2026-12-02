package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL15buf_flush_spacej(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	v6 = m.G0
	goto L1
L1:
	;
	v8 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739436, 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739432, 0, 4)))
	v14 = base.I32_rem_u_s(l1, v13)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v14<<(uint(int32(2))%32))), 0, 4)))
	if v18 != 0 {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	if v64 != 0 {
		goto L34
	} else {
		goto L35
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v6
	F__ZSt9terminatev(m)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L32
	} else {
		goto L33
	}
L4:
	;
	v68 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	goto L2
L5:
	;
	if v31 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L6:
	;
	v20 = v18
	goto L9
L7:
	;
	goto L8
L8:
	;
	v31 = int32(0)
	goto L5
L9:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(32))), 0, 4)))
	if l1 == v23 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L8
L11:
	;
	v31 = v20
	goto L5
L12:
	;
	goto L13
L13:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4)))
	if v25 != 0 {
		v20 = v25
		goto L9
	} else {
		goto L14
	}
L14:
	;
	goto L10
L15:
	;
	v64 = int32(0)
	goto L4
L16:
	;
	goto L17
L17:
	;
	v37 = int32(0)
	goto L18
L18:
	;
	v44 = base.AtomicRmwCmpxchg32(m, v31, int32(92), v37, v37+int32(1))
	if v37 != v44 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	if v50&int32(1073741824) != 0 {
		goto L24
	} else {
		goto L25
	}
L20:
	;
	if v44&int32(1073741824) == int32(0) {
		v37 = v44
		goto L18
	} else {
		goto L23
	}
L21:
	;
	v50 = v37
	goto L22
L22:
	;
	goto L19
L23:
	;
	v50 = v44
	goto L22
L24:
	;
	v64 = int32(0)
	goto L4
L25:
	;
	goto L26
L26:
	;
	if v50&int32(536870912) == int32(0) {
		v64 = v31
		goto L4
	} else {
		goto L27
	}
L27:
	;
	v59 = F__ZN11fil_space_t16prepare_acquiredEv(m, v31)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L3
	} else {
		goto L28
	}
L28:
	;
	if v59 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v61 = v31
	goto L31
L30:
	;
	v61 = int32(0)
	goto L31
L31:
	;
	v64 = v61
	goto L4
L32:
	;
	return
L33:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L34:
	;
	v76 = F__ZN11fil_space_t11flush_freedEb(m, v64, int32(1))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L32
	} else {
		goto L37
	}
L35:
	;
	v79 = int32(0)
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v79
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v64
	return
L37:
	;
	v79 = v76
	goto L36
}
func F__ZL15check_func_boolP3THDP16st_mysql_sys_varPvP14st_mysql_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v142 int32
	_ = v142
	var v153 int32
	_ = v153
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v184 int64
	_ = v184
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	v6 = m.G0
	v8 = v6 - int32(96)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l3)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v8 + int32(96)
	return v195
L2:
	;
	v191 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(base.B2i32(v189 != v191))
	v195 = v191
	goto L1
L3:
	;
	return int32(0)
L4:
	;
	if v11 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(80)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v24 = m.T0[v23].(func(*base.Module, int32, int32, int32) int32)(m, l3, v8+int32(16), v8+int32(12))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L3
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v176 = int32(1)
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	v180 = m.T0[v179].(func(*base.Module, int32, int32) int32)(m, l3, v8+int32(16))
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L3
	} else {
		goto L40
	}
L8:
	;
	if v24 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v195 = int32(1)
	goto L1
L10:
	;
	goto L11
L11:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	v33 = int32(0)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18630892, 8, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	if v42 == v33 {
		v132 = v33
		v134 = v33
		goto L15
	} else {
		goto L16
	}
L12:
	;
	v173 = v171 - int32(1)
	if int32(0) <= v173 {
		v189 = v173
		goto L2
	} else {
		goto L39
	}
L13:
	;
	v171 = v153
	goto L12
L14:
	;
	v153 = v54 + int32(1)
	goto L13
L15:
	;
	if v132 == int32(1) {
		goto L33
	} else {
		goto L34
	}
L16:
	;
	if v31 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v49 = v42
	v53 = v41 + int32(4)
	v54 = v33
	goto L20
L18:
	;
	goto L19
L19:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 48, 4)))
	v73 = v42
	v77 = int32(1)
	v78 = v33
	v80 = v33
	goto L24
L20:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	if v61 == int32(0) {
		goto L14
	} else {
		goto L22
	}
L21:
	;
	v132 = v68
	v134 = v68
	goto L15
L22:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v68 = v54 + int32(1)
	if v64 != 0 {
		v49 = v64
		v53 = v53 + int32(4)
		v54 = v68
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	v86 = v73
	v90 = v24
	v96 = v31
	goto L27
L25:
	;
	v132 = v118
	v134 = v119
	goto L15
L26:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v77<<(uint(int32(2))%32))), 0, 4)))
	if v126 != 0 {
		v73 = v126
		v77 = v77 + int32(1)
		v78 = v118
		v80 = v119
		goto L24
	} else {
		goto L32
	}
L27:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v98)), 0, 1))))
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v101)), 0, 1))))
	if v100 != v103 {
		v118 = v78
		v119 = v80
		goto L26
	} else {
		goto L29
	}
L28:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+v31)), 0, 1))))
	if v111 == int32(0) {
		v153 = v77
		goto L13
	} else {
		goto L31
	}
L29:
	;
	v105 = int32(1)
	v110 = v96 - v105
	if v110 != 0 {
		v86 = v86 + v105
		v90 = v90 + v105
		v96 = v110
		goto L27
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	v118 = v78 + int32(1)
	v119 = v77
	goto L26
L32:
	;
	goto L25
L33:
	;
	v142 = v134
	goto L35
L34:
	;
	v142 = int32(0)
	goto L35
L35:
	;
	goto L36
L36:
	;
	goto L38
L38:
	;
	v171 = v142
	goto L12
L39:
	;
	v195 = int32(1)
	goto L1
L40:
	;
	if v180 < int32(0) {
		v195 = v176
		goto L1
	} else {
		goto L41
	}
L41:
	;
	v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8)))
	if base.Ui64(int64(1)) < base.Ui64(v184) {
		v195 = v176
		goto L1
	} else {
		goto L42
	}
L42:
	;
	v189 = base.I32_wrap_i64(v184)
	goto L2
}
func F__ZL15item_value_typeP14st_mysql_value(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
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
	var v18 int32
	_ = v18
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 92, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, v3)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4)))
		v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, v6)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			if v12 == int32(2) {
				v18 = int32(2)
			} else {
				v18 = base.B2i32(v12 == int32(1))
			}
			return v18
		}
	}
}
func F__ZL15join_read_constP13st_join_table(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v69 int32
	_ = v69
	var v70 int64
	_ = v70
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 472, 4)))
	if v11&int32(1) != 0 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	return v203
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 472, 4))) = int32(2)
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v167 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 506, 1))) = uint8(v167)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 472, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 472, 4))) = v169 | int32(32)
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 576, 4)))
	if v174 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10364, 4))) = v18
	v159 = int32(120)
	goto L2
L4:
	;
	v147 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 506, 1))) = uint8(v147)
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 472, 4)))
	if v151 != 0 {
		goto L41
	} else {
		goto L42
	}
L5:
	;
	v14 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 472, 4))) = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 368, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10364, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10364, 4))) = v14
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 584, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v22 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	if v11&int32(-34) != 0 {
		goto L4
	} else {
		goto L39
	}
L8:
	;
	v25 = v21
	v28 = int32(1)
	v32 = v22
	goto L11
L9:
	;
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10364, 4))) = v18
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 8)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 572, 4)))
	if int64(base.Ui64(v70)>>(uint(base.I64_extend_i32_u(v71))%64))&int64(1) == int64(0) {
		v90 = v71
		goto L24
	} else {
		goto L25
	}
L11:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 588, 4)))
	v38 = v28
	goto L13
L12:
	;
	goto L10
L13:
	;
	v44 = v38 << (uint(int32(1)) % 32)
	if v38&v33 != 0 {
		v38 = v44
		goto L13
	} else {
		goto L15
	}
L14:
	;
	v46 = F__ZN9store_key4copyEP3THD(m, v32, v17)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L14
L16:
	;
	return int32(0)
L17:
	;
	if v46&int32(1) != 0 {
		goto L3
	} else {
		goto L18
	}
L18:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 4)))
	if v52&v38 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 1))))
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
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	if v58 != 0 {
		v25 = v25 + int32(4)
		v28 = v44
		v32 = v58
		goto L11
	} else {
		goto L23
	}
L22:
	;
	goto L21
L23:
	;
	goto L12
L24:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 4)))
	if v94 != 0 {
		goto L29
	} else {
		goto L30
	}
L25:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 518, 1))))
	if v78 != 0 {
		v90 = v71
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 552, 4)))
	if int32(5) < v79 {
		v90 = v71
		goto L24
	} else {
		goto L27
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 392, 4))) = v71
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 344, 4)))
	v86 = m.T0[v85].(func(*base.Module, int32, int32, int32) int32)(m, v69, int32(7), v71)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L16
	} else {
		goto L28
	}
L28:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 572, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4))) = v88
	v90 = v88
	goto L24
L29:
	;
	v96 = int32(1)
	v107 = (base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v94-v96))%64))^int32(-1))<<(uint(v96)%32) | v96
	goto L31
L30:
	;
	v107 = int32(0)
	goto L31
L31:
	;
	v108 = F__ZN7handler21ha_index_read_idx_mapEPhjPKhj16ha_rkey_function(m, v69, v92, v90, v93, v107)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L16
	} else {
		goto L32
	}
L32:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 392, 4)))
	if base.Ui32(v110) <= base.Ui32(int32(63)) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 392, 4))) = int32(64)
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 340, 4)))
	v118 = m.T0[v117].(func(*base.Module, int32, int32) int32)(m, v69, int32(8))
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L16
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	if v108 != 0 {
		v159 = v108
		goto L2
	} else {
		goto L37
	}
L36:
	;
	goto L35
L37:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 424, 4)))
	if v121 == int32(0) {
		goto L4
	} else {
		goto L38
	}
L38:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
	base.MemoryCopy(m, v124, v125, v121)
	goto L4
L39:
	;
	v129 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 472, 4))) = v129
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 424, 4)))
	if v132 == v129 {
		goto L4
	} else {
		goto L40
	}
L40:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4)))
	base.MemoryCopy(m, v135, v136, v132)
	goto L4
L41:
	;
	v152 = int32(-1)
	goto L43
L42:
	;
	v152 = v147
	goto L43
L43:
	;
	v203 = v152
	goto L1
L44:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 424, 4)))
	if v183 != 0 {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	if v174 == int32(0) {
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 188, 4)))
	base.MemoryFill(m, v179, int32(255), v174)
	goto L44
L47:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 288, 4)))
	base.MemoryCopy(m, v184, v185, v183)
	goto L49
L48:
	;
	goto L49
L49:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 576, 4)))
	if v188 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	switch v159 - int32(120) {
	case 0, 17:
		v203 = int32(-1)
		goto L1
	default:
		goto L53
	}
L51:
	;
	if v188 == int32(0) {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 188, 4)))
	base.MemoryFill(m, v193, int32(255), v188)
	goto L50
L53:
	;
	v199 = F__Z12report_errorP5TABLEi(m, v10, v159)
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L16
	} else {
		goto L54
	}
L54:
	;
	return v199
}
func F__ZL15maxmin_in_rangebP5FieldP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int64
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	v4 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 112, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v8 == int32(11) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v18 = l2 + int32(132)
	goto L6
L4:
	;
	goto L5
L5:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 236, 4)))
	v35 = m.T0[v34].(func(*base.Module, int32) int64)(m, l2)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L1
	} else {
		goto L14
	}
L6:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	if v22 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	return int32(1)
L8:
	;
	return int32(0)
L9:
	;
	goto L10
L10:
	;
	v27 = F__ZL15maxmin_in_rangebP5FieldP4Item(m, l0, l1, v22)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	if v27 == int32(0) {
		v18 = v21
		goto L6
	} else {
		goto L12
	}
L12:
	;
	goto L7
L13:
	;
	return v66
L14:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 440, 8)))
	if v35 != v38 {
		v66 = v4
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 872, 4)))
	v43 = m.T0[v42].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L1
	} else {
		goto L19
	}
L16:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 172, 4)))
	v61 = m.T0[v60].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L1
	} else {
		goto L22
	}
L17:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 284, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, v50)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L1
	} else {
		goto L20
	}
L18:
	;
	v48 = int32(0)
	goto L17
L19:
	;
	switch v43 - int32(4) {
	case 0, 1:
		goto L18
	case 2, 3:
		v48 = int32(1)
		goto L17
	default:
		v66 = v4
		goto L13
	case 11:
		goto L16
	}
L20:
	;
	if l0 == v53^v48 {
		v66 = v4
		goto L13
	} else {
		goto L21
	}
L21:
	;
	goto L16
L22:
	;
	v66 = v61 ^ int32(1)
	goto L13
}
func F__ZL15read_gtid_stateP19binlog_chunk_readerP21rpl_binlog_state_basePy(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int64
	_ = v61
	var v64 int32
	_ = v64
	var v82 int32
	_ = v82
	var v92 int64
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v102 int64
	_ = v102
	var v104 int32
	_ = v104
	var v113 int32
	_ = v113
	var v114 int64
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int64
	_ = v132
	var v135 int32
	_ = v135
	var v153 int32
	_ = v153
	var v163 int64
	_ = v163
	var v167 int64
	_ = v167
	var v169 int32
	_ = v169
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int64
	_ = v183
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v221 int32
	_ = v221
	var v222 int64
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v240 int64
	_ = v240
	var v243 int32
	_ = v243
	var v261 int32
	_ = v261
	var v271 int64
	_ = v271
	var v275 int64
	_ = v275
	var v277 int32
	_ = v277
	var v291 int32
	_ = v291
	var v292 int64
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v310 int64
	_ = v310
	var v313 int32
	_ = v313
	var v331 int32
	_ = v331
	var v341 int64
	_ = v341
	var v345 int64
	_ = v345
	var v347 int32
	_ = v347
	var v361 int32
	_ = v361
	var v362 int64
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v380 int64
	_ = v380
	var v383 int32
	_ = v383
	var v401 int32
	_ = v401
	var v411 int64
	_ = v411
	var v415 int64
	_ = v415
	var v417 int32
	_ = v417
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v436 int32
	_ = v436
	var v458 int32
	_ = v458
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(304)
	m.G0 = v12
	goto L1
L1:
	;
	v18 = F__ZN19binlog_chunk_reader9read_dataEPhib(m, l0, v12+int32(48), int32(256), int32(1))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v458 = m.ExcPending
	if v458 != 0 {
		goto L59
	} else {
		goto L60
	}
L4:
	;
	if v18 < int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	m.G0 = v12 + int32(304)
	return v436
L6:
	;
	v436 = int32(-1)
	goto L5
L7:
	;
	goto L8
L8:
	;
	if v18 == int32(0) {
		v436 = v4
		goto L5
	} else {
		goto L9
	}
L9:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
	if v25&int32(63) != int32(2) {
		v436 = v4
		goto L5
	} else {
		goto L10
	}
L10:
	;
	v31 = v12 + int32(32)
	v33 = v12 + int32(48)
	v42 = v33 & int32(-8)
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 8)))
	v44 = int32(7)
	v45 = v33 & v44
	v46 = int32(3)
	v47 = v45 << (uint(v46) % 32)
	v52 = base.I32_wrap_i64(int64(base.Ui64(v43)>>(uint(base.I64_extend_i32_u(v47))%64))) & v44
	v54 = v52 + int32(1)
	v57 = int32(base.Ui32(v54)>>(uint(v46)%32)) + v54
	v58 = v57 + v45
	if base.Ui32(int32(9)) <= base.Ui32(v58) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v96 = int32(-1)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
	v100 = v12 + int32(48) + v18
	if base.Ui32(v100) < base.Ui32(v97) {
		v436 = v96
		goto L5
	} else {
		goto L16
	}
L12:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8))) = v92
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4))) = v33 + v57
	goto L11
L13:
	;
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 8)))
	v64 = int32(3)
	v92 = v61&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(128)-v58<<(uint(v64)%32)))%64))<<(uint(base.I64_extend_i32_u(int32(61)-v47))%64) | int64(base.Ui64(v43)>>(uint(base.I64_extend_i32_u(v47|v64))%64))
	goto L12
L14:
	;
	goto L15
L15:
	;
	v82 = int32(3)
	v92 = int64(base.Ui64(int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(56)-(v45+v52)<<(uint(v82)%32)))%64))&v43) >> (uint(base.I64_extend_i32_u(v47|v82)) % 64))
	goto L12
L16:
	;
	v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8)))
	v104 = v12 + int32(16)
	v113 = v97 & int32(-8)
	v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8)))
	v115 = int32(7)
	v116 = v97 & v115
	v117 = int32(3)
	v118 = v116 << (uint(v117) % 32)
	v123 = base.I32_wrap_i64(int64(base.Ui64(v114)>>(uint(base.I64_extend_i32_u(v118))%64))) & v115
	v125 = v123 + int32(1)
	v128 = int32(base.Ui32(v125)>>(uint(v117)%32)) + v125
	v129 = v128 + v116
	if base.Ui32(int32(9)) <= base.Ui32(v129) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8))) = v167
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v169
	if base.Ui32(v100) < base.Ui32(v169) {
		v436 = v96
		goto L5
	} else {
		goto L22
	}
L18:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 8))) = v163
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 8, 4))) = v97 + v128
	goto L17
L19:
	;
	v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 8)))
	v135 = int32(3)
	v163 = v132&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(128)-v129<<(uint(v135)%32)))%64))<<(uint(base.I64_extend_i32_u(int32(61)-v118))%64) | int64(base.Ui64(v114)>>(uint(base.I64_extend_i32_u(v118|v135))%64))
	goto L18
L20:
	;
	goto L21
L21:
	;
	v153 = int32(3)
	v163 = int64(base.Ui64(int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(56)-(v116+v123)<<(uint(v153)%32)))%64))&v114) >> (uint(base.I64_extend_i32_u(v118|v153)) % 64))
	goto L18
L22:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v167 - int64(1)
	v179 = v169
	v180 = v100
	v183 = v102
	goto L23
L23:
	;
	if v183 == int64(0) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v436 = v96
	goto L5
L25:
	;
	v436 = int32(1)
	goto L5
L26:
	;
	goto L27
L27:
	;
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 34, 1))))
	if v187 != int32(1) {
		v210 = v179
		v211 = v180
		goto L28
	} else {
		goto L29
	}
L28:
	;
	if base.Ui32(v211) <= base.Ui32(v210) {
		v436 = v96
		goto L5
	} else {
		goto L36
	}
L29:
	;
	v190 = v180 - v179
	if int32(26) < v190 {
		v210 = v179
		v211 = v180
		goto L28
	} else {
		goto L30
	}
L30:
	;
	if v190 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	base.MemoryCopy(m, v12+int32(48), v179, v190)
	goto L33
L32:
	;
	goto L33
L33:
	;
	v198 = v12 + int32(48) + v190
	v202 = F__ZN19binlog_chunk_reader9read_dataEPhib(m, l0, v198, int32(256)-v190, int32(1))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L3
	} else {
		goto L34
	}
L34:
	;
	if v202 < int32(0) {
		v436 = v96
		goto L5
	} else {
		goto L35
	}
L35:
	;
	v210 = v12 + int32(48)
	v211 = v198 + v202
	goto L28
L36:
	;
	v221 = v210 & int32(-8)
	v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 8)))
	v223 = int32(7)
	v224 = v210 & v223
	v225 = int32(3)
	v226 = v224 << (uint(v225) % 32)
	v231 = base.I32_wrap_i64(int64(base.Ui64(v222)>>(uint(base.I64_extend_i32_u(v226))%64))) & v223
	v233 = v231 + int32(1)
	v236 = int32(base.Ui32(v233)>>(uint(v225)%32)) + v233
	v237 = v236 + v224
	if base.Ui32(int32(9)) <= base.Ui32(v237) {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8))) = v275
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v277
	if base.Ui64(int64(4294967295)) < base.Ui64(v275) {
		v436 = v96
		goto L5
	} else {
		goto L42
	}
L38:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v271
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v210 + v236
	goto L37
L39:
	;
	v240 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 8, 8)))
	v243 = int32(3)
	v271 = v240&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(128)-v237<<(uint(v243)%32)))%64))<<(uint(base.I64_extend_i32_u(int32(61)-v226))%64) | int64(base.Ui64(v222)>>(uint(base.I64_extend_i32_u(v226|v243))%64))
	goto L38
L40:
	;
	goto L41
L41:
	;
	v261 = int32(3)
	v271 = int64(base.Ui64(int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(56)-(v224+v231)<<(uint(v261)%32)))%64))&v222) >> (uint(base.I64_extend_i32_u(v226|v261)) % 64))
	goto L38
L42:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = uint32(v275)
	if base.Ui32(v211) <= base.Ui32(v277) {
		v436 = v96
		goto L5
	} else {
		goto L43
	}
L43:
	;
	v291 = v277 & int32(-8)
	v292 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 8)))
	v293 = int32(7)
	v294 = v277 & v293
	v295 = int32(3)
	v296 = v294 << (uint(v295) % 32)
	v301 = base.I32_wrap_i64(int64(base.Ui64(v292)>>(uint(base.I64_extend_i32_u(v296))%64))) & v293
	v303 = v301 + int32(1)
	v306 = int32(base.Ui32(v303)>>(uint(v295)%32)) + v303
	v307 = v306 + v294
	if base.Ui32(int32(9)) <= base.Ui32(v307) {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	v345 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8))) = v345
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v347
	if base.Ui64(int64(4294967295)) < base.Ui64(v345) {
		v436 = v96
		goto L5
	} else {
		goto L49
	}
L45:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v341
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v277 + v306
	goto L44
L46:
	;
	v310 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 8, 8)))
	v313 = int32(3)
	v341 = v310&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(128)-v307<<(uint(v313)%32)))%64))<<(uint(base.I64_extend_i32_u(int32(61)-v296))%64) | int64(base.Ui64(v292)>>(uint(base.I64_extend_i32_u(v296|v313))%64))
	goto L45
L47:
	;
	goto L48
L48:
	;
	v331 = int32(3)
	v341 = int64(base.Ui64(int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(56)-(v294+v301)<<(uint(v331)%32)))%64))&v292) >> (uint(base.I64_extend_i32_u(v296|v331)) % 64))
	goto L45
L49:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = uint32(v345)
	if base.Ui32(v211) <= base.Ui32(v347) {
		v436 = v96
		goto L5
	} else {
		goto L50
	}
L50:
	;
	v361 = v347 & int32(-8)
	v362 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 8)))
	v363 = int32(7)
	v364 = v347 & v363
	v365 = int32(3)
	v366 = v364 << (uint(v365) % 32)
	v371 = base.I32_wrap_i64(int64(base.Ui64(v362)>>(uint(base.I64_extend_i32_u(v366))%64))) & v363
	v373 = v371 + int32(1)
	v376 = int32(base.Ui32(v373)>>(uint(v365)%32)) + v373
	v377 = v376 + v364
	if base.Ui32(int32(9)) <= base.Ui32(v377) {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	v415 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8))) = v415
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v417
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8))) = v415
	if base.Ui32(v211) < base.Ui32(v417) {
		v436 = v96
		goto L5
	} else {
		goto L56
	}
L52:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v411
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v347 + v376
	goto L51
L53:
	;
	v380 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 8, 8)))
	v383 = int32(3)
	v411 = v380&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(128)-v377<<(uint(v383)%32)))%64))<<(uint(base.I64_extend_i32_u(int32(61)-v366))%64) | int64(base.Ui64(v362)>>(uint(base.I64_extend_i32_u(v366|v383))%64))
	goto L52
L54:
	;
	goto L55
L55:
	;
	v401 = int32(3)
	v411 = int64(base.Ui64(int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(56)-(v364+v371)<<(uint(v401)%32)))%64))&v362) >> (uint(base.I64_extend_i32_u(v366|v401)) % 64))
	goto L52
L56:
	;
	v423 = F__ZN21rpl_binlog_state_base13update_nolockEPK8rpl_gtid(m, l1, v12+int32(16))
	mBase = m.M
	v424 = m.ExcPending
	if v424 != 0 {
		goto L3
	} else {
		goto L57
	}
L57:
	;
	if v423 == int32(0) {
		v179 = v417
		v180 = v211
		v183 = v183 - int64(1)
		goto L23
	} else {
		goto L58
	}
L58:
	;
	goto L24
L59:
	;
	return int32(0)
L60:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL15send_user_statsP3THDP7st_hashP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int64
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 float64
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 float64
	_ = v77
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
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int64
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int64
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int64
	_ = v118
	var v120 int32
	_ = v120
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
	var v126 int64
	_ = v126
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
	var v133 int32
	_ = v133
	var v134 int64
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int64
	_ = v142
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
	var v149 int32
	_ = v149
	var v150 int64
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int64
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int64
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int64
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int64
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int64
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int64
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int64
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int64
	_ = v214
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int64
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int64
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int64
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int64
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	v4 = int32(0)
	v8 = F___pthread_mutex_lock(m, int32(27404380))
	mBase = m.M
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v9 == v4 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v13 = F___pthread_mutex_unlock(m, int32(27404380))
	mBase = m.M
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v21 = v4
	goto L5
L4:
	;
	v263 = F___pthread_mutex_unlock(m, int32(27404380))
	mBase = m.M
	return int32(1)
L5:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v21) < base.Ui32(v23) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v259 = F___pthread_mutex_unlock(m, int32(27404380))
	mBase = m.M
	return int32(0)
L7:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 772, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 48, 4)))
	v38 = m.T0[v37].(func(*base.Module, int32, int32, int32, int32) int32)(m, v32, v30, v33, v35)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v21*int32(12))), 8, 4)))
	v30 = v29
	goto L10
L9:
	;
	v30 = int32(0)
	goto L10
L10:
	;
	goto L7
L11:
	;
	return int32(0)
L12:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	v44 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 776, 4))))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 72, 4)))
	v48 = m.T0[v47].(func(*base.Module, int32, int64, int32) int32)(m, v43, v44, int32(1))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
	v52 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 784, 4))))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 72, 4)))
	v56 = m.T0[v55].(func(*base.Module, int32, int64, int32) int32)(m, v51, v52, int32(1))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4)))
	v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 792, 8)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 72, 4)))
	v64 = m.T0[v63].(func(*base.Module, int32, int64, int32) int32)(m, v59, v60, int32(1))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L11
	} else {
		goto L15
	}
L15:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 4)))
	v68 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 984, 8)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 68, 4)))
	v73 = m.T0[v72].(func(*base.Module, int32, float64) int32)(m, v67, base.F64_div(v68, float64(1e+06)))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L11
	} else {
		goto L16
	}
L16:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 20, 4)))
	v77 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 992, 8)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 68, 4)))
	v82 = m.T0[v81].(func(*base.Module, int32, float64) int32)(m, v76, base.F64_div(v77, float64(1e+06)))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L11
	} else {
		goto L17
	}
L17:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 24, 4)))
	v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 880, 8)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 72, 4)))
	v90 = m.T0[v89].(func(*base.Module, int32, int64, int32) int32)(m, v85, v86, int32(1))
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L11
	} else {
		goto L18
	}
L18:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 28, 4)))
	v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 888, 8)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 72, 4)))
	v98 = m.T0[v97].(func(*base.Module, int32, int64, int32) int32)(m, v93, v94, int32(1))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L11
	} else {
		goto L19
	}
L19:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 32, 4)))
	v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 896, 8)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 72, 4)))
	v106 = m.T0[v105].(func(*base.Module, int32, int64, int32) int32)(m, v101, v102, int32(1))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L11
	} else {
		goto L20
	}
L20:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 36, 4)))
	v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 816, 8)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 72, 4)))
	v114 = m.T0[v113].(func(*base.Module, int32, int64, int32) int32)(m, v109, v110, int32(1))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L11
	} else {
		goto L21
	}
L21:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 40, 4)))
	v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 872, 8)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 72, 4)))
	v122 = m.T0[v121].(func(*base.Module, int32, int64, int32) int32)(m, v117, v118, int32(1))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L11
	} else {
		goto L22
	}
L22:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 44, 4)))
	v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 848, 8)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 72, 4)))
	v130 = m.T0[v129].(func(*base.Module, int32, int64, int32) int32)(m, v125, v126, int32(1))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L11
	} else {
		goto L23
	}
L23:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 48, 4)))
	v134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 840, 8)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 72, 4)))
	v138 = m.T0[v137].(func(*base.Module, int32, int64, int32) int32)(m, v133, v134, int32(1))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L11
	} else {
		goto L24
	}
L24:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 52, 4)))
	v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 832, 8)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 72, 4)))
	v146 = m.T0[v145].(func(*base.Module, int32, int64, int32) int32)(m, v141, v142, int32(1))
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L11
	} else {
		goto L25
	}
L25:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 56, 4)))
	v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 800, 8)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 72, 4)))
	v154 = m.T0[v153].(func(*base.Module, int32, int64, int32) int32)(m, v149, v150, int32(1))
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L11
	} else {
		goto L26
	}
L26:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 60, 4)))
	v158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 808, 8)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 72, 4)))
	v162 = m.T0[v161].(func(*base.Module, int32, int64, int32) int32)(m, v157, v158, int32(1))
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L11
	} else {
		goto L27
	}
L27:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 64, 4)))
	v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 904, 8)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 72, 4)))
	v170 = m.T0[v169].(func(*base.Module, int32, int64, int32) int32)(m, v165, v166, int32(1))
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L11
	} else {
		goto L28
	}
L28:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 68, 4)))
	v174 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 912, 8)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 72, 4)))
	v178 = m.T0[v177].(func(*base.Module, int32, int64, int32) int32)(m, v173, v174, int32(1))
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L11
	} else {
		goto L29
	}
L29:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 72, 4)))
	v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 920, 8)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 72, 4)))
	v186 = m.T0[v185].(func(*base.Module, int32, int64, int32) int32)(m, v181, v182, int32(1))
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L11
	} else {
		goto L30
	}
L30:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 76, 4)))
	v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 928, 8)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 72, 4)))
	v194 = m.T0[v193].(func(*base.Module, int32, int64, int32) int32)(m, v189, v190, int32(1))
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L11
	} else {
		goto L31
	}
L31:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 80, 4)))
	v198 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 936, 8)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 72, 4)))
	v202 = m.T0[v201].(func(*base.Module, int32, int64, int32) int32)(m, v197, v198, int32(1))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L11
	} else {
		goto L32
	}
L32:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 84, 4)))
	v206 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 944, 8)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 72, 4)))
	v210 = m.T0[v209].(func(*base.Module, int32, int64, int32) int32)(m, v205, v206, int32(1))
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L11
	} else {
		goto L33
	}
L33:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 88, 4)))
	v214 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 952, 8)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 72, 4)))
	v218 = m.T0[v217].(func(*base.Module, int32, int64, int32) int32)(m, v213, v214, int32(1))
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L11
	} else {
		goto L34
	}
L34:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 92, 4)))
	v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 968, 8)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 72, 4)))
	v226 = m.T0[v225].(func(*base.Module, int32, int64, int32) int32)(m, v221, v222, int32(1))
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L11
	} else {
		goto L35
	}
L35:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 96, 4)))
	v230 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 976, 8)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 72, 4)))
	v234 = m.T0[v233].(func(*base.Module, int32, int64, int32) int32)(m, v229, v230, int32(1))
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L11
	} else {
		goto L36
	}
L36:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 100, 4)))
	v238 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 780, 4))))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 72, 4)))
	v242 = m.T0[v241].(func(*base.Module, int32, int64, int32) int32)(m, v237, v238, int32(1))
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L11
	} else {
		goto L37
	}
L37:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 104, 4)))
	v246 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 960, 8)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 72, 4)))
	v250 = m.T0[v249].(func(*base.Module, int32, int64, int32) int32)(m, v245, v246, int32(1))
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L11
	} else {
		goto L38
	}
L38:
	;
	v252 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, l2)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L11
	} else {
		goto L39
	}
L39:
	;
	if v252 != 0 {
		goto L4
	} else {
		goto L40
	}
L40:
	;
	v255 = v21 + int32(1)
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v255) < base.Ui32(v256) {
		v21 = v255
		goto L5
	} else {
		goto L41
	}
L41:
	;
	goto L6
}
func F__ZL15xdes_get_offsetPKh(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	if base.Ui32(int32(14)) <= base.Ui32(v6) {
		v10 = int32(64)
	} else {
		v10 = int32(base.Ui32(int32(1048576)) >> (uint(v6) % 32))
	}
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v15 = (int32(0) - v13) & l0
	v27 = base.I32_div_u_s(l0-v15-int32(150), int32(base.Ui32(v10<<(uint(int32(1))%32)+int32(6))>>(uint(int32(3))%32))+int32(24))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	v35 = int32(8)
	return v10*v27 + (int32(base.Ui32((v29^base.I32_rotr(v29, int32(16)))&int32(-16711936))>>(uint(v35)%32)) ^ base.I32_rotr(v29, v35))
}

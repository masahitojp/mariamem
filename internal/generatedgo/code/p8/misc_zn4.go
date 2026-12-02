package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN48Lex_extended_charset_extended_collation_attrs_st21merge_charset_defaultEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v2 == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(1)
	} else {
	}
	v7 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v7)
	return int32(0)
}
func F__ZN4Item11register_inEP3THD(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l0
	return
}
func F__ZN4Item14add_key_fieldsEP4JOINPP9KEY_FIELDPjyPP14SARGABLE_PARAM(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) {
	return
}
func F__ZN4Item15make_send_fieldEP3THDP10Send_field(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v12 int64
	_ = v12
	var v17 int64
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 92, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 8))) = v12
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 8))) = v12
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 8))) = v12
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 8))) = v12
		v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 8))) = v17
		v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 92, 4)))
		v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 168, 4)))
			v26 = m.T0[v25].(func(*base.Module, int32, int32) int32)(m, v22, l0)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v9
				v36 = int32(1)
				v38 = v28<<(uint(int32(3))%32)&int32(128) | (v19^int32(-1))&v36
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4))) = v38
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4))) = v40
				v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))) = uint16(v42)
				v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
				if v44 == v36 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4))) = v38 | int32(32)
				} else {
				}
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 48, 4)))
				v54 = m.T0[v53].(func(*base.Module, int32, int32, int32) int32)(m, v9, l2+int32(4), l0)
				mBase = m.M
				v55 = m.ExcPending
				if v55 != 0 {
					return
				} else {
					return
				}
			}
		}
	}
}
func F__ZN4Item15split_sum_func2EP3THD20Bounds_checked_arrayIPS_ER4ListIS_EPS3_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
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
	var v34 int32
	_ = v34
	var v39 int64
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int64
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int64
	_ = v103
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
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
	var v124 int32
	_ = v124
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
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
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
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 112, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v13 + int32(32)
	return
L2:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 396, 4)))
	v132 = m.T0[v131].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L3
	} else {
		goto L44
	}
L3:
	;
	return
L4:
	;
	if v17 == int32(2) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	if l5&int32(1) == int32(0) {
		goto L2
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 112, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L3
	} else {
		goto L11
	}
L8:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	if v25 == int32(0) {
		goto L2
	} else {
		goto L9
	}
L9:
	;
	goto L1
L10:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 112, 4)))
	v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L3
	} else {
		goto L19
	}
L11:
	;
	if v30 != int32(3) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 1))))
	if v34&int32(2) == int32(0) {
		goto L10
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8))) = v39
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 328, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = v39
	m.T0[v42].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l1, v13, l3, l5)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L3
	} else {
		goto L16
	}
L15:
	;
	goto L14
L16:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 112, 4)))
	v48 = m.T0[v47].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L3
	} else {
		goto L17
	}
L17:
	;
	if v48 != int32(1) {
		goto L2
	} else {
		goto L18
	}
L18:
	;
	goto L1
L19:
	;
	if v54 == int32(1) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 872, 4)))
	v60 = m.T0[v59].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L3
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))))
	if v64&int32(8) != 0 {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	if v60 == int32(56) {
		goto L2
	} else {
		goto L24
	}
L24:
	;
	goto L22
L25:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 236, 4)))
	v103 = m.T0[v102].(func(*base.Module, int32) int64)(m, l0)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L3
	} else {
		goto L36
	}
L26:
	;
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8))) = v92
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 328, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v92
	m.T0[v95].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l1, v13+int32(8), l3, l5)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L3
	} else {
		goto L35
	}
L27:
	;
	if l5&int32(2)|v64&int32(32) == int32(0) {
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 112, 4)))
	v76 = m.T0[v75].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L3
	} else {
		goto L29
	}
L29:
	;
	if v76 != int32(1) {
		goto L25
	} else {
		goto L30
	}
L30:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 872, 4)))
	v82 = m.T0[v81].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L3
	} else {
		goto L31
	}
L31:
	;
	if v82 == int32(19) {
		goto L26
	} else {
		goto L32
	}
L32:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 872, 4)))
	v88 = m.T0[v87].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L3
	} else {
		goto L33
	}
L33:
	;
	if v88 != int32(42) {
		goto L25
	} else {
		goto L34
	}
L34:
	;
	goto L26
L35:
	;
	goto L1
L36:
	;
	if v103&int64(-2305843009213693953) == int64(0) {
		goto L1
	} else {
		goto L37
	}
L37:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 112, 4)))
	v111 = m.T0[v110].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L3
	} else {
		goto L38
	}
L38:
	;
	if v111 != int32(12) {
		goto L2
	} else {
		goto L39
	}
L39:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 856, 4)))
	v117 = m.T0[v116].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L3
	} else {
		goto L40
	}
L40:
	;
	if v117 == int32(2) {
		goto L2
	} else {
		goto L41
	}
L41:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 856, 4)))
	v123 = m.T0[v122].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L3
	} else {
		goto L42
	}
L42:
	;
	if v123 != int32(1) {
		goto L1
	} else {
		goto L43
	}
L43:
	;
	goto L2
L44:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v137 = v134 + v129<<(uint(int32(2))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4))) = v132
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 112, 4)))
	v141 = m.T0[v140].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L3
	} else {
		goto L45
	}
L45:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v141 == int32(3) {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 112, 4)))
	v195 = m.T0[v194].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L3
	} else {
		goto L65
	}
L47:
	;
	if v147 == int32(0) {
		goto L1
	} else {
		goto L63
	}
L48:
	;
	goto L51
L49:
	;
	goto L50
L50:
	;
	goto L56
L51:
	;
	v147 = F_alloc_root(m, v143, int32(160))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L3
	} else {
		goto L55
	}
L54:
	;
	goto L47
L55:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L56:
	;
	v156 = F_alloc_root(m, v143, int32(160))
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	if v156 == int32(0) {
		goto L1
	} else {
		goto L61
	}
L58:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L3
	} else {
		goto L60
	}
L59:
	;
	goto L57
L60:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L61:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 2320, 4)))
	v174 = F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b(m, v156, l1, v167+int32(44), v137, int32(16784344), l0+int32(52), int32(0))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L3
	} else {
		goto L62
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4))) = int32(16315388)
	v192 = v174
	goto L46
L63:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 2320, 4)))
	v188 = F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b(m, v147, l1, v181+int32(44), v137, int32(16784344), l0+int32(52), int32(0))
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L3
	} else {
		goto L64
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = int32(16288844)
	v192 = v188
	goto L46
L65:
	;
	if v195 == int32(2) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 141, 1))))
	if v201 != v202 {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	goto L68
L68:
	;
	goto L72
L69:
	;
	v204 = v199
	goto L71
L70:
	;
	v204 = int32(0)
	goto L71
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 140, 4))) = v204
	goto L68
L72:
	;
	v206 = m.G1
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206+int32(372))), 0, 4)))
	goto L75
L73:
	;
	if v211 != 0 {
		goto L78
	} else {
		goto L79
	}
L74:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L3
	} else {
		goto L77
	}
L75:
	;
	v211 = F_thd_alloc(m, v209, int32(8))
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L74
	} else {
		goto L76
	}
L76:
	;
	goto L73
L77:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L78:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 4, 4))) = v132
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4))) = v219
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if l3 == v222 {
		goto L81
	} else {
		goto L82
	}
L79:
	;
	goto L80
L80:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 12, 4)))
	if v232 != int32(3) {
		goto L84
	} else {
		goto L85
	}
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v211
	goto L83
L82:
	;
	goto L83
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v211
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v226 + int32(1)
	goto L80
L84:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, l1+int32(184), l4, v237, v238)
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L3
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v192
	goto L1
L87:
	;
	goto L86
}
func F__ZN4Item16val_int_endpointEbPb(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	return int64(0)
}
func F__ZN4Item17make_odbc_literalEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return l0
}
func F__ZN4Item18save_date_in_fieldEP5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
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
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	v6 = m.G0
	v8 = v6 - int32(48)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1880, 4)))
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1884, 1))))
	if v19&int32(4) != 0 {
		v22 = int32(64)
	} else {
		v22 = int32(32)
	}
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 332, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v11, v8+int32(12), v14&int32(58720256)|v22)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		return int32(0)
	} else {
		if v26 != 0 {
			v30 = F__Z34set_field_to_null_with_conversionsP5Fieldb(m, l1, l2)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				v47 = v30
				m.G0 = v8 + int32(48)
				return v47
			}
		} else {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			if v32 != 0 {
				v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
				v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 102, 1))))
				v37 = v33 & (v34 ^ int32(-1))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v37)
			} else {
			}
			v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 80, 4)))
			v44 = m.T0[v43].(func(*base.Module, int32, int32, int32) int32)(m, l1, v8+int32(12), v41)
			mBase = m.M
			v45 = m.ExcPending
			if v45 != 0 {
				return int32(0)
			} else {
				v47 = v44
				m.G0 = v8 + int32(48)
				return v47
			}
		}
	}
}
func F__ZN4Item19build_pushable_condEP3THDMS_FbPhES2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v77 int64
	_ = v77
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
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
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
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
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v138 int32
	_ = v138
	var v145, v145__h uint64
	_, _ = v145, v145__h
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v161 int64
	_ = v161
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v180 int64
	_ = v180
	var v182 int32
	_ = v182
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v205 int64
	_ = v205
	var v210 int64
	_ = v210
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v361 int64
	_ = v361
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v392 int32
	_ = v392
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v437 int32
	_ = v437
	v5 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(48)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v22 == int32(1) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 872, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L1
	} else {
		goto L6
	}
L4:
	;
	v34 = v5
	goto L5
L5:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 248, 4)))
	v37 = m.T0[v36].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L1
	} else {
		goto L9
	}
L6:
	;
	v34 = base.B2i32(v30 == int32(17))
	goto L5
L7:
	;
	m.G0 = v15 + int32(48)
	return v437
L8:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 112, 4)))
	v47 = m.T0[v46].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L1
	} else {
		goto L15
	}
L9:
	;
	if v37 != 0 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))))
	if v39&int32(960) != int32(64) {
		goto L8
	} else {
		goto L11
	}
L11:
	;
	v437 = int32(0)
	goto L7
L12:
	;
	v293 = base.B2i32(v53 == int32(12))
	v296 = l0 + int32(132)
	v303 = v5
	goto L80
L13:
	;
	if v59 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L14:
	;
	goto L67
L15:
	;
	if v47 == int32(11) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 872, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L1
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	if v34 != 0 {
		goto L29
	} else {
		goto L30
	}
L19:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v53 != int32(12) {
		goto L14
	} else {
		goto L20
	}
L20:
	;
	goto L21
L21:
	;
	v59 = F_alloc_root(m, v55, int32(176))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L1
	} else {
		goto L25
	}
L24:
	;
	goto L13
L25:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L26:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 44, 4)))
	v247 = m.T0[v246].(func(*base.Module, int32, int32, int32) int32)(m, v240, l1, v15+int32(28))
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L1
	} else {
		goto L63
	}
L27:
	;
	if v93 == int32(0) {
		v437 = v69
		goto L7
	} else {
		goto L50
	}
L28:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4))) = v120
	if v120 == int32(0) {
		v437 = v69
		goto L7
	} else {
		goto L49
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4))) = int32(18584248)
	v69 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4))) = v69
	v73 = v15 + int32(36)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4))) = v73
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4))) = v18
	v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 8))) = v77
	v84 = F__ZN10Item_equal26create_pushable_equalitiesEP3THDP4ListI4ItemEMS3_FbPhES6_b(m, l0, l1, v73, v15+int32(16), l3, int32(1))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L1
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 248, 4)))
	v103 = m.T0[v102].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L1
	} else {
		goto L42
	}
L32:
	;
	if v84 != 0 {
		v437 = v69
		goto L7
	} else {
		goto L33
	}
L33:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
	if v86 == int32(0) {
		v437 = v69
		goto L7
	} else {
		goto L34
	}
L34:
	;
	if v86 == int32(1) {
		goto L28
	} else {
		goto L35
	}
L35:
	;
	goto L36
L36:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v93 = F_alloc_root(m, v91, int32(176))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L1
	} else {
		goto L40
	}
L39:
	;
	goto L27
L40:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L41:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 1))))
	if v111&int32(8) != 0 {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	if v103 != 0 {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))))
	if v105&int32(960) != int32(64) {
		goto L41
	} else {
		goto L44
	}
L44:
	;
	v437 = int32(0)
	goto L7
L45:
	;
	v437 = int32(0)
	goto L7
L46:
	;
	goto L47
L47:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 852, 4)))
	v117 = m.T0[v116].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L1
	} else {
		goto L48
	}
L48:
	;
	v437 = v117
	goto L7
L49:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	v240 = v120
	v241 = v124
	goto L26
L50:
	;
	v128 = v15 + int32(36)
	v129 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4))) = v129
	v131 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 10, 1))) = uint8(v131)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 2))) = uint16(v131)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4))) = v131
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = int32(16258368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 16, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 28, 4))) = v129
	v145, v145__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v93, int32(32), v145, v145__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 48, 2))) = uint16(v131)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 68, 8))) = int64(-72057594037927932)
	v152 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 76, 1))) = uint8(v152)
	if v138&int32(4096) != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v158 = int32(223)
	goto L53
L52:
	;
	v158 = int32(255)
	goto L53
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 20, 4))) = v158
	v161 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 60, 8))) = v161
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 52, 8))) = v161
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 24, 4))) = v164
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v93
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 2320, 4)))
	if v168 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v180 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 80, 8))) = v180
	v182 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 70, 2))) = uint16(v182)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = int32(16361128)
	v190 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 68, 2))))
	v192 = v190 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 68, 2))) = uint16(v192)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 120, 8))) = v180
	v196 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 112, 1))) = uint8(v196)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 104, 8))) = v180
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 96, 4))) = v182
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 128, 4))) = int32(16214972)
	v205 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = int32(16214072)
	v210 = v205 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v210)>>(uint(int64(32))%64))) != 0 {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 560, 4)))
	v172 = int32(1)
	if base.Ui32(v172) < base.Ui32(v171-v172) {
		goto L54
	} else {
		goto L56
	}
L56:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 512, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 512, 4))) = v176 + int32(1)
	goto L54
L57:
	;
	v215 = int32(-1)
	goto L59
L58:
	;
	v215 = base.I32_wrap_i64(v210)
	goto L59
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4))) = v215
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 140, 4))) = v217
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 132, 4))) = v219
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 4, 4)))
	if v217 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v224 = v221
	goto L62
L61:
	;
	v224 = v93 + int32(132)
	goto L62
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 136, 4))) = v224
	v226 = int32(16249480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = v226
	v228 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 168, 4))) = v228
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 128, 4))) = int32(16250380)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 160, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 156, 4))) = v228
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 164, 4))) = v93 + int32(160)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4))) = v93
	v240 = v93
	v241 = v226
	goto L26
L63:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4)))
	if v247 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v251 = int32(0)
	goto L66
L65:
	;
	v251 = v250
	goto L66
L66:
	;
	v437 = v251
	goto L7
L67:
	;
	v253 = F_alloc_root(m, v55, int32(152))
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	if v253 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L69:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L1
	} else {
		goto L71
	}
L70:
	;
	goto L68
L71:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L72:
	;
	v437 = int32(0)
	goto L7
L73:
	;
	goto L74
L74:
	;
	v264 = F__ZN9Item_condC2EP3THD(m, v253, l1)
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L1
	} else {
		goto L75
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 128, 4))) = int32(16251328)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4))) = int32(16250428)
	v289 = v264
	goto L12
L76:
	;
	v437 = int32(0)
	goto L7
L77:
	;
	goto L78
L78:
	;
	v273 = F__ZN9Item_condC2EP3THD(m, v59, l1)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L1
	} else {
		goto L79
	}
L79:
	;
	v275 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 168, 4))) = v275
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 128, 4))) = int32(16250380)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4))) = int32(16249480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 160, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 156, 4))) = v275
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 164, 4))) = v273 + int32(160)
	v289 = v273
	goto L12
L80:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 4, 4)))
	if v293 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L81:
	;
	v431 = int32(0)
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 4))) = v431
	v437 = v431
	goto L7
L82:
	;
	if v385 != 0 {
		goto L120
	} else {
		goto L121
	}
L83:
	;
	if v53 == int32(12) {
		v296 = v349
		goto L80
	} else {
		goto L119
	}
L84:
	;
	if v303&int32(1) != 0 {
		goto L112
	} else {
		goto L113
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4))) = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4))) = v18
	v361 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8))) = v361
	v365 = F__ZN4Item19build_pushable_condEP3THDMS_FbPhES2_(m, v347, l1, v15+int32(8), l3)
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L1
	} else {
		goto L100
	}
L86:
	;
	if v307 == int32(0) {
		goto L84
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	if v307 == int32(0) {
		goto L84
	} else {
		goto L93
	}
L89:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 248, 4)))
	v314 = m.T0[v313].(func(*base.Module, int32) int32)(m, v307)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L1
	} else {
		goto L90
	}
L90:
	;
	if v314 != 0 {
		v347 = v307
		v349 = v306
		goto L85
	} else {
		goto L91
	}
L91:
	;
	v316 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 72, 2))))
	if v316&int32(960) != int32(64) {
		v347 = v307
		v349 = v306
		goto L85
	} else {
		goto L92
	}
L92:
	;
	v437 = int32(0)
	goto L7
L93:
	;
	v324 = v307
	v326 = v306
	goto L94
L94:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 4)))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 248, 4)))
	v338 = m.T0[v337].(func(*base.Module, int32) int32)(m, v324)
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L1
	} else {
		goto L96
	}
L95:
	;
	goto L84
L96:
	;
	if v338 != 0 {
		v347 = v324
		v349 = v326
		goto L85
	} else {
		goto L97
	}
L97:
	;
	v340 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 72, 2))))
	if v340&int32(960) != int32(64) {
		v347 = v324
		v349 = v326
		goto L85
	} else {
		goto L98
	}
L98:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 4, 4)))
	if v346 != 0 {
		v324 = v346
		v326 = v345
		goto L94
	} else {
		goto L99
	}
L99:
	;
	goto L95
L100:
	;
	if v365 == int32(0) {
		goto L83
	} else {
		goto L101
	}
L101:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 4)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 112, 4)))
	v371 = m.T0[v370].(func(*base.Module, int32) int32)(m, v365)
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L1
	} else {
		goto L102
	}
L102:
	;
	if v371 == int32(11) {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 4)))
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 872, 4)))
	v377 = m.T0[v376].(func(*base.Module, int32) int32)(m, v365)
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L1
	} else {
		goto L106
	}
L104:
	;
	v382 = v303
	goto L105
L105:
	;
	goto L107
L106:
	;
	v382 = base.B2i32(v377 == int32(12)) | v303
	goto L105
L107:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v385 = F_alloc_root(m, v383, int32(8))
	mBase = m.M
	v386 = m.ExcPending
	if v386 != 0 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v392 = m.ExcPending
	if v392 != 0 {
		goto L1
	} else {
		goto L111
	}
L110:
	;
	goto L82
L111:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L112:
	;
	v407 = int32(0)
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 4)))
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 44, 4)))
	v411 = m.T0[v410].(func(*base.Module, int32, int32, int32) int32)(m, v289, l1, v407)
	mBase = m.M
	v412 = m.ExcPending
	if v412 != 0 {
		goto L1
	} else {
		goto L115
	}
L113:
	;
	goto L114
L114:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 140, 4)))
	switch v415 {
	case 0:
		v437 = int32(0)
		goto L7
	case 1:
		goto L118
	default:
		goto L117
	}
L115:
	;
	if v411 != 0 {
		v437 = v407
		goto L7
	} else {
		goto L116
	}
L116:
	;
	goto L114
L117:
	;
	v437 = v289
	goto L7
L118:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 132, 4)))
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 4, 4)))
	v437 = v417
	goto L7
L119:
	;
	v437 = int32(0)
	goto L7
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 4, 4))) = v365
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 4))) = int32(18584248)
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 4))) = v385
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 136, 4)))
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 136, 4))) = v425
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 140, 4))) = v427 + int32(1)
	v296 = v349
	v303 = v382
	goto L80
L121:
	;
	goto L122
L122:
	;
	goto L81
}
func F__ZN4Item20val_string_from_realEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 float64
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 128, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) float64)(m, l0)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v11 != 0 {
			v17 = int32(0)
			return v17
		} else {
			v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
			v15 = F__ZN6String18set_real_with_typeEdjPK15charset_info_st16my_gcvt_arg_type(m, l1, v7, v12, int32(18519836), int32(1))
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				v17 = l1
				return v17
			}
		}
	}
}
func F__ZN4Item22propagate_equal_fieldsEP3THDRKN12Value_source7ContextEP10COND_EQUAL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return l0
}
func F__ZN4Item23val_decimal_from_stringEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32, int32) int32)(m, l0, l0+int32(28))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		if v15 == int32(0) {
			v47 = int32(0)
			m.G0 = v9 + int32(32)
			return v47
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
			v28 = F__Z14str2my_decimaljPKcmPK15charset_info_stP10my_decimalPS0_(m, int32(22), v23, v24, v25, l1, v9+int32(16))
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v28
				v31 = int32(257)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 30, 2))) = uint16(v31)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 14, 2))) = uint16(v31)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 1))) = uint8(base.B2i32(base.Ui32(int32(1)) < base.Ui32(v28)))
				F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m(m, v9+int32(16), int32(0), v9+int32(14), int32(8762854), v25, v23, v24)
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					return int32(0)
				} else {
					v47 = l1
					m.G0 = v9 + int32(32)
					return v47
				}
			}
		}
	}
}
func F__ZN4Item28cache_const_expr_transformerEP3THDPh(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	v4 = int32(0)
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v5 == v4 {
		return l0
	} else {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 508, 4)))
			v19 = m.T0[v18].(func(*base.Module, int32, int32, int32) int32)(m, v13, l1, l0)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				if v19 != 0 {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 860, 4)))
					v23 = m.T0[v22].(func(*base.Module, int32, int32, int32) int32)(m, v19, l1, l0)
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						return int32(0)
					} else {
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 868, 4)))
						m.T0[v26].(func(*base.Module, int32, int32))(m, v19, l0)
						mBase = m.M
						v28 = m.ExcPending
						if v28 != 0 {
							return int32(0)
						} else {
							v29 = v19
							return v29
						}
					}
				} else {
					v29 = v4
					return v29
				}
			}
		}
	}
}
func F__ZN4Item30create_field_for_create_selectEP11st_mem_rootP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v11 = base.AtomicLoad32_8u(m, int32(27471896), int32(0))
	if v11&int32(1) != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = int32(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 8))) = int64(0)
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 708, 4)))
		v36 = m.T0[v35].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, v7+int32(4), int32(27471892))
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			return int32(0)
		} else {
			m.G0 = v7 + int32(16)
			return v36
		}
	} else {
		v15 = F___cxa_guard_acquire(m, int32(27471896))
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			if v15 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 8))) = int64(0)
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 708, 4)))
				v36 = m.T0[v35].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, v7+int32(4), int32(27471892))
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					m.G0 = v7 + int32(16)
					return v36
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471892, 0, 4))) = int32(0)
				F___cxa_guard_release(m, int32(27471896))
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 8))) = int64(0)
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 708, 4)))
					v36 = m.T0[v35].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, v7+int32(4), int32(27471892))
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						m.G0 = v7 + int32(16)
						return v36
					}
				}
			}
		}
	}
}
func F__ZN4Item43propagate_equal_fields_and_change_item_treeEP3THDRKN12Value_source7ContextEP10COND_EQUALPPS_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 664, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		if v8 == int32(0) {
			return
		} else {
			if l0 == v8 {
				return
			} else {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
				if v14 != int32(3) {
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, l1+int32(184), l4, v19, v20)
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v8
						return
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v8
					return
				}
			}
		}
	}
}
func F__ZN4Item4walkEMS_FbPvES0_h(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v6 = int32(1)
	v8 = l0 + v5>>(uint(v6)%32)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v5&v6 != 0 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v9)), 0, 4)))
		v15 = v14
	} else {
		v15 = v9
	}
	v16 = m.T0[v15].(func(*base.Module, int32, int32) int32)(m, v8, l2)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		return v16
	}
}
func F__ZN4JOIN14prepare_stage2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v11 int32
	_ = v11
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v255 int32
	_ = v255
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v282 int32
	_ = v282
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v335 int32
	_ = v335
	var v353 int32
	_ = v353
	var v365 int32
	_ = v365
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v495 int32
	_ = v495
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	v2 = int32(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	F__Z17count_field_typesP13st_select_lexP15TMP_TABLE_PARAMR4ListI4ItemEb(m, v11, l0+int32(440), l0+int32(656), v2)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 764, 4)))
	v22 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(base.B2i32(v21 != v22))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
	if v25 == v22 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 576, 4)))
	if v33 == int32(2) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	if v21 != 0 {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4))) = int32(0)
	v30 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 933, 1))) = uint8(v30)
	goto L3
L6:
	;
	v36 = int32(0)
	v37 = m.G0
	v39 = v37 - int32(16)
	m.G0 = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 4))) = v36
	v43 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4))) = v43
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 524, 4))) = v46
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = v46 + v48
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 20, 4)))
	v55 = F_alloc_root(m, v52, v46<<(uint(int32(2))%32))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L1
	} else {
		goto L9
	}
L7:
	;
	v376 = v25
	goto L8
L8:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v378 = int32(1)
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4)))
	if v381 != 0 {
		goto L69
	} else {
		goto L70
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 580, 4))) = v55
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 584, 4))) = v58
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 20, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
	v68 = F_alloc_root(m, v61, v58*(v62<<(uint(int32(2))%32)+int32(8)))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 588, 4))) = v68
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 20, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v76 = F_alloc_root(m, v72, v73*int32(12))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4))) = v76
	if v55 == int32(0) {
		v353 = v43
		goto L12
	} else {
		goto L13
	}
L12:
	;
	m.G0 = v39 + int32(16)
	if v353 != 0 {
		goto L66
	} else {
		goto L67
	}
L13:
	;
	if v76 == int32(0) {
		v353 = v43
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 588, 4)))
	if v83 == int32(0) {
		v353 = v43
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v86 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v353 = int32(1)
	goto L12
L17:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 580, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335+v97)), 0, 4))) = int32(0)
	goto L16
L18:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 4, 4)))
	if v268 != 0 {
		goto L48
	} else {
		goto L49
	}
L19:
	;
	v97 = int32(0)
	v99 = v83 + v86<<(uint(int32(3))%32)
	v100 = int32(4)
	v101 = v2
	v103 = v2
	goto L20
L20:
	;
	goto L22
L21:
	;
	if v174 == int32(0) {
		goto L18
	} else {
		goto L29
	}
L22:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 20, 4)))
	v107 = F_alloc_root(m, v105, int32(88))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if v107 == int32(0) {
		goto L17
	} else {
		goto L27
	}
L24:
	;
	m.ExcPending = 0
	m.G0 = v39
	F__ZSt9terminatev(m)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L1
	} else {
		goto L26
	}
L25:
	;
	goto L23
L26:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L27:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v118 = F__ZN4ItemC2EP3THD(m, v107, v117)
	mBase = m.M
	v119 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 74, 1))) = uint8(v119)
	v121 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 56, 4))) = v121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 52, 4))) = int32(8760815)
	v125 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4))) = v125
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16, 8))) = int64(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 12, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 84, 4))) = v125
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 80, 4))) = int32(16833108)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = int32(16832232)
	v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 68, 2))))
	v139 = v137 | v119
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 68, 2))) = uint16(v139)
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 580, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+v97)), 0, 4))) = v118
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4)))
	v145 = v144 + v101
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v121)), 0, 4))) = v145
	v151 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v151)), 0, 4))) = v125
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 588, 4)))
	v156 = v155 + v100
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4))) = v157
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156-v121)), 0, 4))) = v99
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
	v173 = v103 + v119
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if base.Ui32(v173) < base.Ui32(v174) {
		v97 = v97 + v121
		v99 = v99 + v168<<(uint(int32(2))%32)
		v100 = v100 + v151
		v101 = v101 + int32(12)
		v103 = v173
		goto L20
	} else {
		goto L28
	}
L28:
	;
	goto L21
L29:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 4)))
	v180 = v178
	v181 = v36
	v183 = v174
	goto L30
L30:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 8, 4)))
	if v189 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L18
L32:
	;
	v200 = int32(0)
	goto L35
L33:
	;
	v245 = v180
	v248 = v183
	goto L34
L34:
	;
	v255 = v181 + int32(1)
	if base.Ui32(v255) < base.Ui32(v248) {
		v180 = v245
		v181 = v255
		v183 = v248
		goto L30
	} else {
		goto L47
	}
L35:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 580, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206+v181<<(uint(int32(2))%32))), 0, 4)))
	goto L37
L36:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v245 = v240
	v248 = v243
	goto L34
L37:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 20, 4)))
	v212 = F_alloc_root(m, v210, int32(8))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v220 = v205 + v181*int32(12)
	if v212 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L39:
	;
	m.ExcPending = 0
	m.G0 = v39
	F__ZSt9terminatev(m)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L1
	} else {
		goto L41
	}
L40:
	;
	goto L38
L41:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L42:
	;
	v239 = v200 + int32(1)
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 8, 4)))
	if base.Ui32(v239) < base.Ui32(v241) {
		v200 = v239
		goto L35
	} else {
		goto L46
	}
L43:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4))) = int32(0)
	goto L42
L44:
	;
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4, 4))) = v208
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4))) = int32(18584248)
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4))) = v212
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4))) = v232
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 8, 4))) = v234 + int32(1)
	goto L42
L46:
	;
	goto L36
L47:
	;
	goto L31
L48:
	;
	v274 = v268
	v276 = v267
	goto L51
L49:
	;
	goto L50
L50:
	;
	v353 = int32(0)
	goto L12
L51:
	;
	v282 = l0 + int32(764)
	goto L54
L52:
	;
	goto L50
L53:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 112, 4)))
	v303 = m.T0[v302].(func(*base.Module, int32) int32)(m, v274)
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L1
	} else {
		goto L58
	}
L54:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	if v291 == int32(0) {
		goto L53
	} else {
		goto L56
	}
L55:
	;
	v297 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 68, 2))))
	v299 = v297 | int32(3)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 68, 2))) = uint16(v299)
	goto L53
L56:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 4, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4)))
	if v295 != v274 {
		v282 = v291
		goto L54
	} else {
		goto L57
	}
L57:
	;
	goto L55
L58:
	;
	if v291 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 4)))
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 4, 4)))
	if v323 != 0 {
		v274 = v323
		v276 = v322
		goto L51
	} else {
		goto L65
	}
L60:
	;
	if v303 != int32(1) {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v307 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 15, 1))) = uint8(v307)
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 764, 4)))
	v313 = F__ZL16change_group_refP3THDP9Item_funcP8st_orderPb(m, v309, v274, v310, v39+int32(15))
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L1
	} else {
		goto L62
	}
L62:
	;
	if v313 != 0 {
		goto L16
	} else {
		goto L63
	}
L63:
	;
	v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 15, 1))))
	if v315 != int32(1) {
		goto L59
	} else {
		goto L64
	}
L64:
	;
	v318 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 70, 2))))
	v320 = v318 | int32(8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 70, 2))) = uint16(v320)
	goto L59
L65:
	;
	goto L52
L66:
	;
	return int32(1)
L67:
	;
	goto L68
L68:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
	v376 = v365
	goto L8
L69:
	;
	v382 = v377 + v378
	goto L71
L70:
	;
	v382 = v378
	goto L71
L71:
	;
	v383 = v376 * v382
	v384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 597, 1))))
	if v384 != int32(1) {
		v408 = v377
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 20, 4)))
	v422 = (v408+v383)<<(uint(int32(2))%32) + int32(8)
	v423 = F_alloc_root(m, v417, v422)
	mBase = m.M
	v424 = m.ExcPending
	if v424 != 0 {
		goto L1
	} else {
		goto L78
	}
L73:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 4)))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 8, 4)))
	v389 = v388 + v377
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4)))
	if v390 == int32(0) {
		v408 = v389
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v395 = v389
	v397 = v390
	goto L75
L75:
	;
	v404 = v395 + int32(1)
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 4)))
	if v405 != 0 {
		v395 = v404
		v397 = v405
		goto L75
	} else {
		goto L77
	}
L76:
	;
	v408 = v404
	goto L72
L77:
	;
	goto L76
L78:
	;
	if v423 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4))) = v383<<(uint(int32(2))%32) + int32(4)
	return int32(1)
L80:
	;
	goto L81
L81:
	;
	if v422 != 0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	base.MemoryFill(m, v423, int32(0), v422)
	goto L84
L83:
	;
	goto L84
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 4))) = v423
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4))) = v423 + v383<<(uint(int32(2))%32) + int32(4)
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4)))
	v447 = v423
	v450 = v445
	goto L85
L85:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 4, 4)))
	if v456 != 0 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4)))
	switch v482 {
	case 0:
		goto L101
	default:
		goto L100
	case 2:
		goto L99
	}
L87:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 4)))
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 112, 4)))
	v459 = m.T0[v458].(func(*base.Module, int32) int32)(m, v456)
	mBase = m.M
	v460 = m.ExcPending
	if v460 != 0 {
		goto L1
	} else {
		goto L91
	}
L88:
	;
	goto L89
L89:
	;
	goto L86
L90:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 4)))
	v447 = v479
	v450 = v481
	goto L85
L91:
	;
	if v459 != int32(2) {
		v479 = v447
		goto L90
	} else {
		goto L92
	}
L92:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 4)))
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 284, 4)))
	v465 = m.T0[v464].(func(*base.Module, int32) int32)(m, v456)
	mBase = m.M
	v466 = m.ExcPending
	if v466 != 0 {
		goto L1
	} else {
		goto L93
	}
L93:
	;
	if v465 != 0 {
		v479 = v447
		goto L90
	} else {
		goto L94
	}
L94:
	;
	v467 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 140, 1))))
	v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 141, 1))))
	if v467 == v468 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 4))) = v456
	v479 = v447 + int32(4)
	goto L90
L96:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 136, 4)))
	if v470 == int32(0) {
		goto L95
	} else {
		goto L97
	}
L97:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	if v470 != v473 {
		v479 = v447
		goto L90
	} else {
		goto L98
	}
L98:
	;
	goto L95
L99:
	;
	return int32(0)
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 4))) = int32(0)
	goto L99
L101:
	;
	v487 = v482 << (uint(int32(2)) % 32)
	v489 = v482
	goto L102
L102:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+v487)), 0, 4))) = v447
	v501 = v489 + int32(1)
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if base.Ui32(v501) <= base.Ui32(v502) {
		v487 = v487 + int32(4)
		v489 = v501
		goto L102
	} else {
		goto L104
	}
L103:
	;
	goto L100
L104:
	;
	goto L103
}
func F__ZN4Sec616make_from_doubleEdPm(m *base.Module, l0 int32, l1 float64, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 float64
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	v6 = base.F64_lt(l1, float64(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(v6)
	if v6 != 0 {
		v9 = base.F64_neg(l1)
	} else {
		v9 = l1
	}
	v11 = base.F64_gt(v9, float64(9.223372036854776e+18))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))) = uint8(v11)
	if v11 != 0 {
		v13 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v13
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(9223372036854775807)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v13
		return
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.I64_trunc_sat_f64_u(v9)
		v25 = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_sub(v9, base.F64_floor(v9)), float64(1e+09)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v25
		v27 = int32(1000)
		v28 = base.I32_rem_u_s(v25, v27)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v28
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v32 = base.I32_div_u_s(v30, v27)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v32
		return
	}
}
func F__ZN4flstL14remove_prepareERK11buf_block_tjjP5mtr_tPPS0_S6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v49 int32
	_ = v49
	var v54 int64
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v77 int64
	_ = v77
	var v83 int32
	_ = v83
	var v93 int32
	_ = v93
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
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
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v157 int32
	_ = v157
	var v162 int64
	_ = v162
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v184 int32
	_ = v184
	var v185 int64
	_ = v185
	var v191 int32
	_ = v191
	var v201 int32
	_ = v201
	var v210 int32
	_ = v210
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v18 = v17 + l1
	v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 2))))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 6, 4)))
	v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 10, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = int32(0)
	goto L3
L1:
	;
	m.G0 = v15 + int32(16)
	return v254
L2:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v254 = v251
	goto L1
L3:
	;
	if v20 != int32(-1) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	if v201 != 0 {
		goto L49
	} else {
		goto L50
	}
L5:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L46
	} else {
		goto L47
	}
L6:
	;
	v27 = int32(37)
	v28 = int32(8)
	v36 = (v19<<(uint(v28)%32) | int32(base.Ui32(v19&int32(65280))>>(uint(v28)%32))) & int32(65535)
	if base.Ui32(v36) < base.Ui32(int32(38)) {
		v254 = v27
		goto L1
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	if v21 == int32(-1) {
		goto L2
	} else {
		goto L31
	}
L9:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if base.Ui32(v40-int32(8)) <= base.Ui32(v36) {
		v254 = v27
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v49 = int32(8)
	v54 = base.I64_extend_i32_u(int32(base.Ui32((v20^base.I32_rotr(v20, int32(16)))&int32(-16711936))>>(uint(v49)%32)) ^ base.I32_rotr(v20, v49))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v58 != 0 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 168, 4)))
	v109 = v108 + v36
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 6, 4)))
	v116 = int32(8)
	if v107 != int32(base.Ui32((v110^base.I32_rotr(v110, int32(16)))&int32(-16711936))>>(uint(v116)%32))^base.I32_rotr(v110, v116) {
		v254 = v27
		goto L1
	} else {
		goto L29
	}
L12:
	;
	if v93 != 0 {
		goto L24
	} else {
		goto L25
	}
L13:
	;
	goto L12
L14:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v60 = v59
	v64 = v58
	goto L17
L15:
	;
	goto L16
L16:
	;
	v93 = int32(0)
	goto L13
L17:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+int32(4))), 0, 4)))
	v69 = v67 & int32(-17)
	if base.B2i32(v69 != int32(2))&base.B2i32(int32(4) != v69) == int32(0) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L16
L19:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 8)))
	if v77 == v54 {
		v93 = v76
		goto L13
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v83 = v64 - int32(1)
	if v83 != 0 {
		v60 = v60 + int32(8)
		v64 = v83
		goto L17
	} else {
		goto L23
	}
L22:
	;
	goto L21
L23:
	;
	goto L18
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v93
	v106 = v93
	goto L11
L25:
	;
	goto L26
L26:
	;
	v101 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v54, int32(4), int32(0), int32(16), l2, v15+int32(12))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L5
	} else {
		goto L27
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v101
	if v101 == int32(0) {
		goto L2
	} else {
		goto L28
	}
L28:
	;
	v106 = v101
	goto L11
L29:
	;
	v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 10, 2))))
	v123 = int32(8)
	if l1 != (v122<<(uint(v123)%32)|int32(base.Ui32(v122)>>(uint(v123)%32)))&int32(65535) {
		v254 = v27
		goto L1
	} else {
		goto L30
	}
L30:
	;
	goto L8
L31:
	;
	v137 = int32(37)
	v138 = int32(8)
	v144 = (v22<<(uint(v138)%32) | int32(base.Ui32(v22)>>(uint(v138)%32))) & int32(65535)
	if base.Ui32(v144) < base.Ui32(int32(38)) {
		v254 = v137
		goto L1
	} else {
		goto L32
	}
L32:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if base.Ui32(v148-int32(8)) <= base.Ui32(v144) {
		v254 = v137
		goto L1
	} else {
		goto L33
	}
L33:
	;
	v157 = int32(8)
	v162 = base.I64_extend_i32_u(int32(base.Ui32((v21^base.I32_rotr(v21, int32(16)))&int32(-16711936))>>(uint(v157)%32)) ^ base.I32_rotr(v21, v157))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v166 != 0 {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	goto L4
L35:
	;
	goto L34
L36:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v168 = v167
	v172 = v166
	goto L39
L37:
	;
	goto L38
L38:
	;
	v201 = int32(0)
	goto L35
L39:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(4))), 0, 4)))
	v177 = v175 & int32(-17)
	if base.B2i32(v177 != int32(2))&base.B2i32(int32(4) != v177) == int32(0) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	goto L38
L41:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
	v185 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 8)))
	if v185 == v162 {
		v201 = v184
		goto L35
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v191 = v172 - int32(1)
	if v191 != 0 {
		v168 = v168 + int32(8)
		v172 = v191
		goto L39
	} else {
		goto L45
	}
L44:
	;
	goto L43
L45:
	;
	goto L40
L46:
	;
	return int32(0)
L47:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L48:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 168, 4)))
	v225 = v224 + v144
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4)))
	v232 = int32(8)
	if v223 != int32(base.Ui32((v226^base.I32_rotr(v226, int32(16)))&int32(-16711936))>>(uint(v232)%32))^base.I32_rotr(v226, v232) {
		v254 = v137
		goto L1
	} else {
		goto L54
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v201
	v222 = v201
	goto L48
L50:
	;
	goto L51
L51:
	;
	v217 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v162, int32(4), int32(0), int32(16), l2, v15+int32(12))
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L46
	} else {
		goto L52
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v217
	if v217 == int32(0) {
		goto L2
	} else {
		goto L53
	}
L53:
	;
	v222 = v217
	goto L48
L54:
	;
	v238 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 4, 2))))
	v239 = int32(8)
	if l1 != (v238<<(uint(v239)%32)|int32(base.Ui32(v238)>>(uint(v239)%32)))&int32(65535) {
		v254 = v137
		goto L1
	} else {
		goto L55
	}
L55:
	;
	goto L2
}
func F__ZN4flstL15append_completeEP11buf_block_ttS1_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v49 int64
	_ = v49
	var v55 int32
	_ = v55
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v129 int64
	_ = v129
	var v132 int64
	_ = v132
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v171 int32
	_ = v171
	var v175 int64
	_ = v175
	var v176 int32
	_ = v176
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v203 int32
	_ = v203
	var v206 int64
	_ = v206
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v259 int32
	_ = v259
	v10 = m.G0
	goto L1
L1:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+l1)), 10, 4)))
	if v13 != int32(-1) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	return
L3:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L47
	} else {
		goto L48
	}
L4:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, l2, v225+l3+int32(6), int32(-1), int32(0), l4)
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L3
	} else {
		goto L45
	}
L5:
	;
	v21 = int32(8)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	if v30 != 0 {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	goto L7
L7:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, l2, v106+l3, int32(-1), int32(0), l4)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L3
	} else {
		goto L23
	}
L8:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v68 = v67 + l1
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 10, 4)))
	v70 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 14, 2))))
	v71 = int32(8)
	v77 = (v70<<(uint(v71)%32) | int32(base.Ui32(v70)>>(uint(v71)%32))) & int32(65535)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 168, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, v65, v77+v78+int32(6), v82, l3, l4)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L3
	} else {
		goto L20
	}
L9:
	;
	goto L8
L10:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	v32 = v31
	v36 = v30
	goto L13
L11:
	;
	goto L12
L12:
	;
	v65 = int32(0)
	goto L9
L13:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(4))), 0, 4)))
	v41 = v39 & int32(-17)
	if base.B2i32(v41 != int32(2))&base.B2i32(int32(4) != v41) == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L12
L15:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 8)))
	if v49 == base.I64_extend_i32_u(int32(base.Ui32((v13^base.I32_rotr(v13, int32(16)))&int32(-16711936))>>(uint(v21)%32))^base.I32_rotr(v13, v21)) {
		v65 = v48
		goto L9
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v55 = v36 - int32(1)
	if v55 != 0 {
		v32 = v32 + int32(8)
		v36 = v55
		goto L13
	} else {
		goto L19
	}
L18:
	;
	goto L17
L19:
	;
	goto L14
L20:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	v92 = int32(8)
	F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, l2, v85+l3, int32(base.Ui32((v69^base.I32_rotr(v69, int32(16)))&int32(-16711936))>>(uint(v92)%32))^base.I32_rotr(v69, v92), v77, l4)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L3
	} else {
		goto L21
	}
L21:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, l0, v99+l1+int32(10), v103, l3, l4)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L3
	} else {
		goto L22
	}
L22:
	;
	goto L4
L23:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, l0, v112+l1+int32(4), v116, l3, l4)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L3
	} else {
		goto L24
	}
L24:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v120 = v119 + l1
	v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 14, 2))) = uint16(v121)
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 10, 4))) = v123
	v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v129) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if v203&int32(1) != 0 {
		goto L4
	} else {
		goto L43
	}
L26:
	;
	v132 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v132))
	goto L25
L27:
	;
	goto L28
L28:
	;
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	v137 = v135 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))) = uint8(v137)
	if v135&int32(3) == int32(1) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	goto L25
L30:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	if v143 == int32(0) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	v151 = v148
	v152 = v143 << (uint(int32(3)) % 32)
	goto L32
L32:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
	if v155 != l0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	goto L29
L34:
	;
	v187 = int32(8)
	v190 = v152 - v187
	if v190 != 0 {
		v151 = v151 + v187
		v152 = v190
		goto L32
	} else {
		goto L42
	}
L35:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+int32(4))), 0, 4)))
	if v159&int32(6) == int32(0) {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	if v159&int32(16) != 0 {
		goto L29
	} else {
		goto L37
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+int32(4))), 0, 4))) = v159 | int32(16)
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if v171&int32(8) != 0 {
		goto L29
	} else {
		goto L38
	}
L38:
	;
	v175 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if base.Ui64(v175) < base.Ui64(int64(2)) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v183 = int32(8)
	goto L41
L40:
	;
	v183 = int32(0)
	goto L41
L41:
	;
	v184 = v176&int32(247) | v183
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))) = uint8(v184)
	goto L25
L42:
	;
	goto L33
L43:
	;
	v206 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v210 = F__ZN5mtr_t9log_writeILh80EEEPh9page_id_tPK10buf_page_tmbm(m, l4, v206, l0, int32(2), l1+int32(10))
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L3
	} else {
		goto L44
	}
L44:
	;
	v212 = int32(2822)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 2))) = uint16(v212)
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 516, 4))) = v210 - v214 - int32(6)
	v220 = l1 + int32(16)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 2))) = uint16(v220)
	goto L4
L45:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v234 = v233 + l1
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
	v241 = int32(8)
	v248 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l4, l0, v234, int32(base.Ui32((v235^base.I32_rotr(v235, int32(16)))&int32(-16711936))>>(uint(v241)%32))^base.I32_rotr(v235, v241)+int32(1))
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L3
	} else {
		goto L46
	}
L46:
	;
	goto L2
L47:
	;
	return
L48:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}

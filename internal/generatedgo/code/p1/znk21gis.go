package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK21Gis_multi_line_string13get_data_sizeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v52 int32
	_ = v52
	v8 = int32(-1)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v11 = v9 + int32(4)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v12) < base.Ui32(v11) {
		v52 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v52
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	if v14 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v16 = v11
	v19 = v14
	goto L6
L4:
	;
	v42 = v11
	goto L5
L5:
	;
	if base.Ui32(v12) < base.Ui32(v42) {
		v52 = v8
		goto L1
	} else {
		goto L15
	}
L6:
	;
	v23 = v16 + int32(9)
	if base.Ui32(v12) < base.Ui32(v23) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v42 = v38
	goto L5
L8:
	;
	return int32(-1)
L9:
	;
	goto L10
L10:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 5, 4)))
	if base.Ui32(int32(base.Ui32(v12-v23)>>(uint(int32(4))%32))) < base.Ui32(v27) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(-1)
L12:
	;
	goto L13
L13:
	;
	v38 = v16 + v27<<(uint(int32(4))%32) + int32(9)
	v40 = v19 - int32(1)
	if v40 != 0 {
		v16 = v38
		v19 = v40
		goto L6
	} else {
		goto L14
	}
L14:
	;
	goto L7
L15:
	;
	v52 = v42 - v9
	goto L1
}
func F__ZNK21Gis_multi_line_string8is_validEPi(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41, v41__h uint64
	_, _ = v41, v41__h
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v108 int64
	_ = v108
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v179 int32
	_ = v179
	v3 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(48)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v3
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v20) < base.Ui32(v21+int32(4)) {
		v179 = int32(1)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v15 + int32(48)
	return v179
L2:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v25 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v27 = v15 + int32(16)
	v37 = int32(1)
	v40 = v3
	goto L6
L4:
	;
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(1)
	v179 = int32(0)
	goto L1
L6:
	;
	v41, v41__h = 0x0, 0x0
	v42 = int32(0)
	base.Simd_p_v128_store(m, v27, v42, v41, v41__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 2))) = uint16(v42)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = int32(18519724)
	v49 = F__ZN13Binary_string10real_allocEm(m, v27, v42)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L5
L8:
	;
	return int32(0)
L9:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+v54)), 0, 4))) = int32(0)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = v58 + int32(4)
	goto L11
L10:
	;
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 1))))
	if v141 == int32(1) {
		goto L36
	} else {
		goto L37
	}
L11:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 112, 4)))
	v66 = m.T0[v65].(func(*base.Module, int32, int32, int32) int32)(m, l0, v37, v15+int32(12))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	if v128 != 0 {
		goto L30
	} else {
		goto L31
	}
L13:
	;
	v107 = int32(m.ExcTag)
	v108 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 1))))
	if v111 == int32(1) {
		goto L22
	} else {
		goto L23
	}
L14:
	;
	v68 = int32(0)
	v69 = int32(1)
	if v66 != 0 {
		v137 = v69
		v139 = v68
		goto L10
	} else {
		goto L15
	}
L15:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
	if base.Ui32(v70) < base.Ui32(int32(9)) {
		v137 = v69
		v139 = v68
		goto L10
	} else {
		goto L16
	}
L16:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 5, 4)))
	if base.Ui32(v74-int32(8)) < base.Ui32(int32(-7)) {
		v137 = v69
		v139 = v68
		goto L10
	} else {
		goto L17
	}
L17:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74<<(uint(int32(2))%32))), 18559024, 4)))
	if v81 == int32(0) {
		v137 = v69
		v139 = v68
		goto L10
	} else {
		goto L18
	}
L18:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 20, 4)))
	v87 = m.T0[v86].(func(*base.Module, int32) int32)(m, v15+int32(36))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L13
	} else {
		goto L19
	}
L19:
	;
	if v87 == int32(0) {
		v137 = v69
		v139 = v68
		goto L10
	} else {
		goto L20
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 4))) = v70 + v73
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4))) = v73 + int32(9)
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 68, 4)))
	v100 = m.T0[v99].(func(*base.Module, int32, int32) int32)(m, v87, v15+int32(8))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L13
	} else {
		goto L21
	}
L21:
	;
	goto L12
L22:
	;
	v114 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 1))) = uint8(v114)
	goto L25
L23:
	;
	goto L24
L24:
	;
	{
		m.ExcTag = uint32(v107)
		m.ExcVals[0] = uint64(v108)
		m.ExcPending = 1
	}
	goto L8
L25:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	F_my_free(m, v116)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	goto L24
L27:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L8
	} else {
		goto L29
	}
L28:
	;
	goto L26
L29:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L30:
	;
	v129 = v40
	goto L32
L31:
	;
	v129 = int32(0)
	goto L32
L32:
	;
	if v100 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v130 = int32(1)
	goto L35
L34:
	;
	v130 = v129
	goto L35
L35:
	;
	v131 = int32(0)
	v137 = v130
	v139 = base.B2i32(v100 == v131) & base.B2i32(v128 != v131)
	goto L10
L36:
	;
	v144 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 1))) = uint8(v144)
	goto L39
L37:
	;
	goto L38
L38:
	;
	if v139 == int32(0) {
		v179 = v137
		goto L1
	} else {
		goto L44
	}
L39:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	F_my_free(m, v146)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	goto L38
L41:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L8
	} else {
		goto L43
	}
L42:
	;
	goto L40
L43:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L44:
	;
	v158 = v37 + int32(1)
	if base.Ui32(v158) <= base.Ui32(v25) {
		v37 = v158
		v40 = v137
		goto L6
	} else {
		goto L45
	}
L45:
	;
	goto L7
}
func F__ZNK21Gis_multi_line_string8simplifyEP6Stringd(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v80 int32
	_ = v80
	var v83, v83__h uint64
	_, _ = v83, v83__h
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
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
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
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
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int64
	_ = v152
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	v10 = m.G0
	v12 = v10 - int32(48)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = int32(0)
	v16 = int32(1)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 84, 4)))
	v21 = m.T0[v20].(func(*base.Module, int32, int32) int32)(m, l0, v12+int32(44))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(48)
	return v210
L2:
	;
	return int32(0)
L3:
	;
	if v21 != 0 {
		v210 = v16
		goto L1
	} else {
		goto L4
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
	v30 = F__ZN13Binary_string11realloc_rawEm(m, l1+int32(4), int32(14))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	if v30 != 0 {
		v210 = v16
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v32 = int32(0)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 13, 1))) = uint8(v32)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+v37)), 0, 4))) = v32
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v42 = int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v41 + v42
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v47 = int32(4)
	v49 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v45+v47)), 0, 1))) = uint8(v49)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v52)), 0, 4))) = v42
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v58 = v56 + v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v58
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v58)), 0, 4))) = v62
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v64 + v47
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4)))
	if v68 == v32 {
		v210 = v32
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v72 = v12 + int32(12)
	v80 = int32(1)
	goto L8
L8:
	;
	v83, v83__h = 0x0, 0x0
	v84 = int32(0)
	base.Simd_p_v128_store(m, v72, v84, v83, v83__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 2))) = uint16(v84)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = int32(18519724)
	v91 = F__ZN13Binary_string10real_allocEm(m, v72, v84)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L2
	} else {
		goto L10
	}
L9:
	;
	v210 = int32(0)
	goto L1
L10:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v94)), 0, 4))) = int32(0)
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v98 + int32(4)
	goto L13
L11:
	;
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))))
	if v187 == int32(1) {
		goto L38
	} else {
		goto L39
	}
L12:
	;
	v172 = int32(1)
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))))
	if v173 != v172 {
		v210 = v172
		goto L1
	} else {
		goto L32
	}
L13:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 112, 4)))
	v106 = m.T0[v105].(func(*base.Module, int32, int32, int32) int32)(m, l0, v80, v12+int32(8))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v151 = int32(m.ExcTag)
	v152 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))))
	if v155 == int32(1) {
		goto L24
	} else {
		goto L25
	}
L16:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	if base.Ui32(v108) < base.Ui32(int32(9)) {
		goto L12
	} else {
		goto L17
	}
L17:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 5, 4)))
	if base.Ui32(v112-int32(8)) < base.Ui32(int32(-7)) {
		goto L12
	} else {
		goto L18
	}
L18:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112<<(uint(int32(2))%32))), 18559024, 4)))
	if v119 == int32(0) {
		goto L12
	} else {
		goto L19
	}
L19:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 20, 4)))
	v125 = m.T0[v124].(func(*base.Module, int32) int32)(m, v12+int32(32))
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L15
	} else {
		goto L20
	}
L20:
	;
	if v125 == int32(0) {
		goto L12
	} else {
		goto L21
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 8, 4))) = v111 + v108
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 4, 4))) = v111 + int32(9)
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 72, 4)))
	v138 = m.T0[v137].(func(*base.Module, int32, int32, float64) int32)(m, v125, v12+int32(8), l2)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L15
	} else {
		goto L22
	}
L22:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v141 = int32(4)
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v146 = F__ZN6String6appendEPKcm(m, l1, v140+v141, v143-v141)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L15
	} else {
		goto L23
	}
L23:
	;
	goto L11
L24:
	;
	v158 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))) = uint8(v158)
	goto L27
L25:
	;
	goto L26
L26:
	;
	{
		m.ExcTag = uint32(v151)
		m.ExcVals[0] = uint64(v152)
		m.ExcPending = 1
	}
	goto L2
L27:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	F_my_free(m, v160)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	goto L26
L29:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L2
	} else {
		goto L31
	}
L30:
	;
	goto L28
L31:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L32:
	;
	v176 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))) = uint8(v176)
	goto L33
L33:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	F_my_free(m, v178)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L2
	} else {
		goto L37
	}
L36:
	;
	v210 = v172
	goto L1
L37:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L38:
	;
	v190 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))) = uint8(v190)
	goto L41
L39:
	;
	goto L40
L40:
	;
	v203 = v80 + int32(1)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4)))
	if base.Ui32(v203) <= base.Ui32(v204) {
		v80 = v203
		goto L8
	} else {
		goto L46
	}
L41:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	F_my_free(m, v192)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L40
L43:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L2
	} else {
		goto L45
	}
L44:
	;
	goto L42
L45:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L46:
	;
	goto L9
}

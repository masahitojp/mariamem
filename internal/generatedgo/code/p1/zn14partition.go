package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN14partition_info16check_engine_mixEP10handlertonb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v119 int32
	_ = v119
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v251 int32
	_ = v251
	v4 = int32(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v12 == v4 {
		v220 = l1
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v251
L2:
	;
	if v220 != 0 {
		goto L67
	} else {
		goto L68
	}
L3:
	;
	v16 = l0 + int32(16)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	if v17 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 80, 4)))
	if v12 == int32(1) {
		v220 = v193
		goto L2
	} else {
		goto L60
	}
L5:
	;
	if l2 == int32(0) {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	if l2 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L8:
	;
	v26 = v16
	v28 = v12
	goto L9
L9:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4)))
	if v35 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v220 = l1
	goto L2
L11:
	;
	v42 = v28 - int32(1)
	if v42 != 0 {
		v26 = v33
		v28 = v42
		goto L9
	} else {
		goto L14
	}
L12:
	;
	if v35 == l1 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	return int32(1)
L14:
	;
	goto L10
L15:
	;
	v48 = l1
	v49 = v16
	v50 = v4
	v54 = v4
	goto L18
L16:
	;
	goto L17
L17:
	;
	v135 = v16
	v139 = v4
	goto L42
L18:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4)))
	if v58 != 0 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	v220 = v119
	goto L2
L20:
	;
	v127 = int32(1)
	v129 = v54 + v127
	if v129 != v12 {
		v48 = v119
		v49 = v56
		v50 = v127
		v54 = v129
		goto L18
	} else {
		goto L41
	}
L21:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 80, 4)))
	if v50&int32(1) == int32(0) {
		v69 = v61
		goto L24
	} else {
		goto L25
	}
L22:
	;
	goto L23
L23:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 80, 4)))
	if v50&int32(1) == int32(0) {
		goto L37
	} else {
		goto L38
	}
L24:
	;
	if v58 != int32(1) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	if v61 == v48 {
		v69 = v48
		goto L24
	} else {
		goto L26
	}
L26:
	;
	return int32(1)
L27:
	;
	v74 = v59
	v77 = v58 - int32(1)
	goto L30
L28:
	;
	goto L29
L29:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 80, 4)))
	if v104 == v61 {
		v119 = v69
		goto L20
	} else {
		goto L36
	}
L30:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 80, 4)))
	if v61 != v87 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L29
L32:
	;
	return int32(1)
L33:
	;
	goto L34
L34:
	;
	v92 = v77 - int32(1)
	if v92 != 0 {
		v74 = v85
		v77 = v92
		goto L30
	} else {
		goto L35
	}
L35:
	;
	goto L31
L36:
	;
	return int32(1)
L37:
	;
	v119 = v108
	goto L20
L38:
	;
	goto L39
L39:
	;
	if v108 == v48 {
		v119 = v48
		goto L20
	} else {
		goto L40
	}
L40:
	;
	return int32(1)
L41:
	;
	goto L19
L42:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 12, 4)))
	if v144 != 0 {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	v220 = l1
	goto L2
L44:
	;
	v189 = v139 + int32(1)
	if v189 != v12 {
		v135 = v142
		v139 = v189
		goto L42
	} else {
		goto L59
	}
L45:
	;
	v147 = v143 + int32(4)
	v150 = v144
	goto L48
L46:
	;
	goto L47
L47:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 80, 4)))
	if v171 == int32(0) {
		goto L44
	} else {
		goto L57
	}
L48:
	;
	v158 = int32(1)
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 80, 4)))
	if l1 != v161 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 80, 4)))
	if v167 == int32(0) {
		goto L44
	} else {
		goto L55
	}
L50:
	;
	v164 = v161
	goto L52
L51:
	;
	v164 = int32(0)
	goto L52
L52:
	;
	if v164 != 0 {
		v251 = v158
		goto L1
	} else {
		goto L53
	}
L53:
	;
	v166 = v150 - int32(1)
	if v166 != 0 {
		v147 = v159
		v150 = v166
		goto L48
	} else {
		goto L54
	}
L54:
	;
	goto L49
L55:
	;
	if v167 != l1 {
		v251 = v158
		goto L1
	} else {
		goto L56
	}
L56:
	;
	goto L44
L57:
	;
	if v171 == l1 {
		goto L44
	} else {
		goto L58
	}
L58:
	;
	return int32(1)
L59:
	;
	goto L43
L60:
	;
	v198 = v191
	v200 = v12 - int32(1)
	goto L61
L61:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 4, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 80, 4)))
	if v193 != v211 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v220 = v193
	goto L2
L63:
	;
	return int32(1)
L64:
	;
	goto L65
L65:
	;
	v216 = v200 - int32(1)
	if v216 != 0 {
		v198 = v209
		v200 = v216
		goto L61
	} else {
		goto L66
	}
L66:
	;
	goto L62
L67:
	;
	v229 = v220
	goto L69
L68:
	;
	v229 = l1
	goto L69
L69:
	;
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 9, 1))))
	if v230&int32(1) == int32(0) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	return int32(0)
L71:
	;
	goto L72
L72:
	;
	v238 = int32(0)
	F_my_error(m, int32(1572), v238, v238)
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	return int32(0)
L74:
	;
	v251 = int32(1)
	goto L1
}
func F__ZN14partition_info26fix_column_value_functionsEP3THDP10p_elem_valj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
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
	var v68 int32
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
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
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
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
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
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v127 int64
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int64
	_ = v154
	var v173 int32
	_ = v173
	var v195 int32
	_ = v195
	v5 = int32(0)
	v18 = m.G0
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v20 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 18, 1))))
	if int32(1) < v20 {
		v195 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v195
L2:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v26 = v19
	v32 = v5
	goto L3
L3:
	;
	v41 = base.B2i32(base.Ui32(v32) < base.Ui32(v23))
	if base.Ui32(v23) <= base.Ui32(v32) {
		v195 = v41
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v195 = int32(1)
	goto L1
L5:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v32<<(uint(int32(2))%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(0)
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 1))))
	if v52 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v173 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 18, 1))) = uint8(v173)
	v26 = v26 + int32(20)
	v32 = v32 + int32(1)
	goto L3
L8:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 17, 1))))
	if v53 != 0 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 152, 4)))
	v57 = m.T0[v56].(func(*base.Module, int32) int32)(m, v47)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 236, 4)))
	v63 = m.T0[v62].(func(*base.Module, int32) int32)(m, v47)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L10
	} else {
		goto L13
	}
L12:
	;
	v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = int64(0)
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10461, 1))))
	v131 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10461, 1))) = uint8(v131)
	goto L37
L13:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 52, 4)))
	v67 = m.T0[v66].(func(*base.Module, int32) int32)(m, v63)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L10
	} else {
		goto L14
	}
L14:
	;
	if v67 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 444, 4)))
	v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, v47)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L10
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	if v54 == int32(0) {
		v195 = v41
		goto L1
	} else {
		goto L34
	}
L18:
	;
	if v71 == v74 {
		v120 = v54
		goto L12
	} else {
		goto L19
	}
L19:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 444, 4)))
	v79 = m.T0[v78].(func(*base.Module, int32) int32)(m, v47)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L10
	} else {
		goto L20
	}
L20:
	;
	v82 = m.G1
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(372))), 0, 4)))
	goto L21
L21:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 7180, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 48, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 2320, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 48, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 776, 4)))
	v92 = m.T0[v91].(func(*base.Module, int32, int32, int32) int32)(m, v54, v85, v79)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L10
	} else {
		goto L22
	}
L22:
	;
	v94 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 48, 4))) = v94
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 7180, 4))) = int32(12)
	if v92 == v94 {
		v110 = int32(0)
		goto L23
	} else {
		goto L24
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 7180, 4))) = v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 48, 4))) = v89
	if v110 != 0 {
		v120 = v110
		goto L12
	} else {
		goto L32
	}
L24:
	;
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 68, 1))))
	if v100&int32(4) != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v110 = v92
	goto L23
L26:
	;
	goto L27
L27:
	;
	v103 = int32(0)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 44, 4)))
	v107 = m.T0[v106].(func(*base.Module, int32, int32, int32) int32)(m, v92, v85, v103)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L10
	} else {
		goto L28
	}
L28:
	;
	if v107 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v109 = v103
	goto L31
L30:
	;
	v109 = v92
	goto L31
L31:
	;
	v110 = v109
	goto L23
L32:
	;
	v114 = int32(0)
	F_my_error(m, int32(1564), v114, v114)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L10
	} else {
		goto L33
	}
L33:
	;
	goto L6
L34:
	;
	v120 = v54
	goto L12
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v151
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v127
	goto L7
L36:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v127
	goto L6
L37:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 64, 4)))
	v136 = m.T0[v135].(func(*base.Module, int32, int32, int32) int32)(m, v120, v47, int32(1))
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L39
	} else {
		goto L41
	}
L38:
	;
	if v151 != 0 {
		goto L35
	} else {
		goto L48
	}
L39:
	;
	v153 = int32(m.ExcTag)
	v154 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v127
	{
		m.ExcTag = uint32(v153)
		m.ExcVals[0] = uint64(v154)
		m.ExcPending = 1
	}
	goto L10
L40:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10461, 1))) = uint8(v130)
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	v151 = F_memdup_root(m, v149, v150, v57)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L39
	} else {
		goto L47
	}
L41:
	;
	if v136 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10461, 1))))
	if v140 != int32(1) {
		goto L40
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v144 = int32(0)
	F_my_error(m, int32(1654), v144, v144)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L39
	} else {
		goto L46
	}
L45:
	;
	goto L44
L46:
	;
	goto L36
L47:
	;
	goto L38
L48:
	;
	goto L36
}

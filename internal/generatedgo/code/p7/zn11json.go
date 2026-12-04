package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11Json_writer10add_memberEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	if l1&int32(3) == v4 {
		goto L7
	} else {
		goto L8
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return l0
L2:
	;
	F__ZN11Json_writer13start_elementEv(m, l0)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L43
	} else {
		goto L44
	}
L3:
	;
	if v159 != 0 {
		goto L2
	} else {
		goto L37
	}
L4:
	;
	v159 = int32(0)
	goto L3
L5:
	;
	v137 = v129
	v138 = v130
	goto L31
L6:
	;
	if v84 == int32(0) {
		goto L4
	} else {
		goto L22
	}
L7:
	;
	v82 = l1
	v83 = l2
	v84 = base.B2i32(l2 != v4)
	goto L6
L8:
	;
	if l2 == int32(0) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v24 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v129 = l1
	v130 = l2
	goto L5
L11:
	;
	goto L12
L12:
	;
	v28 = int32(1)
	v29 = l2 - v28
	v30 = int32(0)
	v31 = base.B2i32(v29 != v30)
	v33 = l1 + v28
	if v33&int32(3) == v30 {
		v82 = v33
		v83 = v29
		v84 = v31
		goto L6
	} else {
		goto L13
	}
L13:
	;
	if v29 == int32(0) {
		v82 = v33
		v83 = v29
		v84 = v31
		goto L6
	} else {
		goto L14
	}
L14:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	if v40 == int32(0) {
		v129 = v33
		v130 = v29
		goto L5
	} else {
		goto L15
	}
L15:
	;
	v44 = int32(2)
	v45 = l2 - v44
	v46 = int32(0)
	v47 = base.B2i32(v45 != v46)
	v49 = l1 + v44
	if v49&int32(3) == v46 {
		v82 = v49
		v83 = v45
		v84 = v47
		goto L6
	} else {
		goto L16
	}
L16:
	;
	if v45 == int32(0) {
		v82 = v49
		v83 = v45
		v84 = v47
		goto L6
	} else {
		goto L17
	}
L17:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	if v56 == int32(0) {
		v129 = v49
		v130 = v45
		goto L5
	} else {
		goto L18
	}
L18:
	;
	v60 = int32(3)
	v61 = l2 - v60
	v62 = int32(0)
	v63 = base.B2i32(v61 != v62)
	v65 = l1 + v60
	if v65&v60 == v62 {
		v82 = v65
		v83 = v61
		v84 = v63
		goto L6
	} else {
		goto L19
	}
L19:
	;
	if v61 == int32(0) {
		v82 = v65
		v83 = v61
		v84 = v63
		goto L6
	} else {
		goto L20
	}
L20:
	;
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
	if v72 == int32(0) {
		v129 = v65
		v130 = v61
		goto L5
	} else {
		goto L21
	}
L21:
	;
	v76 = int32(4)
	v79 = l2 - v76
	v82 = l1 + v76
	v83 = v79
	v84 = base.B2i32(v79 != int32(0))
	goto L6
L22:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))))
	if v87 == int32(0) {
		v121 = v82
		v122 = v83
		goto L23
	} else {
		goto L24
	}
L23:
	;
	if v122 == int32(0) {
		goto L4
	} else {
		goto L30
	}
L24:
	;
	if base.Ui32(v83) < base.Ui32(int32(4)) {
		v121 = v82
		v122 = v83
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v100 = v82
	v101 = v83
	goto L26
L26:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v105 = v104 ^ int32(0)
	v108 = int32(-2139062144)
	if (int32(16843008)-v105|v105)&v108 != v108 {
		v129 = v100
		v130 = v101
		goto L5
	} else {
		goto L28
	}
L27:
	;
	v121 = v113
	v122 = v115
	goto L23
L28:
	;
	v112 = int32(4)
	v113 = v100 + v112
	v115 = v101 - v112
	if base.Ui32(int32(3)) < base.Ui32(v115) {
		v100 = v113
		v101 = v115
		goto L26
	} else {
		goto L29
	}
L29:
	;
	goto L27
L30:
	;
	v129 = v121
	v130 = v122
	goto L5
L31:
	;
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
	if int32(0) == v140 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	goto L4
L33:
	;
	v159 = v137
	goto L3
L34:
	;
	goto L35
L35:
	;
	v142 = int32(1)
	v145 = v138 - v142
	if v145 != 0 {
		v137 = v137 + v142
		v138 = v145
		goto L31
	} else {
		goto L36
	}
L36:
	;
	goto L32
L37:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v160 == int32(3) {
		goto L2
	} else {
		goto L38
	}
L38:
	;
	v164 = l0 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v164
	if base.Ui32(int32(79)) < base.Ui32(l2) {
		goto L2
	} else {
		goto L39
	}
L39:
	;
	if l2 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	base.MemoryCopy(m, v164, l1, l2)
	goto L42
L41:
	;
	goto L42
L42:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v170 = v169 + l2
	v171 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v170 + v171
	v174 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 1))) = uint8(v174)
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v171
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v177 + l2 + v171
	goto L1
L43:
	;
	return int32(0)
L44:
	;
	v190 = l0 + int32(104)
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if base.Ui32(v191) < base.Ui32(v192+int32(1)) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	if base.Ui32(l2+v209) <= base.Ui32(v210) {
		goto L51
	} else {
		goto L52
	}
L46:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v196 + int32(1)
	v209 = v192
	v210 = v191
	goto L45
L47:
	;
	goto L48
L48:
	;
	v200 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 15, 1))) = uint8(v200)
	v205 = F__ZN6String6appendEPKcm(m, v190, v10+int32(15), int32(1))
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L43
	} else {
		goto L49
	}
L49:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v209 = v208
	v210 = v207
	goto L45
L50:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if base.Ui32(v228+int32(3)) <= base.Ui32(v227) {
		goto L59
	} else {
		goto L60
	}
L51:
	;
	v213 = F__ZN6String6appendEPKcm(m, v190, l1, l2)
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L43
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	if base.Ui32(v209) < base.Ui32(v210) {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	goto L50
L55:
	;
	v216 = v210 - v209
	v217 = F__ZN6String6appendEPKcm(m, v190, l1, v216)
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L43
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v223 + l2
	goto L50
L58:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v219 + (l2 - v216)
	goto L50
L59:
	;
	v234 = F__ZN6String6appendEPKcm(m, v190, int32(8929853), int32(3))
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L43
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	if base.Ui32(v228) < base.Ui32(v227) {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	goto L1
L63:
	;
	v238 = v227 - v228
	v239 = F__ZN6String6appendEPKcm(m, v190, int32(8929853), v238)
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L43
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v246 + int32(3)
	goto L1
L66:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v241 - v238 + int32(3)
	goto L1
}
func F__ZN11Json_writer16add_unquoted_strEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v22 int32
	_ = v22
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
	var v38 int32
	_ = v38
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
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v7 != int32(2) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	F__ZN29Single_line_formatting_helper17disable_and_flushEv(m, l0+int32(8))
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L42
	} else {
		goto L43
	}
L2:
	;
	v10 = int32(0)
	if l1&int32(3) == v10 {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	if v157 != 0 {
		goto L1
	} else {
		goto L37
	}
L4:
	;
	v157 = int32(0)
	goto L3
L5:
	;
	v135 = v127
	v136 = v128
	goto L31
L6:
	;
	if v82 == int32(0) {
		goto L4
	} else {
		goto L22
	}
L7:
	;
	v80 = l1
	v81 = l2
	v82 = base.B2i32(l2 != v10)
	goto L6
L8:
	;
	if l2 == int32(0) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v22 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v127 = l1
	v128 = l2
	goto L5
L11:
	;
	goto L12
L12:
	;
	v26 = int32(1)
	v27 = l2 - v26
	v28 = int32(0)
	v29 = base.B2i32(v27 != v28)
	v31 = l1 + v26
	if v31&int32(3) == v28 {
		v80 = v31
		v81 = v27
		v82 = v29
		goto L6
	} else {
		goto L13
	}
L13:
	;
	if v27 == int32(0) {
		v80 = v31
		v81 = v27
		v82 = v29
		goto L6
	} else {
		goto L14
	}
L14:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	if v38 == int32(0) {
		v127 = v31
		v128 = v27
		goto L5
	} else {
		goto L15
	}
L15:
	;
	v42 = int32(2)
	v43 = l2 - v42
	v44 = int32(0)
	v45 = base.B2i32(v43 != v44)
	v47 = l1 + v42
	if v47&int32(3) == v44 {
		v80 = v47
		v81 = v43
		v82 = v45
		goto L6
	} else {
		goto L16
	}
L16:
	;
	if v43 == int32(0) {
		v80 = v47
		v81 = v43
		v82 = v45
		goto L6
	} else {
		goto L17
	}
L17:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
	if v54 == int32(0) {
		v127 = v47
		v128 = v43
		goto L5
	} else {
		goto L18
	}
L18:
	;
	v58 = int32(3)
	v59 = l2 - v58
	v60 = int32(0)
	v61 = base.B2i32(v59 != v60)
	v63 = l1 + v58
	if v63&v58 == v60 {
		v80 = v63
		v81 = v59
		v82 = v61
		goto L6
	} else {
		goto L19
	}
L19:
	;
	if v59 == int32(0) {
		v80 = v63
		v81 = v59
		v82 = v61
		goto L6
	} else {
		goto L20
	}
L20:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	if v70 == int32(0) {
		v127 = v63
		v128 = v59
		goto L5
	} else {
		goto L21
	}
L21:
	;
	v74 = int32(4)
	v77 = l2 - v74
	v80 = l1 + v74
	v81 = v77
	v82 = base.B2i32(v77 != int32(0))
	goto L6
L22:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
	if v85 == int32(0) {
		v119 = v80
		v120 = v81
		goto L23
	} else {
		goto L24
	}
L23:
	;
	if v120 == int32(0) {
		goto L4
	} else {
		goto L30
	}
L24:
	;
	if base.Ui32(v81) < base.Ui32(int32(4)) {
		v119 = v80
		v120 = v81
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v98 = v80
	v99 = v81
	goto L26
L26:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	v103 = v102 ^ int32(0)
	v106 = int32(-2139062144)
	if (int32(16843008)-v103|v103)&v106 != v106 {
		v127 = v98
		v128 = v99
		goto L5
	} else {
		goto L28
	}
L27:
	;
	v119 = v111
	v120 = v113
	goto L23
L28:
	;
	v110 = int32(4)
	v111 = v98 + v110
	v113 = v99 - v110
	if base.Ui32(int32(3)) < base.Ui32(v113) {
		v98 = v111
		v99 = v113
		goto L26
	} else {
		goto L29
	}
L29:
	;
	goto L27
L30:
	;
	v127 = v119
	v128 = v120
	goto L5
L31:
	;
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))))
	if int32(0) == v138 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	goto L4
L33:
	;
	v157 = v135
	goto L3
L34:
	;
	goto L35
L35:
	;
	v140 = int32(1)
	v143 = v136 - v140
	if v143 != 0 {
		v135 = v135 + v140
		v136 = v143
		goto L31
	} else {
		goto L36
	}
L36:
	;
	goto L32
L37:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(l2+v158-int32(77)) < base.Ui32(int32(-81)) {
		goto L1
	} else {
		goto L38
	}
L38:
	;
	if l2 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	base.MemoryCopy(m, v164, l1, l2)
	goto L41
L40:
	;
	goto L41
L41:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v167 = v166 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v167 + int32(1)
	v171 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))) = uint8(v171)
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = l2 + v173 + int32(4)
	return
L42:
	;
	return
L43:
	;
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))))
	if v182 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	F__ZN11Json_writer13start_elementEv(m, l0)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L42
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	v188 = l0 + int32(104)
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if base.Ui32(v190+l2) <= base.Ui32(v189) {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	goto L46
L48:
	;
	v207 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))) = uint8(v207)
	return
L49:
	;
	v193 = F__ZN6String6appendEPKcm(m, v188, l1, l2)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L42
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	if base.Ui32(v190) < base.Ui32(v189) {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	goto L48
L53:
	;
	v196 = v189 - v190
	v197 = F__ZN6String6appendEPKcm(m, v188, l1, v196)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L42
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v203 + l2
	goto L48
L56:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v199 + (l2 - v196)
	goto L48
}
func F__ZN11Json_writer7add_strEPKc(m *base.Module, l0 int32, l1 int32) {
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	v3 = F_strlen(m, l1)
	F__ZN11Json_writer7add_strEPKcm(m, l0, l1, v3)
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		return
	}
}

package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_hash_delete(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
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
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int64
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int64
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v167 int64
	_ = v167
	var v169 int64
	_ = v169
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int64
	_ = v213
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v243 int64
	_ = v243
	var v249 int32
	_ = v249
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v288 int32
	_ = v288
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	v19 = m.G0
	v21 = v19 - int32(16)
	m.G0 = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v23 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v21 + int32(16)
	return v309
L2:
	;
	v309 = int32(1)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v29 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v46 = m.T0[v45].(func(*base.Module, int32, int32, int32) int32)(m, v44, v43, v42)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L9
	} else {
		goto L12
	}
L6:
	;
	v33 = m.T0[v29].(func(*base.Module, int32, int32, int32) int32)(m, l1, v21+int32(12), int32(0))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v38
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v42 = v38
	v43 = l1 + v40
	goto L5
L9:
	;
	return int32(0)
L10:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	v42 = v37
	v43 = v33
	goto L5
L11:
	;
	v110 = int32(1)
	v111 = v56 - v110
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v111
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v115 = int32(base.Ui32(v113) >> (uint(v110) % 32))
	if base.Ui32(v111) < base.Ui32(v115) {
		goto L25
	} else {
		goto L26
	}
L12:
	;
	v48 = int32(1)
	v49 = v28 - v48
	v50 = v46 & v49
	v54 = int32(base.Ui32(v28)>>(uint(v48)%32)) - v48
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v50) < base.Ui32(v56) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v58 = v50
	goto L15
L14:
	;
	v58 = v46 & v54
	goto L15
L15:
	;
	v61 = v27 + v58*int32(12)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
	if l1 == v62 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v94 = v61
	v95 = int32(0)
	v97 = v58
	goto L11
L17:
	;
	goto L18
L18:
	;
	v67 = v61
	goto L19
L19:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	if v83 != int32(-1) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v309 = int32(1)
	goto L1
L21:
	;
	v88 = v27 + v83*int32(12)
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 4)))
	if l1 != v89 {
		v67 = v88
		goto L19
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	goto L20
L24:
	;
	v94 = v88
	v95 = v67
	v97 = v83
	goto L11
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v115
	goto L27
L26:
	;
	goto L27
L27:
	;
	v120 = v27 + v111*int32(12)
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	if v95 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v136 = l0 + int32(20)
	if v132 == v120 {
		goto L33
	} else {
		goto L34
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = v121
	v132 = v94
	v134 = v97
	goto L28
L30:
	;
	goto L31
L31:
	;
	if v121 == int32(-1) {
		v132 = v94
		v134 = v97
		goto L28
	} else {
		goto L32
	}
L32:
	;
	v127 = v27 + v121*int32(12)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4))) = v128
	v130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 8))) = v130
	v132 = v127
	v134 = v121
	goto L28
L33:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 4)))
	if v288 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L34:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v139 = int32(1)
	v140 = v138 - v139
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4)))
	v142 = v140 & v141
	v146 = int32(base.Ui32(v138)>>(uint(v139)%32)) - v139
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v142) < base.Ui32(v148) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v150 = v142
	goto L37
L36:
	;
	v150 = v146 & v141
	goto L37
L37:
	;
	v153 = v27 + v150*int32(12)
	if v132 == v153 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 8, 4))) = v155
	v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 8))) = v157
	goto L33
L39:
	;
	goto L40
L40:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4)))
	v160 = v159 & v140
	if base.Ui32(v160) < base.Ui32(v148) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v163 = v160
	goto L43
L42:
	;
	v163 = v146 & v159
	goto L43
L43:
	;
	if v163 != v150 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 8, 4))) = v165
	v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 8))) = v167
	v169 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 8))) = v169
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 8, 4))) = v171
	v176 = v163
	goto L47
L45:
	;
	goto L46
L46:
	;
	v198 = v141 & v49
	v201 = v148 + int32(1)
	if base.Ui32(v198) < base.Ui32(v201) {
		goto L51
	} else {
		goto L52
	}
L47:
	;
	v193 = v27 + v176*int32(12)
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
	if v194 != v150 {
		v176 = v194
		goto L47
	} else {
		goto L49
	}
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4))) = v134
	goto L33
L49:
	;
	goto L48
L50:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 8, 4))) = v241
	v243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 8))) = v243
	v249 = v150
	goto L64
L51:
	;
	v203 = v198
	goto L53
L52:
	;
	v203 = v141 & v54
	goto L53
L53:
	;
	v204 = v49 & v159
	if base.Ui32(v204) < base.Ui32(v201) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v207 = v204
	goto L56
L55:
	;
	v207 = v159 & v54
	goto L56
L56:
	;
	if v203 == v207 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	if v203 != v148 {
		goto L50
	} else {
		goto L60
	}
L58:
	;
	v210 = int32(-1)
	goto L59
L59:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 8, 4))) = v211
	v213 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 8))) = v213
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4)))
	v218 = v134
	goto L61
L60:
	;
	v210 = v150
	goto L59
L61:
	;
	v236 = v27 + v218*int32(12)
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4)))
	if v237 != v210 {
		v218 = v237
		goto L61
	} else {
		goto L63
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4))) = v215
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4))) = v134
	goto L33
L63:
	;
	goto L62
L64:
	;
	v265 = v27 + v249*int32(12)
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 4)))
	if v266 != v111 {
		v249 = v266
		goto L64
	} else {
		goto L66
	}
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 4))) = v134
	goto L33
L66:
	;
	goto L65
L67:
	;
	v301 = int32(0)
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v302 == v301 {
		v309 = v301
		goto L1
	} else {
		goto L71
	}
L68:
	;
	goto L67
L69:
	;
	goto L70
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 4))) = v288 - int32(1)
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 16, 4)))
	goto L67
L71:
	;
	m.T0[v302].(func(*base.Module, int32))(m, l1)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L9
	} else {
		goto L72
	}
L72:
	;
	v309 = v301
	goto L1
}
func F_my_hash_first_from_hash_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v137 int32
	_ = v137
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v160 int32
	_ = v160
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v15 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v160
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v137
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+int32(8))), 0, 4)))
	v160 = v149
	goto L1
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(-1)
	v160 = int32(0)
	goto L1
L4:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v19 = int32(1)
	v21 = (v18 - v19) & l1
	if base.Ui32(v21) < base.Ui32(v15) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v28 = v21
	goto L7
L6:
	;
	v28 = (int32(base.Ui32(v18)>>(uint(v19)%32)) - v19) & l1
	goto L7
L7:
	;
	if l3 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v32 = v31
	goto L10
L9:
	;
	v32 = l3
	goto L10
L10:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v36 = v33 + v28*int32(12)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(8))), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v40 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 108, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
	v59 = m.T0[v58].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v55, v53, v54, l2, v32, int32(0))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L15
	} else {
		goto L17
	}
L12:
	;
	v44 = m.T0[v40].(func(*base.Module, int32, int32, int32) int32)(m, v39, v13+int32(12), int32(1))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v49
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v53 = v39 + v51
	v54 = v49
	goto L11
L15:
	;
	return int32(0)
L16:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v53 = v44
	v54 = v48
	goto L11
L17:
	;
	if v59 == int32(0) {
		v137 = v28
		v144 = v36
		goto L2
	} else {
		goto L18
	}
L18:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(4))), 0, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v67 = int32(1)
	v69 = v65 & (v66 - v67)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v69) < base.Ui32(v75) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v77 = v69
	goto L21
L20:
	;
	v77 = (int32(base.Ui32(v66)>>(uint(v67)%32)) - v67) & v65
	goto L21
L21:
	;
	if v77 != v28 {
		goto L3
	} else {
		goto L22
	}
L22:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if v79 == int32(-1) {
		goto L3
	} else {
		goto L23
	}
L23:
	;
	v83 = v79
	goto L24
L24:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v95 = v92 + v83*int32(12)
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+int32(8))), 0, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v99 != 0 {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L3
L26:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 108, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 4)))
	v116 = m.T0[v115].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v112, v110, v111, l2, v32, int32(0))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L15
	} else {
		goto L31
	}
L27:
	;
	v103 = m.T0[v99].(func(*base.Module, int32, int32, int32) int32)(m, v98, v13+int32(12), int32(1))
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L15
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v106
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v110 = v98 + v108
	v111 = v106
	goto L26
L30:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v110 = v103
	v111 = v105
	goto L26
L31:
	;
	if v116 == int32(0) {
		v137 = v83
		v144 = v95
		goto L2
	} else {
		goto L32
	}
L32:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	if v120 != int32(-1) {
		v83 = v120
		goto L24
	} else {
		goto L33
	}
L33:
	;
	goto L25
}
func F_my_hash_sort_ucs2_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v83 int32
	_ = v83
	if l3 < int32(2) {
		v35 = l3
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v46 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L2:
	;
	v43 = v35
	goto L1
L3:
	;
	v13 = l3
	goto L4
L4:
	;
	v17 = l2 + v13
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17-int32(1))), 0, 1))))
	if v20 != int32(32) {
		v35 = v13
		goto L2
	} else {
		goto L6
	}
L5:
	;
	v43 = v29
	goto L1
L6:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17-int32(2))), 0, 1))))
	if v25 != 0 {
		v35 = v13
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v29 = v13 - int32(2)
	if base.B2i32(v13 < int32(4)) == int32(0) {
		v13 = v29
		goto L4
	} else {
		goto L8
	}
L8:
	;
	goto L5
L9:
	;
	if v43 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	m.T0[v46].(func(*base.Module, int32, int32, int32))(m, l0, l2, v43)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L18
	} else {
		goto L19
	}
L12:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v53 = v50
	v54 = l2
	v55 = v51
	goto L15
L13:
	;
	goto L14
L14:
	;
	return
L15:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	v61 = v53 + int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v61
	v70 = v59*(v53+v55&int32(63)) + v55<<(uint(int32(8))%32) ^ v55
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v70
	v73 = v54 + int32(1)
	if base.Ui32(v73) < base.Ui32(l2+v43) {
		v53 = v61
		v54 = v73
		v55 = v70
		goto L15
	} else {
		goto L17
	}
L16:
	;
	goto L14
L17:
	;
	goto L16
L18:
	;
	return
L19:
	;
	return
}
func F_my_hash_sort_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	if l3 < int32(4) {
		v39 = l3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	F_my_hash_sort_utf32_nopad(m, l0, l1, l2, v39)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L10
	} else {
		goto L11
	}
L2:
	;
	v14 = l3
	goto L3
L3:
	;
	v17 = v14 + (l2 - int32(4))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(3))), 0, 1))))
	if v20 != int32(32) {
		v39 = v14
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v39 = v33
	goto L1
L5:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(2))), 0, 1))))
	if v25 != 0 {
		v39 = v14
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(1))), 0, 1))))
	if v28 != 0 {
		v39 = v14
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	if v29 != 0 {
		v39 = v14
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v33 = v14 - int32(4)
	if base.B2i32(v14 < int32(8)) == int32(0) {
		v14 = v33
		goto L3
	} else {
		goto L9
	}
L9:
	;
	goto L4
L10:
	;
	return
L11:
	;
	return
}

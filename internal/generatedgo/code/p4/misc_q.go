package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_qsort(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v33 int32
	_ = v33
	var __phi33 int32
	_ = __phi33
	var v34 int32
	_ = v34
	var __phi34 int32
	_ = __phi34
	var v35 int32
	_ = v35
	var __phi35 int32
	_ = __phi35
	var v41 int32
	_ = v41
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
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	v5 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(208)
	m.G0 = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8))) = int64(1)
	v19 = l1 * l2
	if v19 == v5 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v15 + int32(208)
	return
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = l2
	__phi33 = v15 + int32(16) | int32(8)
	__phi34 = l2
	__phi35 = l2
	v33 = __phi33
	v34 = __phi34
	v35 = __phi35
	goto L3
L3:
	;
	v41 = l2 + v35 + v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v41
	if base.Ui32(v41) < base.Ui32(v19) {
		__phi33 = v33 + int32(4)
		__phi34 = v41
		__phi35 = v34
		v33 = __phi33
		v34 = __phi34
		v35 = __phi35
		goto L3
	} else {
		goto L5
	}
L4:
	;
	if v19-l2 <= int32(0) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L4
L6:
	;
	F_trinkle(m, v149, l2, l3, v15+int32(8), v154, int32(0), v15+int32(16))
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L16
	} else {
		goto L37
	}
L7:
	;
	v149 = l0
	v154 = int32(1)
	v155 = int32(0)
	goto L6
L8:
	;
	goto L9
L9:
	;
	v53 = int32(1)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	v60 = l0
	v61 = v57
	v65 = v53
	v66 = v56
	v67 = v53
	v68 = l2 * (l1 - v53)
	v69 = v5
	goto L10
L10:
	;
	v72 = int32(3)
	if v67&v72 == v72 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v149 = v147
	v154 = v142
	v155 = v138
	goto L6
L12:
	;
	v144 = v139 | int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v144
	v147 = v60 + l2
	if base.Ui32(v147) < base.Ui32(l0+v19-l2) {
		v60 = v147
		v61 = v144
		v65 = v142
		v66 = v138
		v67 = v144
		v68 = v68 - l2
		v69 = v138
		goto L10
	} else {
		goto L36
	}
L13:
	;
	F_sift(m, v60, l2, l3, v65, v15+int32(16))
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	v93 = v65 - int32(1)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(16)+v93<<(uint(int32(2))%32))), 0, 4)))
	if base.Ui32(v68) <= base.Ui32(v97) {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	return
L17:
	;
	v80 = int32(2)
	v81 = int32(base.Ui32(v69) >> (uint(v80) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v81
	v138 = v81
	v139 = v69<<(uint(int32(30))%32) | int32(base.Ui32(v67)>>(uint(v80)%32))
	v142 = v65 + v80
	goto L12
L18:
	;
	if v65 == int32(1) {
		goto L24
	} else {
		goto L25
	}
L19:
	;
	F_trinkle(m, v60, l2, l3, v15+int32(8), v65, int32(0), v15+int32(16))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L16
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	F_sift(m, v60, l2, l3, v65, v15+int32(16))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L16
	} else {
		goto L23
	}
L22:
	;
	goto L18
L23:
	;
	goto L18
L24:
	;
	v112 = int32(1)
	v116 = v69<<(uint(v112)%32) | int32(base.Ui32(v67)>>(uint(int32(31))%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v116
	v138 = v116
	v139 = v67 << (uint(v112) % 32)
	v142 = int32(0)
	goto L12
L25:
	;
	goto L26
L26:
	;
	v122 = base.B2i32(base.Ui32(int32(31)) < base.Ui32(v93))
	if base.Ui32(int32(31)) < base.Ui32(v93) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v123 = v61
	goto L29
L28:
	;
	v123 = v66
	goto L29
L29:
	;
	if base.Ui32(int32(31)) < base.Ui32(v93) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v126 = v65 - int32(33)
	goto L32
L31:
	;
	v126 = v93
	goto L32
L32:
	;
	if base.Ui32(int32(31)) < base.Ui32(v93) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v129 = int32(0)
	goto L35
L34:
	;
	v129 = v67
	goto L35
L35:
	;
	v133 = v123<<(uint(v126)%32) | int32(base.Ui32(v129)>>(uint(int32(32)-v126)%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v133
	v138 = v133
	v139 = v129 << (uint(v126) % 32)
	v142 = int32(1)
	goto L12
L36:
	;
	goto L11
L37:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	if v154 != int32(1) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v176 = int32(0) - l2
	v178 = v149 + v176
	v183 = v154
	v184 = v155
	v185 = v168
	goto L42
L39:
	;
	if v168 != int32(1) {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	if v155 == int32(0) {
		goto L1
	} else {
		goto L41
	}
L41:
	;
	goto L38
L42:
	;
	if v183 <= int32(1) {
		goto L47
	} else {
		goto L48
	}
L43:
	;
	goto L1
L44:
	;
	v286 = v178 + v176
	if v281 != int32(1) {
		v178 = v286
		v183 = v281
		v184 = v282
		v185 = v283
		goto L42
	} else {
		goto L59
	}
L45:
	;
	v271 = int32(base.Ui32(v270) >> (uint(v268) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v271
	v277 = v270<<(uint(int32(32)-v268)%32) | int32(base.Ui32(v267)>>(uint(v268)%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v277
	v281 = v183 + v269
	v282 = v271
	v283 = v277
	goto L44
L46:
	;
	v267 = v184
	v268 = v263 - int32(32)
	v269 = v263
	v270 = int32(0)
	goto L45
L47:
	;
	v194 = base.I32_ctz(v185 - int32(1))
	if v194 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	goto L49
L49:
	;
	v205 = int32(2)
	v208 = int32(base.Ui32(v185) >> (uint(int32(30)) % 32))
	v209 = v184<<(uint(v205)%32) | v208
	v210 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = int32(base.Ui32(v209) >> (uint(v210) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v185<<(uint(v210)%32)&int32(2147483646) | v208<<(uint(int32(31))%32) ^ int32(3)
	v226 = v15 + int32(16)
	v228 = v183 - v205
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226+v228<<(uint(v205)%32))), 0, 4)))
	F_trinkle(m, v178-v232, l2, l3, v15+int32(8), v183-v210, v210, v226)
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L16
	} else {
		goto L57
	}
L50:
	;
	v197 = base.I32_ctz(v184)
	if v197 != 0 {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	goto L52
L52:
	;
	v202 = int32(32)
	if base.Ui32(v202) <= base.Ui32(v194) {
		v263 = v202
		goto L46
	} else {
		goto L56
	}
L53:
	;
	v263 = v197 + int32(32)
	goto L46
L54:
	;
	goto L55
L55:
	;
	v200 = int32(0)
	v267 = v185
	v268 = v200
	v269 = v200
	v270 = v184
	goto L45
L56:
	;
	v267 = v185
	v268 = v194
	v269 = v194
	v270 = v184
	goto L45
L57:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v209&int32(-2) | int32(base.Ui32(v243)>>(uint(int32(31))%32))
	v248 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v243<<(uint(v248)%32) | v248
	F_trinkle(m, v178, l2, l3, v15+int32(8), v228, v248, v15+int32(16))
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L16
	} else {
		goto L58
	}
L58:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	v281 = v228
	v282 = v260
	v283 = v261
	goto L44
L59:
	;
	if v283 != int32(1) {
		v178 = v286
		v183 = v281
		v184 = v282
		v185 = v283
		goto L42
	} else {
		goto L60
	}
L60:
	;
	if v282 != 0 {
		v178 = v286
		v183 = v281
		v184 = v282
		v185 = v283
		goto L42
	} else {
		goto L61
	}
L61:
	;
	goto L43
}
func F_query_cache_invalidate_by_MyISAM_filename(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	v5 = m.G0
	v7 = v5 - int32(928)
	m.G0 = v7
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407504, 0, 4)))
	if v10 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v13 = int32(12079)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 400, 2))) = uint16(v13)
	v17 = int32(2)
	v18 = v7 + int32(400) | v17
	v19 = int32(8953159)
	v22 = F_fn_format(m, v18, l0, v19, v19, v17)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	m.G0 = v7 + int32(928)
	return
L4:
	;
	return
L5:
	;
	v30 = v18
	v31 = v18 - int32(1)
	goto L7
L6:
	;
	v44 = v31 - v18 + int32(1) + (v7 + int32(400))
	v46 = int32(0)
	goto L14
L7:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	if v33 != int32(47) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v30 = v30 + int32(1)
	v31 = v39
	goto L7
L10:
	;
	if v33 != 0 {
		v39 = v31
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v39 = v30
	goto L9
L13:
	;
	goto L6
L14:
	;
	v51 = v46 - int32(1)
	v52 = v51 + v44
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
	if v53 != int32(47) {
		v46 = v51
		goto L14
	} else {
		goto L16
	}
L15:
	;
	v58 = int32(192)
	v60 = int32(0) - v51
	if base.Ui32(v58) <= base.Ui32(v60) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L15
L17:
	;
	v63 = v58
	goto L19
L18:
	;
	v63 = v60
	goto L19
L19:
	;
	if v63 != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L31
L21:
	;
	goto L20
L22:
	;
	v65 = v7
	v66 = v52 + int32(1)
	v67 = v63
	goto L25
L23:
	;
	v79 = v7
	goto L24
L24:
	;
	v83 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))) = uint8(v83)
	v85 = v79
	goto L21
L25:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))) = uint8(v69)
	if v69 == int32(0) {
		v85 = v65
		goto L21
	} else {
		goto L27
	}
L26:
	;
	v79 = v74
	goto L24
L27:
	;
	v73 = int32(1)
	v74 = v65 + v73
	v78 = v67 - v73
	if v78 != 0 {
		v65 = v74
		v66 = v66 + v73
		v67 = v78
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	v119 = m.G1
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(372))), 0, 4)))
	goto L38
L30:
	;
	goto L29
L31:
	;
	v95 = v85 + int32(1)
	v96 = v44 + int32(2)
	v97 = int32(192)
	goto L34
L33:
	;
	v113 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 1))) = uint8(v113)
	v115 = v104
	goto L30
L34:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))) = uint8(v99)
	if v99 == int32(0) {
		v115 = v95
		goto L30
	} else {
		goto L36
	}
L35:
	;
	goto L33
L36:
	;
	v103 = int32(1)
	v104 = v95 + v103
	v108 = v97 - v103
	if v108 != 0 {
		v95 = v104
		v96 = v96 + v103
		v97 = v108
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	F__ZN11Query_cache16invalidate_tableEP3THDPhm(m, v122, v7, v115-v7+int32(1))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L4
	} else {
		goto L39
	}
L39:
	;
	goto L3
}
func F_queue_remove(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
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
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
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
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v260 int32
	_ = v260
	var v272 int32
	_ = v272
	var v282 int32
	_ = v282
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = int32(2)
	v15 = l1 << (uint(v14) % 32)
	v16 = v13 + v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v19 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v18 - v19
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v18<<(uint(v14)%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v25
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v15)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v34 = int32(base.Ui32(v32) >> (uint(v19) % 32))
	if base.Ui32(v34) < base.Ui32(l1) {
		v260 = l1
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v17
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+l1<<(uint(int32(2))%32))), 0, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v40-int32(1))), 0, 4))) = l1
	F_insert_at(m, l0, v31, l1)
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L12
	} else {
		goto L58
	}
L3:
	;
	F_insert_at(m, l0, v31, v260)
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L12
	} else {
		goto L57
	}
L4:
	;
	v37 = l1 << (uint(int32(1)) % 32)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v39 = v31 + v38
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v40 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v202 = v65
	goto L47
L6:
	;
	if base.Ui32(v37) < base.Ui32(v32) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	if base.Ui32(v37) < base.Ui32(v32) {
		goto L21
	} else {
		goto L22
	}
L9:
	;
	v43 = v37 | int32(1)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v45 = int32(2)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v37<<(uint(v45)%32))), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v43<<(uint(v45)%32))), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v56 = m.T0[v55].(func(*base.Module, int32, int32, int32) int32)(m, v44, v48+v38, v53+v38)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v65 = v37
	goto L11
L11:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v69 = v65 << (uint(int32(2)) % 32)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+v70)), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v75 = m.T0[v74].(func(*base.Module, int32, int32, int32) int32)(m, v67, v72+v38, v39)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L12
	} else {
		goto L17
	}
L12:
	;
	return int32(0)
L13:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if int32(0) < v56*v60 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v64 = v43
	goto L16
L15:
	;
	v64 = v37
	goto L16
L16:
	;
	v65 = v64
	goto L11
L17:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if int32(0) <= v75*v78 {
		goto L2
	} else {
		goto L18
	}
L18:
	;
	v83 = l1 << (uint(int32(2)) % 32)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+v69)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+v83)), 0, 4))) = v86
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+v83)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v40-int32(1))), 0, 4))) = l1
	if base.Ui32(v65) <= base.Ui32(v34) {
		goto L5
	} else {
		goto L19
	}
L19:
	;
	F_insert_at(m, l0, v31, v65)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L12
	} else {
		goto L20
	}
L20:
	;
	goto L1
L21:
	;
	v100 = v37 | int32(1)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v102 = int32(2)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v37<<(uint(v102)%32))), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v100<<(uint(v102)%32))), 0, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v113 = m.T0[v112].(func(*base.Module, int32, int32, int32) int32)(m, v101, v105+v38, v110+v38)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L12
	} else {
		goto L24
	}
L22:
	;
	v120 = v37
	goto L23
L23:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v124 = v120 << (uint(int32(2)) % 32)
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124+v125)), 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v130 = m.T0[v129].(func(*base.Module, int32, int32, int32) int32)(m, v122, v127+v38, v39)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L12
	} else {
		goto L28
	}
L24:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if int32(0) < v113*v115 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v119 = v100
	goto L27
L26:
	;
	v119 = v37
	goto L27
L27:
	;
	v120 = v119
	goto L23
L28:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if int32(0) <= v130*v133 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+l1<<(uint(int32(2))%32))), 0, 4))) = v31
	F_insert_at(m, l0, v31, l1)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L12
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v124)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+l1<<(uint(int32(2))%32))), 0, 4))) = v147
	if base.Ui32(v34) < base.Ui32(v120) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	goto L1
L33:
	;
	F_insert_at(m, l0, v31, v120)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L12
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v152 = v120
	goto L37
L36:
	;
	goto L1
L37:
	;
	v165 = v152 << (uint(int32(1)) % 32)
	if base.Ui32(v165) < base.Ui32(v32) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v260 = v189
	goto L3
L39:
	;
	v168 = v165 | int32(1)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v171 = int32(2)
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+v165<<(uint(v171)%32))), 0, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+v168<<(uint(v171)%32))), 0, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v182 = m.T0[v181].(func(*base.Module, int32, int32, int32) int32)(m, v169, v174+v38, v179+v38)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L12
	} else {
		goto L42
	}
L40:
	;
	v189 = v165
	goto L41
L41:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v193 = int32(2)
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+v189<<(uint(v193)%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+v152<<(uint(v193)%32))), 0, 4))) = v199
	if base.Ui32(v189) <= base.Ui32(v34) {
		v152 = v189
		goto L37
	} else {
		goto L46
	}
L42:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if int32(0) < v182*v184 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v188 = v168
	goto L45
L44:
	;
	v188 = v165
	goto L45
L45:
	;
	v189 = v188
	goto L41
L46:
	;
	goto L38
L47:
	;
	v215 = v202 << (uint(int32(1)) % 32)
	if base.Ui32(v215) < base.Ui32(v32) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v260 = v239
	goto L3
L49:
	;
	v218 = v215 | int32(1)
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v221 = int32(2)
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+v215<<(uint(v221)%32))), 0, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+v218<<(uint(v221)%32))), 0, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v232 = m.T0[v231].(func(*base.Module, int32, int32, int32) int32)(m, v219, v224+v38, v229+v38)
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L12
	} else {
		goto L52
	}
L50:
	;
	v239 = v215
	goto L51
L51:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v243 = int32(2)
	v244 = v202 << (uint(v243) % 32)
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v239<<(uint(v243)%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v244)), 0, 4))) = v249
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251+v244)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253+v40-int32(1))), 0, 4))) = v202
	if base.Ui32(v239) <= base.Ui32(v34) {
		v202 = v239
		goto L47
	} else {
		goto L56
	}
L52:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if int32(0) < v232*v234 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v238 = v218
	goto L55
L54:
	;
	v238 = v215
	goto L55
L55:
	;
	v239 = v238
	goto L51
L56:
	;
	goto L48
L57:
	;
	goto L1
L58:
	;
	goto L1
}

package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_wildcmp_bin_impl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
	var v203 int32
	_ = v203
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v248 int32
	_ = v248
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966744, 0, 4)))
	if v13 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v25 = l0
	v27 = l2
	v35 = int32(-1)
	goto L7
L2:
	;
	v16 = m.T0[v13].(func(*base.Module, int32) int32)(m, l7)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v16 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	return int32(1)
L6:
	;
	return v248
L7:
	;
	if v27 != l3 {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	v149 = int32(0)
	v151 = v138 + int32(1)
	if v151 == l3 {
		v248 = v149
		goto L6
	} else {
		goto L46
	}
L9:
	;
	if l6 != base.I32_extend8_s(v144) {
		v25 = v136
		v27 = v138
		v35 = v91
		goto L7
	} else {
		goto L45
	}
L10:
	;
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
	v136 = v97 + int32(1)
	v138 = v99
	v144 = v135
	goto L9
L11:
	;
	v37 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	v38 = base.B2i32(l5 == v37)
	if l6 == v37 {
		v81 = v25
		v83 = v27
		v89 = v37
		v90 = v38
		v91 = v35
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v130 = v25
	goto L13
L13:
	;
	return base.B2i32(v130 != l1)
L14:
	;
	if v90 == int32(0) {
		v136 = v81
		v138 = v83
		v144 = v89
		goto L9
	} else {
		goto L36
	}
L15:
	;
	if l5 == v37 {
		v81 = v25
		v83 = v27
		v89 = v37
		v90 = v38
		v91 = v35
		goto L14
	} else {
		goto L16
	}
L16:
	;
	if v25 == l1 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	return int32(1)
L18:
	;
	goto L19
L19:
	;
	v44 = v25
	v46 = v27
	v52 = v37
	goto L21
L20:
	;
	v81 = v44 + int32(1)
	v83 = v66
	v89 = v68
	v90 = base.B2i32(l5 == v68)
	v91 = v55
	goto L14
L21:
	;
	v55 = int32(1)
	v57 = v46 + v55
	if l3 != v57 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	return base.B2i32(v44+int32(1) != l1)
L23:
	;
	v59 = v57
	goto L25
L24:
	;
	v59 = v46
	goto L25
L25:
	;
	if l4 == v52 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v61 = v59
	goto L28
L27:
	;
	v61 = v46
	goto L28
L28:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))))
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
	if v62 != v63 {
		v248 = v55
		goto L6
	} else {
		goto L29
	}
L29:
	;
	v66 = v61 + int32(1)
	if l3 != v66 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v68 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
	if l6 == v68 {
		goto L20
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	goto L22
L33:
	;
	if l5 == v68 {
		goto L20
	} else {
		goto L34
	}
L34:
	;
	v72 = v44 + int32(1)
	if v72 == l1 {
		v248 = v55
		goto L6
	} else {
		goto L35
	}
L35:
	;
	v44 = v72
	v46 = v66
	v52 = v68
	goto L21
L36:
	;
	if v81 == l1 {
		v248 = v91
		goto L6
	} else {
		goto L37
	}
L37:
	;
	v97 = v81
	v99 = v83 + int32(1)
	goto L38
L38:
	;
	if base.Ui32(l3) <= base.Ui32(v99) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	if v99 != l3 {
		goto L10
	} else {
		goto L44
	}
L40:
	;
	goto L39
L41:
	;
	v109 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
	if l5 != v109 {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v111 = int32(1)
	v114 = v97 + v111
	if l1 != v114 {
		v97 = v114
		v99 = v99 + v111
		goto L38
	} else {
		goto L43
	}
L43:
	;
	v248 = v91
	goto L6
L44:
	;
	v130 = v97 + int32(1)
	goto L13
L45:
	;
	goto L8
L46:
	;
	v153 = v136
	v155 = v151
	goto L48
L47:
	;
	v248 = int32(-1)
	goto L6
L48:
	;
	v164 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))))
	if v164 != l6 {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	if v153 == l1 {
		goto L47
	} else {
		goto L57
	}
L50:
	;
	goto L49
L51:
	;
	if l5 != v164 {
		goto L50
	} else {
		goto L54
	}
L52:
	;
	v170 = v153
	goto L53
L53:
	;
	v172 = v155 + int32(1)
	if v172 != l3 {
		v153 = v170
		v155 = v172
		goto L48
	} else {
		goto L56
	}
L54:
	;
	if v153 == l1 {
		goto L47
	} else {
		goto L55
	}
L55:
	;
	v170 = v153 + int32(1)
	goto L53
L56:
	;
	v248 = v149
	goto L6
L57:
	;
	if l4 != v164&int32(255) {
		v182 = v155
		v183 = v164
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v185 = int32(1)
	v191 = v153
	goto L61
L59:
	;
	v179 = v155 + int32(1)
	if v179 == l3 {
		v182 = v155
		v183 = v164
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))))
	v182 = v179
	v183 = v181
	goto L58
L61:
	;
	if v191 == l1 {
		goto L47
	} else {
		goto L63
	}
L62:
	;
	goto L47
L63:
	;
	v203 = v191
	goto L64
L64:
	;
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 1))))
	if v183&int32(255) != v214 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v220 = v203 + int32(1)
	v221 = F_my_wildcmp_bin_impl(m, v220, l1, v182+v185, l3, l4, l5, l6, l7+v185)
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L3
	} else {
		goto L70
	}
L66:
	;
	v217 = v203 + int32(1)
	if v217 != l1 {
		v203 = v217
		goto L64
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	goto L65
L69:
	;
	goto L47
L70:
	;
	if v221 <= int32(0) {
		v248 = v221
		goto L6
	} else {
		goto L71
	}
L71:
	;
	if v220 != l1 {
		v191 = v220
		goto L61
	} else {
		goto L72
	}
L72:
	;
	goto L62
}
func F_my_wildcmp_mb2_or_mb4_general_ci_impl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	var v267 int32
	_ = v267
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v306 int32
	_ = v306
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v325 int32
	_ = v325
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v352 int32
	_ = v352
	v20 = m.G0
	v22 = v20 - int32(16)
	m.G0 = v22
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966744, 0, 4)))
	if v25 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v22 + int32(16)
	return v352
L2:
	;
	v27 = m.T0[v25].(func(*base.Module, int32) int32)(m, l8)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	if l3 != l4 {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	return int32(0)
L6:
	;
	if v27 != 0 {
		v352 = int32(1)
		goto L1
	} else {
		goto L7
	}
L7:
	;
	goto L4
L8:
	;
	if v38 == l4 {
		goto L39
	} else {
		goto L40
	}
L9:
	;
	v36 = l1
	v38 = l3
	goto L12
L10:
	;
	v147 = l1
	goto L11
L11:
	;
	v352 = base.B2i32(v147 != l2)
	goto L1
L12:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 20, 4)))
	v58 = m.T0[v57].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v22+int32(8), v38, l4)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L5
	} else {
		goto L14
	}
L13:
	;
	v147 = v144
	goto L11
L14:
	;
	if v58 <= int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v352 = int32(1)
	goto L1
L16:
	;
	goto L17
L17:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	if v63 == l7 {
		goto L8
	} else {
		goto L18
	}
L18:
	;
	v66 = v38 + v58
	v68 = base.B2i32(l5 != v63) | base.B2i32(base.Ui32(l4) <= base.Ui32(v66))
	if v68 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 20, 4)))
	v76 = m.T0[v75].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v22+int32(8), v66, l4)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L5
	} else {
		goto L22
	}
L20:
	;
	v81 = v66
	goto L21
L21:
	;
	v84 = int32(1)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 20, 4)))
	v89 = m.T0[v88].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v22+int32(12), v36, l2)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L5
	} else {
		goto L24
	}
L22:
	;
	if v76 <= int32(0) {
		v352 = int32(1)
		goto L1
	} else {
		goto L23
	}
L23:
	;
	v81 = v66 + v76
	goto L21
L24:
	;
	if v89 <= int32(0) {
		v352 = v84
		goto L1
	} else {
		goto L25
	}
L25:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	if v68&base.B2i32(v93 == l6) == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v98 = int32(65533)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(68))), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	if base.Ui32(v102) < base.Ui32(v100) {
		v120 = v98
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L28
L28:
	;
	v144 = v36 + v89
	if v81 != l4 {
		v36 = v144
		v38 = v81
		goto L12
	} else {
		goto L38
	}
L29:
	;
	if base.Ui32(v102) < base.Ui32(v93) {
		v137 = v98
		goto L32
	} else {
		goto L33
	}
L30:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+int32(base.Ui32(v100)>>(uint(int32(6))%32))&int32(67108860))), 0, 4)))
	if v110 == int32(0) {
		v120 = v100
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v100&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v120 = v118
	goto L29
L32:
	;
	if v137 != v120 {
		v352 = v84
		goto L1
	} else {
		goto L37
	}
L33:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+int32(base.Ui32(v93)>>(uint(int32(6))%32))&int32(67108860))), 0, 4)))
	if v128 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v137 = v93
	goto L32
L35:
	;
	goto L36
L36:
	;
	v136 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+v93&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v137 = v136
	goto L32
L37:
	;
	goto L28
L38:
	;
	goto L13
L39:
	;
	v352 = int32(0)
	goto L1
L40:
	;
	goto L41
L41:
	;
	v169 = v36
	v171 = v38
	goto L43
L42:
	;
	if v169 == l2 {
		goto L55
	} else {
		goto L56
	}
L43:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 20, 4)))
	v192 = m.T0[v191].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v22+int32(8), v171, l4)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L5
	} else {
		goto L45
	}
L44:
	;
	v352 = int32(0)
	goto L1
L45:
	;
	if v192 <= int32(0) {
		v352 = int32(1)
		goto L1
	} else {
		goto L46
	}
L46:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	if l7 == v196 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v198 = v171 + v192
	if v198 != l4 {
		v171 = v198
		goto L43
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	if l6 != v196 {
		goto L42
	} else {
		goto L51
	}
L50:
	;
	v352 = int32(0)
	goto L1
L51:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 20, 4)))
	v207 = m.T0[v206].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v22+int32(12), v169, l2)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L5
	} else {
		goto L52
	}
L52:
	;
	if v207 <= int32(0) {
		v352 = int32(1)
		goto L1
	} else {
		goto L53
	}
L53:
	;
	v212 = v171 + v192
	if v212 != l4 {
		v169 = v169 + v207
		v171 = v212
		goto L43
	} else {
		goto L54
	}
L54:
	;
	goto L44
L55:
	;
	v352 = int32(-1)
	goto L1
L56:
	;
	goto L57
L57:
	;
	v217 = int32(1)
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 20, 4)))
	v222 = m.T0[v221].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v22+int32(8), v171, l4)
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L5
	} else {
		goto L58
	}
L58:
	;
	if v222 <= int32(0) {
		v352 = v217
		goto L1
	} else {
		goto L59
	}
L59:
	;
	v226 = v171 + v222
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	if v227 != l5 {
		v240 = v226
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v246 = v169
	goto L65
L61:
	;
	if base.Ui32(l4) <= base.Ui32(v226) {
		v240 = v226
		goto L60
	} else {
		goto L62
	}
L62:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 20, 4)))
	v234 = m.T0[v233].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v22+int32(8), v226, l4)
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L5
	} else {
		goto L63
	}
L63:
	;
	if v234 <= int32(0) {
		v352 = v217
		goto L1
	} else {
		goto L64
	}
L64:
	;
	v240 = v234 + v226
	goto L60
L65:
	;
	if v246 == l2 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v352 = v339
	goto L1
L67:
	;
	v352 = int32(-1)
	goto L1
L68:
	;
	goto L69
L69:
	;
	v267 = v246
	goto L71
L70:
	;
	v339 = F_my_wildcmp_mb2_or_mb4_general_ci_impl(m, l0, v335, l2, v240, l4, l5, l6, l7, l8+int32(1))
	mBase = m.M
	v340 = m.ExcPending
	if v340 != 0 {
		goto L5
	} else {
		goto L85
	}
L71:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 20, 4)))
	v290 = m.T0[v289].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v22+int32(12), v267, l2)
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L5
	} else {
		goto L73
	}
L72:
	;
	v352 = int32(-1)
	goto L1
L73:
	;
	if v290 <= int32(0) {
		v352 = int32(1)
		goto L1
	} else {
		goto L74
	}
L74:
	;
	v294 = int32(65533)
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(68))), 0, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 4)))
	if base.Ui32(v298) < base.Ui32(v296) {
		v316 = v294
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	if base.Ui32(v298) < base.Ui32(v317) {
		v334 = v294
		goto L78
	} else {
		goto L79
	}
L76:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 8, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+int32(base.Ui32(v296)>>(uint(int32(6))%32))&int32(67108860))), 0, 4)))
	if v306 == int32(0) {
		v316 = v296
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v314 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306+v296&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v316 = v314
	goto L75
L78:
	;
	v335 = v267 + v290
	if v334 == v316 {
		goto L70
	} else {
		goto L83
	}
L79:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 8, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319+int32(base.Ui32(v317)>>(uint(int32(6))%32))&int32(67108860))), 0, 4)))
	if v325 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v334 = v317
	goto L78
L81:
	;
	goto L82
L82:
	;
	v333 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325+v317&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v334 = v333
	goto L78
L83:
	;
	if v335 != l2 {
		v267 = v335
		goto L71
	} else {
		goto L84
	}
L84:
	;
	goto L72
L85:
	;
	if int32(0) < v339 {
		v246 = v335
		goto L65
	} else {
		goto L86
	}
L86:
	;
	goto L66
}

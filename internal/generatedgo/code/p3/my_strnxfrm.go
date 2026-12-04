package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_strnxfrm_czech(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v110 int32
	_ = v110
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v244 int32
	_ = v244
	var v253 int32
	_ = v253
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v280 int32
	_ = v280
	var v295 int32
	_ = v295
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v360 int32
	_ = v360
	var v367 int32
	_ = v367
	v9 = int32(0)
	v21 = int32(15)
	if l7&v21 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v25 = l7
	goto L3
L2:
	;
	v25 = l7 | v21
	goto L3
L3:
	;
	v32 = l5
	v36 = v9
	v37 = v9
	v41 = v9
	v42 = l5
	goto L6
L4:
	;
	if v25&int32(128) == int32(0) {
		goto L72
	} else {
		goto L73
	}
L5:
	;
	v346 = int32(3)
	if v327 < v346 {
		goto L65
	} else {
		goto L66
	}
L6:
	;
	if l6 <= v32-l5 {
		v295 = v32
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v353 = v344
	v354 = int32(0)
	goto L4
L8:
	;
	if int32(1)<<(uint(v36)%32)&v25 != 0 {
		goto L60
	} else {
		goto L61
	}
L9:
	;
	if v36 == int32(3) {
		goto L54
	} else {
		goto L55
	}
L10:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36<<(uint(int32(2))%32)+int32(14062192))), 0, 4)))
	v63 = v32
	v71 = v32 + (int32(1) - l5)
	goto L11
L11:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v79)), 0, 1))))
	if v81 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v81 != int32(2) {
		goto L19
	} else {
		goto L20
	}
L13:
	;
	v84 = int32(1)
	v87 = v63 + v84
	if v87-l5 < l6 {
		v63 = v87
		v71 = v71 + v84
		goto L11
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	goto L12
L16:
	;
	v295 = v87
	goto L9
L17:
	;
	v323 = v271 + int32(1)
	v326 = v268 & int32(255)
	v327 = v36
	v332 = v280
	v333 = v42
	goto L8
L18:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253<<(uint(int32(3))%32))), 14062212, 4)))
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+v36)), 0, 1))))
	v268 = v266
	v271 = v244 - int32(1)
	v280 = v253
	goto L17
L19:
	;
	if v81 != int32(255) {
		v268 = v81
		v271 = v63
		v280 = v41
		goto L17
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v173 = v63 + int32(1)
	if l6 <= v173-l5 {
		goto L38
	} else {
		goto L39
	}
L22:
	;
	if l6 <= v63-l5 {
		v244 = v63
		v253 = v41
		goto L18
	} else {
		goto L23
	}
L23:
	;
	v110 = int32(0)
	goto L24
L24:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110<<(uint(int32(3))%32))), 14062208, 4)))
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
	if v120 == int32(0) {
		v244 = v63
		v253 = v110
		goto L18
	} else {
		goto L26
	}
L25:
	;
	v268 = int32(255)
	v271 = v63
	v280 = v168
	goto L17
L26:
	;
	v127 = v71
	v133 = int32(0)
	v136 = v120
	goto L28
L27:
	;
	v168 = v110 + int32(1)
	if v168 != int32(40) {
		v110 = v168
		goto L24
	} else {
		goto L36
	}
L28:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+v133)), 0, 1))))
	if v147 != v136&int32(255) {
		goto L27
	} else {
		goto L30
	}
L29:
	;
	if v154 != 0 {
		goto L27
	} else {
		goto L35
	}
L30:
	;
	v152 = v133 + int32(1)
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+(v119+int32(1)))), 0, 1))))
	if v154 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	if v127 < l6 {
		v127 = v127 + int32(1)
		v133 = v152
		v136 = v154
		goto L28
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	goto L29
L34:
	;
	goto L33
L35:
	;
	v244 = v63 + v152
	v253 = v110
	goto L18
L36:
	;
	goto L25
L37:
	;
	if v36 < int32(3) {
		goto L45
	} else {
		goto L46
	}
L38:
	;
	v220 = v173
	v221 = v173
	goto L37
L39:
	;
	goto L40
L40:
	;
	v176 = l5 + l6
	v179 = int32(0)
	goto L41
L41:
	;
	v200 = v179 + v63 + int32(1)
	v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))))
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v201)), 0, 1))))
	if v203 != int32(2) {
		v220 = v200
		v221 = v173
		goto L37
	} else {
		goto L43
	}
L42:
	;
	v220 = v176
	v221 = v176
	goto L37
L43:
	;
	v207 = v179 + int32(1)
	if v71+v207 < l6 {
		v179 = v207
		goto L41
	} else {
		goto L44
	}
L44:
	;
	goto L42
L45:
	;
	v232 = v220
	goto L47
L46:
	;
	v232 = v221
	goto L47
L47:
	;
	if l6 <= v232-l5 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v295 = v232
	goto L9
L49:
	;
	goto L50
L50:
	;
	v235 = int32(2)
	if int32(1) < v36 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v323 = v232
	v326 = v235
	v327 = v36
	v332 = v41
	v333 = v42
	goto L8
L52:
	;
	goto L53
L53:
	;
	v323 = v42
	v326 = v235
	v327 = int32(1) - v36
	v332 = v41
	v333 = v232
	goto L8
L54:
	;
	v323 = v295
	v326 = int32(0)
	v327 = int32(3)
	v332 = v41
	v333 = v42
	goto L8
L55:
	;
	goto L56
L56:
	;
	if v36 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v315 = l5
	goto L59
L58:
	;
	v315 = v42
	goto L59
L59:
	;
	v316 = int32(1)
	v323 = v315
	v326 = v316
	v327 = v36 + v316
	v332 = v41
	v333 = v42
	goto L8
L60:
	;
	if base.Ui32(l3) <= base.Ui32(v37) {
		goto L5
	} else {
		goto L63
	}
L61:
	;
	v344 = v37
	goto L62
L62:
	;
	if v326 != 0 {
		v32 = v323
		v36 = v327
		v37 = v344
		v41 = v332
		v42 = v333
		goto L6
	} else {
		goto L64
	}
L63:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v37)), 0, 1))) = uint8(v326)
	v344 = v37 + int32(1)
	goto L62
L64:
	;
	goto L7
L65:
	;
	v351 = v346
	goto L67
L66:
	;
	v351 = int32(1)
	goto L67
L67:
	;
	if v326 != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v352 = v346
	goto L70
L69:
	;
	v352 = v351
	goto L70
L70:
	;
	v353 = v37
	v354 = v352
	goto L4
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v354
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v367
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v323 + l6*v327 - l5
	return
L72:
	;
	v367 = v353
	goto L71
L73:
	;
	goto L74
L74:
	;
	if base.Ui32(l3) <= base.Ui32(v353) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v367 = v353
	goto L71
L76:
	;
	goto L77
L77:
	;
	v360 = l3 - v353
	if v360 == int32(0) {
		v367 = l3
		goto L71
	} else {
		goto L78
	}
L78:
	;
	base.MemoryFill(m, l2+v353, int32(0), v360)
	v367 = l3
	goto L71
}
func F_my_strnxfrm_latin1_de(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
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
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	v9 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	v20 = l2 + l3
	if l6 == v9 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	F_my_strxfrm_pad_desc_and_reverse(m, v18+int32(4), l1, l2, v85, v20, v83, l7)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L17
	} else {
		goto L18
	}
L2:
	;
	v82 = l5
	v83 = l4
	v85 = l2
	v94 = int32(0)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v25 = int32(2)
	v29 = l5
	v30 = l4
	v32 = l2
	v37 = v9
	goto L6
L5:
	;
	v82 = v71
	v83 = v72
	v85 = v73
	v94 = v75 | v76
	goto L1
L6:
	;
	if base.Ui32(v20) <= base.Ui32(v32) {
		v71 = v29
		v72 = v30
		v73 = v32
		v75 = v37
		v76 = v25
		goto L5
	} else {
		goto L8
	}
L7:
	;
	v71 = v68
	v72 = v66
	v73 = v64
	v75 = v63
	v76 = int32(0)
	goto L5
L8:
	;
	if v30 == int32(0) {
		v71 = v29
		v72 = v30
		v73 = v32
		v75 = v37
		v76 = v25
		goto L5
	} else {
		goto L9
	}
L9:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 15916992, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v45)
	v48 = v32 + int32(1)
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 15917248, 1))))
	if v50 == int32(0) {
		v62 = v30
		v63 = v37
		v64 = v48
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v65 = int32(1)
	v66 = v62 - v65
	v68 = v29 + v65
	if base.Ui32(v68) < base.Ui32(l5+l6) {
		v29 = v68
		v30 = v66
		v32 = v64
		v37 = v63
		goto L6
	} else {
		goto L16
	}
L11:
	;
	if base.Ui32(v30) < base.Ui32(int32(2)) {
		v62 = v30
		v63 = v37
		v64 = v48
		goto L10
	} else {
		goto L12
	}
L12:
	;
	if base.Ui32(v20) <= base.Ui32(v48) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v62 = v30
	v63 = int32(2)
	v64 = v48
	goto L10
L14:
	;
	goto L15
L15:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1, 1))) = uint8(v50)
	v62 = v30 - int32(1)
	v63 = v37
	v64 = v32 + int32(2)
	goto L10
L16:
	;
	goto L7
L17:
	;
	return
L18:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v94 | v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v82 - l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v99
	m.G0 = v18 + int32(16)
	return
}
func F_my_strnxfrm_nopad_utf16_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v188 int32
	_ = v188
	var v189, v189__h uint64
	_, _ = v189, v189__h
	var v190, v190__h uint64
	_, _ = v190, v190__h
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	var v266, v266__h uint64
	_, _ = v266, v266__h
	var v268, v268__h uint64
	_, _ = v268, v268__h
	var v269, v269__h uint64
	_, _ = v269, v269__h
	var v270, v270__h uint64
	_, _ = v270, v270__h
	var v274, v274__h uint64
	_, _ = v274, v274__h
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	v9 = int32(0)
	v15 = l5 + l6
	v16 = l2 + l3
	if l3 == v9 {
		v95 = l4
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v97 - l5
	if base.Ui32(v97) < base.Ui32(v15) {
		goto L28
	} else {
		goto L29
	}
L2:
	;
	v97 = l5
	v100 = v95
	v102 = l2
	v106 = v9
	goto L1
L3:
	;
	if l4 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v95 = int32(0)
	goto L2
L5:
	;
	goto L6
L6:
	;
	v23 = l5
	v26 = l4
	v28 = l2
	v32 = v9
	goto L9
L7:
	;
	v97 = v67
	v100 = v94
	v102 = v84
	v106 = v77
	goto L1
L8:
	;
	v94 = v26 - int32(1)
	goto L7
L9:
	;
	v37 = v23 + int32(2)
	if base.Ui32(v15) < base.Ui32(v37) {
		v97 = v23
		v100 = v26
		v102 = v28
		v106 = v32
		goto L1
	} else {
		goto L11
	}
L10:
	;
	v94 = int32(0)
	goto L7
L11:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	switch v39&int32(252) - int32(216) {
	case 0:
		goto L14
	default:
		goto L13
	case 4:
		v97 = v23
		v100 = v26
		v102 = v28
		v106 = v32
		goto L1
	}
L12:
	;
	v69 = int32(base.Ui32(v66) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))) = uint8(v69)
	v71 = int32(2)
	if v16-v28 < v71 {
		goto L20
	} else {
		goto L21
	}
L13:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1, 1))))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39<<(uint(int32(2))%32))), 18129440, 4)))
	if v56 != 0 {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	v45 = v23 + int32(4)
	if base.Ui32(v15) < base.Ui32(v45) {
		v97 = v23
		v100 = v26
		v102 = v28
		v106 = v32
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	if v48&int32(252) == int32(220) {
		v66 = int32(65533)
		v67 = v45
		goto L12
	} else {
		goto L16
	}
L16:
	;
	v97 = v23
	v100 = v26
	v102 = v28
	v106 = v32
	goto L1
L17:
	;
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v53<<(uint(int32(1))%32))), 0, 2))))
	v64 = v60
	goto L19
L18:
	;
	v64 = v39<<(uint(int32(8))%32) | v53
	goto L19
L19:
	;
	v66 = v64
	v67 = v37
	goto L12
L20:
	;
	v76 = v71
	goto L22
L21:
	;
	v76 = int32(0)
	goto L22
L22:
	;
	v77 = v32 | v76
	v79 = v28 + int32(1)
	if base.Ui32(v79) < base.Ui32(v16) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1, 1))) = uint8(v66)
	v84 = v28 + int32(2)
	goto L25
L24:
	;
	v84 = v79
	goto L25
L25:
	;
	if base.Ui32(v16) <= base.Ui32(v84) {
		goto L8
	} else {
		goto L26
	}
L26:
	;
	v87 = v26 - int32(1)
	if v87 != 0 {
		v23 = v67
		v26 = v87
		v28 = v84
		v32 = v77
		goto L9
	} else {
		goto L27
	}
L27:
	;
	goto L10
L28:
	;
	v115 = int32(2)
	goto L30
L29:
	;
	v115 = int32(0)
	goto L30
L30:
	;
	v116 = v115 | v106
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v116
	if l7&int32(64) == int32(0) {
		v138 = v102
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v146 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		goto L45
	} else {
		goto L46
	}
L32:
	;
	if v100 == int32(0) {
		v138 = v102
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v125 = l3 - (v102 - l2)
	v127 = v100 << (uint(int32(1)) % 32)
	if base.Ui32(v125) < base.Ui32(v127) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v116 | int32(1)
	goto L36
L35:
	;
	goto L36
L36:
	;
	if base.Ui32(v125) < base.Ui32(v127) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v133 = v125
	goto L39
L38:
	;
	v133 = v127
	goto L39
L39:
	;
	if v133 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	base.MemoryFill(m, v102, int32(0), v133)
	goto L42
L41:
	;
	goto L42
L42:
	;
	v138 = v133 + v102
	goto L31
L43:
	;
	if l7&int32(128) == int32(0) {
		v326 = v138
		goto L86
	} else {
		goto L87
	}
L44:
	;
	goto L43
L45:
	;
	if v146 != 0 {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	goto L47
L47:
	;
	if v146 == int32(0) {
		goto L44
	} else {
		goto L67
	}
L48:
	;
	v150 = v138 - int32(1)
	if base.Ui32(v150) < base.Ui32(l2) {
		goto L44
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	if base.Ui32(v138) <= base.Ui32(l2) {
		goto L44
	} else {
		goto L55
	}
L51:
	;
	v152 = l2
	v156 = v150
	goto L52
L52:
	;
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 1))))
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))))
	v162 = int32(-1)
	v163 = v161 ^ v162
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 1))) = uint8(v163)
	v166 = v160 ^ v162
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))) = uint8(v166)
	v168 = int32(1)
	v169 = v152 + v168
	v171 = v156 - v168
	if base.Ui32(v169) <= base.Ui32(v171) {
		v152 = v169
		v156 = v171
		goto L52
	} else {
		goto L54
	}
L53:
	;
	goto L44
L54:
	;
	goto L53
L55:
	;
	v174 = v138 - l2
	if base.Ui32(v174) < base.Ui32(int32(16)) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v210 = v202
	goto L64
L57:
	;
	v202 = l2
	goto L56
L58:
	;
	goto L59
L59:
	;
	v178 = v174 & int32(-16)
	v180 = l2
	v182 = v178
	goto L60
L60:
	;
	v188 = int32(0)
	base.Simd_p_fx3(m, v180)
	v193 = int32(16)
	v196 = v182 - v193
	if v196 != 0 {
		v180 = v180 + v193
		v182 = v196
		goto L60
	} else {
		goto L62
	}
L61:
	;
	if v174 == v178 {
		goto L44
	} else {
		goto L63
	}
L62:
	;
	goto L61
L63:
	;
	v202 = l2 + v178
	goto L56
L64:
	;
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))))
	v216 = v214 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))) = uint8(v216)
	v219 = v210 + int32(1)
	if v219 != v138 {
		v210 = v219
		goto L64
	} else {
		goto L66
	}
L65:
	;
	goto L44
L66:
	;
	goto L65
L67:
	;
	v224 = v138 - int32(1)
	if base.Ui32(v224) <= base.Ui32(l2) {
		goto L44
	} else {
		goto L68
	}
L68:
	;
	v229 = v138 - int32(2)
	v231 = l2 + int32(1)
	if base.Ui32(v231) < base.Ui32(v229) {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v293 = v285
	v296 = v288
	goto L83
L70:
	;
	v233 = v229
	goto L72
L71:
	;
	v233 = v231
	goto L72
L72:
	;
	v234 = l2 ^ int32(-1) + v233
	v236 = base.B2i32(v234 != int32(0))
	v238 = int32(1)
	v240 = int32(base.Ui32(v234-v236)>>(uint(v238)%32)) + v236
	v242 = v240 + v238
	if base.Ui32(v242) < base.Ui32(int32(32)) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v285 = l2
	v288 = v224
	goto L69
L74:
	;
	goto L75
L75:
	;
	if base.Ui32(v138) <= base.Ui32(l2) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v254 = v242 & int32(-16)
	v257 = l2
	v259 = v138 - int32(16)
	v260 = v254
	goto L79
L77:
	;
	if base.Ui32(v231+v240) <= base.Ui32(v138+(v240^int32(-1))) {
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v285 = l2
	v288 = v224
	goto L69
L79:
	;
	v265 = int32(0)
	v269, v269__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v259, v257, v269, v269__h)
	v277 = int32(16)
	v282 = v260 - v277
	if v282 != 0 {
		v257 = v257 + v277
		v259 = v259 - v277
		v260 = v282
		goto L79
	} else {
		goto L81
	}
L80:
	;
	if v242 == v254 {
		goto L44
	} else {
		goto L82
	}
L81:
	;
	goto L80
L82:
	;
	v285 = l2 + v254
	v288 = v224 - v254
	goto L69
L83:
	;
	v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 1))))
	v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 1))) = uint8(v301)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 1))) = uint8(v300)
	v304 = int32(1)
	v305 = v293 + v304
	v307 = v296 - v304
	if base.Ui32(v305) < base.Ui32(v307) {
		v293 = v305
		v296 = v307
		goto L83
	} else {
		goto L85
	}
L84:
	;
	goto L44
L85:
	;
	goto L84
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v326 - l2
	return
L87:
	;
	if base.Ui32(v16) <= base.Ui32(v138) {
		v326 = v138
		goto L86
	} else {
		goto L88
	}
L88:
	;
	v322 = v16 - v138
	if v322 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	base.MemoryFill(m, v138, int32(0), v322)
	goto L91
L90:
	;
	goto L91
L91:
	;
	v326 = v16
	goto L86
}
func F_my_strnxfrm_win1250ch(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v47 int32
	_ = v47
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v85 int32
	_ = v85
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v138 int32
	_ = v138
	var v145 int32
	_ = v145
	var v154 int32
	_ = v154
	var v165 int32
	_ = v165
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v218 int32
	_ = v218
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	v9 = int32(0)
	v19 = int32(15)
	if l7&v19 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v23 = l7
	goto L3
L2:
	;
	v23 = l7 | v19
	goto L3
L3:
	;
	v28 = l5
	v31 = int32(0)
	v35 = v9
	v37 = v9
	goto L4
L4:
	;
	if l6 <= v28-l5 {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v31)), 0, 1))) = uint8(v199)
	v28 = v193
	v31 = v31 + int32(1)
	v35 = v63
	v37 = v202
	goto L4
L7:
	;
	if v23&int32(128) == int32(0) {
		goto L40
	} else {
		goto L41
	}
L8:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))))
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v66)), 0, 1))))
	if v68 == int32(255) {
		goto L18
	} else {
		goto L19
	}
L9:
	;
	v47 = int32(0)
	if l6 <= v47 {
		v218 = v28
		v224 = v47
		v225 = v35
		goto L7
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	if v35 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	if v35 != 0 {
		v218 = v28
		v224 = v47
		v225 = v35
		goto L7
	} else {
		goto L13
	}
L13:
	;
	v61 = l5
	v63 = int32(1)
	v64 = int32(5)
	v65 = int32(13781344)
	goto L8
L14:
	;
	v61 = v28
	v63 = int32(0)
	v64 = int32(4)
	v65 = int32(13781088)
	goto L8
L15:
	;
	goto L16
L16:
	;
	v61 = v28
	v63 = int32(1)
	v64 = int32(5)
	v65 = int32(13781344)
	goto L8
L17:
	;
	if int32(base.Ui32(v23)>>(uint(v63)%32))&int32(1) == int32(0) {
		v28 = v193
		v35 = v63
		v37 = v202
		goto L4
	} else {
		goto L37
	}
L18:
	;
	if l6 <= v61-l5 {
		v145 = v61
		v154 = v37
		goto L21
	} else {
		goto L22
	}
L19:
	;
	v175 = v68
	v178 = v37
	v186 = v61
	goto L20
L20:
	;
	v188 = v186 + int32(1)
	if v175&int32(255) != 0 {
		v193 = v188
		v199 = v175
		v202 = v178
		goto L17
	} else {
		goto L36
	}
L21:
	;
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154<<(uint(int32(3))%32)|v64)), 13781600, 1))))
	v175 = v165
	v178 = v154
	v186 = v145 - int32(1)
	goto L20
L22:
	;
	v85 = int32(0)
	goto L23
L23:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85<<(uint(int32(3))%32))), 13781600, 4)))
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))))
	if v96 == int32(0) {
		v145 = v61
		v154 = v85
		goto L21
	} else {
		goto L25
	}
L24:
	;
	v193 = v61 + int32(1)
	v199 = int32(255)
	v202 = v138
	goto L17
L25:
	;
	v108 = v61
	v110 = v95 + int32(1)
	v113 = v96
	v114 = v61 + (int32(1) - l5)
	goto L27
L26:
	;
	v138 = v85 + int32(1)
	if v138 != int32(40) {
		v85 = v138
		goto L23
	} else {
		goto L35
	}
L27:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))))
	if v113 != v119 {
		goto L26
	} else {
		goto L29
	}
L28:
	;
	if v123 != 0 {
		goto L26
	} else {
		goto L34
	}
L29:
	;
	v122 = v108 + int32(1)
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))))
	if v123 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v124 = int32(1)
	if v114 < l6 {
		v108 = v122
		v110 = v110 + v124
		v113 = v123
		v114 = v114 + v124
		goto L27
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	goto L28
L33:
	;
	goto L32
L34:
	;
	v145 = v122
	v154 = v85
	goto L21
L35:
	;
	goto L24
L36:
	;
	v218 = v188
	v224 = int32(0)
	v225 = v63
	goto L7
L37:
	;
	if base.Ui32(v31) < base.Ui32(l3) {
		goto L6
	} else {
		goto L38
	}
L38:
	;
	v218 = v193
	v224 = int32(2)
	v225 = v63
	goto L7
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v224
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v246
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v218 + l6*v225 - l5
	return
L40:
	;
	v246 = v31
	goto L39
L41:
	;
	goto L42
L42:
	;
	if base.Ui32(l3) <= base.Ui32(v31) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v246 = v31
	goto L39
L44:
	;
	goto L45
L45:
	;
	v240 = l3 - v31
	if v240 == int32(0) {
		v246 = l3
		goto L39
	} else {
		goto L46
	}
L46:
	;
	base.MemoryFill(m, l2+v31, int32(0), v240)
	v246 = l3
	goto L39
}

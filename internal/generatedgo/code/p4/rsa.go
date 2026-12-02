package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_SetRsaInternal(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v140 int32
	_ = v140
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v192 int32
	_ = v192
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v242 int32
	_ = v242
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v292 int32
	_ = v292
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v342 int32
	_ = v342
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v392 int32
	_ = v392
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	if l0 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v8 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v4 != 0 {
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	return int32(-1)
L5:
	;
	goto L4
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16488, 4))) = int32(0)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v113 != 0 {
		goto L47
	} else {
		goto L48
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16488, 4))) = int32(0)
	return int32(-1)
L8:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v56 == int32(0) {
		goto L6
	} else {
		goto L28
	}
L9:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	if v11 == int32(0) {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	v14 = int32(0)
	v23 = base.B2i32(v11 == v14) | base.B2i32(v4 == v14)
	if v23 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	if v51 == int32(0) {
		goto L8
	} else {
		goto L27
	}
L12:
	;
	v24 = int32(-98)
	goto L14
L13:
	;
	v24 = v14
	goto L14
L14:
	;
	v26 = base.B2i32(v11 == v4)
	if v11 == v4 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v27 = v24
	goto L17
L16:
	;
	v27 = int32(-98)
	goto L17
L17:
	;
	if v11 == v4 {
		v51 = v27
		goto L18
	} else {
		goto L19
	}
L18:
	;
	goto L11
L19:
	;
	if v23 != 0 {
		v51 = v27
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))))
	v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 2, 2))))
	if base.Ui32(v30) < base.Ui32(v29) {
		v51 = int32(-98)
		goto L18
	} else {
		goto L21
	}
L21:
	;
	if v29 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 2))) = uint16(v46)
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 1))) = uint8(v48)
	v51 = int32(0)
	goto L18
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4))) = int32(0)
	goto L22
L24:
	;
	goto L25
L25:
	;
	v37 = v29 << (uint(int32(2)) % 32)
	if v37 == int32(0) {
		goto L22
	} else {
		goto L26
	}
L26:
	;
	v40 = int32(8)
	base.MemoryCopy(m, v4+v40, v11+v40, v37)
	goto L22
L27:
	;
	goto L7
L28:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
	if v59 == int32(0) {
		goto L7
	} else {
		goto L29
	}
L29:
	;
	v63 = v4 + int32(2060)
	v64 = int32(0)
	v73 = base.B2i32(v59 == v64) | base.B2i32(v63 == v64)
	if v73 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	if v101 == int32(0) {
		goto L6
	} else {
		goto L46
	}
L31:
	;
	v74 = int32(-98)
	goto L33
L32:
	;
	v74 = v64
	goto L33
L33:
	;
	v76 = base.B2i32(v59 == v63)
	if v59 == v63 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v77 = v74
	goto L36
L35:
	;
	v77 = int32(-98)
	goto L36
L36:
	;
	if v59 == v63 {
		v101 = v77
		goto L37
	} else {
		goto L38
	}
L37:
	;
	goto L30
L38:
	;
	if v73 != 0 {
		v101 = v77
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v79 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 2))))
	v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 2, 2))))
	if base.Ui32(v80) < base.Ui32(v79) {
		v101 = int32(-98)
		goto L37
	} else {
		goto L40
	}
L40:
	;
	if v79 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v96 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 2))) = uint16(v96)
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 1))) = uint8(v98)
	v101 = int32(0)
	goto L37
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 4))) = int32(0)
	goto L41
L43:
	;
	goto L44
L44:
	;
	v87 = v79 << (uint(int32(2)) % 32)
	if v87 == int32(0) {
		goto L41
	} else {
		goto L45
	}
L45:
	;
	base.MemoryCopy(m, v4+int32(2068), v59+int32(8), v87)
	goto L41
L46:
	;
	goto L7
L47:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 4)))
	if v114 != 0 {
		goto L51
	} else {
		goto L52
	}
L48:
	;
	goto L49
L49:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v163 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16488, 4))) = int32(1)
	goto L49
L51:
	;
	v116 = v4 + int32(4120)
	v117 = int32(0)
	v126 = base.B2i32(v114 == v117) | base.B2i32(v116 == v117)
	if v126 != 0 {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	goto L53
L53:
	;
	return int32(-1)
L54:
	;
	if v154 == int32(0) {
		goto L50
	} else {
		goto L70
	}
L55:
	;
	v127 = int32(-98)
	goto L57
L56:
	;
	v127 = v117
	goto L57
L57:
	;
	v129 = base.B2i32(v114 == v116)
	if v114 == v116 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v130 = v127
	goto L60
L59:
	;
	v130 = int32(-98)
	goto L60
L60:
	;
	if v114 == v116 {
		v154 = v130
		goto L61
	} else {
		goto L62
	}
L61:
	;
	goto L54
L62:
	;
	if v126 != 0 {
		v154 = v130
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v132 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 2))))
	v133 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 2, 2))))
	if base.Ui32(v133) < base.Ui32(v132) {
		v154 = int32(-98)
		goto L61
	} else {
		goto L64
	}
L64:
	;
	if v132 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v149 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 2))) = uint16(v149)
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4, 1))) = uint8(v151)
	v154 = int32(0)
	goto L61
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 8, 4))) = int32(0)
	goto L65
L67:
	;
	goto L68
L68:
	;
	v140 = v132 << (uint(int32(2)) % 32)
	if v140 == int32(0) {
		goto L65
	} else {
		goto L69
	}
L69:
	;
	base.MemoryCopy(m, v4+int32(4128), v114+int32(8), v140)
	goto L65
L70:
	;
	goto L53
L71:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v213 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L72:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 4, 4)))
	if v166 != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v168 = v4 + int32(6180)
	v169 = int32(0)
	v178 = base.B2i32(v166 == v169) | base.B2i32(v168 == v169)
	if v178 != 0 {
		goto L77
	} else {
		goto L78
	}
L74:
	;
	goto L75
L75:
	;
	return int32(-1)
L76:
	;
	if v206 == int32(0) {
		goto L71
	} else {
		goto L92
	}
L77:
	;
	v179 = int32(-98)
	goto L79
L78:
	;
	v179 = v169
	goto L79
L79:
	;
	v181 = base.B2i32(v166 == v168)
	if v166 == v168 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v182 = v179
	goto L82
L81:
	;
	v182 = int32(-98)
	goto L82
L82:
	;
	if v166 == v168 {
		v206 = v182
		goto L83
	} else {
		goto L84
	}
L83:
	;
	goto L76
L84:
	;
	if v178 != 0 {
		v206 = v182
		goto L83
	} else {
		goto L85
	}
L85:
	;
	v184 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 2))))
	v185 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 2, 2))))
	if base.Ui32(v185) < base.Ui32(v184) {
		v206 = int32(-98)
		goto L83
	} else {
		goto L86
	}
L86:
	;
	if v184 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	v201 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 2))) = uint16(v201)
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 1))) = uint8(v203)
	v206 = int32(0)
	goto L83
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 8, 4))) = int32(0)
	goto L87
L89:
	;
	goto L90
L90:
	;
	v192 = v184 << (uint(int32(2)) % 32)
	if v192 == int32(0) {
		goto L87
	} else {
		goto L91
	}
L91:
	;
	base.MemoryCopy(m, v4+int32(6188), v166+int32(8), v192)
	goto L87
L92:
	;
	goto L75
L93:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v263 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L94:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 4, 4)))
	if v216 != 0 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v218 = v4 + int32(8240)
	v219 = int32(0)
	v228 = base.B2i32(v216 == v219) | base.B2i32(v218 == v219)
	if v228 != 0 {
		goto L99
	} else {
		goto L100
	}
L96:
	;
	goto L97
L97:
	;
	return int32(-1)
L98:
	;
	if v256 == int32(0) {
		goto L93
	} else {
		goto L114
	}
L99:
	;
	v229 = int32(-98)
	goto L101
L100:
	;
	v229 = v219
	goto L101
L101:
	;
	v231 = base.B2i32(v216 == v218)
	if v216 == v218 {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v232 = v229
	goto L104
L103:
	;
	v232 = int32(-98)
	goto L104
L104:
	;
	if v216 == v218 {
		v256 = v232
		goto L105
	} else {
		goto L106
	}
L105:
	;
	goto L98
L106:
	;
	if v228 != 0 {
		v256 = v232
		goto L105
	} else {
		goto L107
	}
L107:
	;
	v234 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 2))))
	v235 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 2, 2))))
	if base.Ui32(v235) < base.Ui32(v234) {
		v256 = int32(-98)
		goto L105
	} else {
		goto L108
	}
L108:
	;
	if v234 == int32(0) {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	v251 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 2))) = uint16(v251)
	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 1))) = uint8(v253)
	v256 = int32(0)
	goto L105
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 8, 4))) = int32(0)
	goto L109
L111:
	;
	goto L112
L112:
	;
	v242 = v234 << (uint(int32(2)) % 32)
	if v242 == int32(0) {
		goto L109
	} else {
		goto L113
	}
L113:
	;
	base.MemoryCopy(m, v4+int32(8248), v216+int32(8), v242)
	goto L109
L114:
	;
	goto L97
L115:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v313 == int32(0) {
		goto L137
	} else {
		goto L138
	}
L116:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 4, 4)))
	if v266 != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v268 = v4 + int32(10300)
	v269 = int32(0)
	v278 = base.B2i32(v266 == v269) | base.B2i32(v268 == v269)
	if v278 != 0 {
		goto L121
	} else {
		goto L122
	}
L118:
	;
	goto L119
L119:
	;
	return int32(-1)
L120:
	;
	if v306 == int32(0) {
		goto L115
	} else {
		goto L136
	}
L121:
	;
	v279 = int32(-98)
	goto L123
L122:
	;
	v279 = v269
	goto L123
L123:
	;
	v281 = base.B2i32(v266 == v268)
	if v266 == v268 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v282 = v279
	goto L126
L125:
	;
	v282 = int32(-98)
	goto L126
L126:
	;
	if v266 == v268 {
		v306 = v282
		goto L127
	} else {
		goto L128
	}
L127:
	;
	goto L120
L128:
	;
	if v278 != 0 {
		v306 = v282
		goto L127
	} else {
		goto L129
	}
L129:
	;
	v284 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 2))))
	v285 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 2, 2))))
	if base.Ui32(v285) < base.Ui32(v284) {
		v306 = int32(-98)
		goto L127
	} else {
		goto L130
	}
L130:
	;
	if v284 == int32(0) {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 2))) = uint16(v301)
	v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 4, 1))) = uint8(v303)
	v306 = int32(0)
	goto L127
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 8, 4))) = int32(0)
	goto L131
L133:
	;
	goto L134
L134:
	;
	v292 = v284 << (uint(int32(2)) % 32)
	if v292 == int32(0) {
		goto L131
	} else {
		goto L135
	}
L135:
	;
	base.MemoryCopy(m, v4+int32(10308), v266+int32(8), v292)
	goto L131
L136:
	;
	goto L119
L137:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v363 == int32(0) {
		goto L159
	} else {
		goto L160
	}
L138:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 4, 4)))
	if v316 != 0 {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v318 = v4 + int32(12360)
	v319 = int32(0)
	v328 = base.B2i32(v316 == v319) | base.B2i32(v318 == v319)
	if v328 != 0 {
		goto L143
	} else {
		goto L144
	}
L140:
	;
	goto L141
L141:
	;
	return int32(-1)
L142:
	;
	if v356 == int32(0) {
		goto L137
	} else {
		goto L158
	}
L143:
	;
	v329 = int32(-98)
	goto L145
L144:
	;
	v329 = v319
	goto L145
L145:
	;
	v331 = base.B2i32(v316 == v318)
	if v316 == v318 {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v332 = v329
	goto L148
L147:
	;
	v332 = int32(-98)
	goto L148
L148:
	;
	if v316 == v318 {
		v356 = v332
		goto L149
	} else {
		goto L150
	}
L149:
	;
	goto L142
L150:
	;
	if v328 != 0 {
		v356 = v332
		goto L149
	} else {
		goto L151
	}
L151:
	;
	v334 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 2))))
	v335 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 2, 2))))
	if base.Ui32(v335) < base.Ui32(v334) {
		v356 = int32(-98)
		goto L149
	} else {
		goto L152
	}
L152:
	;
	if v334 == int32(0) {
		goto L154
	} else {
		goto L155
	}
L153:
	;
	v351 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 2))) = uint16(v351)
	v353 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 1))) = uint8(v353)
	v356 = int32(0)
	goto L149
L154:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4))) = int32(0)
	goto L153
L155:
	;
	goto L156
L156:
	;
	v342 = v334 << (uint(int32(2)) % 32)
	if v342 == int32(0) {
		goto L153
	} else {
		goto L157
	}
L157:
	;
	base.MemoryCopy(m, v4+int32(12368), v316+int32(8), v342)
	goto L153
L158:
	;
	goto L141
L159:
	;
	v413 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
	v414 = int32(1)
	v415 = v413 | v414
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))) = uint8(v415)
	return v414
L160:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 4, 4)))
	if v366 != 0 {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	v368 = v4 + int32(14420)
	v369 = int32(0)
	v378 = base.B2i32(v366 == v369) | base.B2i32(v368 == v369)
	if v378 != 0 {
		goto L165
	} else {
		goto L166
	}
L162:
	;
	goto L163
L163:
	;
	return int32(-1)
L164:
	;
	if v406 == int32(0) {
		goto L159
	} else {
		goto L180
	}
L165:
	;
	v379 = int32(-98)
	goto L167
L166:
	;
	v379 = v369
	goto L167
L167:
	;
	v381 = base.B2i32(v366 == v368)
	if v366 == v368 {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	v382 = v379
	goto L170
L169:
	;
	v382 = int32(-98)
	goto L170
L170:
	;
	if v366 == v368 {
		v406 = v382
		goto L171
	} else {
		goto L172
	}
L171:
	;
	goto L164
L172:
	;
	if v378 != 0 {
		v406 = v382
		goto L171
	} else {
		goto L173
	}
L173:
	;
	v384 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 2))))
	v385 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 2, 2))))
	if base.Ui32(v385) < base.Ui32(v384) {
		v406 = int32(-98)
		goto L171
	} else {
		goto L174
	}
L174:
	;
	if v384 == int32(0) {
		goto L176
	} else {
		goto L177
	}
L175:
	;
	v401 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 2))) = uint16(v401)
	v403 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 4, 1))) = uint8(v403)
	v406 = int32(0)
	goto L171
L176:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 8, 4))) = int32(0)
	goto L175
L177:
	;
	goto L178
L178:
	;
	v392 = v384 << (uint(int32(2)) % 32)
	if v392 == int32(0) {
		goto L175
	} else {
		goto L179
	}
L179:
	;
	base.MemoryCopy(m, v4+int32(14428), v366+int32(8), v392)
	goto L175
L180:
	;
	goto L163
}

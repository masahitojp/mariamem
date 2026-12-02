package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN14partition_info15fix_parser_dataEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v108 int32
	_ = v108
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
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
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v285 int64
	_ = v285
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v316 int32
	_ = v316
	var v322 int32
	_ = v322
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	v3 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(48)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	switch v19 - int32(1) {
	case 0, 2:
		goto L2
	case 1:
		goto L3
	default:
		v345 = v3
		goto L1
	}
L1:
	;
	m.G0 = v17 + int32(48)
	return v345
L2:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	if v47 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L3:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 378, 1))))
	if v22 != int32(1) {
		v345 = v3
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	if int32(7) <= v25 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v29 = int32(0)
	F_my_error(m, int32(1564), v29, v29)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	goto L10
L8:
	;
	return int32(0)
L9:
	;
	v345 = int32(1)
	goto L1
L10:
	;
	if v37 != int32(1) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
	goto L14
L12:
	;
	goto L13
L13:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	if v44 != 0 {
		v345 = v3
		goto L1
	} else {
		goto L16
	}
L14:
	;
	if v41 != int32(3) {
		v345 = v3
		goto L1
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4))) = int32(2)
	v345 = v3
	goto L1
L17:
	;
	v75 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 377, 1))) = uint8(v75)
	v83 = v3
	v87 = l0 + int32(16)
	goto L31
L18:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 379, 1))))
	if v50 != int32(1) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	if int32(7) <= v53 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v57 = int32(0)
	F_my_error(m, int32(1564), v57, v57)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L8
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	goto L24
L23:
	;
	v345 = int32(1)
	goto L1
L24:
	;
	if v63 != int32(1) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
	goto L28
L26:
	;
	goto L27
L27:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	if v70 != 0 {
		goto L17
	} else {
		goto L30
	}
L28:
	;
	if v67 != int32(3) {
		goto L17
	} else {
		goto L29
	}
L29:
	;
	goto L27
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4))) = int32(2)
	goto L17
L31:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 24, 4)))
	if v93 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	v345 = int32(0)
	goto L1
L33:
	;
	v340 = v83 + int32(1)
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	if base.Ui32(v340) < base.Ui32(v341) {
		v83 = v340
		v87 = v91
		goto L31
	} else {
		goto L108
	}
L34:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	switch v96 - int32(1) {
	case 0:
		goto L38
	default:
		goto L33
	case 2:
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v121 = v92 + int32(16)
	v131 = v121
	v133 = int32(0)
	goto L41
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = int32(8755880)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(8724234)
	F_my_error(m, int32(1479), int32(0), v17)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L8
	} else {
		goto L40
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = int32(8757107)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = int32(8782930)
	F_my_error(m, int32(1479), int32(0), v17+int32(16))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L8
	} else {
		goto L39
	}
L39:
	;
	v345 = int32(1)
	goto L1
L40:
	;
	v345 = int32(1)
	goto L1
L41:
	;
	v136 = int32(1)
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 4, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 8, 4)))
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 1))))
	if v140 == v136 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L33
L43:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4)))
	v144 = v143
	goto L45
L44:
	;
	v144 = v136
	goto L45
L45:
	;
	if v144 != v139 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v147 = int32(0)
	F_my_error(m, int32(1653), v147, v147)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L8
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	if v139 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L49:
	;
	v345 = int32(1)
	goto L1
L50:
	;
	v322 = v133 + int32(1)
	if v322 != v93 {
		v131 = v316
		v133 = v322
		goto L41
	} else {
		goto L107
	}
L51:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 16, 4)))
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 18, 1))))
	if v234 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L52:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4)))
	if v197 == int32(0) {
		v316 = v137
		goto L50
	} else {
		goto L72
	}
L53:
	;
	if v140 == int32(0) {
		goto L51
	} else {
		goto L71
	}
L54:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 16, 4)))
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 1))))
	if v155 != int32(1) {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	if v140 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	if v158 != int32(3) {
		goto L52
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 377, 1))))
	if v161 == int32(1) {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	goto L58
L60:
	;
	v164 = int32(1)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	if v167 == v164 {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	goto L62
L62:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	if v83 == v175-int32(1) {
		goto L67
	} else {
		goto L68
	}
L63:
	;
	v170 = int32(1481)
	goto L65
L64:
	;
	v170 = int32(4030)
	goto L65
L65:
	;
	v171 = int32(0)
	F_my_error(m, v170, v171, v171)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L8
	} else {
		goto L66
	}
L66:
	;
	v345 = v164
	goto L1
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4))) = v83
	v189 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 377, 1))) = uint8(v189)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 48, 8))) = int64(9223372036854775807)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 92, 1))) = uint8(v189)
	v316 = v137
	goto L50
L68:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	if v179 == int32(3) {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v183 = int32(0)
	F_my_error(m, int32(1481), v183, v183)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L8
	} else {
		goto L70
	}
L70:
	;
	v345 = int32(1)
	goto L1
L71:
	;
	goto L52
L72:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 16, 4)))
	v204 = v197
	v205 = v200 + int32(17)
	goto L73
L73:
	;
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 1))))
	if v217 != int32(1) {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	v316 = v137
	goto L50
L75:
	;
	v232 = v204 - int32(1)
	if v232 != 0 {
		v204 = v232
		v205 = v205 + int32(20)
		goto L73
	} else {
		goto L79
	}
L76:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	if v220 != int32(1) {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v224 = int32(0)
	F_my_error(m, int32(1566), v224, v224)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L8
	} else {
		goto L78
	}
L78:
	;
	v345 = int32(1)
	goto L1
L79:
	;
	goto L74
L80:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 4, 4)))
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 74, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 12, 1))) = uint8(v238)
	if v238 == int32(1) {
		goto L85
	} else {
		goto L86
	}
L81:
	;
	goto L82
L82:
	;
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 12, 1))))
	if v291 != int32(1) {
		v316 = v137
		goto L50
	} else {
		goto L101
	}
L83:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	if v273 == int32(1) {
		goto L94
	} else {
		goto L95
	}
L84:
	;
	v270 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 90, 1))) = uint8(v270)
	goto L83
L85:
	;
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 90, 1))))
	if v242 != int32(1) {
		goto L84
	} else {
		goto L88
	}
L86:
	;
	goto L87
L87:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4)))
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 92, 4)))
	v253 = m.T0[v252].(func(*base.Module, int32) int32)(m, v237)
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L8
	} else {
		goto L90
	}
L88:
	;
	v246 = int32(0)
	F_my_error(m, int32(1495), v246, v246)
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L8
	} else {
		goto L89
	}
L89:
	;
	v345 = int32(1)
	goto L1
L90:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 52, 4)))
	v257 = m.T0[v256].(func(*base.Module, int32) int32)(m, v253)
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L8
	} else {
		goto L91
	}
L91:
	;
	if v257 == int32(2) {
		goto L83
	} else {
		goto L92
	}
L92:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))) = v261
	F_my_error(m, int32(1697), int32(0), v17+int32(32))
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L8
	} else {
		goto L93
	}
L93:
	;
	v345 = int32(1)
	goto L1
L94:
	;
	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 90, 1))))
	if v276 == int32(1) {
		goto L97
	} else {
		goto L98
	}
L95:
	;
	goto L96
L96:
	;
	v287 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 18, 1))) = uint8(v287)
	goto L82
L97:
	;
	v280 = int32(0)
	F_my_error(m, int32(1566), v280, v280)
	mBase = m.M
	v283 = m.ExcPending
	if v283 != 0 {
		goto L8
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	v285 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 48, 8))) = v285
	goto L96
L100:
	;
	v345 = int32(1)
	goto L1
L101:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4)))
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 24, 4)))
	v298 = v296 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 24, 4))) = v298
	if v298 != 0 {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = v295
	v316 = v131
	goto L50
L103:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 20, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	if v300 != v301 {
		goto L102
	} else {
		goto L106
	}
L104:
	;
	v303 = v121
	goto L105
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 20, 4))) = v303
	goto L102
L106:
	;
	v303 = v131
	goto L105
L107:
	;
	goto L42
L108:
	;
	goto L32
}
func F__ZN14partition_info16add_column_valueEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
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
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int64
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int64
	_ = v79
	var v82 int32
	_ = v82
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
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123, v123__h uint64
	_, _ = v123, v123__h
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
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
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int64
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int64
	_ = v151
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v169 int32
	_ = v169
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	goto L3
L1:
	;
	m.G0 = v13 + int32(32)
	return v217
L2:
	;
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 1))))
	if v186 == int32(1) {
		goto L44
	} else {
		goto L45
	}
L3:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4)))
	if v26 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v217 = int32(0)
	goto L1
L5:
	;
	v28 = v26
	goto L7
L6:
	;
	v28 = int32(32)
	goto L7
L7:
	;
	if base.Ui32(v25) < base.Ui32(v28) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
	v32 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4))) = v31 + v32
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4))) = v37 + v32
	v217 = v36 + v37*int32(20)
	goto L1
L9:
	;
	goto L10
L10:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	if v26 != 0 {
		goto L2
	} else {
		goto L11
	}
L11:
	;
	if v44 != int32(3) {
		goto L2
	} else {
		goto L12
	}
L12:
	;
	v47 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4))) = v47
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4))) = v47
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 74, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 17, 1))) = uint8(v54)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 92, 4)))
	v58 = m.T0[v57].(func(*base.Module, int32) int32)(m, v53)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4))) = int32(0)
	if base.Ui32(int32(2)) <= base.Ui32(v25) {
		goto L23
	} else {
		goto L24
	}
L14:
	;
	return int32(0)
L15:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 52, 4)))
	v64 = m.T0[v63].(func(*base.Module, int32) int32)(m, v58)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	if v64 != int32(2) {
		goto L13
	} else {
		goto L17
	}
L17:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 132, 4)))
	v70 = m.T0[v69].(func(*base.Module, int32) int64)(m, v53)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L14
	} else {
		goto L18
	}
L18:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8))) = v70
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	v75 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 13, 1))) = uint8(v75)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 10, 1))))
	if v78 != 0 {
		v85 = v77
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 13, 1))))
	if v86 != 0 {
		goto L13
	} else {
		goto L22
	}
L20:
	;
	v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 8)))
	if int64(0) <= v79 {
		v85 = v77
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v82 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 13, 1))) = uint8(v82)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	v85 = v84
	goto L19
L22:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
	v88 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 91, 1))) = uint8(v88)
	goto L13
L23:
	;
	v104 = v25 - int32(1)
	v105 = int32(24)
	goto L26
L24:
	;
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = v49
	v181 = F__ZN14partition_info16init_column_partEP3THD(m, l0, l1)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L14
	} else {
		goto L42
	}
L26:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4)))
	v110 = int32(0)
	v111 = F__ZN14partition_info16init_column_partEP3THD(m, l0, l1)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L14
	} else {
		goto L28
	}
L27:
	;
	goto L25
L28:
	;
	if v111 != 0 {
		v217 = v110
		goto L1
	} else {
		goto L29
	}
L29:
	;
	v113 = F__ZN14partition_info16add_column_valueEP3THD(m, l0, l1)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L14
	} else {
		goto L30
	}
L30:
	;
	if v113 == int32(0) {
		v217 = v110
		goto L1
	} else {
		goto L31
	}
L31:
	;
	v117 = v109 + v105
	v119 = v117 - int32(4)
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 16, 4))) = v120
	v122 = int32(0)
	base.Simd_p_fx0(m, v119, v113)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 4))) = v126
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 74, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 17, 1))) = uint8(v128)
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 92, 4)))
	v132 = m.T0[v131].(func(*base.Module, int32) int32)(m, v126)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L14
	} else {
		goto L33
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 4))) = int32(0)
	v169 = v104 - int32(1)
	if v169 != 0 {
		v104 = v169
		v105 = v105 + int32(20)
		goto L26
	} else {
		goto L41
	}
L33:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 52, 4)))
	v136 = m.T0[v135].(func(*base.Module, int32) int32)(m, v132)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L14
	} else {
		goto L34
	}
L34:
	;
	if v136 != int32(2) {
		goto L32
	} else {
		goto L35
	}
L35:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 132, 4)))
	v142 = m.T0[v141].(func(*base.Module, int32) int64)(m, v126)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L14
	} else {
		goto L36
	}
L36:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 8))) = v142
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	v147 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 13, 1))) = uint8(v147)
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 10, 1))))
	if v150 != 0 {
		v157 = v149
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 13, 1))))
	if v158 != 0 {
		goto L32
	} else {
		goto L40
	}
L38:
	;
	v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 8)))
	if int64(0) <= v151 {
		v157 = v149
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v154 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 13, 1))) = uint8(v154)
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	v157 = v156
	goto L37
L40:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
	v160 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 91, 1))) = uint8(v160)
	goto L32
L41:
	;
	goto L27
L42:
	;
	if v181 == int32(0) {
		goto L3
	} else {
		goto L43
	}
L43:
	;
	goto L4
L44:
	;
	v189 = int32(0)
	F_my_error(m, int32(1653), v189, v189)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L14
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	if v44 == int32(1) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v217 = v189
	goto L1
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(8782930)
	v199 = int32(0)
	F_my_error(m, int32(1657), v199, v13)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L14
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = int32(8724234)
	v206 = int32(0)
	F_my_error(m, int32(1657), v206, v13+int32(16))
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L14
	} else {
		goto L52
	}
L51:
	;
	v217 = v199
	goto L1
L52:
	;
	v217 = v206
	goto L1
}
func F__ZN14partition_info16vers_check_limitEP3THD(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int64
	_ = v8
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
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
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int64
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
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
	var v67 int64
	_ = v67
	var v68 int32
	_ = v68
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
	var v78 int64
	_ = v78
	var v80 int64
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v94 int32
	_ = v94
	var v96 int64
	_ = v96
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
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
	var v119 int64
	_ = v119
	var v123 int32
	_ = v123
	var v124 int64
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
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
	var v134 int32
	_ = v134
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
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
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
	v8 = int64(0)
	v12 = m.G0
	v14 = v12 - int32(32)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 1))))
	if v17 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v14 + int32(32)
	return
L2:
	;
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 8)))
	if v18 == int64(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 96, 4)))
	if base.Ui32(v24+int32(1)) < base.Ui32(v22) {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v28 = int32(1)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1316, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 332, 4)))
	if base.Ui32(v32) <= base.Ui32(v28) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v35 = v28
	goto L7
L6:
	;
	v35 = v32
	goto L7
L7:
	;
	v36 = v35 * v24
	if base.Ui32(v35+v36) <= base.Ui32(v36) {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v32) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 64, 8)))
	if base.Ui64(v119) < base.Ui64(v124) {
		goto L1
	} else {
		goto L21
	}
L10:
	;
	v50 = v35 * v24 << (uint(int32(2)) % 32)
	v53 = v36
	v55 = v8
	v56 = v35 & int32(-2)
	goto L13
L11:
	;
	v94 = v36
	v96 = v8
	goto L12
L12:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1296, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v94<<(uint(int32(2))%32))), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 320, 4)))
	v108 = m.T0[v107].(func(*base.Module, int32, int32) int32)(m, v104, int32(274))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L15
	} else {
		goto L20
	}
L13:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1296, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v50)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 320, 4)))
	v65 = m.T0[v64].(func(*base.Module, int32, int32) int32)(m, v61, int32(274))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	if v35&int32(1) == int32(0) {
		v119 = v80
		goto L9
	} else {
		goto L19
	}
L15:
	;
	return
L16:
	;
	v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 192, 8)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1296, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v50+int32(4))), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 320, 4)))
	v76 = m.T0[v75].(func(*base.Module, int32, int32) int32)(m, v72, int32(274))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 192, 8)))
	v80 = v78 + (v55 + v67)
	v83 = int32(2)
	v84 = v53 + v83
	v86 = v56 - v83
	if v86 != 0 {
		v50 = v50 + int32(8)
		v53 = v84
		v55 = v80
		v56 = v86
		goto L13
	} else {
		goto L18
	}
L18:
	;
	goto L14
L19:
	;
	v94 = v84
	v96 = v80
	goto L12
L20:
	;
	v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 192, 8)))
	v119 = v110 + v96
	goto L9
L21:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 12, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 456, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 344, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 352, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 80, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = int32(8728715)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v134
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v132
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v131
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(4114), v128, v14+int32(16))
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L15
	} else {
		goto L22
	}
L22:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403956, 0, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 60, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 4, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 12, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 456, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 80, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 56, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 352, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 344, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v158
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v157
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v154
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = int32(8728715)
	F__Z17sql_print_warningPKcz(m, v151, v14)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L15
	} else {
		goto L23
	}
L23:
	;
	goto L1
}
func F__ZN14partition_info9get_cloneEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34, v34__h uint64
	_, _ = v34, v34__h
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v81, v81__h uint64
	_, _ = v81, v81__h
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v150 int32
	_ = v150
	var v158 int32
	_ = v158
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v241 int32
	_ = v241
	var v244 int64
	_ = v244
	var v246 int32
	_ = v246
	var v247, v247__h uint64
	_, _ = v247, v247__h
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387, v387__h uint64
	_, _ = v387, v387__h
	var v390 int32
	_ = v390
	var v391, v391__h uint64
	_, _ = v391, v391__h
	var v394 int32
	_ = v394
	var v395, v395__h uint64
	_, _ = v395, v395__h
	var v398 int32
	_ = v398
	var v399, v399__h uint64
	_, _ = v399, v399__h
	var v402 int64
	_ = v402
	var v404 int32
	_ = v404
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v425 int32
	_ = v425
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v473 int32
	_ = v473
	v4 = int32(0)
	v13, v13__h = 0x0, 0x0
	v16 = m.G0
	goto L1
L1:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v19 = F_alloc_root(m, v17, int32(392))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	if v19 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L2
L5:
	;
	return int32(0)
L6:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L7:
	;
	return int32(0)
L8:
	;
	goto L9
L9:
	;
	v33 = int32(0)
	base.Simd_p_fx0(m, l0, v19)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = v37
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v39
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v43 = v19 + int32(16)
	if v37 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v44 = v41
	goto L12
L11:
	;
	v44 = v43
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v44
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4))) = v46
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4))) = v48
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v46 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v53 = v50
	goto L15
L14:
	;
	v53 = v19 + int32(28)
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = v53
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4))) = v55
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4))) = v57
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v55 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v62 = v59
	goto L18
L17:
	;
	v62 = v19 + int32(40)
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4))) = v62
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 60, 4))) = v64
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 4))) = v66
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v64 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v71 = v68
	goto L21
L20:
	;
	v71 = v19 + int32(52)
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 4))) = v71
	v73 = int32(-64)
	base.MemoryCopy(m, v19-v73, l0-v73, int32(321))
	v79 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = v79
	v81, v81__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v19, int32(168), v81, v81__h)
	base.Simd_p_v128_store(m, v19, int32(184), v13, v13__h)
	base.Simd_p_v128_store(m, v19, int32(200), v13, v13__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 216, 1))) = uint8(v79)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = int32(18584248)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	if v94 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	return v473
L23:
	;
	v101 = v94
	v108 = v93
	goto L26
L24:
	;
	goto L25
L25:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	if v364 != int32(4) {
		goto L105
	} else {
		goto L106
	}
L26:
	;
	goto L28
L27:
	;
	goto L25
L28:
	;
	v111 = F_alloc_root(m, v17, int32(120))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v111 == int32(0) {
		v473 = v4
		goto L22
	} else {
		goto L33
	}
L30:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L5
	} else {
		goto L32
	}
L31:
	;
	goto L29
L32:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L33:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4))) = v121
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4))) = v123
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 4)))
	v127 = v111 + int32(4)
	if v121 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v128 = v125
	goto L36
L35:
	;
	v128 = v127
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 4))) = v128
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 24, 4))) = v130
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 4))) = v132
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 20, 4)))
	v136 = v111 + int32(16)
	if v130 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v137 = v134
	goto L39
L38:
	;
	v137 = v136
	goto L39
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 20, 4))) = v137
	v139 = int32(32)
	base.MemoryCopy(m, v111+v139, v101+v139, int32(84))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 4))) = v127
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4))) = int32(0)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4)))
	v158 = v150
	goto L40
L40:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 4)))
	if v166 != 0 {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 4, 4)))
	if v348 != 0 {
		v101 = v348
		v108 = v347
		goto L26
	} else {
		goto L104
	}
L42:
	;
	goto L41
L43:
	;
	if v168 == int32(0) {
		v473 = v4
		goto L22
	} else {
		goto L86
	}
L44:
	;
	goto L47
L45:
	;
	goto L46
L46:
	;
	if l2 != 0 {
		goto L52
	} else {
		goto L53
	}
L47:
	;
	v168 = F_alloc_root(m, v17, int32(120))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L5
	} else {
		goto L51
	}
L50:
	;
	goto L43
L51:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L52:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 72, 8))) = int64(0)
	goto L54
L53:
	;
	goto L54
L54:
	;
	goto L55
L55:
	;
	v179 = F_alloc_root(m, v17, int32(8))
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	if v179 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L57:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L5
	} else {
		goto L59
	}
L58:
	;
	goto L56
L59:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 20, 4))) = v136
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 24, 4))) = int32(0)
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 24, 4)))
	v212 = F_alloc_root(m, v17, v209*int32(24))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L5
	} else {
		goto L64
	}
L61:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4))) = int32(0)
	goto L60
L62:
	;
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 4, 4))) = v111
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4))) = int32(18584248)
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = v179
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v198
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = v200 + int32(1)
	goto L60
L64:
	;
	if v212 == int32(0) {
		v473 = v4
		goto L22
	} else {
		goto L65
	}
L65:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 24, 4)))
	v221 = F_alloc_root(m, v17, v216*v217*int32(20))
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L5
	} else {
		goto L66
	}
L66:
	;
	if v221 == int32(0) {
		v473 = v4
		goto L22
	} else {
		goto L67
	}
L67:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 4)))
	v227 = v212
	v233 = v225
	v234 = v221
	goto L68
L68:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 4, 4)))
	if v241 == int32(0) {
		goto L42
	} else {
		goto L70
	}
L70:
	;
	v244 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 16, 8))) = v244
	v246 = int32(0)
	base.Simd_p_fx0(m, v241, v227)
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 12, 1))))
	if v250 == v246 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4)))
	v255 = v253 * int32(20)
	if v255 != 0 {
		goto L74
	} else {
		goto L75
	}
L72:
	;
	v263 = v234
	goto L73
L73:
	;
	goto L77
L74:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 16, 4)))
	base.MemoryCopy(m, v234, v256, v255)
	goto L76
L75:
	;
	goto L76
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227+int32(16))), 0, 4))) = v234
	v263 = v255 + v234
	goto L73
L77:
	;
	v265 = F_alloc_root(m, v17, int32(8))
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	if v265 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L79:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L5
	} else {
		goto L81
	}
L80:
	;
	goto L78
L81:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L82:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
	v227 = v227 + int32(24)
	v233 = v292
	v234 = v263
	goto L68
L83:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 4))) = int32(0)
	goto L82
L84:
	;
	goto L85
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 4, 4))) = v227
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 4))) = int32(18584248)
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4))) = v265
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 20, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 20, 4))) = v284
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 24, 4))) = v286 + int32(1)
	goto L82
L86:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 12, 4))) = v295
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 4))) = v297
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 8, 4)))
	if v295 != 0 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v302 = v299
	goto L89
L88:
	;
	v302 = v168 + int32(4)
	goto L89
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 8, 4))) = v302
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 24, 4))) = v304
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 16, 4))) = v306
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 20, 4)))
	if v304 != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v311 = v308
	goto L92
L91:
	;
	v311 = v168 + int32(16)
	goto L92
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 20, 4))) = v311
	v313 = int32(32)
	base.MemoryCopy(m, v168+v313, v166+v313, int32(84))
	if l2 != 0 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 72, 8))) = int64(0)
	goto L95
L94:
	;
	goto L95
L95:
	;
	goto L96
L96:
	;
	v322 = F_alloc_root(m, v17, int32(8))
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	if v322 != 0 {
		goto L101
	} else {
		goto L102
	}
L98:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L5
	} else {
		goto L100
	}
L99:
	;
	goto L97
L100:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 4, 4))) = v168
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4))) = int32(18584248)
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 4))) = v322
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 4)))
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 4))) = v336
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4))) = v338 + int32(1)
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4)))
	v158 = v342
	goto L40
L102:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 4))) = int32(0)
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4)))
	v158 = v346
	goto L40
L104:
	;
	goto L27
L105:
	;
	v473 = v19
	goto L22
L106:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	if v367 == int32(0) {
		goto L105
	} else {
		goto L107
	}
L107:
	;
	goto L108
L108:
	;
	v371 = F_alloc_root(m, v17, int32(88))
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	if v371 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L110:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L5
	} else {
		goto L112
	}
L111:
	;
	goto L109
L112:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L113:
	;
	v381 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 224, 4))) = v381
	return v381
L114:
	;
	goto L115
L115:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	v386 = int32(48)
	v390 = int32(32)
	v394 = int32(16)
	v398 = int32(0)
	base.Simd_p_fx23(m, v385, v371)
	v402 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 64, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 64, 8))) = v402
	v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 72, 1))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 76, 8))) = int64(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 72, 1))) = uint8(v404)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 224, 4))) = v371
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
	v411 = v409
	goto L116
L116:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 4, 4)))
	if v425 == int32(0) {
		goto L105
	} else {
		goto L118
	}
L118:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 76, 4)))
	if v429 == int32(0) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 80, 4)))
	if v438 == int32(0) {
		goto L122
	} else {
		goto L123
	}
L120:
	;
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 96, 4)))
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 96, 4)))
	if v432 != v433 {
		goto L119
	} else {
		goto L121
	}
L121:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 224, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 76, 4))) = v425
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 0, 4)))
	v411 = v437
	goto L116
L122:
	;
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 0, 4)))
	v411 = v446
	goto L116
L123:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 96, 4)))
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 96, 4)))
	if v441 != v442 {
		goto L122
	} else {
		goto L124
	}
L124:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 224, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 80, 4))) = v425
	goto L122
}

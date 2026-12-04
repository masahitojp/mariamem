package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_ReceiveData(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v259 int32
	_ = v259
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v284 int32
	_ = v284
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v346 int32
	_ = v346
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v361 int32
	_ = v361
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v382 int32
	_ = v382
	if l2 < int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(-1)
L2:
	;
	goto L3
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	switch v13 + int32(327) {
	case 0:
		goto L5
	case 1, 2, 3:
		v382 = v13
		goto L4
	case 4:
		goto L6
	default:
		goto L7
	}
L4:
	;
	return v382
L5:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
	if v20 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(0)
	goto L5
L7:
	;
	switch v13 {
	case 0:
		goto L5
	case 1:
		v382 = v13
		goto L4
	case 2:
		goto L6
	default:
		goto L8
	}
L8:
	;
	if v13 == int32(-441) {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	v382 = v13
	goto L4
L10:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
	if l3 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L11:
	;
	v83 = F_wolfSSL_negotiate(m, l0)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L36
	} else {
		goto L37
	}
L12:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	if v80 != 0 {
		goto L10
	} else {
		goto L35
	}
L13:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 1))))
	if v32 != int32(16) {
		goto L11
	} else {
		goto L18
	}
L14:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v23 == int32(0) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
	if v26 == int32(0) {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 1))))
	if v29 != int32(16) {
		goto L12
	} else {
		goto L17
	}
L17:
	;
	goto L13
L18:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	switch int32(base.Ui32(v35)>>(uint(int32(8))%32)) & int32(3) {
	case 0:
		goto L20
	case 1:
		goto L19
	default:
		goto L10
	}
L19:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v61 != int32(3) {
		goto L28
	} else {
		goto L29
	}
L20:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v41 != int32(3) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	if v41 != int32(3) {
		goto L10
	} else {
		goto L25
	}
L22:
	;
	if base.Ui32(v40&int32(255)) < base.Ui32(int32(4)) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 831, 1))))
	if base.Ui32(v48) < base.Ui32(int32(15)) {
		goto L11
	} else {
		goto L24
	}
L24:
	;
	goto L10
L25:
	;
	if base.Ui32(v40&int32(255)) < base.Ui32(int32(3)) {
		goto L10
	} else {
		goto L26
	}
L26:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 831, 1))))
	if base.Ui32(v57) < base.Ui32(int32(16)) {
		goto L11
	} else {
		goto L27
	}
L27:
	;
	goto L10
L28:
	;
	if v61 != int32(3) {
		goto L10
	} else {
		goto L32
	}
L29:
	;
	if base.Ui32(v60&int32(255)) < base.Ui32(int32(4)) {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 1))))
	if base.Ui32(v68) < base.Ui32(int32(9)) {
		goto L11
	} else {
		goto L31
	}
L31:
	;
	goto L10
L32:
	;
	if base.Ui32(v60&int32(255)) < base.Ui32(int32(3)) {
		goto L10
	} else {
		goto L33
	}
L33:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 1))))
	if base.Ui32(v77) < base.Ui32(int32(10)) {
		goto L11
	} else {
		goto L34
	}
L34:
	;
	goto L10
L35:
	;
	goto L11
L36:
	;
	return int32(0)
L37:
	;
	if v83 != int32(1) {
		v382 = v83
		goto L4
	} else {
		goto L38
	}
L38:
	;
	goto L10
L39:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
	if v366 != 0 {
		goto L137
	} else {
		goto L138
	}
L40:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v340) {
		goto L128
	} else {
		goto L129
	}
L41:
	;
	if v251 == int32(0) {
		goto L39
	} else {
		goto L115
	}
L42:
	;
	if v259 != int32(-308) {
		goto L108
	} else {
		goto L109
	}
L43:
	;
	if base.Ui32(l2) < base.Ui32(v216) {
		goto L91
	} else {
		goto L92
	}
L44:
	;
	v98 = v91
	goto L47
L45:
	;
	goto L46
L46:
	;
	v148 = v91
	goto L66
L47:
	;
	if v98 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	goto L54
L50:
	;
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 2, 1))))
	if v104 == int32(0) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v107 = F_wolfSSL_Rehandshake(m, l0)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L36
	} else {
		goto L52
	}
L52:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
	v110 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 2, 1))) = uint8(v110)
	if v107 != int32(1) {
		v382 = v107
		goto L4
	} else {
		goto L53
	}
L53:
	;
	goto L49
L54:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	if v123 != 0 {
		v216 = v123
		goto L43
	} else {
		goto L56
	}
L55:
	;
	v382 = v140
	goto L4
L56:
	;
	v125 = F_ProcessReplyEx(m, l0, int32(0))
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L36
	} else {
		goto L57
	}
L57:
	;
	if v125 < int32(0) {
		v259 = v125
		goto L42
	} else {
		goto L58
	}
L58:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
	if v129 == int32(0) {
		goto L54
	} else {
		goto L59
	}
L59:
	;
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 2, 1))))
	if v132 != 0 {
		v98 = v129
		goto L47
	} else {
		goto L60
	}
L60:
	;
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))))
	if v133 == int32(0) {
		goto L54
	} else {
		goto L61
	}
L61:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 1))))
	if v136 == int32(16) {
		goto L54
	} else {
		goto L62
	}
L62:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	if v139 != 0 {
		v216 = v139
		goto L43
	} else {
		goto L63
	}
L63:
	;
	v140 = F_wolfSSL_negotiate(m, l0)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L36
	} else {
		goto L64
	}
L64:
	;
	if v140 == int32(1) {
		goto L54
	} else {
		goto L65
	}
L65:
	;
	goto L55
L66:
	;
	if v148 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(2)
	return int32(0)
L68:
	;
	goto L73
L69:
	;
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 2, 1))))
	if v154 == int32(0) {
		goto L68
	} else {
		goto L70
	}
L70:
	;
	v157 = F_wolfSSL_Rehandshake(m, l0)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L36
	} else {
		goto L71
	}
L71:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
	v160 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 2, 1))) = uint8(v160)
	if v157 != int32(1) {
		v382 = v157
		goto L4
	} else {
		goto L72
	}
L72:
	;
	goto L68
L73:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	if v173 != 0 {
		v216 = v173
		goto L43
	} else {
		goto L75
	}
L74:
	;
	goto L67
L75:
	;
	v175 = F_ProcessReplyEx(m, l0, int32(0))
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L36
	} else {
		goto L76
	}
L76:
	;
	if v175 < int32(0) {
		v259 = v175
		goto L42
	} else {
		goto L77
	}
L77:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
	if v179 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v195 != int32(3) {
		goto L73
	} else {
		goto L86
	}
L79:
	;
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 2, 1))))
	if v182 != 0 {
		v148 = v179
		goto L66
	} else {
		goto L80
	}
L80:
	;
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))))
	if v183 == int32(0) {
		goto L78
	} else {
		goto L81
	}
L81:
	;
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 1))))
	if v186 == int32(16) {
		goto L78
	} else {
		goto L82
	}
L82:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	if v189 != 0 {
		goto L78
	} else {
		goto L83
	}
L83:
	;
	v190 = F_wolfSSL_negotiate(m, l0)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L36
	} else {
		goto L84
	}
L84:
	;
	if v190 != int32(1) {
		v382 = v190
		goto L4
	} else {
		goto L85
	}
L85:
	;
	goto L78
L86:
	;
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if base.Ui32(v198) < base.Ui32(int32(4)) {
		goto L73
	} else {
		goto L87
	}
L87:
	;
	v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
	if v201 == int32(0) {
		goto L73
	} else {
		goto L88
	}
L88:
	;
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 485, 1))))
	if v204 != int32(22) {
		goto L73
	} else {
		goto L89
	}
L89:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
	if v207 != 0 {
		goto L73
	} else {
		goto L90
	}
L90:
	;
	goto L74
L91:
	;
	v221 = l2
	goto L93
L92:
	;
	v221 = v216
	goto L93
L93:
	;
	if v221 != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4)))
	base.MemoryCopy(m, l1, v222, v221)
	goto L96
L95:
	;
	goto L96
L96:
	;
	if l3 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4))) = v226 - v221
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4))) = v229 + v221
	goto L99
L98:
	;
	goto L99
L99:
	;
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 1))))
	if v232 == int32(0) {
		v382 = v221
		goto L4
	} else {
		goto L100
	}
L100:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	v237 = v235 - v236
	if int32(5) < v237 {
		v382 = v221
		goto L4
	} else {
		goto L101
	}
L101:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	if v240 != 0 {
		v382 = v221
		goto L4
	} else {
		goto L102
	}
L102:
	;
	v242 = l0 + int32(240)
	if v237 <= int32(0) {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	v252 = base.AtomicFence(m)
	if v250&int32(3) != 0 {
		goto L41
	} else {
		goto L106
	}
L104:
	;
	if v237 == int32(0) {
		goto L103
	} else {
		goto L105
	}
L105:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
	base.MemoryCopy(m, v242, v247+v236, v237)
	goto L103
L106:
	;
	v339 = v250
	v340 = v251
	goto L40
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v259
	F_WOLFSSL_ERROR_LINE(m, v259, int32(8710722), int32(26747), int32(8706883), int32(0))
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L36
	} else {
		goto L114
	}
L108:
	;
	if v259 != int32(-343) {
		goto L107
	} else {
		goto L111
	}
L109:
	;
	goto L110
L110:
	;
	v271 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 2))))
	if v271&int32(384) == int32(0) {
		goto L107
	} else {
		goto L112
	}
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(-343)
	return int32(0)
L112:
	;
	v276 = int32(-397)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v276
	F_WOLFSSL_ERROR_LINE(m, v276, int32(8710722), int32(26742), int32(8706883), int32(0))
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L36
	} else {
		goto L113
	}
L113:
	;
	return int32(0)
L114:
	;
	return v259
L115:
	;
	v297 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))) = uint8(v297)
	v299 = int32(1)
	v300 = v251 - v299
	v302 = v250 + v299
	if v302&int32(3) == v297 {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v339 = v302
	v340 = v300
	goto L40
L117:
	;
	goto L118
L118:
	;
	if v300 == int32(0) {
		goto L39
	} else {
		goto L119
	}
L119:
	;
	v309 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 1, 1))) = uint8(v309)
	v311 = int32(2)
	v312 = v251 - v311
	v314 = v250 + v311
	if v314&int32(3) == v309 {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v339 = v314
	v340 = v312
	goto L40
L121:
	;
	goto L122
L122:
	;
	if v312 == int32(0) {
		goto L39
	} else {
		goto L123
	}
L123:
	;
	v321 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 2, 1))) = uint8(v321)
	v323 = int32(3)
	v324 = v251 - v323
	v326 = v250 + v323
	if v326&v323 == v321 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v339 = v326
	v340 = v324
	goto L40
L125:
	;
	goto L126
L126:
	;
	if v324 == int32(0) {
		goto L39
	} else {
		goto L127
	}
L127:
	;
	v333 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 3, 1))) = uint8(v333)
	v335 = int32(4)
	v339 = v250 + v335
	v340 = v251 - v335
	goto L40
L128:
	;
	v346 = v340 & int32(-4)
	if v346 != 0 {
		goto L131
	} else {
		goto L132
	}
L129:
	;
	v352 = v339
	v353 = v340
	goto L130
L130:
	;
	if v353 == int32(0) {
		goto L134
	} else {
		goto L135
	}
L131:
	;
	base.MemoryFill(m, v339, int32(0), v346)
	goto L133
L132:
	;
	goto L133
L133:
	;
	v352 = v339 + v346
	v353 = v340 & int32(3)
	goto L130
L134:
	;
	v361 = base.AtomicFence(m)
	goto L39
L135:
	;
	if v353 == int32(0) {
		goto L134
	} else {
		goto L136
	}
L136:
	;
	base.MemoryFill(m, v352, int32(0), v353)
	goto L134
L137:
	;
	v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 265, 1))))
	F_wolfSSL_Free(m, v366-v367)
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L36
	} else {
		goto L140
	}
L138:
	;
	goto L139
L139:
	;
	v371 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 2))) = uint16(v371)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = v242
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 8))) = int64(21474836480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v237
	return v221
L140:
	;
	goto L139
}
func F_read_keyname(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(1)
	return int32(0)
}
func F_readdir(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v88 int32
	_ = v88
	var v89 int64
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v99 int64
	_ = v99
	var v100 int64
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v163 int32
	_ = v163
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v281 int32
	_ = v281
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v371 int64
	_ = v371
	var v373 int64
	_ = v373
	var v375 int64
	_ = v375
	var v377 int64
	_ = v377
	var v381 int64
	_ = v381
	var v383 int32
	_ = v383
	var v400 int64
	_ = v400
	var v401 int64
	_ = v401
	var v402 int64
	_ = v402
	var v404 int64
	_ = v404
	var v406 int64
	_ = v406
	var v408 int64
	_ = v408
	var v410 int64
	_ = v410
	var v414 int64
	_ = v414
	var v418 int64
	_ = v418
	var v422 int64
	_ = v422
	var v438 int32
	_ = v438
	var v442 int32
	_ = v442
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v462 int32
	_ = v462
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v487 int64
	_ = v487
	var v489 int64
	_ = v489
	var v491 int64
	_ = v491
	var v493 int64
	_ = v493
	var v497 int64
	_ = v497
	var v499 int32
	_ = v499
	var v516 int64
	_ = v516
	var v517 int64
	_ = v517
	var v518 int64
	_ = v518
	var v520 int64
	_ = v520
	var v522 int64
	_ = v522
	var v524 int64
	_ = v524
	var v526 int64
	_ = v526
	var v530 int64
	_ = v530
	var v534 int64
	_ = v534
	var v538 int64
	_ = v538
	var v554 int32
	_ = v554
	var v558 int32
	_ = v558
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v601 int64
	_ = v601
	var v602 int32
	_ = v602
	var v608 int32
	_ = v608
	var v613 int32
	_ = v613
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v620 int64
	_ = v620
	var v625 int32
	_ = v625
	var v630 int32
	_ = v630
	var v634 int32
	_ = v634
	v13 = m.G0
	v15 = v13 - int32(160)
	m.G0 = v15
	v17 = m.G1
	goto L1
L1:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v32 = v30 - v31
	if base.Ui32(v32) <= base.Ui32(int32(23)) {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	m.G0 = v15 + int32(160)
	return v634
L3:
	;
	goto L2
L4:
	;
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v630 + v42
	goto L1
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
	goto L1
L6:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 8, 1))) = uint8(v617)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 8))) = v620
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v100
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v625 + v42
	v634 = v281
	goto L3
L7:
	;
	v601 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 8)))
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
	v608 = base.I32_rotl(v602&int32(57344)+int32(-8192), int32(19))
	if base.Ui32(v608) <= base.Ui32(int32(6)) {
		goto L114
	} else {
		goto L115
	}
L8:
	;
	v634 = int32(0)
	goto L3
L9:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 1))))
	v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 8)))
	v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8)))
	v102 = v39 + int32(24)
	v103 = int32(0)
	if v102&int32(3) == v103 {
		goto L33
	} else {
		goto L34
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v74
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v92 = F___wasi_fd_readdir(m, v88, v77, v74, v89, v15+int32(12))
	mBase = m.M
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v93
	if v92 == int32(0) {
		goto L5
	} else {
		goto L28
	}
L11:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if base.Ui32(v30) < base.Ui32(v35) {
		goto L8
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v39 = v38 + v31
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4)))
	v42 = v40 + int32(24)
	if v40 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v74 = v35
	v77 = v37
	goto L10
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v31 + v42
	goto L1
L16:
	;
	goto L17
L17:
	;
	if base.Ui32(v42) <= base.Ui32(v32) {
		goto L9
	} else {
		goto L18
	}
L18:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if base.Ui32(v42) <= base.Ui32(v48) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v74 = v48
	v77 = v38
	goto L10
L20:
	;
	goto L21
L21:
	;
	v52 = v48
	goto L22
L22:
	;
	if base.Ui32(v52) < base.Ui32(v42) {
		v52 = v52 << (uint(int32(1)) % 32)
		goto L22
	} else {
		goto L24
	}
L23:
	;
	v65 = F___wrap_realloc(m, v38, v52)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L23
L25:
	;
	return int32(0)
L26:
	;
	if v65 == int32(0) {
		goto L8
	} else {
		goto L27
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v65
	v74 = v52
	v77 = v65
	goto L10
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v92
	goto L8
L29:
	;
	if v250 != 0 {
		goto L63
	} else {
		goto L64
	}
L30:
	;
	v250 = int32(0)
	goto L29
L31:
	;
	v228 = v220
	v229 = v221
	goto L57
L32:
	;
	if v175 == int32(0) {
		goto L30
	} else {
		goto L48
	}
L33:
	;
	v173 = v102
	v174 = v40
	v175 = base.B2i32(v40 != v103)
	goto L32
L34:
	;
	if v40 == int32(0) {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))))
	if v115 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v220 = v102
	v221 = v40
	goto L31
L37:
	;
	goto L38
L38:
	;
	v120 = v40 - int32(1)
	v121 = int32(0)
	v122 = base.B2i32(v120 != v121)
	v124 = v39 + int32(25)
	if v124&int32(3) == v121 {
		v173 = v124
		v174 = v120
		v175 = v122
		goto L32
	} else {
		goto L39
	}
L39:
	;
	if v120 == int32(0) {
		v173 = v124
		v174 = v120
		v175 = v122
		goto L32
	} else {
		goto L40
	}
L40:
	;
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
	if v131 == int32(0) {
		v220 = v124
		v221 = v120
		goto L31
	} else {
		goto L41
	}
L41:
	;
	v136 = v40 - int32(2)
	v137 = int32(0)
	v138 = base.B2i32(v136 != v137)
	v140 = v39 + int32(26)
	if v140&int32(3) == v137 {
		v173 = v140
		v174 = v136
		v175 = v138
		goto L32
	} else {
		goto L42
	}
L42:
	;
	if v136 == int32(0) {
		v173 = v140
		v174 = v136
		v175 = v138
		goto L32
	} else {
		goto L43
	}
L43:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 1))))
	if v147 == int32(0) {
		v220 = v140
		v221 = v136
		goto L31
	} else {
		goto L44
	}
L44:
	;
	v151 = int32(3)
	v152 = v40 - v151
	v153 = int32(0)
	v154 = base.B2i32(v152 != v153)
	v156 = v39 + int32(27)
	if v156&v151 == v153 {
		v173 = v156
		v174 = v152
		v175 = v154
		goto L32
	} else {
		goto L45
	}
L45:
	;
	if v152 == int32(0) {
		v173 = v156
		v174 = v152
		v175 = v154
		goto L32
	} else {
		goto L46
	}
L46:
	;
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))))
	if v163 == int32(0) {
		v220 = v156
		v221 = v152
		goto L31
	} else {
		goto L47
	}
L47:
	;
	v170 = v40 - int32(4)
	v173 = v39 + int32(28)
	v174 = v170
	v175 = base.B2i32(v170 != int32(0))
	goto L32
L48:
	;
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 1))))
	if v178 == int32(0) {
		v212 = v173
		v213 = v174
		goto L49
	} else {
		goto L50
	}
L49:
	;
	if v213 == int32(0) {
		goto L30
	} else {
		goto L56
	}
L50:
	;
	if base.Ui32(v174) < base.Ui32(int32(4)) {
		v212 = v173
		v213 = v174
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v191 = v173
	v192 = v174
	goto L52
L52:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4)))
	v196 = v195 ^ int32(0)
	v199 = int32(-2139062144)
	if (int32(16843008)-v196|v196)&v199 != v199 {
		v220 = v191
		v221 = v192
		goto L31
	} else {
		goto L54
	}
L53:
	;
	v212 = v204
	v213 = v206
	goto L49
L54:
	;
	v203 = int32(4)
	v204 = v191 + v203
	v206 = v192 - v203
	if base.Ui32(int32(3)) < base.Ui32(v206) {
		v191 = v204
		v192 = v206
		goto L52
	} else {
		goto L55
	}
L55:
	;
	goto L53
L56:
	;
	v220 = v212
	v221 = v213
	goto L31
L57:
	;
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))))
	if int32(0) == v231 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	goto L30
L59:
	;
	v250 = v228
	goto L29
L60:
	;
	goto L61
L61:
	;
	v233 = int32(1)
	v236 = v229 - v233
	if v236 != 0 {
		v228 = v228 + v233
		v229 = v236
		goto L57
	} else {
		goto L62
	}
L62:
	;
	goto L58
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v31 + v42
	goto L1
L64:
	;
	goto L65
L65:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v255 = v40 + int32(10)
	if base.Ui32(v255) <= base.Ui32(v253) {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v297 = (v98 - int32(5)) & int32(255)
	if int32(base.Ui32(int32(27))>>(uint(v297)%32))&int32(1) != 0 {
		goto L75
	} else {
		goto L76
	}
L67:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v281 = v257
	goto L66
L68:
	;
	goto L69
L69:
	;
	v259 = v253
	goto L70
L70:
	;
	if base.Ui32(v259) < base.Ui32(v255) {
		v259 = v259 << (uint(int32(1)) % 32)
		goto L70
	} else {
		goto L72
	}
L71:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v274 = F___wrap_realloc(m, v273, v259)
	mBase = m.M
	v275 = m.ExcPending
	if v275 != 0 {
		goto L25
	} else {
		goto L73
	}
L72:
	;
	goto L71
L73:
	;
	if v274 == int32(0) {
		goto L8
	} else {
		goto L74
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v259
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v274
	v281 = v274
	goto L66
L75:
	;
	v301 = int32(-1)
	goto L77
L76:
	;
	v301 = v98
	goto L77
L77:
	;
	if base.Ui32(v297) < base.Ui32(int32(5)) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v304 = v301
	goto L80
L79:
	;
	v304 = v98
	goto L80
L80:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 8, 1))) = uint8(v304)
	v307 = v281 + int32(9)
	if v40 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	base.MemoryCopy(m, v307, v102, v40)
	goto L83
L82:
	;
	goto L83
L83:
	;
	v310 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307+v40)), 0, 1))) = uint8(v310)
	if v99 != int64(0) {
		v617 = v98
		v620 = v99
		goto L6
	} else {
		goto L84
	}
L84:
	;
	v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 1))))
	if v314 != int32(46) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v323 = v15 + int32(16)
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v324 != int32(-2) {
		goto L91
	} else {
		goto L92
	}
L86:
	;
	v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 10, 1))))
	if v317 != int32(46) {
		goto L85
	} else {
		goto L87
	}
L87:
	;
	v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 11, 1))))
	if v320 != 0 {
		goto L85
	} else {
		goto L88
	}
L88:
	;
	v617 = v98
	v620 = int64(0)
	goto L6
L89:
	;
	if v582 == int32(0) {
		goto L7
	} else {
		goto L112
	}
L90:
	;
	v475 = m.G0
	v477 = v475 + int32(-64)
	m.G0 = v477
	v484 = F___wasi_path_filestat_get(m, v324, int32(0), v307, v477)
	mBase = m.M
	if v484 != 0 {
		goto L108
	} else {
		goto L109
	}
L91:
	;
	v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 1))))
	if v327 != int32(47) {
		goto L90
	} else {
		goto L94
	}
L92:
	;
	goto L93
L93:
	;
	v330 = m.G0
	v332 = v330 - int32(16)
	m.G0 = v332
	v337 = m.G1
	v339 = v337 + int32(328)
	v342 = F___wasilibc_find_relpath_alloc(m, v307, v332+int32(12), v339, v337+int32(332))
	mBase = m.M
	v343 = m.ExcPending
	if v343 != 0 {
		goto L25
	} else {
		goto L96
	}
L94:
	;
	goto L93
L95:
	;
	m.G0 = v332 + int32(16)
	v582 = v462
	goto L89
L96:
	;
	if v342 == int32(-1) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v346 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(44)
	v462 = int32(-1)
	goto L95
L98:
	;
	goto L99
L99:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4)))
	v359 = m.G0
	v361 = v359 + int32(-64)
	m.G0 = v361
	v368 = F___wasi_path_filestat_get(m, v342, int32(0), v349, v361)
	mBase = m.M
	if v368 != 0 {
		goto L102
	} else {
		goto L103
	}
L100:
	;
	v462 = v452
	goto L95
L101:
	;
	m.G0 = v361 - int32(-64)
	goto L100
L102:
	;
	v369 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 4))) = v368
	v452 = int32(-1)
	goto L101
L103:
	;
	goto L104
L104:
	;
	v371 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 24, 8))) = v371
	v373 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 16, 8))) = v373
	v375 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 8, 8))) = v375
	v377 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 8))) = v377
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 56, 8))) = v371
	v381 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 48, 8))) = v381
	v383 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 100, 4))) = v383
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 84, 4))) = v383
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(48))), 0, 8))) = v371
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(56))), 0, 8))) = v371
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323-int32(-64))), 0, 8))) = v371
	v400 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 56, 8)))
	v401 = int64(1000000000)
	v402 = base.I64_div_u_s(v400, v401)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 104, 8))) = v402
	v404 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 48, 8)))
	v406 = base.I64_div_u_s(v404, v401)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 88, 8))) = v406
	v408 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 40, 8)))
	v410 = base.I64_div_u_s(v408, v401)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 72, 8))) = v410
	v414 = v408 - v410*v401
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 80, 4))) = uint32(v414)
	v418 = v404 - v406*v401
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 96, 4))) = uint32(v418)
	v422 = v400 - v402*v401
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 112, 4))) = uint32(v422)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(156))), 0, 4))) = v383
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(148))), 0, 8))) = v371
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(140))), 0, 8))) = v371
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 116, 8))) = v371
	v438 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 16, 1))))
	v442 = (v438 - int32(1)) & int32(255)
	if base.Ui32(int32(8)) < base.Ui32(v442) {
		v452 = v383
		goto L101
	} else {
		goto L105
	}
L105:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442<<(uint(int32(2))%32))), 8954352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(40))), 0, 4))) = v449
	v452 = v383
	goto L101
L106:
	;
	v582 = v568
	goto L89
L107:
	;
	m.G0 = v477 - int32(-64)
	goto L106
L108:
	;
	v485 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 0, 4))) = v484
	v568 = int32(-1)
	goto L107
L109:
	;
	goto L110
L110:
	;
	v487 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 24, 8))) = v487
	v489 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 16, 8))) = v489
	v491 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 8, 8))) = v491
	v493 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 8))) = v493
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 56, 8))) = v487
	v497 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 48, 8))) = v497
	v499 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 100, 4))) = v499
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 84, 4))) = v499
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(48))), 0, 8))) = v487
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(56))), 0, 8))) = v487
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323-int32(-64))), 0, 8))) = v487
	v516 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 56, 8)))
	v517 = int64(1000000000)
	v518 = base.I64_div_u_s(v516, v517)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 104, 8))) = v518
	v520 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 48, 8)))
	v522 = base.I64_div_u_s(v520, v517)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 88, 8))) = v522
	v524 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 40, 8)))
	v526 = base.I64_div_u_s(v524, v517)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 72, 8))) = v526
	v530 = v524 - v526*v517
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 80, 4))) = uint32(v530)
	v534 = v520 - v522*v517
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 96, 4))) = uint32(v534)
	v538 = v516 - v518*v517
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 112, 4))) = uint32(v538)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(156))), 0, 4))) = v499
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(148))), 0, 8))) = v487
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(140))), 0, 8))) = v487
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 116, 8))) = v487
	v554 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 16, 1))))
	v558 = (v554 - int32(1)) & int32(255)
	if base.Ui32(int32(8)) < base.Ui32(v558) {
		v568 = v499
		goto L107
	} else {
		goto L111
	}
L111:
	;
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558<<(uint(int32(2))%32))), 8954352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(40))), 0, 4))) = v565
	v568 = v499
	goto L107
L112:
	;
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v585 == int32(44) {
		goto L4
	} else {
		goto L113
	}
L113:
	;
	goto L8
L114:
	;
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608<<(uint(int32(2))%32))), 8954324, 4)))
	v615 = v613
	goto L116
L115:
	;
	v615 = int32(0)
	goto L116
L116:
	;
	v617 = v615
	v620 = v601
	goto L6
}
func F_readlink(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v15 = m.G1
	v17 = v15 + int32(328)
	v20 = F___wasilibc_find_relpath_alloc(m, l0, v10+int32(12), v17, v15+int32(332))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		if v20 == int32(-1) {
			v26 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(44)
			v49 = int32(-1)
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
			v30 = m.G0
			v32 = v30 - int32(16)
			m.G0 = v32
			v36 = F_strlen(m, v29)
			mBase = m.M
			v37 = m.Wasi_snapshot_preview1.Path_readlink(m, v20, v29, v36, l1, l2, v32+int32(12))
			mBase = m.M
			v39 = v37 & int32(65535)
			if v39 != 0 {
				v40 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = v39
				v44 = int32(-1)
			} else {
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
				v44 = v43
			}
			m.G0 = v32 + int32(16)
			v49 = v44
		}
		m.G0 = v10 + int32(16)
		return v49
	}
}
func F_refpos_order_cmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 536, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F_remove_io_thread(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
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
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v188 int32
	_ = v188
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 144, 4)))
	if v5 == l0 {
		v8 = F_my_b_flush_io_cache(m, l0, int32(1))
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return
		} else {
			v10 = F___pthread_mutex_lock(m, v4)
			mBase = m.M
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 160, 4)))
			v13 = v11 - int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 160, 4))) = v13
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 144, 4)))
			if v17 == l0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 144, 4))) = int32(0)
			} else {
			}
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 156, 4)))
			v23 = v21 - int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 156, 4))) = v23
			if v23 == int32(0) {
				v28 = v4 + int32(80)
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
				if v30 == int32(0) {
					v34 = F___private_cond_signal(m, v28, int32(1))
					mBase = m.M
				} else {
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
					if v35 != 0 {
						v37 = v4 + int32(88)
						for {
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
							v44 = base.AtomicRmwCmpxchg32(m, v37, int32(0), v40, v40+int32(1))
							if v40 != v44 {
								continue
							} else {
								break
							}
							break
						}
						F___wasilibc_futex_wake_wasix(m, v37, int32(1))
						mBase = m.M
					} else {
					}
				}
				v55 = v4 + int32(28)
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
				if v57 == int32(0) {
					v61 = F___private_cond_signal(m, v55, int32(-1))
					mBase = m.M
				} else {
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 4)))
					if v62 != 0 {
						v64 = v4 + int32(36)
						for {
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
							v71 = base.AtomicRmwCmpxchg32(m, v64, int32(0), v67, v67+int32(1))
							if v67 != v71 {
								continue
							} else {
								break
							}
							break
						}
						F___wasilibc_futex_wake_wasix(m, v64, int32(2147483647))
						mBase = m.M
					} else {
					}
				}
			} else {
			}
			v81 = F___pthread_mutex_unlock(m, v4)
			mBase = m.M
			if v13 == int32(0) {
				v85 = v4 + int32(80)
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
				if v88 == int32(0) {
				} else {
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4)))
					if v91 == int32(0) {
					} else {
						v95 = v4 + int32(92)
						for {
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
							v103 = base.AtomicRmwCmpxchg32(m, v95, int32(0), v99, v99|int32(-2147483648))
							if v99 != v103 {
								continue
							} else {
								break
							}
							break
						}
						v106 = v4 + int32(88)
						for {
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
							v114 = base.AtomicRmwCmpxchg32(m, v106, int32(0), v110, v110+int32(1))
							if v110 != v114 {
								continue
							} else {
								break
							}
							break
						}
						v116 = int32(2147483647)
						F___wasilibc_futex_wake_wasix(m, v106, v116)
						mBase = m.M
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
						if v118&v116 == int32(0) {
						} else {
							v124 = v118
							for {
								F___wait(m, v95, int32(0), v124)
								mBase = m.M
								v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
								if v128&int32(2147483647) != 0 {
									v124 = v128
									continue
								} else {
									break
								}
								break
							}
						}
					}
				}
				v136 = v4 + int32(28)
				v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
				if v139 == int32(0) {
				} else {
					v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 12, 4)))
					if v142 == int32(0) {
					} else {
						v146 = v4 + int32(40)
						for {
							v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
							v154 = base.AtomicRmwCmpxchg32(m, v146, int32(0), v150, v150|int32(-2147483648))
							if v150 != v154 {
								continue
							} else {
								break
							}
							break
						}
						v157 = v4 + int32(36)
						for {
							v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
							v165 = base.AtomicRmwCmpxchg32(m, v157, int32(0), v161, v161+int32(1))
							if v161 != v165 {
								continue
							} else {
								break
							}
							break
						}
						v167 = int32(2147483647)
						F___wasilibc_futex_wake_wasix(m, v157, v167)
						mBase = m.M
						v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
						if v169&v167 == int32(0) {
						} else {
							v175 = v169
							for {
								F___wait(m, v146, int32(0), v175)
								mBase = m.M
								v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
								if v179&int32(2147483647) != 0 {
									v175 = v179
									continue
								} else {
									break
								}
								break
							}
						}
					}
				}
				v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
			} else {
			}
			return
		}
	} else {
		v10 = F___pthread_mutex_lock(m, v4)
		mBase = m.M
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 160, 4)))
		v13 = v11 - int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 160, 4))) = v13
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 144, 4)))
		if v17 == l0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 144, 4))) = int32(0)
		} else {
		}
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 156, 4)))
		v23 = v21 - int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 156, 4))) = v23
		if v23 == int32(0) {
			v28 = v4 + int32(80)
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
			if v30 == int32(0) {
				v34 = F___private_cond_signal(m, v28, int32(1))
				mBase = m.M
			} else {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
				if v35 != 0 {
					v37 = v4 + int32(88)
					for {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
						v44 = base.AtomicRmwCmpxchg32(m, v37, int32(0), v40, v40+int32(1))
						if v40 != v44 {
							continue
						} else {
							break
						}
						break
					}
					F___wasilibc_futex_wake_wasix(m, v37, int32(1))
					mBase = m.M
				} else {
				}
			}
			v55 = v4 + int32(28)
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
			if v57 == int32(0) {
				v61 = F___private_cond_signal(m, v55, int32(-1))
				mBase = m.M
			} else {
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 4)))
				if v62 != 0 {
					v64 = v4 + int32(36)
					for {
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
						v71 = base.AtomicRmwCmpxchg32(m, v64, int32(0), v67, v67+int32(1))
						if v67 != v71 {
							continue
						} else {
							break
						}
						break
					}
					F___wasilibc_futex_wake_wasix(m, v64, int32(2147483647))
					mBase = m.M
				} else {
				}
			}
		} else {
		}
		v81 = F___pthread_mutex_unlock(m, v4)
		mBase = m.M
		if v13 == int32(0) {
			v85 = v4 + int32(80)
			v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
			if v88 == int32(0) {
			} else {
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4)))
				if v91 == int32(0) {
				} else {
					v95 = v4 + int32(92)
					for {
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
						v103 = base.AtomicRmwCmpxchg32(m, v95, int32(0), v99, v99|int32(-2147483648))
						if v99 != v103 {
							continue
						} else {
							break
						}
						break
					}
					v106 = v4 + int32(88)
					for {
						v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
						v114 = base.AtomicRmwCmpxchg32(m, v106, int32(0), v110, v110+int32(1))
						if v110 != v114 {
							continue
						} else {
							break
						}
						break
					}
					v116 = int32(2147483647)
					F___wasilibc_futex_wake_wasix(m, v106, v116)
					mBase = m.M
					v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
					if v118&v116 == int32(0) {
					} else {
						v124 = v118
						for {
							F___wait(m, v95, int32(0), v124)
							mBase = m.M
							v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
							if v128&int32(2147483647) != 0 {
								v124 = v128
								continue
							} else {
								break
							}
							break
						}
					}
				}
			}
			v136 = v4 + int32(28)
			v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
			if v139 == int32(0) {
			} else {
				v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 12, 4)))
				if v142 == int32(0) {
				} else {
					v146 = v4 + int32(40)
					for {
						v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
						v154 = base.AtomicRmwCmpxchg32(m, v146, int32(0), v150, v150|int32(-2147483648))
						if v150 != v154 {
							continue
						} else {
							break
						}
						break
					}
					v157 = v4 + int32(36)
					for {
						v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
						v165 = base.AtomicRmwCmpxchg32(m, v157, int32(0), v161, v161+int32(1))
						if v161 != v165 {
							continue
						} else {
							break
						}
						break
					}
					v167 = int32(2147483647)
					F___wasilibc_futex_wake_wasix(m, v157, v167)
					mBase = m.M
					v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
					if v169&v167 == int32(0) {
					} else {
						v175 = v169
						for {
							F___wait(m, v146, int32(0), v175)
							mBase = m.M
							v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
							if v179&int32(2147483647) != 0 {
								v175 = v179
								continue
							} else {
								break
							}
							break
						}
					}
				}
			}
			v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
		} else {
		}
		return
	}
}
func F_reset_root_defaults(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v96 int64
	_ = v96
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v114 int64
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	v7 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 26, 2))))
	if v7&int32(2) != 0 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	return
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
	goto L1
L3:
	;
	if v70 == int32(0) {
		goto L2
	} else {
		goto L9
	}
L4:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521864, 0, 4)))
	v15 = int32(0)
	v16 = v15 - v11
	v17 = (l1 + v11 - int32(1)) & v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v17
	if l2 == v15 {
		goto L2
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v26 = l1 - int32(33)
	v29 = int32(base.Ui32(v26)>>(uint(int32(1))%32)) | v26
	v32 = int32(base.Ui32(v29)>>(uint(int32(2))%32)) | v29
	v35 = int32(base.Ui32(v32)>>(uint(int32(4))%32)) | v32
	v38 = int32(base.Ui32(v35)>>(uint(int32(8))%32)) | v35
	v43 = int32(base.Ui32(v38)>>(uint(int32(16))%32)) | v38 - int32(31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v43
	if l2 == int32(0) {
		goto L2
	} else {
		goto L8
	}
L7:
	;
	v68 = v17
	v70 = (l2 + v11 - int32(1)) & v16
	goto L3
L8:
	;
	v48 = l2 - int32(33)
	v51 = int32(base.Ui32(v48)>>(uint(int32(1))%32)) | v48
	v54 = int32(base.Ui32(v51)>>(uint(int32(2))%32)) | v51
	v57 = int32(base.Ui32(v54)>>(uint(int32(4))%32)) | v54
	v60 = int32(base.Ui32(v57)>>(uint(int32(8))%32)) | v57
	v68 = v43
	v70 = int32(base.Ui32(v60)>>(uint(int32(16))%32)) | v60 - int32(31)
	goto L3
L9:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v73 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 8, 4)))
	if v74 == v68 {
		goto L1
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v76 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L12
L14:
	;
	v78 = l0
	v79 = v76
	goto L17
L15:
	;
	v123 = l0
	v126 = v7
	goto L16
L16:
	;
	if v126&int32(2) != 0 {
		goto L39
	} else {
		goto L40
	}
L17:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
	if v68 == v83 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 26, 2))))
	v123 = v118
	v126 = v121
	goto L16
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v79
	return
L20:
	;
	goto L21
L21:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
	if v83 != v86+int32(16) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	if v120 != 0 {
		v78 = v118
		v79 = v120
		goto L17
	} else {
		goto L36
	}
L23:
	;
	v118 = v79
	goto L22
L24:
	;
	goto L25
L25:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4))) = v90
	v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 26, 2))))
	if v92&int32(2) != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v96 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4))))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521896, 0, 4)))
	m.T0[v101].(func(*base.Module, int64, int32))(m, int64(0)-v96, v92&int32(1))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L28
L28:
	;
	F_my_free(m, v79)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L29
	} else {
		goto L35
	}
L29:
	;
	return
L30:
	;
	if v79 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v118 = v78
	goto L22
L32:
	;
	F_dlfree(m, v79)
	mBase = m.M
	goto L31
L33:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v107 == int32(0) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v111 = F_malloc_usable_size(m, v79)
	mBase = m.M
	v114 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v111))
	goto L32
L35:
	;
	v118 = v78
	goto L22
L36:
	;
	goto L18
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
	return
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 8, 4))) = v165
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 4))) = v165 - int32(16)
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = v170
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v164
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4))) = v164
	return
L39:
	;
	v130 = int32(0)
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521864, 0, 4)))
	v138 = (v68 + v132 - int32(1)) & (v130 - v132)
	v139 = F_my_virtual_mem_commit(m, v130, v138)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L29
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v154 = int32(16)
	v160 = F_my_malloc(m, v68, v126&int32(65535)<<(uint(v154)%32)&int32(65536)|v154)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L29
	} else {
		goto L45
	}
L42:
	;
	if v139 == int32(0) {
		goto L37
	} else {
		goto L43
	}
L43:
	;
	v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 26, 2))))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521896, 0, 4)))
	m.T0[v148].(func(*base.Module, int64, int32))(m, base.I64_extend_i32_u(v138), v144&int32(1))
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L29
	} else {
		goto L44
	}
L44:
	;
	v164 = v139
	v165 = v138
	goto L38
L45:
	;
	if v160 == int32(0) {
		goto L37
	} else {
		goto L46
	}
L46:
	;
	v164 = v160
	v165 = v68
	goto L38
}
func F_resolve_charset(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v6 = F_get_charset_by_csname(m, l0, int32(32), l3)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 != 0 {
			v10 = v6
		} else {
			v10 = l1
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v10
		return base.B2i32(v6 == int32(0))
	}
}
func F_rw_pr_destroy(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v55 int32
	_ = v55
	v3 = l0 + int32(24)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	if v6 == int32(0) {
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 12, 4)))
		if v9 == int32(0) {
		} else {
			v13 = l0 + int32(36)
			for {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
				v21 = base.AtomicRmwCmpxchg32(m, v13, int32(0), v17, v17|int32(-2147483648))
				if v17 != v21 {
					continue
				} else {
					break
				}
				break
			}
			v24 = l0 + int32(32)
			for {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
				v32 = base.AtomicRmwCmpxchg32(m, v24, int32(0), v28, v28+int32(1))
				if v28 != v32 {
					continue
				} else {
					break
				}
				break
			}
			v34 = int32(2147483647)
			F___wasilibc_futex_wake_wasix(m, v24, v34)
			mBase = m.M
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
			if v36&v34 == int32(0) {
			} else {
				v42 = v36
				for {
					F___wait(m, v13, int32(0), v42)
					mBase = m.M
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
					if v46&int32(2147483647) != 0 {
						v42 = v46
						continue
					} else {
						break
					}
					break
				}
			}
		}
	}
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	return
}

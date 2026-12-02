package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_X509V3_EXT_nconf_nid(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	if l3 == int32(0) {
		return int32(0)
	} else {
		v9 = F_createExtFromStr(m, l2, l3)
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			return v9
		}
	}
}
func F_wolfSSL_X509V3_EXT_print(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v136 int32
	_ = v136
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v224 int32
	_ = v224
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v289 int32
	_ = v289
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	v5 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(240)
	m.G0 = v13
	if l0 == v5 {
		v303 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v13 + int32(240)
	return v303
L2:
	;
	if l1 == int32(0) {
		v303 = v5
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v20 == int32(0) {
		v303 = v5
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v24 = int32(0)
	if v24 < l3 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v27 = l3
	goto L7
L6:
	;
	v27 = v24
	goto L7
L7:
	;
	if int32(40) <= v27 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v30 = int32(40)
	goto L10
L9:
	;
	v30 = v27
	goto L10
L10:
	;
	v31 = int32(0)
	v32 = F_wolfSSL_OBJ_obj2nid(m, v20)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v298 = F_wolfSSL_BIO_write(m, l0, v13+int32(96), v289)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L14
	} else {
		goto L87
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = l1 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = int32(8951523)
	v281 = F_snprintf(m, v13+int32(96), int32(129), int32(8505577), v13)
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L14
	} else {
		goto L85
	}
L13:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	if v154 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L14:
	;
	return int32(0)
L15:
	;
	if v32 <= int32(2146180521) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	if v32 <= int32(2145328553) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	if v32 <= int32(2146442665) {
		goto L26
	} else {
		goto L27
	}
L19:
	;
	if v32 == int32(67109166) {
		v289 = v31
		goto L11
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	if v32 == int32(2145328554) {
		v289 = v31
		goto L11
	} else {
		goto L24
	}
L22:
	;
	if v32 != int32(2145131946) {
		goto L12
	} else {
		goto L23
	}
L23:
	;
	goto L13
L24:
	;
	if v32 == int32(2145394090) {
		v289 = v31
		goto L11
	} else {
		goto L25
	}
L25:
	;
	goto L12
L26:
	;
	if v32 != int32(2146180522) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L28
L28:
	;
	if v32 == int32(2146442666) {
		v289 = v31
		goto L11
	} else {
		goto L59
	}
L29:
	;
	if v32 != int32(2146311594) {
		goto L12
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v116 = int32(8772406)
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8772406, 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 92, 1))) = uint8(v117)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8772406, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 88, 4))) = v119
	v122 = int32(8774618)
	v123 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8774618, 4, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 84, 2))) = uint16(v123)
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8774618, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = v125
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = int32(8951523)
	if v127 != 0 {
		goto L54
	} else {
		goto L55
	}
L32:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
	if v54 == int32(0) {
		v289 = v31
		goto L11
	} else {
		goto L33
	}
L33:
	;
	v58 = v54
	v60 = v31
	goto L34
L34:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 20, 4)))
	if v67 != int32(1) {
		v110 = v60
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v289 = v110
	goto L11
L36:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
	if v115 != 0 {
		v58 = v115
		v60 = v110
		goto L34
	} else {
		goto L53
	}
L37:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	if v70 == int32(0) {
		v110 = v60
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v73 = int32(0)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 64, 4)))
	if int32(127) < v75 {
		v303 = v73
		goto L1
	} else {
		goto L39
	}
L39:
	;
	v79 = v75 + int32(2)
	v81 = F_wolfSSL_Malloc(m, v79+v30)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L14
	} else {
		goto L40
	}
L40:
	;
	if v81 == int32(0) {
		v303 = v73
		goto L1
	} else {
		goto L41
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4))) = v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = int32(8951523)
	v92 = F_snprintf(m, v81, v79, int32(8505577), v13+int32(32))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L14
	} else {
		goto L44
	}
L42:
	;
	if v92 != 0 {
		goto L49
	} else {
		goto L50
	}
L43:
	;
	F_wolfSSL_Free(m, v81)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L14
	} else {
		goto L48
	}
L44:
	;
	if v92 < int32(0) {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	if v79 <= v92 {
		goto L43
	} else {
		goto L46
	}
L46:
	;
	v97 = v60 + v92
	if v97 < int32(129) {
		goto L42
	} else {
		goto L47
	}
L47:
	;
	goto L43
L48:
	;
	v303 = v73
	goto L1
L49:
	;
	base.MemoryCopy(m, v13+int32(96)+v60, v81, v92)
	goto L51
L50:
	;
	goto L51
L51:
	;
	F_wolfSSL_Free(m, v81)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L14
	} else {
		goto L52
	}
L52:
	;
	v110 = v97
	goto L36
L53:
	;
	goto L35
L54:
	;
	v136 = v13 + int32(88)
	goto L56
L55:
	;
	v136 = v13 + int32(80)
	goto L56
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v136
	v145 = F_snprintf(m, v13+int32(96), int32(129), int32(8505978), v13+int32(16))
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L14
	} else {
		goto L57
	}
L57:
	;
	if v145 < int32(129) {
		v289 = v145
		goto L11
	} else {
		goto L58
	}
L58:
	;
	v303 = int32(0)
	goto L1
L59:
	;
	if v32 != int32(2146508202) {
		goto L12
	} else {
		goto L60
	}
L60:
	;
	goto L13
L61:
	;
	v267 = int32(128)
	if v267 <= v258 {
		goto L82
	} else {
		goto L83
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4))) = int32(8951523)
	v255 = F_snprintf(m, v13+int32(96), int32(129), int32(8505577), v13+int32(48))
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L14
	} else {
		goto L81
	}
L63:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	if v157 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 4))) = v224
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 4))) = int32(8951523)
	v238 = F_snprintf(m, v13+int32(96), int32(129), int32(8505577), v13-int32(-64))
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L14
	} else {
		goto L79
	}
L65:
	;
	v161 = F_wolfSSL_Malloc(m, int32(1))
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L14
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v169 = F_wolfSSL_Malloc(m, v157*int32(3))
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L14
	} else {
		goto L70
	}
L68:
	;
	if v161 == int32(0) {
		goto L62
	} else {
		goto L69
	}
L69:
	;
	v165 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))) = uint8(v165)
	v224 = v161
	goto L64
L70:
	;
	if v169 == int32(0) {
		goto L62
	} else {
		goto L71
	}
L71:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	if v173 <= int32(0) {
		v224 = v169
		goto L64
	} else {
		goto L72
	}
L72:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v179 = v169
	v180 = v31
	goto L73
L73:
	;
	v187 = int32(1)
	v189 = int32(15927376)
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v176)), 0, 1))))
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+v191&int32(15))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+v187)), 0, 1))) = uint8(v195)
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+int32(base.Ui32(v191)>>(uint(int32(4))%32)))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v200)
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	if v180 < v206-v187 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	v224 = v169
	goto L64
L75:
	;
	v210 = int32(58)
	goto L77
L76:
	;
	v210 = int32(0)
	goto L77
L77:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+int32(2))), 0, 1))) = uint8(v210)
	v215 = v180 + int32(1)
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	if v215 < v216 {
		v179 = v179 + int32(3)
		v180 = v215
		goto L73
	} else {
		goto L78
	}
L78:
	;
	goto L74
L79:
	;
	F_wolfSSL_Free(m, v224)
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L14
	} else {
		goto L80
	}
L80:
	;
	v258 = v238
	goto L61
L81:
	;
	v258 = v255
	goto L61
L82:
	;
	v270 = v267
	goto L84
L83:
	;
	v270 = v258
	goto L84
L84:
	;
	v289 = v270
	goto L11
L85:
	;
	if v281 <= int32(128) {
		v289 = v281
		goto L11
	} else {
		goto L86
	}
L86:
	;
	v303 = int32(0)
	goto L1
L87:
	;
	v303 = base.B2i32(v298 == v289)
	goto L1
}

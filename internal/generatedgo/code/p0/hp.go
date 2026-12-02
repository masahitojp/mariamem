package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_hp_rb_make_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 float32
	_ = v63
	var v68 float64
	_ = v68
	var v77 int32
	_ = v77
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v110, v110__h uint64
	_, _ = v110, v110__h
	var v112, v112__h uint64
	_, _ = v112, v112__h
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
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
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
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
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v355 int32
	_ = v355
	var v369 int32
	_ = v369
	var v375 int32
	_ = v375
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v29 = l1
	v31 = v19
	goto L4
L2:
	;
	v375 = l1
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 4))) = l3
	return v375 - l1
L4:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 21, 1))))
	if v42 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v375 = v355
	goto L3
L6:
	;
	v369 = v31 + int32(24)
	if base.Ui32(v369) < base.Ui32(v19+v18*int32(24)) {
		v29 = v355
		v31 = v369
		goto L4
	} else {
		goto L86
	}
L7:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v43)), 0, 1))))
	v46 = v45 & v42
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))) = uint8(base.B2i32(v46 == int32(0)))
	v51 = v29 + int32(1)
	if v46 != 0 {
		v355 = v51
		goto L6
	} else {
		goto L10
	}
L8:
	;
	v53 = v29
	goto L9
L9:
	;
	v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 14, 2))))
	if v54&int32(64) != 0 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v53 = v51
	goto L9
L11:
	;
	v259 = v246 & int32(3)
	if v259 != 0 {
		goto L76
	} else {
		goto L77
	}
L12:
	;
	v239 = v53
	v244 = v77
	v246 = v59
	goto L11
L13:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v58 = l2 + v57
	v59 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 2))))
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 1))))
	switch v60 - int32(5) {
	case 0:
		goto L18
	case 1:
		goto L17
	default:
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	if v54&int32(8) != 0 {
		goto L34
	} else {
		goto L35
	}
L16:
	;
	if v59 == int32(0) {
		v355 = v53
		goto L6
	} else {
		goto L27
	}
L17:
	;
	v68 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8)))
	if base.F64_eq(v68, v68) != 0 {
		goto L16
	} else {
		goto L23
	}
L18:
	;
	v63 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	if base.F32_eq(v63, v63) != 0 {
		goto L16
	} else {
		goto L19
	}
L19:
	;
	if v59 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	base.MemoryFill(m, v53, int32(0), v59)
	goto L22
L21:
	;
	goto L22
L22:
	;
	v355 = v53 + v59
	goto L6
L23:
	;
	if v59 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	base.MemoryFill(m, v53, int32(0), v59)
	goto L26
L25:
	;
	goto L26
L26:
	;
	v355 = v53 + v59
	goto L6
L27:
	;
	v77 = v58 + v59
	if base.Ui32(v59) < base.Ui32(int32(16)) {
		goto L12
	} else {
		goto L28
	}
L28:
	;
	if base.B2i32(base.Ui32(v53) < base.Ui32(v77))&base.B2i32(base.Ui32(v58) < base.Ui32(v53+v59)) != 0 {
		goto L12
	} else {
		goto L29
	}
L29:
	;
	v89 = v59 & int32(65520)
	v91 = v53 + v89
	v96 = v53
	v101 = l2 - int32(16) + (v59 + v57)
	v102 = v89
	goto L30
L30:
	;
	v109 = int32(0)
	base.Simd_p_fx196(m, v101, v96, 0x0, 0x0)
	v115 = int32(16)
	v120 = v102 - v115
	if v120 != 0 {
		v96 = v96 + v115
		v101 = v101 - v115
		v102 = v120
		goto L30
	} else {
		goto L32
	}
L31:
	;
	if v59 == v89 {
		v355 = v91
		goto L6
	} else {
		goto L33
	}
L32:
	;
	goto L31
L33:
	;
	v239 = v91
	v244 = v77 - v89
	v246 = v59 & int32(15)
	goto L11
L34:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v125 = l2 + v124
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 22, 1))))
	if v126 == int32(1) {
		goto L38
	} else {
		goto L39
	}
L35:
	;
	goto L36
L36:
	;
	v170 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 2))))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 88, 4)))
	if base.Ui32(v172) < base.Ui32(int32(2)) {
		v195 = v170
		goto L59
	} else {
		goto L60
	}
L37:
	;
	v132 = v125 + v126
	v133 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 2))))
	if base.Ui32(v131) < base.Ui32(v133) {
		goto L42
	} else {
		goto L43
	}
L38:
	;
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))))
	v131 = v129
	goto L37
L39:
	;
	goto L40
L40:
	;
	v130 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 2))))
	v131 = v130
	goto L37
L41:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))) = uint8(v166)
	if v149 != 0 {
		goto L56
	} else {
		goto L57
	}
L42:
	;
	v135 = v131
	goto L44
L43:
	;
	v135 = v133
	goto L44
L44:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 88, 4)))
	v138 = base.I32_div_u_s(v133, v137)
	if base.Ui32(v138) < base.Ui32(v135) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 104, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 8, 4)))
	v143 = m.T0[v142].(func(*base.Module, int32, int32, int32, int32) int32)(m, v136, v132, v135+v132, v138)
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	v147 = v138
	goto L47
L47:
	;
	if base.Ui32(v147) < base.Ui32(v135) {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	return int32(0)
L49:
	;
	v147 = v143
	goto L47
L50:
	;
	v149 = v147
	goto L52
L51:
	;
	v149 = v135
	goto L52
L52:
	;
	if base.Ui32(v149) < base.Ui32(int32(255)) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v165 = v53 + int32(1)
	v166 = v149
	goto L41
L54:
	;
	goto L55
L55:
	;
	v154 = int32(8)
	v160 = v149<<(uint(v154)%32) | int32(base.Ui32(v149&int32(65280))>>(uint(v154)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 1, 2))) = uint16(v160)
	v165 = v53 + int32(3)
	v166 = int32(255)
	goto L41
L56:
	;
	base.MemoryCopy(m, v165, v132, v149)
	goto L58
L57:
	;
	goto L58
L58:
	;
	v355 = v149 + v165
	goto L6
L59:
	;
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 1))))
	if v199 != int32(19) {
		v228 = v195
		v229 = v53
		goto L67
	} else {
		goto L68
	}
L60:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v176 = l2 + v175
	v178 = base.I32_div_u_s(v170, v172)
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 104, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 8, 4)))
	v181 = m.T0[v180].(func(*base.Module, int32, int32, int32, int32) int32)(m, v171, v176, v170+v176, v178)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L48
	} else {
		goto L61
	}
L61:
	;
	v183 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 2))))
	if base.Ui32(v181) < base.Ui32(v183) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v185 = v181
	goto L64
L63:
	;
	v185 = v183
	goto L64
L64:
	;
	if base.Ui32(v183) <= base.Ui32(v181) {
		v195 = v185
		goto L59
	} else {
		goto L65
	}
L65:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 104, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 52, 4)))
	m.T0[v192].(func(*base.Module, int32, int32, int32, int32))(m, v187, v185+v53, v183-v185, int32(32))
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L48
	} else {
		goto L66
	}
L66:
	;
	v195 = v185
	goto L59
L67:
	;
	if v228 != 0 {
		goto L73
	} else {
		goto L74
	}
L68:
	;
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 23, 1))))
	if v202 == int32(0) {
		v228 = v195
		v229 = v53
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v205 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 2))))
	v206 = l2 + v205
	v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 1))))
	v208 = int32(-1)
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 22, 1))))
	if base.Ui32(int32(9)) <= base.Ui32(v212+v202) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 1, 1))))
	v220 = v216<<(uint(int32(8))%32) | v207
	goto L72
L71:
	;
	v220 = v207
	goto L72
L72:
	;
	v222 = (v208<<(uint(v202)%32) ^ v208) & int32(base.Ui32(v220)>>(uint(v212)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))) = uint8(v222)
	v224 = int32(1)
	v228 = v195 - v224
	v229 = v53 + v224
	goto L67
L73:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	base.MemoryCopy(m, v229, l2+v234, v228)
	goto L75
L74:
	;
	goto L75
L75:
	;
	v237 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 2))))
	v355 = v229 + v237
	goto L6
L76:
	;
	v262 = v239
	v266 = v259
	v267 = v244
	goto L79
L77:
	;
	v287 = v239
	v292 = v244
	v294 = v246
	goto L78
L78:
	;
	if base.Ui32(v246-int32(1)) < base.Ui32(int32(3)) {
		v355 = v287
		goto L6
	} else {
		goto L82
	}
L79:
	;
	v279 = int32(1)
	v280 = v267 - v279
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 1))) = uint8(v281)
	v284 = v262 + v279
	v286 = v266 - v279
	if v286 != 0 {
		v262 = v284
		v266 = v286
		v267 = v280
		goto L79
	} else {
		goto L81
	}
L80:
	;
	v287 = v284
	v292 = v280
	v294 = v246 & int32(65532)
	goto L78
L81:
	;
	goto L80
L82:
	;
	v308 = v292 - int32(4)
	v312 = v287
	v315 = v294
	goto L83
L83:
	;
	v325 = int32(3)
	v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+v325)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 1))) = uint8(v327)
	v329 = int32(1)
	v331 = int32(2)
	v333 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+v331)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312+v329)), 0, 1))) = uint8(v333)
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+v329)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312+v331)), 0, 1))) = uint8(v339)
	v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312+v325)), 0, 1))) = uint8(v343)
	v345 = int32(4)
	v348 = v312 + v345
	v350 = v315 - v345
	if v350 != 0 {
		v308 = v308 - v345
		v312 = v348
		v315 = v350
		goto L83
	} else {
		goto L85
	}
L84:
	;
	v355 = v348
	goto L6
L85:
	;
	goto L84
L86:
	;
	goto L5
}
func F_hp_rb_null_key_length(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v7 != 0 {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v12 = v8
		v14 = l1
		for {
			v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(21))), 0, 1))))
			if v20 == int32(0) {
				v28 = v14
				v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(16))), 0, 2))))
				v36 = v28 + v32
			} else {
				v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
				v25 = v14 + int32(1)
				if v23 == int32(0) {
					v36 = v25
				} else {
					v28 = v25
					v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(16))), 0, 2))))
					v36 = v28 + v32
				}
			}
			v38 = v12 + int32(24)
			if base.Ui32(v38) < base.Ui32(v8+v7*int32(24)) {
				v12 = v38
				v14 = v36
				continue
			} else {
				break
			}
			break
		}
		v42 = v36
	} else {
		v42 = l1
	}
	return v42 - l1
}

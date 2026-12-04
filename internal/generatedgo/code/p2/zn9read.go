package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9READ_INFO10read_valueEiP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v258 int32
	_ = v258
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v278 int32
	_ = v278
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v319 int32
	_ = v319
	var v320 int64
	_ = v320
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v338 int32
	_ = v338
	v4 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = int32(18521900)
	v17, v17__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v13, int32(8), v17, v17__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 2))) = uint16(v4)
	goto L1
L1:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v22 != v23 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v319 = int32(m.ExcTag)
	v320 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	v323 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 1))))
	if v323 == int32(1) {
		goto L105
	} else {
		goto L106
	}
L4:
	;
	v45 = l0 + int32(120)
	v51 = v41
	goto L12
L5:
	;
	v26 = v22 - int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v26
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v41 = v28
	goto L4
L6:
	;
	goto L7
L7:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v29 != v30 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v29 + int32(1)
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
	v41 = v35
	goto L4
L9:
	;
	goto L10
L10:
	;
	v38 = F__my_b_get(m, l0+int32(120))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L3
	} else {
		goto L11
	}
L11:
	;
	v41 = v38
	goto L4
L12:
	;
	v56 = int32(32)
	if v51&int32(-5) == int32(9) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v62 = v56
	goto L16
L15:
	;
	v62 = v51
	goto L16
L16:
	;
	if v51 == int32(10) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v65 = v56
	goto L19
L18:
	;
	v65 = v62
	goto L19
L19:
	;
	if v51 == int32(-2147483648) {
		v258 = v65
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v293 != v294 {
		goto L98
	} else {
		goto L99
	}
L21:
	;
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 1))))
	if v265 == int32(1) {
		goto L90
	} else {
		goto L91
	}
L22:
	;
	if l1 == v65 {
		v258 = v65
		goto L21
	} else {
		goto L23
	}
L23:
	;
	if v51 == int32(38) {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	v120 = v90
	v122 = v116
	goto L43
L25:
	;
	v116 = int32(1)
	goto L24
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = int32(0)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v73 != v74 {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	goto L28
L28:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 31, 1))) = uint8(v51)
	v104 = F__ZN6String6appendEPKcm(m, l2, v13+int32(31), int32(1))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L3
	} else {
		goto L39
	}
L29:
	;
	if base.Ui32(int32(13)) < base.Ui32(v90) {
		goto L25
	} else {
		goto L37
	}
L30:
	;
	v77 = v73 - int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v77
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	v90 = v79
	goto L29
L31:
	;
	goto L32
L32:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v80 != v81 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v80 + int32(1)
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
	v90 = v86
	goto L29
L34:
	;
	goto L35
L35:
	;
	v87 = F__my_b_get(m, v45)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L3
	} else {
		goto L36
	}
L36:
	;
	v90 = v87
	goto L29
L37:
	;
	if int32(1)<<(uint(v90)%32)&int32(9728) == int32(0) {
		goto L25
	} else {
		goto L38
	}
L38:
	;
	v116 = int32(0)
	goto L24
L39:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 88, 4)))
	if base.Ui32(v107) < base.Ui32(int32(2)) {
		goto L20
	} else {
		goto L40
	}
L40:
	;
	v110 = F__ZN9READ_INFO11read_mbtailEP6String(m, l0, l2)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L3
	} else {
		goto L41
	}
L41:
	;
	if v110 == int32(0) {
		goto L20
	} else {
		goto L42
	}
L42:
	;
	v258 = int32(-2147483648)
	goto L21
L43:
	;
	if v122 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L45:
	;
	v120 = v159
	v122 = int32(0)
	goto L43
L46:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	switch v169 - int32(2) {
	case 0:
		goto L68
	case 1:
		goto L67
	case 2:
		goto L66
	default:
		goto L64
	}
L47:
	;
	v120 = v166
	v122 = int32(1)
	goto L43
L48:
	;
	v166 = int32(32)
	goto L47
L49:
	;
	goto L50
L50:
	;
	if v120 == int32(-2147483648) {
		v258 = v120
		goto L21
	} else {
		goto L51
	}
L51:
	;
	if v120 == int32(59) {
		goto L46
	} else {
		goto L52
	}
L52:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 31, 1))) = uint8(v120)
	v140 = F__ZN6String6appendEPKcm(m, v13+int32(4), v13+int32(31), int32(1))
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L3
	} else {
		goto L53
	}
L53:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v142 != v143 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	if base.Ui32(int32(13)) < base.Ui32(v159) {
		v166 = v159
		goto L47
	} else {
		goto L62
	}
L55:
	;
	v146 = v142 - int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v146
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
	v159 = v148
	goto L54
L56:
	;
	goto L57
L57:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v149 != v150 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v149 + int32(1)
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
	v159 = v155
	goto L54
L59:
	;
	goto L60
L60:
	;
	v156 = F__my_b_get(m, v45)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L3
	} else {
		goto L61
	}
L61:
	;
	v159 = v156
	goto L54
L62:
	;
	if int32(1)<<(uint(v159)%32)&int32(9728) != 0 {
		goto L45
	} else {
		goto L63
	}
L63:
	;
	v166 = v159
	goto L47
L64:
	;
	v205 = int32(38)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 31, 1))) = uint8(v205)
	v210 = F__ZN6String6appendEPKcm(m, l2, v13+int32(31), int32(1))
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L3
	} else {
		goto L75
	}
L65:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 31, 1))) = uint8(v198)
	v203 = F__ZN6String6appendEPKcm(m, l2, v13+int32(31), int32(1))
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L3
	} else {
		goto L74
	}
L66:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
	if v191 == int32(1953461617) {
		v198 = int32(34)
		goto L65
	} else {
		goto L72
	}
L67:
	;
	v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 2))))
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(2))), 0, 1))))
	if v180^int32(28001)|(v185^int32(112)) != 0 {
		goto L64
	} else {
		goto L71
	}
L68:
	;
	v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 2))))
	if v173 == int32(29799) {
		v198 = int32(62)
		goto L65
	} else {
		goto L69
	}
L69:
	;
	v176 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 2))))
	if v176 != int32(29804) {
		goto L64
	} else {
		goto L70
	}
L70:
	;
	v198 = int32(60)
	goto L65
L71:
	;
	v198 = int32(38)
	goto L65
L72:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
	if v194 != int32(1936683105) {
		goto L64
	} else {
		goto L73
	}
L73:
	;
	v198 = int32(39)
	goto L65
L74:
	;
	goto L20
L75:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	if v212 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v247 = int32(59)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 31, 1))) = uint8(v247)
	v252 = F__ZN6String6appendEPKcm(m, l2, v13+int32(31), int32(1))
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L3
	} else {
		goto L89
	}
L77:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v217 = v216 + v212
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if base.Ui32(v218) <= base.Ui32(v217) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if base.Ui32(v220) <= base.Ui32(int32(4095)) {
		goto L81
	} else {
		goto L82
	}
L79:
	;
	goto L80
L80:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v235 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+v217)), 0, 1))) = uint8(v235)
	if v212 != 0 {
		goto L86
	} else {
		goto L87
	}
L81:
	;
	v226 = v220<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v226
	v228 = v226
	goto L83
L82:
	;
	v228 = v220
	goto L83
L83:
	;
	v230 = F__ZN13Binary_string11realloc_rawEm(m, l2+int32(4), v217+v228)
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L3
	} else {
		goto L84
	}
L84:
	;
	if v230 != 0 {
		goto L76
	} else {
		goto L85
	}
L85:
	;
	goto L80
L86:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	base.MemoryCopy(m, v237+v238, v215, v212)
	goto L88
L87:
	;
	goto L88
L88:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v241 + v212
	goto L76
L89:
	;
	goto L20
L90:
	;
	v268 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 1))) = uint8(v268)
	goto L93
L91:
	;
	goto L92
L92:
	;
	m.G0 = v13 + int32(32)
	return v258
L93:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	F_my_free(m, v270)
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	goto L92
L95:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L3
	} else {
		goto L97
	}
L96:
	;
	goto L94
L97:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L98:
	;
	v297 = v293 - int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v297
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 4)))
	v51 = v299
	goto L12
L99:
	;
	goto L100
L100:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v300 != v301 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v300 + int32(1)
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 1))))
	v51 = v306
	goto L12
L102:
	;
	goto L103
L103:
	;
	v307 = F__my_b_get(m, v45)
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L3
	} else {
		goto L104
	}
L104:
	;
	v51 = v307
	goto L12
L105:
	;
	v326 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 1))) = uint8(v326)
	goto L108
L106:
	;
	goto L107
L107:
	;
	{
		m.ExcTag = uint32(v319)
		m.ExcVals[0] = uint64(v320)
		m.ExcPending = 1
	}
	goto L112
L108:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	F_my_free(m, v328)
	mBase = m.M
	v330 = m.ExcPending
	if v330 != 0 {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	goto L107
L110:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v338 = m.ExcPending
	if v338 != 0 {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	goto L109
L112:
	;
	return int32(0)
L113:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN9READ_INFO8unescapeEc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	switch l1 - int32(48) {
	case 0:
		return int32(0)
	default:
		v19 = l1
		return v19
	case 30:
		v17 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 110, 1))) = uint8(v17)
		v19 = l1
		return v19
	case 42:
		return int32(26)
	case 50:
		return int32(8)
	case 62:
		v19 = int32(10)
		return v19
	case 66:
		return int32(13)
	case 68:
		return int32(9)
	}
}

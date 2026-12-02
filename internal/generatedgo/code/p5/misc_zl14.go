package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL14do_merge_patchP6StringP16st_json_engine_tS2_Pb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v190 int32
	_ = v190
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v324 int32
	_ = v324
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v372 int32
	_ = v372
	v11 = m.G0
	v13 = v11 - int32(256)
	m.G0 = v13
	v15 = int32(1)
	v16 = m.G1
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(372))), 0, 4)))
	goto L2
L1:
	;
	m.G0 = v13 + int32(256)
	return v372
L2:
	;
	v21 = F__Z19check_stack_overrunP3THDlPh(m, v19, int32(16000))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v21 != 0 {
		v372 = v15
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v25 = F_json_read_value(m, l1)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	if v25 != 0 {
		v372 = v15
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v27 = F_json_read_value(m, l2)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L3
	} else {
		goto L8
	}
L8:
	;
	if v27 != 0 {
		v372 = v15
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v29 == int32(1) {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	v372 = int32(0)
	goto L1
L11:
	;
	v372 = int32(1)
	goto L1
L12:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v339 = base.B2i32(v337 == int32(7))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v339)
	if v337 == int32(7) {
		goto L10
	} else {
		goto L130
	}
L13:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	v335 = F_json_skip_to_level(m, l1, v334)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L3
	} else {
		goto L128
	}
L14:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	if v32 != int32(1) {
		goto L13
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	if int32(2) < v29 {
		goto L12
	} else {
		goto L127
	}
L17:
	;
	v37 = int32(104)
	base.MemoryCopy(m, v13+int32(148), l1, v37)
	base.MemoryCopy(m, v13+int32(44), l2, v37)
	v43 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v43)
	v46 = v13 + int32(16)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 4))) = v47
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 104, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 4))) = v52
	goto L18
L18:
	;
	v54 = int32(123)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 255, 1))) = uint8(v54)
	v56 = int32(1)
	v61 = F__ZN6String6appendEPKcm(m, l0, v13+int32(255), v56)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L3
	} else {
		goto L19
	}
L19:
	;
	if v61 != 0 {
		v372 = int32(3)
		goto L1
	} else {
		goto L20
	}
L20:
	;
	v63 = F_json_scan_next(m, l1)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L3
	} else {
		goto L22
	}
L21:
	;
	base.MemoryCopy(m, l2, v13+int32(44), int32(104))
	v197 = F_json_scan_next(m, l2)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L3
	} else {
		goto L74
	}
L22:
	;
	if v63 != 0 {
		v190 = v56
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v72 = v56
	goto L24
L24:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v75 == int32(3) {
		v190 = v72
		goto L21
	} else {
		goto L26
	}
L25:
	;
	v190 = v178
	goto L21
L26:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	goto L27
L27:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v90 = F_json_read_keyname_chr(m, l1)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L3
	} else {
		goto L29
	}
L28:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v95 != 0 {
		v372 = int32(1)
		goto L1
	} else {
		goto L31
	}
L29:
	;
	if v90 == int32(0) {
		goto L27
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v72 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v101 = F__ZN6String6appendEPKcm(m, l0, int32(8929302), int32(2))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L3
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v108 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 255, 1))) = uint8(v108)
	v110 = int32(3)
	v114 = F__ZN6String6appendEPKcm(m, l0, v13+int32(255), int32(1))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L3
	} else {
		goto L39
	}
L35:
	;
	if v101 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v372 = int32(3)
	goto L1
L37:
	;
	goto L38
L38:
	;
	base.MemoryCopy(m, l2, v13+int32(44), int32(104))
	goto L34
L39:
	;
	if v114 != 0 {
		v372 = v110
		goto L1
	} else {
		goto L40
	}
L40:
	;
	v117 = F__ZL13append_simpleP6StringPKcm(m, l0, v78, v89-v78)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L3
	} else {
		goto L41
	}
L41:
	;
	if v117 != 0 {
		v372 = v110
		goto L1
	} else {
		goto L42
	}
L42:
	;
	v121 = F__ZN6String6appendEPKcm(m, l0, int32(8807750), int32(2))
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L3
	} else {
		goto L43
	}
L43:
	;
	if v121 != 0 {
		v372 = v110
		goto L1
	} else {
		goto L44
	}
L44:
	;
	goto L48
L45:
	;
	v179 = F_json_scan_next(m, l1)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L3
	} else {
		goto L71
	}
L46:
	;
	v178 = int32(0)
	goto L45
L47:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v162 != 0 {
		goto L64
	} else {
		goto L65
	}
L48:
	;
	v133 = F_json_scan_next(m, l2)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L3
	} else {
		goto L50
	}
L49:
	;
	v156 = F__ZL14do_merge_patchP6StringP16st_json_engine_tS2_Pb(m, l0, l1, l2, v13+int32(15))
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L3
	} else {
		goto L61
	}
L50:
	;
	if v133 != 0 {
		goto L47
	} else {
		goto L51
	}
L51:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	if v135 == int32(3) {
		goto L47
	} else {
		goto L52
	}
L52:
	;
	v139 = v13 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 4, 4))) = v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4))) = v78
	goto L53
L53:
	;
	v144 = F_json_key_matches(m, l2, v13+int32(16))
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L3
	} else {
		goto L54
	}
L54:
	;
	if v144 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v148 = int32(2)
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v149 != 0 {
		v372 = v148
		goto L1
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	goto L49
L58:
	;
	v150 = F_json_skip_key(m, l2)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L3
	} else {
		goto L59
	}
L59:
	;
	if v150 == int32(0) {
		goto L48
	} else {
		goto L60
	}
L60:
	;
	v372 = v148
	goto L1
L61:
	;
	if v156 != 0 {
		v372 = v156
		goto L1
	} else {
		goto L62
	}
L62:
	;
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))))
	if v158 != int32(1) {
		goto L46
	} else {
		goto L63
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v96
	v178 = v72
	goto L45
L64:
	;
	v372 = int32(2)
	goto L1
L65:
	;
	goto L66
L66:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v166 = F_json_skip_key(m, l1)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L3
	} else {
		goto L67
	}
L67:
	;
	if v166 != 0 {
		v372 = int32(1)
		goto L1
	} else {
		goto L68
	}
L68:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v171 = F__ZL13append_simpleP6StringPKcm(m, l0, v164, v169-v164)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L3
	} else {
		goto L69
	}
L69:
	;
	if v171 != 0 {
		v372 = int32(3)
		goto L1
	} else {
		goto L70
	}
L70:
	;
	goto L46
L71:
	;
	if v179 == int32(0) {
		v72 = v178
		goto L24
	} else {
		goto L72
	}
L72:
	;
	goto L25
L73:
	;
	v324 = int32(125)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 255, 1))) = uint8(v324)
	v330 = F__ZN6String6appendEPKcm(m, l0, v13+int32(255), int32(1))
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L3
	} else {
		goto L125
	}
L74:
	;
	if v197 != 0 {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v206 = v190
	goto L76
L76:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	if v209 == int32(3) {
		goto L73
	} else {
		goto L78
	}
L77:
	;
	goto L73
L78:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	goto L79
L79:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v224 = F_json_read_keyname_chr(m, l2)
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L3
	} else {
		goto L81
	}
L80:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v228 != 0 {
		goto L11
	} else {
		goto L83
	}
L81:
	;
	if v224 == int32(0) {
		goto L79
	} else {
		goto L82
	}
L82:
	;
	goto L80
L83:
	;
	base.MemoryCopy(m, l1, v13+int32(148), int32(104))
	goto L86
L84:
	;
	v310 = F_json_scan_next(m, l2)
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L3
	} else {
		goto L123
	}
L85:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v272 != 0 {
		goto L103
	} else {
		goto L104
	}
L86:
	;
	v243 = F_json_scan_next(m, l1)
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L3
	} else {
		goto L88
	}
L87:
	;
	v264 = F_json_skip_key(m, l2)
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L3
	} else {
		goto L99
	}
L88:
	;
	if v243 != 0 {
		goto L85
	} else {
		goto L89
	}
L89:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v245 == int32(3) {
		goto L85
	} else {
		goto L90
	}
L90:
	;
	v249 = v13 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 4, 4))) = v223
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4))) = v212
	goto L91
L91:
	;
	v254 = F_json_key_matches(m, l1, v13+int32(16))
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L3
	} else {
		goto L92
	}
L92:
	;
	if v254 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v258 = int32(2)
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v259 != 0 {
		v372 = v258
		goto L1
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	goto L87
L96:
	;
	v260 = F_json_skip_key(m, l1)
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L3
	} else {
		goto L97
	}
L97:
	;
	if v260 == int32(0) {
		goto L86
	} else {
		goto L98
	}
L98:
	;
	v372 = v258
	goto L1
L99:
	;
	if v264 != 0 {
		goto L11
	} else {
		goto L100
	}
L100:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	v268 = F_json_skip_to_level(m, l1, v267)
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L3
	} else {
		goto L101
	}
L101:
	;
	if v268 == int32(0) {
		v308 = v206
		goto L84
	} else {
		goto L102
	}
L102:
	;
	v372 = int32(1)
	goto L1
L103:
	;
	v372 = int32(2)
	goto L1
L104:
	;
	goto L105
L105:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v206 != 0 {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v282 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 255, 1))) = uint8(v282)
	v284 = int32(3)
	v288 = F__ZN6String6appendEPKcm(m, l0, v13+int32(255), int32(1))
	mBase = m.M
	v289 = m.ExcPending
	if v289 != 0 {
		goto L3
	} else {
		goto L110
	}
L107:
	;
	v277 = F__ZN6String6appendEPKcm(m, l0, int32(8929302), int32(2))
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L3
	} else {
		goto L108
	}
L108:
	;
	if v277 == int32(0) {
		goto L106
	} else {
		goto L109
	}
L109:
	;
	v372 = int32(3)
	goto L1
L110:
	;
	if v288 != 0 {
		v372 = v284
		goto L1
	} else {
		goto L111
	}
L111:
	;
	v291 = F__ZL13append_simpleP6StringPKcm(m, l0, v212, v223-v212)
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L3
	} else {
		goto L112
	}
L112:
	;
	if v291 != 0 {
		v372 = v284
		goto L1
	} else {
		goto L113
	}
L113:
	;
	v295 = F__ZN6String6appendEPKcm(m, l0, int32(8807750), int32(2))
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L3
	} else {
		goto L114
	}
L114:
	;
	if v295 != 0 {
		v372 = v284
		goto L1
	} else {
		goto L115
	}
L115:
	;
	v297 = F_json_read_value(m, l2)
	mBase = m.M
	v298 = m.ExcPending
	if v298 != 0 {
		goto L3
	} else {
		goto L116
	}
L116:
	;
	if v297 != 0 {
		goto L11
	} else {
		goto L117
	}
L117:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	if v299 == int32(7) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v274
	v308 = v206
	goto L84
L119:
	;
	goto L120
L120:
	;
	v305 = F__ZL16copy_value_patchP6StringP16st_json_engine_t(m, l0, l2)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L3
	} else {
		goto L121
	}
L121:
	;
	if v305 != 0 {
		v372 = int32(1)
		goto L1
	} else {
		goto L122
	}
L122:
	;
	v308 = int32(0)
	goto L84
L123:
	;
	if v310 == int32(0) {
		v206 = v308
		goto L76
	} else {
		goto L124
	}
L124:
	;
	goto L77
L125:
	;
	if v330 != 0 {
		v372 = int32(3)
		goto L1
	} else {
		goto L126
	}
L126:
	;
	goto L10
L127:
	;
	goto L13
L128:
	;
	if v335 != 0 {
		goto L11
	} else {
		goto L129
	}
L129:
	;
	goto L12
L130:
	;
	v341 = F__ZL16copy_value_patchP6StringP16st_json_engine_t(m, l0, l2)
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L3
	} else {
		goto L131
	}
L131:
	;
	if v341 == int32(0) {
		goto L10
	} else {
		goto L132
	}
L132:
	;
	goto L11
}
func F__ZL14fix_log_outputP7sys_varP3THD13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v68 int32
	_ = v68
	var v76 int64
	_ = v76
	var v83 int64
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v124 int64
	_ = v124
	var v131 int64
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v170 int32
	_ = v170
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	v5 = int32(27464404)
	v8 = F___pthread_rwlock_trywrlock(m, v5)
	mBase = m.M
	if v8 != int32(10) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395648, 0, 8)))
	if base.I32_wrap_i64(v76)&int32(1) == int32(0) {
		goto L27
	} else {
		goto L28
	}
L2:
	;
	goto L1
L3:
	;
	v13 = int32(-100)
	goto L4
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 0, 4)))
	if v15 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v28 = F___pthread_rwlock_trywrlock(m, v5)
	mBase = m.M
	if v28 != int32(10) {
		goto L2
	} else {
		goto L12
	}
L6:
	;
	goto L5
L7:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 4, 4)))
	if v18 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v19 = base.AtomicFence(m)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 0, 4)))
	if v20 == int32(0) {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 4, 4)))
	if v23 != 0 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v24 = base.AtomicFence(m)
	v26 = v13 + int32(2)
	if v26 != 0 {
		v13 = v26
		goto L4
	} else {
		goto L11
	}
L11:
	;
	goto L6
L12:
	;
	goto L13
L13:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 0, 4)))
	if v34 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L2
L15:
	;
	v68 = F___pthread_rwlock_trywrlock(m, v5)
	mBase = m.M
	if v68 == int32(10) {
		goto L13
	} else {
		goto L25
	}
L16:
	;
	goto L17
L17:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 4, 4)))
	v44 = base.AtomicRmwCmpxchg32(m, v5, int32(4), v40, v40+int32(1))
	if v40 != v44 {
		goto L17
	} else {
		goto L19
	}
L18:
	;
	v47 = v34 | int32(-2147483648)
	v49 = base.AtomicRmwCmpxchg32(m, v5, int32(0), v34, v47)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 8, 4)))
	v51 = F___timedwait(m, v5, v47)
	mBase = m.M
	goto L20
L19:
	;
	goto L18
L20:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 4, 4)))
	v59 = base.AtomicRmwCmpxchg32(m, v5, int32(4), v55, v55-int32(1))
	if v55 != v59 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	if v51 == int32(0) {
		goto L15
	} else {
		goto L23
	}
L22:
	;
	goto L21
L23:
	;
	if v51 != int32(27) {
		goto L2
	} else {
		goto L24
	}
L24:
	;
	goto L15
L25:
	;
	goto L14
L26:
	;
	v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395648, 0, 8)))
	if base.I32_wrap_i64(v124)&int32(1) == int32(0) {
		goto L35
	} else {
		goto L36
	}
L27:
	;
	v83 = v76 - int64(2)
	if base.Ui64(int64(4)) < base.Ui64(v83) {
		goto L26
	} else {
		goto L30
	}
L28:
	;
	v112 = int32(64)
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(27464404))), 0, 4))) = int32(0)
	goto L26
L30:
	;
	v86 = int32(68)
	v87 = int32(64)
	switch base.I32_wrap_i64(v83) - int32(1) {
	case 0, 2:
		goto L26
	case 1:
		v98 = v87
		v99 = v86
		goto L32
	case 3:
		goto L33
	default:
		v101 = v87
		v102 = int32(44)
		v103 = v86
		goto L31
	}
L31:
	;
	v104 = int32(27464404)
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v104)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v104)), 0, 4))) = v108
	v112 = v103
	goto L29
L32:
	;
	v101 = v98
	v102 = int32(40)
	v103 = v99
	goto L31
L33:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464448, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464468, 0, 4))) = v94
	v98 = int32(68)
	v99 = int32(72)
	goto L32
L34:
	;
	v170 = int32(27464404)
	goto L43
L35:
	;
	v131 = v124 - int64(2)
	if base.Ui64(int64(4)) < base.Ui64(v131) {
		goto L34
	} else {
		goto L38
	}
L36:
	;
	v160 = int32(80)
	goto L37
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(27464404))), 0, 4))) = int32(0)
	goto L34
L38:
	;
	v134 = int32(84)
	v135 = int32(80)
	switch base.I32_wrap_i64(v131) - int32(1) {
	case 0, 2:
		goto L34
	case 1:
		v146 = v135
		v147 = v134
		goto L40
	case 3:
		goto L41
	default:
		v149 = v135
		v150 = int32(44)
		v151 = v134
		goto L39
	}
L39:
	;
	v152 = int32(27464404)
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v152)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v152)), 0, 4))) = v156
	v160 = v151
	goto L37
L40:
	;
	v149 = v146
	v150 = int32(40)
	v151 = v147
	goto L39
L41:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464448, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464484, 0, 4))) = v142
	v146 = int32(84)
	v147 = int32(88)
	goto L40
L42:
	;
	return int32(0)
L43:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 4, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 0, 4)))
	v182 = int32(1)
	v186 = v181 & int32(2147483647)
	if v186 != v182 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	if v193 != 0 {
		goto L52
	} else {
		goto L53
	}
L45:
	;
	v189 = v181 - v182
	goto L47
L46:
	;
	v189 = int32(0)
	goto L47
L47:
	;
	if v186 != int32(2147483647) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v193 = v189
	goto L50
L49:
	;
	v193 = int32(0)
	goto L50
L50:
	;
	v195 = base.AtomicRmwCmpxchg32(m, v170, int32(0), v181, v193)
	if v195 != v181 {
		goto L43
	} else {
		goto L51
	}
L51:
	;
	goto L44
L52:
	;
	goto L42
L53:
	;
	v197 = int32(0)
	if base.B2i32(v180 == v197)&base.B2i32(v197 <= v181) != 0 {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	F___wasilibc_futex_wake_wasix(m, v170, v186)
	mBase = m.M
	goto L52
}
func F__ZL14join_read_prevP11READ_RECORD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 36, 4)))
	v7 = F__ZN7handler13ha_index_prevEPh(m, v5, v6)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 != 0 {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v12 = F__Z12report_errorP5TABLEi(m, v11, v7)
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return int32(0)
			} else {
				v14 = v12
				return v14
			}
		} else {
			v14 = int32(0)
			return v14
		}
	}
}
func F__ZL14my_b_encr_readP11st_io_cachePhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int64
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int64
	_ = v27
	var v28 int64
	_ = v28
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int64
	_ = v41
	var v42 int64
	_ = v42
	var v43 int64
	_ = v43
	var v45 int32
	_ = v45
	var v47 int64
	_ = v47
	var v50 int32
	_ = v50
	var v56 int64
	_ = v56
	var v57 int64
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v83 int32
	_ = v83
	var v89 int64
	_ = v89
	var v93 int64
	_ = v93
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v108 int64
	_ = v108
	var v109 int64
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int64
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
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
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v160 int64
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int64
	_ = v165
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int64
	_ = v176
	var v189 int64
	_ = v189
	var v190, v190__h uint64
	_, _ = v190, v190__h
	var v193 int32
	_ = v193
	var v194 int64
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v208 int64
	_ = v208
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v239 int64
	_ = v239
	var v240 int32
	_ = v240
	var v242 int64
	_ = v242
	var v249 int64
	_ = v249
	var v278 int32
	_ = v278
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v312 int32
	_ = v312
	v18 = m.G0
	v20 = v18 - int32(32)
	m.G0 = v20
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v27 = v22 + base.I64_extend_i32_s(v23-v24)
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	if v27 == v28 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v20 + int32(32)
	return v312
L2:
	;
	v30 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v23
	v312 = base.B2i32(l2 != v30)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v36 = v24 + v35
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v37 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v102 = int32(-1)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v105 = v36 + int32(48)
	v108 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))))
	v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	if base.Ui64(v109-v89) < base.Ui64(v108) {
		goto L21
	} else {
		goto L22
	}
L6:
	;
	v89 = v27
	v93 = int64(0)
	goto L5
L7:
	;
	goto L8
L8:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v41 = base.I64_extend_i32_u(v35)
	v42 = base.I64_div_u_s(v27, v41)
	v43 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 24, 4))))
	v45 = int32(0)
	v47 = F_my_seek(m, v40, v42*v43, v45, v45)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	if v47 == int64(-1) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = int32(-1)
	v312 = int32(1)
	goto L1
L12:
	;
	goto L13
L13:
	;
	v56 = v41 * v42
	v57 = v27 - v56
	v58 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v58
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v60 == v58 {
		v89 = v56
		v93 = v57
		goto L5
	} else {
		goto L14
	}
L14:
	;
	if l0 == v60 {
		v89 = v56
		v93 = v57
		goto L5
	} else {
		goto L15
	}
L15:
	;
	v67 = v60
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 132, 4))) = int32(1)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 128, 4)))
	if v83 != l0 {
		v67 = v83
		goto L16
	} else {
		goto L18
	}
L17:
	;
	v89 = v56
	v93 = v57
	goto L5
L18:
	;
	goto L17
L19:
	;
	v300 = m.G1
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+int32(368))), 0, 4)))
	goto L68
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v278
	v312 = int32(1)
	goto L1
L21:
	;
	v112 = int32(28)
	goto L23
L22:
	;
	v112 = int32(24)
	goto L23
L23:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+v112)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v118 = F_my_read(m, v103, v105, v114, v115|int32(4))
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L9
	} else {
		goto L24
	}
L24:
	;
	if v118 != 0 {
		v278 = v102
		goto L20
	} else {
		goto L25
	}
L25:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8))) = v89
	v122 = v114 - int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v122
	v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 8))) = v124
	v127 = v36 + int32(56)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v132 = v36 + int32(32)
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749896, 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749900, 0, 4)))
	v138 = F__ZL16encryption_cryptPKhjPhPjS0_jS0_jijj_2(m, v127, v122, v128, v20+int32(28), v132, v20, int32(0), v135, v137)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L9
	} else {
		goto L26
	}
L26:
	;
	if v138 != 0 {
		goto L19
	} else {
		goto L27
	}
L27:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
	v141 = base.I32_wrap_i64(v93)
	v142 = v140 - v141
	if base.Ui32(l2) < base.Ui32(v142) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v144 = l2
	goto L30
L29:
	;
	v144 = v142
	goto L30
L30:
	;
	if v144 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	if v144 != 0 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	v150 = l1
	v151 = l2
	goto L33
L33:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v89
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v153 + v140
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v141 + v153 + v144
	v160 = v89 + base.I64_extend_i32_u(v140)
	v162 = v36 + int32(24)
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4)))
	if base.Ui32(v114) < base.Ui32(v163) {
		goto L38
	} else {
		goto L39
	}
L34:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	base.MemoryCopy(m, l1, v145+v141, v144)
	goto L36
L35:
	;
	goto L36
L36:
	;
	v150 = l1 + v144
	v151 = l2 - v144
	goto L33
L37:
	;
	v278 = base.I32_wrap_i64(v249 - v27)
	goto L20
L38:
	;
	v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	if base.Ui64(v160) < base.Ui64(v165) {
		v249 = v160
		goto L37
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	if v151 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	goto L40
L42:
	;
	v312 = int32(0)
	goto L1
L43:
	;
	goto L44
L44:
	;
	v173 = v150
	v174 = v151
	v176 = v160
	goto L45
L45:
	;
	v189 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))))
	v190, v190__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v20, int32(0), v190, v190__h)
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	if base.Ui64(v194-v176) < base.Ui64(v189) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v312 = int32(0)
	goto L1
L47:
	;
	v197 = v36 + int32(28)
	goto L49
L48:
	;
	v197 = v162
	goto L49
L49:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v202 = F_my_read(m, v193, v105, v198, v199|int32(4))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L9
	} else {
		goto L50
	}
L50:
	;
	if v202 != 0 {
		v278 = v102
		goto L20
	} else {
		goto L51
	}
L51:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8))) = v176
	v206 = v198 - int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v206
	v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 8))) = v208
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749896, 0, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749900, 0, 4)))
	v218 = F__ZL16encryption_cryptPKhjPhPjS0_jS0_jijj_2(m, v127, v206, v210, v20+int32(28), v132, v20, int32(0), v215, v217)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L9
	} else {
		goto L52
	}
L52:
	;
	if v218 != 0 {
		goto L19
	} else {
		goto L53
	}
L53:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
	if base.Ui32(v174) < base.Ui32(v220) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v222 = v174
	goto L56
L55:
	;
	v222 = v220
	goto L56
L56:
	;
	if v220 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	if v222 != 0 {
		goto L60
	} else {
		goto L61
	}
L58:
	;
	v229 = v173
	v230 = v174
	v231 = int32(0)
	goto L59
L59:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v176
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v233 + v231
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v222 + v233
	v239 = v176 + base.I64_extend_i32_u(v231)
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4)))
	if base.Ui32(v198) < base.Ui32(v240) {
		goto L63
	} else {
		goto L64
	}
L60:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	base.MemoryCopy(m, v173, v223, v222)
	goto L62
L61:
	;
	goto L62
L62:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
	v229 = v173 + v222
	v230 = v174 - v222
	v231 = v227
	goto L59
L63:
	;
	v242 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	if base.Ui64(v239) < base.Ui64(v242) {
		v249 = v239
		goto L37
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	if v230 != 0 {
		v173 = v229
		v174 = v230
		v176 = v239
		goto L45
	} else {
		goto L67
	}
L66:
	;
	goto L65
L67:
	;
	goto L46
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4))) = int32(1)
	v306 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v306
	v312 = v306
	goto L1
}
func F__ZL14send_prep_stmtP18Prepared_statementj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int64
	_ = v66
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	v2 = l1
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))))
	if v10 == int32(1) {
		v13 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 1))) = uint8(v13)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 9, 2))) = uint16(v2)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 13, 1))) = uint8(v13)
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 5, 4))) = v18
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 11, 2))) = uint16(v20)
		v22 = int32(65535)
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16248, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 688, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 60, 4)))
		if base.Ui32(v22) <= base.Ui32(v25) {
			v28 = v22
		} else {
			v28 = v25
		}
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 14, 2))) = uint16(v28)
		v35 = F_my_net_write(m, v9+int32(576), v7+int32(4), int32(12))
		mBase = m.M
		v38 = m.ExcPending
		if v38 != 0 {
			return int32(0)
		} else {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
			if v39 == int32(0) {
				v50 = v35
				if v50 == int32(0) {
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16248, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 556, 4))) = int32(6)
				} else {
				}
				v106 = base.B2i32(v50 != int32(0))
				m.G0 = v7 + int32(16)
				return v106
			} else {
				if v35 != 0 {
					v50 = v35
					if v50 == int32(0) {
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16248, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 556, 4))) = int32(6)
					} else {
					}
					v106 = base.B2i32(v50 != int32(0))
					m.G0 = v7 + int32(16)
					return v106
				} else {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					v48 = F__ZN8Protocol24send_result_set_metadataEP4ListI4ItemEj(m, v9+int32(1216), v44+int32(2760), int32(6))
					mBase = m.M
					v49 = m.ExcPending
					if v49 != 0 {
						return int32(0)
					} else {
						v50 = v48
						if v50 == int32(0) {
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16248, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 556, 4))) = int32(6)
						} else {
						}
						v106 = base.B2i32(v50 != int32(0))
						m.G0 = v7 + int32(16)
						return v106
					}
				}
			}
		}
	} else {
		v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 532, 4))) = v58
		v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 536, 4))) = v60
		v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16248, 4)))
		v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 556, 4)))
		if v63 == int32(5) {
			v66 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 544, 8))) = v66
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 8))) = v66
			v70 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 17, 2))) = uint16(v70)
			v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 564, 1))))
			if v72 == v70 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 552, 4))) = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 536, 8))) = int64(0)
			} else {
			}
			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 688, 4)))
			v80 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 80, 4))) = v80
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 16, 1))) = uint8(v80)
			v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 560, 4)))
			v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 564, 1))))
			if v86 != 0 {
				v87 = v84
			} else {
				v87 = v80
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 556, 4))) = v87
		} else {
		}
		v89 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 10464, 1))) = uint8(v89)
		v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 10404, 4)))
		if v92 == int32(2) {
			F__ZN3THD12reset_killedEv(m, v9)
			mBase = m.M
			v96 = m.ExcPending
			if v96 != 0 {
				return int32(0)
			} else {
				v97 = m.G1
				v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+int32(368))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = int32(0)
				v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16248, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 556, 4))) = int32(6)
				v106 = v89
				m.G0 = v7 + int32(16)
				return v106
			}
		} else {
			v97 = m.G1
			v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+int32(368))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = int32(0)
			v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16248, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 556, 4))) = int32(6)
			v106 = v89
			m.G0 = v7 + int32(16)
			return v106
		}
	}
}
func F__ZL14sort_positionsPKvS0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v61 float64
	_ = v61
	var v62 int32
	_ = v62
	var v63 float64
	_ = v63
	var v73 int32
	_ = v73
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(144))), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 4)))
	if v19 == int32(0) {
		v22 = int32(1)
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 604, 4)))
		if v23 == int32(0) {
			v35 = v22
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 84, 4)))
			if v26 == int32(0) {
				v35 = v22
			} else {
				v29 = v26
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 136, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 588, 4)))
				v35 = v33
			}
		}
	} else {
		v29 = v19
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 136, 4)))
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4)))
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 588, 4)))
		v35 = v33
	}
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 144, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 4)))
	if v38 == int32(0) {
		v41 = int32(1)
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 604, 4)))
		if v42 == int32(0) {
			v53 = v41
		} else {
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 84, 4)))
			if v45 == int32(0) {
				v53 = v41
			} else {
				v49 = v45
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 136, 4)))
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 12, 4)))
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 588, 4)))
				v53 = v52
			}
		}
	} else {
		v49 = v38
		v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 136, 4)))
		v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 12, 4)))
		v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 588, 4)))
		v53 = v52
	}
	if v53 != v35 {
		return base.B2i32(base.Ui32(v53) < base.Ui32(v35)) - base.B2i32(base.Ui32(v35) < base.Ui32(v53))
	} else {
		v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v61 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 8)))
		v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v63 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 16, 8)))
		if base.F64_gt(v61, v63) != 0 {
			return int32(1)
		} else {
			if base.F64_lt(v61, v63) != 0 {
				return int32(-1)
			} else {
				if base.Ui32(v14) < base.Ui32(v12) {
					v73 = int32(-1)
				} else {
					v73 = base.B2i32(v12 != v14)
				}
				return v73
			}
		}
	}
}
func F__ZL14yysyntax_errorPmPPcPsi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int64
	_ = v98
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v220 int32
	_ = v220
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v240 int32
	_ = v240
	var v256 int32
	_ = v256
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v339 int32
	_ = v339
	var v346 int32
	_ = v346
	var v351 int32
	_ = v351
	var v357 int32
	_ = v357
	var v379 int32
	_ = v379
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v402 int32
	_ = v402
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v431 int32
	_ = v431
	var v439 int32
	_ = v439
	var v457 int32
	_ = v457
	v16 = m.G0
	v18 = v16 - int32(32)
	m.G0 = v18
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3<<(uint(int32(2))%32)+int32(16876816))), 0, 4)))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	if v25 != int32(34) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v89 = int32(8520520)
	if l3 == int32(-2) {
		goto L13
	} else {
		goto L14
	}
L2:
	;
	v73 = F_strlen(m, v24)
	mBase = m.M
	v79 = v73
	goto L1
L3:
	;
	v32 = v24
	v33 = int32(0)
	goto L4
L4:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1, 1))))
	if v43 != int32(92) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v32 = v55
	v33 = v33 + int32(1)
	goto L4
L7:
	;
	switch v43 - int32(34) {
	case 0:
		v79 = v33
		goto L1
	default:
		v55 = v32 + int32(1)
		goto L6
	case 5, 10:
		goto L2
	}
L8:
	;
	goto L9
L9:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2, 1))))
	if v50 != int32(92) {
		goto L2
	} else {
		goto L10
	}
L10:
	;
	v55 = v32 + int32(2)
	goto L6
L11:
	;
	m.G0 = v18 + int32(32)
	return v457
L12:
	;
	v282 = F_strlen(m, v274)
	mBase = m.M
	v283 = v282 + v275
	if base.Ui32(v283) < base.Ui32(v282) {
		v457 = int32(2)
		goto L11
	} else {
		goto L51
	}
L13:
	;
	v272 = int32(0)
	v274 = v89
	v275 = v79
	goto L12
L14:
	;
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v24
	v94 = int32(1)
	v96 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	v98 = int64(1) << (uint(base.I64_extend_i32_u(v96)) % 64)
	if v98&int64(7871717369) != int64(0) {
		v256 = v94
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v272 = v256
	v274 = int32(8511799)
	v275 = v79
	goto L12
L17:
	;
	v103 = int32(0)
	v107 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+int32(16876240))), 0, 1))))
	if v98&int64(524288) == int64(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v113 = v103
	goto L20
L19:
	;
	v113 = v103 - v107
	goto L20
L20:
	;
	v114 = int32(16)
	v116 = int32(53) - v107
	if v114 <= v116 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v119 = v114
	goto L23
L22:
	;
	v119 = v116
	goto L23
L23:
	;
	if v119 <= v113 {
		v256 = v94
		goto L16
	} else {
		goto L24
	}
L24:
	;
	v129 = v94
	v130 = v113
	v132 = v79
	goto L26
L25:
	;
	v457 = int32(2)
	goto L11
L26:
	;
	if v130 == int32(1) {
		v230 = v129
		v233 = v132
		goto L28
	} else {
		goto L29
	}
L27:
	;
	switch v230 - int32(1) {
	case 0:
		goto L50
	case 1:
		goto L49
	case 2:
		goto L48
	case 3:
		goto L47
	case 4:
		goto L46
	default:
		v272 = v230
		v274 = v89
		v275 = v233
		goto L12
	}
L28:
	;
	v240 = v130 + int32(1)
	if v240 != v119 {
		v129 = v230
		v130 = v240
		v132 = v233
		goto L26
	} else {
		goto L45
	}
L29:
	;
	v141 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130+(v107+int32(16876560)))), 0, 1))))
	if v130 != v141 {
		v230 = v129
		v233 = v132
		goto L28
	} else {
		goto L30
	}
L30:
	;
	if v129 == int32(5) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v256 = int32(1)
	goto L16
L32:
	;
	goto L33
L33:
	;
	v146 = int32(2)
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130<<(uint(v146)%32)+int32(16876816))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v129<<(uint(v146)%32))), 0, 4))) = v153
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))))
	if v155 != int32(34) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v220 = v208 + v132
	if base.Ui32(v220) < base.Ui32(v208) {
		goto L25
	} else {
		goto L44
	}
L35:
	;
	v204 = F_strlen(m, v153)
	mBase = m.M
	v208 = v204
	goto L34
L36:
	;
	v162 = int32(0)
	v163 = v153
	goto L37
L37:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 1, 1))))
	if v174 != int32(92) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v162 = v162 + int32(1)
	v163 = v186
	goto L37
L40:
	;
	switch v174 - int32(34) {
	case 0:
		v208 = v162
		goto L34
	default:
		v186 = v163 + int32(1)
		goto L39
	case 5, 10:
		goto L35
	}
L41:
	;
	goto L42
L42:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 2, 1))))
	if v181 != int32(92) {
		goto L35
	} else {
		goto L43
	}
L43:
	;
	v186 = v163 + int32(2)
	goto L39
L44:
	;
	v230 = v129 + int32(1)
	v233 = v220
	goto L28
L45:
	;
	goto L27
L46:
	;
	v272 = v230
	v274 = int32(8508459)
	v275 = v233
	goto L12
L47:
	;
	v272 = v230
	v274 = int32(8508519)
	v275 = v233
	goto L12
L48:
	;
	v272 = v230
	v274 = int32(8508573)
	v275 = v233
	goto L12
L49:
	;
	v272 = v230
	v274 = int32(8510078)
	v275 = v233
	goto L12
L50:
	;
	v272 = v230
	v274 = int32(8511799)
	v275 = v233
	goto L12
L51:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if base.Ui32(v283) <= base.Ui32(v285) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v289 = l1
	v291 = int32(0)
	v296 = v274
	goto L55
L53:
	;
	goto L54
L54:
	;
	if v283 < int32(0) {
		goto L79
	} else {
		goto L80
	}
L55:
	;
	v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))) = uint8(v303)
	if v303 != int32(37) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v289 = v289 + v420
	v291 = v419
	v296 = v431 + v296
	goto L55
L58:
	;
	v307 = int32(1)
	if v303 != 0 {
		v419 = v291
		v420 = v307
		v431 = v307
		goto L57
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 1, 1))))
	if v310 != int32(115) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v457 = int32(0)
	goto L11
L62:
	;
	v414 = int32(1)
	v419 = v291
	v420 = v414
	v431 = v414
	goto L57
L63:
	;
	if v272 <= v291 {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v291<<(uint(int32(2))%32))), 0, 4)))
	v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 1))))
	if v320 != int32(34) {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v419 = v291 + int32(1)
	v420 = v402
	v431 = int32(2)
	goto L57
L66:
	;
	v379 = int32(0)
	goto L76
L67:
	;
	v328 = int32(0)
	v329 = v319
	goto L68
L68:
	;
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 1, 1))))
	if v339 != int32(92) {
		goto L72
	} else {
		goto L73
	}
L69:
	;
	v357 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289+v328)), 0, 1))) = uint8(v357)
	v402 = v328
	goto L65
L70:
	;
	goto L69
L71:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289+v328)), 0, 1))) = uint8(v339)
	v328 = v328 + int32(1)
	v329 = v351
	goto L68
L72:
	;
	switch v339 - int32(34) {
	case 0:
		goto L70
	default:
		v351 = v329 + int32(1)
		goto L71
	case 5, 10:
		goto L66
	}
L73:
	;
	goto L74
L74:
	;
	v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 2, 1))))
	if v346 != int32(92) {
		goto L66
	} else {
		goto L75
	}
L75:
	;
	v351 = v329 + int32(2)
	goto L71
L76:
	;
	v392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v319)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289+v379)), 0, 1))) = uint8(v392)
	v395 = v379 + int32(1)
	if v392 != 0 {
		v379 = v395
		goto L76
	} else {
		goto L78
	}
L77:
	;
	v402 = v395 - int32(1)
	goto L65
L78:
	;
	goto L77
L79:
	;
	v439 = int32(-1)
	goto L81
L80:
	;
	v439 = v283 << (uint(int32(1)) % 32)
	goto L81
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v439
	v457 = int32(1)
	goto L11
}

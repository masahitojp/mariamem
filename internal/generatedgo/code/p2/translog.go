package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_translog_first_file(m *base.Module, l0 int64, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v246 int32
	_ = v246
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v267 int32
	_ = v267
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v368 int32
	_ = v368
	var v375 int32
	_ = v375
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v396 int32
	_ = v396
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v412 int32
	_ = v412
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	v8 = m.G0
	v10 = v8 - int32(704)
	m.G0 = v10
	if l1 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v15 = F___pthread_mutex_lock(m, int32(27395484))
	mBase = m.M
	goto L3
L2:
	;
	goto L3
L3:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395480, 0, 4)))
	if v18 == int32(0) {
		v151 = int32(1)
		goto L5
	} else {
		goto L6
	}
L4:
	;
	m.G0 = v10 + int32(704)
	return v425
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(8822617)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = int32(0)
	v159 = int32(16)
	v163 = m.G0
	v165 = v163 - v159
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 12, 4))) = v10 + v159
	goto L38
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = int32(8822617)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = int32(0)
	v32 = m.G0
	v34 = v32 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4))) = v10 + int32(32)
	goto L8
L7:
	;
	v60 = v10 + int32(560)
	v64 = m.G0
	v66 = v64 - int32(80)
	if v18&int32(10) < int32(0) {
		goto L18
	} else {
		goto L19
	}
L8:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4)))
	v37 = v10 + int32(48)
	v38 = int32(19004116)
	v39 = v36
	goto L11
L10:
	;
	v57 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))) = uint8(v57)
	goto L7
L11:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))) = uint8(v42)
	if v42 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L10
L13:
	;
	v44 = int32(1)
	v37 = v37 + v44
	v38 = v38 + v44
	goto L11
L14:
	;
	goto L15
L15:
	;
	v49 = v39 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4))) = v49
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	if v51 != 0 {
		v38 = v51
		v39 = v49
		goto L11
	} else {
		goto L16
	}
L16:
	;
	goto L12
L17:
	;
	v133 = F___stpcpy(m, v37+(v10-v122)+int32(561), v10+int32(560))
	mBase = m.M
	goto L30
L18:
	;
	v70 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))) = uint8(v70)
	v76 = int32(0) - v18
	v77 = v10 + int32(561)
	goto L20
L19:
	;
	v76 = v18
	v77 = v60
	goto L20
L20:
	;
	v78 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 64, 1))) = uint8(v78)
	v80 = int32(10)
	v81 = base.I32_div_u_s(v76, v80)
	v86 = v81*int32(246) + v76 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 63, 1))) = uint8(v86)
	v89 = v66 + int32(63)
	if base.Ui32(v80) <= base.Ui32(v76) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v94 = v81
	v95 = v89
	goto L24
L22:
	;
	v112 = v89
	goto L23
L23:
	;
	v118 = v77 - int32(1)
	v119 = v112
	goto L27
L24:
	;
	v98 = v95 - int32(1)
	v100 = base.I32_div_u_s(v94, int32(10))
	v105 = v100*int32(246) + v94 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))) = uint8(v105)
	if base.Ui32(int32(9)) < base.Ui32(v94) {
		v94 = v100
		v95 = v98
		goto L24
	} else {
		goto L26
	}
L25:
	;
	v112 = v98
	goto L23
L26:
	;
	goto L25
L27:
	;
	v121 = int32(1)
	v122 = v118 + v121
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))) = uint8(v123)
	if v123 != 0 {
		v118 = v122
		v119 = v119 + v121
		goto L27
	} else {
		goto L29
	}
L28:
	;
	goto L17
L29:
	;
	goto L28
L30:
	;
	v139 = F_my_stat(m, v10+int32(48), v10+int32(560), int32(0))
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	return int32(0)
L32:
	;
	if v139 == int32(0) {
		v151 = v18
		goto L5
	} else {
		goto L33
	}
L33:
	;
	if l1 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v148 = F___pthread_mutex_unlock(m, int32(27395484))
	mBase = m.M
	goto L36
L35:
	;
	goto L36
L36:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395480, 0, 4)))
	v425 = v150
	goto L4
L37:
	;
	v192 = base.I32_wrap_i64(int64(base.Ui64(l0) >> (uint(int64(32)) % 64)))
	v194 = v10 + int32(560)
	v198 = m.G0
	v200 = v198 - int32(80)
	if v192&int32(10) < int32(0) {
		goto L48
	} else {
		goto L49
	}
L38:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 12, 4)))
	v168 = v10 + int32(48)
	v169 = int32(19004116)
	v170 = v167
	goto L41
L40:
	;
	v188 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))) = uint8(v188)
	goto L37
L41:
	;
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))) = uint8(v173)
	if v173 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L40
L43:
	;
	v175 = int32(1)
	v168 = v168 + v175
	v169 = v169 + v175
	goto L41
L44:
	;
	goto L45
L45:
	;
	v180 = v170 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 12, 4))) = v180
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	if v182 != 0 {
		v169 = v182
		v170 = v180
		goto L41
	} else {
		goto L46
	}
L46:
	;
	goto L42
L47:
	;
	v267 = F___stpcpy(m, v168+(v10-v256)+int32(561), v10+int32(560))
	mBase = m.M
	goto L60
L48:
	;
	v204 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 1))) = uint8(v204)
	v210 = int32(0) - v192
	v211 = v10 + int32(561)
	goto L50
L49:
	;
	v210 = v192
	v211 = v194
	goto L50
L50:
	;
	v212 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 64, 1))) = uint8(v212)
	v214 = int32(10)
	v215 = base.I32_div_u_s(v210, v214)
	v220 = v215*int32(246) + v210 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 63, 1))) = uint8(v220)
	v223 = v200 + int32(63)
	if base.Ui32(v214) <= base.Ui32(v210) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v228 = v215
	v229 = v223
	goto L54
L52:
	;
	v246 = v223
	goto L53
L53:
	;
	v252 = v211 - int32(1)
	v253 = v246
	goto L57
L54:
	;
	v232 = v229 - int32(1)
	v234 = base.I32_div_u_s(v228, int32(10))
	v239 = v234*int32(246) + v228 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 1))) = uint8(v239)
	if base.Ui32(int32(9)) < base.Ui32(v228) {
		v228 = v234
		v229 = v232
		goto L54
	} else {
		goto L56
	}
L55:
	;
	v246 = v232
	goto L53
L56:
	;
	goto L55
L57:
	;
	v255 = int32(1)
	v256 = v252 + v255
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))) = uint8(v257)
	if v257 != 0 {
		v252 = v256
		v253 = v253 + v255
		goto L57
	} else {
		goto L59
	}
L58:
	;
	goto L47
L59:
	;
	goto L58
L60:
	;
	v273 = F_my_stat(m, v10+int32(48), v10+int32(560), int32(0))
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L31
	} else {
		goto L61
	}
L61:
	;
	if v273 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	if base.Ui32(v151) < base.Ui32(v192) {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	goto L64
L64:
	;
	if l1 != 0 {
		v425 = v192
		goto L4
	} else {
		goto L103
	}
L65:
	;
	v279 = v192
	v280 = v151
	goto L68
L66:
	;
	v412 = v192
	goto L67
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395480, 0, 4))) = v412
	if l1 != 0 {
		v425 = v412
		goto L4
	} else {
		goto L102
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8822617)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = int32(0)
	v292 = m.G0
	v294 = v292 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 12, 4))) = v10
	goto L71
L69:
	;
	v412 = v407
	goto L67
L70:
	;
	v321 = int32(base.Ui32(v279+v280) >> (uint(int32(1)) % 32))
	v323 = v10 + int32(560)
	v327 = m.G0
	v329 = v327 - int32(80)
	if v321&int32(10) < int32(0) {
		goto L81
	} else {
		goto L82
	}
L71:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 12, 4)))
	v297 = v10 + int32(48)
	v298 = int32(19004116)
	v299 = v296
	goto L74
L73:
	;
	v317 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 1))) = uint8(v317)
	goto L70
L74:
	;
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 1))) = uint8(v302)
	if v302 != 0 {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	goto L73
L76:
	;
	v304 = int32(1)
	v297 = v297 + v304
	v298 = v298 + v304
	goto L74
L77:
	;
	goto L78
L78:
	;
	v309 = v299 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 12, 4))) = v309
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 4)))
	if v311 != 0 {
		v298 = v311
		v299 = v309
		goto L74
	} else {
		goto L79
	}
L79:
	;
	goto L75
L80:
	;
	v396 = F___stpcpy(m, v297+(v10-v385)+int32(561), v10+int32(560))
	mBase = m.M
	goto L93
L81:
	;
	v333 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 1))) = uint8(v333)
	v339 = int32(0) - v321
	v340 = v10 + int32(561)
	goto L83
L82:
	;
	v339 = v321
	v340 = v323
	goto L83
L83:
	;
	v341 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 64, 1))) = uint8(v341)
	v343 = int32(10)
	v344 = base.I32_div_u_s(v339, v343)
	v349 = v344*int32(246) + v339 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 63, 1))) = uint8(v349)
	v352 = v329 + int32(63)
	if base.Ui32(v343) <= base.Ui32(v339) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v357 = v344
	v358 = v352
	goto L87
L85:
	;
	v375 = v352
	goto L86
L86:
	;
	v381 = v340 - int32(1)
	v382 = v375
	goto L90
L87:
	;
	v361 = v358 - int32(1)
	v363 = base.I32_div_u_s(v357, int32(10))
	v368 = v363*int32(246) + v357 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 1))) = uint8(v368)
	if base.Ui32(int32(9)) < base.Ui32(v357) {
		v357 = v363
		v358 = v361
		goto L87
	} else {
		goto L89
	}
L88:
	;
	v375 = v361
	goto L86
L89:
	;
	goto L88
L90:
	;
	v384 = int32(1)
	v385 = v381 + v384
	v386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 1))) = uint8(v386)
	if v386 != 0 {
		v381 = v385
		v382 = v382 + v384
		goto L90
	} else {
		goto L92
	}
L91:
	;
	goto L80
L92:
	;
	goto L91
L93:
	;
	v404 = F_my_stat(m, v10+int32(48), v10+int32(560), int32(0))
	mBase = m.M
	v405 = m.ExcPending
	if v405 != 0 {
		goto L31
	} else {
		goto L94
	}
L94:
	;
	if v404 != 0 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v406 = v280
	goto L97
L96:
	;
	v406 = v321 + int32(1)
	goto L97
L97:
	;
	if v404 != 0 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v407 = v321
	goto L100
L99:
	;
	v407 = v279
	goto L100
L100:
	;
	if base.Ui32(v406) < base.Ui32(v407) {
		v279 = v407
		v280 = v406
		goto L68
	} else {
		goto L101
	}
L101:
	;
	goto L69
L102:
	;
	v419 = F___pthread_mutex_unlock(m, int32(27395484))
	mBase = m.M
	v425 = v412
	goto L4
L103:
	;
	v421 = F___pthread_mutex_unlock(m, int32(27395484))
	mBase = m.M
	v425 = v192
	goto L4
}
func F_translog_next_LSN(m *base.Module, l0 int64, l1 int64) int64 {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v50 int64
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int64
	_ = v57
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v78 int64
	_ = v78
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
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
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v135 int64
	_ = v135
	var v142 int64
	_ = v142
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v152 int64
	_ = v152
	var v160 int64
	_ = v160
	v5 = int64(0)
	v8 = m.G0
	v10 = v8 - int32(8240)
	m.G0 = v10
	if l1 == v5 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v14 = int32(27395174)
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v19 = v15*int32(1048800) + int32(20053408)
	v20 = F___pthread_mutex_lock(m, v19)
	mBase = m.M
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	if v22 != v15 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v57 = l1
	goto L3
L3:
	;
	if l0 == v57 {
		v160 = v5
		goto L10
	} else {
		goto L11
	}
L4:
	;
	v27 = v19
	goto L7
L5:
	;
	goto L6
L6:
	;
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395136, 0, 8)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	v55 = F___pthread_mutex_unlock(m, v52+int32(1048704))
	mBase = m.M
	v57 = v50
	goto L3
L7:
	;
	v31 = F___pthread_mutex_unlock(m, v27)
	mBase = m.M
	v32 = int32(27395174)
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v37 = v33*int32(1048800) + int32(20053408)
	v38 = F___pthread_mutex_lock(m, v37)
	mBase = m.M
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	if v33 != v40 {
		v27 = v37
		goto L7
	} else {
		goto L9
	}
L8:
	;
	goto L6
L9:
	;
	goto L8
L10:
	;
	m.G0 = v10 + int32(8240)
	return v160
L11:
	;
	v68 = F_translog_scanner_init(m, l0, int32(0), v10+int32(8), int32(1))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return int64(0)
L13:
	;
	if l0&int64(8191) == int64(0) {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8228, 4)))
	if v145 == int32(0) {
		v160 = v142
		goto L10
	} else {
		goto L41
	}
L15:
	;
	v105 = v100
	goto L27
L16:
	;
	v94 = F_translog_get_next_chunk(m, v10+int32(8))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L12
	} else {
		goto L22
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8232, 4))) = int32(8192)
	v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8200, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8200, 8))) = v78 + int64(-8192)
	goto L16
L18:
	;
	goto L19
L19:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8232, 4)))
	if base.Ui32(int32(8191)) < base.Ui32(v82) {
		goto L16
	} else {
		goto L20
	}
L20:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8224, 4)))
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v82)), 0, 1))))
	if v87 != int32(255) {
		v100 = v85
		goto L15
	} else {
		goto L21
	}
L21:
	;
	goto L16
L22:
	;
	if v94 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v142 = int64(1)
	goto L14
L24:
	;
	goto L25
L25:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8224, 4)))
	if v97 != int32(27395596) {
		v100 = v97
		goto L15
	} else {
		goto L26
	}
L26:
	;
	v142 = v5
	goto L14
L27:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8232, 4)))
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v109)), 0, 1))))
	v113 = v111 & int32(192)
	if v113 == int32(64) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v111 == int32(255) {
		goto L38
	} else {
		goto L39
	}
L29:
	;
	goto L28
L30:
	;
	v118 = int32(63)
	if base.B2i32(v113 == int32(0))&base.B2i32(v111&v118 != v118) != 0 {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	if v111 == int32(255) {
		v142 = v5
		goto L14
	} else {
		goto L32
	}
L32:
	;
	v127 = F_translog_get_next_chunk(m, v10+int32(8))
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L12
	} else {
		goto L33
	}
L33:
	;
	if v127 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v142 = int64(1)
	goto L14
L35:
	;
	goto L36
L36:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8224, 4)))
	if v130 != int32(27395596) {
		v105 = v130
		goto L27
	} else {
		goto L37
	}
L37:
	;
	v142 = v5
	goto L14
L38:
	;
	v142 = v5
	goto L14
L39:
	;
	goto L40
L40:
	;
	v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8200, 8)))
	v142 = v135 + base.I64_extend_i32_u(v109)
	goto L14
L41:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004080, 0, 4)))
	v152 = int64(0)
	F_pagecache_unlock_by_link(m, v149, v145, int32(5), int32(3), v152, v152, int32(0))
	mBase = m.M
	v160 = v142
	goto L10
}
func F_translog_read_next_record_header(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v48 int32
	_ = v48
	var v50 int64
	_ = v50
	var v52 int64
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1044, 4))) = int32(0)
	goto L3
L1:
	;
	v48 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1044, 4))) = v48
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v50
	v52 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8224, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v50 + v52
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8216, 4)))
	v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8224, 2))))
	v58 = F_translog_read_record_header_from_buffer(m, v55, v56, l1, v48)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L5
	} else {
		goto L18
	}
L2:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(0)
	return int32(-2)
L3:
	;
	v13 = F_translog_get_next_chunk(m, l0)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v28 != int32(255) {
		goto L1
	} else {
		goto L17
	}
L5:
	;
	return int32(0)
L6:
	;
	if v13 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(-1)
L8:
	;
	goto L9
L9:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8216, 4)))
	if v19 == int32(27395596) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(0)
	return int32(-2)
L11:
	;
	goto L12
L12:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8224, 4)))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v26)), 0, 1))))
	v30 = v28 & int32(192)
	if v30 == int32(64) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	goto L4
L14:
	;
	v35 = int32(63)
	if base.B2i32(v30 == int32(0))&base.B2i32(v28&v35 != v35) != 0 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	if v28 != int32(255) {
		goto L3
	} else {
		goto L16
	}
L16:
	;
	goto L2
L17:
	;
	goto L2
L18:
	;
	return v58
}
func F_translog_unlock(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	v5 = F___pthread_mutex_unlock(m, v2+int32(1048704))
	mBase = m.M
	return
}

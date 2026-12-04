package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN8Datafile19validate_first_pageEPKh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v165 int64
	_ = v165
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v376 int64
	_ = v376
	var v380 int32
	_ = v380
	var v384 int32
	_ = v384
	var v389 int32
	_ = v389
	var v398 int32
	_ = v398
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v420 int64
	_ = v420
	var v422 int32
	_ = v422
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v437 int64
	_ = v437
	var v443 int32
	_ = v443
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v466 int32
	_ = v466
	v10 = m.G0
	v12 = v10 - int32(176)
	m.G0 = v12
	v14 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 45, 1))) = uint8(v14)
	goto L2
L1:
	;
	m.G0 = v12 + int32(176)
	return v466
L2:
	;
	if l1 != 0 {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	v461 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 45, 1))) = uint8(v461)
	v466 = int32(37)
	goto L1
L4:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v460 = m.ExcPending
	if v460 != 0 {
		goto L150
	} else {
		goto L151
	}
L5:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v409 == int32(0) {
		goto L141
	} else {
		goto L142
	}
L6:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v32|v33 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L7:
	;
	v16 = F__ZN8Datafile21read_first_page_flagsEPKh(m, l0, l1)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L4
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	v26 = F__ZN8Datafile15read_first_pageEb(m, l0, base.B2i32(v23 != int32(0)))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L4
	} else {
		goto L12
	}
L10:
	;
	if v16 == int32(0) {
		v30 = l1
		goto L6
	} else {
		goto L11
	}
L11:
	;
	v20 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 45, 1))) = uint8(v20)
	v466 = v16
	goto L1
L12:
	;
	if v26 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v405 = int32(8654220)
	goto L5
L14:
	;
	goto L15
L15:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v30 = v29
	goto L6
L16:
	;
	switch v138 & int32(15) {
	case 0:
		goto L60
	default:
		goto L57
	case 3:
		v149 = int32(4096)
		goto L56
	case 4:
		goto L62
	case 5:
		goto L61
	case 6:
		goto L59
	case 7:
		goto L58
	}
L17:
	;
	v136 = v123
	v137 = int32(16384)
	v138 = int32(base.Ui32(v123) >> (uint(int32(6)) % 32))
	v141 = int32(0)
	goto L16
L18:
	;
	v37 = int32(0)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	if v40 == v37 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	if v33&int32(16) != 0 {
		goto L30
	} else {
		goto L31
	}
L21:
	;
	v43 = int32(8484330)
	v45 = v39 - int32(1)
	if v45 == int32(0) {
		v405 = v43
		goto L5
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	if v39 != 0 {
		v123 = v37
		goto L17
	} else {
		goto L29
	}
L24:
	;
	v52 = v30 + int32(1)
	v56 = v45
	goto L25
L25:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
	if v59 != 0 {
		v123 = v37
		goto L17
	} else {
		goto L27
	}
L26:
	;
	v405 = v43
	goto L5
L27:
	;
	v60 = int32(1)
	v63 = v56 - v60
	if v63 != 0 {
		v52 = v52 + v60
		v56 = v63
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	v405 = int32(8484330)
	goto L5
L30:
	;
	v67 = int32(8666571)
	if base.Ui32(int32(223)) < base.Ui32(v33) {
		v405 = v67
		goto L5
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	if v33 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	if base.Ui32(int32(5)) <= base.Ui32(v33&int32(15)-int32(3)) {
		v405 = v67
		goto L5
	} else {
		goto L34
	}
L34:
	;
	v136 = v33
	v137 = int32(0)
	v138 = v33
	v141 = int32(16384)
	goto L16
L35:
	;
	v123 = int32(0)
	goto L17
L36:
	;
	goto L37
L37:
	;
	v81 = int32(8666571)
	if v33&int32(-67584) != 0 {
		v405 = v81
		goto L5
	} else {
		goto L38
	}
L38:
	;
	v85 = v33 & int32(33)
	if v85 == int32(32) {
		v405 = v81
		goto L5
	} else {
		goto L39
	}
L39:
	;
	v91 = int32(base.Ui32(v33)>>(uint(int32(6))%32)) & int32(15)
	if int32(1)<<(uint(v91)%32)&int32(38) != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v99 = base.B2i32(base.Ui32(v91) <= base.Ui32(int32(5)))
	goto L42
L41:
	;
	v99 = int32(0)
	goto L42
L42:
	;
	if v99 != 0 {
		v405 = v81
		goto L5
	} else {
		goto L43
	}
L43:
	;
	if v33&int32(512) != 0 {
		v405 = v81
		goto L5
	} else {
		goto L44
	}
L44:
	;
	v105 = int32(base.Ui32(v33)>>(uint(int32(1))%32)) & int32(7)
	if v105 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	if v85 != int32(33) {
		v405 = v81
		goto L5
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	if v32 == int32(0) {
		v123 = v33
		goto L17
	} else {
		goto L53
	}
L48:
	;
	if v91 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v109 = v91
	goto L51
L50:
	;
	v109 = int32(5)
	goto L51
L51:
	;
	if base.Ui32(v109) < base.Ui32(v105) {
		v405 = v81
		goto L5
	} else {
		goto L52
	}
L52:
	;
	goto L47
L53:
	;
	if v91 == int32(0) {
		v123 = v33
		goto L17
	} else {
		goto L54
	}
L54:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v116 == int32(16384) {
		v405 = v81
		goto L5
	} else {
		goto L55
	}
L55:
	;
	v123 = v33
	goto L17
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 168, 4))) = v149
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v149 != v152 {
		goto L63
	} else {
		goto L64
	}
L57:
	;
	v149 = int32(0)
	goto L56
L58:
	;
	v149 = int32(65536)
	goto L56
L59:
	;
	v149 = int32(32768)
	goto L56
L60:
	;
	v149 = v137
	goto L56
L61:
	;
	v149 = v141
	goto L56
L62:
	;
	v149 = int32(8192)
	goto L56
L63:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v154 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L64:
	;
	goto L65
L65:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	if v222 != 0 {
		goto L83
	} else {
		goto L84
	}
L66:
	;
	v167 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v167
	v171 = base.AtomicLoad32_8u(m, int32(18739358), v167)
	if v171 == v167 {
		goto L71
	} else {
		goto L72
	}
L67:
	;
	F_dlfree(m, v154)
	mBase = m.M
	goto L66
L68:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v158 == int32(0) {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v162 = F_malloc_usable_size(m, v154)
	mBase = m.M
	v165 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v162))
	goto L67
L70:
	;
	v182 = v12 + int32(28)
	base.MemoryFill(m, v182, int32(0), int32(140))
	v188 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v182)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L4
	} else {
		goto L75
	}
L71:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744960, 0, 4)))
	if v175 != int32(2) {
		goto L70
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	v178 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))) = uint8(v178)
	v466 = int32(0)
	goto L1
L74:
	;
	goto L73
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 172, 4))) = int32(8912532)
	v194 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v188, v12+int32(172))
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L4
	} else {
		goto L76
	}
L76:
	;
	v198 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v194, l0+int32(4))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L4
	} else {
		goto L77
	}
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 172, 4))) = int32(8922824)
	v204 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v198, v12+int32(172))
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L4
	} else {
		goto L78
	}
L78:
	;
	v208 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v204, v12+int32(168))
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L4
	} else {
		goto L79
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 172, 4))) = int32(8918843)
	v214 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v208, v12+int32(172))
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L4
	} else {
		goto L80
	}
L80:
	;
	v217 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v214, int32(27621280))
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L4
	} else {
		goto L81
	}
L81:
	;
	F__ZN2ib5errorD2Ev(m, v188)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L4
	} else {
		goto L82
	}
L82:
	;
	v466 = int32(11)
	goto L1
L83:
	;
	v405 = int32(8710078)
	goto L5
L84:
	;
	goto L85
L85:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v32) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v405 = int32(8662921)
	goto L5
L87:
	;
	goto L88
L88:
	;
	v229 = F__Z21buf_page_is_corruptedbPKhj(m, int32(0), v30, v136)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L4
	} else {
		goto L92
	}
L89:
	;
	v398 = F___pthread_mutex_unlock(m, int32(18741572))
	mBase = m.M
	v466 = int32(0)
	goto L1
L90:
	;
	v405 = int32(8593122)
	goto L5
L91:
	;
	v234 = F___pthread_mutex_lock(m, int32(18741572))
	mBase = m.M
	v236 = l0 + int32(36)
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741612, 0, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741608, 0, 4)))
	v243 = base.I32_rem_u_s(v237, v242)
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240+v243<<(uint(int32(2))%32))), 0, 4)))
	if v247 != 0 {
		goto L94
	} else {
		goto L95
	}
L92:
	;
	switch v229 + int32(1) {
	case 0:
		v405 = int32(8627190)
		goto L5
	default:
		goto L91
	case 2:
		goto L90
	}
L93:
	;
	if v260 != 0 {
		goto L103
	} else {
		goto L104
	}
L94:
	;
	v249 = v247
	goto L97
L95:
	;
	goto L96
L96:
	;
	v260 = int32(0)
	goto L93
L97:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249+int32(32))), 0, 4)))
	if v237 == v252 {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	goto L96
L99:
	;
	v260 = v249
	goto L93
L100:
	;
	goto L101
L101:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 36, 4)))
	if v254 != 0 {
		v249 = v254
		goto L97
	} else {
		goto L102
	}
L102:
	;
	goto L98
L103:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 52, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 4, 4)))
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 1))))
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 1))))
	if v267 == int32(0) {
		v290 = v266
		v291 = v267
		goto L107
	} else {
		goto L108
	}
L104:
	;
	goto L105
L105:
	;
	v359 = F___pthread_mutex_unlock(m, int32(18741572))
	mBase = m.M
	if v260 == int32(0) {
		goto L130
	} else {
		goto L131
	}
L106:
	;
	if v291-v290 == int32(0) {
		goto L89
	} else {
		goto L114
	}
L107:
	;
	goto L106
L108:
	;
	if v266 != v267 {
		v290 = v266
		v291 = v267
		goto L107
	} else {
		goto L109
	}
L109:
	;
	v271 = int32(1)
	v275 = v261 + v271
	v276 = v263 + v271
	goto L110
L110:
	;
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 1))))
	v280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 1))))
	if v280 == int32(0) {
		v290 = v279
		v291 = v280
		goto L107
	} else {
		goto L112
	}
L111:
	;
	v290 = v279
	v291 = v280
	goto L107
L112:
	;
	v283 = int32(1)
	if v279 == v280 {
		v275 = v275 + v283
		v276 = v276 + v283
		goto L110
	} else {
		goto L113
	}
L113:
	;
	goto L111
L114:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4)))
	if v295 != 0 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v308 = v12 + int32(28)
	base.MemoryFill(m, v308, int32(0), int32(140))
	v314 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v308)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L4
	} else {
		goto L121
	}
L116:
	;
	v297 = int32(0)
	v298 = base.AtomicLoad32_8u(m, int32(18739358), v297)
	if v298 == v297 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744960, 0, 4)))
	if v302 != int32(2) {
		goto L115
	} else {
		goto L120
	}
L118:
	;
	goto L119
L119:
	;
	v305 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))) = uint8(v305)
	goto L89
L120:
	;
	goto L119
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 172, 4))) = int32(8929487)
	v320 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v314, v12+int32(172))
	mBase = m.M
	v321 = m.ExcPending
	if v321 != 0 {
		goto L4
	} else {
		goto L122
	}
L122:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v322
	v326 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v320, v12+int32(24))
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L4
	} else {
		goto L123
	}
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 172, 4))) = int32(8929760)
	v332 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v326, v12+int32(172))
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L4
	} else {
		goto L124
	}
L124:
	;
	v334 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v332, v236)
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L4
	} else {
		goto L125
	}
L125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 172, 4))) = int32(8929160)
	v340 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v334, v12+int32(172))
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		goto L4
	} else {
		goto L126
	}
L126:
	;
	v344 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v340, l0+int32(4))
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		goto L4
	} else {
		goto L127
	}
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 172, 4))) = int32(8859905)
	v350 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v344, v12+int32(172))
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L4
	} else {
		goto L128
	}
L128:
	;
	F__ZN2ib5errorD2Ev(m, v314)
	mBase = m.M
	v353 = m.ExcPending
	if v353 != 0 {
		goto L4
	} else {
		goto L129
	}
L129:
	;
	goto L105
L130:
	;
	v466 = int32(0)
	goto L1
L131:
	;
	goto L132
L132:
	;
	v363 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 45, 1))) = uint8(v363)
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v365 == v363 {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(0)
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	switch v380 + int32(2) {
	case 0, 2:
		goto L137
	default:
		goto L138
	}
L134:
	;
	F_dlfree(m, v365)
	mBase = m.M
	goto L133
L135:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v369 == int32(0) {
		goto L134
	} else {
		goto L136
	}
L136:
	;
	v373 = F_malloc_usable_size(m, v365)
	mBase = m.M
	v376 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v373))
	goto L134
L137:
	;
	v466 = int32(37)
	goto L1
L138:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746552, 0, 4)))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621212, 0, 4)))
	if base.B2i32(base.Ui32(v384-int32(1)) < base.Ui32(v380))&base.B2i32(base.Ui32(v380) < base.Ui32(v389+v384)) != 0 {
		goto L137
	} else {
		goto L139
	}
L139:
	;
	v466 = int32(39)
	goto L1
L140:
	;
	v422 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v422
	v427 = base.AtomicLoad32_8u(m, int32(18739358), v422)
	if v427 == v422 {
		goto L145
	} else {
		goto L146
	}
L141:
	;
	F_dlfree(m, v409)
	mBase = m.M
	goto L140
L142:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v413 == int32(0) {
		goto L141
	} else {
		goto L143
	}
L143:
	;
	v417 = F_malloc_usable_size(m, v409)
	mBase = m.M
	v420 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v417))
	goto L141
L144:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v437 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v437
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v436
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v405
	F__Z21sql_print_informationPKcz(m, int32(8431282), v12)
	mBase = m.M
	v443 = m.ExcPending
	if v443 != 0 {
		goto L4
	} else {
		goto L149
	}
L145:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744960, 0, 4)))
	if v431 != int32(2) {
		goto L144
	} else {
		goto L148
	}
L146:
	;
	goto L147
L147:
	;
	v434 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))) = uint8(v434)
	v466 = v422
	goto L1
L148:
	;
	goto L147
L149:
	;
	goto L3
L150:
	;
	return int32(0)
L151:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN8DatetimeC2EP3THDRK10my_timeval(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2524, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	m.T0[v10].(func(*base.Module, int32, int32, int32))(m, v7, l0, v8)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v15
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4))) = v17 | int32(2)
		return l0
	}
}
func F__ZN8PageBulk10insertPageILNS_6formatE0EEEvPhPt(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v152 int32
	_ = v152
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
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v246 int32
	_ = v246
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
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
	var v295 int32
	_ = v295
	var v300 int64
	_ = v300
	var v303 int64
	_ = v303
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v314 int32
	_ = v314
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v342 int32
	_ = v342
	var v346 int64
	_ = v346
	var v347 int32
	_ = v347
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v380 int64
	_ = v380
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v395 int64
	_ = v395
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v418 int32
	_ = v418
	var v426 int32
	_ = v426
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v456 int32
	_ = v456
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v485 int32
	_ = v485
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v513 int32
	_ = v513
	var v518 int64
	_ = v518
	var v521 int64
	_ = v521
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v532 int32
	_ = v532
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v544 int32
	_ = v544
	var v548 int32
	_ = v548
	var v560 int32
	_ = v560
	var v564 int64
	_ = v564
	var v565 int32
	_ = v565
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v592 int32
	_ = v592
	var v595 int32
	_ = v595
	var v598 int64
	_ = v598
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v607 int32
	_ = v607
	var v613 int64
	_ = v613
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v627 int32
	_ = v627
	var v630 int32
	_ = v630
	var v651 int32
	_ = v651
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v658 int32
	_ = v658
	var v661 int32
	_ = v661
	v20 = l2 + int32(4)
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v21<<(uint(int32(1))%32))), 0, 2))))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4)))
	v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))))
	v28 = int32(2)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 4)))
	v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30-v28)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-v28)), 0, 2))) = uint16(v33)
	v36 = l0 + int32(8)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 4)))
	v42 = v27 & int32(8191)
	v43 = v26 + v42
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
	v46 = F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_(m, v36, v37, v38-v28, v43-v44)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v49 = l1 - int32(6)
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	v52 = v50 & int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))) = uint8(v52)
	v55 = l1 - int32(5)
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 1, 1))))
	v59 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 2))))
	v64 = v56&int32(7) | v59<<(uint(int32(3))%32) + int32(16)
	v65 = int32(8)
	v71 = v64<<(uint(v65)%32) | int32(base.Ui32(v64&int32(65280))>>(uint(v65)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 2))) = uint16(v71)
	v75 = v42 + v25&int32(16383)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
	if v76-v77 == int32(101) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 4))) = v43
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v651 + v75
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4)))
	v655 = int32(1)
	v656 = v654 + v655
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4))) = v656
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 764, 4)))
	v661 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 764, 4))) = v658 + int32(base.Ui32(v654<<(uint(v655)%32)+v661)>>(uint(v661)%32)) - (int32(base.Ui32(v656<<(uint(v655)%32)+v661)>>(uint(v661)%32)) + v75)
	return
L4:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4)))
	F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm(m, v36, v81, v82, l1-v42, v75)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L1
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4)))
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	v88 = l1 - v42
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))))
	if v87 != v89 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L3
L8:
	;
	v134 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	v138 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v134<<(uint(int32(1))%32))), 0, 2))))
	v141 = v76 + v138&int32(16383)
	if base.Ui32(v86) < base.Ui32(v141) {
		goto L15
	} else {
		goto L16
	}
L9:
	;
	v120 = v88
	v121 = v86
	goto L8
L10:
	;
	goto L11
L11:
	;
	v95 = v88
	v96 = v86
	goto L12
L12:
	;
	v109 = int32(1)
	v110 = v96 + v109
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))))
	v113 = v95 + v109
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
	if v111 == v114 {
		v95 = v113
		v96 = v110
		goto L12
	} else {
		goto L14
	}
L13:
	;
	v120 = v113
	v121 = v110
	goto L8
L14:
	;
	goto L13
L15:
	;
	v143 = v86
	goto L17
L16:
	;
	v143 = v141
	goto L17
L17:
	;
	v145 = v76 + (v120 - l1)
	if base.Ui32(v145) < base.Ui32(v77) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v230 = v86 + v75
	if base.Ui32(v222) <= base.Ui32(v223) {
		goto L34
	} else {
		goto L35
	}
L19:
	;
	v219 = v121
	v222 = v76
	v223 = v145
	v225 = v120
	goto L18
L20:
	;
	if base.Ui32(v143) <= base.Ui32(v145) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v152 = int32(0)
	goto L24
L22:
	;
	v183 = v181 - v120
	if base.Ui32(v183) < base.Ui32(int32(3)) {
		goto L19
	} else {
		goto L28
	}
L23:
	;
	v180 = v169
	v181 = v167
	v182 = v152 + v121
	goto L22
L24:
	;
	v167 = v152 + v120
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))))
	v169 = v152 + v145
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 1))))
	if v168 != v170 {
		goto L23
	} else {
		goto L26
	}
L25:
	;
	v180 = v174
	v181 = v173 + v120
	v182 = v173 + v121
	goto L22
L26:
	;
	v173 = v152 + int32(1)
	v174 = v145 + v173
	if base.Ui32(v174) < base.Ui32(v143) {
		v152 = v173
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	if v183 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	base.MemoryCopy(m, v121, v145, v183)
	goto L31
L30:
	;
	goto L31
L31:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
	F__ZN5mtr_t7memmoveERK11buf_block_tmmm(m, v36, v187, v121-v188, v145-v188, v183)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L1
	} else {
		goto L32
	}
L32:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 4)))
	v219 = v182
	v222 = v193
	v223 = v180
	v225 = v181
	goto L18
L33:
	;
	if v230 == v494 {
		goto L3
	} else {
		goto L94
	}
L34:
	;
	v492 = v225
	v494 = v219
	goto L33
L35:
	;
	goto L36
L36:
	;
	v232 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	v236 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v232<<(uint(int32(1))%32))), 0, 2))))
	if v236&int32(16383) == int32(0) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	if v143-v222-v246 < int32(3) {
		goto L77
	} else {
		goto L78
	}
L38:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4)))
	v289 = v222 - v223
	v290 = int32(0)
	v291 = base.B2i32(v289 == v290)
	if v291 == v290 {
		goto L45
	} else {
		goto L46
	}
L39:
	;
	if v230 == v43 {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v246 = int32(0)
	goto L41
L41:
	;
	v261 = v246 + v43
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 1))))
	v263 = l1 + v246
	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 1))))
	if v262 != v264 {
		goto L37
	} else {
		goto L43
	}
L42:
	;
	goto L38
L43:
	;
	v267 = v246 + int32(1)
	if v43+v267 != v230 {
		v246 = v267
		goto L41
	} else {
		goto L44
	}
L44:
	;
	goto L42
L45:
	;
	base.MemoryCopy(m, v219, v225, v289)
	goto L47
L46:
	;
	goto L47
L47:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 168, 4)))
	v300 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v300) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v374 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))))
	if v374&int32(1) != 0 {
		goto L3
	} else {
		goto L66
	}
L49:
	;
	v303 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v288, int32(16), 8))), uint64(v303))
	goto L48
L50:
	;
	goto L51
L51:
	;
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 6, 1))))
	v308 = v306 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 6, 1))) = uint8(v308)
	if v306&int32(3) == int32(1) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	goto L48
L53:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 24, 4)))
	if v314 == int32(0) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 20, 4)))
	v322 = v319
	v323 = v314 << (uint(int32(3)) % 32)
	goto L55
L55:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4)))
	if v326 != v288 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L52
L57:
	;
	v358 = int32(8)
	v361 = v323 - v358
	if v361 != 0 {
		v322 = v322 + v358
		v323 = v361
		goto L55
	} else {
		goto L65
	}
L58:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+int32(4))), 0, 4)))
	if v330&int32(6) == int32(0) {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	if v330&int32(16) != 0 {
		goto L52
	} else {
		goto L60
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+int32(4))), 0, 4))) = v330 | int32(16)
	v342 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 6, 1))))
	if v342&int32(8) != 0 {
		goto L52
	} else {
		goto L61
	}
L61:
	;
	v346 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v288, int32(16), 8)))))
	v347 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 6, 1))))
	if base.Ui64(v346) < base.Ui64(int64(2)) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v354 = int32(8)
	goto L64
L63:
	;
	v354 = int32(0)
	goto L64
L64:
	;
	v355 = v347&int32(247) | v354
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 6, 1))) = uint8(v355)
	goto L48
L65:
	;
	goto L56
L66:
	;
	v377 = v219 - v295
	if base.Ui32(v289) <= base.Ui32(int32(490)) {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v412 = v289 + v377
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))) = uint16(v412)
	goto L3
L68:
	;
	v380 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 8)))
	v384 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, v36, v380, v288, v289, int32(1), v377&int32(65535))
	mBase = m.M
	v385 = m.ExcPending
	if v385 != 0 {
		goto L1
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	v395 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 8)))
	v399 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, v36, v395, v288, v289, int32(0), v377&int32(65535))
	mBase = m.M
	v400 = m.ExcPending
	if v400 != 0 {
		goto L1
	} else {
		goto L75
	}
L71:
	;
	if v291 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	base.MemoryCopy(m, v384, v219, v289)
	goto L74
L73:
	;
	goto L74
L74:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 516, 4))) = v384 + v289 - v389 - int32(8)
	goto L67
L75:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 516, 4))) = v399 - v401 - int32(8)
	F__ZN9mtr_buf_t4pushEPKhj(m, l0+int32(168), v219, v289)
	mBase = m.M
	v409 = m.ExcPending
	if v409 != 0 {
		goto L1
	} else {
		goto L76
	}
L76:
	;
	goto L67
L77:
	;
	v492 = v225
	v494 = v219
	goto L33
L78:
	;
	goto L79
L79:
	;
	v418 = v246 + v222
	if base.Ui32(v143) <= base.Ui32(v418) {
		v456 = v263
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v470 = v456 - l1 - v246
	if base.Ui32(v470) < base.Ui32(int32(3)) {
		goto L86
	} else {
		goto L87
	}
L81:
	;
	v426 = int32(0)
	goto L82
L82:
	;
	v442 = v426 + (l1 + v246)
	v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 1))))
	v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426+v418)), 0, 1))))
	if v443 != v445 {
		v456 = v442
		goto L80
	} else {
		goto L84
	}
L83:
	;
	v456 = l1 + (v143 - v222)
	goto L80
L84:
	;
	v448 = v426 + int32(1)
	if base.Ui32(v448+v418) < base.Ui32(v143) {
		v426 = v448
		goto L82
	} else {
		goto L85
	}
L85:
	;
	goto L83
L86:
	;
	v492 = v225
	v494 = v219
	goto L33
L87:
	;
	goto L88
L88:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4)))
	F__ZN5mtr_t6memcpyILNS_10write_typeE2EEEvRK11buf_block_tPvPKvm(m, v36, v473, v219, v225, v222-v223)
	mBase = m.M
	v476 = m.ExcPending
	if v476 != 0 {
		goto L1
	} else {
		goto L89
	}
L89:
	;
	if v470 != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	base.MemoryCopy(m, v261, v418, v470)
	goto L92
L91:
	;
	goto L92
L92:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4)))
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
	F__ZN5mtr_t7memmoveERK11buf_block_tmmm(m, v36, v478, v43-v479+v246, v222-v479+v246, v470)
	mBase = m.M
	v485 = m.ExcPending
	if v485 != 0 {
		goto L1
	} else {
		goto L93
	}
L93:
	;
	v492 = v456
	v494 = v261 + v470
	goto L33
L94:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4)))
	v507 = v230 - v494
	v508 = int32(0)
	v509 = base.B2i32(v507 == v508)
	if v509 == v508 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	base.MemoryCopy(m, v494, v492, v507)
	goto L97
L96:
	;
	goto L97
L97:
	;
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 168, 4)))
	v518 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v518) {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	v592 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))))
	if v592&int32(1) != 0 {
		goto L3
	} else {
		goto L116
	}
L99:
	;
	v521 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v506, int32(16), 8))), uint64(v521))
	goto L98
L100:
	;
	goto L101
L101:
	;
	v524 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 6, 1))))
	v526 = v524 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 6, 1))) = uint8(v526)
	if v524&int32(3) == int32(1) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	goto L98
L103:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 24, 4)))
	if v532 == int32(0) {
		goto L102
	} else {
		goto L104
	}
L104:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 20, 4)))
	v540 = v537
	v541 = v532 << (uint(int32(3)) % 32)
	goto L105
L105:
	;
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 4)))
	if v544 != v506 {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	goto L102
L107:
	;
	v576 = int32(8)
	v579 = v541 - v576
	if v579 != 0 {
		v540 = v540 + v576
		v541 = v579
		goto L105
	} else {
		goto L115
	}
L108:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540+int32(4))), 0, 4)))
	if v548&int32(6) == int32(0) {
		goto L107
	} else {
		goto L109
	}
L109:
	;
	if v548&int32(16) != 0 {
		goto L102
	} else {
		goto L110
	}
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540+int32(4))), 0, 4))) = v548 | int32(16)
	v560 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 6, 1))))
	if v560&int32(8) != 0 {
		goto L102
	} else {
		goto L111
	}
L111:
	;
	v564 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v506, int32(16), 8)))))
	v565 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 6, 1))))
	if base.Ui64(v564) < base.Ui64(int64(2)) {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v572 = int32(8)
	goto L114
L113:
	;
	v572 = int32(0)
	goto L114
L114:
	;
	v573 = v565&int32(247) | v572
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 6, 1))) = uint8(v573)
	goto L98
L115:
	;
	goto L106
L116:
	;
	v595 = v494 - v513
	if base.Ui32(v507) <= base.Ui32(int32(490)) {
		goto L118
	} else {
		goto L119
	}
L117:
	;
	v630 = v507 + v595
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))) = uint16(v630)
	goto L3
L118:
	;
	v598 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 0, 8)))
	v602 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, v36, v598, v506, v507, int32(1), v595&int32(65535))
	mBase = m.M
	v603 = m.ExcPending
	if v603 != 0 {
		goto L1
	} else {
		goto L121
	}
L119:
	;
	goto L120
L120:
	;
	v613 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 0, 8)))
	v617 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, v36, v613, v506, v507, int32(0), v595&int32(65535))
	mBase = m.M
	v618 = m.ExcPending
	if v618 != 0 {
		goto L1
	} else {
		goto L125
	}
L121:
	;
	if v509 == int32(0) {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	base.MemoryCopy(m, v602, v494, v507)
	goto L124
L123:
	;
	goto L124
L124:
	;
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 516, 4))) = v602 + v507 - v607 - int32(8)
	goto L117
L125:
	;
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 516, 4))) = v617 - v619 - int32(8)
	F__ZN9mtr_buf_t4pushEPKhj(m, l0+int32(168), v494, v507)
	mBase = m.M
	v627 = m.ExcPending
	if v627 != 0 {
		goto L1
	} else {
		goto L126
	}
L126:
	;
	goto L117
}
func F__ZN8Sql_path4freeEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v2 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		F_my_free(m, v3)
		mBase = m.M
		v5 = m.ExcPending
		if v5 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(0)
			return
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(0)
		return
	}
}
func F__ZN8Temporal15str_to_temporalEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v100 int64
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v125, v125__h uint64
	_, _ = v125, v125__h
	var v132 int32
	_ = v132
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v165 int32
	_ = v165
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v227 int32
	_ = v227
	var v234 int32
	_ = v234
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v322 int32
	_ = v322
	var v326, v326__h uint64
	_, _ = v326, v326__h
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v395, v395__h uint64
	_, _ = v395, v395__h
	var v402 int32
	_ = v402
	var v412 int32
	_ = v412
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v426 int32
	_ = v426
	var v435 int32
	_ = v435
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v464 int32
	_ = v464
	var v474 int32
	_ = v474
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v488 int32
	_ = v488
	var v497 int32
	_ = v497
	var v504 int32
	_ = v504
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v530 int32
	_ = v530
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v542 int32
	_ = v542
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v592 int32
	_ = v592
	var v596, v596__h uint64
	_, _ = v596, v596__h
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v630 int32
	_ = v630
	var v633 int32
	_ = v633
	var v639 int32
	_ = v639
	var v645 int64
	_ = v645
	var v650 int32
	_ = v650
	var v652 int32
	_ = v652
	var v660 int32
	_ = v660
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v683 int32
	_ = v683
	var v689 int32
	_ = v689
	var v695 int32
	_ = v695
	var v697 int32
	_ = v697
	var v705 int32
	_ = v705
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v723 int32
	_ = v723
	var v726 int32
	_ = v726
	var v729 int32
	_ = v729
	var v735 int32
	_ = v735
	var v743 int32
	_ = v743
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	v17 = m.G0
	v19 = v17 - int32(48)
	m.G0 = v19
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 13, 1))))
	if v21&int32(32) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = v82
	if l6&int32(24) != 0 {
		goto L15
	} else {
		goto L16
	}
L2:
	;
	v27 = v19 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v27
	v36 = l3
	v37 = int32(0)
	goto L6
L3:
	;
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = l3
	v81 = l3
	v82 = l4
	goto L1
L5:
	;
	v74 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v74)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(4))), 0, 4)))
	v81 = v76
	v82 = v71
	goto L1
L6:
	;
	v49 = v37 + v27
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 104, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 20, 4)))
	v54 = m.T0[v53].(func(*base.Module, int32, int32, int32, int32) int32)(m, l5, v19+int32(44), v36, l3+l4)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v71 = int32(31)
	v72 = v19 + int32(43)
	goto L5
L8:
	;
	return int32(0)
L9:
	;
	if v54 <= int32(0) {
		v71 = v37
		v72 = v49
		goto L5
	} else {
		goto L10
	}
L10:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
	if base.Ui32(int32(127)) < base.Ui32(v60) {
		v71 = v37
		v72 = v49
		goto L5
	} else {
		goto L11
	}
L11:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))) = uint8(v60)
	v66 = v37 + int32(1)
	if v66 != int32(31) {
		v36 = v36 + v54
		v37 = v66
		goto L6
	} else {
		goto L12
	}
L12:
	;
	goto L7
L13:
	;
	m.G0 = v19 + int32(48)
	return v754
L14:
	;
	if v743 != 0 {
		v754 = int32(1)
		goto L13
	} else {
		goto L140
	}
L15:
	;
	v100 = base.I64_extend_i32_u(l6 & int32(58720256))
	if l6&int32(16) != 0 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L17
L17:
	;
	v645 = base.I64_extend_i32_u(l6 & int32(58720256))
	if l6&int32(4) != 0 {
		goto L125
	} else {
		goto L126
	}
L18:
	;
	v103 = m.G0
	v105 = v103 - int32(16)
	m.G0 = v105
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 4))) = v82
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 12, 4))) = v81
	v109 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v109
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(0)
	v113 = int32(1)
	v115 = v105 + int32(7)
	v117 = v105 + int32(12)
	v119 = v105 + int32(8)
	v125, v125__h = 0x0, 0x0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v109
	if v82 == v109 {
		v165 = v81
		goto L23
	} else {
		goto L24
	}
L19:
	;
	goto L20
L20:
	;
	v373 = m.G0
	v375 = v373 - int32(16)
	m.G0 = v375
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 8, 4))) = v82
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 12, 4))) = v81
	v379 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v379
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(0)
	v383 = int32(1)
	v385 = v375 + int32(7)
	v387 = v375 + int32(12)
	v389 = v375 + int32(8)
	v395, v395__h = 0x0, 0x0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v379
	if v82 == v379 {
		v435 = v81
		goto L75
	} else {
		goto L76
	}
L21:
	;
	m.G0 = v105 + int32(16)
	v743 = v369
	goto L14
L22:
	;
	if v347 != 0 {
		v369 = v113
		goto L21
	} else {
		goto L69
	}
L23:
	;
	v172 = v81 - v165 + v82
	if v172 != 0 {
		goto L30
	} else {
		goto L31
	}
L24:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v142 = v81
	goto L25
L25:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))))
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+int32(1)+v148)), 0, 1))))
	if v150&int32(8) == int32(0) {
		v165 = v142
		goto L23
	} else {
		goto L27
	}
L26:
	;
	v165 = v156
	goto L23
L27:
	;
	v156 = v142 + int32(1)
	if base.Ui32(v156) < base.Ui32(v82+v81) {
		v142 = v156
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	v189 = v165 - v187 + v172
	if v189 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L30:
	;
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 1))))
	v175 = base.B2i32(v173 == int32(45))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))) = uint8(v175)
	if v175 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	goto L32
L32:
	;
	v184 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))) = uint8(v184)
	v187 = v165
	goto L29
L33:
	;
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 1))))
	if v179 != int32(43) {
		v187 = v165
		goto L29
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v187 = v165 + int32(1)
	goto L29
L36:
	;
	goto L35
L37:
	;
	v234 = v187 - v227 + v189
	if v234 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L38:
	;
	v227 = v187
	goto L37
L39:
	;
	goto L40
L40:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v204 = v187
	goto L41
L41:
	;
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 1))))
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194+int32(1)+v210)), 0, 1))))
	if v212&int32(8) == int32(0) {
		v227 = v204
		goto L37
	} else {
		goto L43
	}
L42:
	;
	v227 = v218
	goto L37
L43:
	;
	v218 = v204 + int32(1)
	if base.Ui32(v218) < base.Ui32(v187+v189) {
		v204 = v218
		goto L41
	} else {
		goto L44
	}
L44:
	;
	goto L42
L45:
	;
	goto L22
L46:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v322 | int32(4)
	v326, v326__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(16), v326, v326__h)
	base.Simd_p_v128_store(m, l0, int32(0), v125, v125__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-1)
	v347 = int32(1)
	goto L45
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v227
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4))) = int32(0)
	goto L46
L48:
	;
	goto L49
L49:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v245 = v243 + int32(1)
	v255 = int32(0)
	v256 = v234
	goto L51
L50:
	;
	if v289&int32(255) != 0 {
		goto L64
	} else {
		goto L65
	}
L51:
	;
	v260 = v256 + (v227 - int32(2))
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260+int32(1))), 0, 1))))
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245+v263)), 0, 1))))
	if v265&int32(20) == int32(0) {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	v289 = v285
	v290 = int32(0)
	goto L50
L53:
	;
	v287 = v256 - int32(1)
	if v287 != 0 {
		v255 = v285
		v256 = v287
		goto L51
	} else {
		goto L63
	}
L54:
	;
	if v265&int32(8) != 0 {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	goto L56
L56:
	;
	v289 = v255
	v290 = v256
	goto L50
L57:
	;
	v285 = v255
	goto L53
L58:
	;
	goto L59
L59:
	;
	v272 = int32(1)
	if v256 == v272 {
		v285 = v272
		goto L53
	} else {
		goto L60
	}
L60:
	;
	if v263 != int32(84) {
		v285 = v272
		goto L53
	} else {
		goto L61
	}
L61:
	;
	v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 1))))
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245+v277)), 0, 1))))
	if v279&int32(4) == int32(0) {
		v285 = v272
		goto L53
	} else {
		goto L62
	}
L62:
	;
	goto L56
L63:
	;
	goto L52
L64:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v293 | int32(1)
	goto L66
L65:
	;
	goto L66
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v227
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4))) = v290
	if v290 == int32(0) {
		goto L46
	} else {
		goto L67
	}
L67:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 1))))
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303+v304)), 1, 1))))
	if v306&int32(4) != 0 {
		v347 = int32(0)
		goto L45
	} else {
		goto L68
	}
L68:
	;
	goto L46
L69:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 12, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 4)))
	v350 = int32(87649415)
	v352 = int32(1)
	v354 = F_str_to_datetime_or_date_or_time_body(m, v348, v349, l0, v100, l2, v350, v350, v352, v352)
	mBase = m.M
	if v354 != 0 {
		v369 = v113
		goto L21
	} else {
		goto L70
	}
L70:
	;
	v355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 7, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v355)
	v357 = int32(0)
	if v355 == v357 {
		v369 = v357
		goto L21
	} else {
		goto L71
	}
L71:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v360 == int32(2) {
		v369 = v357
		goto L21
	} else {
		goto L72
	}
L72:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v363 | int32(2)
	v369 = int32(1)
	goto L21
L73:
	;
	m.G0 = v375 + int32(16)
	v743 = v639
	goto L14
L74:
	;
	if v617 != 0 {
		v639 = v383
		goto L73
	} else {
		goto L121
	}
L75:
	;
	v442 = v81 - v435 + v82
	if v442 != 0 {
		goto L82
	} else {
		goto L83
	}
L76:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v412 = v81
	goto L77
L77:
	;
	v418 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))))
	v420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402+int32(1)+v418)), 0, 1))))
	if v420&int32(8) == int32(0) {
		v435 = v412
		goto L75
	} else {
		goto L79
	}
L78:
	;
	v435 = v426
	goto L75
L79:
	;
	v426 = v412 + int32(1)
	if base.Ui32(v426) < base.Ui32(v82+v81) {
		v412 = v426
		goto L77
	} else {
		goto L80
	}
L80:
	;
	goto L78
L81:
	;
	v459 = v435 - v457 + v442
	if v459 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L82:
	;
	v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 1))))
	v445 = base.B2i32(v443 == int32(45))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 1))) = uint8(v445)
	if v445 == int32(0) {
		goto L85
	} else {
		goto L86
	}
L83:
	;
	goto L84
L84:
	;
	v454 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 1))) = uint8(v454)
	v457 = v435
	goto L81
L85:
	;
	v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 1))))
	if v449 != int32(43) {
		v457 = v435
		goto L81
	} else {
		goto L88
	}
L86:
	;
	goto L87
L87:
	;
	v457 = v435 + int32(1)
	goto L81
L88:
	;
	goto L87
L89:
	;
	v504 = v457 - v497 + v459
	if v504 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L90:
	;
	v497 = v457
	goto L89
L91:
	;
	goto L92
L92:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v474 = v457
	goto L93
L93:
	;
	v480 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 1))))
	v482 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464+int32(1)+v480)), 0, 1))))
	if v482&int32(8) == int32(0) {
		v497 = v474
		goto L89
	} else {
		goto L95
	}
L94:
	;
	v497 = v488
	goto L89
L95:
	;
	v488 = v474 + int32(1)
	if base.Ui32(v488) < base.Ui32(v457+v459) {
		v474 = v488
		goto L93
	} else {
		goto L96
	}
L96:
	;
	goto L94
L97:
	;
	goto L74
L98:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v592 | int32(4)
	v596, v596__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(16), v596, v596__h)
	base.Simd_p_v128_store(m, l0, int32(0), v395, v395__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-1)
	v617 = int32(1)
	goto L97
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 4))) = v497
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 4))) = int32(0)
	goto L98
L100:
	;
	goto L101
L101:
	;
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v515 = v513 + int32(1)
	v525 = int32(0)
	v526 = v504
	goto L103
L102:
	;
	if v559&int32(255) != 0 {
		goto L116
	} else {
		goto L117
	}
L103:
	;
	v530 = v526 + (v497 - int32(2))
	v533 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530+int32(1))), 0, 1))))
	v535 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515+v533)), 0, 1))))
	if v535&int32(20) == int32(0) {
		goto L106
	} else {
		goto L107
	}
L104:
	;
	v559 = v555
	v560 = int32(0)
	goto L102
L105:
	;
	v557 = v526 - int32(1)
	if v557 != 0 {
		v525 = v555
		v526 = v557
		goto L103
	} else {
		goto L115
	}
L106:
	;
	if v535&int32(8) != 0 {
		goto L109
	} else {
		goto L110
	}
L107:
	;
	goto L108
L108:
	;
	v559 = v525
	v560 = v526
	goto L102
L109:
	;
	v555 = v525
	goto L105
L110:
	;
	goto L111
L111:
	;
	v542 = int32(1)
	if v526 == v542 {
		v555 = v542
		goto L105
	} else {
		goto L112
	}
L112:
	;
	if v533 != int32(84) {
		v555 = v542
		goto L105
	} else {
		goto L113
	}
L113:
	;
	v547 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 0, 1))))
	v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515+v547)), 0, 1))))
	if v549&int32(4) == int32(0) {
		v555 = v542
		goto L105
	} else {
		goto L114
	}
L114:
	;
	goto L108
L115:
	;
	goto L104
L116:
	;
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v563 | int32(1)
	goto L118
L117:
	;
	goto L118
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 4))) = v497
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 4))) = v560
	if v560 == int32(0) {
		goto L98
	} else {
		goto L119
	}
L119:
	;
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v574 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 1))))
	v576 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573+v574)), 1, 1))))
	if v576&int32(4) != 0 {
		v617 = int32(0)
		goto L97
	} else {
		goto L120
	}
L120:
	;
	goto L98
L121:
	;
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 12, 4)))
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 8, 4)))
	v620 = int32(87649415)
	v624 = F_str_to_datetime_or_date_or_time_body(m, v618, v619, l0, v100, l2, v620, v620, int32(1), int32(0))
	mBase = m.M
	if v624 != 0 {
		v639 = v383
		goto L73
	} else {
		goto L122
	}
L122:
	;
	v625 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 7, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v625)
	v627 = int32(0)
	if v625 == v627 {
		v639 = v627
		goto L73
	} else {
		goto L123
	}
L123:
	;
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v630 == int32(2) {
		v639 = v627
		goto L73
	} else {
		goto L124
	}
L124:
	;
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v633 | int32(2)
	v639 = int32(1)
	goto L73
L125:
	;
	v650 = m.G0
	v652 = v650 - int32(16)
	m.G0 = v652
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 8, 4))) = v82
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 12, 4))) = v81
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(0)
	v660 = int32(1)
	v667 = F_find_body(m, v652+int32(7), v81, v82, l0, l2, v652+int32(12), v652+int32(8))
	mBase = m.M
	if v667 != 0 {
		v689 = v660
		goto L129
	} else {
		goto L130
	}
L126:
	;
	goto L127
L127:
	;
	v695 = m.G0
	v697 = v695 - int32(32)
	m.G0 = v697
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 24, 4))) = v82
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 28, 4))) = v81
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(0)
	v705 = int32(1)
	v712 = F_find_body(m, v697+int32(23), v81, v82, l0, l2, v697+int32(28), v697+int32(24))
	mBase = m.M
	if v712 != 0 {
		v735 = v705
		goto L135
	} else {
		goto L136
	}
L128:
	;
	v743 = v689
	goto L14
L129:
	;
	m.G0 = v652 + int32(16)
	goto L128
L130:
	;
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 12, 4)))
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 8, 4)))
	v672 = int32(0)
	v674 = F_str_to_datetime_or_date_or_time_body(m, v668, v669, l0, v645, l2, int32(838), int32(-1), v672, v672)
	mBase = m.M
	if v674 != 0 {
		v689 = v660
		goto L129
	} else {
		goto L131
	}
L131:
	;
	v675 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 7, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v675)
	v677 = int32(0)
	if v675 == v677 {
		v689 = v677
		goto L129
	} else {
		goto L132
	}
L132:
	;
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v680 == int32(2) {
		v689 = v677
		goto L129
	} else {
		goto L133
	}
L133:
	;
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v683 | int32(2)
	v689 = int32(1)
	goto L129
L134:
	;
	v743 = v735
	goto L14
L135:
	;
	m.G0 = v697 + int32(32)
	goto L134
L136:
	;
	v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 28, 4)))
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 24, 4)))
	v720 = F_str_to_datetime_or_date_body(m, v713, v714, l0, v645, int32(1), l2, v697+int32(16), v697+int32(12))
	mBase = m.M
	if v720 != 0 {
		v735 = v705
		goto L135
	} else {
		goto L137
	}
L137:
	;
	v721 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 23, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v721)
	v723 = int32(0)
	if v721 == v723 {
		v735 = v723
		goto L135
	} else {
		goto L138
	}
L138:
	;
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v726 == int32(2) {
		v735 = v723
		goto L135
	} else {
		goto L139
	}
L139:
	;
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v729 | int32(2)
	v735 = int32(1)
	goto L135
L140:
	;
	if l6&int32(96) != int32(64) {
		v754 = int32(0)
		goto L13
	} else {
		goto L141
	}
L141:
	;
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v752 = F__ZN8Temporal26add_nanoseconds_with_roundEP3THDPi16date_conv_mode_tm(m, l0, l1, l2, l6&int32(58720285), v751)
	mBase = m.M
	v753 = m.ExcPending
	if v753 != 0 {
		goto L8
	} else {
		goto L142
	}
L142:
	;
	v754 = v752
	goto L13
}
func F__ZN8key_textC2EP3Key(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	if v7 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	v9 = int32(96)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v9)
	v12 = l0 + int32(1)
	v13 = int32(46)
	if base.Ui32(v13) <= base.Ui32(v8) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v23 = int32(40)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v23)
	v26 = l0 + int32(1)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	if v28 == int32(0) {
		v72 = v26
		goto L10
	} else {
		goto L11
	}
L4:
	;
	v16 = v13
	goto L6
L5:
	;
	v16 = v8
	goto L6
L6:
	;
	if v16 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	base.MemoryCopy(m, v12, v17, v16)
	goto L9
L8:
	;
	goto L9
L9:
	;
	v20 = int32(96)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v12)), 0, 2))) = uint16(v20)
	return l0
L10:
	;
	v76 = int32(41)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 2))) = uint16(v76)
	return l0
L11:
	;
	v34 = v27
	v35 = v26
	v36 = v28
	goto L12
L12:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	if v43 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8861550, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 2, 1))) = uint8(v63)
	v66 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8861548, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 2))) = uint16(v66)
	v72 = v35 + int32(3)
	goto L10
L14:
	;
	v44 = int32(6)
	goto L16
L15:
	;
	v44 = int32(4)
	goto L16
L16:
	;
	if base.Ui32(v39+v44) <= base.Ui32(l0+int32(48)-v35) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	if v39 != 0 {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	goto L19
L19:
	;
	goto L13
L20:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	base.MemoryCopy(m, v35, v48, v39)
	goto L22
L21:
	;
	goto L22
L22:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	v51 = v35 + v50
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
	if v53 == int32(0) {
		v72 = v51
		goto L10
	} else {
		goto L23
	}
L23:
	;
	v56 = int32(8236)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))) = uint16(v56)
	v59 = v51 + int32(2)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	if v61 != 0 {
		v34 = v60
		v35 = v59
		v36 = v61
		goto L12
	} else {
		goto L24
	}
L24:
	;
	v72 = v59
	goto L10
}
func F__ZN8sux_lockI14ssux_lock_implILb1EEE10x_lock_tryEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	v2 = int32(0)
	v4 = m.G1
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(4))), 0, 4)))
	v9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(132), 4)))))
	if v7 == v9 {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
		v12 = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v11 + v12
		return v12
	} else {
		v17 = int32(0)
		v20 = base.AtomicRmwCmpxchg32(m, l0, v17, v17, int32(3))
		if v20 != 0 {
			v41 = v2
			return v41
		} else {
			v24 = base.AtomicRmwCmpxchg32(m, l0, int32(124), int32(0), int32(-2147483648))
			if v24 != 0 {
				v25 = int32(3)
				v27 = base.AtomicRmwSub32(m, l0, int32(0), v25)
				if v27 == v25 {
					v41 = v2
					return v41
				} else {
					F__ZN14srw_mutex_implILb1EE4wakeEv(m, l0)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				}
			} else {
				v36 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v36
				atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(132), 4))), uint32(v7))
				v41 = v36
				return v41
			}
		}
	}
}

package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__219__partial_sort_implB8ne200100INS_17_ClassicAlgPolicyERNS_6ranges4lessEPcS5_EET1_S6_S6_T2_OT0_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var __phi73 int32
	_ = __phi73
	var v74 int32
	_ = v74
	var __phi74 int32
	_ = __phi74
	var v75 int32
	_ = v75
	var __phi75 int32
	_ = __phi75
	var v76 int32
	_ = v76
	var __phi76 int32
	_ = __phi76
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var __phi210 int32
	_ = __phi210
	var v211 int32
	_ = v211
	var __phi211 int32
	_ = __phi211
	var v212 int32
	_ = v212
	var __phi212 int32
	_ = __phi212
	var v213 int32
	_ = v213
	var __phi213 int32
	_ = __phi213
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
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
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v275 int32
	_ = v275
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v315 int32
	_ = v315
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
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
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v371 int32
	_ = v371
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v385 int32
	_ = v385
	var __phi385 int32
	_ = __phi385
	var v386 int32
	_ = v386
	var __phi386 int32
	_ = __phi386
	var v387 int32
	_ = v387
	var __phi387 int32
	_ = __phi387
	var v389 int32
	_ = v389
	var __phi389 int32
	_ = __phi389
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	if l0 != l1 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v18 = l1 - l0
	if int32(2) <= v18 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v24 = int32(base.Ui32(v18-int32(2)) >> (uint(int32(1)) % 32))
	v28 = v24
	goto L7
L5:
	;
	goto L6
L6:
	;
	if l1 != l2 {
		goto L44
	} else {
		goto L45
	}
L7:
	;
	if base.Ui32(v24) < base.Ui32(v28) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	if int32(0) < v28 {
		v28 = v28 - int32(1)
		goto L7
	} else {
		goto L43
	}
L10:
	;
	v42 = int32(1)
	v43 = v28 << (uint(v42) % 32)
	v45 = v43 | v42
	v46 = l0 + v45
	v48 = v43 + int32(2)
	if v18 <= v48 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v66 = l0 + v28
	v67 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
	if base.I32_extend8_s(v65) < v67 {
		goto L9
	} else {
		goto L24
	}
L12:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
	v60 = v46
	v61 = v45
	v65 = v50
	goto L11
L13:
	;
	goto L14
L14:
	;
	v53 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
	v54 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1, 1))))
	v55 = base.B2i32(v53 < v54)
	if v53 < v54 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v56 = v46 + int32(1)
	goto L17
L16:
	;
	v56 = v46
	goto L17
L17:
	;
	if v53 < v54 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v57 = v48
	goto L20
L19:
	;
	v57 = v45
	goto L20
L20:
	;
	if v54 < v53 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v59 = v53
	goto L23
L22:
	;
	v59 = v54
	goto L23
L23:
	;
	v60 = v56
	v61 = v57
	v65 = v59
	goto L11
L24:
	;
	__phi73 = v60
	__phi74 = v65
	__phi75 = v61
	__phi76 = v66
	v73 = __phi73
	v74 = __phi74
	v75 = __phi75
	v76 = __phi76
	goto L25
L25:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))) = uint8(v74)
	if v24 < v75 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))) = uint8(v67)
	goto L9
L27:
	;
	goto L26
L28:
	;
	v88 = int32(1)
	v89 = v75 << (uint(v88) % 32)
	v91 = v89 | v88
	v92 = l0 + v91
	v94 = v89 + int32(2)
	if v18 <= v94 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v67 <= base.I32_extend8_s(v111) {
		__phi73 = v106
		__phi74 = v111
		__phi75 = v107
		__phi76 = v73
		v73 = __phi73
		v74 = __phi74
		v75 = __phi75
		v76 = __phi76
		goto L25
	} else {
		goto L42
	}
L30:
	;
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
	v106 = v92
	v107 = v91
	v111 = v96
	goto L29
L31:
	;
	goto L32
L32:
	;
	v99 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
	v100 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 1, 1))))
	v101 = base.B2i32(v99 < v100)
	if v99 < v100 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v102 = v92 + int32(1)
	goto L35
L34:
	;
	v102 = v92
	goto L35
L35:
	;
	if v99 < v100 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v103 = v94
	goto L38
L37:
	;
	v103 = v91
	goto L38
L38:
	;
	if v100 < v99 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v105 = v99
	goto L41
L40:
	;
	v105 = v100
	goto L41
L41:
	;
	v106 = v102
	v107 = v103
	v111 = v105
	goto L29
L42:
	;
	goto L27
L43:
	;
	goto L8
L44:
	;
	v158 = int32(2)
	v159 = l0 + v158
	v160 = int32(1)
	v161 = l0 + v160
	v180 = l1
	goto L47
L45:
	;
	goto L46
L46:
	;
	if int32(2) <= v18 {
		goto L84
	} else {
		goto L85
	}
L47:
	;
	v182 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))))
	v183 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v183 <= v182 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	goto L46
L49:
	;
	v275 = v180 + int32(1)
	if v275 != l2 {
		v180 = v275
		goto L47
	} else {
		goto L83
	}
L50:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))) = uint8(v183)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v182)
	if v18 < int32(2) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v189 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))))
	if v18 == int32(2) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v202 = v189
	v203 = int32(1)
	v205 = v161
	goto L54
L53:
	;
	v195 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
	v196 = base.B2i32(v189 < v195)
	if v189 < v195 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	if v202 < v182 {
		goto L49
	} else {
		goto L64
	}
L55:
	;
	v197 = int32(2)
	goto L57
L56:
	;
	v197 = int32(1)
	goto L57
L57:
	;
	if v195 < v189 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v199 = v189
	goto L60
L59:
	;
	v199 = v195
	goto L60
L60:
	;
	if v189 < v195 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v200 = v159
	goto L63
L62:
	;
	v200 = v161
	goto L63
L63:
	;
	v202 = v199
	v203 = v197
	v205 = v200
	goto L54
L64:
	;
	__phi210 = v205
	__phi211 = v202
	__phi212 = v203
	__phi213 = l0
	v210 = __phi210
	v211 = __phi211
	v212 = __phi212
	v213 = __phi213
	goto L65
L65:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 1))) = uint8(v211)
	if int32(base.Ui32(v18-v158)>>(uint(v160)%32)) < v212 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))) = uint8(v182)
	goto L49
L67:
	;
	goto L66
L68:
	;
	v225 = int32(1)
	v226 = v212 << (uint(v225) % 32)
	v228 = v226 | v225
	v229 = l0 + v228
	v231 = v226 + int32(2)
	if v18 <= v231 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	if v182 <= base.I32_extend8_s(v248) {
		__phi210 = v243
		__phi211 = v248
		__phi212 = v244
		__phi213 = v210
		v210 = __phi210
		v211 = __phi211
		v212 = __phi212
		v213 = __phi213
		goto L65
	} else {
		goto L82
	}
L70:
	;
	v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 1))))
	v243 = v229
	v244 = v228
	v248 = v233
	goto L69
L71:
	;
	goto L72
L72:
	;
	v236 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 1))))
	v237 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 1, 1))))
	v238 = base.B2i32(v236 < v237)
	if v236 < v237 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v239 = v229 + int32(1)
	goto L75
L74:
	;
	v239 = v229
	goto L75
L75:
	;
	if v236 < v237 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v240 = v231
	goto L78
L77:
	;
	v240 = v228
	goto L78
L78:
	;
	if v237 < v236 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v242 = v236
	goto L81
L80:
	;
	v242 = v237
	goto L81
L81:
	;
	v243 = v239
	v244 = v240
	v248 = v242
	goto L69
L82:
	;
	goto L67
L83:
	;
	goto L48
L84:
	;
	v296 = l1
	v302 = v18
	goto L87
L85:
	;
	goto L86
L86:
	;
	goto L3
L87:
	;
	v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v321 = l0
	v322 = int32(0)
	goto L89
L88:
	;
	goto L86
L89:
	;
	v333 = int32(1)
	v334 = v322 << (uint(v333) % 32)
	v336 = v334 | v333
	v337 = v321 + v322
	v339 = v337 + v333
	v341 = v334 + int32(2)
	if v302 <= v341 {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	v363 = v296 - int32(1)
	if v363 == v353 {
		goto L106
	} else {
		goto L107
	}
L91:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 1))) = uint8(v359)
	if v354 <= int32(base.Ui32(v302-int32(2))>>(uint(int32(1))%32)) {
		v321 = v353
		v322 = v354
		goto L89
	} else {
		goto L104
	}
L92:
	;
	v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 1))))
	v353 = v339
	v354 = v336
	v359 = v343
	goto L91
L93:
	;
	goto L94
L94:
	;
	v344 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 1))))
	v346 = v337 + int32(2)
	v347 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 1))))
	v348 = base.B2i32(v344 < v347)
	if v344 < v347 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v349 = v341
	goto L97
L96:
	;
	v349 = v336
	goto L97
L97:
	;
	if v344 < v347 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v350 = v346
	goto L100
L99:
	;
	v350 = v339
	goto L100
L100:
	;
	if v347 < v344 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v352 = v344
	goto L103
L102:
	;
	v352 = v347
	goto L103
L103:
	;
	v353 = v350
	v354 = v349
	v359 = v352
	goto L91
L104:
	;
	goto L90
L105:
	;
	if int32(2) < v302 {
		v296 = v363
		v302 = v302 - int32(1)
		goto L87
	} else {
		goto L116
	}
L106:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 1))) = uint8(v315)
	goto L105
L107:
	;
	goto L108
L108:
	;
	v366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 1))) = uint8(v366)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 1))) = uint8(v315)
	v371 = v353 - l0 + int32(1)
	if v371 < int32(2) {
		goto L105
	} else {
		goto L109
	}
L109:
	;
	v377 = int32(base.Ui32(v371-int32(2)) >> (uint(int32(1)) % 32))
	v378 = l0 + v377
	v379 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 1))))
	v380 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 1))))
	if v380 <= v379 {
		goto L105
	} else {
		goto L110
	}
L110:
	;
	__phi385 = v353
	__phi386 = v378
	__phi387 = v377
	__phi389 = v379
	v385 = __phi385
	v386 = __phi386
	v387 = __phi387
	v389 = __phi389
	goto L111
L111:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 1))) = uint8(v389)
	if v387 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 1))) = uint8(v380)
	goto L105
L113:
	;
	goto L112
L114:
	;
	v401 = int32(1)
	v404 = int32(base.Ui32(v387-v401) >> (uint(v401) % 32))
	v405 = l0 + v404
	v406 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 0, 1))))
	if v406 < v380 {
		__phi385 = v386
		__phi386 = v405
		__phi387 = v404
		__phi389 = v406
		v385 = __phi385
		v386 = __phi386
		v387 = __phi387
		v389 = __phi389
		goto L111
	} else {
		goto L115
	}
L115:
	;
	goto L113
L116:
	;
	goto L88
}
func F__ZNSt3__219__partial_sort_implB8ne200100INS_17_ClassicAlgPolicyERNS_6ranges4lessEPjS5_EET1_S6_S6_T2_OT0_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var __phi82 int32
	_ = __phi82
	var v83 int32
	_ = v83
	var __phi83 int32
	_ = __phi83
	var v84 int32
	_ = v84
	var __phi84 int32
	_ = __phi84
	var v85 int32
	_ = v85
	var __phi85 int32
	_ = __phi85
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v213 int32
	_ = v213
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
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var __phi228 int32
	_ = __phi228
	var v229 int32
	_ = v229
	var __phi229 int32
	_ = __phi229
	var v230 int32
	_ = v230
	var __phi230 int32
	_ = __phi230
	var v231 int32
	_ = v231
	var __phi231 int32
	_ = __phi231
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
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
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v298 int32
	_ = v298
	var v321 int32
	_ = v321
	var v327 int32
	_ = v327
	var v342 int32
	_ = v342
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v390 int32
	_ = v390
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v420 int32
	_ = v420
	var __phi420 int32
	_ = __phi420
	var v421 int32
	_ = v421
	var __phi421 int32
	_ = __phi421
	var v422 int32
	_ = v422
	var __phi422 int32
	_ = __phi422
	var v424 int32
	_ = v424
	var __phi424 int32
	_ = __phi424
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	if l0 != l1 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v20 = l1 - l0
	v21 = int32(2)
	v22 = v20 >> (uint(v21) % 32)
	if v21 <= v22 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v28 = int32(base.Ui32(v22-int32(2)) >> (uint(int32(1)) % 32))
	v32 = v28
	goto L7
L5:
	;
	goto L6
L6:
	;
	if l1 != l2 {
		goto L44
	} else {
		goto L45
	}
L7:
	;
	if base.Ui32(v28) < base.Ui32(v32) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	if int32(0) < v32 {
		v32 = v32 - int32(1)
		goto L7
	} else {
		goto L43
	}
L10:
	;
	v48 = int32(2)
	v50 = l0 + v32<<(uint(v48)%32)
	v51 = int32(1)
	v52 = v32 << (uint(v51) % 32)
	v54 = v52 | v51
	v57 = l0 + v54<<(uint(v48)%32)
	v59 = v52 + v48
	if v22 <= v59 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	if base.Ui32(v76) < base.Ui32(v77) {
		goto L9
	} else {
		goto L24
	}
L12:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v71 = v57
	v72 = v54
	v76 = v61
	goto L11
L13:
	;
	goto L14
L14:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
	v66 = base.B2i32(base.Ui32(v64) < base.Ui32(v65))
	if base.Ui32(v64) < base.Ui32(v65) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v67 = v57 + int32(4)
	goto L17
L16:
	;
	v67 = v57
	goto L17
L17:
	;
	if base.Ui32(v64) < base.Ui32(v65) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v68 = v59
	goto L20
L19:
	;
	v68 = v54
	goto L20
L20:
	;
	if base.Ui32(v65) < base.Ui32(v64) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v70 = v64
	goto L23
L22:
	;
	v70 = v65
	goto L23
L23:
	;
	v71 = v67
	v72 = v68
	v76 = v70
	goto L11
L24:
	;
	__phi82 = v71
	__phi83 = v76
	__phi84 = v72
	__phi85 = v50
	v82 = __phi82
	v83 = __phi83
	v84 = __phi84
	v85 = __phi85
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = v83
	if v28 < v84 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = v77
	goto L9
L27:
	;
	goto L26
L28:
	;
	v99 = int32(1)
	v100 = v84 << (uint(v99) % 32)
	v102 = v100 | v99
	v103 = int32(2)
	v105 = l0 + v102<<(uint(v103)%32)
	v107 = v100 + v103
	if v22 <= v107 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if base.Ui32(v77) <= base.Ui32(v124) {
		__phi82 = v119
		__phi83 = v124
		__phi84 = v120
		__phi85 = v82
		v82 = __phi82
		v83 = __phi83
		v84 = __phi84
		v85 = __phi85
		goto L25
	} else {
		goto L42
	}
L30:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	v119 = v105
	v120 = v102
	v124 = v109
	goto L29
L31:
	;
	goto L32
L32:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4)))
	v114 = base.B2i32(base.Ui32(v112) < base.Ui32(v113))
	if base.Ui32(v112) < base.Ui32(v113) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v115 = v105 + int32(4)
	goto L35
L34:
	;
	v115 = v105
	goto L35
L35:
	;
	if base.Ui32(v112) < base.Ui32(v113) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v116 = v107
	goto L38
L37:
	;
	v116 = v102
	goto L38
L38:
	;
	if base.Ui32(v113) < base.Ui32(v112) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v118 = v112
	goto L41
L40:
	;
	v118 = v113
	goto L41
L41:
	;
	v119 = v115
	v120 = v116
	v124 = v118
	goto L29
L42:
	;
	goto L27
L43:
	;
	goto L8
L44:
	;
	v175 = l0 + int32(8)
	v177 = l0 + int32(4)
	v178 = int32(2)
	v198 = l1
	goto L47
L45:
	;
	goto L46
L46:
	;
	if int32(2) <= v22 {
		goto L84
	} else {
		goto L85
	}
L47:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if base.Ui32(v203) <= base.Ui32(v202) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	goto L46
L49:
	;
	v298 = v198 + int32(4)
	if v298 != l2 {
		v198 = v298
		goto L47
	} else {
		goto L83
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4))) = v203
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v202
	if v22 < v178 {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
	if v20 == int32(8) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v220 = v207
	v221 = int32(1)
	v223 = v177
	goto L54
L53:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4)))
	v214 = base.B2i32(base.Ui32(v207) < base.Ui32(v213))
	if base.Ui32(v207) < base.Ui32(v213) {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	if base.Ui32(v220) < base.Ui32(v202) {
		goto L49
	} else {
		goto L64
	}
L55:
	;
	v215 = int32(2)
	goto L57
L56:
	;
	v215 = int32(1)
	goto L57
L57:
	;
	if base.Ui32(v213) < base.Ui32(v207) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v217 = v207
	goto L60
L59:
	;
	v217 = v213
	goto L60
L60:
	;
	if base.Ui32(v207) < base.Ui32(v213) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v218 = v175
	goto L63
L62:
	;
	v218 = v177
	goto L63
L63:
	;
	v220 = v217
	v221 = v215
	v223 = v218
	goto L54
L64:
	;
	__phi228 = v223
	__phi229 = v220
	__phi230 = v221
	__phi231 = l0
	v228 = __phi228
	v229 = __phi229
	v230 = __phi230
	v231 = __phi231
	goto L65
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4))) = v229
	if int32(base.Ui32(v22-v178)>>(uint(int32(1))%32)) < v230 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4))) = v202
	goto L49
L67:
	;
	goto L66
L68:
	;
	v245 = int32(1)
	v246 = v230 << (uint(v245) % 32)
	v248 = v246 | v245
	v249 = int32(2)
	v251 = l0 + v248<<(uint(v249)%32)
	v253 = v246 + v249
	if v22 <= v253 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	if base.Ui32(v202) <= base.Ui32(v270) {
		__phi228 = v265
		__phi229 = v270
		__phi230 = v266
		__phi231 = v228
		v228 = __phi228
		v229 = __phi229
		v230 = __phi230
		v231 = __phi231
		goto L65
	} else {
		goto L82
	}
L70:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4)))
	v265 = v251
	v266 = v248
	v270 = v255
	goto L69
L71:
	;
	goto L72
L72:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 4, 4)))
	v260 = base.B2i32(base.Ui32(v258) < base.Ui32(v259))
	if base.Ui32(v258) < base.Ui32(v259) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v261 = v251 + int32(4)
	goto L75
L74:
	;
	v261 = v251
	goto L75
L75:
	;
	if base.Ui32(v258) < base.Ui32(v259) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v262 = v253
	goto L78
L77:
	;
	v262 = v248
	goto L78
L78:
	;
	if base.Ui32(v259) < base.Ui32(v258) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v264 = v258
	goto L81
L80:
	;
	v264 = v259
	goto L81
L81:
	;
	v265 = v261
	v266 = v262
	v270 = v264
	goto L69
L82:
	;
	goto L67
L83:
	;
	goto L48
L84:
	;
	v321 = l1
	v327 = v22
	goto L87
L85:
	;
	goto L86
L86:
	;
	goto L3
L87:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v348 = l0
	v349 = int32(0)
	goto L89
L88:
	;
	goto L86
L89:
	;
	v362 = int32(1)
	v363 = v349 << (uint(v362) % 32)
	v365 = v363 | v362
	v366 = int32(2)
	v368 = v348 + v349<<(uint(v366)%32)
	v370 = v368 + int32(4)
	v372 = v363 + v366
	if v327 <= v372 {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	v394 = v321 - int32(4)
	if v394 == v384 {
		goto L106
	} else {
		goto L107
	}
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 4))) = v390
	if v385 <= int32(base.Ui32(v327-int32(2))>>(uint(int32(1))%32)) {
		v348 = v384
		v349 = v385
		goto L89
	} else {
		goto L104
	}
L92:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 4)))
	v384 = v370
	v385 = v365
	v390 = v374
	goto L91
L93:
	;
	goto L94
L94:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 4)))
	v377 = v368 + int32(8)
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 4)))
	v379 = base.B2i32(base.Ui32(v375) < base.Ui32(v378))
	if base.Ui32(v375) < base.Ui32(v378) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v380 = v372
	goto L97
L96:
	;
	v380 = v365
	goto L97
L97:
	;
	if base.Ui32(v375) < base.Ui32(v378) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v381 = v377
	goto L100
L99:
	;
	v381 = v370
	goto L100
L100:
	;
	if base.Ui32(v378) < base.Ui32(v375) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v383 = v375
	goto L103
L102:
	;
	v383 = v378
	goto L103
L103:
	;
	v384 = v381
	v385 = v380
	v390 = v383
	goto L91
L104:
	;
	goto L90
L105:
	;
	if int32(2) < v327 {
		v321 = v394
		v327 = v327 - int32(1)
		goto L87
	} else {
		goto L116
	}
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4))) = v342
	goto L105
L107:
	;
	goto L108
L108:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4))) = v397
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4))) = v342
	v403 = int32(2)
	v404 = (v384 - l0 + int32(4)) >> (uint(v403) % 32)
	if v404 < v403 {
		goto L105
	} else {
		goto L109
	}
L109:
	;
	v407 = int32(2)
	v410 = int32(base.Ui32(v404-v407) >> (uint(int32(1)) % 32))
	v413 = l0 + v410<<(uint(v407)%32)
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 4)))
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4)))
	if base.Ui32(v415) <= base.Ui32(v414) {
		goto L105
	} else {
		goto L110
	}
L110:
	;
	__phi420 = v384
	__phi421 = v413
	__phi422 = v410
	__phi424 = v414
	v420 = __phi420
	v421 = __phi421
	v422 = __phi422
	v424 = __phi424
	goto L111
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 0, 4))) = v424
	if v422 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 4))) = v415
	goto L105
L113:
	;
	goto L112
L114:
	;
	v438 = int32(1)
	v441 = int32(base.Ui32(v422-v438) >> (uint(v438) % 32))
	v444 = l0 + v441<<(uint(int32(2))%32)
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4)))
	if base.Ui32(v445) < base.Ui32(v415) {
		__phi420 = v421
		__phi421 = v444
		__phi422 = v441
		__phi424 = v445
		v420 = __phi420
		v421 = __phi421
		v422 = __phi422
		v424 = __phi424
		goto L111
	} else {
		goto L115
	}
L115:
	;
	goto L113
L116:
	;
	goto L88
}

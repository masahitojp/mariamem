package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZNSt3__219__partial_sort_implB8ne200100INS_17_ClassicAlgPolicyERNS_6ranges4lessEPwS5_EET1_S6_S6_T2_OT0_(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	if v76 < v77 {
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
	v66 = base.B2i32(v64 < v65)
	if v64 < v65 {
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
	if v64 < v65 {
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
	if v65 < v64 {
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
	if v77 <= v124 {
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
	v114 = base.B2i32(v112 < v113)
	if v112 < v113 {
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
	if v112 < v113 {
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
	if v113 < v112 {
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
	if v203 <= v202 {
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
	v214 = base.B2i32(v207 < v213)
	if v207 < v213 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	if v220 < v202 {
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
	if v213 < v207 {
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
	if v207 < v213 {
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
	if v202 <= v270 {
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
	v260 = base.B2i32(v258 < v259)
	if v258 < v259 {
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
	if v258 < v259 {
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
	if v259 < v258 {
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
	v379 = base.B2i32(v375 < v378)
	if v375 < v378 {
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
	if v375 < v378 {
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
	if v378 < v375 {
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
	if v415 <= v414 {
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
	if v445 < v415 {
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
func F__ZNSt3__219__shared_weak_count4lockEv(m *base.Module, l0 int32) int32 {
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	v5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(m.M, base.AtomicEA(m, l0, int32(4), 4)))))
	if v5 != int32(-1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v9 = v5
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v14 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v9, v9+int32(1))
	if v9 == v14 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return l0
L7:
	;
	goto L8
L8:
	;
	if v14 != int32(-1) {
		v9 = v14
		goto L4
	} else {
		goto L9
	}
L9:
	;
	goto L5
}

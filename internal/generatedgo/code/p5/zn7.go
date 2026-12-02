package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN7Manager12cancelLockedEi(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int64
	_ = v116
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int64
	_ = v128
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
	if v4 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	F__ZN7Session7closeIOEi(m, v4, l1)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	if v11 != 0 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	return
L5:
	;
	F__ZN7Manager12scheduleKillERKNSt3__210shared_ptrI7SessionEE(m, l0, l0+int32(216))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	goto L3
L7:
	;
	F__ZN7Session7closeIOEi(m, v11, l1)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L4
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v18 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	F__ZN7Manager12scheduleKillERKNSt3__210shared_ptrI7SessionEE(m, l0, l0+int32(224))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L4
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	F__ZN7Session7closeIOEi(m, v18, l1)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L4
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
	if v25 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	F__ZN7Manager12scheduleKillERKNSt3__210shared_ptrI7SessionEE(m, l0, l0+int32(232))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L4
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	F__ZN7Session7closeIOEi(m, v25, l1)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L4
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
	if v32 != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	F__ZN7Manager12scheduleKillERKNSt3__210shared_ptrI7SessionEE(m, l0, l0+int32(240))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L4
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	F__ZN7Session7closeIOEi(m, v32, l1)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L4
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	if v39 != 0 {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	F__ZN7Manager12scheduleKillERKNSt3__210shared_ptrI7SessionEE(m, l0, l0+int32(248))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L4
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	F__ZN7Session7closeIOEi(m, v39, l1)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L4
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	if v46 != 0 {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	F__ZN7Manager12scheduleKillERKNSt3__210shared_ptrI7SessionEE(m, l0, l0+int32(256))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L4
	} else {
		goto L31
	}
L31:
	;
	goto L29
L32:
	;
	F__ZN7Session7closeIOEi(m, v46, l1)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L4
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4)))
	if v53 != 0 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	F__ZN7Manager12scheduleKillERKNSt3__210shared_ptrI7SessionEE(m, l0, l0+int32(264))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L4
	} else {
		goto L36
	}
L36:
	;
	goto L34
L37:
	;
	F__ZN7Session7closeIOEi(m, v53, l1)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L4
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	if v60 != 0 {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	F__ZN7Manager12scheduleKillERKNSt3__210shared_ptrI7SessionEE(m, l0, l0+int32(272))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L4
	} else {
		goto L41
	}
L41:
	;
	goto L39
L42:
	;
	F__ZN7Session7closeIOEi(m, v60, l1)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L4
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4)))
	if v67 != 0 {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	F__ZN7Manager12scheduleKillERKNSt3__210shared_ptrI7SessionEE(m, l0, l0+int32(280))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L4
	} else {
		goto L46
	}
L46:
	;
	goto L44
L47:
	;
	F__ZN7Session7closeIOEi(m, v67, l1)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L4
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4)))
	if v74 != 0 {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	F__ZN7Manager12scheduleKillERKNSt3__210shared_ptrI7SessionEE(m, l0, l0+int32(288))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L4
	} else {
		goto L51
	}
L51:
	;
	goto L49
L52:
	;
	F__ZN7Session7closeIOEi(m, v74, l1)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L4
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4)))
	if v81 != 0 {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	F__ZN7Manager12scheduleKillERKNSt3__210shared_ptrI7SessionEE(m, l0, l0+int32(296))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L4
	} else {
		goto L56
	}
L56:
	;
	goto L54
L57:
	;
	F__ZN7Session7closeIOEi(m, v81, l1)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L4
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4)))
	if v88 != 0 {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	F__ZN7Manager12scheduleKillERKNSt3__210shared_ptrI7SessionEE(m, l0, l0+int32(304))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L4
	} else {
		goto L61
	}
L61:
	;
	goto L59
L62:
	;
	F__ZN7Session7closeIOEi(m, v88, l1)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L4
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	if v95 != 0 {
		goto L67
	} else {
		goto L68
	}
L65:
	;
	F__ZN7Manager12scheduleKillERKNSt3__210shared_ptrI7SessionEE(m, l0, l0+int32(312))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L4
	} else {
		goto L66
	}
L66:
	;
	goto L64
L67:
	;
	F__ZN7Session7closeIOEi(m, v95, l1)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L4
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	if v102 != 0 {
		goto L72
	} else {
		goto L73
	}
L70:
	;
	F__ZN7Manager12scheduleKillERKNSt3__210shared_ptrI7SessionEE(m, l0, l0+int32(320))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L4
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	F__ZN7Session7closeIOEi(m, v102, l1)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L4
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	if v109 != 0 {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	F__ZN7Manager12scheduleKillERKNSt3__210shared_ptrI7SessionEE(m, l0, l0+int32(328))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L4
	} else {
		goto L76
	}
L76:
	;
	goto L74
L77:
	;
	F__ZN7Session7closeIOEi(m, v109, l1)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L4
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 8))) = v116 + int64(1)
	F__ZNSt3__218condition_variable10notify_allEv(m, l0+int32(72))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L4
	} else {
		goto L82
	}
L80:
	;
	F__ZN7Manager12scheduleKillERKNSt3__210shared_ptrI7SessionEE(m, l0, l0+int32(336))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L4
	} else {
		goto L81
	}
L81:
	;
	goto L79
L82:
	;
	v125 = l0 + int32(24)
	F__ZNSt3__25mutex4lockEv(m, v125)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L4
	} else {
		goto L83
	}
L83:
	;
	v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 8))) = v128 + int64(1)
	F__ZNSt3__218condition_variable10notify_oneEv(m, l0+int32(120))
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L4
	} else {
		goto L84
	}
L84:
	;
	F__ZNSt3__25mutex6unlockEv(m, v125)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L4
	} else {
		goto L85
	}
L85:
	;
	return
}
func F__ZN7Manager4emitE5Frame(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int64
	_ = v28
	var v29 int32
	_ = v29
	var v34 int64
	_ = v34
	var v36 int32
	_ = v36
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v41, v41__h uint64
	_, _ = v41, v41__h
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v62 int64
	_ = v62
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v74 int64
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v87 int64
	_ = v87
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v102 int64
	_ = v102
	var v103 int64
	_ = v103
	var v105 int64
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v206 int64
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v220 int32
	_ = v220
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236, v236__h uint64
	_, _ = v236, v236__h
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v263 int64
	_ = v263
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v285 int32
	_ = v285
	var v286 int64
	_ = v286
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v299 int64
	_ = v299
	var v317 int32
	_ = v317
	var v318 int64
	_ = v318
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v356 int32
	_ = v356
	var v376 int32
	_ = v376
	var v392 int32
	_ = v392
	var v393 int64
	_ = v393
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v423 int32
	_ = v423
	var v429 int32
	_ = v429
	var v430 int64
	_ = v430
	var v432 int32
	_ = v432
	var v433, v433__h uint64
	_, _ = v433, v433__h
	var v436 int32
	_ = v436
	var v437, v437__h uint64
	_, _ = v437, v437__h
	var v442 int64
	_ = v442
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v454 int32
	_ = v454
	var v473 int64
	_ = v473
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	v16 = m.G0
	v18 = l0 + int32(24)
	F__ZNSt3__25mutex4lockEv(m, v18)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	goto L5
L3:
	;
	v473 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 8))) = v473 + int64(1)
	F__ZNSt3__218condition_variable10notify_oneEv(m, l0+int32(120))
	mBase = m.M
	v480 = m.ExcPending
	if v480 != 0 {
		goto L1
	} else {
		goto L106
	}
L4:
	;
	v418 = int32(73)
	v419 = base.I32_div_u_s(v406, v418)
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405+v419<<(uint(int32(2))%32))), 0, 4)))
	v429 = v423 + (v406-v419*v418)*int32(56)
	v430 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 32, 8))) = v430
	v432 = int32(16)
	v436 = int32(0)
	base.Simd_p_fx42(m, l1, v429)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 48, 4))) = v436
	v442 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 40, 8))) = v442
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 40, 4))) = v444
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 44, 4))) = v446
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 48, 4))) = v448
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v436
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8))) = v442
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4))) = v454 + int32(1)
	goto L3
L5:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v22 == int32(105) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4)))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 476, 4)))
	v405 = v402
	v406 = v399 + v400
	goto L4
L7:
	;
	v392 = int32(m.ExcTag)
	v393 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	F__ZNSt3__25mutex6unlockEv(m, v18)
	mBase = m.M
	v397 = m.ExcPending
	if v397 != 0 {
		goto L1
	} else {
		goto L105
	}
L8:
	;
	v26 = F__Znwm(m, int32(56))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L7
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v81 = v76 + (v77 - v21) + int32(33)
	if base.Ui32(int32(65537)) <= base.Ui32(v81) {
		goto L24
	} else {
		goto L25
	}
L11:
	;
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 8)))
	v29 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v29
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 4))) = v21
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 8))) = v34
	v36 = int32(16)
	base.Simd_p_fx42(m, l1, v26)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 44, 8))) = v28
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 4))) = v26
	if v45 == v29 {
		goto L3
	} else {
		goto L12
	}
L12:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 40, 4)))
	if v49 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 44, 4))) = v49
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 48, 4)))
	if v49 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	goto L15
L15:
	;
	if v45 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L16:
	;
	goto L15
L17:
	;
	F_dlfree(m, v49)
	mBase = m.M
	goto L16
L18:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v55 == int32(0) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v59 = F_malloc_usable_size(m, v49)
	mBase = m.M
	v62 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v59))
	goto L17
L20:
	;
	goto L3
L21:
	;
	F_dlfree(m, v45)
	mBase = m.M
	goto L20
L22:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v67 == int32(0) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v71 = F_malloc_usable_size(m, v45)
	mBase = m.M
	v74 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v71))
	goto L21
L24:
	;
	v84 = int32(1)
	base.AtomicStore32_8(m, l0, int32(528), v84)
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 8))) = v87 + int64(1)
	F__ZNSt3__218condition_variable10notify_oneEv(m, l0+int32(120))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L7
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4))) = v81
	v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 8)))
	v103 = base.I64_extend_i32_u(v81)
	if base.Ui64(v103) < base.Ui64(v102) {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	F__ZNSt3__25mutex6unlockEv(m, v18)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L7
	} else {
		goto L28
	}
L28:
	;
	F__ZNSt3__218condition_variable10notify_allEv(m, l0+int32(72))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L7
	} else {
		goto L29
	}
L29:
	;
	return
L30:
	;
	v105 = v102
	goto L32
L31:
	;
	v105 = v103
	goto L32
L32:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 8))) = v105
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 476, 4)))
	if v108 != v107 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v118 = (v107-v108)>>(uint(int32(2))%32)*int32(73) - int32(1)
	goto L35
L34:
	;
	v118 = int32(0)
	goto L35
L35:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
	v121 = v119 + v120
	if v118 != v121 {
		v405 = v108
		v406 = v121
		goto L4
	} else {
		goto L36
	}
L36:
	;
	v123 = m.G0
	v125 = v123 - int32(32)
	m.G0 = v125
	v128 = l0 + int32(472)
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 16, 4)))
	if base.Ui32(int32(73)) <= base.Ui32(v129) {
		goto L41
	} else {
		goto L42
	}
L37:
	;
	goto L6
L38:
	;
	F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
	mBase = m.M
	v376 = m.ExcPending
	if v376 != 0 {
		goto L7
	} else {
		goto L104
	}
L39:
	;
	m.G0 = v125 + int32(32)
	goto L37
L40:
	;
	F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEENS_9allocatorIS4_EEE12emplace_backIJS4_EEEvDpOT_(m, v128, v125)
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L7
	} else {
		goto L103
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 16, 4))) = v129 - int32(73)
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 4, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 4, 4))) = v135 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v136
	goto L40
L42:
	;
	goto L43
L43:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 8, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 4, 4)))
	v143 = v141 - v142
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 12, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v146 = v144 - v145
	if base.Ui32(v143) < base.Ui32(v146) {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v338 = F__Znwm(m, int32(4088))
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L7
	} else {
		goto L101
	}
L45:
	;
	if v144 == v141 {
		goto L44
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 4))) = v128
	v156 = int32(1)
	if v144 == v145 {
		goto L51
	} else {
		goto L52
	}
L48:
	;
	v150 = F__Znwm(m, int32(4088))
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L7
	} else {
		goto L49
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v150
	F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEENS_9allocatorIS4_EEE12emplace_backIJS4_EEEvDpOT_(m, v128, v125)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L7
	} else {
		goto L50
	}
L50:
	;
	goto L39
L51:
	;
	v160 = v156
	goto L53
L52:
	;
	v160 = v146 >> (uint(v156) % 32)
	goto L53
L53:
	;
	if base.Ui32(int32(1073741824)) <= base.Ui32(v160) {
		goto L38
	} else {
		goto L54
	}
L54:
	;
	v164 = v160 << (uint(int32(2)) % 32)
	v165 = F__Znwm(m, v164)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L7
	} else {
		goto L55
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v165
	v168 = v143 + v165
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 8, 4))) = v168
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 12, 4))) = v165 + v164
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 4, 4))) = v168
	goto L56
L56:
	;
	v174 = F__Znwm(m, int32(4088))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v317 = int32(m.ExcTag)
	v318 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v125
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 4, 4)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 8, 4)))
	if v323 != v324 {
		goto L95
	} else {
		goto L96
	}
L59:
	;
	goto L60
L60:
	;
	if v143 != v164 {
		v209 = v141
		v210 = v168
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v285 = int32(m.ExcTag)
	v286 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v125
	if v274 != 0 {
		goto L87
	} else {
		goto L88
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4))) = v174
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 8, 4))) = v210 + int32(4)
	v220 = v209
	goto L73
L64:
	;
	if v141 != v142 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v178 = int32(2)
	v183 = base.I32_div_s(v143>>(uint(v178)%32)+int32(1), int32(-2))
	v186 = v168 + v183<<(uint(v178)%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 4, 4))) = v186
	v209 = v141
	v210 = v186
	goto L63
L66:
	;
	goto L67
L67:
	;
	v189 = F__Znwm(m, int32(4))
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		v274 = v174
		goto L62
	} else {
		goto L68
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 4, 4))) = v189
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v189
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 12, 4))) = v189 + int32(4)
	if v165 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 8, 4)))
	v209 = v208
	v210 = v189
	goto L63
L70:
	;
	F_dlfree(m, v165)
	mBase = m.M
	goto L69
L71:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v199 == int32(0) {
		goto L70
	} else {
		goto L72
	}
L72:
	;
	v203 = F_malloc_usable_size(m, v165)
	mBase = m.M
	v206 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v203))
	goto L70
L73:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 4, 4)))
	if v230 == v220 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 12, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 8, 4)))
	v235 = int32(0)
	base.Simd_p_fx0(m, v125, v128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 4, 4))) = v230
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 8, 4))) = v234
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v233
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 12, 4))) = v232
	if v220 != v234 {
		goto L78
	} else {
		goto L79
	}
L76:
	;
	goto L77
L77:
	;
	v267 = v220 - int32(4)
	F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEERNS_9allocatorIS4_EEE13emplace_frontIJRS4_EEEvDpOT_(m, v125, v267)
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		v274 = int32(0)
		goto L62
	} else {
		goto L86
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 8, 4))) = v234 + (v220-v234+int32(3))&int32(-4)
	goto L80
L79:
	;
	goto L80
L80:
	;
	if v233 == int32(0) {
		goto L39
	} else {
		goto L81
	}
L81:
	;
	if v233 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	goto L39
L83:
	;
	F_dlfree(m, v233)
	mBase = m.M
	goto L82
L84:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v256 == int32(0) {
		goto L83
	} else {
		goto L85
	}
L85:
	;
	v260 = F_malloc_usable_size(m, v233)
	mBase = m.M
	v263 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v260))
	goto L83
L86:
	;
	v220 = v267
	goto L73
L87:
	;
	if v274 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L88:
	;
	goto L89
L89:
	;
	{
		m.ExcTag = uint32(v285)
		m.ExcVals[0] = uint64(v286)
		m.ExcPending = 1
	}
	goto L58
L90:
	;
	goto L89
L91:
	;
	F_dlfree(m, v274)
	mBase = m.M
	goto L90
L92:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v292 == int32(0) {
		goto L91
	} else {
		goto L93
	}
L93:
	;
	v296 = F_malloc_usable_size(m, v274)
	mBase = m.M
	v299 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v296))
	goto L91
L94:
	;
	{
		m.ExcTag = uint32(v317)
		m.ExcVals[0] = uint64(v318)
		m.ExcPending = 1
	}
	goto L7
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 8, 4))) = v324 + (v323-v324+int32(3))&int32(-4)
	goto L97
L96:
	;
	goto L97
L97:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	if v333 != 0 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 12, 4)))
	F___wrap_free(m, v333)
	mBase = m.M
	goto L100
L99:
	;
	goto L100
L100:
	;
	goto L94
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v338
	F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEERNS_9allocatorIS4_EEE13emplace_frontIJRS4_EEEvDpOT_(m, v128, v125)
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L7
	} else {
		goto L102
	}
L102:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 4, 4)))
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 4, 4))) = v343 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v344
	goto L40
L103:
	;
	goto L39
L104:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L105:
	;
	{
		m.ExcTag = uint32(v392)
		m.ExcVals[0] = uint64(v393)
		m.ExcPending = 1
	}
	goto L1
L106:
	;
	F__ZNSt3__25mutex6unlockEv(m, v18)
	mBase = m.M
	v482 = m.ExcPending
	if v482 != 0 {
		goto L1
	} else {
		goto L107
	}
L107:
	;
	return
}
func F__ZN7Manager6readCbEPvPhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v138 int64
	_ = v138
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v161 int32
	_ = v161
	var v163 int64
	_ = v163
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v191 int32
	_ = v191
	var v192 int64
	_ = v192
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v202 int64
	_ = v202
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	v8 = m.G0
	v9 = int32(16)
	v10 = v8 - v9
	m.G0 = v10
	v12 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 1))) = uint8(v12)
	v15 = l0 + v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v15
	F__ZNSt3__25mutex4lockEv(m, v15)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 217, 1))))
	if v21 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L4:
	;
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 1))))
	if v219 == int32(1) {
		goto L75
	} else {
		goto L76
	}
L5:
	;
	v217 = int32(-1)
	goto L4
L6:
	;
	goto L7
L7:
	;
	goto L9
L8:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v42 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L9:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 1))))
	if v32 != 0 {
		goto L8
	} else {
		goto L11
	}
L10:
	;
	v217 = int32(-1)
	goto L4
L11:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v33 != 0 {
		goto L8
	} else {
		goto L12
	}
L12:
	;
	F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE(m, l0-int32(-64), v10+int32(8))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 217, 1))))
	if v38 == int32(0) {
		goto L9
	} else {
		goto L14
	}
L14:
	;
	goto L10
L15:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 1))))
	if v45 != 0 {
		v217 = int32(0)
		goto L4
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	goto L19
L18:
	;
	goto L17
L19:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 218, 1))))
	if v46 == int32(1) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	v202 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 624, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 624, 8))) = v202 + int64(1)
	F__ZNSt3__218condition_variable10notify_oneEv(m, v179+int32(120))
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L1
	} else {
		goto L73
	}
L21:
	;
	v191 = int32(m.ExcTag)
	v192 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 1))))
	if v195 == int32(1) {
		goto L69
	} else {
		goto L70
	}
L22:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 1))))
	if v49 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	v88 = v42
	goto L24
L24:
	;
	if base.Ui32(v88) < base.Ui32(l2) {
		goto L44
	} else {
		goto L45
	}
L25:
	;
	F__ZNSt3__220__throw_system_errorEiPKc(m, int32(63), int32(8688355))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L21
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	F__ZNSt3__25mutex6unlockEv(m, v56)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L21
	} else {
		goto L29
	}
L28:
	;
	goto L3
L29:
	;
	v59 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 1))) = uint8(v59)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v62 = F__ZN7Manager5admitEP7Session(m, v61, l0)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L21
	} else {
		goto L30
	}
L30:
	;
	if v62 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v217 = int32(-1)
	goto L4
L32:
	;
	goto L33
L33:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	if v67 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	F__ZNSt3__220__throw_system_errorEiPKc(m, int32(63), int32(8419248))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L21
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 1))))
	if v74 == int32(1) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	goto L3
L38:
	;
	F__ZNSt3__220__throw_system_errorEiPKc(m, int32(16), int32(8688229))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L21
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	F__ZNSt3__25mutex4lockEv(m, v67)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L21
	} else {
		goto L42
	}
L41:
	;
	goto L3
L42:
	;
	v83 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 1))) = uint8(v83)
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 217, 1))))
	if v86 != 0 {
		v217 = int32(-1)
		goto L4
	} else {
		goto L43
	}
L43:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v88 = v87
	goto L24
L44:
	;
	v92 = v88
	goto L46
L45:
	;
	v92 = l2
	goto L46
L46:
	;
	if base.Ui32(int32(4096)) < base.Ui32(v92) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v95 = int32(4096)
	goto L49
L48:
	;
	v95 = v92
	goto L49
L49:
	;
	if v95 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v99 = l1
	v100 = v97
	v101 = v96
	v104 = v95
	goto L53
L51:
	;
	goto L52
L52:
	;
	v161 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 1))) = uint8(v161)
	v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 8))) = v163 + base.I64_extend_i32_u(v95)
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 1))))
	if v167 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L53:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(base.Ui32(v101)>>(uint(int32(10))%32))&int32(4194300))), 0, 4)))
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v101&int32(4095))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))) = uint8(v114)
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v117 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v116 - v117
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v122 = v120 + v117
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v122
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	if base.Ui32(int32(8192)) <= base.Ui32(v122) {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	goto L52
L55:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	if v127 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	v148 = v124
	v149 = v122
	goto L57
L57:
	;
	v150 = int32(1)
	v153 = v104 - v150
	if v153 != 0 {
		v99 = v99 + v150
		v100 = v148
		v101 = v149
		v104 = v153
		goto L53
	} else {
		goto L62
	}
L58:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v142 = v140 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v142
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v146 = v144 - int32(4096)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v146
	v148 = v142
	v149 = v146
	goto L57
L59:
	;
	F_dlfree(m, v127)
	mBase = m.M
	goto L58
L60:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v131 == int32(0) {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v135 = F_malloc_usable_size(m, v127)
	mBase = m.M
	v138 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v135))
	goto L59
L62:
	;
	goto L54
L63:
	;
	F__ZNSt3__220__throw_system_errorEiPKc(m, int32(63), int32(8688355))
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L21
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	F__ZNSt3__25mutex6unlockEv(m, v174)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L21
	} else {
		goto L67
	}
L66:
	;
	goto L3
L67:
	;
	v177 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 1))) = uint8(v177)
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v181 = v179 + int32(24)
	F__ZNSt3__25mutex4lockEv(m, v181)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L21
	} else {
		goto L68
	}
L68:
	;
	goto L20
L69:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	F__ZNSt3__25mutex6unlockEv(m, v198)
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L1
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	{
		m.ExcTag = uint32(v191)
		m.ExcVals[0] = uint64(v192)
		m.ExcPending = 1
	}
	goto L1
L72:
	;
	goto L71
L73:
	;
	F__ZNSt3__25mutex6unlockEv(m, v181)
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L1
	} else {
		goto L74
	}
L74:
	;
	v217 = v95
	goto L4
L75:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	F__ZNSt3__25mutex6unlockEv(m, v222)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L1
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	m.G0 = v10 + int32(16)
	return v217
L78:
	;
	goto L77
}
func F__ZN7Manager6waitCbEPvii(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int64
	_ = v46
	var v47 int64
	_ = v47
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int64
	_ = v60
	var v61 int32
	_ = v61
	var v73 int64
	_ = v73
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int64
	_ = v103
	var v104 int64
	_ = v104
	var v108 int64
	_ = v108
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
	var v112 int64
	_ = v112
	var v113 int32
	_ = v113
	var v114 int64
	_ = v114
	var v117 int64
	_ = v117
	var v118 int32
	_ = v118
	var v119 int64
	_ = v119
	var v120 int32
	_ = v120
	var v135 int64
	_ = v135
	var v139 int64
	_ = v139
	var v142 int64
	_ = v142
	var v144 int32
	_ = v144
	var v145 int64
	_ = v145
	var v146 int32
	_ = v146
	var v148 int64
	_ = v148
	var v149 int32
	_ = v149
	var v150 int64
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int64
	_ = v163
	var v164 int64
	_ = v164
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int64
	_ = v180
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v215 int32
	_ = v215
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	v11 = m.G0
	v13 = v11 - int32(48)
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = l0
	v17 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 1))) = uint8(v17)
	v20 = l0 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v20
	F__ZNSt3__25mutex4lockEv(m, v20)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v27 = l0 - int32(-64)
	if l2 < int32(0) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 1))))
	if v223 == int32(1) {
		goto L76
	} else {
		goto L77
	}
L4:
	;
	v215 = int32(-1)
	goto L3
L5:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 217, 1))))
	if v30 != 0 {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v60 = F__ZNSt3__26chrono12steady_clock3nowEv(m)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L1
	} else {
		goto L20
	}
L8:
	;
	goto L9
L9:
	;
	if l1 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L4
L11:
	;
	F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE(m, v27, v13+int32(16))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L1
	} else {
		goto L18
	}
L12:
	;
	v43 = int32(1)
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 1))))
	if v44 != 0 {
		v215 = v43
		goto L3
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
	if base.Ui64(int64(65536)) <= base.Ui64(v46-v47) {
		goto L11
	} else {
		goto L17
	}
L15:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v45 != 0 {
		v215 = v43
		goto L3
	} else {
		goto L16
	}
L16:
	;
	goto L11
L17:
	;
	v215 = int32(1)
	goto L3
L18:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 217, 1))))
	if v57 == int32(0) {
		goto L9
	} else {
		goto L19
	}
L19:
	;
	goto L10
L20:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 8))) = v60 + base.I64_extend_i32_u(l2)*int64(1000000)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = v13 + int32(28)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v13 + int32(24)
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v73
	goto L21
L21:
	;
	v78 = v13 + int32(40)
	v80 = v13 + int32(8)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	goto L26
L22:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4)))
	if v176 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L23:
	;
	v179 = int32(m.ExcTag)
	v180 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 1))))
	if v183 == int32(1) {
		goto L68
	} else {
		goto L69
	}
L24:
	;
	goto L22
L25:
	;
	v176 = v169
	goto L24
L26:
	;
	v93 = int32(1)
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 217, 1))))
	if v95 != 0 {
		v169 = v93
		goto L25
	} else {
		goto L28
	}
L27:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 217, 1))))
	if v155 != 0 {
		v169 = v93
		goto L25
	} else {
		goto L63
	}
L28:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	if v96 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v108 = F__ZNSt3__26chrono12steady_clock3nowEv(m)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L23
	} else {
		goto L36
	}
L30:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 216, 1))))
	if v99 != 0 {
		v169 = v93
		goto L25
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 176, 8)))
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 192, 8)))
	if base.Ui64(v103-v104) < base.Ui64(int64(65536)) {
		v169 = v93
		goto L25
	} else {
		goto L35
	}
L33:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 132, 4)))
	if v100 == int32(0) {
		goto L29
	} else {
		goto L34
	}
L34:
	;
	v169 = v93
	goto L25
L35:
	;
	goto L29
L36:
	;
	v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 8)))
	if v108 < v110 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v112 = F__ZNSt3__26chrono12steady_clock3nowEv(m)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L23
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	goto L27
L40:
	;
	v114 = v110 - v112
	if int64(0) < v114 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v117 = F__ZNSt3__26chrono12steady_clock3nowEv(m)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L23
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v148 = F__ZNSt3__26chrono12steady_clock3nowEv(m)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L23
	} else {
		goto L61
	}
L44:
	;
	v119 = F__ZNSt3__26chrono12system_clock3nowEv(m)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L23
	} else {
		goto L47
	}
L45:
	;
	F__ZNSt3__218condition_variable15__do_timed_waitERNS_11unique_lockINS_5mutexEEENS_6chrono10time_pointINS5_12system_clockENS5_8durationIxNS_5ratioILx1ELx1000000000EEEEEEE(m, v27, v13+int32(16), v142)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L23
	} else {
		goto L59
	}
L46:
	;
	v142 = v139 + v114
	goto L45
L47:
	;
	if v119 == int64(0) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v139 = int64(0)
	goto L46
L49:
	;
	goto L50
L50:
	;
	if int64(0) < v119 {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	if v114^int64(9223372036854775807) < v135 {
		v142 = int64(9223372036854775807)
		goto L45
	} else {
		goto L58
	}
L52:
	;
	v135 = v119 * int64(1000)
	goto L51
L53:
	;
	if base.Ui64(int64(9223372036854775)) < base.Ui64(v119) {
		v135 = int64(9223372036854775807)
		goto L51
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	if base.Ui64(int64(-9223372036854775)) <= base.Ui64(v119) {
		goto L52
	} else {
		goto L57
	}
L56:
	;
	goto L52
L57:
	;
	v139 = int64(-9223372036854775807 - 1)
	goto L46
L58:
	;
	v139 = v135
	goto L46
L59:
	;
	v145 = F__ZNSt3__26chrono12steady_clock3nowEv(m)
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L23
	} else {
		goto L60
	}
L60:
	;
	goto L43
L61:
	;
	v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 8)))
	if v148 < v150 {
		goto L26
	} else {
		goto L62
	}
L62:
	;
	goto L39
L63:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	if v156 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 216, 1))))
	if v159 != 0 {
		v169 = v93
		goto L25
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 176, 8)))
	v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 192, 8)))
	v169 = base.B2i32(base.Ui64(v163-v164) < base.Ui64(int64(65536)))
	goto L25
L67:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 132, 4)))
	v176 = base.B2i32(v160 != int32(0))
	goto L24
L68:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	F__ZNSt3__25mutex6unlockEv(m, v186)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L1
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	{
		m.ExcTag = uint32(v179)
		m.ExcVals[0] = uint64(v180)
		m.ExcPending = 1
	}
	goto L1
L71:
	;
	goto L70
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 224, 4))) = int32(73)
	v215 = int32(0)
	goto L3
L73:
	;
	goto L74
L74:
	;
	v196 = int32(1)
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 217, 1))))
	if v197&v196 == int32(0) {
		v215 = v196
		goto L3
	} else {
		goto L75
	}
L75:
	;
	goto L4
L76:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	F__ZNSt3__25mutex6unlockEv(m, v226)
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L1
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	m.G0 = v13 + int32(48)
	return v215
L79:
	;
	goto L78
}

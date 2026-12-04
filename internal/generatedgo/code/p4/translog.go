package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_translog_buffer_flush(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v14 int32
	_ = v14
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v40 int64
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int64
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v81 int64
	_ = v81
	var v82 int64
	_ = v82
	var v84 int32
	_ = v84
	var v85 int64
	_ = v85
	var v90 int32
	_ = v90
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int64
	_ = v102
	var v104 int32
	_ = v104
	var v106 int64
	_ = v106
	var v107 int64
	_ = v107
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v249 int64
	_ = v249
	var v250 int64
	_ = v250
	var v252 int32
	_ = v252
	var v253 int64
	_ = v253
	var v258 int32
	_ = v258
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v270 int64
	_ = v270
	var v272 int32
	_ = v272
	var v274 int64
	_ = v274
	var v275 int64
	_ = v275
	var v286 int32
	_ = v286
	var v292 int64
	_ = v292
	var v295 int64
	_ = v295
	var v297 int32
	_ = v297
	var v301 int64
	_ = v301
	var v306 int32
	_ = v306
	var v307 int64
	_ = v307
	var v309 int32
	_ = v309
	var v311 int64
	_ = v311
	var v314 int32
	_ = v314
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int64
	_ = v340
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v370 int64
	_ = v370
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v426 int32
	_ = v426
	var v439 int32
	_ = v439
	var v444 int32
	_ = v444
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	v2 = int32(0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048632, 4)))
	if v9 == v2 {
		v426 = v2
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v439 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395520, 0, 1))) = uint8(v439)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004088, 0, 4))) = int32(67108864)
	v444 = int32(19001504)
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001504, 0, 4)))
	if v448 != int32(3) {
		goto L107
	} else {
		goto L108
	}
L2:
	;
	return v426
L3:
	;
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048733, 1))))
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048592, 8)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048688, 4)))
	if v14 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	goto L7
L5:
	;
	v33 = v9
	goto L6
L6:
	;
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048592, 8)))
	if v40 != v13 {
		v426 = v2
		goto L2
	} else {
		goto L12
	}
L7:
	;
	v28 = F___pthread_cond_timedwait(m, l0+int32(1048636), l0+int32(1048704), int32(0))
	mBase = m.M
	goto L9
L8:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048632, 4)))
	if v30 != v9 {
		v426 = v2
		goto L2
	} else {
		goto L11
	}
L9:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048688, 4)))
	if v29 != 0 {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	v33 = v30
	goto L6
L12:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048733, 1))))
	if v42 != v12 {
		v426 = v2
		goto L2
	} else {
		goto L13
	}
L13:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048732, 1))))
	if v44 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	goto L17
L15:
	;
	v67 = v33
	goto L16
L16:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048696, 1))))
	if v74 != 0 {
		goto L24
	} else {
		goto L25
	}
L17:
	;
	v58 = F___pthread_cond_timedwait(m, l0+int32(1048636), l0+int32(1048704), int32(0))
	mBase = m.M
	goto L19
L18:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048632, 4)))
	if v60 != v9 {
		v426 = v2
		goto L2
	} else {
		goto L21
	}
L19:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048732, 1))))
	if v59 != 0 {
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048592, 8)))
	if v62 != v13 {
		v426 = v2
		goto L2
	} else {
		goto L22
	}
L22:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048733, 1))))
	if v64 != v12 {
		v426 = v2
		goto L2
	} else {
		goto L23
	}
L23:
	;
	v67 = v60
	goto L16
L24:
	;
	v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048608, 8)))
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048736, 8)))
	if v81 != v82 {
		goto L29
	} else {
		goto L30
	}
L25:
	;
	v125 = v67
	goto L26
L26:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048624, 4)))
	if v126 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L27:
	;
	if v118 != 0 {
		v426 = v2
		goto L2
	} else {
		goto L38
	}
L28:
	;
	goto L27
L29:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048632, 4)))
	v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048592, 8)))
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048733, 1))))
	goto L32
L30:
	;
	goto L31
L31:
	;
	v118 = int32(0)
	goto L28
L32:
	;
	v98 = F_pthread_cond_wait(m, l0+int32(1048744), l0+int32(1048704))
	mBase = m.M
	v99 = int32(1)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048632, 4)))
	if v100 != v84 {
		v118 = v99
		goto L28
	} else {
		goto L34
	}
L33:
	;
	goto L31
L34:
	;
	v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048592, 8)))
	if v102 != v85 {
		v118 = v99
		goto L28
	} else {
		goto L35
	}
L35:
	;
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048733, 1))))
	if v104 != v90 {
		v118 = v99
		goto L28
	} else {
		goto L36
	}
L36:
	;
	v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048608, 8)))
	v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048736, 8)))
	if v106 != v107 {
		goto L32
	} else {
		goto L37
	}
L37:
	;
	goto L33
L38:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048632, 4)))
	v125 = v124
	goto L26
L39:
	;
	v209 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 45, 1))) = uint8(v209)
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 12, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048628, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048624, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048592, 4)))
	v220 = F_my_pwrite(m, v211, l0+v212, v214-v212, base.I64_extend_i32_u(v212+v216), int32(52))
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L42
	} else {
		goto L54
	}
L40:
	;
	v129 = int32(1)
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001504, 0, 4)))
	if v131&int32(-3) != v129 {
		v426 = v129
		goto L2
	} else {
		goto L41
	}
L41:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004080, 0, 4)))
	v139 = v125 + int32(4)
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048592, 4)))
	v142 = int32(base.Ui32(v140) >> (uint(int32(13)) % 32))
	v145 = int32(1)
	v146 = int32(0)
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048628, 4)))
	v154 = F_pagecache_write_part(m, v137, v139, base.I64_extend_i32_u(v142), int32(3), l0, v145, v146, v145, v145, v146, int64(0), v151, int32(8192)-v151)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	return int32(0)
L43:
	;
	if v154 != 0 {
		goto L1
	} else {
		goto L44
	}
L44:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048624, 4)))
	if base.Ui32(v158) < base.Ui32(int32(8193)) {
		goto L39
	} else {
		goto L45
	}
L45:
	;
	v166 = v142 + int32(1)
	v167 = int32(8192)
	goto L46
L46:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001504, 0, 4)))
	if v173&int32(-3) != int32(1) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	goto L39
L48:
	;
	return int32(1)
L49:
	;
	goto L50
L50:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004080, 0, 4)))
	v185 = int32(1)
	v186 = int32(0)
	v193 = F_pagecache_write_part(m, v181, v139, base.I64_extend_i32_u(v166), int32(3), l0+v167, v185, v186, v185, v185, v186, int64(0), v186, int32(8192))
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L42
	} else {
		goto L51
	}
L51:
	;
	if v193 != 0 {
		goto L1
	} else {
		goto L52
	}
L52:
	;
	v198 = v167 - int32(-8192)
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048624, 4)))
	if base.Ui32(v198) < base.Ui32(v199) {
		v166 = v166 + int32(1)
		v167 = v198
		goto L46
	} else {
		goto L53
	}
L53:
	;
	goto L47
L54:
	;
	if v220 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v223 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395520, 0, 1))) = uint8(v223)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004088, 0, 4))) = int32(67108864)
	v228 = int32(19001504)
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001504, 0, 4)))
	if v232 != int32(3) {
		goto L58
	} else {
		goto L59
	}
L56:
	;
	goto L57
L57:
	;
	v239 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 45, 1))) = uint8(v239)
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048576, 4)))
	if v241 != 0 {
		goto L62
	} else {
		goto L63
	}
L58:
	;
	v235 = int32(2)
	goto L60
L59:
	;
	v235 = int32(0)
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001504, 0, 4))) = v235
	return int32(1)
L61:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048700, 4)))
	v325 = int32(1)
	v330 = (v324 + v325) & int32(7) * int32(1048800)
	v332 = v330 + int32(19004704)
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001504, 0, 4)))
	if v334 == v325 {
		goto L84
	} else {
		goto L85
	}
L62:
	;
	v249 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048608, 8)))
	v250 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048736, 8)))
	if v249 != v250 {
		goto L67
	} else {
		goto L68
	}
L63:
	;
	goto L64
L64:
	;
	v307 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048600, 8)))
	v309 = F___pthread_mutex_lock(m, int32(27395232))
	mBase = m.M
	v311 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395224, 0, 8)))
	if v307 <= v311 {
		goto L80
	} else {
		goto L81
	}
L65:
	;
	if v286 != 0 {
		v426 = int32(0)
		goto L2
	} else {
		goto L76
	}
L66:
	;
	goto L65
L67:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048632, 4)))
	v253 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048592, 8)))
	v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048733, 1))))
	goto L70
L68:
	;
	goto L69
L69:
	;
	v286 = int32(0)
	goto L66
L70:
	;
	v266 = F_pthread_cond_wait(m, l0+int32(1048744), l0+int32(1048704))
	mBase = m.M
	v267 = int32(1)
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048632, 4)))
	if v268 != v252 {
		v286 = v267
		goto L66
	} else {
		goto L72
	}
L71:
	;
	goto L69
L72:
	;
	v270 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048592, 8)))
	if v270 != v253 {
		v286 = v267
		goto L66
	} else {
		goto L73
	}
L73:
	;
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048733, 1))))
	if v272 != v258 {
		v286 = v267
		goto L66
	} else {
		goto L74
	}
L74:
	;
	v274 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048608, 8)))
	v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048736, 8)))
	if v274 != v275 {
		goto L70
	} else {
		goto L75
	}
L75:
	;
	goto L71
L76:
	;
	v292 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048576, 8)))
	v295 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(1048600))), 0, 8)))
	v297 = F___pthread_mutex_lock(m, int32(27395232))
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395200, 0, 8))) = v292
	v301 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395224, 0, 8)))
	if v301 < v295 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395224, 0, 8))) = v295
	goto L79
L78:
	;
	goto L79
L79:
	;
	v306 = F___pthread_mutex_unlock(m, int32(27395232))
	mBase = m.M
	goto L61
L80:
	;
	v320 = F___pthread_mutex_unlock(m, int32(27395232))
	mBase = m.M
	goto L61
L81:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001504, 0, 4)))
	if v314 != int32(1) {
		goto L80
	} else {
		goto L82
	}
L82:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395224, 0, 8))) = v307
	goto L80
L83:
	;
	v373 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048696, 1))) = uint8(v373)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048632, 4))) = v373
	v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048733, 1))))
	v380 = v378 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048733, 1))) = uint8(v380)
	v382 = int32(27395108)
	v383 = F___pthread_mutex_lock(m, v382)
	mBase = m.M
	v384 = int32(27395104)
	v386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395104, 0, 1))))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048700, 4)))
	v390 = v386 & base.I32_rotl(int32(-2), v388)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395104, 0, 1))) = uint8(v390)
	v393 = F___pthread_mutex_unlock(m, v382)
	mBase = m.M
	v395 = l0 + int32(1048636)
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4)))
	if v397 == v373 {
		goto L98
	} else {
		goto L99
	}
L84:
	;
	v338 = v330 + int32(20053408)
	v339 = F___pthread_mutex_lock(m, v338)
	mBase = m.M
	v340 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048592, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 1048736, 8))) = v340
	v342 = F___pthread_mutex_unlock(m, v338)
	mBase = m.M
	v344 = v330 + int32(20053448)
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 4)))
	if v346 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L85:
	;
	goto L86
L86:
	;
	v370 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048592, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 1048736, 8))) = v370
	goto L83
L87:
	;
	goto L83
L88:
	;
	v350 = F___private_cond_signal(m, v344, int32(-1))
	mBase = m.M
	goto L87
L89:
	;
	goto L90
L90:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 12, 4)))
	if v351 != 0 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v353 = v330 + int32(20053456)
	goto L94
L92:
	;
	goto L93
L93:
	;
	goto L87
L94:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 4)))
	v360 = base.AtomicRmwCmpxchg32(m, v353, int32(0), v356, v356+int32(1))
	if v356 != v360 {
		goto L94
	} else {
		goto L96
	}
L95:
	;
	F___wasilibc_futex_wake_wasix(m, v353, int32(2147483647))
	mBase = m.M
	goto L93
L96:
	;
	goto L95
L97:
	;
	v426 = v373
	goto L2
L98:
	;
	v401 = F___private_cond_signal(m, v395, int32(-1))
	mBase = m.M
	goto L97
L99:
	;
	goto L100
L100:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 12, 4)))
	if v402 != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v404 = l0 + int32(1048644)
	goto L104
L102:
	;
	goto L103
L103:
	;
	goto L97
L104:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 4)))
	v411 = base.AtomicRmwCmpxchg32(m, v404, int32(0), v407, v407+int32(1))
	if v407 != v411 {
		goto L104
	} else {
		goto L106
	}
L105:
	;
	F___wasilibc_futex_wake_wasix(m, v404, int32(2147483647))
	mBase = m.M
	goto L103
L106:
	;
	goto L105
L107:
	;
	v451 = int32(2)
	goto L109
L108:
	;
	v451 = int32(0)
	goto L109
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001504, 0, 4))) = v451
	return int32(1)
}
func F_translog_free_record_header(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1044, 4)))
	if v2 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		F_my_free(m, v3)
		mBase = m.M
		v5 = m.ExcPending
		if v5 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1044, 4))) = int32(0)
			return
		}
	} else {
		return
	}
}
func F_translog_get_next_chunk(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v133 int64
	_ = v133
	var v134 int64
	_ = v134
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v179 int64
	_ = v179
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v186 int64
	_ = v186
	var v187 int32
	_ = v187
	var v202 int32
	_ = v202
	var v204 int64
	_ = v204
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v224 int64
	_ = v224
	var v228 int64
	_ = v228
	var v229 int64
	_ = v229
	var v231 int32
	_ = v231
	var v232 int64
	_ = v232
	var v242 int64
	_ = v242
	var v246 int64
	_ = v246
	var v248 int64
	_ = v248
	var v250 int64
	_ = v250
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v260 int64
	_ = v260
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v270 int64
	_ = v270
	var v272 int64
	_ = v272
	var v288 int32
	_ = v288
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v311 int64
	_ = v311
	var v312 int64
	_ = v312
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v357 int64
	_ = v357
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v364 int64
	_ = v364
	var v365 int64
	_ = v365
	var v386 int32
	_ = v386
	var v390 int32
	_ = v390
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8224, 4)))
	if base.Ui32(v13) <= base.Ui32(int32(8191)) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v11 + int32(16)
	return v390
L2:
	;
	v131 = v13 + v128&int32(65535)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8224, 4))) = v131
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8200, 8)))
	v134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8192, 8)))
	if v134+base.I64_extend_i32_u(v131) < v133 {
		v202 = v131
		v204 = v134
		goto L40
	} else {
		goto L41
	}
L3:
	;
	v27 = v16 + v13
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	switch int32(base.Ui32(v28)>>(uint(int32(6))%32)) - int32(1) {
	case 0:
		goto L12
	case 1:
		goto L11
	case 2:
		goto L10
	default:
		goto L13
	}
L4:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8216, 4)))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v13)), 0, 1))))
	if v18 != int32(255) {
		goto L3
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v128 = int32(8192) - v13
	goto L2
L7:
	;
	goto L6
L8:
	;
	if v126 != 0 {
		v128 = v126
		goto L2
	} else {
		goto L38
	}
L9:
	;
	v126 = v122 & int32(65535)
	goto L8
L10:
	;
	v117 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1, 2))))
	v122 = v117 + int32(3)
	goto L9
L11:
	;
	v122 = int32(8192) - v13
	goto L9
L12:
	;
	v74 = v28 & int32(63) * int32(40)
	v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 19001524, 2))))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 19001520, 4)))
	if v76 == int32(3) {
		goto L25
	} else {
		goto L26
	}
L13:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 3, 1))))
	switch v35 - int32(251) {
	case 0:
		goto L18
	case 1:
		goto L17
	case 2:
		goto L16
	case 3, 4:
		v55 = v27 + int32(3)
		v56 = int32(0)
		goto L14
	default:
		goto L15
	}
L14:
	;
	v59 = v55 - v27 + int32(2)
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 2))))
	if v60 != 0 {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	v55 = v27 + int32(4)
	v56 = v35
	goto L14
L16:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	v55 = v27 + int32(8)
	v56 = v52
	goto L14
L17:
	;
	v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 2))))
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(6))), 0, 1))))
	v55 = v27 + int32(7)
	v56 = v43 | v46<<(uint(int32(16))%32)
	goto L14
L18:
	;
	v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 2))))
	v55 = v27 + int32(6)
	v56 = v40
	goto L14
L19:
	;
	v122 = v59 + v60
	goto L9
L20:
	;
	goto L21
L21:
	;
	v62 = int32(65535)
	v64 = v56 + v59&v62
	v68 = (int32(8192) - v13) & v62
	if base.Ui32(v64) < base.Ui32(v68) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v70 = v64
	goto L24
L23:
	;
	v70 = v68
	goto L24
L24:
	;
	v122 = v70
	goto L9
L25:
	;
	v122 = v75 + int32(3)
	goto L9
L26:
	;
	goto L27
L27:
	;
	v82 = v75 + int32(3)
	v85 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(19001520))), 20, 2))))
	if v85 <= int32(0) {
		v122 = v82
		goto L9
	} else {
		goto L28
	}
L28:
	;
	v91 = v27 + int32(3)
	v92 = v82
	v93 = v85
	goto L29
L29:
	;
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))))
	v97 = int32(base.Ui32(v95) >> (uint(int32(6)) % 32))
	v99 = v97 + int32(2)
	if v95 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v122 = v112
	goto L9
L31:
	;
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 1, 1))))
	if v104 == int32(1) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	v108 = v99
	goto L33
L33:
	;
	v112 = v108 + v92 - int32(7)
	v114 = v93 - int32(1)
	if v114 != 0 {
		v91 = v108 + v91
		v92 = v112
		v93 = v114
		goto L29
	} else {
		goto L37
	}
L34:
	;
	v107 = v97 + int32(9)
	goto L36
L35:
	;
	v107 = v99
	goto L36
L36:
	;
	v108 = v107
	goto L33
L37:
	;
	goto L30
L38:
	;
	v390 = int32(1)
	goto L1
L39:
	;
	v386 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8224, 4))) = v386
	v390 = v386
	goto L1
L40:
	;
	if base.Ui32(int32(8191)) < base.Ui32(v202) {
		goto L52
	} else {
		goto L53
	}
L41:
	;
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8228, 1))))
	if v138 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v141 = int32(27395174)
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v146 = v142*int32(1048800) + int32(20053408)
	v147 = F___pthread_mutex_lock(m, v146)
	mBase = m.M
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	if v149 != v142 {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	goto L44
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8216, 4))) = int32(27395596)
	goto L39
L45:
	;
	v152 = v146
	goto L48
L46:
	;
	goto L47
L47:
	;
	v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395136, 0, 8)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	v184 = F___pthread_mutex_unlock(m, v181+int32(1048704))
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8200, 8))) = v179
	v186 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8192, 8)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8224, 4)))
	if v186+base.I64_extend_i32_u(v187) < v179 {
		v202 = v187
		v204 = v186
		goto L40
	} else {
		goto L51
	}
L48:
	;
	v159 = F___pthread_mutex_unlock(m, v152)
	mBase = m.M
	v160 = int32(27395174)
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v165 = v161*int32(1048800) + int32(20053408)
	v166 = F___pthread_mutex_lock(m, v165)
	mBase = m.M
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	if v161 != v168 {
		v152 = v165
		goto L48
	} else {
		goto L50
	}
L49:
	;
	goto L47
L50:
	;
	goto L49
L51:
	;
	goto L44
L52:
	;
	v218 = l0 - int32(-8192)
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8220, 4)))
	if v219 != 0 {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8216, 4)))
	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211+v202)), 0, 1))))
	if v213 == int32(255) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v390 = int32(0)
	goto L1
L55:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004080, 0, 4)))
	v224 = int64(0)
	F_pagecache_unlock_by_link(m, v221, v219, int32(5), int32(3), v224, v224, int32(0))
	mBase = m.M
	v228 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 8)))
	v229 = v228
	goto L57
L56:
	;
	v229 = v204
	goto L57
L57:
	;
	v231 = l0 + int32(8208)
	v232 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 8)))
	if v232 == v229 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v218
	v288 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 1))) = uint8(v288)
	v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8229, 1))))
	if v296 != 0 {
		goto L77
	} else {
		goto L78
	}
L59:
	;
	goto L62
L60:
	;
	goto L61
L61:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 8))) = v229 - int64(-8192)
	goto L58
L62:
	;
	v242 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8192, 8)))
	v246 = (v242 + int64(4294967296)) & int64(72057589742960640)
	v248 = v246 | int64(8192)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8192, 8))) = v248
	v250 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8200, 8)))
	if base.Ui64(v250^v246) <= base.Ui64(int64(4294967295)) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	if base.I32_wrap_i64(v272) == int32(0) {
		goto L62
	} else {
		goto L76
	}
L65:
	;
	v256 = base.I32_wrap_i64(v250) & int32(8191)
	if v256 != 0 {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	goto L67
L67:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 8))) = v248
	v265 = F_translog_get_last_page_addr(m, v231, v11+int32(7))
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L71
	} else {
		goto L72
	}
L68:
	;
	v258 = v256
	goto L70
L69:
	;
	v258 = int32(8192)
	goto L70
L70:
	;
	v260 = v250 - base.I64_extend_i32_u(v258)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 8))) = v260
	v272 = v260
	goto L64
L71:
	;
	return int32(0)
L72:
	;
	if v265 != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v390 = int32(1)
	goto L1
L74:
	;
	goto L75
L75:
	;
	v270 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4))))
	v272 = v270
	goto L64
L76:
	;
	goto L58
L77:
	;
	v297 = l0 + int32(8220)
	goto L79
L78:
	;
	v297 = v288
	goto L79
L79:
	;
	v298 = F_translog_get_page(m, v11+int32(8), l0, v297)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L71
	} else {
		goto L80
	}
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8216, 4))) = v298
	if v298 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v390 = int32(1)
	goto L1
L82:
	;
	goto L83
L83:
	;
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298+int32(6))), 0, 1))))
	v309 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306<<(uint(int32(2))%32))), 27395552, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8224, 4))) = v309
	v311 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8200, 8)))
	v312 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8192, 8)))
	if v312+base.I64_extend_i32_u(v309) < v311 {
		v390 = v288
		goto L1
	} else {
		goto L84
	}
L84:
	;
	v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8228, 1))))
	if v316 == int32(0) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v319 = int32(27395174)
	v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v324 = v320*int32(1048800) + int32(20053408)
	v325 = F___pthread_mutex_lock(m, v324)
	mBase = m.M
	v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	if v327 != v320 {
		goto L88
	} else {
		goto L89
	}
L86:
	;
	goto L87
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8216, 4))) = int32(27395596)
	goto L39
L88:
	;
	v331 = v324
	goto L91
L89:
	;
	goto L90
L90:
	;
	v357 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395136, 0, 8)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	v362 = F___pthread_mutex_unlock(m, v359+int32(1048704))
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8200, 8))) = v357
	v364 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8192, 8)))
	v365 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8224, 4))))
	if v364+v365 < v357 {
		v390 = v288
		goto L1
	} else {
		goto L94
	}
L91:
	;
	v337 = F___pthread_mutex_unlock(m, v331)
	mBase = m.M
	v338 = int32(27395174)
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v343 = v339*int32(1048800) + int32(20053408)
	v344 = F___pthread_mutex_lock(m, v343)
	mBase = m.M
	v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	if v339 != v346 {
		v331 = v343
		goto L91
	} else {
		goto L93
	}
L92:
	;
	goto L90
L93:
	;
	goto L92
L94:
	;
	goto L87
}
func F_translog_page_validator(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int64
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v16 int64
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	v3 = int32(0)
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v3)
	v12 = int32(1)
	if l0 != 0 {
		v49 = v12
	} else {
		v13 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))))
		v16 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(2))), 0, 1))))
		if v7 != v13|v16<<(uint(int64(16))%64) {
			v49 = v12
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
			v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 3, 2))))
			v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(5))), 0, 1))))
			if v21 != v22|v25<<(uint(int32(16))%32) {
				v49 = v12
			} else {
				v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 6, 1))))
				if v30&int32(1) != 0 {
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30<<(uint(int32(2))%32))), 27395552, 4)))
					v40 = F_crc32_z(m, int32(0), v8+v36, int32(8192)-v36)
					mBase = m.M
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 7, 4)))
					if v40 != v41 {
						v49 = v12
					} else {
						if v30&int32(2) != 0 {
							v46 = F_translog_check_sector_protection(m, v8, v9)
							mBase = m.M
							if v46 != 0 {
								v49 = v12
							} else {
								v49 = int32(0)
							}
						} else {
							v49 = int32(0)
						}
					}
				} else {
					if v30&int32(2) != 0 {
						v46 = F_translog_check_sector_protection(m, v8, v9)
						mBase = m.M
						if v46 != 0 {
							v49 = v12
						} else {
							v49 = int32(0)
						}
					} else {
						v49 = int32(0)
					}
				}
			}
		}
	}
	return v49
}
func F_translog_read_record_header(m *base.Module, l0 int64, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int64
	_ = v43
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(8224)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1044, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = l0
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 8))) = l0 & int64(-8192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 1))) = uint8(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v7 + int32(16)
	v26 = F_translog_get_page(m, v7+int32(8), v7+int32(32), v7+int32(28))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		return int32(0)
	} else {
		if v26 != 0 {
			v34 = F_translog_read_record_header_from_buffer(m, v26, base.I32_wrap_i64(l0)&int32(8191), l1, int32(0))
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				v37 = v34
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
				if v38 != 0 {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004080, 0, 4)))
					v43 = int64(0)
					F_pagecache_unlock_by_link(m, v40, v38, int32(5), int32(3), v43, v43, int32(0))
					mBase = m.M
				} else {
				}
				m.G0 = v7 + int32(8224)
				return v37
			}
		} else {
			v37 = int32(-1)
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
			if v38 != 0 {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004080, 0, 4)))
				v43 = int64(0)
				F_pagecache_unlock_by_link(m, v40, v38, int32(5), int32(3), v43, v43, int32(0))
				mBase = m.M
			} else {
			}
			m.G0 = v7 + int32(8224)
			return v37
		}
	}
}
func F_translog_write_parts_on_page(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v43 int64
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v16 = l2
	v17 = v10
	for {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
		v23 = v20 + v17<<(uint(int32(3))%32)
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
		if base.Ui32(v16) < base.Ui32(v25) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v16 + v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v25 - v16
			v33 = v16
			v34 = v17
		} else {
			v33 = v25
			v34 = v17 + int32(1)
		}
		if v33 != 0 {
			if v33 != 0 {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				base.MemoryCopy(m, v35, v24, v33)
			} else {
			}
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v37 + v33
			v41 = v16 - v33
		} else {
			v41 = v16
		}
		if v41 != 0 {
			v16 = v41
			v17 = v34
			continue
		} else {
			break
		}
		break
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v34
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v43 + base.I64_extend_i32_u(l2)
	v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 2))))
	v48 = v47 + l2
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 2))) = uint16(v48)
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 31, 1))))
	if v50 == int32(0) {
		v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 1048624, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 1048624, 4))) = v54 + l2
	} else {
	}
	return
}
func F_translog_write_variable_record_chunk3_page(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int64
	_ = v139
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v161 int32
	_ = v161
	v2 = l1
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v18 = F_translog_page_next(m, l2, l3, v14+int32(12))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
		if v22 == int32(0) {
			v72 = v18
			if v72 != 0 {
				v161 = int32(1)
			} else {
				v75 = int32(0)
				if v2 == v75 {
					v161 = v75
				} else {
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v80 = v78 - int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v80
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v83 = int32(3)
					v85 = v82 + v80<<(uint(v83)%32)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4))) = v83
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v88 + v83
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = v14 + int32(9)
					v95 = int32(192)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 9, 1))) = uint8(v95)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 10, 2))) = uint16(v2)
					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v100 = v2 + v83
					v106 = v100
					v109 = v98
					for {
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v115 = v112 + v109<<(uint(int32(3))%32)
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
						if base.Ui32(v106) < base.Ui32(v117) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4))) = v116 + v106
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4))) = v117 - v106
							v127 = v106
							v128 = v109
							if v127 != 0 {
								v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
								base.MemoryCopy(m, v129, v116, v127)
							} else {
							}
							v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4))) = v131 + v127
							v136 = v106 - v127
							v137 = v128
						} else {
							v124 = v109 + int32(1)
							if v117 == int32(0) {
								v136 = v106
								v137 = v124
							} else {
								v127 = v117
								v128 = v124
								if v127 != 0 {
									v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
									base.MemoryCopy(m, v129, v116, v127)
								} else {
								}
								v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4))) = v131 + v127
								v136 = v106 - v127
								v137 = v128
							}
						}
						if v136 != 0 {
							v106 = v136
							v109 = v137
							continue
						} else {
							break
						}
						break
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v137
					v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v139 + base.I64_extend_i32_u(v100)
					v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 2))))
					v144 = v143 + v100
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 2))) = uint16(v144)
					v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 31, 1))))
					if v146 != 0 {
						v161 = v75
					} else {
						v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
						v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 1048624, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 1048624, 4))) = v148 + v100
						v161 = v75
					}
				}
			}
			m.G0 = v14 + int32(16)
			return v161
		} else {
			v26 = v22 + int32(1048704)
			v27 = F___pthread_mutex_lock(m, v26)
			mBase = m.M
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1048688, 4)))
			v30 = v28 - int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1048688, 4))) = v30
			if v30 == int32(0) {
				v35 = v22 + int32(1048636)
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
				if v37 == int32(0) {
					v41 = F___private_cond_signal(m, v35, int32(-1))
					mBase = m.M
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
					if v42 != 0 {
						v44 = v22 + int32(1048644)
						for {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
							v51 = base.AtomicRmwCmpxchg32(m, v44, int32(0), v47, v47+int32(1))
							if v47 != v51 {
								continue
							} else {
								break
							}
							break
						}
						F___wasilibc_futex_wake_wasix(m, v44, int32(2147483647))
						mBase = m.M
					} else {
					}
				}
			} else {
			}
			v61 = int32(1)
			v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 13, 1))))
			v64 = v62 + v61
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 13, 1))) = uint8(v64)
			if v18 == int32(0) {
				v68 = F_translog_buffer_flush(m, v22)
				mBase = m.M
				v69 = m.ExcPending
				if v69 != 0 {
					return int32(0)
				} else {
					v70 = v68
					v71 = F___pthread_mutex_unlock(m, v26)
					mBase = m.M
					v72 = v70
					if v72 != 0 {
						v161 = int32(1)
					} else {
						v75 = int32(0)
						if v2 == v75 {
							v161 = v75
						} else {
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v80 = v78 - int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v80
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v83 = int32(3)
							v85 = v82 + v80<<(uint(v83)%32)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4))) = v83
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v88 + v83
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = v14 + int32(9)
							v95 = int32(192)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 9, 1))) = uint8(v95)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 10, 2))) = uint16(v2)
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v100 = v2 + v83
							v106 = v100
							v109 = v98
							for {
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								v115 = v112 + v109<<(uint(int32(3))%32)
								v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
								if base.Ui32(v106) < base.Ui32(v117) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4))) = v116 + v106
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4))) = v117 - v106
									v127 = v106
									v128 = v109
									if v127 != 0 {
										v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
										base.MemoryCopy(m, v129, v116, v127)
									} else {
									}
									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4))) = v131 + v127
									v136 = v106 - v127
									v137 = v128
								} else {
									v124 = v109 + int32(1)
									if v117 == int32(0) {
										v136 = v106
										v137 = v124
									} else {
										v127 = v117
										v128 = v124
										if v127 != 0 {
											v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
											base.MemoryCopy(m, v129, v116, v127)
										} else {
										}
										v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4))) = v131 + v127
										v136 = v106 - v127
										v137 = v128
									}
								}
								if v136 != 0 {
									v106 = v136
									v109 = v137
									continue
								} else {
									break
								}
								break
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v137
							v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v139 + base.I64_extend_i32_u(v100)
							v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 2))))
							v144 = v143 + v100
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 2))) = uint16(v144)
							v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 31, 1))))
							if v146 != 0 {
								v161 = v75
							} else {
								v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
								v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 1048624, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 1048624, 4))) = v148 + v100
								v161 = v75
							}
						}
					}
					m.G0 = v14 + int32(16)
					return v161
				}
			} else {
				v70 = v61
				v71 = F___pthread_mutex_unlock(m, v26)
				mBase = m.M
				v72 = v70
				if v72 != 0 {
					v161 = int32(1)
				} else {
					v75 = int32(0)
					if v2 == v75 {
						v161 = v75
					} else {
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v80 = v78 - int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v80
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v83 = int32(3)
						v85 = v82 + v80<<(uint(v83)%32)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4))) = v83
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v88 + v83
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = v14 + int32(9)
						v95 = int32(192)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 9, 1))) = uint8(v95)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 10, 2))) = uint16(v2)
						v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v100 = v2 + v83
						v106 = v100
						v109 = v98
						for {
							v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v115 = v112 + v109<<(uint(int32(3))%32)
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
							v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
							if base.Ui32(v106) < base.Ui32(v117) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4))) = v116 + v106
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4))) = v117 - v106
								v127 = v106
								v128 = v109
								if v127 != 0 {
									v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
									base.MemoryCopy(m, v129, v116, v127)
								} else {
								}
								v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4))) = v131 + v127
								v136 = v106 - v127
								v137 = v128
							} else {
								v124 = v109 + int32(1)
								if v117 == int32(0) {
									v136 = v106
									v137 = v124
								} else {
									v127 = v117
									v128 = v124
									if v127 != 0 {
										v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
										base.MemoryCopy(m, v129, v116, v127)
									} else {
									}
									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4))) = v131 + v127
									v136 = v106 - v127
									v137 = v128
								}
							}
							if v136 != 0 {
								v106 = v136
								v109 = v137
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v137
						v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v139 + base.I64_extend_i32_u(v100)
						v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 2))))
						v144 = v143 + v100
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 2))) = uint16(v144)
						v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 31, 1))))
						if v146 != 0 {
							v161 = v75
						} else {
							v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
							v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 1048624, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 1048624, 4))) = v148 + v100
							v161 = v75
						}
					}
				}
				m.G0 = v14 + int32(16)
				return v161
			}
		}
	}
}

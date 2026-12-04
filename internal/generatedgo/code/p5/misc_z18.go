package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z18close_thread_tableP3THDPP5TABLE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v22 int64
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int64
	_ = v36
	var v37 int64
	_ = v37
	var v38 int64
	_ = v38
	var v39 int64
	_ = v39
	var v44 int64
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
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int64
	_ = v84
	var v85 int64
	_ = v85
	var v88 int64
	_ = v88
	var v89 int64
	_ = v89
	var v92 int64
	_ = v92
	var v93 int64
	_ = v93
	var v96 int64
	_ = v96
	var v97 int64
	_ = v97
	var v100 int64
	_ = v100
	var v101 int64
	_ = v101
	var v104 int64
	_ = v104
	var v105 int64
	_ = v105
	var v108 int32
	_ = v108
	var v109 int64
	_ = v109
	var v110 int64
	_ = v110
	var v113 int64
	_ = v113
	var v114 int32
	_ = v114
	var v115 int64
	_ = v115
	var v118 int64
	_ = v118
	var v119 int64
	_ = v119
	var v120 int64
	_ = v120
	var v121 int64
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v140 int32
	_ = v140
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v175 int64
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int64
	_ = v213
	var v214 int64
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int64
	_ = v219
	var v220 int64
	_ = v220
	var v223 int64
	_ = v223
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int64
	_ = v278
	var v279 int64
	_ = v279
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int64
	_ = v284
	var v285 int64
	_ = v285
	var v288 int64
	_ = v288
	var v289 int64
	_ = v289
	var v292 int64
	_ = v292
	var v293 int64
	_ = v293
	var v296 int64
	_ = v296
	var v297 int64
	_ = v297
	var v300 int64
	_ = v300
	var v301 int64
	_ = v301
	var v304 int64
	_ = v304
	var v305 int64
	_ = v305
	var v308 int64
	_ = v308
	var v309 int64
	_ = v309
	var v312 int64
	_ = v312
	var v313 int64
	_ = v313
	var v316 int64
	_ = v316
	var v317 int64
	_ = v317
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v373 int32
	_ = v373
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v442 int32
	_ = v442
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	F__ZN5TABLE17vcol_cleanup_exprEP3THD(m, v13)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 664, 4))) = int32(0)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4)))
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 3800, 8)))
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 448, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 3800, 8))) = v21 + v22
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 32, 4)))
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 7540, 1))))
	if v29 != int32(1) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	base.MemoryFill(m, v14+int32(432), int32(0), int32(72))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	if v150 != int32(2) {
		goto L25
	} else {
		goto L26
	}
L4:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v33 != int32(2) {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 480, 8)))
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 472, 8)))
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 464, 8)))
	v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 448, 8)))
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 440, 8)))
	if v36+(v37+(v38+v39)) == int64(0)-v44 {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	v48 = F___pthread_mutex_lock(m, int32(27406584))
	mBase = m.M
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 336, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 340, 4)))
	v54 = F_my_hash_search(m, int32(27501456), v52, v53)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L1
	} else {
		goto L9
	}
L7:
	;
	v140 = F___pthread_mutex_unlock(m, int32(27406584))
	mBase = m.M
	goto L3
L8:
	;
	v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 408, 8)))
	v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 448, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 408, 8))) = v84 + v85
	v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 424, 8)))
	v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 464, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 424, 8))) = v88 + v89
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 432, 8)))
	v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 472, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 432, 8))) = v92 + v93
	v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 440, 8)))
	v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 480, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 440, 8))) = v96 + v97
	v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 392, 8)))
	v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 432, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 392, 8))) = v100 + v101
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 400, 8)))
	v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 440, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 400, 8))) = v104 + v105
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 256, 4)))
	if v108 != 0 {
		goto L19
	} else {
		goto L20
	}
L9:
	;
	if v54 != 0 {
		v81 = v54
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v58 = F_my_malloc(m, int32(480), int32(48))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	if v58 == int32(0) {
		goto L7
	} else {
		goto L12
	}
L12:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 340, 4)))
	if v64 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 336, 4)))
	base.MemoryCopy(m, v58, v65, v64)
	goto L15
L14:
	;
	goto L15
L15:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 340, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 388, 4))) = v69
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 112, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 472, 4))) = v72
	v75 = F_my_hash_insert(m, int32(27501456), v58)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L1
	} else {
		goto L16
	}
L16:
	;
	if v75 == int32(0) {
		v81 = v58
		goto L8
	} else {
		goto L17
	}
L17:
	;
	F_my_free(m, v58)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L1
	} else {
		goto L18
	}
L18:
	;
	goto L7
L19:
	;
	v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 448, 8)))
	v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 448, 8))) = v109 + v110
	v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 456, 8)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 256, 4)))
	v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 456, 8))) = v113 + v115
	goto L21
L20:
	;
	goto L21
L21:
	;
	v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 464, 8)))
	v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 480, 8)))
	v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 472, 8)))
	v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 464, 8)))
	v124 = int32(1)
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 644, 4)))
	if base.Ui32(v127) <= base.Ui32(v124) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v130 = v124
	goto L24
L23:
	;
	v130 = v127
	goto L24
L24:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 464, 8))) = v118 + (v119+(v120+v121))*base.I64_extend_i32_u(v130)
	goto L7
L25:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 256, 4)))
	if v269 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L26:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 32, 4)))
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 7540, 1))))
	if v154 == int32(1) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 644, 4)))
	if v157 == int32(0) {
		goto L25
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 644, 4)))
	v250 = v248 << (uint(int32(3)) % 32)
	if v250 == int32(0) {
		goto L25
	} else {
		goto L52
	}
L30:
	;
	v165 = v149
	v166 = v148
	v167 = v14 + int32(504)
	v170 = int32(60)
	v172 = int32(0)
	goto L31
L31:
	;
	v175 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 8)))
	if v175 == int64(0) {
		v235 = v165
		v236 = v166
		goto L33
	} else {
		goto L34
	}
L32:
	;
	goto L25
L33:
	;
	v245 = v172 + int32(1)
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 644, 4)))
	if base.Ui32(v245) < base.Ui32(v246) {
		v165 = v235
		v166 = v236
		v167 = v167 + int32(8)
		v170 = v170 + int32(120)
		v172 = v245
		goto L31
	} else {
		goto L51
	}
L34:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 112, 4)))
	v179 = v178 + v170
	v181 = v179 + int32(16)
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4)))
	if v182 == int32(0) {
		v235 = v165
		v236 = v166
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 340, 4)))
	v188 = F___pthread_mutex_lock(m, int32(27406612))
	mBase = m.M
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4)))
	v193 = v186 + v185 + int32(1)
	v194 = F_my_hash_search(m, int32(27501520), v190, v193)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L1
	} else {
		goto L38
	}
L36:
	;
	v232 = F___pthread_mutex_unlock(m, int32(27406612))
	mBase = m.M
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
	v235 = v234
	v236 = v233
	goto L33
L37:
	;
	v213 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 584, 8)))
	v214 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 584, 8))) = v213 + v214
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 32, 4)))
	v219 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 10192, 8)))
	v220 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 600, 8)))
	if v219 != v220 {
		goto L48
	} else {
		goto L49
	}
L38:
	;
	if v194 != 0 {
		v212 = v194
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v198 = F_my_malloc(m, int32(608), int32(48))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L1
	} else {
		goto L40
	}
L40:
	;
	if v198 == int32(0) {
		goto L36
	} else {
		goto L41
	}
L41:
	;
	if v193 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4)))
	base.MemoryCopy(m, v198, v202, v193)
	goto L44
L43:
	;
	goto L44
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 580, 4))) = v193
	v206 = F_my_hash_insert(m, int32(27501520), v198)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L1
	} else {
		goto L45
	}
L45:
	;
	if v206 == int32(0) {
		v212 = v198
		goto L37
	} else {
		goto L46
	}
L46:
	;
	F_my_free(m, v198)
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L1
	} else {
		goto L47
	}
L47:
	;
	goto L36
L48:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 600, 8))) = v219
	v223 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 592, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 592, 8))) = v223 + int64(1)
	goto L50
L49:
	;
	goto L50
L50:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 8))) = int64(0)
	goto L36
L51:
	;
	goto L32
L52:
	;
	base.MemoryFill(m, v14+int32(504), int32(0), v250)
	goto L25
L53:
	;
	v324 = l0 + int32(5216)
	v325 = F___pthread_mutex_lock(m, v324)
	mBase = m.M
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v326
	v328 = F___pthread_mutex_unlock(m, v324)
	mBase = m.M
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 476, 4)))
	if v329 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L54:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 72, 4)))
	if v272 == int32(0) {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v276 = l0 + int32(5112)
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1064, 4)))
	if v277 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v278 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 48, 8)))
	v279 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 48, 8))) = v278 + v279
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 256, 4)))
	v283 = v282
	goto L58
L57:
	;
	v283 = v269
	goto L58
L58:
	;
	v284 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 8)))
	v285 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 8))) = v284 + v285
	v288 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 8, 8)))
	v289 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 8, 8))) = v288 + v289
	v292 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 16, 8)))
	v293 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 16, 8))) = v292 + v293
	v296 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 24, 8)))
	v297 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 24, 8))) = v296 + v297
	v300 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 32, 8)))
	v301 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 32, 8))) = v300 + v301
	v304 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 40, 8)))
	v305 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 40, 8))) = v304 + v305
	v308 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 48, 8)))
	v309 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 48, 8))) = v308 + v309
	v312 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 56, 8)))
	v313 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 56, 8))) = v312 + v313
	v316 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 64, 8)))
	v317 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 64, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 64, 8))) = v316 + v317
	goto L53
L59:
	;
	F__Z16tc_release_tableP5TABLE(m, v13)
	mBase = m.M
	v442 = m.ExcPending
	if v442 != 0 {
		goto L1
	} else {
		goto L85
	}
L60:
	;
	v332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 527, 1))))
	if v332&int32(1) != 0 {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 340, 4)))
	v338 = m.T0[v337].(func(*base.Module, int32, int32) int32)(m, v14, int32(46))
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L1
	} else {
		goto L62
	}
L62:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 608, 4)))
	if v341 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v427 = F__ZN7handler8ha_resetEv(m, v14)
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		goto L1
	} else {
		goto L84
	}
L64:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 268, 4)))
	v346 = v341 << (uint(int32(2)) % 32)
	v347 = int32(4)
	v348 = v346 - v347
	if v348&v347 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 116, 4)))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 4)))
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353+v354<<(uint(int32(2))%32))), 0, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 164, 4)))
	if base.Ui32(int32(65536)) < base.Ui32(v359) {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	v368 = v344
	goto L67
L67:
	;
	if v348 == int32(0) {
		goto L63
	} else {
		goto L72
	}
L68:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 372, 4)))
	m.T0[v363].(func(*base.Module, int32))(m, v358)
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L1
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	v368 = v344 + int32(4)
	goto L67
L71:
	;
	goto L70
L72:
	;
	v373 = v368
	goto L73
L73:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 116, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 4)))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384+v385<<(uint(int32(2))%32))), 0, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 164, 4)))
	if base.Ui32(int32(65536)) < base.Ui32(v390) {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	goto L63
L75:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 4)))
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 372, 4)))
	m.T0[v394].(func(*base.Module, int32))(m, v389)
	mBase = m.M
	v396 = m.ExcPending
	if v396 != 0 {
		goto L1
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 116, 4)))
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373+int32(4))), 0, 4)))
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397+v400<<(uint(int32(2))%32))), 0, 4)))
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 164, 4)))
	if base.Ui32(int32(65536)) < base.Ui32(v405) {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	goto L77
L79:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 4)))
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 372, 4)))
	m.T0[v409].(func(*base.Module, int32))(m, v404)
	mBase = m.M
	v411 = m.ExcPending
	if v411 != 0 {
		goto L1
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	v413 = v373 + int32(8)
	if v413 != v344+v346 {
		v373 = v413
		goto L73
	} else {
		goto L83
	}
L82:
	;
	goto L81
L83:
	;
	goto L74
L84:
	;
	goto L59
L85:
	;
	return
}
func F__Z18ddl_log_update_xidP16st_ddl_log_statey(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v8 == int32(0) {
		m.G0 = v6 + int32(16)
		return
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = l1
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
		v15 = int32(8)
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
		v25 = F_my_pwrite(m, v14, v6+v15, v15, base.I64_extend_i32_u(v11*v19+int32(10)), int32(20))
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return
		} else {
			if v25 != 0 {
				m.G0 = v6 + int32(16)
				return
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
				v30 = F_my_sync(m, v28, int32(16))
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return
				} else {
					m.G0 = v6 + int32(16)
					return
				}
			}
		}
	}
}
func F__Z18dict_set_corruptedP5trx_tP12dict_index_tPKc(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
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
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int64
	_ = v108
	var v109 int64
	_ = v109
	var v111 int64
	_ = v111
	var v113 int64
	_ = v113
	var v116 int64
	_ = v116
	var v118 int64
	_ = v118
	var v120 int64
	_ = v120
	var v122 int64
	_ = v122
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int64
	_ = v155
	var v156 int64
	_ = v156
	var v158 int64
	_ = v158
	var v160 int64
	_ = v160
	var v163 int64
	_ = v163
	var v165 int64
	_ = v165
	var v167 int64
	_ = v167
	var v169 int64
	_ = v169
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v271 int32
	_ = v271
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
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
	var v310 int32
	_ = v310
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v344 int32
	_ = v344
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v389 int64
	_ = v389
	var v393 int32
	_ = v393
	var v404 int32
	_ = v404
	var v405 int64
	_ = v405
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v422 int32
	_ = v422
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v459 int32
	_ = v459
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(928)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 920, 4))) = l2
	v16 = v12 + int32(200)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 688, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 160, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = l0
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = v12 + int32(232)
	v31 = v12 + int32(364)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 176, 4))) = v31
	v34 = v12 + int32(372)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 168, 4))) = v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 164, 4))) = v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 172, 4))) = v31
	goto L1
L1:
	;
	base.MemoryFill(m, v12+int32(152), int32(0), int32(44))
	F__ZN10dict_sys_t4lockEv(m)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L2
	} else {
		goto L3
	}
L2:
	;
	return
L3:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v45&int32(64) != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L60
L5:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 48, 2))))
	v51 = v49 | int32(2048)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 48, 2))) = uint16(v51)
	goto L4
L6:
	;
	goto L7
L7:
	;
	if v45&int32(1024) != 0 {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621234, 0, 1))))
	if v56 == int32(1) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v45 | int32(1024)
	goto L4
L10:
	;
	goto L11
L11:
	;
	goto L12
L12:
	;
	v63 = F__ZL20mem_heap_create_funcmm(m, int32(624))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	F__ZN2ib5errorD2Ev(m, v350)
	mBase = m.M
	v412 = m.ExcPending
	if v412 != 0 {
		goto L2
	} else {
		goto L59
	}
L14:
	;
	v404 = int32(m.ExcTag)
	v405 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	F__ZN5mtr_tD2Ev(m, v16)
	mBase = m.M
	v409 = m.ExcPending
	if v409 != 0 {
		goto L2
	} else {
		goto L58
	}
L15:
	;
	v65 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 688, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 160, 4))) = v65
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 2))) = uint16(v65)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v65
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 712, 4))) = v65
	v82 = v12 + int32(364)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 176, 4))) = v82
	v85 = v12 + int32(372)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 168, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 164, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 172, 4))) = v82
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 6, 1))))
	v91 = v89 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 6, 1))) = uint8(v91)
	goto L16
L16:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v93 | int32(1024)
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741880, 0, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 92, 4)))
	v101 = F__ZL13dtuple_createP16mem_block_info_tm(m, v63, int32(2))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L14
	} else {
		goto L17
	}
L17:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 4)))
	v105 = F__ZL14mem_heap_allocP16mem_block_info_tm(m, v63, int32(8))
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L14
	} else {
		goto L18
	}
L18:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 8)))
	v109 = int64(56)
	v111 = int64(65280)
	v113 = int64(40)
	v116 = int64(16711680)
	v118 = int64(24)
	v120 = int64(4278190080)
	v122 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8))) = v108<<(uint(v109)%64) | v108&v111<<(uint(v113)%64) | (v108&v116<<(uint(v118)%64) | v108&v120<<(uint(v122)%64)) | (int64(base.Ui64(v108)>>(uint(v122)%64))&v120 | int64(base.Ui64(v108)>>(uint(v118)%64))&v116 | (int64(base.Ui64(v108)>>(uint(v113)%64))&v111 | int64(base.Ui64(v108)>>(uint(v109)%64))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4))) = v105
	v146 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 4))) = v146
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 1))))
	v150 = v148 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 1))) = uint8(v150)
	v153 = F__ZL14mem_heap_allocP16mem_block_info_tm(m, v63, v146)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L14
	} else {
		goto L19
	}
L19:
	;
	v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v156 = int64(56)
	v158 = int64(65280)
	v160 = int64(40)
	v163 = int64(16711680)
	v165 = int64(24)
	v167 = int64(4278190080)
	v169 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 8))) = v155<<(uint(v156)%64) | v155&v158<<(uint(v160)%64) | (v155&v163<<(uint(v165)%64) | v155&v167<<(uint(v169)%64)) | (int64(base.Ui64(v155)>>(uint(v169)%64))&v167 | int64(base.Ui64(v155)>>(uint(v165)%64))&v163 | (int64(base.Ui64(v155)>>(uint(v160)%64))&v158 | int64(base.Ui64(v155)>>(uint(v156)%64))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 20, 4))) = v153
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 28, 4))) = int32(8)
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 24, 1))))
	v197 = v195 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 24, 1))) = uint8(v197)
	goto L21
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 152, 4))) = v99
	v288 = F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t(m, v12+int32(152), v101, int32(4), int32(2), v16)
	mBase = m.M
	v289 = m.ExcPending
	if v289 != 0 {
		goto L14
	} else {
		goto L32
	}
L21:
	;
	v211 = int32(2)
	v215 = int32(0)
	v216 = int32(16)
	goto L24
L23:
	;
	goto L20
L24:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 4)))
	v221 = v220 + v216
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 40, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222+v215)), 0, 4)))
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 4, 1))))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4)))
	v229 = v225 | v226&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4))) = v229
	v232 = v221 - int32(4)
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4))) = v233
	v237 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 5, 2))))
	v240 = v229&int32(-16776961) | v237<<(uint(int32(8))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4))) = v240
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 4, 4)))
	v247 = v240&int32(-117440513) | v244&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4))) = v247
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4))) = v247&int32(-939524097) | v251&int32(939524096)
	v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 25, 1))))
	if v256&int32(16) == int32(0) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L23
L26:
	;
	v271 = v211 - int32(1)
	if v271 != 0 {
		v211 = v271
		v215 = v215 + int32(12)
		v216 = v216 + int32(20)
		goto L24
	} else {
		goto L29
	}
L27:
	;
	if v225 != int32(14) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4))) = v233 | int32(2048)
	goto L26
L29:
	;
	goto L25
L30:
	;
	F__ZN5mtr_t6commitEv(m, v16)
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L14
	} else {
		goto L38
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 196, 4))) = int32(8608625)
	goto L30
L32:
	;
	if v288 != 0 {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v290 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 180, 2))))
	v291 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 2, 2))))
	if v290 != v291 {
		goto L31
	} else {
		goto L34
	}
L34:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 156, 4)))
	v297 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v293, int32(6), v12+int32(12))
	mBase = m.M
	v298 = m.ExcPending
	if v298 != 0 {
		goto L14
	} else {
		goto L35
	}
L35:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	if v299 != int32(4) {
		goto L31
	} else {
		goto L36
	}
L36:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 164, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v309 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, v16, v302, v297+v293, int32(base.Ui32(v304)>>(uint(int32(6))%32))&int32(255))
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L14
	} else {
		goto L37
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 196, 4))) = int32(8691151)
	goto L30
L38:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 4)))
	if v321 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v324 = v321
	goto L42
L40:
	;
	goto L41
L41:
	;
	v344 = v12 + int32(12)
	base.MemoryFill(m, v344, int32(0), int32(140))
	v350 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v344)
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L14
	} else {
		goto L46
	}
L42:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v63, v324)
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L14
	} else {
		goto L44
	}
L43:
	;
	goto L41
L44:
	;
	if v331 != 0 {
		v324 = v331
		goto L42
	} else {
		goto L45
	}
L45:
	;
	goto L43
L46:
	;
	goto L47
L47:
	;
	v354 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v350, v12+int32(196))
	mBase = m.M
	v355 = m.ExcPending
	if v355 != 0 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	goto L13
L49:
	;
	v388 = int32(m.ExcTag)
	v389 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	F__ZN2ib5errorD2Ev(m, v350)
	mBase = m.M
	v393 = m.ExcPending
	if v393 != 0 {
		goto L14
	} else {
		goto L57
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 924, 4))) = int32(8922458)
	v360 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v354, v12+int32(924))
	mBase = m.M
	v361 = m.ExcPending
	if v361 != 0 {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v364 = F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m, v360, l1+int32(12))
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L49
	} else {
		goto L52
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 924, 4))) = int32(8924473)
	v370 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v364, v12+int32(924))
	mBase = m.M
	v371 = m.ExcPending
	if v371 != 0 {
		goto L49
	} else {
		goto L53
	}
L53:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v375 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v370, v372+int32(12))
	mBase = m.M
	v376 = m.ExcPending
	if v376 != 0 {
		goto L49
	} else {
		goto L54
	}
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 924, 4))) = int32(8921872)
	v381 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v375, v12+int32(924))
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L49
	} else {
		goto L55
	}
L55:
	;
	v385 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v381, v12+int32(920))
	mBase = m.M
	v386 = m.ExcPending
	if v386 != 0 {
		goto L49
	} else {
		goto L56
	}
L56:
	;
	goto L48
L57:
	;
	{
		m.ExcTag = uint32(v388)
		m.ExcVals[0] = uint64(v389)
		m.ExcPending = 1
	}
	goto L14
L58:
	;
	{
		m.ExcTag = uint32(v404)
		m.ExcVals[0] = uint64(v405)
		m.ExcPending = 1
	}
	goto L2
L59:
	;
	goto L4
L60:
	;
	v422 = int32(18741824)
	goto L64
L61:
	;
	F__ZN5mtr_tD2Ev(m, v16)
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L2
	} else {
		goto L76
	}
L63:
	;
	goto L61
L64:
	;
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v434 = int32(1)
	v438 = v433 & int32(2147483647)
	if v438 != v434 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	if v445 != 0 {
		goto L73
	} else {
		goto L74
	}
L66:
	;
	v441 = v433 - v434
	goto L68
L67:
	;
	v441 = int32(0)
	goto L68
L68:
	;
	if v438 != int32(2147483647) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v445 = v441
	goto L71
L70:
	;
	v445 = int32(0)
	goto L71
L71:
	;
	v447 = base.AtomicRmwCmpxchg32(m, v422, int32(0), v433, v445)
	if v447 != v433 {
		goto L64
	} else {
		goto L72
	}
L72:
	;
	goto L65
L73:
	;
	goto L63
L74:
	;
	v449 = int32(0)
	if base.B2i32(v432 == v449)&base.B2i32(v449 <= v433) != 0 {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	F___wasilibc_futex_wake_wasix(m, v422, v438)
	mBase = m.M
	goto L73
L76:
	;
	m.G0 = v12 + int32(928)
	return
}
func F__Z18get_table_categoryRK12Lex_ident_dbRK15Lex_ident_table(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int64
	_ = v11
	var v13 int64
	_ = v13
	var v16 int64
	_ = v16
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v38 int64
	_ = v38
	var v40 int64
	_ = v40
	var v43 int64
	_ = v43
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int64
	_ = v59
	var v61 int64
	_ = v61
	var v65 int64
	_ = v65
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v178 int32
	_ = v178
	var v185 int32
	_ = v185
	var v192 int32
	_ = v192
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v227 int64
	_ = v227
	var v229 int64
	_ = v229
	var v233 int64
	_ = v233
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v247 int64
	_ = v247
	var v249 int64
	_ = v249
	var v253 int64
	_ = v253
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v268 int32
	_ = v268
	var v269 int64
	_ = v269
	var v271 int64
	_ = v271
	var v275 int64
	_ = v275
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v6 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v61 = int64(32)
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632632, 0, 8)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 108, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
	v73 = m.T0[v72].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v58, base.I32_wrap_i64(v59), base.I32_wrap_i64(int64(base.Ui64(v59)>>(uint(v61)%64))), base.I32_wrap_i64(v65), base.I32_wrap_i64(int64(base.Ui64(v65)>>(uint(v61)%64))), int32(0))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L3
	} else {
		goto L11
	}
L2:
	;
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632616, 0, 8)))
	v13 = int64(32)
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v11), base.I32_wrap_i64(int64(base.Ui64(v11)>>(uint(v13)%64))), base.I32_wrap_i64(v16), base.I32_wrap_i64(int64(base.Ui64(v16)>>(uint(v13)%64))), int32(0))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v25 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(7)
L6:
	;
	goto L7
L7:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v33 == int32(0) {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632624, 0, 8)))
	v40 = int64(32)
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v38), base.I32_wrap_i64(int64(base.Ui64(v38)>>(uint(v40)%64))), base.I32_wrap_i64(v43), base.I32_wrap_i64(int64(base.Ui64(v43)>>(uint(v40)%64))), int32(0))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L3
	} else {
		goto L9
	}
L9:
	;
	if v52 != 0 {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	return int32(8)
L11:
	;
	if v73 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return int32(2)
L13:
	;
	goto L14
L14:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v78 == int32(4) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	return v288
L16:
	;
	v224 = int32(5)
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v227 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v229 = int64(32)
	v233 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632640, 0, 8)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 108, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 4, 4)))
	v241 = m.T0[v240].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v226, base.I32_wrap_i64(v227), base.I32_wrap_i64(int64(base.Ui64(v227)>>(uint(v229)%64))), base.I32_wrap_i64(v233), base.I32_wrap_i64(int64(base.Ui64(v233)>>(uint(v229)%64))), int32(0))
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L3
	} else {
		goto L49
	}
L17:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
	if v81&int32(223) != int32(80) {
		goto L16
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	if base.Ui32(v78) < base.Ui32(int32(5)) {
		goto L16
	} else {
		goto L24
	}
L20:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1, 1))))
	if v86&int32(223) != int32(82) {
		goto L16
	} else {
		goto L21
	}
L21:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 2, 1))))
	if v91&int32(223) != int32(79) {
		goto L16
	} else {
		goto L22
	}
L22:
	;
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 3, 1))))
	if v96&int32(223) != int32(67) {
		goto L16
	} else {
		goto L23
	}
L23:
	;
	return int32(3)
L24:
	;
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
	v107 = v105 & int32(223)
	switch v107 - int32(69) {
	case 0:
		goto L26
	default:
		goto L25
	case 3:
		goto L28
	case 15:
		goto L27
	}
L25:
	;
	if base.Ui32(v78) < base.Ui32(int32(7)) {
		goto L16
	} else {
		goto L39
	}
L26:
	;
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1, 1))))
	if v144&int32(223) != int32(86) {
		goto L25
	} else {
		goto L35
	}
L27:
	;
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1, 1))))
	if v127&int32(223) != int32(73) {
		goto L25
	} else {
		goto L32
	}
L28:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1, 1))))
	if v110&int32(223) != int32(69) {
		goto L25
	} else {
		goto L29
	}
L29:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 2, 1))))
	if v115&int32(223) != int32(76) {
		goto L25
	} else {
		goto L30
	}
L30:
	;
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 3, 1))))
	if v120&int32(223) != int32(80) {
		goto L25
	} else {
		goto L31
	}
L31:
	;
	return int32(3)
L32:
	;
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 2, 1))))
	if v132&int32(223) != int32(77) {
		goto L25
	} else {
		goto L33
	}
L33:
	;
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 3, 1))))
	if v137&int32(223) != int32(69) {
		goto L25
	} else {
		goto L34
	}
L34:
	;
	return int32(3)
L35:
	;
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 2, 1))))
	if v149&int32(223) != int32(69) {
		goto L25
	} else {
		goto L36
	}
L36:
	;
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 3, 1))))
	if v154&int32(223) != int32(78) {
		goto L25
	} else {
		goto L37
	}
L37:
	;
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 1))))
	if v159&int32(223) != int32(84) {
		goto L25
	} else {
		goto L38
	}
L38:
	;
	return int32(3)
L39:
	;
	v168 = v77 + v78
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168-int32(5))), 0, 1))))
	if v171&int32(223) != int32(83) {
		goto L16
	} else {
		goto L40
	}
L40:
	;
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168-int32(4))), 0, 1))))
	if v178&int32(223) != int32(84) {
		goto L16
	} else {
		goto L41
	}
L41:
	;
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168-int32(3))), 0, 1))))
	if v185&int32(223) != int32(65) {
		goto L16
	} else {
		goto L42
	}
L42:
	;
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168-int32(2))), 0, 1))))
	if v192&int32(223) != int32(84) {
		goto L16
	} else {
		goto L43
	}
L43:
	;
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168-int32(1))), 0, 1))))
	if v199&int32(223) != int32(83) {
		goto L16
	} else {
		goto L44
	}
L44:
	;
	v204 = int32(4)
	if v107 != int32(73) {
		v288 = v204
		goto L15
	} else {
		goto L45
	}
L45:
	;
	v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1, 1))))
	if v207&int32(223) != int32(78) {
		v288 = v204
		goto L15
	} else {
		goto L46
	}
L46:
	;
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 2, 1))))
	if v212&int32(223) != int32(78) {
		v288 = v204
		goto L15
	} else {
		goto L47
	}
L47:
	;
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 3, 1))))
	if v217&int32(223) != int32(79) {
		v288 = v204
		goto L15
	} else {
		goto L48
	}
L48:
	;
	goto L16
L49:
	;
	if v241 == int32(0) {
		v288 = v224
		goto L15
	} else {
		goto L50
	}
L50:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v247 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v249 = int64(32)
	v253 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632648, 0, 8)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 108, 4)))
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 4, 4)))
	v261 = m.T0[v260].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v246, base.I32_wrap_i64(v247), base.I32_wrap_i64(int64(base.Ui64(v247)>>(uint(v249)%64))), base.I32_wrap_i64(v253), base.I32_wrap_i64(int64(base.Ui64(v253)>>(uint(v249)%64))), int32(0))
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L3
	} else {
		goto L51
	}
L51:
	;
	if v261 == int32(0) {
		v288 = v224
		goto L15
	} else {
		goto L52
	}
L52:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v269 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v271 = int64(32)
	v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632656, 0, 8)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 108, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 4, 4)))
	v283 = m.T0[v282].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v268, base.I32_wrap_i64(v269), base.I32_wrap_i64(int64(base.Ui64(v269)>>(uint(v271)%64))), base.I32_wrap_i64(v275), base.I32_wrap_i64(int64(base.Ui64(v275)>>(uint(v271)%64))), int32(0))
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L3
	} else {
		goto L53
	}
L53:
	;
	if v283 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v285 = int32(6)
	goto L56
L55:
	;
	v285 = int32(5)
	goto L56
L56:
	;
	v288 = v285
	goto L15
}
func F__Z18make_schema_selectP3THDP13st_select_lexP15st_schema_table(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v56 int64
	_ = v56
	var v57 int64
	_ = v57
	var v62 int64
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	v10 = m.G0
	v11 = int32(1)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18632616, 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18632620, 0, 4)))
	v17 = F_strmake_root(m, v12, v14, v16)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		if v17 == int32(0) {
			v79 = v11
			return v79
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			v26 = F_strmake_root(m, v23, v24, v25)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				if v26 == int32(0) {
					v79 = v11
					return v79
				} else {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
					v31 = m.T0[v30].(func(*base.Module, int32, int32) int32)(m, l0, l2)
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						return int32(0)
					} else {
						if v31 != 0 {
							v79 = v11
							return v79
						} else {
							v33 = m.G1
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(372))), 0, 4)))
							v38 = F_thd_alloc(m, v36, int32(20))
							mBase = m.M
							v39 = m.ExcPending
							if v39 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v45 = m.ExcPending
								if v45 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v38 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4))) = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4))) = v25
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4))) = v26
									v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
									v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7192, 8)))
									if v57&int64(16) == int64(0) {
										v62 = base.I64_extend_i32_u(v17) | base.I64_extend_i32_u(v16)<<(uint(int64(32))%64)
									} else {
										v62 = v56
									}
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 8))) = v62
								} else {
								}
								v64 = int32(0)
								v66 = int32(3)
								v70 = F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string(m, l1, l0, v38, v64, v64, v66, v66, v64, v64)
								mBase = m.M
								v71 = m.ExcPending
								if v71 != 0 {
									return int32(0)
								} else {
									if v70 == int32(0) {
										v79 = v11
									} else {
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 324, 4)))
										v75 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 232, 1))) = uint8(v75)
										v79 = int32(0)
									}
									return v79
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__Z18mem_heap_add_blockP16mem_block_info_tm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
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
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(24))), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v13 != 0 {
		v15 = v12 - int32(200)
		if base.Ui32(l1) <= base.Ui32(v15) {
			v30 = v15
			v32 = v10 << (uint(int32(1)) % 32)
			if base.Ui32(v32) < base.Ui32(v30) {
				v34 = v32
			} else {
				v34 = v30
			}
			if base.Ui32(l1) < base.Ui32(v34) {
				v36 = v34
			} else {
				v36 = l1
			}
			v37 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, l0, v36, v13)
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				return int32(0)
			} else {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v40 = v37 + v39
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = v7
				v42 = v39 + v7
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4))) = v43
				if v43 != 0 {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v45)), 0, 4))) = v37
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4))) = v37
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v7 == v49 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v37
				} else {
				}
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v52 + int32(1)
				return v37
			}
		} else {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8768781), int32(8703997), int32(348))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	} else {
		if base.Ui32(int32(16383)) < base.Ui32(v12) {
			v29 = int32(8000)
		} else {
			v29 = v12 - int32(200)
		}
		v30 = v29
		v32 = v10 << (uint(int32(1)) % 32)
		if base.Ui32(v32) < base.Ui32(v30) {
			v34 = v32
		} else {
			v34 = v30
		}
		if base.Ui32(l1) < base.Ui32(v34) {
			v36 = v34
		} else {
			v36 = l1
		}
		v37 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, l0, v36, v13)
		mBase = m.M
		v38 = m.ExcPending
		if v38 != 0 {
			return int32(0)
		} else {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v40 = v37 + v39
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = v7
			v42 = v39 + v7
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4))) = v43
			if v43 != 0 {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v45)), 0, 4))) = v37
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4))) = v37
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v7 == v49 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v37
			} else {
			}
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v52 + int32(1)
			return v37
		}
	}
}
func F__Z18os_file_write_funcRK9IORequestPKciPKvym(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int64
	_ = v26
	var v28 int64
	_ = v28
	var v30 int64
	_ = v30
	var v32 int64
	_ = v32
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v45 int64
	_ = v45
	var v47 int64
	_ = v47
	var v49 int64
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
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
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v233 int64
	_ = v233
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int64
	_ = v258
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	v7 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(176)
	m.G0 = v11
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 160, 8))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 168, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = l5
	v19 = base.AtomicRmwAdd32(m, v7, int32(27618868), int32(1))
	v22 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569468), int32(0), 4)))))
	if v22&int32(16384) != 0 {
		v26 = int64(1)
		v28 = base.AtomicRmwAdd64(m, int32(10584), int32(27550640), v26)
		v30 = v28 + v26
		v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27561232, 0, 8)))
		if base.Ui64(v32) < base.Ui64(v30) {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27561232, 0, 8))) = v30
		} else {
		}
		v38 = F__ZL10os_file_ioRK9IORequestiPvmyP7dberr_t(m, l0, l2, l3, l5, l4, v11+int32(152))
		mBase = m.M
		v41 = m.ExcPending
		if v41 != 0 {
			return int32(0)
		} else {
			v45 = base.AtomicRmwAdd64(m, int32(10584), int32(27550640), int64(-1))
			v47 = v45 - int64(1)
			v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27561240, 0, 8)))
			if base.Ui64(v49) <= base.Ui64(v47) {
				v58 = v38
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27561240, 0, 8))) = v47
				v58 = v38
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 148, 4))) = v58
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4)))
			if v58 == v61 {
				v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 152, 4)))
				m.G0 = v11 + int32(176)
				return v272
			} else {
				v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27618876, 0, 1))))
				if v64&int32(1) != 0 {
					v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 152, 4)))
					m.G0 = v11 + int32(176)
					return v272
				} else {
					v68 = v11 + int32(8)
					base.MemoryFill(m, v68, int32(0), int32(140))
					v74 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v68)
					mBase = m.M
					v75 = m.ExcPending
					if v75 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))) = int32(8923451)
						v80 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v74, v11+int32(172))
						mBase = m.M
						v81 = m.ExcPending
						if v81 != 0 {
							v133 = int32(m.ExcTag)
							v134 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							F__ZN2ib5errorD2Ev(m, v74)
							mBase = m.M
							v138 = m.ExcPending
							if v138 != 0 {
							} else {
								{
									m.ExcTag = uint32(v133)
									m.ExcVals[0] = uint64(v134)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v84 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v80, v11+int32(168))
							mBase = m.M
							v85 = m.ExcPending
							if v85 != 0 {
								v133 = int32(m.ExcTag)
								v134 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								F__ZN2ib5errorD2Ev(m, v74)
								mBase = m.M
								v138 = m.ExcPending
								if v138 != 0 {
								} else {
									{
										m.ExcTag = uint32(v133)
										m.ExcVals[0] = uint64(v134)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))) = int32(8918121)
								v90 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v84, v11+int32(172))
								mBase = m.M
								v91 = m.ExcPending
								if v91 != 0 {
									v133 = int32(m.ExcTag)
									v134 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v11
									F__ZN2ib5errorD2Ev(m, v74)
									mBase = m.M
									v138 = m.ExcPending
									if v138 != 0 {
									} else {
										{
											m.ExcTag = uint32(v133)
											m.ExcVals[0] = uint64(v134)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v94 = F__ZN2ib6loggerlsIyEERS0_RKT_(m, v90, v11+int32(160))
									mBase = m.M
									v95 = m.ExcPending
									if v95 != 0 {
										v133 = int32(m.ExcTag)
										v134 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v11
										F__ZN2ib5errorD2Ev(m, v74)
										mBase = m.M
										v138 = m.ExcPending
										if v138 != 0 {
										} else {
											{
												m.ExcTag = uint32(v133)
												m.ExcVals[0] = uint64(v134)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))) = int32(8930938)
										v100 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v94, v11+int32(172))
										mBase = m.M
										v101 = m.ExcPending
										if v101 != 0 {
											v133 = int32(m.ExcTag)
											v134 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v11
											F__ZN2ib5errorD2Ev(m, v74)
											mBase = m.M
											v138 = m.ExcPending
											if v138 != 0 {
											} else {
												{
													m.ExcTag = uint32(v133)
													m.ExcVals[0] = uint64(v134)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											v104 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v100, v11+int32(156))
											mBase = m.M
											v105 = m.ExcPending
											if v105 != 0 {
												v133 = int32(m.ExcTag)
												v134 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v11
												F__ZN2ib5errorD2Ev(m, v74)
												mBase = m.M
												v138 = m.ExcPending
												if v138 != 0 {
												} else {
													{
														m.ExcTag = uint32(v133)
														m.ExcVals[0] = uint64(v134)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))) = int32(8917033)
												v110 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v104, v11+int32(172))
												mBase = m.M
												v111 = m.ExcPending
												if v111 != 0 {
													v133 = int32(m.ExcTag)
													v134 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v11
													F__ZN2ib5errorD2Ev(m, v74)
													mBase = m.M
													v138 = m.ExcPending
													if v138 != 0 {
													} else {
														{
															m.ExcTag = uint32(v133)
															m.ExcVals[0] = uint64(v134)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													v114 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v110, v11+int32(148))
													mBase = m.M
													v115 = m.ExcPending
													if v115 != 0 {
														v133 = int32(m.ExcTag)
														v134 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v11
														F__ZN2ib5errorD2Ev(m, v74)
														mBase = m.M
														v138 = m.ExcPending
														if v138 != 0 {
														} else {
															{
																m.ExcTag = uint32(v133)
																m.ExcVals[0] = uint64(v134)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))) = int32(8920537)
														v120 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v114, v11+int32(172))
														mBase = m.M
														v121 = m.ExcPending
														if v121 != 0 {
															v133 = int32(m.ExcTag)
															v134 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v11
															F__ZN2ib5errorD2Ev(m, v74)
															mBase = m.M
															v138 = m.ExcPending
															if v138 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v133)
																	m.ExcVals[0] = uint64(v134)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															v122 = m.G1
															v123 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v120, v122)
															mBase = m.M
															v124 = m.ExcPending
															if v124 != 0 {
																v133 = int32(m.ExcTag)
																v134 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v11
																F__ZN2ib5errorD2Ev(m, v74)
																mBase = m.M
																v138 = m.ExcPending
																if v138 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v133)
																		m.ExcVals[0] = uint64(v134)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))) = int32(8856094)
																v129 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v123, v11+int32(172))
																mBase = m.M
																v130 = m.ExcPending
																if v130 != 0 {
																	v133 = int32(m.ExcTag)
																	v134 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v11
																	F__ZN2ib5errorD2Ev(m, v74)
																	mBase = m.M
																	v138 = m.ExcPending
																	if v138 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v133)
																			m.ExcVals[0] = uint64(v134)
																			m.ExcPending = 1
																		}
																	}
																	return int32(0)
																} else {
																	F__ZN2ib5errorD2Ev(m, v74)
																	mBase = m.M
																	v141 = m.ExcPending
																	if v141 != 0 {
																		return int32(0)
																	} else {
																		v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
																		v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
																		if v146 == int32(0) {
																			v150 = int32(18772168)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v150
																			v153 = v150
																		} else {
																			v153 = v146
																		}
																		v155 = v142 >> (uint(int32(31)) % 32)
																		v157 = v142 ^ v155 - v155
																		if base.Ui32(v157) <= base.Ui32(int32(79)) {
																			v161 = v157
																		} else {
																			v161 = int32(0)
																		}
																		v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161<<(uint(int32(1))%32))), 8390192, 2))))
																		v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 20, 4)))
																		v168 = F___lctrans_impl(m, v164+int32(8388608), v167)
																		mBase = m.M
																		if v168 != 0 {
																			v170 = v11 + int32(8)
																			base.MemoryFill(m, v170, int32(0), int32(140))
																			v176 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v170)
																			mBase = m.M
																			v177 = m.ExcPending
																			if v177 != 0 {
																				return int32(0)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))) = int32(8920583)
																				v182 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v176, v11+int32(172))
																				mBase = m.M
																				v183 = m.ExcPending
																				if v183 != 0 {
																					v232 = int32(m.ExcTag)
																					v233 = int64(m.ExcVals[0])
																					m.ExcPending = 0
																					m.G0 = v11
																					F__ZN2ib5errorD2Ev(m, v176)
																					mBase = m.M
																					v237 = m.ExcPending
																					if v237 != 0 {
																					} else {
																						{
																							m.ExcTag = uint32(v232)
																							m.ExcVals[0] = uint64(v233)
																							m.ExcPending = 1
																						}
																					}
																					return int32(0)
																				} else {
																					v184 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v182, v122)
																					mBase = m.M
																					v185 = m.ExcPending
																					if v185 != 0 {
																						v232 = int32(m.ExcTag)
																						v233 = int64(m.ExcVals[0])
																						m.ExcPending = 0
																						m.G0 = v11
																						F__ZN2ib5errorD2Ev(m, v176)
																						mBase = m.M
																						v237 = m.ExcPending
																						if v237 != 0 {
																						} else {
																							{
																								m.ExcTag = uint32(v232)
																								m.ExcVals[0] = uint64(v233)
																								m.ExcPending = 1
																							}
																						}
																						return int32(0)
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))) = int32(8911666)
																						v190 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v184, v11+int32(172))
																						mBase = m.M
																						v191 = m.ExcPending
																						if v191 != 0 {
																							v232 = int32(m.ExcTag)
																							v233 = int64(m.ExcVals[0])
																							m.ExcPending = 0
																							m.G0 = v11
																							F__ZN2ib5errorD2Ev(m, v176)
																							mBase = m.M
																							v237 = m.ExcPending
																							if v237 != 0 {
																							} else {
																								{
																									m.ExcTag = uint32(v232)
																									m.ExcVals[0] = uint64(v233)
																									m.ExcPending = 1
																								}
																							}
																							return int32(0)
																						} else {
																							v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
																							v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
																							if v196 == int32(0) {
																								v200 = int32(18772168)
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v200
																								v203 = v200
																							} else {
																								v203 = v196
																							}
																							v205 = v192 >> (uint(int32(31)) % 32)
																							v207 = v192 ^ v205 - v205
																							if base.Ui32(v207) <= base.Ui32(int32(79)) {
																								v211 = v207
																							} else {
																								v211 = int32(0)
																							}
																							v214 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211<<(uint(int32(1))%32))), 8390192, 2))))
																							v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 20, 4)))
																							v218 = F___lctrans_impl(m, v214+int32(8388608), v217)
																							mBase = m.M
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v218
																							v222 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v190, v11+int32(4))
																							mBase = m.M
																							v223 = m.ExcPending
																							if v223 != 0 {
																								v232 = int32(m.ExcTag)
																								v233 = int64(m.ExcVals[0])
																								m.ExcPending = 0
																								m.G0 = v11
																								F__ZN2ib5errorD2Ev(m, v176)
																								mBase = m.M
																								v237 = m.ExcPending
																								if v237 != 0 {
																								} else {
																									{
																										m.ExcTag = uint32(v232)
																										m.ExcVals[0] = uint64(v233)
																										m.ExcPending = 1
																									}
																								}
																								return int32(0)
																							} else {
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))) = int32(8912782)
																								v228 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v222, v11+int32(172))
																								mBase = m.M
																								v229 = m.ExcPending
																								if v229 != 0 {
																									v232 = int32(m.ExcTag)
																									v233 = int64(m.ExcVals[0])
																									m.ExcPending = 0
																									m.G0 = v11
																									F__ZN2ib5errorD2Ev(m, v176)
																									mBase = m.M
																									v237 = m.ExcPending
																									if v237 != 0 {
																									} else {
																										{
																											m.ExcTag = uint32(v232)
																											m.ExcVals[0] = uint64(v233)
																											m.ExcPending = 1
																										}
																									}
																									return int32(0)
																								} else {
																									F__ZN2ib5errorD2Ev(m, v176)
																									mBase = m.M
																									v240 = m.ExcPending
																									if v240 != 0 {
																										return int32(0)
																									} else {
																										v243 = v176
																										base.MemoryFill(m, v11+int32(8), int32(0), int32(140))
																										v251 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v11+int32(8))
																										mBase = m.M
																										v252 = m.ExcPending
																										if v252 != 0 {
																											v256 = v243
																											v257 = int32(m.ExcTag)
																											v258 = int64(m.ExcVals[0])
																											m.ExcPending = 0
																											m.G0 = v11
																											F__ZN2ib4infoD2Ev(m, v256)
																											mBase = m.M
																											v262 = m.ExcPending
																											if v262 != 0 {
																											} else {
																												{
																													m.ExcTag = uint32(v257)
																													m.ExcVals[0] = uint64(v258)
																													m.ExcPending = 1
																												}
																											}
																											return int32(0)
																										} else {
																											v254 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v251, int32(18756536))
																											mBase = m.M
																											v255 = m.ExcPending
																											if v255 != 0 {
																												v256 = v251
																												v257 = int32(m.ExcTag)
																												v258 = int64(m.ExcVals[0])
																												m.ExcPending = 0
																												m.G0 = v11
																												F__ZN2ib4infoD2Ev(m, v256)
																												mBase = m.M
																												v262 = m.ExcPending
																												if v262 != 0 {
																												} else {
																													{
																														m.ExcTag = uint32(v257)
																														m.ExcVals[0] = uint64(v258)
																														m.ExcPending = 1
																													}
																												}
																												return int32(0)
																											} else {
																												F__ZN2ib4infoD2Ev(m, v251)
																												mBase = m.M
																												v265 = m.ExcPending
																												if v265 != 0 {
																													return int32(0)
																												} else {
																													v267 = int32(1)
																													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27618876, 0, 1))) = uint8(v267)
																													v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 152, 4)))
																													m.G0 = v11 + int32(176)
																													return v272
																												}
																											}
																										}
																									}
																								}
																							}
																						}
																					}
																				}
																			}
																		} else {
																			v243 = v74
																			base.MemoryFill(m, v11+int32(8), int32(0), int32(140))
																			v251 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v11+int32(8))
																			mBase = m.M
																			v252 = m.ExcPending
																			if v252 != 0 {
																				v256 = v243
																				v257 = int32(m.ExcTag)
																				v258 = int64(m.ExcVals[0])
																				m.ExcPending = 0
																				m.G0 = v11
																				F__ZN2ib4infoD2Ev(m, v256)
																				mBase = m.M
																				v262 = m.ExcPending
																				if v262 != 0 {
																				} else {
																					{
																						m.ExcTag = uint32(v257)
																						m.ExcVals[0] = uint64(v258)
																						m.ExcPending = 1
																					}
																				}
																				return int32(0)
																			} else {
																				v254 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v251, int32(18756536))
																				mBase = m.M
																				v255 = m.ExcPending
																				if v255 != 0 {
																					v256 = v251
																					v257 = int32(m.ExcTag)
																					v258 = int64(m.ExcVals[0])
																					m.ExcPending = 0
																					m.G0 = v11
																					F__ZN2ib4infoD2Ev(m, v256)
																					mBase = m.M
																					v262 = m.ExcPending
																					if v262 != 0 {
																					} else {
																						{
																							m.ExcTag = uint32(v257)
																							m.ExcVals[0] = uint64(v258)
																							m.ExcPending = 1
																						}
																					}
																					return int32(0)
																				} else {
																					F__ZN2ib4infoD2Ev(m, v251)
																					mBase = m.M
																					v265 = m.ExcPending
																					if v265 != 0 {
																						return int32(0)
																					} else {
																						v267 = int32(1)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27618876, 0, 1))) = uint8(v267)
																						v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 152, 4)))
																						m.G0 = v11 + int32(176)
																						return v272
																					}
																				}
																			}
																		}
																	}
																}
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v55 = F__ZL10os_file_ioRK9IORequestiPvmyP7dberr_t(m, l0, l2, l3, l5, l4, v11+int32(152))
		mBase = m.M
		v56 = m.ExcPending
		if v56 != 0 {
			return int32(0)
		} else {
			v58 = v55
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 148, 4))) = v58
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4)))
			if v58 == v61 {
				v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 152, 4)))
				m.G0 = v11 + int32(176)
				return v272
			} else {
				v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27618876, 0, 1))))
				if v64&int32(1) != 0 {
					v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 152, 4)))
					m.G0 = v11 + int32(176)
					return v272
				} else {
					v68 = v11 + int32(8)
					base.MemoryFill(m, v68, int32(0), int32(140))
					v74 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v68)
					mBase = m.M
					v75 = m.ExcPending
					if v75 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))) = int32(8923451)
						v80 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v74, v11+int32(172))
						mBase = m.M
						v81 = m.ExcPending
						if v81 != 0 {
							v133 = int32(m.ExcTag)
							v134 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							F__ZN2ib5errorD2Ev(m, v74)
							mBase = m.M
							v138 = m.ExcPending
							if v138 != 0 {
							} else {
								{
									m.ExcTag = uint32(v133)
									m.ExcVals[0] = uint64(v134)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v84 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v80, v11+int32(168))
							mBase = m.M
							v85 = m.ExcPending
							if v85 != 0 {
								v133 = int32(m.ExcTag)
								v134 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								F__ZN2ib5errorD2Ev(m, v74)
								mBase = m.M
								v138 = m.ExcPending
								if v138 != 0 {
								} else {
									{
										m.ExcTag = uint32(v133)
										m.ExcVals[0] = uint64(v134)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))) = int32(8918121)
								v90 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v84, v11+int32(172))
								mBase = m.M
								v91 = m.ExcPending
								if v91 != 0 {
									v133 = int32(m.ExcTag)
									v134 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v11
									F__ZN2ib5errorD2Ev(m, v74)
									mBase = m.M
									v138 = m.ExcPending
									if v138 != 0 {
									} else {
										{
											m.ExcTag = uint32(v133)
											m.ExcVals[0] = uint64(v134)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v94 = F__ZN2ib6loggerlsIyEERS0_RKT_(m, v90, v11+int32(160))
									mBase = m.M
									v95 = m.ExcPending
									if v95 != 0 {
										v133 = int32(m.ExcTag)
										v134 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v11
										F__ZN2ib5errorD2Ev(m, v74)
										mBase = m.M
										v138 = m.ExcPending
										if v138 != 0 {
										} else {
											{
												m.ExcTag = uint32(v133)
												m.ExcVals[0] = uint64(v134)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))) = int32(8930938)
										v100 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v94, v11+int32(172))
										mBase = m.M
										v101 = m.ExcPending
										if v101 != 0 {
											v133 = int32(m.ExcTag)
											v134 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v11
											F__ZN2ib5errorD2Ev(m, v74)
											mBase = m.M
											v138 = m.ExcPending
											if v138 != 0 {
											} else {
												{
													m.ExcTag = uint32(v133)
													m.ExcVals[0] = uint64(v134)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											v104 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v100, v11+int32(156))
											mBase = m.M
											v105 = m.ExcPending
											if v105 != 0 {
												v133 = int32(m.ExcTag)
												v134 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v11
												F__ZN2ib5errorD2Ev(m, v74)
												mBase = m.M
												v138 = m.ExcPending
												if v138 != 0 {
												} else {
													{
														m.ExcTag = uint32(v133)
														m.ExcVals[0] = uint64(v134)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))) = int32(8917033)
												v110 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v104, v11+int32(172))
												mBase = m.M
												v111 = m.ExcPending
												if v111 != 0 {
													v133 = int32(m.ExcTag)
													v134 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v11
													F__ZN2ib5errorD2Ev(m, v74)
													mBase = m.M
													v138 = m.ExcPending
													if v138 != 0 {
													} else {
														{
															m.ExcTag = uint32(v133)
															m.ExcVals[0] = uint64(v134)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													v114 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v110, v11+int32(148))
													mBase = m.M
													v115 = m.ExcPending
													if v115 != 0 {
														v133 = int32(m.ExcTag)
														v134 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v11
														F__ZN2ib5errorD2Ev(m, v74)
														mBase = m.M
														v138 = m.ExcPending
														if v138 != 0 {
														} else {
															{
																m.ExcTag = uint32(v133)
																m.ExcVals[0] = uint64(v134)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))) = int32(8920537)
														v120 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v114, v11+int32(172))
														mBase = m.M
														v121 = m.ExcPending
														if v121 != 0 {
															v133 = int32(m.ExcTag)
															v134 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v11
															F__ZN2ib5errorD2Ev(m, v74)
															mBase = m.M
															v138 = m.ExcPending
															if v138 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v133)
																	m.ExcVals[0] = uint64(v134)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															v122 = m.G1
															v123 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v120, v122)
															mBase = m.M
															v124 = m.ExcPending
															if v124 != 0 {
																v133 = int32(m.ExcTag)
																v134 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v11
																F__ZN2ib5errorD2Ev(m, v74)
																mBase = m.M
																v138 = m.ExcPending
																if v138 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v133)
																		m.ExcVals[0] = uint64(v134)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))) = int32(8856094)
																v129 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v123, v11+int32(172))
																mBase = m.M
																v130 = m.ExcPending
																if v130 != 0 {
																	v133 = int32(m.ExcTag)
																	v134 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v11
																	F__ZN2ib5errorD2Ev(m, v74)
																	mBase = m.M
																	v138 = m.ExcPending
																	if v138 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v133)
																			m.ExcVals[0] = uint64(v134)
																			m.ExcPending = 1
																		}
																	}
																	return int32(0)
																} else {
																	F__ZN2ib5errorD2Ev(m, v74)
																	mBase = m.M
																	v141 = m.ExcPending
																	if v141 != 0 {
																		return int32(0)
																	} else {
																		v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
																		v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
																		if v146 == int32(0) {
																			v150 = int32(18772168)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v150
																			v153 = v150
																		} else {
																			v153 = v146
																		}
																		v155 = v142 >> (uint(int32(31)) % 32)
																		v157 = v142 ^ v155 - v155
																		if base.Ui32(v157) <= base.Ui32(int32(79)) {
																			v161 = v157
																		} else {
																			v161 = int32(0)
																		}
																		v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161<<(uint(int32(1))%32))), 8390192, 2))))
																		v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 20, 4)))
																		v168 = F___lctrans_impl(m, v164+int32(8388608), v167)
																		mBase = m.M
																		if v168 != 0 {
																			v170 = v11 + int32(8)
																			base.MemoryFill(m, v170, int32(0), int32(140))
																			v176 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v170)
																			mBase = m.M
																			v177 = m.ExcPending
																			if v177 != 0 {
																				return int32(0)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))) = int32(8920583)
																				v182 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v176, v11+int32(172))
																				mBase = m.M
																				v183 = m.ExcPending
																				if v183 != 0 {
																					v232 = int32(m.ExcTag)
																					v233 = int64(m.ExcVals[0])
																					m.ExcPending = 0
																					m.G0 = v11
																					F__ZN2ib5errorD2Ev(m, v176)
																					mBase = m.M
																					v237 = m.ExcPending
																					if v237 != 0 {
																					} else {
																						{
																							m.ExcTag = uint32(v232)
																							m.ExcVals[0] = uint64(v233)
																							m.ExcPending = 1
																						}
																					}
																					return int32(0)
																				} else {
																					v184 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v182, v122)
																					mBase = m.M
																					v185 = m.ExcPending
																					if v185 != 0 {
																						v232 = int32(m.ExcTag)
																						v233 = int64(m.ExcVals[0])
																						m.ExcPending = 0
																						m.G0 = v11
																						F__ZN2ib5errorD2Ev(m, v176)
																						mBase = m.M
																						v237 = m.ExcPending
																						if v237 != 0 {
																						} else {
																							{
																								m.ExcTag = uint32(v232)
																								m.ExcVals[0] = uint64(v233)
																								m.ExcPending = 1
																							}
																						}
																						return int32(0)
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))) = int32(8911666)
																						v190 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v184, v11+int32(172))
																						mBase = m.M
																						v191 = m.ExcPending
																						if v191 != 0 {
																							v232 = int32(m.ExcTag)
																							v233 = int64(m.ExcVals[0])
																							m.ExcPending = 0
																							m.G0 = v11
																							F__ZN2ib5errorD2Ev(m, v176)
																							mBase = m.M
																							v237 = m.ExcPending
																							if v237 != 0 {
																							} else {
																								{
																									m.ExcTag = uint32(v232)
																									m.ExcVals[0] = uint64(v233)
																									m.ExcPending = 1
																								}
																							}
																							return int32(0)
																						} else {
																							v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
																							v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
																							if v196 == int32(0) {
																								v200 = int32(18772168)
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v200
																								v203 = v200
																							} else {
																								v203 = v196
																							}
																							v205 = v192 >> (uint(int32(31)) % 32)
																							v207 = v192 ^ v205 - v205
																							if base.Ui32(v207) <= base.Ui32(int32(79)) {
																								v211 = v207
																							} else {
																								v211 = int32(0)
																							}
																							v214 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211<<(uint(int32(1))%32))), 8390192, 2))))
																							v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 20, 4)))
																							v218 = F___lctrans_impl(m, v214+int32(8388608), v217)
																							mBase = m.M
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v218
																							v222 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v190, v11+int32(4))
																							mBase = m.M
																							v223 = m.ExcPending
																							if v223 != 0 {
																								v232 = int32(m.ExcTag)
																								v233 = int64(m.ExcVals[0])
																								m.ExcPending = 0
																								m.G0 = v11
																								F__ZN2ib5errorD2Ev(m, v176)
																								mBase = m.M
																								v237 = m.ExcPending
																								if v237 != 0 {
																								} else {
																									{
																										m.ExcTag = uint32(v232)
																										m.ExcVals[0] = uint64(v233)
																										m.ExcPending = 1
																									}
																								}
																								return int32(0)
																							} else {
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))) = int32(8912782)
																								v228 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v222, v11+int32(172))
																								mBase = m.M
																								v229 = m.ExcPending
																								if v229 != 0 {
																									v232 = int32(m.ExcTag)
																									v233 = int64(m.ExcVals[0])
																									m.ExcPending = 0
																									m.G0 = v11
																									F__ZN2ib5errorD2Ev(m, v176)
																									mBase = m.M
																									v237 = m.ExcPending
																									if v237 != 0 {
																									} else {
																										{
																											m.ExcTag = uint32(v232)
																											m.ExcVals[0] = uint64(v233)
																											m.ExcPending = 1
																										}
																									}
																									return int32(0)
																								} else {
																									F__ZN2ib5errorD2Ev(m, v176)
																									mBase = m.M
																									v240 = m.ExcPending
																									if v240 != 0 {
																										return int32(0)
																									} else {
																										v243 = v176
																										base.MemoryFill(m, v11+int32(8), int32(0), int32(140))
																										v251 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v11+int32(8))
																										mBase = m.M
																										v252 = m.ExcPending
																										if v252 != 0 {
																											v256 = v243
																											v257 = int32(m.ExcTag)
																											v258 = int64(m.ExcVals[0])
																											m.ExcPending = 0
																											m.G0 = v11
																											F__ZN2ib4infoD2Ev(m, v256)
																											mBase = m.M
																											v262 = m.ExcPending
																											if v262 != 0 {
																											} else {
																												{
																													m.ExcTag = uint32(v257)
																													m.ExcVals[0] = uint64(v258)
																													m.ExcPending = 1
																												}
																											}
																											return int32(0)
																										} else {
																											v254 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v251, int32(18756536))
																											mBase = m.M
																											v255 = m.ExcPending
																											if v255 != 0 {
																												v256 = v251
																												v257 = int32(m.ExcTag)
																												v258 = int64(m.ExcVals[0])
																												m.ExcPending = 0
																												m.G0 = v11
																												F__ZN2ib4infoD2Ev(m, v256)
																												mBase = m.M
																												v262 = m.ExcPending
																												if v262 != 0 {
																												} else {
																													{
																														m.ExcTag = uint32(v257)
																														m.ExcVals[0] = uint64(v258)
																														m.ExcPending = 1
																													}
																												}
																												return int32(0)
																											} else {
																												F__ZN2ib4infoD2Ev(m, v251)
																												mBase = m.M
																												v265 = m.ExcPending
																												if v265 != 0 {
																													return int32(0)
																												} else {
																													v267 = int32(1)
																													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27618876, 0, 1))) = uint8(v267)
																													v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 152, 4)))
																													m.G0 = v11 + int32(176)
																													return v272
																												}
																											}
																										}
																									}
																								}
																							}
																						}
																					}
																				}
																			}
																		} else {
																			v243 = v74
																			base.MemoryFill(m, v11+int32(8), int32(0), int32(140))
																			v251 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v11+int32(8))
																			mBase = m.M
																			v252 = m.ExcPending
																			if v252 != 0 {
																				v256 = v243
																				v257 = int32(m.ExcTag)
																				v258 = int64(m.ExcVals[0])
																				m.ExcPending = 0
																				m.G0 = v11
																				F__ZN2ib4infoD2Ev(m, v256)
																				mBase = m.M
																				v262 = m.ExcPending
																				if v262 != 0 {
																				} else {
																					{
																						m.ExcTag = uint32(v257)
																						m.ExcVals[0] = uint64(v258)
																						m.ExcPending = 1
																					}
																				}
																				return int32(0)
																			} else {
																				v254 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v251, int32(18756536))
																				mBase = m.M
																				v255 = m.ExcPending
																				if v255 != 0 {
																					v256 = v251
																					v257 = int32(m.ExcTag)
																					v258 = int64(m.ExcVals[0])
																					m.ExcPending = 0
																					m.G0 = v11
																					F__ZN2ib4infoD2Ev(m, v256)
																					mBase = m.M
																					v262 = m.ExcPending
																					if v262 != 0 {
																					} else {
																						{
																							m.ExcTag = uint32(v257)
																							m.ExcVals[0] = uint64(v258)
																							m.ExcPending = 1
																						}
																					}
																					return int32(0)
																				} else {
																					F__ZN2ib4infoD2Ev(m, v251)
																					mBase = m.M
																					v265 = m.ExcPending
																					if v265 != 0 {
																						return int32(0)
																					} else {
																						v267 = int32(1)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27618876, 0, 1))) = uint8(v267)
																						v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 152, 4)))
																						m.G0 = v11 + int32(176)
																						return v272
																					}
																				}
																			}
																		}
																	}
																}
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__Z18page_zip_copy_recsP11buf_block_tPK14page_zip_des_tPKhP12dict_index_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v43 int64
	_ = v43
	var v45 int32
	_ = v45
	var v46, v46__h uint64
	_, _ = v46, v46__h
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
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
	var v65, v65__h uint64
	_, _ = v65, v65__h
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v88 int64
	_ = v88
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	v6 = int32(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v13 = base.AtomicLoad32_16u(m, l0, int32(178))
	v15 = base.AtomicLoad32_16u(m, l1, int32(6))
	v16 = int32(7)
	v17 = v15 & v16
	v20 = int32(512)
	v24 = v13 & v16
	if v24 != 0 {
		v30 = base.B2i32(v17 != v6) & base.B2i32(v20<<(uint(v17)%32) == v20<<(uint(v24)%32))
	} else {
		v30 = base.B2i32(v17 == v6)
	}
	if v30 != 0 {
		v32 = base.AtomicLoad32_16u(m, l1, int32(6))
		if base.Ui32(int32(64)) <= base.Ui32(v32) {
			v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 2))))
			if v35 != 0 {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8884545), int32(8703612), int32(4552))
				mBase = m.M
				v158 = m.ExcPending
				if v158 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 1))))
				if v36&int32(64) == int32(0) {
					F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8866619), int32(8703612), int32(4553))
					mBase = m.M
					v163 = m.ExcPending
					if v163 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 62, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 62, 2))) = uint16(v41)
					v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 54, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 54, 8))) = v43
					v45 = int32(38)
					v46, v46__h = base.Simd_p_fx119(m, l2, v45, v11)
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
					v52 = v50 - int32(102)
					if v52 != 0 {
						v53 = int32(94)
						base.MemoryCopy(m, v11+v53, l2+v53, v52)
					} else {
					}
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 62, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 62, 2))) = uint16(v60)
					v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 54, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 54, 8))) = v62
					v64 = int32(38)
					v65, v65__h = base.Simd_p_fx119(m, v59, v64, v58)
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v72 = base.AtomicLoad32_16u(m, l0, int32(178))
					v74 = v72 & int32(7)
					if v74 != 0 {
						v79 = int32(512)<<(uint(v74)%32) - int32(94)
					} else {
						v79 = int32(-94)
					}
					if v79 != 0 {
						v80 = int32(94)
						base.MemoryCopy(m, v68+v80, v69+v80, v79)
					} else {
					}
					v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 1))))
					if v85&int32(64) != 0 {
						v88 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 8))) = v88
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 56, 8))) = v88
					} else {
					}
					v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 2))) = uint16(v93)
					v96 = base.AtomicLoad32_16u(m, l1, int32(6))
					v97 = int32(65480)
					v98 = v96 & v97
					v100 = base.AtomicLoad32_16u(m, l0, int32(178))
					v102 = v100 & v97
					if v98 != v102 {
						v106 = base.AtomicRmwAdd32_16u(m, l0, int32(178), v98-v102)
					} else {
					}
					v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 2))))
					if v107 == int32(0) {
						F__ZL27page_zip_compress_write_logP11buf_block_tP12dict_index_tP5mtr_t(m, l0, l3, l4)
						mBase = m.M
						v148 = m.ExcPending
						if v148 != 0 {
							return
						} else {
							return
						}
					} else {
						v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						if v110 != int32(-1) {
							F__ZL27page_zip_compress_write_logP11buf_block_tP12dict_index_tP5mtr_t(m, l0, l3, l4)
							mBase = m.M
							v148 = m.ExcPending
							if v148 != 0 {
								return
							} else {
								return
							}
						} else {
							v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
							if v113 == int32(-1) {
								F__ZL27page_zip_compress_write_logP11buf_block_tP12dict_index_tP5mtr_t(m, l0, l3, l4)
								mBase = m.M
								v148 = m.ExcPending
								if v148 != 0 {
									return
								} else {
									return
								}
							} else {
								v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 97, 2))))
								v119 = int32(8)
								if v118 != 0 {
									v131 = (v50 - int32(1)) & (v11 + (v118<<(uint(v119)%32)|int32(base.Ui32(v118)>>(uint(v119)%32)))&int32(65535) + int32(99))
								} else {
									v131 = int32(0)
								}
								if v131 == int32(112) {
									F__ZL27page_zip_compress_write_logP11buf_block_tP12dict_index_tP5mtr_t(m, l0, l3, l4)
									mBase = m.M
									v148 = m.ExcPending
									if v148 != 0 {
										return
									} else {
										return
									}
								} else {
									v136 = v131 + v11 - int32(5)
									v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))))
									if v137&int32(16) == int32(0) {
										F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8768726), int32(8703612), int32(4603))
										mBase = m.M
										v168 = m.ExcPending
										if v168 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v143 = v137 & int32(239)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))) = uint8(v143)
										F__ZL27page_zip_compress_write_logP11buf_block_tP12dict_index_tP5mtr_t(m, l0, l3, l4)
										mBase = m.M
										v148 = m.ExcPending
										if v148 != 0 {
											return
										} else {
											return
										}
									}
								}
							}
						}
					}
				}
			}
		} else {
			v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 62, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 62, 2))) = uint16(v41)
			v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 54, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 54, 8))) = v43
			v45 = int32(38)
			v46, v46__h = base.Simd_p_fx119(m, l2, v45, v11)
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
			v52 = v50 - int32(102)
			if v52 != 0 {
				v53 = int32(94)
				base.MemoryCopy(m, v11+v53, l2+v53, v52)
			} else {
			}
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 62, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 62, 2))) = uint16(v60)
			v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 54, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 54, 8))) = v62
			v64 = int32(38)
			v65, v65__h = base.Simd_p_fx119(m, v59, v64, v58)
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v72 = base.AtomicLoad32_16u(m, l0, int32(178))
			v74 = v72 & int32(7)
			if v74 != 0 {
				v79 = int32(512)<<(uint(v74)%32) - int32(94)
			} else {
				v79 = int32(-94)
			}
			if v79 != 0 {
				v80 = int32(94)
				base.MemoryCopy(m, v68+v80, v69+v80, v79)
			} else {
			}
			v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 1))))
			if v85&int32(64) != 0 {
				v88 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 8))) = v88
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 56, 8))) = v88
			} else {
			}
			v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 2))) = uint16(v93)
			v96 = base.AtomicLoad32_16u(m, l1, int32(6))
			v97 = int32(65480)
			v98 = v96 & v97
			v100 = base.AtomicLoad32_16u(m, l0, int32(178))
			v102 = v100 & v97
			if v98 != v102 {
				v106 = base.AtomicRmwAdd32_16u(m, l0, int32(178), v98-v102)
			} else {
			}
			v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 2))))
			if v107 == int32(0) {
				F__ZL27page_zip_compress_write_logP11buf_block_tP12dict_index_tP5mtr_t(m, l0, l3, l4)
				mBase = m.M
				v148 = m.ExcPending
				if v148 != 0 {
					return
				} else {
					return
				}
			} else {
				v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
				if v110 != int32(-1) {
					F__ZL27page_zip_compress_write_logP11buf_block_tP12dict_index_tP5mtr_t(m, l0, l3, l4)
					mBase = m.M
					v148 = m.ExcPending
					if v148 != 0 {
						return
					} else {
						return
					}
				} else {
					v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
					if v113 == int32(-1) {
						F__ZL27page_zip_compress_write_logP11buf_block_tP12dict_index_tP5mtr_t(m, l0, l3, l4)
						mBase = m.M
						v148 = m.ExcPending
						if v148 != 0 {
							return
						} else {
							return
						}
					} else {
						v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 97, 2))))
						v119 = int32(8)
						if v118 != 0 {
							v131 = (v50 - int32(1)) & (v11 + (v118<<(uint(v119)%32)|int32(base.Ui32(v118)>>(uint(v119)%32)))&int32(65535) + int32(99))
						} else {
							v131 = int32(0)
						}
						if v131 == int32(112) {
							F__ZL27page_zip_compress_write_logP11buf_block_tP12dict_index_tP5mtr_t(m, l0, l3, l4)
							mBase = m.M
							v148 = m.ExcPending
							if v148 != 0 {
								return
							} else {
								return
							}
						} else {
							v136 = v131 + v11 - int32(5)
							v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))))
							if v137&int32(16) == int32(0) {
								F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8768726), int32(8703612), int32(4603))
								mBase = m.M
								v168 = m.ExcPending
								if v168 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v143 = v137 & int32(239)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))) = uint8(v143)
								F__ZL27page_zip_compress_write_logP11buf_block_tP12dict_index_tP5mtr_t(m, l0, l3, l4)
								mBase = m.M
								v148 = m.ExcPending
								if v148 != 0 {
									return
								} else {
									return
								}
							}
						}
					}
				}
			}
		}
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8875527), int32(8703612), int32(4550))
		mBase = m.M
		v153 = m.ExcPending
		if v153 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__Z18temp_pool_set_nextv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int64
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int64
	_ = v31
	var v33 int64
	_ = v33
	var v38 int32
	_ = v38
	var v40 int64
	_ = v40
	var v45 int64
	_ = v45
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v57 int64
	_ = v57
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	v1 = int32(0)
	v7 = F___pthread_mutex_lock(m, int32(27406052))
	mBase = m.M
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406080, 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406084, 0, 4)))
	if base.Ui32(v9) < base.Ui32(v11) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v72 = F___pthread_mutex_unlock(m, int32(27406052))
	mBase = m.M
	return v70
L2:
	;
	v45 = base.I64_ctz(v40 ^ int64(-1))
	v49 = base.I32_wrap_i64(v45) + v38<<(uint(int32(6))%32)
	if v49 != int32(-1) {
		goto L11
	} else {
		goto L12
	}
L3:
	;
	v13 = v1
	v14 = v9
	goto L6
L4:
	;
	v26 = v1
	v27 = v9
	goto L5
L5:
	;
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 8)))
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27406088, 0, 8)))
	if v31|v33 != int64(-1) {
		v38 = v26
		v40 = v31
		goto L2
	} else {
		goto L10
	}
L6:
	;
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8)))
	if v18 != int64(-1) {
		v38 = v13
		v40 = v18
		goto L2
	} else {
		goto L8
	}
L7:
	;
	v26 = v22
	v27 = v24
	goto L5
L8:
	;
	v22 = v13 + int32(1)
	v24 = v14 + int32(8)
	if base.Ui32(v24) < base.Ui32(v11) {
		v13 = v22
		v14 = v24
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L7
L10:
	;
	v70 = int32(-1)
	goto L1
L11:
	;
	v56 = v9 + int32(base.Ui32(v49)>>(uint(int32(3))%32))&int32(536870904)
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8))) = v57 | int64(1)<<(uint(v45)%64)
	v64 = v49
	goto L13
L12:
	;
	v64 = int32(-1)
	goto L13
L13:
	;
	v70 = v64
	goto L1
}

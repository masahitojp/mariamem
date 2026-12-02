package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN8PageBulk4initEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int64
	_ = v144
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int64
	_ = v152
	var v153 int64
	_ = v153
	var v155 int64
	_ = v155
	var v157 int64
	_ = v157
	var v160 int64
	_ = v160
	var v162 int64
	_ = v162
	var v164 int64
	_ = v164
	var v166 int64
	_ = v166
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v204 int64
	_ = v204
	var v207 int64
	_ = v207
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v246 int32
	_ = v246
	var v250 int64
	_ = v250
	var v251 int32
	_ = v251
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v278 int32
	_ = v278
	var v283 int64
	_ = v283
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v295 int32
	_ = v295
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int64
	_ = v305
	var v307 int32
	_ = v307
	var v314 int32
	_ = v314
	var v315 int64
	_ = v315
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v368 int64
	_ = v368
	var v369 int64
	_ = v369
	var v371 int64
	_ = v371
	var v373 int64
	_ = v373
	var v376 int64
	_ = v376
	var v378 int64
	_ = v378
	var v380 int64
	_ = v380
	var v382 int64
	_ = v382
	var v404 int32
	_ = v404
	var v405 int64
	_ = v405
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v450 int32
	_ = v450
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v487 int32
	_ = v487
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	v3 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(736)
	m.G0 = v13
	v18 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v3, int32(1000), v3)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v18 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v18
	goto L5
L4:
	;
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v18
	v32 = l0 + int32(8)
	v33 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 688, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 160, 4))) = v33
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 2))) = uint16(v33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v33
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 712, 4))) = v33
	v50 = l0 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 176, 4))) = v50
	v53 = l0 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 168, 4))) = v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 164, 4))) = v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 172, 4))) = v50
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 6, 1))))
	v59 = v57 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 6, 1))) = uint8(v59)
	goto L6
L6:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 28, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 32, 4)))
	if v64 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v63
	goto L9
L8:
	;
	goto L9
L9:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4)))
	if v66 == int32(-1) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	m.G0 = v13 + int32(736)
	return v504
L11:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 172, 4)))
	if v359 != 0 {
		goto L70
	} else {
		goto L71
	}
L12:
	;
	F__ZN5mtr_tD2Ev(m, v70)
	mBase = m.M
	v348 = m.ExcPending
	if v348 != 0 {
		goto L1
	} else {
		goto L69
	}
L13:
	;
	v70 = v13 + int32(16)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v72 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 688, 4))) = v72
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 160, 4))) = v72
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4))) = v71
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 20, 4))) = v13 + int32(48)
	v86 = v13 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 176, 4))) = v86
	v89 = v13 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 168, 4))) = v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 164, 4))) = v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 172, 4))) = v86
	goto L16
L14:
	;
	goto L15
L15:
	;
	v322 = int32(0)
	v324 = F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m, v61, v66, int32(2), v32, v322, v322)
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L1
	} else {
		goto L61
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = int32(0)
	goto L17
L17:
	;
	v95 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 688, 4))) = v95
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 160, 4))) = v95
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 2))) = uint16(v95)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = v95
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 4))) = v95
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 712, 4))) = v95
	v112 = v13 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 176, 4))) = v112
	v115 = v13 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 168, 4))) = v115
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 164, 4))) = v115
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 172, 4))) = v112
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 6, 1))))
	v121 = v119 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 6, 1))) = uint8(v121)
	goto L20
L19:
	;
	v314 = int32(m.ExcTag)
	v315 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	F__ZN5mtr_tD2Ev(m, v70)
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L1
	} else {
		goto L60
	}
L20:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 16, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 28, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 32, 4)))
	if v126 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 4))) = v125
	goto L23
L22:
	;
	goto L23
L23:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4)))
	v132 = F__Z14btr_page_allocP12dict_index_tjhmP5mtr_tS2_P7dberr_t(m, v123, l1, int32(111), v129, v70, v32, v13+int32(12))
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L19
	} else {
		goto L24
	}
L24:
	;
	F__ZN5mtr_t6commitEv(m, v70)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L19
	} else {
		goto L25
	}
L25:
	;
	if v132 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	F__ZN5mtr_t6commitEv(m, v32)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L19
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 168, 4)))
	v144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4))) = uint32(v144)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8, 8))) = int64(-1)
	v149 = v143 + int32(66)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 172, 4)))
	if v151 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	F__ZN5mtr_tD2Ev(m, v70)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L19
	} else {
		goto L30
	}
L30:
	;
	v504 = v140
	goto L10
L31:
	;
	v152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 8)))
	v153 = int64(56)
	v155 = int64(65280)
	v157 = int64(40)
	v160 = int64(16711680)
	v162 = int64(24)
	v164 = int64(4278190080)
	v166 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 8))) = v152<<(uint(v153)%64) | v152&v155<<(uint(v157)%64) | (v152&v160<<(uint(v162)%64) | v152&v164<<(uint(v166)%64)) | (int64(base.Ui64(v152)>>(uint(v166)%64))&v164 | int64(base.Ui64(v152)>>(uint(v162)%64))&v160 | (int64(base.Ui64(v152)>>(uint(v157)%64))&v155 | int64(base.Ui64(v152)>>(uint(v153)%64))))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4)))
	F__Z15page_create_zipP11buf_block_tP12dict_index_tmyP5mtr_t(m, v132, v189, v190, int64(0), v32)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L19
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 16, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 36, 4)))
	F__Z11page_createP11buf_block_tP5mtr_tb(m, v132, v32, v195&int32(1))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L19
	} else {
		goto L35
	}
L34:
	;
	goto L12
L35:
	;
	v204 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v204) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))))
	if v278&int32(1) == int32(0) {
		goto L54
	} else {
		goto L55
	}
L37:
	;
	v207 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v132, int32(16), 8))), uint64(v207))
	goto L36
L38:
	;
	goto L39
L39:
	;
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 6, 1))))
	v212 = v210 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 6, 1))) = uint8(v212)
	if v210&int32(3) == int32(1) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	goto L36
L41:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 4)))
	if v218 == int32(0) {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 20, 4)))
	v226 = v223
	v227 = v218 << (uint(int32(3)) % 32)
	goto L43
L43:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 4)))
	if v230 != v132 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	goto L40
L45:
	;
	v262 = int32(8)
	v265 = v227 - v262
	if v265 != 0 {
		v226 = v226 + v262
		v227 = v265
		goto L43
	} else {
		goto L53
	}
L46:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226+int32(4))), 0, 4)))
	if v234&int32(6) == int32(0) {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	if v234&int32(16) != 0 {
		goto L40
	} else {
		goto L48
	}
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226+int32(4))), 0, 4))) = v234 | int32(16)
	v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 6, 1))))
	if v246&int32(8) != 0 {
		goto L40
	} else {
		goto L49
	}
L49:
	;
	v250 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v132, int32(16), 8)))))
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 6, 1))))
	if base.Ui64(v250) < base.Ui64(int64(2)) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v258 = int32(8)
	goto L52
L51:
	;
	v258 = int32(0)
	goto L52
L52:
	;
	v259 = v251&int32(247) | v258
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 6, 1))) = uint8(v259)
	goto L36
L53:
	;
	goto L44
L54:
	;
	v283 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 8)))
	v286 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, v32, v283, v132, int32(2), int32(8))
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L19
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4)))
	v302 = F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_(m, v32, v132, v143-int32(-64), v301)
	mBase = m.M
	v303 = m.ExcPending
	if v303 != 0 {
		goto L19
	} else {
		goto L58
	}
L57:
	;
	v288 = int32(65288)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 2))) = uint16(v288)
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 516, 4))) = v286 - v290 - int32(6)
	v295 = int32(16)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))) = uint16(v295)
	goto L56
L58:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v305 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 8)))
	F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_(m, v32, v132, v149, v305)
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L19
	} else {
		goto L59
	}
L59:
	;
	goto L12
L60:
	;
	{
		m.ExcTag = uint32(v314)
		m.ExcVals[0] = uint64(v315)
		m.ExcPending = 1
	}
	goto L1
L61:
	;
	if v324 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	F__ZN5mtr_t6commitEv(m, v32)
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L1
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 168, 4)))
	v333 = v331 - int32(-64)
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4)))
	v335 = F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_(m, v32, v324, v333, v334)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L1
	} else {
		goto L66
	}
L65:
	;
	v504 = int32(37)
	goto L10
L66:
	;
	if v335 == int32(0) {
		v350 = v324
		v351 = v331
		goto L11
	} else {
		goto L67
	}
L67:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 172, 4)))
	if v339 == int32(0) {
		v350 = v324
		v351 = v331
		goto L11
	} else {
		goto L68
	}
L68:
	;
	v342 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 64, 2))) = uint16(v342)
	v350 = v324
	v351 = v331
	goto L11
L69:
	;
	v350 = v132
	v351 = v143
	goto L11
L70:
	;
	v360 = v350 + int32(172)
	goto L72
L71:
	;
	v360 = int32(0)
	goto L72
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 4))) = v360
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4)))
	if v363 != 0 {
		v410 = v362
		goto L73
	} else {
		goto L74
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4))) = v351
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4))) = v350
	v414 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 42, 1))))
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 752, 1))))
	if v419 != 0 {
		goto L78
	} else {
		goto L79
	}
L74:
	;
	v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 24, 1))))
	if v364&int32(64) != 0 {
		v410 = v362
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 168, 4)))
	v368 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 56, 8)))
	v369 = int64(56)
	v371 = int64(65280)
	v373 = int64(40)
	v376 = int64(16711680)
	v378 = int64(24)
	v380 = int64(4278190080)
	v382 = int64(8)
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v405 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 72, 8)))
	if base.Ui64(v405) <= base.Ui64(v368<<(uint(v369)%64)|v368&v371<<(uint(v373)%64)|(v368&v376<<(uint(v378)%64)|v368&v380<<(uint(v382)%64))|(int64(base.Ui64(v368)>>(uint(v382)%64))&v380|int64(base.Ui64(v368)>>(uint(v378)%64))&v376|(int64(base.Ui64(v368)>>(uint(v373)%64))&v371|int64(base.Ui64(v368)>>(uint(v369)%64))))) {
		v410 = v362
		goto L73
	} else {
		goto L76
	}
L76:
	;
	F__Z19page_set_max_trx_idP11buf_block_tP14page_zip_des_tyP5mtr_t(m, v350, v360, v405, v32)
	mBase = m.M
	v408 = m.ExcPending
	if v408 != 0 {
		goto L1
	} else {
		goto L77
	}
L77:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v410 = v409
	goto L73
L78:
	;
	v420 = int32(-132)
	goto L80
L79:
	;
	v420 = int32(-137)
	goto L80
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 764, 4))) = v416 + v420
	if int32(0) <= v414 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v427 = int32(101)
	goto L83
L82:
	;
	v427 = int32(99)
	goto L83
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 4))) = v351 + v427
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27568172, 0, 4)))
	if v431 != int32(100) {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 768, 4))) = v446
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739776, 0, 4)))
	if v450 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L85:
	;
	v441 = int32(100)
	v445 = base.I32_div_u_s((v441-v431)*v416, v441)
	v446 = v445
	goto L84
L86:
	;
	v434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 24, 1))))
	if v434&int32(64) == int32(0) {
		goto L85
	} else {
		goto L87
	}
L87:
	;
	v446 = int32(base.Ui32(v416) >> (uint(int32(4)) % 32))
	goto L84
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4))) = v416 - v471
	v474 = int32(0)
	v478 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351+int32(40))), 0, 2))))
	if v478 != 0 {
		goto L95
	} else {
		goto L96
	}
L89:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v471 = v454
	goto L88
L90:
	;
	goto L91
L91:
	;
	v456 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v410, int32(144), 4)))))
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v459 = v458 - v456
	v460 = int32(100)
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739780, 0, 4)))
	v466 = base.I32_div_u_s((v460-v462)*v458, v460)
	if base.Ui32(v466) < base.Ui32(v459) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v468 = v459
	goto L94
L93:
	;
	v468 = v466
	goto L94
L94:
	;
	v471 = v468
	goto L88
L95:
	;
	v479 = int32(8)
	v487 = v351 + (v478<<(uint(v479)%32)|int32(base.Ui32(v478)>>(uint(v479)%32)))&int32(65535)
	goto L97
L96:
	;
	v487 = v474
	goto L97
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v487
	v491 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351+int32(54))), 0, 2))))
	v492 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4))) = (v491<<(uint(v492)%32) | int32(base.Ui32(v491)>>(uint(v492)%32))) & int32(65535)
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
	v501 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 51, 1))) = uint8(v501)
	v504 = v474
	goto L10
}
func F__ZN8PageBulk6copyInEPh(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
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
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v121 int32
	_ = v121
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
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	v3 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v3-v17)&l1)), 64, 2))))
	if v20 == v3 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
	v29 = int32(base.Ui32(v24)>>(uint(int32(20))%32)) & int32(1023)
	goto L3
L2:
	;
	v29 = v3
	goto L3
L3:
	;
	v31 = l1
	v34 = v3
	goto L4
L4:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v42 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v31, v40, v34, v29, int32(-1), l0)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	m.G0 = v13 + int32(16)
	return
L6:
	;
	return
L7:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 4)))
	if v44 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v178 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31-int32(2))), 0, 2))))
	v179 = int32(8)
	v185 = (v178<<(uint(v179)%32) | int32(base.Ui32(v178)>>(uint(v179)%32))) & int32(65535)
	v187 = int32(0)
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v191 = (v187 - v189) & v31
	v192 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 42, 1))))
	if v192 < v187 {
		goto L22
	} else {
		goto L23
	}
L9:
	;
	v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 2, 2))))
	v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(4)+v52<<(uint(int32(1))%32))), 0, 2))))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 4)))
	v59 = v57 - int32(2)
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 2))))
	v61 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 2))))
	v63 = v61 & int32(8191)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4)))
	v65 = v63 + v64
	v66 = v65 - v57
	v67 = int32(8)
	v73 = v66<<(uint(v67)%32) | int32(base.Ui32(v66&int32(65280))>>(uint(v67)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 2))) = uint16(v73)
	v77 = v63 + v56&int32(16383)
	if v77 != 0 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	goto L11
L11:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 752, 1))))
	if v148 == int32(1) {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	goto L8
L13:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4)))
	base.MemoryCopy(m, v78, v31-v63, v77)
	goto L15
L14:
	;
	goto L15
L15:
	;
	v82 = v65 - int32(5)
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))))
	v85 = v83 & int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))) = uint8(v85)
	v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 2))))
	v88 = int32(2)
	v90 = int32(8)
	v96 = v57 + (v60<<(uint(v90)%32) | int32(base.Ui32(v60)>>(uint(v90)%32))) - v65
	v99 = int32(65280)
	v103 = v96<<(uint(v90)%32) | int32(base.Ui32(v96&v99)>>(uint(v90)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65-v88)), 0, 2))) = uint16(v103)
	v106 = v65 - int32(4)
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1, 1))))
	v114 = v107&int32(7) | v87<<(uint(int32(3))%32) + int32(16)
	v121 = v114<<(uint(v90)%32) | int32(base.Ui32(v114&v99)>>(uint(v90)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 2))) = uint16(v121)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 4))) = v65
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v124 + v77
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4)))
	v128 = int32(1)
	v129 = v127 + v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4))) = v129
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 764, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 764, 4))) = v131 + int32(base.Ui32(v127<<(uint(v128)%32)+v88)>>(uint(v88)%32)) - (int32(base.Ui32(v129<<(uint(v128)%32)+v88)>>(uint(v88)%32)) + v77)
	goto L12
L16:
	;
	v152 = v31 - int32(5)
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 1))) = uint8(v153)
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v155
	F__ZN8PageBulk10insertPageILNS_6formatE1EEEvPhPt(m, l0, v31, v42)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L6
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v164 = v31 - int32(6)
	v165 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 2))) = uint16(v165)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v167
	F__ZN8PageBulk10insertPageILNS_6formatE0EEEvPhPt(m, l0, v31, v42)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L6
	} else {
		goto L20
	}
L19:
	;
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 1))) = uint8(v159)
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4))) = v161
	goto L8
L20:
	;
	v171 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 2))) = uint16(v171)
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = v173
	goto L8
L21:
	;
	if v224&(v189-int32(1))&int32(65531) != int32(112) {
		v31 = v224
		v34 = v42
		goto L4
	} else {
		goto L30
	}
L22:
	;
	v195 = int32(0)
	if v178 == v195 {
		v224 = v195
		goto L21
	} else {
		goto L25
	}
L23:
	;
	v203 = v185
	v204 = int32(116)
	goto L24
L24:
	;
	if base.Ui32(v203) < base.Ui32(v204) {
		v224 = int32(0)
		goto L21
	} else {
		goto L26
	}
L25:
	;
	v203 = (v189 - int32(1)) & (v31 + v185)
	v204 = int32(112)
	goto L24
L26:
	;
	v211 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+int32(40))), 0, 2))))
	v212 = int32(8)
	if base.Ui32(v203) <= base.Ui32((v211<<(uint(v212)%32)|int32(base.Ui32(v211)>>(uint(v212)%32)))&int32(65535)) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v220 = v203 + v191
	goto L29
L28:
	;
	v220 = int32(0)
	goto L29
L29:
	;
	v224 = v220
	goto L21
L30:
	;
	goto L5
}
func F__ZN8Protocol4initEP3THD(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l1 + int32(1752)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1 + int32(1728)
	return
}

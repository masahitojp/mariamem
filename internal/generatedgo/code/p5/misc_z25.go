package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z25binlog_prepare_row_imagesP5TABLE21enum_binlog_row_image(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107, v107__h uint64
	_, _ = v107, v107__h
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v143 int64
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v164 int64
	_ = v164
	var v165 int64
	_ = v165
	var v166 int64
	_ = v166
	var v172 int32
	_ = v172
	var v173 int64
	_ = v173
	var v174 int64
	_ = v174
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v207 int64
	_ = v207
	var v217 int32
	_ = v217
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v309, v309__h uint64
	_, _ = v309, v309__h
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v345 int64
	_ = v345
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v366 int64
	_ = v366
	var v367 int64
	_ = v367
	var v368 int64
	_ = v368
	var v374 int32
	_ = v374
	var v375 int64
	_ = v375
	var v376 int64
	_ = v376
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v449 int32
	_ = v449
	var v453 int32
	_ = v453
	var v454, v454__h uint64
	_, _ = v454, v454__h
	var v457 int32
	_ = v457
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v490 int64
	_ = v490
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v511 int64
	_ = v511
	var v512 int64
	_ = v512
	var v513 int64
	_ = v513
	var v519 int32
	_ = v519
	var v520 int64
	_ = v520
	var v521 int64
	_ = v521
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v537 int32
	_ = v537
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v550 int64
	_ = v550
	var v551 int64
	_ = v551
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v563 int32
	_ = v563
	var v564 int64
	_ = v564
	var v571 int32
	_ = v571
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	if int32(1) < l1 {
		v230 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v233 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L2:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 684, 4)))
	if base.Ui32(int32(63)) < base.Ui32(v11) {
		v230 = v7
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 727, 1))))
	if v15 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	switch l1 {
	case 0:
		goto L13
	case 1:
		goto L12
	default:
		goto L11
	}
L5:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 432, 4)))
	if v18 == int32(0) {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	v27 = int32(1)
	goto L7
L7:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 9, 1))))
	if v28&int32(2) != 0 {
		v230 = v7
		goto L1
	} else {
		goto L10
	}
L8:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(36))), 0, 4)))
	if v23 == int32(0) {
		goto L4
	} else {
		goto L9
	}
L9:
	;
	v27 = v23
	goto L7
L10:
	;
	goto L4
L11:
	;
	v225 = l0 + int32(240)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))) = v225
	v230 = v225
	goto L1
L12:
	;
	v38 = l0 + int32(240)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4)))
	v53 = int32(63)
	v55 = int32(6)
	v56 = int32(base.Ui32(v52+v53) >> (uint(v55) % 32))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
	v61 = int32(base.Ui32(v57+v53) >> (uint(v55) % 32))
	v63 = v61 - int32(1)
	if base.Ui32(v56) < base.Ui32(v63) {
		goto L18
	} else {
		goto L19
	}
L13:
	;
	F__ZN5TABLE18mark_index_columnsEjP9st_bitmap(m, l0, v11, l0+int32(240))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	return
L15:
	;
	goto L11
L16:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
	if v180 == int32(0) {
		goto L11
	} else {
		goto L41
	}
L17:
	;
	if base.Ui32(v61) <= base.Ui32(v56) {
		goto L38
	} else {
		goto L39
	}
L18:
	;
	v65 = v56
	goto L20
L19:
	;
	v65 = v63
	goto L20
L20:
	;
	if v65 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v152 = v50
	v155 = v51
	goto L17
L22:
	;
	goto L23
L23:
	;
	v72 = v50 + v65<<(uint(int32(3))%32)
	v74 = v50 + int32(8)
	if base.Ui32(v74) < base.Ui32(v72) {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	v132 = v119
	v135 = v122
	goto L35
L25:
	;
	v119 = v50
	v122 = v51
	goto L24
L26:
	;
	v76 = v72
	goto L28
L27:
	;
	v76 = v74
	goto L28
L28:
	;
	v77 = v50 ^ int32(-1) + v76
	if base.Ui32(v77) < base.Ui32(int32(40)) {
		goto L25
	} else {
		goto L29
	}
L29:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v51-v50) {
		goto L25
	} else {
		goto L30
	}
L30:
	;
	v83 = int32(3)
	v86 = int32(base.Ui32(v77)>>(uint(v83)%32)) + int32(1)
	v88 = v86 & int32(1073741822)
	v90 = v88 << (uint(v83) % 32)
	v91 = v51 + v90
	v92 = v90 + v50
	v96 = v50
	v97 = v51
	v102 = v88
	goto L31
L31:
	;
	v106 = int32(0)
	base.Simd_p_fx0(m, v97, v96)
	v110 = int32(16)
	v115 = v102 - int32(2)
	if v115 != 0 {
		v96 = v96 + v110
		v97 = v97 + v110
		v102 = v115
		goto L31
	} else {
		goto L33
	}
L32:
	;
	if v88 == v86 {
		v152 = v92
		v155 = v91
		goto L17
	} else {
		goto L34
	}
L33:
	;
	goto L32
L34:
	;
	v119 = v92
	v122 = v91
	goto L24
L35:
	;
	v143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 8))) = v143
	v145 = int32(8)
	v146 = v135 + v145
	v148 = v132 + v145
	if base.Ui32(v148) < base.Ui32(v72) {
		v132 = v148
		v135 = v146
		goto L35
	} else {
		goto L37
	}
L36:
	;
	v152 = v148
	v155 = v146
	goto L17
L37:
	;
	goto L36
L38:
	;
	v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8)))
	v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 8)))
	v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 8))) = v164&(v165^v166) ^ v165
	goto L40
L39:
	;
	goto L40
L40:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	v173 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 8)))
	v174 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 8))) = v173 & (v174 ^ int64(-1))
	goto L16
L41:
	;
	v187 = v180
	v189 = v179 + int32(4)
	goto L42
L42:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 240, 4)))
	v193 = m.T0[v192].(func(*base.Module, int32) int32)(m, v187)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L14
	} else {
		goto L45
	}
L43:
	;
	goto L11
L44:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4)))
	if v217 != 0 {
		v187 = v217
		v189 = v189 + int32(4)
		goto L42
	} else {
		goto L48
	}
L45:
	;
	if v193 != int32(252) {
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 96, 1))))
	if v197&int32(2) != 0 {
		goto L44
	} else {
		goto L47
	}
L47:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v201 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 100, 2))))
	v206 = v200 + int32(base.Ui32(v201)>>(uint(int32(3))%32))&int32(8184)
	v207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 8))) = v207 & base.I64_rotl(int64(-2), base.I64_extend_i32_u(v201))
	goto L44
L48:
	;
	goto L43
L49:
	;
	return
L50:
	;
	if int32(1) < l1 {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v239 = l0 + int32(240)
	if v239 != v230 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 16, 4)))
	v255 = int32(63)
	v257 = int32(6)
	v258 = int32(base.Ui32(v254+v255) >> (uint(v257) % 32))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 16, 4)))
	v263 = int32(base.Ui32(v259+v255) >> (uint(v257) % 32))
	v265 = v263 - int32(1)
	if base.Ui32(v258) < base.Ui32(v265) {
		goto L57
	} else {
		goto L58
	}
L53:
	;
	goto L54
L54:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	v384 = l0 + int32(264)
	if v382 != v384 {
		goto L80
	} else {
		goto L81
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))) = v239
	goto L54
L56:
	;
	if base.Ui32(v263) <= base.Ui32(v258) {
		goto L77
	} else {
		goto L78
	}
L57:
	;
	v267 = v258
	goto L59
L58:
	;
	v267 = v265
	goto L59
L59:
	;
	if v267 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v354 = v252
	v357 = v253
	goto L56
L61:
	;
	goto L62
L62:
	;
	v274 = v252 + v267<<(uint(int32(3))%32)
	v276 = v252 + int32(8)
	if base.Ui32(v276) < base.Ui32(v274) {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	v334 = v321
	v337 = v324
	goto L74
L64:
	;
	v321 = v252
	v324 = v253
	goto L63
L65:
	;
	v278 = v274
	goto L67
L66:
	;
	v278 = v276
	goto L67
L67:
	;
	v279 = v252 ^ int32(-1) + v278
	if base.Ui32(v279) < base.Ui32(int32(40)) {
		goto L64
	} else {
		goto L68
	}
L68:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v253-v252) {
		goto L64
	} else {
		goto L69
	}
L69:
	;
	v285 = int32(3)
	v288 = int32(base.Ui32(v279)>>(uint(v285)%32)) + int32(1)
	v290 = v288 & int32(1073741822)
	v292 = v290 << (uint(v285) % 32)
	v293 = v253 + v292
	v294 = v292 + v252
	v298 = v252
	v299 = v253
	v304 = v290
	goto L70
L70:
	;
	v308 = int32(0)
	base.Simd_p_fx0(m, v299, v298)
	v312 = int32(16)
	v317 = v304 - int32(2)
	if v317 != 0 {
		v298 = v298 + v312
		v299 = v299 + v312
		v304 = v317
		goto L70
	} else {
		goto L72
	}
L71:
	;
	if v290 == v288 {
		v354 = v294
		v357 = v293
		goto L56
	} else {
		goto L73
	}
L72:
	;
	goto L71
L73:
	;
	v321 = v294
	v324 = v293
	goto L63
L74:
	;
	v345 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 8))) = v345
	v347 = int32(8)
	v348 = v337 + v347
	v350 = v334 + v347
	if base.Ui32(v350) < base.Ui32(v274) {
		v334 = v350
		v337 = v348
		goto L74
	} else {
		goto L76
	}
L75:
	;
	v354 = v350
	v357 = v348
	goto L56
L76:
	;
	goto L75
L77:
	;
	v366 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 8, 8)))
	v367 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 8)))
	v368 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 8))) = v366&(v367^v368) ^ v367
	goto L79
L78:
	;
	goto L79
L79:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 4, 4)))
	v375 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 8)))
	v376 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 8))) = v375 & (v376 ^ int64(-1))
	goto L55
L80:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4)))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 16, 4)))
	v400 = int32(63)
	v402 = int32(6)
	v403 = int32(base.Ui32(v399+v400) >> (uint(v402) % 32))
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 16, 4)))
	v408 = int32(base.Ui32(v404+v400) >> (uint(v402) % 32))
	v410 = v408 - int32(1)
	if base.Ui32(v403) < base.Ui32(v410) {
		goto L85
	} else {
		goto L86
	}
L81:
	;
	goto L82
L82:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 596, 4)))
	if v528 == int32(0) {
		goto L49
	} else {
		goto L108
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4))) = v384
	goto L82
L84:
	;
	if base.Ui32(v408) <= base.Ui32(v403) {
		goto L105
	} else {
		goto L106
	}
L85:
	;
	v412 = v403
	goto L87
L86:
	;
	v412 = v410
	goto L87
L87:
	;
	if v412 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v499 = v397
	v502 = v398
	goto L84
L89:
	;
	goto L90
L90:
	;
	v419 = v397 + v412<<(uint(int32(3))%32)
	v421 = v397 + int32(8)
	if base.Ui32(v421) < base.Ui32(v419) {
		goto L93
	} else {
		goto L94
	}
L91:
	;
	v479 = v466
	v482 = v469
	goto L102
L92:
	;
	v466 = v397
	v469 = v398
	goto L91
L93:
	;
	v423 = v419
	goto L95
L94:
	;
	v423 = v421
	goto L95
L95:
	;
	v424 = v397 ^ int32(-1) + v423
	if base.Ui32(v424) < base.Ui32(int32(40)) {
		goto L92
	} else {
		goto L96
	}
L96:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v398-v397) {
		goto L92
	} else {
		goto L97
	}
L97:
	;
	v430 = int32(3)
	v433 = int32(base.Ui32(v424)>>(uint(v430)%32)) + int32(1)
	v435 = v433 & int32(1073741822)
	v437 = v435 << (uint(v430) % 32)
	v438 = v398 + v437
	v439 = v437 + v397
	v443 = v397
	v444 = v398
	v449 = v435
	goto L98
L98:
	;
	v453 = int32(0)
	base.Simd_p_fx0(m, v444, v443)
	v457 = int32(16)
	v462 = v449 - int32(2)
	if v462 != 0 {
		v443 = v443 + v457
		v444 = v444 + v457
		v449 = v462
		goto L98
	} else {
		goto L100
	}
L99:
	;
	if v435 == v433 {
		v499 = v439
		v502 = v438
		goto L84
	} else {
		goto L101
	}
L100:
	;
	goto L99
L101:
	;
	v466 = v439
	v469 = v438
	goto L91
L102:
	;
	v490 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 8))) = v490
	v492 = int32(8)
	v493 = v482 + v492
	v495 = v479 + v492
	if base.Ui32(v495) < base.Ui32(v419) {
		v479 = v495
		v482 = v493
		goto L102
	} else {
		goto L104
	}
L103:
	;
	v499 = v495
	v502 = v493
	goto L84
L104:
	;
	goto L103
L105:
	;
	v511 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 8, 8)))
	v512 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 0, 8)))
	v513 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 0, 8))) = v511&(v512^v513) ^ v512
	goto L107
L106:
	;
	goto L107
L107:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 4, 4)))
	v520 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 8)))
	v521 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 8))) = v520 & (v521 ^ int64(-1))
	goto L83
L108:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v537 = v531
	goto L109
L109:
	;
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 0, 4)))
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 0, 4)))
	v544 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 100, 2))))
	v545 = int32(3)
	v547 = int32(8184)
	v549 = v542 + int32(base.Ui32(v544)>>(uint(v545)%32))&v547
	v550 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 8)))
	v551 = int64(-2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 8))) = v550 & base.I64_rotl(v551, base.I64_extend_i32_u(v544))
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 0, 4)))
	v558 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 100, 2))))
	v563 = v557 + int32(base.Ui32(v558)>>(uint(v545)%32))&v547
	v564 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 8))) = v564 & base.I64_rotl(v551, base.I64_extend_i32_u(v558))
	v571 = v537 + int32(4)
	if base.Ui32(v571) < base.Ui32(v531+v528<<(uint(int32(2))%32)) {
		v537 = v571
		goto L109
	} else {
		goto L111
	}
L110:
	;
	goto L49
L111:
	;
	goto L110
}
func F__Z25cond_has_datetime_is_nullP4Item(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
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
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 112, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v77
L2:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 112, 4)))
	v55 = m.T0[v54].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L3
	} else {
		goto L16
	}
L3:
	;
	return int32(0)
L4:
	;
	if v7 != int32(1) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 872, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	if v15 != int32(10) {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 396, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32) int32)(m, v20)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L3
	} else {
		goto L8
	}
L8:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 112, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, v23)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L3
	} else {
		goto L9
	}
L9:
	;
	if v27 != 0 {
		goto L2
	} else {
		goto L10
	}
L10:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 396, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, v30)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L3
	} else {
		goto L11
	}
L11:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 152, 4)))
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 96, 1))))
	if v36&int32(1) == int32(0) {
		goto L2
	} else {
		goto L12
	}
L12:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 236, 4)))
	v43 = m.T0[v42].(func(*base.Module, int32) int32)(m, v35)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L3
	} else {
		goto L13
	}
L13:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 88, 4)))
	v47 = m.T0[v46].(func(*base.Module, int32) int32)(m, v43)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L3
	} else {
		goto L14
	}
L14:
	;
	if v47 != 0 {
		v77 = int32(1)
		goto L1
	} else {
		goto L15
	}
L15:
	;
	goto L2
L16:
	;
	if v55 != int32(11) {
		v77 = int32(0)
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v62 = l0 + int32(132)
	goto L18
L18:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
	v67 = int32(0)
	v68 = base.B2i32(v66 != v67)
	if v66 == v67 {
		v77 = v68
		goto L1
	} else {
		goto L20
	}
L19:
	;
	v77 = v68
	goto L1
L20:
	;
	v71 = F__Z25cond_has_datetime_is_nullP4Item(m, v66)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L3
	} else {
		goto L21
	}
L21:
	;
	if v71 == int32(0) {
		v62 = v65
		goto L18
	} else {
		goto L22
	}
L22:
	;
	goto L19
}
func F__Z25decimal_operation_resultsiPKcS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	if l0 == int32(0) {
		m.G0 = v9 + int32(48)
		return l0
	} else {
		v13 = m.G1
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(372))), 0, 4)))
		if l0&(l0-int32(1)) != 0 {
			m.G0 = v9 + int32(48)
			return l0
		} else {
			switch base.I32_ctz(l0) {
			case 0:
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2516, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 3668, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = l1
				F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v16, int32(1), int32(1917), v23, v9)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					m.G0 = v9 + int32(48)
					return l0
				}
			case 1:
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2516, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 3664, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = l1
				F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v16, int32(1), int32(1916), v34, v9+int32(16))
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					return int32(0)
				} else {
					m.G0 = v9 + int32(48)
					return l0
				}
			case 2:
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2516, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1460, 4)))
				F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v16, int32(1), int32(1365), v47)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					return int32(0)
				} else {
					m.G0 = v9 + int32(48)
					return l0
				}
			case 3:
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2516, 4)))
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 3672, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = l1
				F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v16, int32(1), int32(1918), v52, v9+int32(32))
				mBase = m.M
				v60 = m.ExcPending
				if v60 != 0 {
					return int32(0)
				} else {
					m.G0 = v9 + int32(48)
					return l0
				}
			case 4:
				v62 = int32(0)
				F_my_error(m, int32(1041), v62, v62)
				mBase = m.M
				v65 = m.ExcPending
				if v65 != 0 {
					return int32(0)
				} else {
					m.G0 = v9 + int32(48)
					return l0
				}
			default:
				m.G0 = v9 + int32(48)
				return l0
			}
		}
	}
}
func F__Z25free_statistics_for_tableP5TABLE(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	if v5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v6 = v5
	v8 = v4
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 120, 4)))
	if v9 == int32(0) {
		v20 = v6
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 120, 4))) = int32(0)
	v25 = v8 + int32(4)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	if v26 != 0 {
		v6 = v26
		v8 = v25
		goto L4
	} else {
		goto L11
	}
L7:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4)))
	if v12 == int32(0) {
		v20 = v6
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	m.T0[v16].(func(*base.Module, int32))(m, v12)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return
L10:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v20 = v19
	goto L6
L11:
	;
	goto L5
}
func F__Z25fseg_free_step_not_headerP11buf_block_tmP5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int64
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int64
	_ = v97
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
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
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v20 = base.I32_wrap_i64(int64(base.Ui64(v17) >> (uint(int64(32)) % 64)))
	v21 = F__ZN5mtr_t12x_lock_spaceEj(m, l2, v20)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		m.ExcPending = 0
		m.G0 = v15
		F__ZSt9terminatev(m)
		mBase = m.M
		v163 = m.ExcPending
		if v163 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
		v24 = v23 + l1
		v25 = int32(0)
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 192, 4)))
		if v26&int32(16) == v25 {
		} else {
		}
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
		v47 = int32(8)
		if v20 != int32(base.Ui32((v41^base.I32_rotr(v41, int32(16)))&int32(-16711936))>>(uint(v47)%32))^base.I32_rotr(v41, v47) {
			v116 = v25
			v120 = v20
			v122 = int32(1)
			v124 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v21, int32(92), 4)))))
			if base.Ui32(int32(1073741823)) < base.Ui32(v124) {
				v167 = v122
				m.G0 = v15 + int32(16)
				return v167
			} else {
				if v116 == int32(0) {
					v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 52, 4)))
					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v130
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = uint32(v17)
					F__Z17sql_print_warningPKcz(m, int32(8510565), v15)
					mBase = m.M
					v135 = m.ExcPending
					if v135 != 0 {
						m.ExcPending = 0
						m.G0 = v15
						F__ZSt9terminatev(m)
						mBase = m.M
						v163 = m.ExcPending
						if v163 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v167 = v122
						m.G0 = v15 + int32(16)
						return v167
					}
				} else {
					v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 192, 1))))
					if v136&int32(16) != 0 {
						v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
						v147 = F__ZL18fseg_free_step_lowP11fil_space_tPhP11buf_block_tP5mtr_tPKhb(m, v21, v116, v120, l2, v146, l3)
						mBase = m.M
						v148 = m.ExcPending
						if v148 != 0 {
							m.ExcPending = 0
							m.G0 = v15
							F__ZSt9terminatev(m)
							mBase = m.M
							v163 = m.ExcPending
							if v163 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v167 = base.B2i32(v147 != int32(9))
							m.G0 = v15 + int32(16)
							return v167
						}
					} else {
						v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 168, 4)))
						v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 24, 2))))
						if v140 == int32(768) {
							v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
							v147 = F__ZL18fseg_free_step_lowP11fil_space_tPhP11buf_block_tP5mtr_tPKhb(m, v21, v116, v120, l2, v146, l3)
							mBase = m.M
							v148 = m.ExcPending
							if v148 != 0 {
								m.ExcPending = 0
								m.G0 = v15
								F__ZSt9terminatev(m)
								mBase = m.M
								v163 = m.ExcPending
								if v163 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v167 = base.B2i32(v147 != int32(9))
								m.G0 = v15 + int32(16)
								return v167
							}
						} else {
							F__Z20fil_block_reset_typeRK11buf_block_tmP5mtr_t(m, v120, int32(3), l2)
							mBase = m.M
							v145 = m.ExcPending
							if v145 != 0 {
								m.ExcPending = 0
								m.G0 = v15
								F__ZSt9terminatev(m)
								mBase = m.M
								v163 = m.ExcPending
								if v163 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
								v147 = F__ZL18fseg_free_step_lowP11fil_space_tPhP11buf_block_tP5mtr_tPKhb(m, v21, v116, v120, l2, v146, l3)
								mBase = m.M
								v148 = m.ExcPending
								if v148 != 0 {
									m.ExcPending = 0
									m.G0 = v15
									F__ZSt9terminatev(m)
									mBase = m.M
									v163 = m.ExcPending
									if v163 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v167 = base.B2i32(v147 != int32(9))
									m.G0 = v15 + int32(16)
									return v167
								}
							}
						}
					}
				}
			}
		} else {
			v53 = int32(0)
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
			v55 = int32(16)
			v60 = int32(8)
			v73 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(int32(base.Ui32((v54^base.I32_rotr(v54, v55))&int32(-16711936))>>(uint(v60)%32))^base.I32_rotr(v54, v60))|v17&int64(-4294967296), int32(4), v53, v55, l2, v53)
			mBase = m.M
			v74 = m.ExcPending
			if v74 != 0 {
				m.ExcPending = 0
				m.G0 = v15
				F__ZSt9terminatev(m)
				mBase = m.M
				v163 = m.ExcPending
				if v163 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v73 == int32(0) {
					v116 = v25
					v120 = v53
				} else {
					v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 2))))
					v78 = int32(8)
					v84 = (v77<<(uint(v78)%32) | int32(base.Ui32(v77)>>(uint(v78)%32))) & int32(65535)
					v87 = base.AtomicLoad32_16u(m, v73, int32(178))
					v89 = v87 & int32(7)
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
					if v89 != 0 {
						v93 = int32(512) << (uint(v89) % 32)
					} else {
						v93 = v92
					}
					if base.Ui32(v93) <= base.Ui32(v84) {
						v116 = v25
						v120 = v73
					} else {
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 168, 4)))
						v96 = v95 + v84
						v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 8)))
						if v97 == int64(0) {
							v116 = v25
							v120 = v73
						} else {
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 60, 4)))
							v106 = int32(8)
							v110 = int32(base.Ui32((v100^base.I32_rotr(v100, int32(16)))&int32(-16711936))>>(uint(v106)%32)) ^ base.I32_rotr(v100, v106)
							v111 = int32(97937874)
							if base.B2i32(base.Ui32(v110) < base.Ui32(v111)) == base.B2i32(base.Ui32(v111) < base.Ui32(v110)) {
								v116 = v96
								v120 = v73
							} else {
								v116 = v25
								v120 = v73
							}
						}
					}
				}
				v122 = int32(1)
				v124 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v21, int32(92), 4)))))
				if base.Ui32(int32(1073741823)) < base.Ui32(v124) {
					v167 = v122
					m.G0 = v15 + int32(16)
					return v167
				} else {
					if v116 == int32(0) {
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 52, 4)))
						v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v130
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = uint32(v17)
						F__Z17sql_print_warningPKcz(m, int32(8510565), v15)
						mBase = m.M
						v135 = m.ExcPending
						if v135 != 0 {
							m.ExcPending = 0
							m.G0 = v15
							F__ZSt9terminatev(m)
							mBase = m.M
							v163 = m.ExcPending
							if v163 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v167 = v122
							m.G0 = v15 + int32(16)
							return v167
						}
					} else {
						v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 192, 1))))
						if v136&int32(16) != 0 {
							v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
							v147 = F__ZL18fseg_free_step_lowP11fil_space_tPhP11buf_block_tP5mtr_tPKhb(m, v21, v116, v120, l2, v146, l3)
							mBase = m.M
							v148 = m.ExcPending
							if v148 != 0 {
								m.ExcPending = 0
								m.G0 = v15
								F__ZSt9terminatev(m)
								mBase = m.M
								v163 = m.ExcPending
								if v163 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v167 = base.B2i32(v147 != int32(9))
								m.G0 = v15 + int32(16)
								return v167
							}
						} else {
							v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 168, 4)))
							v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 24, 2))))
							if v140 == int32(768) {
								v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
								v147 = F__ZL18fseg_free_step_lowP11fil_space_tPhP11buf_block_tP5mtr_tPKhb(m, v21, v116, v120, l2, v146, l3)
								mBase = m.M
								v148 = m.ExcPending
								if v148 != 0 {
									m.ExcPending = 0
									m.G0 = v15
									F__ZSt9terminatev(m)
									mBase = m.M
									v163 = m.ExcPending
									if v163 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v167 = base.B2i32(v147 != int32(9))
									m.G0 = v15 + int32(16)
									return v167
								}
							} else {
								F__Z20fil_block_reset_typeRK11buf_block_tmP5mtr_t(m, v120, int32(3), l2)
								mBase = m.M
								v145 = m.ExcPending
								if v145 != 0 {
									m.ExcPending = 0
									m.G0 = v15
									F__ZSt9terminatev(m)
									mBase = m.M
									v163 = m.ExcPending
									if v163 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
									v147 = F__ZL18fseg_free_step_lowP11fil_space_tPhP11buf_block_tP5mtr_tPKhb(m, v21, v116, v120, l2, v146, l3)
									mBase = m.M
									v148 = m.ExcPending
									if v148 != 0 {
										m.ExcPending = 0
										m.G0 = v15
										F__ZSt9terminatev(m)
										mBase = m.M
										v163 = m.ExcPending
										if v163 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v167 = base.B2i32(v147 != int32(9))
										m.G0 = v15 + int32(16)
										return v167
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
func F__Z25ha_resolve_by_legacy_typeP3THD14legacy_db_type(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	v3 = int32(0)
	if l1 == v3 {
		v37 = v3
		return v37
	} else {
		if l1 == int32(127) {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2468, 4)))
			if v8 != 0 {
				v32 = v8
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(36))), 0, 4)))
				v37 = v35
				return v37
			} else {
				v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403524, 0, 4)))
				v11 = F__Z11plugin_lockP3THDP13st_plugin_int(m, l0, v10)
				mBase = m.M
				v14 = m.ExcPending
				if v14 != 0 {
					return int32(0)
				} else {
					v32 = v11
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(36))), 0, 4)))
					v37 = v35
					return v37
				}
			}
		} else {
			if base.Ui32(int32(125)) < base.Ui32(l1-int32(1)) {
				v37 = v3
				return v37
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1<<(uint(int32(2))%32))), 27460560, 4)))
				if v21 == int32(0) {
					v37 = v3
					return v37
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24<<(uint(int32(2))%32))), 27460256, 4)))
					v28 = F__Z11plugin_lockP3THDP13st_plugin_int(m, l0, v27)
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return int32(0)
					} else {
						if v28 == int32(0) {
							v37 = v3
						} else {
							v32 = v28
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(36))), 0, 4)))
							v37 = v35
						}
						return v37
					}
				}
			}
		}
	}
}
func F__Z25innodb_binlog_oob_orderedP3THDPKhmPPvS4_S4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int64
	_ = v48
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v77, v77__h uint64
	_, _ = v77, v77__h
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v100 int64
	_ = v100
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v198 int64
	_ = v198
	var v200 int64
	_ = v200
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v218 int64
	_ = v218
	var v219 int64
	_ = v219
	var v220 int64
	_ = v220
	var v221 int64
	_ = v221
	var v230 int32
	_ = v230
	var v238 int32
	_ = v238
	var v239 int64
	_ = v239
	var v240 int64
	_ = v240
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int64
	_ = v245
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v281 int32
	_ = v281
	var v289 int32
	_ = v289
	var v290 int64
	_ = v290
	var v291 int64
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int64
	_ = v296
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v332 int32
	_ = v332
	var v340 int32
	_ = v340
	var v341 int64
	_ = v341
	var v342 int64
	_ = v342
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int64
	_ = v347
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v383 int32
	_ = v383
	var v391 int32
	_ = v391
	var v392 int64
	_ = v392
	var v393 int64
	_ = v393
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int64
	_ = v398
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v434 int32
	_ = v434
	var v442 int32
	_ = v442
	var v443 int64
	_ = v443
	var v444 int64
	_ = v444
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int64
	_ = v449
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v530 int64
	_ = v530
	var v532 int64
	_ = v532
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v566 int32
	_ = v566
	var v570 int32
	_ = v570
	var v574 int32
	_ = v574
	var v577 int64
	_ = v577
	var v581 int32
	_ = v581
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v594, v594__h uint64
	_, _ = v594, v594__h
	var v597 int32
	_ = v597
	var v601 int32
	_ = v601
	var v608 int32
	_ = v608
	var v612 int32
	_ = v612
	var v615 int64
	_ = v615
	var v617 int32
	_ = v617
	var v622 int32
	_ = v622
	var v625 int64
	_ = v625
	var v628 int64
	_ = v628
	var v637 int32
	_ = v637
	var v645 int32
	_ = v645
	var v646 int64
	_ = v646
	var v647 int64
	_ = v647
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v652 int64
	_ = v652
	var v662 int32
	_ = v662
	var v664 int32
	_ = v664
	var v676 int32
	_ = v676
	var v679 int32
	_ = v679
	var v688 int32
	_ = v688
	var v689 int64
	_ = v689
	var v697 int32
	_ = v697
	var v698 int64
	_ = v698
	var v699 int64
	_ = v699
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v704 int64
	_ = v704
	var v714 int32
	_ = v714
	var v716 int32
	_ = v716
	var v728 int32
	_ = v728
	var v731 int32
	_ = v731
	var v740 int32
	_ = v740
	var v741 int64
	_ = v741
	var v749 int32
	_ = v749
	var v750 int64
	_ = v750
	var v751 int64
	_ = v751
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v756 int64
	_ = v756
	var v766 int32
	_ = v766
	var v768 int32
	_ = v768
	var v780 int32
	_ = v780
	var v783 int32
	_ = v783
	var v792 int32
	_ = v792
	var v800 int32
	_ = v800
	var v801 int64
	_ = v801
	var v802 int64
	_ = v802
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v807 int64
	_ = v807
	var v817 int32
	_ = v817
	var v819 int32
	_ = v819
	var v831 int32
	_ = v831
	var v834 int32
	_ = v834
	var v843 int32
	_ = v843
	var v851 int32
	_ = v851
	var v852 int64
	_ = v852
	var v853 int64
	_ = v853
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v858 int64
	_ = v858
	var v868 int32
	_ = v868
	var v870 int32
	_ = v870
	var v882 int32
	_ = v882
	var v885 int32
	_ = v885
	var v897 int32
	_ = v897
	var v898 int32
	_ = v898
	var v915 int32
	_ = v915
	var v918 int32
	_ = v918
	var v922 int32
	_ = v922
	var v924 int32
	_ = v924
	var v932 int32
	_ = v932
	var v934 int32
	_ = v934
	var v936 int32
	_ = v936
	var v937 int64
	_ = v937
	var v939 int64
	_ = v939
	var v946 int64
	_ = v946
	var v953 int32
	_ = v953
	var v962 int32
	_ = v962
	var v963 int64
	_ = v963
	var v964 int64
	_ = v964
	var v966 int32
	_ = v966
	var v967 int32
	_ = v967
	var v968 int32
	_ = v968
	var v969 int64
	_ = v969
	var v979 int32
	_ = v979
	var v981 int32
	_ = v981
	var v993 int32
	_ = v993
	var v996 int32
	_ = v996
	var v1005 int32
	_ = v1005
	var v1006 int64
	_ = v1006
	var v1014 int32
	_ = v1014
	var v1015 int64
	_ = v1015
	var v1016 int64
	_ = v1016
	var v1018 int32
	_ = v1018
	var v1019 int32
	_ = v1019
	var v1020 int32
	_ = v1020
	var v1021 int64
	_ = v1021
	var v1031 int32
	_ = v1031
	var v1033 int32
	_ = v1033
	var v1045 int32
	_ = v1045
	var v1048 int32
	_ = v1048
	var v1057 int32
	_ = v1057
	var v1058 int64
	_ = v1058
	var v1066 int32
	_ = v1066
	var v1067 int64
	_ = v1067
	var v1068 int64
	_ = v1068
	var v1070 int32
	_ = v1070
	var v1071 int32
	_ = v1071
	var v1072 int32
	_ = v1072
	var v1073 int64
	_ = v1073
	var v1083 int32
	_ = v1083
	var v1085 int32
	_ = v1085
	var v1097 int32
	_ = v1097
	var v1100 int32
	_ = v1100
	var v1109 int32
	_ = v1109
	var v1110 int64
	_ = v1110
	var v1118 int32
	_ = v1118
	var v1119 int64
	_ = v1119
	var v1120 int64
	_ = v1120
	var v1122 int32
	_ = v1122
	var v1123 int32
	_ = v1123
	var v1124 int32
	_ = v1124
	var v1125 int64
	_ = v1125
	var v1135 int32
	_ = v1135
	var v1137 int32
	_ = v1137
	var v1149 int32
	_ = v1149
	var v1152 int32
	_ = v1152
	var v1161 int32
	_ = v1161
	var v1162 int64
	_ = v1162
	var v1170 int32
	_ = v1170
	var v1171 int64
	_ = v1171
	var v1172 int64
	_ = v1172
	var v1174 int32
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1176 int32
	_ = v1176
	var v1177 int64
	_ = v1177
	var v1187 int32
	_ = v1187
	var v1189 int32
	_ = v1189
	var v1201 int32
	_ = v1201
	var v1204 int32
	_ = v1204
	var v1217 int32
	_ = v1217
	var v1218 int64
	_ = v1218
	var v1219 int32
	_ = v1219
	var v1221 int64
	_ = v1221
	var v1222 int32
	_ = v1222
	var v1226 int32
	_ = v1226
	var v1227 int32
	_ = v1227
	var v1244 int32
	_ = v1244
	var v1247 int32
	_ = v1247
	var v1251 int32
	_ = v1251
	var v1253 int32
	_ = v1253
	var v1261 int32
	_ = v1261
	var v1263 int32
	_ = v1263
	var v1277 int32
	_ = v1277
	var v1278 int64
	_ = v1278
	var v1282 int32
	_ = v1282
	var v1290 int32
	_ = v1290
	var v1296 int64
	_ = v1296
	var v1298 int32
	_ = v1298
	var v1302 int64
	_ = v1302
	var v1312 int32
	_ = v1312
	var v1321 int32
	_ = v1321
	var v1324 int64
	_ = v1324
	var v1327 int32
	_ = v1327
	var v1332 int64
	_ = v1332
	var v1334 int64
	_ = v1334
	var v1341 int32
	_ = v1341
	var v1350 int32
	_ = v1350
	var v1357 int32
	_ = v1357
	v17 = m.G0
	v19 = v17 - int32(896)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v21 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L1:
	;
	m.G0 = v19 + int32(896)
	return v1357
L2:
	;
	F__ZN5mtr_tD2Ev(m, v168)
	mBase = m.M
	v1350 = m.ExcPending
	if v1350 != 0 {
		goto L12
	} else {
		goto L168
	}
L3:
	;
	v1321 = int32(0)
	v1324 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589512), int32(0), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1312)), 0, 8))) = v1324
	v1327 = int32(3)
	v1332 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, base.I32_wrap_i64(v1324)&v1327<<(uint(v1327)%32), int32(27589568), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1312)), 8, 8))) = v1332
	v1334 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 696, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1312)), 16, 8))) = v1334
	v1341 = v1321
	goto L2
L4:
	;
	v1296 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 880, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 72, 8))) = v1296
	v1298 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 96, 4))) = v1298
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 88, 8))) = int64(0)
	v1302 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 888, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 80, 8))) = v1302
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 56, 4))) = v1298
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 32, 8))) = v1302
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 24, 8))) = v1296
	v1312 = v81
	goto L3
L5:
	;
	v1357 = int32(1)
	goto L1
L6:
	;
	if l4 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 60, 4))) = int32(10)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 8))) = int64(-1)
	v75 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 64, 2))) = uint16(v75)
	v77, v77__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v25, int32(44), v77, v77__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v25
	v81 = v25
	goto L6
L8:
	;
	v25 = F___wrap_malloc(m, int32(392))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	goto L10
L10:
	;
	v59 = int32(1)
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 65, 1))))
	if v60 != v59 {
		v81 = v21
		goto L6
	} else {
		goto L25
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
	goto L5
L12:
	;
	return int32(0)
L13:
	;
	if v25 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v30 = F_lf_pinbox_get_pins(m, int32(27589628))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L12
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(392)
	F_my_error(m, int32(1037), int32(0), v19)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L12
	} else {
		goto L24
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 40, 4))) = v30
	if v30 != 0 {
		goto L7
	} else {
		goto L18
	}
L18:
	;
	v34 = int32(0)
	F_my_error(m, int32(1041), v34, v34)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L12
	} else {
		goto L19
	}
L19:
	;
	if v25 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L11
L21:
	;
	F_dlfree(m, v25)
	mBase = m.M
	goto L20
L22:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v41 == int32(0) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v45 = F_malloc_usable_size(m, v25)
	mBase = m.M
	v48 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v45))
	goto L21
L24:
	;
	goto L11
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 4))) = int32(8780223)
	F_my_error(m, int32(1399), int32(0), v19-int32(-64))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L12
	} else {
		goto L26
	}
L26:
	;
	v1357 = v59
	goto L1
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4))) = v106
	F_my_error(m, int32(1037), int32(0), v19+int32(48))
	mBase = m.M
	v1290 = m.ExcPending
	if v1290 != 0 {
		goto L12
	} else {
		goto L167
	}
L28:
	;
	if l5 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L29:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 44, 4)))
	if v85 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 4))) = v115
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 56, 4)))
	v119 = v117 << (uint(int32(5)) % 32)
	if v119 != 0 {
		goto L41
	} else {
		goto L42
	}
L31:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 56, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
	if base.Ui32(v86) <= base.Ui32(v87) {
		v114 = v85
		v115 = v86
		goto L30
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	if v85 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	goto L33
L35:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 56, 4)))
	v106 = v102<<(uint(int32(5))%32) | int32(16)
	v107 = F___wrap_malloc(m, v106)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L12
	} else {
		goto L39
	}
L36:
	;
	F_dlfree(m, v85)
	mBase = m.M
	goto L35
L37:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v93 == int32(0) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v97 = F_malloc_usable_size(m, v85)
	mBase = m.M
	v100 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v97))
	goto L36
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 44, 4))) = v107
	if v107 == int32(0) {
		goto L27
	} else {
		goto L40
	}
L40:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 8, 4))) = v112
	v114 = v107
	v115 = v112
	goto L30
L41:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 44, 4)))
	base.MemoryCopy(m, v120+int32(16), v81+int32(72), v119)
	goto L43
L42:
	;
	goto L43
L43:
	;
	v126 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v126
	if l2 != 0 {
		goto L28
	} else {
		goto L44
	}
L44:
	;
	if l5 == int32(0) {
		v1357 = v126
		goto L1
	} else {
		goto L45
	}
L45:
	;
	goto L28
L46:
	;
	v168 = v19 + int32(160)
	v169 = F__Z10thd_to_trxPK3THD(m, l0)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L12
	} else {
		goto L57
	}
L47:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 56, 4)))
	v139 = v135<<(uint(int32(5))%32) | int32(16)
	v140 = F___wrap_malloc(m, v139)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L12
	} else {
		goto L48
	}
L48:
	;
	if v140 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = v139
	F_my_error(m, int32(1037), int32(0), v19+int32(32))
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L12
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4))) = v151
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4, 4))) = v153
	v156 = v153 << (uint(int32(5)) % 32)
	if v156 != 0 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	goto L5
L53:
	;
	base.MemoryCopy(m, v140+int32(16), v81+int32(72), v156)
	goto L55
L54:
	;
	goto L55
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 48, 4))) = v140
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v140
	if l2 != 0 {
		goto L46
	} else {
		goto L56
	}
L56:
	;
	v1357 = int32(0)
	goto L1
L57:
	;
	v171 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 688, 4))) = v171
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 160, 4))) = v171
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 12, 4))) = v169
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 20, 4))) = v19 + int32(192)
	v185 = v19 + int32(324)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 176, 4))) = v185
	v188 = v19 + int32(332)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 168, 4))) = v188
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 164, 4))) = v188
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 172, 4))) = v185
	goto L58
L58:
	;
	goto L59
L59:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 56, 4)))
	if v192 != 0 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v1277 = int32(m.ExcTag)
	v1278 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v19
	F__ZN5mtr_tD2Ev(m, v168)
	mBase = m.M
	v1282 = m.ExcPending
	if v1282 != 0 {
		goto L12
	} else {
		goto L166
	}
L62:
	;
	v198 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v192<<(uint(int32(5))%32)+int32(56))), 0, 8)))
	v200 = v198 + int64(1)
	if v192 == int32(1) {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	goto L64
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 104, 4))) = l1
	v946 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 88, 8))) = v946
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 80, 4))) = int32(16875556)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 96, 8))) = base.I64_extend_i32_u(l2)
	v953 = v19 + int32(112)
	v962 = v953 & int32(-8)
	v963 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v962)), 0, 8)))
	v964 = int64(-1)
	v966 = v953 & int32(7)
	v967 = int32(3)
	v968 = v966 << (uint(v967) % 32)
	v969 = base.I64_extend_i32_u(v968)
	v979 = int32(66) - base.I32_wrap_i64(base.I64_clz(int64(1)))
	v981 = int32(base.Ui32(v979) >> (uint(v967) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v962)), 0, 8))) = v963&(v964<<(uint(v969)%64)^v964) | (base.I64_extend_i32_u(v981-int32(base.Ui32(v979)>>(uint(int32(6))%32)))|v946)<<(uint(v969)%64)
	v993 = v981 + int32(1)
	v996 = int32(base.Ui32(v993)>>(uint(v967)%32)) | v993
	if base.Ui32(int32(8)) <= base.Ui32(v996+v966) {
		goto L143
	} else {
		goto L144
	}
L65:
	;
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 60, 4)))
	v546 = v192 + int32(1)
	if base.Ui32(v546) <= base.Ui32(v544) {
		goto L92
	} else {
		goto L93
	}
L66:
	;
	v204 = v81 + int32(72)
	v206 = v192 - int32(2)
	v207 = int32(5)
	v209 = v204 + v206<<(uint(v207)%32)
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 24, 4)))
	v212 = v192 - int32(1)
	v215 = v204 + v212<<(uint(v207)%32)
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 24, 4)))
	if v210 != v216 {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 8, 8)))
	v219 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 8)))
	v220 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 8, 8)))
	v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 104, 4))) = l1
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 96, 8))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 88, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 80, 4))) = int32(16875556)
	v230 = v19 + int32(112)
	v238 = v230 & int32(-8)
	v239 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 8)))
	v240 = int64(-1)
	v242 = v230 & int32(7)
	v243 = int32(3)
	v244 = v242 << (uint(v243) % 32)
	v245 = base.I64_extend_i32_u(v244)
	v255 = int32(66) - base.I32_wrap_i64(base.I64_clz(v200|int64(1)))
	v257 = int32(base.Ui32(v255) >> (uint(v243) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 8))) = v239&(v240<<(uint(v245)%64)^v240) | (base.I64_extend_i32_u(v257-int32(base.Ui32(v255)>>(uint(int32(6))%32)))|v200<<(uint(int64(3))%64))<<(uint(v245)%64)
	v269 = v257 + int32(1)
	v272 = int32(base.Ui32(v269)>>(uint(v243)%32)) | v269
	if base.Ui32(int32(8)) <= base.Ui32(v272+v242) {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	v289 = v281 & int32(-8)
	v290 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 8)))
	v291 = int64(-1)
	v293 = v281 & int32(7)
	v294 = int32(3)
	v295 = v293 << (uint(v294) % 32)
	v296 = base.I64_extend_i32_u(v295)
	v306 = int32(66) - base.I32_wrap_i64(base.I64_clz(v221|int64(1)))
	v308 = int32(base.Ui32(v306) >> (uint(v294) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 8))) = v290&(v291<<(uint(v296)%64)^v291) | (base.I64_extend_i32_u(v308-int32(base.Ui32(v306)>>(uint(int32(6))%32)))|v221<<(uint(int64(3))%64))<<(uint(v296)%64)
	v320 = v308 + int32(1)
	v323 = int32(base.Ui32(v320)>>(uint(v294)%32)) | v320
	if base.Ui32(int32(8)) <= base.Ui32(v323+v293) {
		goto L73
	} else {
		goto L74
	}
L69:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 8, 8))) = int64(base.Ui64(v200) >> (uint(base.I64_extend_i32_u(int32(61)-v244)) % 64))
	goto L71
L70:
	;
	goto L71
L71:
	;
	v281 = v230 + v272
	goto L68
L72:
	;
	v340 = v332 & int32(-8)
	v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 8)))
	v342 = int64(-1)
	v344 = v332 & int32(7)
	v345 = int32(3)
	v346 = v344 << (uint(v345) % 32)
	v347 = base.I64_extend_i32_u(v346)
	v357 = int32(66) - base.I32_wrap_i64(base.I64_clz(v220|int64(1)))
	v359 = int32(base.Ui32(v357) >> (uint(v345) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 8))) = v341&(v342<<(uint(v347)%64)^v342) | (base.I64_extend_i32_u(v359-int32(base.Ui32(v357)>>(uint(int32(6))%32)))|v220<<(uint(int64(3))%64))<<(uint(v347)%64)
	v371 = v359 + int32(1)
	v374 = int32(base.Ui32(v371)>>(uint(v345)%32)) | v371
	if base.Ui32(int32(8)) <= base.Ui32(v374+v344) {
		goto L77
	} else {
		goto L78
	}
L73:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 8, 8))) = int64(base.Ui64(v221) >> (uint(base.I64_extend_i32_u(int32(61)-v295)) % 64))
	goto L75
L74:
	;
	goto L75
L75:
	;
	v332 = v281 + v323
	goto L72
L76:
	;
	v391 = v383 & int32(-8)
	v392 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 8)))
	v393 = int64(-1)
	v395 = v383 & int32(7)
	v396 = int32(3)
	v397 = v395 << (uint(v396) % 32)
	v398 = base.I64_extend_i32_u(v397)
	v408 = int32(66) - base.I32_wrap_i64(base.I64_clz(v219|int64(1)))
	v410 = int32(base.Ui32(v408) >> (uint(v396) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 8))) = v392&(v393<<(uint(v398)%64)^v393) | (base.I64_extend_i32_u(v410-int32(base.Ui32(v408)>>(uint(int32(6))%32)))|v219<<(uint(int64(3))%64))<<(uint(v398)%64)
	v422 = v410 + int32(1)
	v425 = int32(base.Ui32(v422)>>(uint(v396)%32)) | v422
	if base.Ui32(int32(8)) <= base.Ui32(v425+v395) {
		goto L81
	} else {
		goto L82
	}
L77:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 8, 8))) = int64(base.Ui64(v220) >> (uint(base.I64_extend_i32_u(int32(61)-v346)) % 64))
	goto L79
L78:
	;
	goto L79
L79:
	;
	v383 = v332 + v374
	goto L76
L80:
	;
	v442 = v434 & int32(-8)
	v443 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 8)))
	v444 = int64(-1)
	v446 = v434 & int32(7)
	v447 = int32(3)
	v448 = v446 << (uint(v447) % 32)
	v449 = base.I64_extend_i32_u(v448)
	v459 = int32(66) - base.I32_wrap_i64(base.I64_clz(v218|int64(1)))
	v461 = int32(base.Ui32(v459) >> (uint(v447) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 8))) = v443&(v444<<(uint(v449)%64)^v444) | (base.I64_extend_i32_u(v461-int32(base.Ui32(v459)>>(uint(int32(6))%32)))|v218<<(uint(int64(3))%64))<<(uint(v449)%64)
	v473 = v461 + int32(1)
	v476 = int32(base.Ui32(v473)>>(uint(v447)%32)) | v473
	if base.Ui32(int32(8)) <= base.Ui32(v476+v446) {
		goto L85
	} else {
		goto L86
	}
L81:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 8, 8))) = int64(base.Ui64(v219) >> (uint(base.I64_extend_i32_u(int32(61)-v397)) % 64))
	goto L83
L82:
	;
	goto L83
L83:
	;
	v434 = v383 + v425
	goto L80
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 108, 4))) = v434 + v476 - v230
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v206<<(uint(int32(5))%32))), 96, 4)))
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 40, 4)))
	v493 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 688, 4))) = v493
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 160, 4))) = v493
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 2))) = uint16(v493)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = v493
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 16, 4))) = v493
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 712, 4))) = v493
	v510 = v19 + int32(324)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 176, 4))) = v510
	v513 = v19 + int32(332)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 168, 4))) = v513
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 164, 4))) = v513
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 172, 4))) = v510
	v517 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 6, 1))))
	v519 = v517 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 6, 1))) = uint8(v519)
	goto L88
L85:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 8, 8))) = int64(base.Ui64(v218) >> (uint(base.I64_extend_i32_u(int32(61)-v448)) % 64))
	goto L87
L86:
	;
	goto L87
L87:
	;
	goto L84
L88:
	;
	F__Z20fsp_binlog_write_recP15chunk_data_baseP5mtr_thP7LF_PINS(m, v19+int32(880), v19+int32(80), v168, int32(3), v492)
	mBase = m.M
	v527 = m.ExcPending
	if v527 != 0 {
		goto L61
	} else {
		goto L89
	}
L89:
	;
	F__ZN5mtr_t6commitEv(m, v168)
	mBase = m.M
	v529 = m.ExcPending
	if v529 != 0 {
		goto L61
	} else {
		goto L90
	}
L90:
	;
	v530 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 880, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 8))) = v530
	v532 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 888, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 24, 4))) = v491 + int32(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 16, 8))) = v200
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 8, 8))) = v532
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 56, 4))) = v212
	v1312 = v81
	goto L3
L91:
	;
	v622 = v617 + v192<<(uint(int32(5))%32)
	v625 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622+int32(48))), 0, 8)))
	v628 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622+int32(40))), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 104, 4))) = l1
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 96, 8))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 88, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 80, 4))) = int32(16875556)
	v637 = v19 + int32(112)
	v645 = v637 & int32(-8)
	v646 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 0, 8)))
	v647 = int64(-1)
	v649 = v637 & int32(7)
	v650 = int32(3)
	v651 = v649 << (uint(v650) % 32)
	v652 = base.I64_extend_i32_u(v651)
	v662 = int32(66) - base.I32_wrap_i64(base.I64_clz(v200|int64(1)))
	v664 = int32(base.Ui32(v662) >> (uint(v650) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 0, 8))) = v646&(v647<<(uint(v652)%64)^v647) | (base.I64_extend_i32_u(v664-int32(base.Ui32(v662)>>(uint(int32(6))%32)))|v200<<(uint(int64(3))%64))<<(uint(v652)%64)
	v676 = v664 + int32(1)
	v679 = int32(base.Ui32(v676)>>(uint(v650)%32)) | v676
	if base.Ui32(int32(8)) <= base.Ui32(v679+v649) {
		goto L120
	} else {
		goto L121
	}
L92:
	;
	v617 = v543
	goto L91
L93:
	;
	goto L94
L94:
	;
	v549 = v544 + int32(10)
	if base.Ui32(v549) < base.Ui32(v546) {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 0, 8))) = int64(-1)
	v592 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 64, 2))) = uint16(v592)
	v594, v594__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v556, int32(44), v594, v594__h)
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 56, 4)))
	v601 = v597<<(uint(int32(5))%32) + int32(72)
	if v601 != 0 {
		goto L112
	} else {
		goto L113
	}
L96:
	;
	v551 = v546
	goto L98
L97:
	;
	v551 = v549
	goto L98
L98:
	;
	v555 = v551<<(uint(int32(5))%32) + int32(72)
	v556 = F___wrap_malloc(m, v555)
	mBase = m.M
	v557 = m.ExcPending
	if v557 != 0 {
		goto L61
	} else {
		goto L99
	}
L99:
	;
	if v556 != 0 {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v559 = F_lf_pinbox_get_pins(m, int32(27589628))
	mBase = m.M
	v560 = m.ExcPending
	if v560 != 0 {
		goto L61
	} else {
		goto L103
	}
L101:
	;
	goto L102
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v555
	F_my_error(m, int32(1037), int32(0), v19+int32(16))
	mBase = m.M
	v589 = m.ExcPending
	if v589 != 0 {
		goto L61
	} else {
		goto L111
	}
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 40, 4))) = v559
	if v559 != 0 {
		goto L95
	} else {
		goto L104
	}
L104:
	;
	v563 = int32(0)
	F_my_error(m, int32(1041), v563, v563)
	mBase = m.M
	v566 = m.ExcPending
	if v566 != 0 {
		goto L61
	} else {
		goto L105
	}
L105:
	;
	if v556 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	F__ZN5mtr_tD2Ev(m, v168)
	mBase = m.M
	v581 = m.ExcPending
	if v581 != 0 {
		goto L61
	} else {
		goto L110
	}
L107:
	;
	F_dlfree(m, v556)
	mBase = m.M
	goto L106
L108:
	;
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v570 == int32(0) {
		goto L107
	} else {
		goto L109
	}
L109:
	;
	v574 = F_malloc_usable_size(m, v556)
	mBase = m.M
	v577 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v574))
	goto L107
L110:
	;
	v1357 = int32(1)
	goto L1
L111:
	;
	v1341 = int32(1)
	goto L2
L112:
	;
	base.MemoryCopy(m, v556, v543, v601)
	goto L114
L113:
	;
	goto L114
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v556
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 60, 4))) = v551
	if v543 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	v617 = v556
	goto L91
L116:
	;
	F_dlfree(m, v543)
	mBase = m.M
	goto L115
L117:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v608 == int32(0) {
		goto L116
	} else {
		goto L118
	}
L118:
	;
	v612 = F_malloc_usable_size(m, v543)
	mBase = m.M
	v615 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v612))
	goto L116
L119:
	;
	v689 = int64(0)
	v697 = v688 & int32(-8)
	v698 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 0, 8)))
	v699 = int64(-1)
	v701 = v688 & int32(7)
	v702 = int32(3)
	v703 = v701 << (uint(v702) % 32)
	v704 = base.I64_extend_i32_u(v703)
	v714 = int32(66) - base.I32_wrap_i64(base.I64_clz(int64(1)))
	v716 = int32(base.Ui32(v714) >> (uint(v702) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 0, 8))) = v698&(v699<<(uint(v704)%64)^v699) | (base.I64_extend_i32_u(v716-int32(base.Ui32(v714)>>(uint(int32(6))%32)))|v689)<<(uint(v704)%64)
	v728 = v716 + int32(1)
	v731 = int32(base.Ui32(v728)>>(uint(v702)%32)) | v728
	if base.Ui32(int32(8)) <= base.Ui32(v731+v701) {
		goto L124
	} else {
		goto L125
	}
L120:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 8, 8))) = int64(base.Ui64(v200) >> (uint(base.I64_extend_i32_u(int32(61)-v651)) % 64))
	goto L122
L121:
	;
	goto L122
L122:
	;
	v688 = v637 + v679
	goto L119
L123:
	;
	v741 = int64(0)
	v749 = v740 & int32(-8)
	v750 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v749)), 0, 8)))
	v751 = int64(-1)
	v753 = v740 & int32(7)
	v754 = int32(3)
	v755 = v753 << (uint(v754) % 32)
	v756 = base.I64_extend_i32_u(v755)
	v766 = int32(66) - base.I32_wrap_i64(base.I64_clz(int64(1)))
	v768 = int32(base.Ui32(v766) >> (uint(v754) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v749)), 0, 8))) = v750&(v751<<(uint(v756)%64)^v751) | (base.I64_extend_i32_u(v768-int32(base.Ui32(v766)>>(uint(int32(6))%32)))|v741)<<(uint(v756)%64)
	v780 = v768 + int32(1)
	v783 = int32(base.Ui32(v780)>>(uint(v754)%32)) | v780
	if base.Ui32(int32(8)) <= base.Ui32(v783+v753) {
		goto L128
	} else {
		goto L129
	}
L124:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 8, 8))) = int64(base.Ui64(v689) >> (uint(base.I64_extend_i32_u(int32(61)-v703)) % 64))
	goto L126
L125:
	;
	goto L126
L126:
	;
	v740 = v688 + v731
	goto L123
L127:
	;
	v800 = v792 & int32(-8)
	v801 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 0, 8)))
	v802 = int64(-1)
	v804 = v792 & int32(7)
	v805 = int32(3)
	v806 = v804 << (uint(v805) % 32)
	v807 = base.I64_extend_i32_u(v806)
	v817 = int32(66) - base.I32_wrap_i64(base.I64_clz(v628|int64(1)))
	v819 = int32(base.Ui32(v817) >> (uint(v805) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 0, 8))) = v801&(v802<<(uint(v807)%64)^v802) | (base.I64_extend_i32_u(v819-int32(base.Ui32(v817)>>(uint(int32(6))%32)))|v628<<(uint(int64(3))%64))<<(uint(v807)%64)
	v831 = v819 + int32(1)
	v834 = int32(base.Ui32(v831)>>(uint(v805)%32)) | v831
	if base.Ui32(int32(8)) <= base.Ui32(v834+v804) {
		goto L132
	} else {
		goto L133
	}
L128:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v749)), 8, 8))) = int64(base.Ui64(v741) >> (uint(base.I64_extend_i32_u(int32(61)-v755)) % 64))
	goto L130
L129:
	;
	goto L130
L130:
	;
	v792 = v740 + v783
	goto L127
L131:
	;
	v851 = v843 & int32(-8)
	v852 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851)), 0, 8)))
	v853 = int64(-1)
	v855 = v843 & int32(7)
	v856 = int32(3)
	v857 = v855 << (uint(v856) % 32)
	v858 = base.I64_extend_i32_u(v857)
	v868 = int32(66) - base.I32_wrap_i64(base.I64_clz(v625|int64(1)))
	v870 = int32(base.Ui32(v868) >> (uint(v856) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851)), 0, 8))) = v852&(v853<<(uint(v858)%64)^v853) | (base.I64_extend_i32_u(v870-int32(base.Ui32(v868)>>(uint(int32(6))%32)))|v625<<(uint(int64(3))%64))<<(uint(v858)%64)
	v882 = v870 + int32(1)
	v885 = int32(base.Ui32(v882)>>(uint(v856)%32)) | v882
	if base.Ui32(int32(8)) <= base.Ui32(v885+v855) {
		goto L136
	} else {
		goto L137
	}
L132:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 8, 8))) = int64(base.Ui64(v628) >> (uint(base.I64_extend_i32_u(int32(61)-v806)) % 64))
	goto L134
L133:
	;
	goto L134
L134:
	;
	v843 = v792 + v834
	goto L131
L135:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 108, 4))) = v843 + v885 - v637
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 40, 4)))
	v898 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 688, 4))) = v898
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 160, 4))) = v898
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 2))) = uint16(v898)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = v898
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 16, 4))) = v898
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 712, 4))) = v898
	v915 = v19 + int32(324)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 176, 4))) = v915
	v918 = v19 + int32(332)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 168, 4))) = v918
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 164, 4))) = v918
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 172, 4))) = v915
	v922 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 6, 1))))
	v924 = v922 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 6, 1))) = uint8(v924)
	goto L139
L136:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851)), 8, 8))) = int64(base.Ui64(v625) >> (uint(base.I64_extend_i32_u(int32(61)-v857)) % 64))
	goto L138
L137:
	;
	goto L138
L138:
	;
	goto L135
L139:
	;
	F__Z20fsp_binlog_write_recP15chunk_data_baseP5mtr_thP7LF_PINS(m, v19+int32(880), v19+int32(80), v168, int32(3), v897)
	mBase = m.M
	v932 = m.ExcPending
	if v932 != 0 {
		goto L61
	} else {
		goto L140
	}
L140:
	;
	F__ZN5mtr_t6commitEv(m, v168)
	mBase = m.M
	v934 = m.ExcPending
	if v934 != 0 {
		goto L61
	} else {
		goto L141
	}
L141:
	;
	v936 = v622 + int32(72)
	v937 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 880, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 0, 8))) = v937
	v939 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 888, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 24, 4))) = int32(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 16, 8))) = v200
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 8, 8))) = v939
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 56, 4))) = v546
	v1312 = v617
	goto L3
L142:
	;
	v1006 = int64(0)
	v1014 = v1005 & int32(-8)
	v1015 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1014)), 0, 8)))
	v1016 = int64(-1)
	v1018 = v1005 & int32(7)
	v1019 = int32(3)
	v1020 = v1018 << (uint(v1019) % 32)
	v1021 = base.I64_extend_i32_u(v1020)
	v1031 = int32(66) - base.I32_wrap_i64(base.I64_clz(int64(1)))
	v1033 = int32(base.Ui32(v1031) >> (uint(v1019) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1014)), 0, 8))) = v1015&(v1016<<(uint(v1021)%64)^v1016) | (base.I64_extend_i32_u(v1033-int32(base.Ui32(v1031)>>(uint(int32(6))%32)))|v1006)<<(uint(v1021)%64)
	v1045 = v1033 + int32(1)
	v1048 = int32(base.Ui32(v1045)>>(uint(v1019)%32)) | v1045
	if base.Ui32(int32(8)) <= base.Ui32(v1048+v1018) {
		goto L147
	} else {
		goto L148
	}
L143:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v962)), 8, 8))) = int64(base.Ui64(v946) >> (uint(base.I64_extend_i32_u(int32(61)-v968)) % 64))
	goto L145
L144:
	;
	goto L145
L145:
	;
	v1005 = v953 + v996
	goto L142
L146:
	;
	v1058 = int64(0)
	v1066 = v1057 & int32(-8)
	v1067 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1066)), 0, 8)))
	v1068 = int64(-1)
	v1070 = v1057 & int32(7)
	v1071 = int32(3)
	v1072 = v1070 << (uint(v1071) % 32)
	v1073 = base.I64_extend_i32_u(v1072)
	v1083 = int32(66) - base.I32_wrap_i64(base.I64_clz(int64(1)))
	v1085 = int32(base.Ui32(v1083) >> (uint(v1071) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1066)), 0, 8))) = v1067&(v1068<<(uint(v1073)%64)^v1068) | (base.I64_extend_i32_u(v1085-int32(base.Ui32(v1083)>>(uint(int32(6))%32)))|v1058)<<(uint(v1073)%64)
	v1097 = v1085 + int32(1)
	v1100 = int32(base.Ui32(v1097)>>(uint(v1071)%32)) | v1097
	if base.Ui32(int32(8)) <= base.Ui32(v1100+v1070) {
		goto L151
	} else {
		goto L152
	}
L147:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1014)), 8, 8))) = int64(base.Ui64(v1006) >> (uint(base.I64_extend_i32_u(int32(61)-v1020)) % 64))
	goto L149
L148:
	;
	goto L149
L149:
	;
	v1057 = v1005 + v1048
	goto L146
L150:
	;
	v1110 = int64(0)
	v1118 = v1109 & int32(-8)
	v1119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1118)), 0, 8)))
	v1120 = int64(-1)
	v1122 = v1109 & int32(7)
	v1123 = int32(3)
	v1124 = v1122 << (uint(v1123) % 32)
	v1125 = base.I64_extend_i32_u(v1124)
	v1135 = int32(66) - base.I32_wrap_i64(base.I64_clz(int64(1)))
	v1137 = int32(base.Ui32(v1135) >> (uint(v1123) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1118)), 0, 8))) = v1119&(v1120<<(uint(v1125)%64)^v1120) | (base.I64_extend_i32_u(v1137-int32(base.Ui32(v1135)>>(uint(int32(6))%32)))|v1110)<<(uint(v1125)%64)
	v1149 = v1137 + int32(1)
	v1152 = int32(base.Ui32(v1149)>>(uint(v1123)%32)) | v1149
	if base.Ui32(int32(8)) <= base.Ui32(v1152+v1122) {
		goto L155
	} else {
		goto L156
	}
L151:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1066)), 8, 8))) = int64(base.Ui64(v1058) >> (uint(base.I64_extend_i32_u(int32(61)-v1072)) % 64))
	goto L153
L152:
	;
	goto L153
L153:
	;
	v1109 = v1057 + v1100
	goto L150
L154:
	;
	v1162 = int64(0)
	v1170 = v1161 & int32(-8)
	v1171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1170)), 0, 8)))
	v1172 = int64(-1)
	v1174 = v1161 & int32(7)
	v1175 = int32(3)
	v1176 = v1174 << (uint(v1175) % 32)
	v1177 = base.I64_extend_i32_u(v1176)
	v1187 = int32(66) - base.I32_wrap_i64(base.I64_clz(int64(1)))
	v1189 = int32(base.Ui32(v1187) >> (uint(v1175) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1170)), 0, 8))) = v1171&(v1172<<(uint(v1177)%64)^v1172) | (base.I64_extend_i32_u(v1189-int32(base.Ui32(v1187)>>(uint(int32(6))%32)))|v1162)<<(uint(v1177)%64)
	v1201 = v1189 + int32(1)
	v1204 = int32(base.Ui32(v1201)>>(uint(v1175)%32)) | v1201
	if base.Ui32(int32(8)) <= base.Ui32(v1204+v1174) {
		goto L159
	} else {
		goto L160
	}
L155:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1118)), 8, 8))) = int64(base.Ui64(v1110) >> (uint(base.I64_extend_i32_u(int32(61)-v1124)) % 64))
	goto L157
L156:
	;
	goto L157
L157:
	;
	v1161 = v1109 + v1152
	goto L154
L158:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 108, 4))) = v1161 + v1204 - v953
	v1217 = int32(0)
	v1218 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589512), int32(0), 8)))))
	v1219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 40, 4)))
	v1221 = F__ZN17ibb_file_oob_refs11oob_ref_incEyP7LF_PINSb(m, v1218, v1219, v1217)
	mBase = m.M
	v1222 = m.ExcPending
	if v1222 != 0 {
		goto L61
	} else {
		goto L162
	}
L159:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1170)), 8, 8))) = int64(base.Ui64(v1162) >> (uint(base.I64_extend_i32_u(int32(61)-v1176)) % 64))
	goto L161
L160:
	;
	goto L161
L161:
	;
	goto L158
L162:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 64, 1))) = uint8(base.B2i32(v1221 != int64(-1)))
	v1226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 40, 4)))
	v1227 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 688, 4))) = v1227
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 160, 4))) = v1227
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 2))) = uint16(v1227)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = v1227
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 16, 4))) = v1227
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 712, 4))) = v1227
	v1244 = v19 + int32(324)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 176, 4))) = v1244
	v1247 = v19 + int32(332)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 168, 4))) = v1247
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 164, 4))) = v1247
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 172, 4))) = v1244
	v1251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 6, 1))))
	v1253 = v1251 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 6, 1))) = uint8(v1253)
	goto L163
L163:
	;
	F__Z20fsp_binlog_write_recP15chunk_data_baseP5mtr_thP7LF_PINS(m, v19+int32(880), v19+int32(80), v168, int32(3), v1226)
	mBase = m.M
	v1261 = m.ExcPending
	if v1261 != 0 {
		goto L61
	} else {
		goto L164
	}
L164:
	;
	F__ZN5mtr_t6commitEv(m, v168)
	mBase = m.M
	v1263 = m.ExcPending
	if v1263 != 0 {
		goto L61
	} else {
		goto L165
	}
L165:
	;
	goto L4
L166:
	;
	{
		m.ExcTag = uint32(v1277)
		m.ExcVals[0] = uint64(v1278)
		m.ExcPending = 1
	}
	goto L12
L167:
	;
	goto L5
L168:
	;
	v1357 = v1341
	goto L1
}
func F__Z25mark_unsupported_functionPKcS0_Pvj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = m.G1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(372))), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	v16 = F_strlen(m, l0)
	mBase = m.M
	v17 = F_strlen(m, l1)
	mBase = m.M
	v21 = F_alloc_root(m, v15, v16+v17+int32(1))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return int32(0)
	} else {
		if v21 == int32(0) {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v27 | l3
			if base.Ui32(v27) < base.Ui32(l3) {
				v69 = int32(8953159)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v69
			} else {
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = l1
			v37 = m.G0
			v39 = v37 - int32(16)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))) = v9
			if l0 != 0 {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4)))
				v42 = v21
				v43 = l0
				v44 = v41
				for {
					v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))) = uint8(v47)
					if v47 != 0 {
						v49 = int32(1)
						v42 = v42 + v49
						v43 = v43 + v49
						continue
					} else {
					}
					v54 = v44 + int32(4)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))) = v54
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
					if v56 != 0 {
						v43 = v56
						v44 = v54
						continue
					} else {
						break
					}
					break
				}
				v57 = v42
			} else {
				v57 = v21
			}
			v62 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))) = uint8(v62)
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v64 | l3
			if base.Ui32(l3) <= base.Ui32(v64) {
			} else {
				v69 = v21
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v69
			}
		}
		m.G0 = v9 + int32(16)
		return int32(0)
	}
}
func F__Z25pars_info_add_ull_literalP11pars_info_tPKcy(m *base.Module, l0 int32, l1 int32, l2 int64) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v36 int64
	_ = v36
	var v38 int64
	_ = v38
	var v41 int64
	_ = v41
	var v43 int64
	_ = v43
	var v45 int64
	_ = v45
	var v47 int64
	_ = v47
	var v74 int32
	_ = v74
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(24))), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(36))), 0, 4)))
	v17 = v15 + int32(8)
	if base.Ui32(v12) < base.Ui32(v17) {
		v20 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v8, int32(8))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(36))), 0, 4)))
			v27 = v20
			v28 = v24 + int32(8)
			v29 = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(36))), 0, 4))) = v28
			v33 = v27 + v29
			v34 = int64(56)
			v36 = int64(65280)
			v38 = int64(40)
			v41 = int64(16711680)
			v43 = int64(24)
			v45 = int64(4278190080)
			v47 = int64(8)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 8))) = l2<<(uint(v34)%64) | l2&v36<<(uint(v38)%64) | (l2&v41<<(uint(v43)%64) | l2&v45<<(uint(v47)%64)) | (int64(base.Ui64(l2)>>(uint(v47)%64))&v45 | int64(base.Ui64(l2)>>(uint(v43)%64))&v41 | (int64(base.Ui64(l2)>>(uint(v38)%64))&v36 | int64(base.Ui64(l2)>>(uint(v34)%64))))
			F__Z21pars_info_add_literalP11pars_info_tPKcPKvmmm(m, l0, l1, v33, int32(8), int32(3), int32(0))
			mBase = m.M
			v74 = m.ExcPending
			if v74 != 0 {
				return
			} else {
				return
			}
		}
	} else {
		v27 = v9
		v28 = v17
		v29 = v15
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(36))), 0, 4))) = v28
		v33 = v27 + v29
		v34 = int64(56)
		v36 = int64(65280)
		v38 = int64(40)
		v41 = int64(16711680)
		v43 = int64(24)
		v45 = int64(4278190080)
		v47 = int64(8)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 8))) = l2<<(uint(v34)%64) | l2&v36<<(uint(v38)%64) | (l2&v41<<(uint(v43)%64) | l2&v45<<(uint(v47)%64)) | (int64(base.Ui64(l2)>>(uint(v47)%64))&v45 | int64(base.Ui64(l2)>>(uint(v43)%64))&v41 | (int64(base.Ui64(l2)>>(uint(v38)%64))&v36 | int64(base.Ui64(l2)>>(uint(v34)%64))))
		F__Z21pars_info_add_literalP11pars_info_tPKcPKvmmm(m, l0, l1, v33, int32(8), int32(3), int32(0))
		mBase = m.M
		v74 = m.ExcPending
		if v74 != 0 {
			return
		} else {
			return
		}
	}
}
func F__Z25read_keys_and_merge_scansP3THDP5TABLE4ListI18QUICK_RANGE_SELECTEPS4_P11READ_RECORDbP6BitmapILj64EEPP6Unique(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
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
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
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
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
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
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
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
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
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
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v185 int64
	_ = v185
	var v186 int64
	_ = v186
	var v191 int64
	_ = v191
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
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
	var v237 int32
	_ = v237
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v253 int64
	_ = v253
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v267 int64
	_ = v267
	var v268 int64
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v358 int32
	_ = v358
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	v18 = m.G0
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4)))
	F__ZN5TABLE20prepare_for_positionEv(m, l1)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 392, 4))) = v28
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 344, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32, int32, int32) int32)(m, v25, int32(7), v28)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
	v37 = m.T0[v36].(func(*base.Module, int32) int32)(m, v27)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L1
	} else {
		goto L6
	}
L4:
	;
	v418 = F__ZN6Unique3getEP5TABLE(m, v72, l1)
	mBase = m.M
	v419 = m.ExcPending
	if v419 != 0 {
		goto L1
	} else {
		goto L122
	}
L5:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 392, 4)))
	if base.Ui32(v389) <= base.Ui32(int32(63)) {
		goto L118
	} else {
		goto L119
	}
L6:
	;
	if v37 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4)))
	v41 = m.T0[v40].(func(*base.Module, int32) int32)(m, v27)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	if v41 != 0 {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	if v20 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v74 = v72 + int32(200)
	if l5 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L11:
	;
	if v50 == int32(0) {
		goto L5
	} else {
		goto L22
	}
L12:
	;
	goto L15
L13:
	;
	goto L14
L14:
	;
	F__ZN6Unique5resetEv(m, v20)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L1
	} else {
		goto L21
	}
L15:
	;
	v45 = m.G1
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(372))), 0, 4)))
	goto L18
L17:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L1
	} else {
		goto L20
	}
L18:
	;
	v50 = F_thd_alloc(m, v48, int32(816))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	goto L11
L20:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L21:
	;
	v72 = v20
	goto L10
L22:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 396, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1976, 4)))
	if l5 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v67 = v66
	goto L25
L24:
	;
	v67 = int32(0)
	goto L25
L25:
	;
	v68 = F__ZN6UniqueC2EPFiPvPKvS2_ES0_jmj(m, v50, int32(9633), v19, v64, v65, v67)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L1
	} else {
		goto L26
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v68
	v72 = v68
	goto L10
L27:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 4)))
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 20, 4)))
	m.T0[v368].(func(*base.Module, int32))(m, v358)
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L1
	} else {
		goto L117
	}
L28:
	;
	v85 = v27
	v88 = v26
	goto L31
L29:
	;
	goto L30
L30:
	;
	v168 = v27
	v169 = base.B2i32(l3 != int32(0))
	v171 = v26
	v174 = int32(1)
	goto L62
L31:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 16, 4)))
	v96 = m.T0[v95].(func(*base.Module, int32) int32)(m, v85)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L1
	} else {
		goto L33
	}
L33:
	;
	if v96 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	if v96 != int32(137) {
		v358 = v85
		goto L27
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v132 != 0 {
		goto L5
	} else {
		goto L48
	}
L37:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 4)))
	m.T0[v101].(func(*base.Module, int32))(m, v85)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L1
	} else {
		goto L38
	}
L38:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4)))
	if v105 == int32(0) {
		goto L4
	} else {
		goto L39
	}
L39:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 64, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 404, 4)))
	if v109 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 388, 4))) = int32(64)
	v112 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 404, 4))) = v112
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 352, 4))) = v112
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 332, 4))) = v112
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 636, 4)))
	v120 = m.T0[v119].(func(*base.Module, int32) int32)(m, v108)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L1
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 4)))
	v124 = m.T0[v123].(func(*base.Module, int32) int32)(m, v105)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L1
	} else {
		goto L44
	}
L43:
	;
	goto L42
L44:
	;
	if v124 != 0 {
		goto L5
	} else {
		goto L45
	}
L45:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 12, 4)))
	v128 = m.T0[v127].(func(*base.Module, int32) int32)(m, v105)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L1
	} else {
		goto L46
	}
L46:
	;
	if v128 == int32(0) {
		v85 = v105
		v88 = v104
		goto L31
	} else {
		goto L47
	}
L47:
	;
	goto L5
L48:
	;
	if l3 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v133 = F__ZN18QUICK_RANGE_SELECT13row_in_rangesEv(m, l3)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L1
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 64, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 48, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 316, 4)))
	m.T0[v138].(func(*base.Module, int32, int32))(m, v135, v136)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L1
	} else {
		goto L54
	}
L52:
	;
	if v133 != 0 {
		goto L31
	} else {
		goto L53
	}
L53:
	;
	goto L51
L54:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 64, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 124, 4)))
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 536, 1))))
	if v143&int32(2) != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 484, 4)))
	v153 = F_tree_insert(m, v74, v142, int32(0), v152)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L1
	} else {
		goto L60
	}
L56:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 464, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 28, 4)))
	if base.Ui32(v146) < base.Ui32(v147) {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v149 = F__ZN6Unique5flushEv(m, v72)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L1
	} else {
		goto L58
	}
L58:
	;
	if v149 != 0 {
		goto L5
	} else {
		goto L59
	}
L59:
	;
	goto L55
L60:
	;
	if v153 != 0 {
		goto L31
	} else {
		goto L61
	}
L61:
	;
	goto L5
L62:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 16, 4)))
	v179 = m.T0[v178].(func(*base.Module, int32) int32)(m, v168)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L1
	} else {
		goto L65
	}
L63:
	;
	goto L5
L64:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v321 != 0 {
		goto L5
	} else {
		goto L103
	}
L65:
	;
	if v179 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v306 = v169
	v312 = v168
	v315 = v171
	v318 = v174
	goto L64
L67:
	;
	goto L68
L68:
	;
	if v179 != int32(137) {
		v358 = v168
		goto L27
	} else {
		goto L69
	}
L69:
	;
	v185 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 28, 4))))
	v186 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8)))
	if v174&int32(1) == int32(0) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 20, 4)))
	m.T0[v209].(func(*base.Module, int32))(m, v168)
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L1
	} else {
		goto L76
	}
L71:
	;
	v191 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 40, 8)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 144, 4)))
	if v195 == int32(2) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v198 = int32(40)
	goto L74
L73:
	;
	v198 = int32(16)
	goto L74
L74:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(40)+v198)), 0, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 68, 4)))
	if v191 != int64(0)-base.I64_extend_i32_s(v200-v201) {
		goto L70
	} else {
		goto L75
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 536, 4))) = int32(2)
	goto L70
L76:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4, 4)))
	if v213 == int32(0) {
		goto L4
	} else {
		goto L77
	}
L77:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 64, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 404, 4)))
	if v217 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 388, 4))) = int32(64)
	v220 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 404, 4))) = v220
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 352, 4))) = v220
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 332, 4))) = v220
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 636, 4)))
	v228 = m.T0[v227].(func(*base.Module, int32) int32)(m, v216)
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L1
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 8, 4)))
	v232 = m.T0[v231].(func(*base.Module, int32) int32)(m, v213)
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L1
	} else {
		goto L82
	}
L81:
	;
	goto L80
L82:
	;
	if v232 != 0 {
		goto L5
	} else {
		goto L83
	}
L83:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 12, 4)))
	v236 = m.T0[v235].(func(*base.Module, int32) int32)(m, v213)
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L1
	} else {
		goto L84
	}
L84:
	;
	if v236 != 0 {
		goto L5
	} else {
		goto L85
	}
L85:
	;
	v249 = v213
	v252 = v212
	v253 = int64(1) << (uint(v185) % 64) & v186
	goto L86
L86:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 16, 4)))
	v260 = m.T0[v259].(func(*base.Module, int32) int32)(m, v249)
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L1
	} else {
		goto L88
	}
L87:
	;
	goto L5
L88:
	;
	if v260 != int32(137) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	if v260 != 0 {
		v358 = v249
		goto L27
	} else {
		goto L92
	}
L90:
	;
	goto L91
L91:
	;
	v267 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8)))
	v268 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 28, 4))))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 20, 4)))
	m.T0[v270].(func(*base.Module, int32))(m, v249)
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L1
	} else {
		goto L93
	}
L92:
	;
	v306 = base.B2i32(v253 != int64(0))
	v312 = v249
	v315 = v252
	v318 = int32(0)
	goto L64
L93:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 4, 4)))
	if v274 == int32(0) {
		goto L4
	} else {
		goto L94
	}
L94:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 64, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 404, 4)))
	if v278 != 0 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 388, 4))) = int32(64)
	v281 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 404, 4))) = v281
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 352, 4))) = v281
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 332, 4))) = v281
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 636, 4)))
	v289 = m.T0[v288].(func(*base.Module, int32) int32)(m, v277)
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L1
	} else {
		goto L98
	}
L96:
	;
	goto L97
L97:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 8, 4)))
	v293 = m.T0[v292].(func(*base.Module, int32) int32)(m, v274)
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L1
	} else {
		goto L99
	}
L98:
	;
	goto L97
L99:
	;
	if v293 != 0 {
		goto L5
	} else {
		goto L100
	}
L100:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4)))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 12, 4)))
	v300 = m.T0[v299].(func(*base.Module, int32) int32)(m, v274)
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L1
	} else {
		goto L101
	}
L101:
	;
	if v300 == int32(0) {
		v249 = v274
		v252 = v273
		v253 = int64(1) << (uint(v268) % 64) & v267
		goto L86
	} else {
		goto L102
	}
L102:
	;
	goto L87
L103:
	;
	if v306&int32(1) != 0 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v325 = F__ZN18QUICK_RANGE_SELECT13row_in_rangesEv(m, l3)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L1
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 64, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 48, 4)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 4)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 316, 4)))
	m.T0[v333].(func(*base.Module, int32, int32))(m, v330, v331)
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L1
	} else {
		goto L109
	}
L107:
	;
	if v325 == int32(0) {
		v168 = v312
		v169 = int32(1)
		v171 = v315
		v174 = v318
		goto L62
	} else {
		goto L108
	}
L108:
	;
	goto L106
L109:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 64, 4)))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 124, 4)))
	v338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 536, 1))))
	if v338&int32(2) != 0 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 484, 4)))
	v348 = F_tree_insert(m, v74, v337, int32(0), v347)
	mBase = m.M
	v349 = m.ExcPending
	if v349 != 0 {
		goto L1
	} else {
		goto L115
	}
L111:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 464, 4)))
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 28, 4)))
	if base.Ui32(v341) < base.Ui32(v342) {
		goto L110
	} else {
		goto L112
	}
L112:
	;
	v344 = F__ZN6Unique5flushEv(m, v72)
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		goto L1
	} else {
		goto L113
	}
L113:
	;
	if v344 != 0 {
		goto L5
	} else {
		goto L114
	}
L114:
	;
	goto L110
L115:
	;
	if v348 != 0 {
		v168 = v312
		v169 = v306
		v171 = v315
		v174 = v318
		goto L62
	} else {
		goto L116
	}
L116:
	;
	goto L63
L117:
	;
	goto L5
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 392, 4))) = int32(64)
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4)))
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 340, 4)))
	v397 = m.T0[v396].(func(*base.Module, int32, int32) int32)(m, v388, int32(8))
	mBase = m.M
	v398 = m.ExcPending
	if v398 != 0 {
		goto L1
	} else {
		goto L121
	}
L119:
	;
	goto L120
L120:
	;
	return int32(1)
L121:
	;
	goto L120
L122:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 392, 4)))
	if base.Ui32(v421) <= base.Ui32(int32(63)) {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 392, 4))) = int32(64)
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 0, 4)))
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 340, 4)))
	v429 = m.T0[v428].(func(*base.Module, int32, int32) int32)(m, v420, int32(8))
	mBase = m.M
	v430 = m.ExcPending
	if v430 != 0 {
		goto L1
	} else {
		goto L126
	}
L124:
	;
	goto L125
L125:
	;
	v434 = int32(1)
	v437 = F__Z16init_read_recordP11READ_RECORDP3THDP5TABLEP10SQL_SELECTP9SORT_INFOibb(m, l4, l0, l1, int32(0), v72+int32(568), v434, v434, v434)
	mBase = m.M
	v438 = m.ExcPending
	if v438 != 0 {
		goto L1
	} else {
		goto L127
	}
L126:
	;
	goto L125
L127:
	;
	return v437 | v418
}
func F__Z25rec_copy_prefix_to_dtupleP8dtuple_tPKhPK12dict_index_tmmP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	v15 = m.G0
	v17 = v15 - int32(608)
	m.G0 = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 604, 4))) = l5
	v20 = int32(300)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))) = uint16(v20)
	v27 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, l1, l2, v17, l3, l4, v17+int32(604))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v29 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 2))))
	if int32(0) <= v29 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v32 = int32(-6)
	goto L5
L4:
	;
	v32 = int32(-5)
	goto L5
L5:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v32)), 0, 1))))
	v36 = v34 & int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v36)
	if l4 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	m.G0 = v17 + int32(608)
	return
L7:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 604, 4)))
	v43 = v27 + int32(6)
	v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 2))))
	v46 = v44 & int32(49152)
	if v46 == int32(32768) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = v92
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4))) = v93
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 1))))
	v101 = v99 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 1))) = uint8(v101)
	if l4 == int32(1) {
		goto L6
	} else {
		goto L22
	}
L9:
	;
	v92 = int32(0)
	v93 = int32(-1)
	goto L8
L10:
	;
	goto L11
L11:
	;
	if v46 != int32(49152) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v55 = v44 & int32(16383)
	goto L14
L13:
	;
	v55 = int32(-2)
	goto L14
L14:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(24))), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(36))), 0, 4)))
	v66 = (v55 + int32(7)) & int32(-8)
	v67 = v62 + v66
	if base.Ui32(v59) < base.Ui32(v67) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	if v55 == int32(0) {
		v92 = v88
		v93 = v55
		goto L8
	} else {
		goto L21
	}
L16:
	;
	v70 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v41, v55)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L1
	} else {
		goto L19
	}
L17:
	;
	v78 = v56
	v79 = v62
	v80 = v67
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+int32(36))), 0, 4))) = v80
	v88 = v78 + v79
	goto L15
L19:
	;
	if v70 == int32(0) {
		v88 = int32(0)
		goto L15
	} else {
		goto L20
	}
L20:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+int32(36))), 0, 4)))
	v78 = v70
	v79 = v76
	v80 = v76 + v66
	goto L18
L21:
	;
	base.MemoryCopy(m, v88, l1, v55)
	v92 = v88
	v93 = v55
	goto L8
L22:
	;
	v111 = int32(20)
	v117 = l4 - int32(1)
	v119 = v43
	goto L23
L23:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v123 = v122 + v111
	v124 = int32(0)
	v127 = v119 + int32(2)
	v128 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 2))))
	v130 = v128 & int32(49152)
	if v130 == int32(32768) {
		v181 = v124
		v187 = int32(-1)
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L6
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4))) = v181
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+int32(8))), 0, 4))) = v187
	v193 = v123 + int32(4)
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 1))))
	v196 = v194 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 1))) = uint8(v196)
	v201 = v117 - int32(1)
	if v201 != 0 {
		v111 = v111 + int32(20)
		v117 = v201
		v119 = v127
		goto L23
	} else {
		goto L40
	}
L26:
	;
	v133 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 2))))
	v135 = v133 & int32(16383)
	if v130 != int32(49152) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v139 = int32(-1)
	v142 = v128&int32(16383) - v135
	if v142 == v139 {
		v181 = v124
		v187 = v139
		goto L25
	} else {
		goto L30
	}
L28:
	;
	v145 = int32(-2)
	goto L29
L29:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+int32(24))), 0, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+int32(36))), 0, 4)))
	v156 = (v145 + int32(7)) & int32(-8)
	v157 = v152 + v156
	if base.Ui32(v149) < base.Ui32(v157) {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	v145 = v142
	goto L29
L31:
	;
	if v145 != 0 {
		goto L37
	} else {
		goto L38
	}
L32:
	;
	v160 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v41, v145)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L1
	} else {
		goto L35
	}
L33:
	;
	v168 = v146
	v169 = v152
	v170 = v157
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(36))), 0, 4))) = v170
	v178 = v168 + v169
	goto L31
L35:
	;
	if v160 == int32(0) {
		v178 = int32(0)
		goto L31
	} else {
		goto L36
	}
L36:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(36))), 0, 4)))
	v168 = v160
	v169 = v166
	v170 = v166 + v156
	goto L34
L37:
	;
	base.MemoryCopy(m, v178, l1+v135, v145)
	goto L39
L38:
	;
	goto L39
L39:
	;
	v181 = v178
	v187 = v145
	goto L25
L40:
	;
	goto L24
}
func F__Z25row_merge_is_index_usablePK5trx_tPK12dict_index_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int64
	_ = v35
	var v39 int32
	_ = v39
	var v44 int64
	_ = v44
	var v49 int64
	_ = v49
	var v51 int64
	_ = v51
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int64
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v85 int64
	_ = v85
	var v89 int32
	_ = v89
	v3 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(36))), 0, 2))))
	if v13&int32(3072) != 0 {
		v16 = v7 & int32(64)
	} else {
		v16 = int32(1)
	}
	if v16 == int32(0) {
		v89 = v3
		return v89
	} else {
		if v7&int32(1024) != 0 {
			v89 = v3
			return v89
		} else {
			if v13&int32(2048) != 0 {
				v89 = v3
				return v89
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				if v23 != 0 {
					v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 49, 1))))
					if v24&int32(8) != 0 {
						v89 = v3
						return v89
					} else {
						v27 = int32(1)
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 36, 4)))
						if v28&int32(16384) != 0 {
							v89 = v27
							return v89
						} else {
							v31 = int32(12288)
							if v28&v31 == v31 {
								v89 = v27
								return v89
							} else {
								v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 8)))
								if v35 == int64(0) {
									v89 = v27
									return v89
								} else {
									v39 = base.AtomicLoad32_8u(m, l0, int32(1384))
									if v39 != int32(1) {
										return int32(1)
									} else {
										v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 8)))
										if v44 == v35 {
											return int32(1)
										} else {
											v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1344, 8)))
											if base.Ui64(v49) <= base.Ui64(v35) {
												v89 = int32(0)
												return v89
											} else {
												v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1352, 8)))
												if base.Ui64(v35) < base.Ui64(v51) {
													return int32(1)
												} else {
													v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1360, 4)))
													v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1364, 4)))
													if v56 == v57 {
														v89 = int32(1)
														return v89
													} else {
														v63 = v56
														v64 = (v57 - v56) >> (uint(int32(3)) % 32)
														for {
															v69 = int32(base.Ui32(v64) >> (uint(int32(1)) % 32))
															v72 = v63 + v69<<(uint(int32(3))%32)
															v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
															v76 = base.B2i32(base.Ui64(v75) < base.Ui64(v35))
															if base.Ui64(v75) < base.Ui64(v35) {
																v77 = v72 + int32(8)
															} else {
																v77 = v63
															}
															if base.Ui64(v75) < base.Ui64(v35) {
																v81 = v64 + (v69 ^ int32(-1))
															} else {
																v81 = v69
															}
															if v81 != 0 {
																v63 = v77
																v64 = v81
																continue
															} else {
																break
															}
															break
														}
														if v57 == v77 {
															return int32(1)
														} else {
															v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 8)))
															v89 = base.B2i32(base.Ui64(v35) < base.Ui64(v85))
															return v89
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
					v27 = int32(1)
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 36, 4)))
					if v28&int32(16384) != 0 {
						v89 = v27
						return v89
					} else {
						v31 = int32(12288)
						if v28&v31 == v31 {
							v89 = v27
							return v89
						} else {
							v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 8)))
							if v35 == int64(0) {
								v89 = v27
								return v89
							} else {
								v39 = base.AtomicLoad32_8u(m, l0, int32(1384))
								if v39 != int32(1) {
									return int32(1)
								} else {
									v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 8)))
									if v44 == v35 {
										return int32(1)
									} else {
										v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1344, 8)))
										if base.Ui64(v49) <= base.Ui64(v35) {
											v89 = int32(0)
											return v89
										} else {
											v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1352, 8)))
											if base.Ui64(v35) < base.Ui64(v51) {
												return int32(1)
											} else {
												v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1360, 4)))
												v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1364, 4)))
												if v56 == v57 {
													v89 = int32(1)
													return v89
												} else {
													v63 = v56
													v64 = (v57 - v56) >> (uint(int32(3)) % 32)
													for {
														v69 = int32(base.Ui32(v64) >> (uint(int32(1)) % 32))
														v72 = v63 + v69<<(uint(int32(3))%32)
														v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
														v76 = base.B2i32(base.Ui64(v75) < base.Ui64(v35))
														if base.Ui64(v75) < base.Ui64(v35) {
															v77 = v72 + int32(8)
														} else {
															v77 = v63
														}
														if base.Ui64(v75) < base.Ui64(v35) {
															v81 = v64 + (v69 ^ int32(-1))
														} else {
															v81 = v69
														}
														if v81 != 0 {
															v63 = v77
															v64 = v81
															continue
														} else {
															break
														}
														break
													}
													if v57 == v77 {
														return int32(1)
													} else {
														v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 8)))
														v89 = base.B2i32(base.Ui64(v35) < base.Ui64(v85))
														return v89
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
func F__Z25trx_i_s_cache_get_nth_row9i_s_tablem(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v267 int32
	_ = v267
	var v274 int32
	_ = v274
	if base.Ui32(l0) < base.Ui32(int32(3)) {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0<<(uint(int32(2))%32))), 16877188, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		if base.Ui32(l1) < base.Ui32(v10) {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
			if base.Ui32(v12+v13) <= base.Ui32(l1) {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
				if base.Ui32(l1) < base.Ui32(v27+v28) {
					v253 = v27
					v254 = v9 + int32(24)
					v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
					if v255 == int32(0) {
						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
						mBase = m.M
						v274 = m.ExcPending
						if v274 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
						return v255 + v258*(l1-v253)
					}
				} else {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4)))
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
					if base.Ui32(l1) < base.Ui32(v33+v34) {
						v253 = v33
						v254 = v9 + int32(36)
						v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
						if v255 == int32(0) {
							F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
							mBase = m.M
							v274 = m.ExcPending
							if v274 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
							return v255 + v258*(l1-v253)
						}
					} else {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4)))
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 4)))
						if base.Ui32(l1) < base.Ui32(v39+v40) {
							v253 = v39
							v254 = v9 + int32(48)
							v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
							if v255 == int32(0) {
								F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
								mBase = m.M
								v274 = m.ExcPending
								if v274 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
								return v255 + v258*(l1-v253)
							}
						} else {
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4)))
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 64, 4)))
							if base.Ui32(l1) < base.Ui32(v45+v46) {
								v253 = v45
								v254 = v9 + int32(60)
								v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
								if v255 == int32(0) {
									F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
									mBase = m.M
									v274 = m.ExcPending
									if v274 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
									return v255 + v258*(l1-v253)
								}
							} else {
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4)))
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4)))
								if base.Ui32(l1) < base.Ui32(v51+v52) {
									v253 = v51
									v254 = v9 + int32(72)
									v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
									if v255 == int32(0) {
										F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
										mBase = m.M
										v274 = m.ExcPending
										if v274 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
										return v255 + v258*(l1-v253)
									}
								} else {
									v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4)))
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 4)))
									if base.Ui32(l1) < base.Ui32(v57+v58) {
										v253 = v57
										v254 = v9 + int32(84)
										v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
										if v255 == int32(0) {
											F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
											mBase = m.M
											v274 = m.ExcPending
											if v274 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
											return v255 + v258*(l1-v253)
										}
									} else {
										v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 4)))
										v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 100, 4)))
										if base.Ui32(l1) < base.Ui32(v63+v64) {
											v253 = v63
											v254 = v9 + int32(96)
											v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
											if v255 == int32(0) {
												F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
												mBase = m.M
												v274 = m.ExcPending
												if v274 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
												return v255 + v258*(l1-v253)
											}
										} else {
											v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 108, 4)))
											v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 4)))
											if base.Ui32(l1) < base.Ui32(v69+v70) {
												v253 = v69
												v254 = v9 + int32(108)
												v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
												if v255 == int32(0) {
													F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
													mBase = m.M
													v274 = m.ExcPending
													if v274 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
													return v255 + v258*(l1-v253)
												}
											} else {
												v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 4)))
												v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 124, 4)))
												if base.Ui32(l1) < base.Ui32(v75+v76) {
													v253 = v75
													v254 = v9 + int32(120)
													v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
													if v255 == int32(0) {
														F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
														mBase = m.M
														v274 = m.ExcPending
														if v274 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
														return v255 + v258*(l1-v253)
													}
												} else {
													v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4)))
													v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 4)))
													if base.Ui32(l1) < base.Ui32(v81+v82) {
														v253 = v81
														v254 = v9 + int32(132)
														v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
														if v255 == int32(0) {
															F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
															mBase = m.M
															v274 = m.ExcPending
															if v274 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
															return v255 + v258*(l1-v253)
														}
													} else {
														v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 144, 4)))
														v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 148, 4)))
														if base.Ui32(l1) < base.Ui32(v87+v88) {
															v253 = v87
															v254 = v9 + int32(144)
															v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
															if v255 == int32(0) {
																F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
																mBase = m.M
																v274 = m.ExcPending
																if v274 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
																return v255 + v258*(l1-v253)
															}
														} else {
															v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4)))
															v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 160, 4)))
															if base.Ui32(l1) < base.Ui32(v93+v94) {
																v253 = v93
																v254 = v9 + int32(156)
																v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
																if v255 == int32(0) {
																	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
																	mBase = m.M
																	v274 = m.ExcPending
																	if v274 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
																	return v255 + v258*(l1-v253)
																}
															} else {
																v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 168, 4)))
																v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 172, 4)))
																if base.Ui32(l1) < base.Ui32(v99+v100) {
																	v253 = v99
																	v254 = v9 + int32(168)
																	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
																	if v255 == int32(0) {
																		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
																		mBase = m.M
																		v274 = m.ExcPending
																		if v274 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
																		return v255 + v258*(l1-v253)
																	}
																} else {
																	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 180, 4)))
																	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 184, 4)))
																	if base.Ui32(l1) < base.Ui32(v105+v106) {
																		v253 = v105
																		v254 = v9 + int32(180)
																		v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
																		if v255 == int32(0) {
																			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
																			mBase = m.M
																			v274 = m.ExcPending
																			if v274 != 0 {
																				return int32(0)
																			} else {
																				base.Wasm_trap_unreachable()
																				for {
																				}
																			}
																		} else {
																			v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
																			return v255 + v258*(l1-v253)
																		}
																	} else {
																		v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 192, 4)))
																		v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 196, 4)))
																		if base.Ui32(l1) < base.Ui32(v111+v112) {
																			v253 = v111
																			v254 = v9 + int32(192)
																			v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
																			if v255 == int32(0) {
																				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
																				mBase = m.M
																				v274 = m.ExcPending
																				if v274 != 0 {
																					return int32(0)
																				} else {
																					base.Wasm_trap_unreachable()
																					for {
																					}
																				}
																			} else {
																				v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
																				return v255 + v258*(l1-v253)
																			}
																		} else {
																			v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 204, 4)))
																			v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 208, 4)))
																			if base.Ui32(l1) < base.Ui32(v117+v118) {
																				v253 = v117
																				v254 = v9 + int32(204)
																				v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
																				if v255 == int32(0) {
																					F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
																					mBase = m.M
																					v274 = m.ExcPending
																					if v274 != 0 {
																						return int32(0)
																					} else {
																						base.Wasm_trap_unreachable()
																						for {
																						}
																					}
																				} else {
																					v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
																					return v255 + v258*(l1-v253)
																				}
																			} else {
																				v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 216, 4)))
																				v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 220, 4)))
																				if base.Ui32(l1) < base.Ui32(v123+v124) {
																					v253 = v123
																					v254 = v9 + int32(216)
																					v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
																					if v255 == int32(0) {
																						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
																						mBase = m.M
																						v274 = m.ExcPending
																						if v274 != 0 {
																							return int32(0)
																						} else {
																							base.Wasm_trap_unreachable()
																							for {
																							}
																						}
																					} else {
																						v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
																						return v255 + v258*(l1-v253)
																					}
																				} else {
																					v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 228, 4)))
																					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 232, 4)))
																					if base.Ui32(l1) < base.Ui32(v129+v130) {
																						v253 = v129
																						v254 = v9 + int32(228)
																						v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
																						if v255 == int32(0) {
																							F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
																							mBase = m.M
																							v274 = m.ExcPending
																							if v274 != 0 {
																								return int32(0)
																							} else {
																								base.Wasm_trap_unreachable()
																								for {
																								}
																							}
																						} else {
																							v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
																							return v255 + v258*(l1-v253)
																						}
																					} else {
																						v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 240, 4)))
																						v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 244, 4)))
																						if base.Ui32(l1) < base.Ui32(v135+v136) {
																							v253 = v135
																							v254 = v9 + int32(240)
																							v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
																							if v255 == int32(0) {
																								F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
																								mBase = m.M
																								v274 = m.ExcPending
																								if v274 != 0 {
																									return int32(0)
																								} else {
																									base.Wasm_trap_unreachable()
																									for {
																									}
																								}
																							} else {
																								v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
																								return v255 + v258*(l1-v253)
																							}
																						} else {
																							v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 252, 4)))
																							v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 256, 4)))
																							if base.Ui32(l1) < base.Ui32(v141+v142) {
																								v253 = v141
																								v254 = v9 + int32(252)
																								v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
																								if v255 == int32(0) {
																									F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
																									mBase = m.M
																									v274 = m.ExcPending
																									if v274 != 0 {
																										return int32(0)
																									} else {
																										base.Wasm_trap_unreachable()
																										for {
																										}
																									}
																								} else {
																									v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
																									return v255 + v258*(l1-v253)
																								}
																							} else {
																								v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 264, 4)))
																								v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 268, 4)))
																								if base.Ui32(l1) < base.Ui32(v147+v148) {
																									v253 = v147
																									v254 = v9 + int32(264)
																									v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
																									if v255 == int32(0) {
																										F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
																										mBase = m.M
																										v274 = m.ExcPending
																										if v274 != 0 {
																											return int32(0)
																										} else {
																											base.Wasm_trap_unreachable()
																											for {
																											}
																										}
																									} else {
																										v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
																										return v255 + v258*(l1-v253)
																									}
																								} else {
																									v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 276, 4)))
																									v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 280, 4)))
																									if base.Ui32(l1) < base.Ui32(v153+v154) {
																										v253 = v153
																										v254 = v9 + int32(276)
																										v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
																										if v255 == int32(0) {
																											F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
																											mBase = m.M
																											v274 = m.ExcPending
																											if v274 != 0 {
																												return int32(0)
																											} else {
																												base.Wasm_trap_unreachable()
																												for {
																												}
																											}
																										} else {
																											v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
																											return v255 + v258*(l1-v253)
																										}
																									} else {
																										v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 288, 4)))
																										v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 292, 4)))
																										if base.Ui32(l1) < base.Ui32(v159+v160) {
																											v253 = v159
																											v254 = v9 + int32(288)
																											v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
																											if v255 == int32(0) {
																												F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
																												mBase = m.M
																												v274 = m.ExcPending
																												if v274 != 0 {
																													return int32(0)
																												} else {
																													base.Wasm_trap_unreachable()
																													for {
																													}
																												}
																											} else {
																												v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
																												return v255 + v258*(l1-v253)
																											}
																										} else {
																											v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 300, 4)))
																											v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 304, 4)))
																											if base.Ui32(l1) < base.Ui32(v165+v166) {
																												v253 = v165
																												v254 = v9 + int32(300)
																												v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
																												if v255 == int32(0) {
																													F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
																													mBase = m.M
																													v274 = m.ExcPending
																													if v274 != 0 {
																														return int32(0)
																													} else {
																														base.Wasm_trap_unreachable()
																														for {
																														}
																													}
																												} else {
																													v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
																													return v255 + v258*(l1-v253)
																												}
																											} else {
																												v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 312, 4)))
																												v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 316, 4)))
																												if base.Ui32(l1) < base.Ui32(v171+v172) {
																													v253 = v171
																													v254 = v9 + int32(312)
																													v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
																													if v255 == int32(0) {
																														F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
																														mBase = m.M
																														v274 = m.ExcPending
																														if v274 != 0 {
																															return int32(0)
																														} else {
																															base.Wasm_trap_unreachable()
																															for {
																															}
																														}
																													} else {
																														v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
																														return v255 + v258*(l1-v253)
																													}
																												} else {
																													v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 324, 4)))
																													v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 328, 4)))
																													if base.Ui32(l1) < base.Ui32(v177+v178) {
																														v253 = v177
																														v254 = v9 + int32(324)
																														v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
																														if v255 == int32(0) {
																															F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
																															mBase = m.M
																															v274 = m.ExcPending
																															if v274 != 0 {
																																return int32(0)
																															} else {
																																base.Wasm_trap_unreachable()
																																for {
																																}
																															}
																														} else {
																															v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
																															return v255 + v258*(l1-v253)
																														}
																													} else {
																														v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 336, 4)))
																														v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 340, 4)))
																														if base.Ui32(l1) < base.Ui32(v183+v184) {
																															v253 = v183
																															v254 = v9 + int32(336)
																															v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
																															if v255 == int32(0) {
																																F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
																																mBase = m.M
																																v274 = m.ExcPending
																																if v274 != 0 {
																																	return int32(0)
																																} else {
																																	base.Wasm_trap_unreachable()
																																	for {
																																	}
																																}
																															} else {
																																v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
																																return v255 + v258*(l1-v253)
																															}
																														} else {
																															v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 348, 4)))
																															v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 352, 4)))
																															if base.Ui32(l1) < base.Ui32(v189+v190) {
																																v253 = v189
																																v254 = v9 + int32(348)
																																v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
																																if v255 == int32(0) {
																																	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
																																	mBase = m.M
																																	v274 = m.ExcPending
																																	if v274 != 0 {
																																		return int32(0)
																																	} else {
																																		base.Wasm_trap_unreachable()
																																		for {
																																		}
																																	}
																																} else {
																																	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
																																	return v255 + v258*(l1-v253)
																																}
																															} else {
																																v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 360, 4)))
																																v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 364, 4)))
																																if base.Ui32(l1) < base.Ui32(v195+v196) {
																																	v253 = v195
																																	v254 = v9 + int32(360)
																																	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
																																	if v255 == int32(0) {
																																		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
																																		mBase = m.M
																																		v274 = m.ExcPending
																																		if v274 != 0 {
																																			return int32(0)
																																		} else {
																																			base.Wasm_trap_unreachable()
																																			for {
																																			}
																																		}
																																	} else {
																																		v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
																																		return v255 + v258*(l1-v253)
																																	}
																																} else {
																																	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 372, 4)))
																																	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 376, 4)))
																																	if base.Ui32(l1) < base.Ui32(v201+v202) {
																																		v253 = v201
																																		v254 = v9 + int32(372)
																																		v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
																																		if v255 == int32(0) {
																																			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
																																			mBase = m.M
																																			v274 = m.ExcPending
																																			if v274 != 0 {
																																				return int32(0)
																																			} else {
																																				base.Wasm_trap_unreachable()
																																				for {
																																				}
																																			}
																																		} else {
																																			v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
																																			return v255 + v258*(l1-v253)
																																		}
																																	} else {
																																		v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 384, 4)))
																																		v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 388, 4)))
																																		if base.Ui32(l1) < base.Ui32(v207+v208) {
																																			v253 = v207
																																			v254 = v9 + int32(384)
																																			v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
																																			if v255 == int32(0) {
																																				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
																																				mBase = m.M
																																				v274 = m.ExcPending
																																				if v274 != 0 {
																																					return int32(0)
																																				} else {
																																					base.Wasm_trap_unreachable()
																																					for {
																																					}
																																				}
																																			} else {
																																				v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
																																				return v255 + v258*(l1-v253)
																																			}
																																		} else {
																																			v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 396, 4)))
																																			v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 400, 4)))
																																			if base.Ui32(l1) < base.Ui32(v213+v214) {
																																				v253 = v213
																																				v254 = v9 + int32(396)
																																				v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
																																				if v255 == int32(0) {
																																					F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
																																					mBase = m.M
																																					v274 = m.ExcPending
																																					if v274 != 0 {
																																						return int32(0)
																																					} else {
																																						base.Wasm_trap_unreachable()
																																						for {
																																						}
																																					}
																																				} else {
																																					v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
																																					return v255 + v258*(l1-v253)
																																				}
																																			} else {
																																				v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 408, 4)))
																																				v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 412, 4)))
																																				if base.Ui32(l1) < base.Ui32(v219+v220) {
																																					v253 = v219
																																					v254 = v9 + int32(408)
																																					v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
																																					if v255 == int32(0) {
																																						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
																																						mBase = m.M
																																						v274 = m.ExcPending
																																						if v274 != 0 {
																																							return int32(0)
																																						} else {
																																							base.Wasm_trap_unreachable()
																																							for {
																																							}
																																						}
																																					} else {
																																						v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
																																						return v255 + v258*(l1-v253)
																																					}
																																				} else {
																																					v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 420, 4)))
																																					v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 424, 4)))
																																					if base.Ui32(l1) < base.Ui32(v225+v226) {
																																						v253 = v225
																																						v254 = v9 + int32(420)
																																						v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
																																						if v255 == int32(0) {
																																							F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
																																							mBase = m.M
																																							v274 = m.ExcPending
																																							if v274 != 0 {
																																								return int32(0)
																																							} else {
																																								base.Wasm_trap_unreachable()
																																								for {
																																								}
																																							}
																																						} else {
																																							v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
																																							return v255 + v258*(l1-v253)
																																						}
																																					} else {
																																						v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 432, 4)))
																																						v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 436, 4)))
																																						if base.Ui32(l1) < base.Ui32(v231+v232) {
																																							v253 = v231
																																							v254 = v9 + int32(432)
																																							v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
																																							if v255 == int32(0) {
																																								F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
																																								mBase = m.M
																																								v274 = m.ExcPending
																																								if v274 != 0 {
																																									return int32(0)
																																								} else {
																																									base.Wasm_trap_unreachable()
																																									for {
																																									}
																																								}
																																							} else {
																																								v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
																																								return v255 + v258*(l1-v253)
																																							}
																																						} else {
																																							v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 444, 4)))
																																							v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 448, 4)))
																																							if base.Ui32(l1) < base.Ui32(v237+v238) {
																																								v253 = v237
																																								v254 = v9 + int32(444)
																																								v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
																																								if v255 == int32(0) {
																																									F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
																																									mBase = m.M
																																									v274 = m.ExcPending
																																									if v274 != 0 {
																																										return int32(0)
																																									} else {
																																										base.Wasm_trap_unreachable()
																																										for {
																																										}
																																									}
																																								} else {
																																									v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
																																									return v255 + v258*(l1-v253)
																																								}
																																							} else {
																																								v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 456, 4)))
																																								v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 460, 4)))
																																								if base.Ui32(l1) < base.Ui32(v243+v244) {
																																									v253 = v243
																																									v254 = v9 + int32(456)
																																									v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
																																									if v255 == int32(0) {
																																										F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
																																										mBase = m.M
																																										v274 = m.ExcPending
																																										if v274 != 0 {
																																											return int32(0)
																																										} else {
																																											base.Wasm_trap_unreachable()
																																											for {
																																											}
																																										}
																																									} else {
																																										v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
																																										return v255 + v258*(l1-v253)
																																									}
																																								} else {
																																									v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 468, 4)))
																																									v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 472, 4)))
																																									if base.Ui32(v247+v248) <= base.Ui32(l1) {
																																										F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
																																										mBase = m.M
																																										v274 = m.ExcPending
																																										if v274 != 0 {
																																											return int32(0)
																																										} else {
																																											base.Wasm_trap_unreachable()
																																											for {
																																											}
																																										}
																																									} else {
																																										v253 = v247
																																										v254 = v9 + int32(468)
																																										v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
																																										if v255 == int32(0) {
																																											F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
																																											mBase = m.M
																																											v274 = m.ExcPending
																																											if v274 != 0 {
																																												return int32(0)
																																											} else {
																																												base.Wasm_trap_unreachable()
																																												for {
																																												}
																																											}
																																										} else {
																																											v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
																																											return v255 + v258*(l1-v253)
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
				v253 = v12
				v254 = v9 + int32(12)
				v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
				if v255 == int32(0) {
					F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760466), int32(8702975), int32(1186))
					mBase = m.M
					v274 = m.ExcPending
					if v274 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
					return v255 + v258*(l1-v253)
				}
			}
		} else {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8675861), int32(8702975), int32(1170))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8702975), int32(1153))
		mBase = m.M
		v267 = m.ExcPending
		if v267 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}

package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z24btr_cur_upd_rec_in_placePhPK12dict_index_tPKtPK5upd_tP11buf_block_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v67 int64
	_ = v67
	var v70 int64
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v109 int32
	_ = v109
	var v113 int64
	_ = v113
	var v114 int32
	_ = v114
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v141 int32
	_ = v141
	var v144 int64
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v187 int32
	_ = v187
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v232 int32
	_ = v232
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v249 int32
	_ = v249
	var v255 int32
	_ = v255
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v274 int32
	_ = v274
	var v280 int32
	_ = v280
	var v286 int32
	_ = v286
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v313 int32
	_ = v313
	var v319 int32
	_ = v319
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v428 int32
	_ = v428
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v458 int32
	_ = v458
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v471 int32
	_ = v471
	var v477 int32
	_ = v477
	var v481 int32
	_ = v481
	var v485 int32
	_ = v485
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v498 int64
	_ = v498
	var v500 int64
	_ = v500
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v517 int32
	_ = v517
	var v530 int64
	_ = v530
	var v534 int32
	_ = v534
	var v548 int32
	_ = v548
	var v557 int32
	_ = v557
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 172, 4)))
	if v19 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	if v166 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L2:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
	v22 = l0 - int32(5)
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	v25 = v23 & int32(15)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v25)
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
	v28 = v27 | v25
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v28)
	if (v23^v20)&int32(32) == int32(0) {
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	v45 = int32(0)
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
	v50 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))))
	if v45 <= v50 {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
	F__Z24page_zip_rec_set_deletedP11buf_block_tPhbP5mtr_t(m, l4, l0, int32(base.Ui32(v35&int32(32))>>(uint(int32(5))%32)), l5)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return
L7:
	;
	goto L1
L8:
	;
	v53 = int32(-6)
	goto L10
L9:
	;
	v53 = int32(-5)
	goto L10
L10:
	;
	v54 = l0 + v53
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	v58 = v47 | v55&int32(15)
	if base.B2i32(v42&int32(1) == v45)&base.B2i32(v58 == v55) != 0 {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))) = uint8(v58)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 168, 4)))
	v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v67) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if v141&int32(1) != 0 {
		goto L1
	} else {
		goto L30
	}
L13:
	;
	v70 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l4, int32(16), 8))), uint64(v70))
	goto L12
L14:
	;
	goto L15
L15:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	v75 = v73 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))) = uint8(v75)
	if v73&int32(3) == int32(1) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	goto L12
L17:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4)))
	if v81 == int32(0) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4)))
	v89 = v86
	v90 = v81 << (uint(int32(3)) % 32)
	goto L19
L19:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	if v93 != l4 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L16
L21:
	;
	v125 = int32(8)
	v128 = v90 - v125
	if v128 != 0 {
		v89 = v89 + v125
		v90 = v128
		goto L19
	} else {
		goto L29
	}
L22:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(4))), 0, 4)))
	if v97&int32(6) == int32(0) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	if v97&int32(16) != 0 {
		goto L16
	} else {
		goto L24
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(4))), 0, 4))) = v97 | int32(16)
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if v109&int32(8) != 0 {
		goto L16
	} else {
		goto L25
	}
L25:
	;
	v113 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l4, int32(16), 8)))))
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if base.Ui64(v113) < base.Ui64(int64(2)) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v121 = int32(8)
	goto L28
L27:
	;
	v121 = int32(0)
	goto L28
L28:
	;
	v122 = v114&int32(247) | v121
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))) = uint8(v122)
	goto L12
L29:
	;
	goto L20
L30:
	;
	v144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	v145 = int32(1)
	v147 = v54 - v62
	v150 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l5, v144, l4, v145, v145, v147&int32(65535))
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L6
	} else {
		goto L31
	}
L31:
	;
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))) = uint8(v152)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 516, 4))) = v150 - v154 - int32(7)
	v160 = v147 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 2))) = uint16(v160)
	goto L1
L32:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 172, 4)))
	if v440 == int32(0) {
		goto L100
	} else {
		goto L101
	}
L33:
	;
	v428 = int32(0)
	goto L32
L34:
	;
	goto L35
L35:
	;
	v170 = int32(6)
	v171 = l0 - v170
	v173 = l0 - int32(3)
	v175 = l2 + v170
	v187 = int32(16)
	v196 = int32(0)
	goto L36
L36:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v198 = v197 + v187
	v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+int32(5))), 0, 1))))
	if v201&int32(32) != 0 {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	v428 = v420
	goto L32
L38:
	;
	v419 = v196 + int32(1)
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	if base.Ui32(v419) < base.Ui32(v420) {
		v187 = v187 + int32(32)
		v196 = v419
		goto L36
	} else {
		goto L98
	}
L39:
	;
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
	if v204&int32(32) == int32(0) {
		goto L38
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v211 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198-int32(16))), 0, 2))))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
	if v212 == int32(-1) {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L41
L43:
	;
	v218 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+v211<<(uint(int32(1))%32))), 0, 2))))
	if v218 < int32(-16384) {
		goto L38
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	if v211 != 0 {
		goto L79
	} else {
		goto L80
	}
L46:
	;
	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(3))), 0, 1))))
	v224 = int32(0)
	if v211 == v224 {
		v249 = v224
		goto L51
	} else {
		goto L52
	}
L47:
	;
	v344 = v211 ^ int32(-1)
	v345 = int32(1)
	v347 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 1))))
	if v347&v345 != 0 {
		goto L75
	} else {
		goto L76
	}
L48:
	;
	if v211 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L49:
	;
	if v211 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L50:
	;
	switch v274 {
	case 0:
		goto L47
	case 1:
		goto L49
	default:
		goto L48
	}
L51:
	;
	if v223&int32(1) != 0 {
		goto L56
	} else {
		goto L57
	}
L52:
	;
	if v223&int32(1) != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-v211-int32(6))), 0, 1))))
	v249 = v232 & int32(127)
	goto L51
L54:
	;
	goto L55
L55:
	;
	v240 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-v211<<(uint(int32(1))%32)-int32(6))), 0, 2))))
	v241 = int32(8)
	v249 = (v240<<(uint(v241)%32) | int32(base.Ui32(v240)>>(uint(v241)%32))) & int32(16383)
	goto L51
L56:
	;
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-v211-int32(7))), 0, 1))))
	v274 = v255&int32(127) - v249
	goto L50
L57:
	;
	goto L58
L58:
	;
	v262 = int32(8)
	v264 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-v211<<(uint(int32(1))%32)-v262)), 0, 2))))
	v274 = (v264<<(uint(v262)%32)|int32(base.Ui32(v264)>>(uint(v262)%32)))&int32(16383) - v249
	goto L50
L59:
	;
	F__ZN5mtr_t5writeILj1ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l5, l4, v303+l0, int32(0))
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L6
	} else {
		goto L66
	}
L60:
	;
	v303 = int32(0)
	goto L59
L61:
	;
	goto L62
L62:
	;
	v280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(3))), 0, 1))))
	if v280&int32(1) != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-v211-int32(6))), 0, 1))))
	v303 = v286 & int32(127)
	goto L59
L64:
	;
	goto L65
L65:
	;
	v294 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-v211<<(uint(int32(1))%32)-int32(6))), 0, 2))))
	v295 = int32(8)
	v303 = (v294<<(uint(v295)%32) | int32(base.Ui32(v294)>>(uint(v295)%32))) & int32(16383)
	goto L59
L66:
	;
	goto L47
L67:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 168, 4)))
	F__ZN5mtr_t6memsetEPK11buf_block_tmmh(m, l5, l4, v336+l0-v338, v274, int32(0))
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L6
	} else {
		goto L74
	}
L68:
	;
	v336 = int32(0)
	goto L67
L69:
	;
	goto L70
L70:
	;
	v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(3))), 0, 1))))
	if v313&int32(1) != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-v211-int32(6))), 0, 1))))
	v336 = v319 & int32(127)
	goto L67
L72:
	;
	goto L73
L73:
	;
	v327 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-v211<<(uint(int32(1))%32)-int32(6))), 0, 2))))
	v328 = int32(8)
	v336 = (v327<<(uint(v328)%32) | int32(base.Ui32(v327)>>(uint(v328)%32))) & int32(16383)
	goto L67
L74:
	;
	goto L47
L75:
	;
	v350 = v344
	goto L77
L76:
	;
	v350 = v344 << (uint(v345) % 32)
	goto L77
L77:
	;
	v351 = v171 + v350
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))))
	F__ZN5mtr_t5writeILj1ELNS_10write_typeE0EhEEbRK11buf_block_tPvT1_(m, l5, l4, v351, v352|int32(128))
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L6
	} else {
		goto L78
	}
L78:
	;
	goto L38
L79:
	;
	v360 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(4)+v211<<(uint(int32(1))%32))), 0, 2))))
	v364 = v360 & int32(16383)
	goto L81
L80:
	;
	v364 = int32(0)
	goto L81
L81:
	;
	v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+v211<<(uint(int32(1))%32))), 0, 2))))
	v371 = v369 & int32(49152)
	if v371 == int32(32768) {
		v380 = int32(-1)
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v382 = v198 - int32(8)
	v383 = l0 + v364
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 172, 4)))
	if v384 != 0 {
		goto L85
	} else {
		goto L86
	}
L83:
	;
	if v371 == int32(49152) {
		v380 = int32(-2)
		goto L82
	} else {
		goto L84
	}
L84:
	;
	v380 = v369&int32(16383) - v364
	goto L82
L85:
	;
	if v380 == int32(0) {
		goto L38
	} else {
		goto L88
	}
L86:
	;
	goto L87
L87:
	;
	if v212 != v380 {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 4)))
	base.MemoryCopy(m, v383, v387, v380)
	goto L38
L89:
	;
	v391 = v211 ^ int32(-1)
	v392 = int32(1)
	v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 1))))
	if v394&v392 != 0 {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	goto L91
L91:
	;
	if v212 == int32(0) {
		goto L38
	} else {
		goto L96
	}
L92:
	;
	v397 = v391
	goto L94
L93:
	;
	v397 = v391 << (uint(v392) % 32)
	goto L94
L94:
	;
	v398 = v171 + v397
	v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 1))))
	F__ZN5mtr_t5writeILj1ELNS_10write_typeE0EhEEbRK11buf_block_tPvT1_(m, l5, l4, v398, v399&int32(127))
	mBase = m.M
	v403 = m.ExcPending
	if v403 != 0 {
		goto L6
	} else {
		goto L95
	}
L95:
	;
	goto L91
L96:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 4)))
	F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm(m, l5, l4, v383, v407, v212)
	mBase = m.M
	v409 = m.ExcPending
	if v409 != 0 {
		goto L6
	} else {
		goto L97
	}
L97:
	;
	goto L38
L98:
	;
	goto L37
L99:
	;
	F__Z18page_zip_write_recP11buf_block_tPKhPK12dict_index_tPKtmP5mtr_t(m, l4, l0, l1, l2, int32(0), l5)
	mBase = m.M
	v557 = m.ExcPending
	if v557 != 0 {
		goto L6
	} else {
		goto L114
	}
L100:
	;
	return
L101:
	;
	switch v428 {
	case 0:
		goto L100
	case 1:
		goto L104
	case 2:
		goto L103
	default:
		goto L99
	}
L102:
	;
	v481 = v477 & int32(1023)
	if v481 != 0 {
		goto L110
	} else {
		goto L111
	}
L103:
	;
	v458 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
	if v458&int32(64) == int32(0) {
		goto L99
	} else {
		goto L107
	}
L104:
	;
	v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
	if v443&int32(64) == int32(0) {
		goto L99
	} else {
		goto L105
	}
L105:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v449 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 2))))
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v452 = int32(base.Ui32(v450) >> (uint(int32(10)) % 32))
	if v449 == v452&int32(1023)+int32(1) {
		v477 = v452
		goto L102
	} else {
		goto L106
	}
L106:
	;
	goto L99
L107:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v464 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 0, 2))))
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v467 = int32(base.Ui32(v465) >> (uint(int32(10)) % 32))
	if v464 != v467&int32(1023) {
		goto L99
	} else {
		goto L108
	}
L108:
	;
	v471 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 32, 2))))
	if v471 != (v464+int32(1))&int32(65535) {
		goto L99
	} else {
		goto L109
	}
L109:
	;
	v477 = v467
	goto L102
L110:
	;
	v485 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v481<<(uint(int32(1))%32))), 4, 2))))
	v489 = v485 & int32(16383)
	goto L112
L111:
	;
	v489 = int32(0)
	goto L112
L112:
	;
	v490 = l0 + v489
	v491 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 0, 2))))
	v492 = int32(8)
	v498 = int64(65535)
	v500 = int64(32)
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490+int32(2))), 0, 4)))
	v505 = int32(16)
	v508 = int32(-16711936)
	v517 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 6, 2))))
	v530 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490+v492)), 0, 1))))
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 9, 4)))
	F__Z34page_zip_write_trx_id_and_roll_ptrP11buf_block_tPhPKtmyyP5mtr_t(m, l4, l0, l2, v481, base.I64_extend_i32_u(v491<<(uint(v492)%32)|int32(base.Ui32(v491)>>(uint(v492)%32)))&v498<<(uint(v500)%64)|base.I64_extend_i32_u(int32(base.Ui32((v504^base.I32_rotr(v504, v505))&v508)>>(uint(v492)%32))^base.I32_rotr(v504, v492)), base.I64_extend_i32_u(v517<<(uint(v492)%32)|int32(base.Ui32(v517)>>(uint(v492)%32)))&v498<<(uint(int64(40))%64)|v530<<(uint(v500)%64)|base.I64_extend_i32_u(int32(base.Ui32((v534^base.I32_rotr(v534, v505))&v508)>>(uint(v492)%32))^base.I32_rotr(v534, v492)), l5)
	mBase = m.M
	v548 = m.ExcPending
	if v548 != 0 {
		goto L6
	} else {
		goto L113
	}
L113:
	;
	goto L100
L114:
	;
	return
}
func F__Z24btr_drop_temporary_tableP5trx_tRK12dict_table_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int64
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v143 int64
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v152 int32
	_ = v152
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v231 int32
	_ = v231
	var v232 int64
	_ = v232
	var v236 int32
	_ = v236
	v11 = m.G0
	v13 = v11 - int32(736)
	m.G0 = v13
	goto L1
L1:
	;
	goto L4
L3:
	;
	v231 = int32(m.ExcTag)
	v232 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	F__ZN5mtr_tD2Ev(m, v16)
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L35
	} else {
		goto L36
	}
L4:
	;
	v16 = v13 + int32(16)
	v17 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 688, 4))) = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 160, 4))) = v17
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = l0
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = v13 + int32(48)
	v31 = v13 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 176, 4))) = v31
	v34 = v13 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 168, 4))) = v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 164, 4))) = v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 172, 4))) = v31
	goto L7
L5:
	;
	v38 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 688, 4))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 160, 4))) = v38
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 2))) = uint16(v38)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v38
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 712, 4))) = v38
	v55 = v13 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 176, 4))) = v55
	v58 = v13 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 168, 4))) = v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 164, 4))) = v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 172, 4))) = v55
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 6, 1))))
	v64 = v62 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 6, 1))) = uint8(v64)
	goto L8
L7:
	;
	goto L5
L8:
	;
	v69 = l1 + int32(92)
	goto L9
L9:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	if v78 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	F__ZN5mtr_t6commitEv(m, v16)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L3
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v88 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 20, 4))))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 64, 4)))
	v95 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v88|int64(-8589934592), int32(2), v91, int32(10), v16, int32(0))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L3
	} else {
		goto L16
	}
L14:
	;
	F__ZN5mtr_tD2Ev(m, v16)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L3
	} else {
		goto L15
	}
L15:
	;
	m.G0 = v13 + int32(736)
	return
L16:
	;
	if v95 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 6, 1))))
	v99 = v97 | int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 6, 1))) = uint8(v99)
	F__ZL21btr_free_but_not_rootP11buf_block_tRK5mtr_tb(m, v95, v16, int32(0))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L3
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v69 = v78 + int32(60)
	goto L9
L20:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741604, 0, 4)))
	F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m, v95, int32(0))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L3
	} else {
		goto L21
	}
L21:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 168, 4)))
	v112 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(92))), 0, 2))))
	v113 = int32(8)
	v119 = (v112<<(uint(v113)%32) | int32(base.Ui32(v112)>>(uint(v113)%32))) & int32(65535)
	if base.Ui32(v119) < base.Ui32(int32(38)) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	F__ZN5mtr_t6commitEv(m, v16)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L3
	} else {
		goto L33
	}
L23:
	;
	goto L29
L24:
	;
	v143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 8)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 52, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = int32(84)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v145
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = uint32(v143)
	F__Z15sql_print_errorPKcz(m, int32(8424189), v13)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L3
	} else {
		goto L28
	}
L25:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if base.Ui32(v123-int32(8)) < base.Ui32(v119) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 32, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(84))), 0, 4)))
	v136 = int32(8)
	if v127 == int32(base.Ui32((v130^base.I32_rotr(v130, int32(16)))&int32(-16711936))>>(uint(v136)%32))^base.I32_rotr(v130, v136) {
		goto L23
	} else {
		goto L27
	}
L27:
	;
	goto L24
L28:
	;
	goto L22
L29:
	;
	v165 = F__Z14fseg_free_stepP11buf_block_tmP5mtr_tb(m, v95, int32(84), v16, int32(0))
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L3
	} else {
		goto L31
	}
L30:
	;
	goto L22
L31:
	;
	if v165 == int32(0) {
		goto L29
	} else {
		goto L32
	}
L32:
	;
	goto L30
L33:
	;
	v181 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 688, 4))) = v181
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 160, 4))) = v181
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 2))) = uint16(v181)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v181
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v181
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 712, 4))) = v181
	v198 = v13 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 176, 4))) = v198
	v201 = v13 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 168, 4))) = v201
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 164, 4))) = v201
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 172, 4))) = v198
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 6, 1))))
	v207 = v205 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 6, 1))) = uint8(v207)
	goto L34
L34:
	;
	goto L19
L35:
	;
	return
L36:
	;
	{
		m.ExcTag = uint32(v231)
		m.ExcVals[0] = uint64(v232)
		m.ExcPending = 1
	}
	goto L35
}
func F__Z24buf_read_page_background9page_id_tP11fil_space_tP5trx_t(m *base.Module, l0 int64, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v73 int64
	_ = v73
	var v75 int32
	_ = v75
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v155 int64
	_ = v155
	var v170 int32
	_ = v170
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742312, 0, 4)))
	v25 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18742308), int32(0), 4)))))
	v26 = base.I32_rem_u_s(base.I32_wrap_i64(l0)+base.I32_wrap_i64(int64(base.Ui64(l0)>>(uint(int64(32))%64)))*int32(1048577), v25)
	v27 = int32(2)
	v31 = base.I32_div_u_s(v26, int32(15))
	v36 = v15 + v26<<(uint(v27)%32) + v31<<(uint(v27)%32) + int32(4)
	v38 = v36 & int32(-64)
	v43 = v4
	goto L1
L1:
	;
	v51 = int32(0)
	v52 = base.AtomicRmwCmpxchg32(m, v38, v51, v43, v43+int32(1))
	v53 = base.B2i32(v52 == v43)
	if v53 == v51 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	if v53 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	if base.Ui32(v52) < base.Ui32(int32(1073741824)) {
		v43 = v52
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	goto L2
L6:
	;
	goto L5
L7:
	;
	F__ZN15page_hash_latch14read_lock_waitEv(m, v38)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	goto L14
L10:
	;
	return
L11:
	;
	goto L9
L12:
	;
	m.G0 = v12 + int32(16)
	return
L13:
	;
	v170 = base.AtomicRmwSub32(m, l1, int32(92), int32(1))
	goto L12
L14:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if v63 != 0 {
		goto L20
	} else {
		goto L21
	}
L15:
	;
	if l2 == int32(0) {
		goto L12
	} else {
		goto L41
	}
L16:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L10
	} else {
		goto L40
	}
L17:
	;
	v114 = int32(0)
	v118 = F__ZL17buf_read_page_low9page_id_tmP7dberr_tRN10buf_pool_t10hash_chainEP11fil_space_tRP11buf_block_tP3THD(m, l0, v113, v114, v36, l1, v12+int32(12), v114)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L16
	} else {
		goto L31
	}
L18:
	;
	v106 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(2))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L16
	} else {
		goto L29
	}
L19:
	;
	v103 = base.AtomicRmwSub32(m, v38, int32(0), int32(1))
	goto L13
L20:
	;
	v67 = v63
	goto L23
L21:
	;
	goto L22
L22:
	;
	v86 = int32(0)
	v87 = base.AtomicRmwSub32(m, v38, v86, int32(1))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v86
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 4)))
	if v90&int32(16) != 0 {
		goto L18
	} else {
		goto L27
	}
L23:
	;
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 8)))
	if v73 == l0 {
		goto L19
	} else {
		goto L25
	}
L24:
	;
	goto L22
L25:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4)))
	if v75 != 0 {
		v67 = v75
		goto L23
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	v96 = int32(base.Ui32(v90)>>(uint(int32(1))%32)) & int32(7)
	if v96 == int32(0) {
		goto L18
	} else {
		goto L28
	}
L28:
	;
	v113 = int32(512) << (uint(v96) % 32)
	goto L17
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v106
	v109 = int32(0)
	if v106 == v109 {
		goto L13
	} else {
		goto L30
	}
L30:
	;
	v113 = v109
	goto L17
L31:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	if l2|v120 == int32(0) {
		goto L12
	} else {
		goto L32
	}
L32:
	;
	v125 = F___pthread_mutex_lock(m, int32(18742272))
	mBase = m.M
	if v120 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t(m, v120)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L16
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	if l2 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	goto L35
L37:
	;
	v128 = int32(27619576)
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619576, 0, 4)))
	v131 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619576, 0, 4))) = v130 + v131
	v134 = int32(18742072)
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742072, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742072, 0, 4))) = v136 + v131
	goto L39
L38:
	;
	goto L39
L39:
	;
	v141 = F___pthread_mutex_unlock(m, int32(18742272))
	mBase = m.M
	goto L15
L40:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L41:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1468, 4)))
	if v152 == int32(0) {
		goto L12
	} else {
		goto L42
	}
L42:
	;
	v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 32, 8))) = v155 + int64(1)
	goto L12
}
func F__Z24fts_ast_create_node_listPvP14fts_ast_node_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v28 int32
	_ = v28
	v6 = F___wrap_calloc(m, int32(1), int32(56))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(5)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4))) = l1
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v15 == int32(0) {
			if v14 != 0 {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8576593), int32(8702075), int32(67))
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v6
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v6
				return v6
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4))) = v6
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v6
			return v6
		}
	}
}
func F__Z24get_default_db_collationP3THDPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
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
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	v5 = m.G0
	v7 = v5 - int32(544)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v9 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	m.G0 = v7 + int32(544)
	return v65
L2:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v43 != 0 {
		goto L14
	} else {
		goto L15
	}
L3:
	;
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))))
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v15 == int32(0) {
		v38 = v14
		v39 = v15
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v39-v38 != 0 {
		goto L2
	} else {
		goto L12
	}
L5:
	;
	goto L4
L6:
	;
	if v14 != v15 {
		v38 = v14
		v39 = v15
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v19 = int32(1)
	v23 = l1 + v19
	v24 = v9 + v19
	goto L8
L8:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	if v28 == int32(0) {
		v38 = v27
		v39 = v28
		goto L5
	} else {
		goto L10
	}
L9:
	;
	v38 = v27
	v39 = v28
	goto L5
L10:
	;
	v31 = int32(1)
	if v27 == v28 {
		v23 = v23 + v31
		v24 = v24 + v31
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	v64 = l0 + int32(10124)
	goto L1
L13:
	;
	v60 = F__Z11load_db_optP3THDPKcP23Schema_specification_st(m, l0, v7+int32(16), v7+int32(8))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L17
	} else {
		goto L19
	}
L14:
	;
	v50 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v7+int32(16), int32(512), l1, int32(8953159), int32(8443746), int32(0))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v54 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 1))) = uint8(v54)
	goto L13
L17:
	;
	return int32(0)
L18:
	;
	goto L13
L19:
	;
	v64 = v7 + int32(8)
	goto L1
}
func F__Z24get_file_options_ulllistRPKcS0_S0_PhP11File_optionP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v196 int32
	_ = v196
	var v204 int32
	_ = v204
	var v211 int32
	_ = v211
	var v218 int32
	_ = v218
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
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
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v261 int32
	_ = v261
	var v272 int32
	_ = v272
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v394 int64
	_ = v394
	var v397 int64
	_ = v397
	var v403 int64
	_ = v403
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v437 int32
	_ = v437
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v479 int64
	_ = v479
	var v487 int64
	_ = v487
	var v493 int64
	_ = v493
	var v506 int64
	_ = v506
	var v515 int64
	_ = v515
	var v527 int64
	_ = v527
	var v529 int32
	_ = v529
	var v562 int64
	_ = v562
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v571 int32
	_ = v571
	var v577 int32
	_ = v577
	var v579 int32
	_ = v579
	var v588 int32
	_ = v588
	var v595 int32
	_ = v595
	var v618 int32
	_ = v618
	v7 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v16 = l3 + v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v16
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if base.Ui32(l1) <= base.Ui32(v22) {
		v588 = v22
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v618
L2:
	;
	v618 = int32(1)
	goto L1
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v588 + int32(1)
	v595 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 0, 1))))
	if v595 == int32(10) {
		v618 = v7
		goto L1
	} else {
		goto L122
	}
L4:
	;
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = l1
	v36 = F_alloc_root(m, l5, int32(8))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v588 = v579
	goto L3
L7:
	;
	return int32(0)
L8:
	;
	if v36 == int32(0) {
		goto L2
	} else {
		goto L9
	}
L9:
	;
	goto L10
L10:
	;
	v43 = F_alloc_root(m, l5, int32(8))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	if v43 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L7
	} else {
		goto L14
	}
L13:
	;
	goto L11
L14:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L15:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = int32(0)
	goto L2
L16:
	;
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = int32(18586424)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v43
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v62
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v64 + int32(1)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v70 = v13 + int32(8)
	v72 = v13 + int32(12)
	v85 = m.G0
	v87 = v85 - int32(16)
	if v70 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L18:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 8))) = v562
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v564
	v566 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 0, 1))))
	if v566 != int32(32) {
		goto L116
	} else {
		goto L117
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = int32(33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 0, 4))) = v68
	v562 = int64(0)
	goto L18
L20:
	;
	if v189&int32(255) == int32(45) {
		goto L39
	} else {
		goto L40
	}
L21:
	;
	v182 = v87 + int32(12)
	v184 = v104
	v186 = v106
	v189 = v109
	v196 = v104 + int32(65535)
	goto L20
L22:
	;
	v91 = v87 + int32(12)
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
	if v92 == int32(0) {
		v529 = v91
		goto L19
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	if base.Ui32(v129) <= base.Ui32(v68) {
		v163 = v68
		goto L30
	} else {
		goto L31
	}
L25:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v104 = v68
	v106 = v68 + int32(65535)
	v109 = v92
	goto L26
L26:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+int32(1)+v109&int32(255))), 0, 1))))
	if v119&int32(8) == int32(0) {
		goto L21
	} else {
		goto L28
	}
L27:
	;
	v529 = v91
	goto L19
L28:
	;
	v124 = int32(1)
	v127 = v104 + v124
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
	if v128 != 0 {
		v104 = v127
		v106 = v106 + v124
		v109 = v128
		goto L26
	} else {
		goto L29
	}
L29:
	;
	goto L27
L30:
	;
	if v163 == v129 {
		v529 = v70
		goto L19
	} else {
		goto L36
	}
L31:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v138 = v68
	goto L32
L32:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 1))))
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+int32(1)+v150)), 0, 1))))
	if v152&int32(8) == int32(0) {
		v163 = v138
		goto L30
	} else {
		goto L34
	}
L33:
	;
	v163 = v129
	goto L30
L34:
	;
	v158 = v138 + int32(1)
	if v158 != v129 {
		v138 = v158
		goto L32
	} else {
		goto L35
	}
L35:
	;
	goto L33
L36:
	;
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 1))))
	v182 = v70
	v184 = v163
	v186 = v129
	v189 = v176
	v196 = v129
	goto L20
L37:
	;
	if v230&int32(255) == int32(48) {
		goto L52
	} else {
		goto L53
	}
L38:
	;
	v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 1))))
	v229 = v223
	v230 = v228
	v231 = v225
	v232 = v227
	v233 = v226
	goto L37
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = int32(-1)
	v204 = v184 + int32(1)
	if v204 == v196 {
		v529 = v182
		goto L19
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = int32(0)
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 1))))
	if v211 != int32(43) {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v223 = v204
	v225 = int32(368547758)
	v226 = int32(8)
	v227 = int32(92233720)
	goto L38
L43:
	;
	v229 = v184
	v230 = v211
	v231 = int32(737095516)
	v232 = int32(184467440)
	v233 = int32(15)
	goto L37
L44:
	;
	goto L45
L45:
	;
	v218 = v184 + int32(1)
	if v218 == v196 {
		v529 = v182
		goto L19
	} else {
		goto L46
	}
L46:
	;
	v223 = v218
	v225 = int32(737095516)
	v226 = int32(15)
	v227 = int32(184467440)
	goto L38
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = int32(34)
	if v189&int32(255) == int32(45) {
		goto L113
	} else {
		goto L114
	}
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4))) = v413
	v506 = base.I64_extend_i32_u(v377)*int64(10) + base.I64_extend_i32_u(v334)*int64(10000000000) + base.I64_extend_i32_u(v406)&int64(255)
	if v189&int32(255) == int32(45) {
		goto L109
	} else {
		goto L110
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4))) = v380
	v487 = base.I64_extend_i32_u(v377) + base.I64_extend_i32_u(v334)*int64(1000000000)
	if v189&int32(255) == int32(45) {
		goto L106
	} else {
		goto L107
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4))) = v460
	if v189&int32(255) == int32(45) {
		goto L103
	} else {
		goto L104
	}
L51:
	;
	if base.Ui32(v196) < base.Ui32(v283) {
		goto L63
	} else {
		goto L64
	}
L52:
	;
	v238 = int32(0)
	if v229+int32(1) == v196 {
		v459 = v238
		v460 = v186
		goto L50
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v272 = v230 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v272&int32(255)) {
		v529 = v182
		goto L19
	} else {
		goto L62
	}
L55:
	;
	v244 = v229 + int32(10)
	goto L56
L56:
	;
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244-int32(9))), 0, 1))))
	if v261 == int32(48) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v283 = v244
	v287 = v238
	v298 = v244 - int32(9)
	goto L51
L58:
	;
	if v244-int32(8) != v196 {
		v244 = v244 + int32(1)
		goto L56
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	goto L57
L61:
	;
	v459 = v238
	v460 = v186
	goto L50
L62:
	;
	v283 = v229 + int32(9)
	v287 = v272 & int32(255)
	v298 = v229 + int32(1)
	goto L51
L63:
	;
	v300 = v196
	goto L65
L64:
	;
	v300 = v283
	goto L65
L65:
	;
	if v298 != v300 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v306 = v287
	v307 = v298
	goto L69
L67:
	;
	v334 = v287
	v335 = v298
	goto L68
L68:
	;
	if v335 == v196 {
		v459 = v334
		v460 = v335
		goto L50
	} else {
		goto L73
	}
L69:
	;
	v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 1))))
	v321 = (v317 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v321) {
		v459 = v306
		v460 = v307
		goto L50
	} else {
		goto L71
	}
L70:
	;
	v334 = v326
	v335 = v328
	goto L68
L71:
	;
	v326 = v306*int32(10) + v321
	v328 = v307 + int32(1)
	if v328 != v300 {
		v306 = v326
		v307 = v328
		goto L69
	} else {
		goto L72
	}
L72:
	;
	goto L70
L73:
	;
	v347 = v335 + int32(9)
	if base.Ui32(v196) < base.Ui32(v347) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v349 = v196
	goto L76
L75:
	;
	v349 = v347
	goto L76
L76:
	;
	v350 = int32(0)
	v355 = v350
	v359 = v350
	goto L79
L77:
	;
	v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))))
	v406 = v404 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v406&int32(255)) {
		goto L49
	} else {
		goto L88
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4))) = v385
	v394 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v385-v335)<<(uint(int32(2))%32))), 8966064, 4))))
	v397 = base.I64_extend_i32_u(v387) + v394*base.I64_extend_i32_u(v334)
	if v189&int32(255) == int32(45) {
		goto L85
	} else {
		goto L86
	}
L79:
	;
	v367 = v355 + v335
	v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 1))))
	v372 = (v368 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v372) {
		v385 = v367
		v387 = v359
		goto L78
	} else {
		goto L81
	}
L80:
	;
	if v196 != v349 {
		goto L77
	} else {
		goto L83
	}
L81:
	;
	v377 = v359*int32(10) + v372
	v379 = v355 + int32(1)
	v380 = v335 + v379
	if v380 != v349 {
		v355 = v379
		v359 = v377
		goto L79
	} else {
		goto L82
	}
L82:
	;
	goto L80
L83:
	;
	if v379 == int32(9) {
		goto L49
	} else {
		goto L84
	}
L84:
	;
	v385 = v380
	v387 = v377
	goto L78
L85:
	;
	v403 = int64(0) - v397
	goto L87
L86:
	;
	v403 = v397
	goto L87
L87:
	;
	v562 = v403
	goto L18
L88:
	;
	v411 = v379 + v335
	v413 = v411 + int32(1)
	if v413 == v196 {
		goto L48
	} else {
		goto L89
	}
L89:
	;
	v415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 1))))
	v417 = v415 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v417&int32(255)) {
		goto L48
	} else {
		goto L90
	}
L90:
	;
	v423 = v411 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4))) = v423
	if v423 != v196 {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	v437 = v417 + v406*int32(10)
	if v334 != v232 {
		goto L98
	} else {
		goto L99
	}
L92:
	;
	v426 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 0, 1))))
	if base.Ui32((v426-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		goto L47
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	if base.Ui32(v232) < base.Ui32(v334) {
		goto L47
	} else {
		goto L97
	}
L95:
	;
	if base.Ui32(v334) <= base.Ui32(v232) {
		goto L91
	} else {
		goto L96
	}
L96:
	;
	goto L47
L97:
	;
	goto L91
L98:
	;
	v562 = base.I64_extend_i32_u(v377)*int64(100) + base.I64_extend_i32_u(v334)*int64(100000000000) + base.I64_extend_i32_u(v437)&int64(255)
	goto L18
L99:
	;
	if base.Ui32(v231) < base.Ui32(v377) {
		goto L47
	} else {
		goto L100
	}
L100:
	;
	if v377 != v231 {
		goto L98
	} else {
		goto L101
	}
L101:
	;
	if base.Ui32(v233) < base.Ui32(v437&int32(255)) {
		goto L47
	} else {
		goto L102
	}
L102:
	;
	goto L98
L103:
	;
	v479 = base.I64_extend_i32_s(int32(0) - v459)
	goto L105
L104:
	;
	v479 = base.I64_extend_i32_u(v459)
	goto L105
L105:
	;
	v562 = v479
	goto L18
L106:
	;
	v493 = int64(0) - v487
	goto L108
L107:
	;
	v493 = v487
	goto L108
L108:
	;
	v562 = v493
	goto L18
L109:
	;
	if base.Ui64(int64(-9223372036854775807-1)) < base.Ui64(v506) {
		goto L47
	} else {
		goto L112
	}
L110:
	;
	v515 = v506
	goto L111
L111:
	;
	v562 = v515
	goto L18
L112:
	;
	v515 = int64(0) - v506
	goto L111
L113:
	;
	v527 = int64(-9223372036854775807 - 1)
	goto L115
L114:
	;
	v527 = int64(-1)
	goto L115
L115:
	;
	v562 = v527
	goto L18
L116:
	;
	if v566 == int32(10) {
		v588 = v564
		goto L3
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	v579 = v564 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v579
	if base.Ui32(v579) < base.Ui32(l1) {
		goto L5
	} else {
		goto L121
	}
L119:
	;
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v571
	F_my_error(m, int32(1343), int32(0), v13)
	mBase = m.M
	v577 = m.ExcPending
	if v577 != 0 {
		goto L7
	} else {
		goto L120
	}
L120:
	;
	goto L2
L121:
	;
	goto L6
L122:
	;
	goto L2
}
func F__Z24lock_test_prdt_page_lockPK5trx_t9page_id_t(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v29 int64
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = int32(1)
	v15 = F__ZN9LockGuardC2ERN10lock_sys_t10hash_tableE9page_id_t(m, v9+int32(12), int32(27587704), l1)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	goto L11
L2:
	;
	return int32(0)
L3:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v20 == int32(0) {
		v38 = v11
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v26 = v20
	goto L5
L5:
	;
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 8)))
	if l1 != v29 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v38 = base.B2i32(l0 == v32)
	goto L1
L7:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4)))
	if v31 != 0 {
		v26 = v31
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	goto L6
L10:
	;
	v38 = v11
	goto L1
L11:
	;
	v42 = int32(27587616)
	v43 = F___pthread_mutex_lock(m, v42)
	mBase = m.M
	v46 = base.AtomicRmwSub32(m, v19&int32(-64), int32(0), int32(-2147483648))
	v48 = F_pthread_cond_signal(m, int32(27587640))
	mBase = m.M
	v50 = F___pthread_mutex_unlock(m, v42)
	mBase = m.M
	goto L14
L12:
	;
	goto L15
L14:
	;
	goto L12
L15:
	;
	v54 = int32(27587584)
	goto L19
L16:
	;
	m.G0 = v9 + int32(16)
	return v38
L18:
	;
	goto L16
L19:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 4, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 0, 4)))
	v66 = int32(1)
	v70 = v65 & int32(2147483647)
	if v70 != v66 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v77 != 0 {
		goto L28
	} else {
		goto L29
	}
L21:
	;
	v73 = v65 - v66
	goto L23
L22:
	;
	v73 = int32(0)
	goto L23
L23:
	;
	if v70 != int32(2147483647) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v77 = v73
	goto L26
L25:
	;
	v77 = int32(0)
	goto L26
L26:
	;
	v79 = base.AtomicRmwCmpxchg32(m, v54, int32(0), v65, v77)
	if v79 != v65 {
		goto L19
	} else {
		goto L27
	}
L27:
	;
	goto L20
L28:
	;
	goto L18
L29:
	;
	v81 = int32(0)
	if base.B2i32(v64 == v81)&base.B2i32(v81 <= v65) != 0 {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	F___wasilibc_futex_wake_wasix(m, v54, v70)
	mBase = m.M
	goto L28
}
func F__Z24page_dir_find_owner_slotPKh(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v44 int32
	_ = v44
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v268 int32
	_ = v268
	var v290 int32
	_ = v290
	v2 = int32(0)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v18 = (v2 - v16) & l0
	v19 = v18 + v16
	v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(38))), 0, 2))))
	v24 = int32(8)
	v30 = (v23<<(uint(v24)%32) | int32(base.Ui32(v23)>>(uint(v24)%32))) & int32(65535)
	v32 = v30 << (uint(int32(1)) % 32)
	v33 = int32(-8) - v32
	v34 = v19 + v33
	v35 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 42, 1))))
	if v35 < v2 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v290
L2:
	;
	v155 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))))
	v156 = v142 - v18
	v157 = int32(8)
	v163 = v156<<(uint(v157)%32) | int32(base.Ui32(v156&int32(65280))>>(uint(v157)%32))
	if v155 == v163&int32(65535) {
		v268 = v33
		goto L25
	} else {
		goto L26
	}
L3:
	;
	v44 = l0
	goto L6
L4:
	;
	goto L5
L5:
	;
	v97 = l0
	goto L16
L6:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44-int32(5))), 0, 1))))
	if v59&int32(15) != 0 {
		v142 = v44
		goto L2
	} else {
		goto L8
	}
L7:
	;
	v290 = v62
	goto L1
L8:
	;
	v62 = int32(-1)
	v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44-int32(2))), 0, 2))))
	if v65 == int32(0) {
		v290 = v62
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v68 = int32(8)
	v76 = (v16 - int32(1)) & (v44 + (v65<<(uint(v68)%32)|int32(base.Ui32(v65)>>(uint(v68)%32)))&int32(65535))
	if base.Ui32(v76) < base.Ui32(int32(112)) {
		v290 = v62
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(40))), 0, 2))))
	v82 = int32(8)
	if base.Ui32(v76) <= base.Ui32((v81<<(uint(v82)%32)|int32(base.Ui32(v81)>>(uint(v82)%32)))&int32(65535)) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v90 = v76 + v18
	goto L13
L12:
	;
	v90 = int32(0)
	goto L13
L13:
	;
	if base.Ui32(v90) < base.Ui32(v18+int32(112)) {
		v290 = v62
		goto L1
	} else {
		goto L14
	}
L14:
	;
	if base.Ui32(v90) < base.Ui32(v34) {
		v44 = v90
		goto L6
	} else {
		goto L15
	}
L15:
	;
	goto L7
L16:
	;
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97-int32(6))), 0, 1))))
	if v112&int32(15) != 0 {
		v142 = v97
		goto L2
	} else {
		goto L18
	}
L17:
	;
	v290 = v115
	goto L1
L18:
	;
	v115 = int32(-1)
	v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97-int32(2))), 0, 2))))
	v119 = int32(8)
	v125 = (v118<<(uint(v119)%32) | int32(base.Ui32(v118)>>(uint(v119)%32))) & int32(65535)
	if base.Ui32(v125) < base.Ui32(int32(116)) {
		v290 = v115
		goto L1
	} else {
		goto L19
	}
L19:
	;
	v130 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(40))), 0, 2))))
	v131 = int32(8)
	if base.Ui32(v125) <= base.Ui32((v130<<(uint(v131)%32)|int32(base.Ui32(v130)>>(uint(v131)%32)))&int32(65535)) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v139 = v125 + v18
	goto L22
L21:
	;
	v139 = int32(0)
	goto L22
L22:
	;
	if base.Ui32(v139) < base.Ui32(v18+int32(116)) {
		v290 = v115
		goto L1
	} else {
		goto L23
	}
L23:
	;
	if base.Ui32(v139) < base.Ui32(v34) {
		v97 = v139
		goto L16
	} else {
		goto L24
	}
L24:
	;
	goto L17
L25:
	;
	v290 = int32(base.Ui32(int32(-10)-v268) >> (uint(int32(1)) % 32))
	goto L1
L26:
	;
	v167 = int32(-1)
	if v23 == int32(256) {
		v290 = v167
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v171 = v32 - int32(4)
	v172 = int32(1)
	v177 = (int32(base.Ui32(v171)>>(uint(v172)%32)) + v172) & int32(3)
	if v177 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v268 = v187 - int32(6)
	goto L25
L29:
	;
	v187 = int32(0) - v30<<(uint(int32(1))%32)
	v189 = v177
	goto L32
L30:
	;
	v209 = v33
	goto L31
L31:
	;
	if base.Ui32(v171) < base.Ui32(int32(6)) {
		v290 = v167
		goto L1
	} else {
		goto L36
	}
L32:
	;
	v200 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+(v19-int32(6)))), 0, 2))))
	if v200 == v163&int32(65535) {
		goto L28
	} else {
		goto L34
	}
L33:
	;
	v209 = v203 - int32(8)
	goto L31
L34:
	;
	v203 = v187 + int32(2)
	v205 = v189 - int32(1)
	if v205 != 0 {
		v187 = v203
		v189 = v205
		goto L32
	} else {
		goto L35
	}
L35:
	;
	goto L33
L36:
	;
	v226 = v163 & int32(65535)
	v228 = v209 + int32(6)
	goto L39
L37:
	;
	v268 = v228 + int32(2)
	goto L25
L38:
	;
	v268 = v228 - int32(2)
	goto L25
L39:
	;
	v240 = v228 + v19
	v243 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240-int32(4))), 0, 2))))
	if v226 != v243 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v268 = v228 - int32(4)
	goto L25
L41:
	;
	v247 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240-int32(2))), 0, 2))))
	if v247 == v226 {
		goto L38
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	goto L40
L44:
	;
	v249 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 2))))
	if v249 == v226 {
		v268 = v228
		goto L25
	} else {
		goto L45
	}
L45:
	;
	v253 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240+int32(2))), 0, 2))))
	if v253 == v226 {
		goto L37
	} else {
		goto L46
	}
L46:
	;
	v256 = v228 + int32(8)
	if v256 != int32(-4) {
		v228 = v256
		goto L39
	} else {
		goto L47
	}
L47:
	;
	v290 = v167
	goto L1
}
func F__Z24stored_field_cmp_to_itemP3THDP5FieldP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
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
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 236, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 116, 4)))
		v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, v13)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v19
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 92, 4)))
			v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, l2)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 116, 4)))
				v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, v27)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					v33 = F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonEPK12Type_handler(m, v9+int32(12), v31)
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return int32(0)
					} else {
						if v33 == int32(0) {
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 164, 4)))
							v40 = m.T0[v39].(func(*base.Module, int32, int32, int32, int32) int32)(m, v37, l0, l1, l2)
							mBase = m.M
							v41 = m.ExcPending
							if v41 != 0 {
								return int32(0)
							} else {
								v42 = v40
								m.G0 = v9 + int32(16)
								return v42
							}
						} else {
							v42 = int32(0)
							m.G0 = v9 + int32(16)
							return v42
						}
					}
				}
			}
		}
	}
}

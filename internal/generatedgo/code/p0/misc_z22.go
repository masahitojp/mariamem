package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z22btr_index_rec_validateRK10page_cur_tPK12dict_index_tb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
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
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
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
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v178 int64
	_ = v178
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v306 int32
	_ = v306
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v392 int32
	_ = v392
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v412 int32
	_ = v412
	var v419 int32
	_ = v419
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v456 int32
	_ = v456
	var v460 int32
	_ = v460
	var v468 int32
	_ = v468
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v523 int32
	_ = v523
	var v526 int32
	_ = v526
	var v532 int32
	_ = v532
	var v539 int32
	_ = v539
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v559 int32
	_ = v559
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v640 int32
	_ = v640
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v683 int32
	_ = v683
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v696 int32
	_ = v696
	var v699 int32
	_ = v699
	var v719 int32
	_ = v719
	var v721 int32
	_ = v721
	var v743 int32
	_ = v743
	var v770 int32
	_ = v770
	var v813 int32
	_ = v813
	var v841 int32
	_ = v841
	v4 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(784)
	m.G0 = v23
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 772, 4))) = v4
	v30 = int32(300)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 160, 2))) = uint16(v30)
	goto L1
L1:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 36, 4)))
	v34 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 42, 1))))
	v35 = int32(0)
	if (v33^base.B2i32(v35 <= v34))&int32(1) == v35 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v841 = m.ExcPending
	if v841 != 0 {
		goto L167
	} else {
		goto L168
	}
L4:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8574677), int32(222))
	mBase = m.M
	v813 = m.ExcPending
	if v813 != 0 {
		goto L3
	} else {
		goto L166
	}
L5:
	;
	m.G0 = v23 + int32(784)
	return v770
L6:
	;
	v770 = int32(0)
	goto L5
L7:
	;
	F__ZL29btr_index_rec_validate_reportPKhS0_PK12dict_index_t(m, v27, v25, l1)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L3
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 64, 2))))
	if v84 != 0 {
		v168 = v4
		goto L20
	} else {
		goto L21
	}
L10:
	;
	v45 = v23 + int32(20)
	base.MemoryFill(m, v45, int32(0), int32(140))
	v51 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v45)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L3
	} else {
		goto L11
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 780, 4))) = int32(8801565)
	v57 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v51, v23+int32(780))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L3
	} else {
		goto L12
	}
L12:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 42, 1))))
	v61 = int32(base.Ui32(v59) >> (uint(int32(7)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 776, 1))) = uint8(v61)
	v65 = F__ZN2ib6loggerlsIbEERS0_RKT_(m, v57, v23+int32(776))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L3
	} else {
		goto L13
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 780, 4))) = int32(8924365)
	v71 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v65, v23+int32(780))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L3
	} else {
		goto L14
	}
L14:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 36, 1))))
	v76 = v74 & int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 780, 1))) = uint8(v76)
	v80 = F__ZN2ib6loggerlsIbEERS0_RKT_(m, v71, v23+int32(780))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L3
	} else {
		goto L15
	}
L15:
	;
	F__ZN2ib5errorD2Ev(m, v51)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L3
	} else {
		goto L16
	}
L16:
	;
	goto L6
L17:
	;
	if v84 != 0 {
		goto L69
	} else {
		goto L70
	}
L18:
	;
	v200 = int32(8)
	v208 = int32(base.Ui32((v173<<(uint(v200)%32)|int32(base.Ui32(v173)>>(uint(v200)%32)))&int32(2046)) >> (uint(int32(1)) % 32))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v168 != 0 {
		goto L50
	} else {
		goto L51
	}
L19:
	;
	F__ZL29btr_index_rec_validate_reportPKhS0_PK12dict_index_t(m, v27, v25, l1)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L3
	} else {
		goto L45
	}
L20:
	;
	if v34 < int32(0) {
		goto L17
	} else {
		goto L42
	}
L21:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	if v85 != int32(-1) {
		v168 = v4
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
	if v88&int32(64) == int32(0) {
		v168 = v4
		goto L20
	} else {
		goto L23
	}
L23:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 64, 4)))
	if v93 == int32(0) {
		v168 = v4
		goto L20
	} else {
		goto L24
	}
L24:
	;
	if int32(0) <= v34 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v100 = int32(101)
	goto L27
L26:
	;
	v100 = int32(99)
	goto L27
L27:
	;
	v101 = v27 + v100
	v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101-int32(2))), 0, 2))))
	v105 = int32(8)
	v111 = (v104<<(uint(v105)%32) | int32(base.Ui32(v104)>>(uint(v105)%32))) & int32(65535)
	v113 = int32(0)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v117 = (v113 - v115) & v101
	v118 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 42, 1))))
	if v118 < v113 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v146 != v25 {
		v168 = v4
		goto L20
	} else {
		goto L37
	}
L29:
	;
	if v104 == int32(0) {
		v146 = v4
		goto L28
	} else {
		goto L32
	}
L30:
	;
	v128 = v111
	v129 = int32(116)
	goto L31
L31:
	;
	if base.Ui32(v128) < base.Ui32(v129) {
		v146 = v4
		goto L28
	} else {
		goto L33
	}
L32:
	;
	v128 = (v115 - int32(1)) & (v111 + v101)
	v129 = int32(112)
	goto L31
L33:
	;
	v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+int32(40))), 0, 2))))
	v136 = int32(8)
	if base.Ui32(v128) <= base.Ui32((v135<<(uint(v136)%32)|int32(base.Ui32(v135)>>(uint(v136)%32)))&int32(65535)) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v144 = v128 + v117
	goto L36
L35:
	;
	v144 = int32(0)
	goto L36
L36:
	;
	v146 = v144
	goto L28
L37:
	;
	if int32(0) <= v34 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v153 = int32(-6)
	goto L40
L39:
	;
	v153 = int32(-5)
	goto L40
L40:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v153)), 0, 1))))
	v156 = int32(48)
	if v155&v156 != v156 {
		goto L19
	} else {
		goto L41
	}
L41:
	;
	v168 = int32(1)
	goto L20
L42:
	;
	v172 = v25 - int32(4)
	v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 2))))
	if v173&int32(65031) != int32(4608) {
		goto L18
	} else {
		goto L43
	}
L43:
	;
	v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	if v178 != int64(3) {
		goto L18
	} else {
		goto L44
	}
L44:
	;
	goto L17
L45:
	;
	v184 = v23 + int32(20)
	base.MemoryFill(m, v184, int32(0), int32(140))
	v190 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v184)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L3
	} else {
		goto L46
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 780, 4))) = int32(8709368)
	v196 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v190, v23+int32(780))
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L3
	} else {
		goto L47
	}
L47:
	;
	F__ZN2ib5errorD2Ev(m, v190)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L3
	} else {
		goto L48
	}
L48:
	;
	goto L6
L49:
	;
	F__ZL29btr_index_rec_validate_reportPKhS0_PK12dict_index_t(m, v27, v25, l1)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L3
	} else {
		goto L56
	}
L50:
	;
	if v209&int32(1023)+int32(1) == v208 {
		goto L17
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	if base.Ui32(v208) < base.Ui32(int32(base.Ui32(v209)>>(uint(int32(20))%32))&int32(1023)) {
		goto L49
	} else {
		goto L54
	}
L53:
	;
	goto L49
L54:
	;
	if base.Ui32(v208) <= base.Ui32(v209&int32(1023)) {
		goto L17
	} else {
		goto L55
	}
L55:
	;
	goto L49
L56:
	;
	v226 = v23 + int32(20)
	base.MemoryFill(m, v226, int32(0), int32(140))
	v232 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v226)
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L3
	} else {
		goto L57
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 780, 4))) = int32(8917625)
	v238 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v232, v23+int32(780))
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L3
	} else {
		goto L58
	}
L58:
	;
	v240 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 2))))
	v243 = int32(7)
	v247 = int32(base.Ui32(v240)>>(uint(int32(9))%32)) | v240&v243<<(uint(v243)%32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 2))) = uint16(v247)
	v251 = F__ZN2ib6loggerlsItEERS0_RKT_(m, v238, v23+int32(16))
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L3
	} else {
		goto L59
	}
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 780, 4))) = int32(8921360)
	v257 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v251, v23+int32(780))
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L3
	} else {
		goto L60
	}
L60:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 776, 4))) = int32(base.Ui32(v259)>>(uint(int32(20))%32)) & int32(1023)
	v267 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v257, v23+int32(776))
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L3
	} else {
		goto L61
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 780, 4))) = int32(8859819)
	v273 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v267, v23+int32(780))
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L3
	} else {
		goto L62
	}
L62:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 780, 4))) = v275 & int32(1023)
	v281 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v273, v23+int32(780))
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L3
	} else {
		goto L63
	}
L63:
	;
	F__ZN2ib5errorD2Ev(m, v232)
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L3
	} else {
		goto L64
	}
L64:
	;
	v285 = int32(0)
	if l2 == v285 {
		v770 = v285
		goto L5
	} else {
		goto L65
	}
L65:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
	v293 = F_fwrite(m, int32(8924451), int32(23), int32(1), v292)
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L3
	} else {
		goto L66
	}
L66:
	;
	F__Z13rec_print_oldP8_IO_FILEPKh(m, v292, v25)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L3
	} else {
		goto L67
	}
L67:
	;
	F_fputc(m, int32(10), v292)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L3
	} else {
		goto L68
	}
L68:
	;
	v770 = v285
	goto L5
L69:
	;
	v311 = int32(0)
	goto L71
L70:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v311 = int32(base.Ui32(v306)>>(uint(int32(20))%32)) & int32(1023)
	goto L71
L71:
	;
	v315 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v25, l1, v23+int32(160), v311, int32(-1), v23+int32(772))
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L3
	} else {
		goto L72
	}
L72:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v318 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))) = v318
	v320 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 2, 2))))
	if v320 == v318 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	F__ZL29btr_index_rec_validate_reportPKhS0_PK12dict_index_t(m, v27, v25, l1)
	mBase = m.M
	v640 = m.ExcPending
	if v640 != 0 {
		goto L3
	} else {
		goto L142
	}
L74:
	;
	v589 = int32(1)
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 772, 4)))
	if v590 == int32(0) {
		v770 = v589
		goto L5
	} else {
		goto L136
	}
L75:
	;
	v325 = v315 + int32(6)
	v326 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 2))))
	v328 = v326 & int32(49152)
	if v328 == int32(32768) {
		v336 = int32(-1)
		goto L76
	} else {
		goto L77
	}
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 776, 4))) = v336
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 4)))
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+int32(4))), 0, 4)))
	v343 = v341 & int32(255)
	if base.Ui32(int32(14)) < base.Ui32(v343) {
		goto L4
	} else {
		goto L79
	}
L77:
	;
	if v328 == int32(49152) {
		v336 = int32(-2)
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v336 = v326 & int32(16383)
	goto L76
L79:
	;
	v349 = int32(base.Ui32(v341)>>(uint(int32(8))%32)) & int32(65535)
	v351 = int32(1) << (uint(v343) % 32)
	if v351&int32(1868) != 0 {
		v376 = v349
		goto L80
	} else {
		goto L81
	}
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = v376
	if v328 == int32(16384) {
		goto L90
	} else {
		goto L91
	}
L81:
	;
	if v351&int32(22578) == int32(0) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	if v343 != int32(13) {
		goto L4
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v376 = int32(0)
	goto L80
L85:
	;
	if (int32(base.Ui32(v341)>>(uint(int32(24))%32))^int32(base.Ui32(v341)>>(uint(int32(27))%32)))&int32(7) == int32(0) {
		v376 = v349
		goto L80
	} else {
		goto L86
	}
L86:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 4)))
	if v369&int32(1024) != 0 {
		v376 = v349
		goto L80
	} else {
		goto L87
	}
L87:
	;
	v372 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 42, 1))))
	if int32(0) <= v372 {
		v376 = v349
		goto L80
	} else {
		goto L88
	}
L88:
	;
	goto L84
L89:
	;
	v412 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))) = v412
	if v320 == v412 {
		goto L74
	} else {
		goto L101
	}
L90:
	;
	v383 = v326&int32(16383) - int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 776, 4))) = v383
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383+v25)), 16, 4)))
	v392 = int32(8)
	if v376 == int32(base.Ui32((v386^base.I32_rotr(v386, int32(16)))&int32(-16711936))>>(uint(v392)%32))^base.I32_rotr(v386, v392)+v383 {
		goto L89
	} else {
		goto L93
	}
L91:
	;
	v399 = v336
	goto L92
L92:
	;
	if base.Ui32(int32(-3)) < base.Ui32(v399) {
		goto L89
	} else {
		goto L94
	}
L93:
	;
	v399 = v383
	goto L92
L94:
	;
	v403 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 8, 2))))
	v405 = v403 & int32(4095)
	if v405 != 0 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	if base.Ui32(v399) <= base.Ui32(v405) {
		goto L89
	} else {
		goto L98
	}
L96:
	;
	goto L97
L97:
	;
	if v376 == int32(0) {
		goto L89
	} else {
		goto L99
	}
L98:
	;
	goto L73
L99:
	;
	if v399 != v376 {
		goto L73
	} else {
		goto L100
	}
L100:
	;
	goto L89
L101:
	;
	v419 = int32(2)
	v425 = v325
	v426 = v317 + int32(12)
	goto L102
L102:
	;
	v441 = v425 + int32(2)
	v442 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 2))))
	v444 = v442 & int32(49152)
	if v444 == int32(32768) {
		v456 = int32(-1)
		goto L104
	} else {
		goto L105
	}
L103:
	;
	goto L74
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 776, 4))) = v456
	if v168 == int32(0) {
		goto L108
	} else {
		goto L109
	}
L105:
	;
	if v444 == int32(49152) {
		v456 = int32(-2)
		goto L104
	} else {
		goto L106
	}
L106:
	;
	v450 = int32(16383)
	v452 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 2))))
	v456 = v442&v450 - v452&v450
	goto L104
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))) = v419
	if base.Ui32(v419) < base.Ui32(v320) {
		v419 = v419 + int32(1)
		v425 = v441
		v426 = v559
		goto L102
	} else {
		goto L135
	}
L108:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 4)))
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474+int32(4))), 0, 4)))
	v479 = v477 & int32(255)
	if base.Ui32(int32(14)) < base.Ui32(v479) {
		goto L4
	} else {
		goto L113
	}
L109:
	;
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v419 != int32(base.Ui32(v460)>>(uint(int32(10))%32))&int32(1023)+int32(3) {
		goto L108
	} else {
		goto L110
	}
L110:
	;
	v468 = int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = v468
	if v456 != v468 {
		goto L73
	} else {
		goto L111
	}
L111:
	;
	if v444 == int32(16384) {
		v559 = v426
		goto L107
	} else {
		goto L112
	}
L112:
	;
	goto L73
L113:
	;
	v485 = int32(base.Ui32(v477)>>(uint(int32(8))%32)) & int32(65535)
	v487 = int32(1) << (uint(v479) % 32)
	if v487&int32(1868) != 0 {
		v512 = v485
		goto L114
	} else {
		goto L115
	}
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = v512
	if v444 == int32(16384) {
		goto L124
	} else {
		goto L125
	}
L115:
	;
	if v487&int32(22578) == int32(0) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	if v479 != int32(13) {
		goto L4
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	v512 = int32(0)
	goto L114
L119:
	;
	if (int32(base.Ui32(v477)>>(uint(int32(24))%32))^int32(base.Ui32(v477)>>(uint(int32(27))%32)))&int32(7) == int32(0) {
		v512 = v485
		goto L114
	} else {
		goto L120
	}
L120:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 4)))
	if v505&int32(1024) != 0 {
		v512 = v485
		goto L114
	} else {
		goto L121
	}
L121:
	;
	v508 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 42, 1))))
	if int32(0) <= v508 {
		v512 = v485
		goto L114
	} else {
		goto L122
	}
L122:
	;
	goto L118
L123:
	;
	v559 = v426 + int32(12)
	goto L107
L124:
	;
	v516 = int32(16383)
	v519 = v442&v516 - int32(20)
	v520 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 2))))
	v523 = v519 - v520&v516
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 776, 4))) = v523
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519+v25)), 16, 4)))
	v532 = int32(8)
	if v512 == int32(base.Ui32((v526^base.I32_rotr(v526, int32(16)))&int32(-16711936))>>(uint(v532)%32))^base.I32_rotr(v526, v532)+v523 {
		goto L123
	} else {
		goto L127
	}
L125:
	;
	v539 = v456
	goto L126
L126:
	;
	if base.Ui32(int32(-3)) < base.Ui32(v539) {
		goto L123
	} else {
		goto L128
	}
L127:
	;
	v539 = v523
	goto L126
L128:
	;
	v544 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 8, 2))))
	v546 = v544 & int32(4095)
	if v546 != 0 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	if base.Ui32(v539) <= base.Ui32(v546) {
		goto L123
	} else {
		goto L132
	}
L130:
	;
	goto L131
L131:
	;
	if v512 == int32(0) {
		goto L123
	} else {
		goto L133
	}
L132:
	;
	goto L73
L133:
	;
	if v539 != v512 {
		goto L73
	} else {
		goto L134
	}
L134:
	;
	goto L123
L135:
	;
	goto L103
L136:
	;
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 8, 4)))
	if v593 == int32(0) {
		v770 = v589
		goto L5
	} else {
		goto L137
	}
L137:
	;
	v596 = v593
	goto L138
L138:
	;
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v590, v596)
	mBase = m.M
	v618 = m.ExcPending
	if v618 != 0 {
		goto L3
	} else {
		goto L140
	}
L139:
	;
	v770 = v589
	goto L5
L140:
	;
	if v616 != 0 {
		v596 = v616
		goto L138
	} else {
		goto L141
	}
L141:
	;
	goto L139
L142:
	;
	v643 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v23+int32(20))
	mBase = m.M
	v644 = m.ExcPending
	if v644 != 0 {
		goto L3
	} else {
		goto L143
	}
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 780, 4))) = int32(8924670)
	v649 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v643, v23+int32(780))
	mBase = m.M
	v650 = m.ExcPending
	if v650 != 0 {
		goto L3
	} else {
		goto L144
	}
L144:
	;
	v653 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v649, v23+int32(16))
	mBase = m.M
	v654 = m.ExcPending
	if v654 != 0 {
		goto L3
	} else {
		goto L145
	}
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 780, 4))) = int32(8917294)
	v659 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v653, v23+int32(780))
	mBase = m.M
	v660 = m.ExcPending
	if v660 != 0 {
		goto L3
	} else {
		goto L146
	}
L146:
	;
	v663 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v659, v23+int32(776))
	mBase = m.M
	v664 = m.ExcPending
	if v664 != 0 {
		goto L3
	} else {
		goto L147
	}
L147:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 780, 4))) = int32(8924365)
	v669 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v663, v23+int32(780))
	mBase = m.M
	v670 = m.ExcPending
	if v670 != 0 {
		goto L3
	} else {
		goto L148
	}
L148:
	;
	v673 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v669, v23+int32(12))
	mBase = m.M
	v674 = m.ExcPending
	if v674 != 0 {
		goto L3
	} else {
		goto L149
	}
L149:
	;
	if l2 != 0 {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 780, 4))) = int32(8926639)
	v679 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v643, v23+int32(780))
	mBase = m.M
	v680 = m.ExcPending
	if v680 != 0 {
		goto L3
	} else {
		goto L153
	}
L151:
	;
	goto L152
L152:
	;
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 772, 4)))
	if v693 == int32(0) {
		goto L158
	} else {
		goto L159
	}
L153:
	;
	v683 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 4, 2))))
	if int32(0) <= v683 {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	v686 = int32(-6)
	goto L156
L155:
	;
	v686 = int32(-5)
	goto L156
L156:
	;
	v688 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v686)), 0, 1))))
	F__Z9rec_printRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPKhmPKt(m, v643, v25, v688&int32(240), v315)
	mBase = m.M
	v692 = m.ExcPending
	if v692 != 0 {
		goto L3
	} else {
		goto L157
	}
L157:
	;
	goto L152
L158:
	;
	F__ZN2ib5errorD2Ev(m, v643)
	mBase = m.M
	v743 = m.ExcPending
	if v743 != 0 {
		goto L3
	} else {
		goto L165
	}
L159:
	;
	v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 8, 4)))
	if v696 == int32(0) {
		goto L158
	} else {
		goto L160
	}
L160:
	;
	v699 = v696
	goto L161
L161:
	;
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v693, v699)
	mBase = m.M
	v721 = m.ExcPending
	if v721 != 0 {
		goto L3
	} else {
		goto L163
	}
L162:
	;
	goto L158
L163:
	;
	if v719 != 0 {
		v699 = v719
		goto L161
	} else {
		goto L164
	}
L164:
	;
	goto L162
L165:
	;
	goto L6
L166:
	;
	goto L2
L167:
	;
	return int32(0)
L168:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z22check_db_dir_existencePKc(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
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
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v208 int32
	_ = v208
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v266 int32
	_ = v266
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v300 int32
	_ = v300
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v377 int32
	_ = v377
	var v389 int32
	_ = v389
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v423 int32
	_ = v423
	v9 = m.G0
	v11 = v9 - int32(528)
	m.G0 = v11
	v13 = F_strlen(m, l0)
	mBase = m.M
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471744, 0, 4)))
	v17 = v15 - int32(-64)
	v20 = F___pthread_rwlock_tryrdlock(m, v17)
	mBase = m.M
	if v20 != int32(10) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v88 = F_my_hash_search(m, v15, l0, v13)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L26
	} else {
		goto L27
	}
L2:
	;
	goto L1
L3:
	;
	v25 = int32(-100)
	goto L4
L4:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v27 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v40 = F___pthread_rwlock_tryrdlock(m, v17)
	mBase = m.M
	if v40 != int32(10) {
		goto L2
	} else {
		goto L12
	}
L6:
	;
	goto L5
L7:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if v30 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v31 = base.AtomicFence(m)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v32 == int32(0) {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if v35 != 0 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v36 = base.AtomicFence(m)
	v38 = v25 + int32(2)
	if v38 != 0 {
		v25 = v38
		goto L4
	} else {
		goto L11
	}
L11:
	;
	goto L6
L12:
	;
	goto L13
L13:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v47 = int32(2147483647)
	if v46&v47 != v47 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L2
L15:
	;
	v82 = F___pthread_rwlock_tryrdlock(m, v17)
	mBase = m.M
	if v82 == int32(10) {
		goto L13
	} else {
		goto L25
	}
L16:
	;
	goto L17
L17:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v58 = base.AtomicRmwCmpxchg32(m, v17, int32(4), v54, v54+int32(1))
	if v54 != v58 {
		goto L17
	} else {
		goto L19
	}
L18:
	;
	v60 = int32(-1)
	v62 = base.AtomicRmwCmpxchg32(m, v17, int32(0), v46, v60)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v65 = F___timedwait(m, v17, v60)
	mBase = m.M
	goto L20
L19:
	;
	goto L18
L20:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v73 = base.AtomicRmwCmpxchg32(m, v17, int32(4), v69, v69-int32(1))
	if v69 != v73 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	if v65 == int32(0) {
		goto L15
	} else {
		goto L23
	}
L22:
	;
	goto L21
L23:
	;
	if v65 != int32(27) {
		goto L2
	} else {
		goto L24
	}
L24:
	;
	goto L15
L25:
	;
	goto L14
L26:
	;
	return int32(0)
L27:
	;
	goto L29
L28:
	;
	if v88 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L29:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v103 = int32(1)
	v107 = v102 & int32(2147483647)
	if v107 != v103 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	if v114 != 0 {
		goto L38
	} else {
		goto L39
	}
L31:
	;
	v110 = v102 - v103
	goto L33
L32:
	;
	v110 = int32(0)
	goto L33
L33:
	;
	if v107 != int32(2147483647) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v114 = v110
	goto L36
L35:
	;
	v114 = int32(0)
	goto L36
L36:
	;
	v116 = base.AtomicRmwCmpxchg32(m, v17, int32(0), v102, v114)
	if v116 != v102 {
		goto L29
	} else {
		goto L37
	}
L37:
	;
	goto L30
L38:
	;
	goto L28
L39:
	;
	v118 = int32(0)
	if base.B2i32(v101 == v118)&base.B2i32(v118 <= v102) != 0 {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	F___wasilibc_futex_wake_wasix(m, v17, v107)
	mBase = m.M
	goto L38
L41:
	;
	v127 = int32(8951523)
	v130 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v11, int32(512), l0, v127, v127, int32(0))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L26
	} else {
		goto L45
	}
L42:
	;
	v423 = int32(0)
	goto L43
L43:
	;
	m.G0 = v11 + int32(528)
	return v423
L44:
	;
	v143 = int32(27471748)
	v146 = F___pthread_rwlock_tryrdlock(m, v143)
	mBase = m.M
	if v146 != int32(10) {
		goto L49
	} else {
		goto L50
	}
L45:
	;
	if v130 == int32(0) {
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v136 = v130 + v11 - int32(1)
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))))
	if v137 != int32(47) {
		goto L44
	} else {
		goto L47
	}
L47:
	;
	v140 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))) = uint8(v140)
	goto L44
L48:
	;
	v215 = F_access(m, v11, int32(0))
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L26
	} else {
		goto L73
	}
L49:
	;
	goto L48
L50:
	;
	v151 = int32(-100)
	goto L51
L51:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471748, 0, 4)))
	if v153 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v166 = F___pthread_rwlock_tryrdlock(m, v143)
	mBase = m.M
	if v166 != int32(10) {
		goto L49
	} else {
		goto L59
	}
L53:
	;
	goto L52
L54:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471748, 4, 4)))
	if v156 != 0 {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v157 = base.AtomicFence(m)
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471748, 0, 4)))
	if v158 == int32(0) {
		goto L53
	} else {
		goto L56
	}
L56:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471748, 4, 4)))
	if v161 != 0 {
		goto L53
	} else {
		goto L57
	}
L57:
	;
	v162 = base.AtomicFence(m)
	v164 = v151 + int32(2)
	if v164 != 0 {
		v151 = v164
		goto L51
	} else {
		goto L58
	}
L58:
	;
	goto L53
L59:
	;
	goto L60
L60:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471748, 0, 4)))
	v173 = int32(2147483647)
	if v172&v173 != v173 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	goto L49
L62:
	;
	v208 = F___pthread_rwlock_tryrdlock(m, v143)
	mBase = m.M
	if v208 == int32(10) {
		goto L60
	} else {
		goto L72
	}
L63:
	;
	goto L64
L64:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471748, 4, 4)))
	v184 = base.AtomicRmwCmpxchg32(m, v143, int32(4), v180, v180+int32(1))
	if v180 != v184 {
		goto L64
	} else {
		goto L66
	}
L65:
	;
	v186 = int32(-1)
	v188 = base.AtomicRmwCmpxchg32(m, v143, int32(0), v172, v186)
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471748, 8, 4)))
	v191 = F___timedwait(m, v143, v186)
	mBase = m.M
	goto L67
L66:
	;
	goto L65
L67:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471748, 4, 4)))
	v199 = base.AtomicRmwCmpxchg32(m, v143, int32(4), v195, v195-int32(1))
	if v195 != v199 {
		goto L67
	} else {
		goto L69
	}
L68:
	;
	if v191 == int32(0) {
		goto L62
	} else {
		goto L70
	}
L69:
	;
	goto L68
L70:
	;
	if v191 != int32(27) {
		goto L49
	} else {
		goto L71
	}
L71:
	;
	goto L62
L72:
	;
	goto L61
L73:
	;
	if v215 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471744, 0, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412628, 0, 4)))
	v223 = F_strlen(m, l0)
	mBase = m.M
	v227 = F_my_malloc(m, v223+int32(9), int32(0))
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L26
	} else {
		goto L78
	}
L75:
	;
	goto L76
L76:
	;
	v389 = int32(27471748)
	goto L143
L77:
	;
	goto L76
L78:
	;
	if v227 != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 4, 4))) = v223
	v231 = v227 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v231
	v234 = v223 + int32(1)
	if v234 != 0 {
		goto L82
	} else {
		goto L83
	}
L80:
	;
	goto L81
L81:
	;
	goto L77
L82:
	;
	base.MemoryCopy(m, v231, l0, v234)
	goto L84
L83:
	;
	goto L84
L84:
	;
	v237 = v220 - int32(-64)
	v240 = F___pthread_rwlock_trywrlock(m, v237)
	mBase = m.M
	if v240 != int32(10) {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	v306 = F_my_hash_search(m, v220, l0, v223)
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L26
	} else {
		goto L110
	}
L86:
	;
	goto L85
L87:
	;
	v245 = int32(-100)
	goto L88
L88:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4)))
	if v247 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	v260 = F___pthread_rwlock_trywrlock(m, v237)
	mBase = m.M
	if v260 != int32(10) {
		goto L86
	} else {
		goto L96
	}
L90:
	;
	goto L89
L91:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 4, 4)))
	if v250 != 0 {
		goto L90
	} else {
		goto L92
	}
L92:
	;
	v251 = base.AtomicFence(m)
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4)))
	if v252 == int32(0) {
		goto L90
	} else {
		goto L93
	}
L93:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 4, 4)))
	if v255 != 0 {
		goto L90
	} else {
		goto L94
	}
L94:
	;
	v256 = base.AtomicFence(m)
	v258 = v245 + int32(2)
	if v258 != 0 {
		v245 = v258
		goto L88
	} else {
		goto L95
	}
L95:
	;
	goto L90
L96:
	;
	goto L97
L97:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4)))
	if v266 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	goto L86
L99:
	;
	v300 = F___pthread_rwlock_trywrlock(m, v237)
	mBase = m.M
	if v300 == int32(10) {
		goto L97
	} else {
		goto L109
	}
L100:
	;
	goto L101
L101:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 4, 4)))
	v276 = base.AtomicRmwCmpxchg32(m, v237, int32(4), v272, v272+int32(1))
	if v272 != v276 {
		goto L101
	} else {
		goto L103
	}
L102:
	;
	v279 = v266 | int32(-2147483648)
	v281 = base.AtomicRmwCmpxchg32(m, v237, int32(0), v266, v279)
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 8, 4)))
	v283 = F___timedwait(m, v237, v279)
	mBase = m.M
	goto L104
L103:
	;
	goto L102
L104:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 4, 4)))
	v291 = base.AtomicRmwCmpxchg32(m, v237, int32(4), v287, v287-int32(1))
	if v287 != v291 {
		goto L104
	} else {
		goto L106
	}
L105:
	;
	if v283 == int32(0) {
		goto L99
	} else {
		goto L107
	}
L106:
	;
	goto L105
L107:
	;
	if v283 != int32(27) {
		goto L86
	} else {
		goto L108
	}
L108:
	;
	goto L99
L109:
	;
	goto L98
L110:
	;
	if v306 == int32(0) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v310 = F_my_hash_insert(m, v220, v227)
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L26
	} else {
		goto L114
	}
L112:
	;
	goto L113
L113:
	;
	goto L129
L114:
	;
	goto L116
L115:
	;
	goto L77
L116:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 4, 4)))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4)))
	v323 = int32(1)
	v327 = v322 & int32(2147483647)
	if v327 != v323 {
		goto L118
	} else {
		goto L119
	}
L117:
	;
	if v334 != 0 {
		goto L125
	} else {
		goto L126
	}
L118:
	;
	v330 = v322 - v323
	goto L120
L119:
	;
	v330 = int32(0)
	goto L120
L120:
	;
	if v327 != int32(2147483647) {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v334 = v330
	goto L123
L122:
	;
	v334 = int32(0)
	goto L123
L123:
	;
	v336 = base.AtomicRmwCmpxchg32(m, v237, int32(0), v322, v334)
	if v336 != v322 {
		goto L116
	} else {
		goto L124
	}
L124:
	;
	goto L117
L125:
	;
	goto L115
L126:
	;
	v338 = int32(0)
	if base.B2i32(v321 == v338)&base.B2i32(v338 <= v322) != 0 {
		goto L125
	} else {
		goto L127
	}
L127:
	;
	F___wasilibc_futex_wake_wasix(m, v237, v327)
	mBase = m.M
	goto L125
L128:
	;
	F_my_free(m, v227)
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L26
	} else {
		goto L141
	}
L129:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 4, 4)))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4)))
	v355 = int32(1)
	v359 = v354 & int32(2147483647)
	if v359 != v355 {
		goto L131
	} else {
		goto L132
	}
L130:
	;
	if v366 != 0 {
		goto L138
	} else {
		goto L139
	}
L131:
	;
	v362 = v354 - v355
	goto L133
L132:
	;
	v362 = int32(0)
	goto L133
L133:
	;
	if v359 != int32(2147483647) {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v366 = v362
	goto L136
L135:
	;
	v366 = int32(0)
	goto L136
L136:
	;
	v368 = base.AtomicRmwCmpxchg32(m, v237, int32(0), v354, v366)
	if v368 != v354 {
		goto L129
	} else {
		goto L137
	}
L137:
	;
	goto L130
L138:
	;
	goto L128
L139:
	;
	v370 = int32(0)
	if base.B2i32(v353 == v370)&base.B2i32(v370 <= v354) != 0 {
		goto L138
	} else {
		goto L140
	}
L140:
	;
	F___wasilibc_futex_wake_wasix(m, v237, v359)
	mBase = m.M
	goto L138
L141:
	;
	goto L81
L142:
	;
	v423 = base.B2i32(v215 != int32(0))
	goto L43
L143:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471748, 4, 4)))
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471748, 0, 4)))
	v401 = int32(1)
	v405 = v400 & int32(2147483647)
	if v405 != v401 {
		goto L145
	} else {
		goto L146
	}
L144:
	;
	if v412 != 0 {
		goto L152
	} else {
		goto L153
	}
L145:
	;
	v408 = v400 - v401
	goto L147
L146:
	;
	v408 = int32(0)
	goto L147
L147:
	;
	if v405 != int32(2147483647) {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v412 = v408
	goto L150
L149:
	;
	v412 = int32(0)
	goto L150
L150:
	;
	v414 = base.AtomicRmwCmpxchg32(m, v389, int32(0), v400, v412)
	if v414 != v400 {
		goto L143
	} else {
		goto L151
	}
L151:
	;
	goto L144
L152:
	;
	goto L142
L153:
	;
	v416 = int32(0)
	if base.B2i32(v399 == v416)&base.B2i32(v416 <= v400) != 0 {
		goto L152
	} else {
		goto L154
	}
L154:
	;
	F___wasilibc_futex_wake_wasix(m, v389, v405)
	mBase = m.M
	goto L152
}
func F__Z22check_part_func_fieldsPP5Fieldb(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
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
	var v44 int32
	_ = v44
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v4 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v7 = l0 + int32(4)
	v8 = v4
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 240, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, v8)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	if v44 != 0 {
		v7 = v7 + int32(4)
		v8 = v44
		goto L4
	} else {
		goto L21
	}
L7:
	;
	return int32(0)
L8:
	;
	if v12 != int32(254) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 240, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, v8)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L7
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 444, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, v8)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L7
	} else {
		goto L14
	}
L12:
	;
	if v20 != int32(15) {
		goto L6
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 240, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32) int32)(m, v8)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L7
	} else {
		goto L15
	}
L15:
	;
	if v30 == int32(254) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 1))))
	if v34&int32(16) != 0 {
		goto L6
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 444, 4)))
	v39 = m.T0[v38].(func(*base.Module, int32) int32)(m, v8)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L7
	} else {
		goto L20
	}
L19:
	;
	goto L18
L20:
	;
	return int32(1)
L21:
	;
	goto L5
}
func F__Z22dtuple_convert_big_recP12dict_index_tP5upd_tP8dtuple_tPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int64
	_ = v89
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v116 int32
	_ = v116
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int64
	_ = v162
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v268 int32
	_ = v268
	var v275 int32
	_ = v275
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v339 int64
	_ = v339
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v543 int32
	_ = v543
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v552 int32
	_ = v552
	var v564 int32
	_ = v564
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v578 int32
	_ = v578
	var v605 int32
	_ = v605
	var v611 int32
	_ = v611
	var v624 int32
	_ = v624
	var v628 int32
	_ = v628
	var v637 int32
	_ = v637
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v644 int32
	_ = v644
	var v649 int32
	_ = v649
	var v656 int32
	_ = v656
	var v659 int32
	_ = v659
	var v664 int32
	_ = v664
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v676 int32
	_ = v676
	var v679 int32
	_ = v679
	var v685 int32
	_ = v685
	var v691 int32
	_ = v691
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v706 int32
	_ = v706
	var v708 int32
	_ = v708
	var v714 int32
	_ = v714
	var v719 int32
	_ = v719
	var v724 int32
	_ = v724
	var v728 int32
	_ = v728
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v744 int32
	_ = v744
	var v751 int32
	_ = v751
	var v756 int32
	_ = v756
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v786 int32
	_ = v786
	var v803 int32
	_ = v803
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v810 int32
	_ = v810
	var v811 int32
	_ = v811
	var v813 int32
	_ = v813
	var v816 int32
	_ = v816
	var v818 int32
	_ = v818
	var v819 int32
	_ = v819
	var v827 int32
	_ = v827
	var v831 int32
	_ = v831
	var v834 int32
	_ = v834
	var v837 int32
	_ = v837
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v851 int32
	_ = v851
	var v853 int32
	_ = v853
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v861 int32
	_ = v861
	var v863 int32
	_ = v863
	var v865 int32
	_ = v865
	var v866 int32
	_ = v866
	var v868, v868__h uint64
	_, _ = v868, v868__h
	var v873 int32
	_ = v873
	var v874 int32
	_ = v874
	var v875 int32
	_ = v875
	var v877 int32
	_ = v877
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v908 int32
	_ = v908
	var v913 int32
	_ = v913
	var v935 int32
	_ = v935
	var v936 int32
	_ = v936
	var v939 int32
	_ = v939
	var v940 int32
	_ = v940
	var v941 int32
	_ = v941
	var v946 int32
	_ = v946
	var v950 int32
	_ = v950
	var v953 int32
	_ = v953
	var v954 int32
	_ = v954
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v960 int32
	_ = v960
	var v962 int32
	_ = v962
	var v963 int32
	_ = v963
	var v964 int32
	_ = v964
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v972 int32
	_ = v972
	var v975 int32
	_ = v975
	var v977 int32
	_ = v977
	var v979 int64
	_ = v979
	var v981 int32
	_ = v981
	var v986 int32
	_ = v986
	var v988 int32
	_ = v988
	var v992 int32
	_ = v992
	var v994 int32
	_ = v994
	var v997 int32
	_ = v997
	var v1003 int32
	_ = v1003
	var v1004 int32
	_ = v1004
	var v1005, v1005__h uint64
	_, _ = v1005, v1005__h
	var v1006 int32
	_ = v1006
	var v1010 int32
	_ = v1010
	var v1013 int32
	_ = v1013
	var v1029 int32
	_ = v1029
	var v1066 int32
	_ = v1066
	var v1078 int32
	_ = v1078
	var v1080 int32
	_ = v1080
	var v1106 int32
	_ = v1106
	var v1107 int32
	_ = v1107
	var v1108 int32
	_ = v1108
	var v1110 int32
	_ = v1110
	var v1113 int32
	_ = v1113
	var v1118 int32
	_ = v1118
	v5 = int32(0)
	v22 = m.G0
	v24 = v22 - int32(176)
	m.G0 = v24
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
	if v26&int32(64) == v5 {
		v1066 = v5
		goto L4
	} else {
		goto L5
	}
L1:
	;
	v1106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
	v1107 = F_fwrite(m, int32(8926940), int32(24), int32(1), v1106)
	mBase = m.M
	v1108 = m.ExcPending
	if v1108 != 0 {
		goto L22
	} else {
		goto L201
	}
L2:
	;
	F__ZN2ib5errorD2Ev(m, v65)
	mBase = m.M
	v1080 = m.ExcPending
	if v1080 != 0 {
		goto L22
	} else {
		goto L200
	}
L3:
	;
	F__ZN2ib5errorD2Ev(m, v132)
	mBase = m.M
	v1078 = m.ExcPending
	if v1078 != 0 {
		goto L22
	} else {
		goto L199
	}
L4:
	;
	m.G0 = v24 + int32(176)
	return v1066
L5:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 4)))
	if v32 == int32(0) {
		v1066 = v5
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 192, 4)))
	if v35&int32(16) == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v44 = int32(base.Ui32(v35)>>(uint(int32(1))%32)) & int32(7)
	if v44 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v49 = v5
	goto L9
L9:
	;
	v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	if base.Ui32(v50) <= base.Ui32(int32(1023)) {
		goto L18
	} else {
		goto L19
	}
L10:
	;
	v47 = int32(512) << (uint(v44) % 32)
	goto L12
L11:
	;
	v47 = int32(0)
	goto L12
L12:
	;
	v49 = v47
	goto L9
L13:
	;
	if base.Ui32(int32(1000000001)) <= base.Ui32(v313) {
		goto L62
	} else {
		goto L63
	}
L14:
	;
	v313 = v268 + v50<<(uint(base.B2i32(v275 != int32(0))|base.B2i32(base.Ui32(int32(127)) < base.Ui32(v268)))%32) + int32(6)
	goto L13
L15:
	;
	v260 = F__Z27rec_get_converted_size_compPK12dict_index_tPK8dtuple_tPm(m, l0, l2, int32(0))
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L22
	} else {
		goto L61
	}
L16:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 36, 4)))
	if v233&int32(1) != 0 {
		goto L15
	} else {
		goto L60
	}
L17:
	;
	v99 = v55 + int32(16)
	v100 = v50
	goto L32
L18:
	;
	if v50 == int32(0) {
		goto L16
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v59 = v24 + int32(36)
	base.MemoryFill(m, v59, int32(0), int32(140))
	v65 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v59)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	goto L17
L22:
	;
	return int32(0)
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = int32(8917533)
	goto L24
L24:
	;
	v73 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v65, v24+int32(24))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v88 = int32(m.ExcTag)
	v89 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	F__ZN2ib5errorD2Ev(m, v65)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L22
	} else {
		goto L30
	}
L27:
	;
	v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 2))) = uint16(v75)
	v79 = F__ZN2ib6loggerlsItEERS0_RKT_(m, v73, v24+int32(32))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = int32(8500884)
	v85 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v79, v24+int32(24))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L26
	} else {
		goto L29
	}
L29:
	;
	goto L2
L30:
	;
	{
		m.ExcTag = uint32(v88)
		m.ExcVals[0] = uint64(v89)
		m.ExcPending = 1
	}
	goto L22
L31:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 36, 4)))
	if v168&int32(1) != 0 {
		goto L15
	} else {
		goto L47
	}
L32:
	;
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
	if base.Ui32(int32(-15)) < base.Ui32(v116-int32(15)) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v126 = v24 + int32(36)
	base.MemoryFill(m, v126, int32(0), int32(140))
	v132 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v126)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L22
	} else {
		goto L38
	}
L34:
	;
	v124 = v100 - int32(1)
	if v124 != 0 {
		v99 = v99 + int32(20)
		v100 = v124
		goto L32
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	goto L33
L37:
	;
	goto L31
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = int32(8921690)
	goto L39
L39:
	;
	v138 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v132, v24+int32(24))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v161 = int32(m.ExcTag)
	v162 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	F__ZN2ib5errorD2Ev(m, v132)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L22
	} else {
		goto L46
	}
L42:
	;
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4))) = v140
	v144 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v138, v24+int32(32))
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = int32(8920248)
	v150 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v144, v24+int32(24))
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L41
	} else {
		goto L44
	}
L44:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99-int32(8))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = v154
	v158 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v150, v24+int32(24))
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L41
	} else {
		goto L45
	}
L45:
	;
	goto L3
L46:
	;
	{
		m.ExcTag = uint32(v161)
		m.ExcVals[0] = uint64(v162)
		m.ExcPending = 1
	}
	goto L22
L47:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v180 = v172 + int32(16)
	v182 = int32(0)
	v185 = v50
	goto L48
L48:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180-int32(8))), 0, 4)))
	if v199 != int32(-1) {
		v220 = v199
		goto L51
	} else {
		goto L52
	}
L49:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8574677), int32(222))
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L22
	} else {
		goto L59
	}
L50:
	;
	goto L49
L51:
	;
	v224 = v220 + v182
	v226 = v185 - int32(1)
	if v226 != 0 {
		v180 = v180 + int32(20)
		v182 = v224
		v185 = v226
		goto L48
	} else {
		goto L58
	}
L52:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	v204 = v202 & int32(255)
	if base.Ui32(int32(14)) < base.Ui32(v204) {
		goto L50
	} else {
		goto L53
	}
L53:
	;
	v208 = int32(1) << (uint(v204) % 32)
	if v208&int32(10060) != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v220 = int32(base.Ui32(v202)>>(uint(int32(8))%32)) & int32(65535)
	goto L51
L55:
	;
	goto L56
L56:
	;
	if v208&int32(22578) == int32(0) {
		goto L50
	} else {
		goto L57
	}
L57:
	;
	v220 = int32(0)
	goto L51
L58:
	;
	v268 = v224
	v275 = v171
	goto L14
L59:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L60:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v268 = int32(0)
	v275 = v236
	goto L14
L61:
	;
	v313 = v260
	goto L13
L62:
	;
	v317 = v24 + int32(36)
	base.MemoryFill(m, v317, int32(0), int32(140))
	v323 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v317)
	mBase = m.M
	v324 = m.ExcPending
	if v324 != 0 {
		goto L22
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v362 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	v367 = v313 + v362*int32(12) + int32(1000)
	if v367 != 0 {
		goto L77
	} else {
		goto L78
	}
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = int32(8927602)
	goto L66
L66:
	;
	v329 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v323, v24+int32(24))
	mBase = m.M
	v330 = m.ExcPending
	if v330 != 0 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v345 = F__ZN2ib4warnD2Ev(m, v323)
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L22
	} else {
		goto L72
	}
L68:
	;
	v338 = int32(m.ExcTag)
	v339 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	v342 = F__ZN2ib4warnD2Ev(m, v323)
	mBase = m.M
	v343 = m.ExcPending
	if v343 != 0 {
		goto L22
	} else {
		goto L71
	}
L69:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 8))) = base.I64_extend_i32_u(v313)
	v335 = F__ZN2ib6loggerlsINS_9bytes_iecEEERS0_RKT_(m, v329, v24+int32(24))
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L68
	} else {
		goto L70
	}
L70:
	;
	goto L67
L71:
	;
	{
		m.ExcTag = uint32(v338)
		m.ExcVals[0] = uint64(v339)
		m.ExcPending = 1
	}
	goto L22
L72:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
	v352 = F_fwrite(m, int32(8926940), int32(24), int32(1), v351)
	mBase = m.M
	v353 = m.ExcPending
	if v353 != 0 {
		goto L22
	} else {
		goto L73
	}
L73:
	;
	F__Z12dtuple_printP8_IO_FILEPK8dtuple_t(m, v351, l2)
	mBase = m.M
	v355 = m.ExcPending
	if v355 != 0 {
		goto L22
	} else {
		goto L74
	}
L74:
	;
	F_fputc(m, int32(10), v351)
	mBase = m.M
	v358 = m.ExcPending
	if v358 != 0 {
		goto L22
	} else {
		goto L75
	}
L75:
	;
	goto L64
L76:
	;
	v386 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385+int32(36))), 0, 4)))
	v391 = v389 + int32(16)
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385+int32(24))), 0, 4)))
	if base.Ui32(v394) < base.Ui32(v391) {
		goto L84
	} else {
		goto L85
	}
L77:
	;
	v369 = v367
	goto L79
L78:
	;
	v369 = int32(64)
	goto L79
L79:
	;
	v371 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, int32(0), v369, int32(0))
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L22
	} else {
		goto L80
	}
L80:
	;
	if v371 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8, 0, 4)))
	v385 = v376
	goto L76
L82:
	;
	goto L83
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 8, 4))) = v371
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 4, 4))) = v371
	v385 = v371
	goto L76
L84:
	;
	v397 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v371, int32(16))
	mBase = m.M
	v398 = m.ExcPending
	if v398 != 0 {
		goto L22
	} else {
		goto L87
	}
L85:
	;
	v404 = v385
	v405 = v389
	v406 = v391
	goto L86
L86:
	;
	v407 = int32(36)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404+v407)), 0, 4))) = v406
	v410 = v404 + v405
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 8, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4))) = v386
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = v371
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 8, 4)))
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415+int32(24))), 0, 4)))
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415+v407)), 0, 4)))
	v423 = v386 * int32(12)
	v427 = (v423 + int32(4)) & int32(2097144)
	v428 = v421 + v427
	if base.Ui32(v418) < base.Ui32(v428) {
		goto L89
	} else {
		goto L90
	}
L87:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397+int32(36))), 0, 4)))
	v404 = v397
	v405 = v401
	v406 = v401 + int32(16)
	goto L86
L88:
	;
	v450 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 8, 4))) = v450
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v449
	v454 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v454 == int32(52) {
		goto L96
	} else {
		goto L97
	}
L89:
	;
	v431 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v371, v423)
	mBase = m.M
	v432 = m.ExcPending
	if v432 != 0 {
		goto L22
	} else {
		goto L92
	}
L90:
	;
	v439 = v415
	v440 = v428
	v441 = v421
	goto L91
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439+int32(36))), 0, 4))) = v440
	v449 = v439 + v441
	goto L88
L92:
	;
	if v431 == int32(0) {
		v449 = int32(0)
		goto L88
	} else {
		goto L93
	}
L93:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431+int32(36))), 0, 4)))
	v439 = v431
	v440 = v437 + v427
	v441 = v437
	goto L91
L94:
	;
	v486 = v481
	v489 = v478
	v492 = v449
	v495 = v450
	v497 = v480
	goto L102
L95:
	;
	v478 = v458 + v465*v457
	v479 = v457
	v480 = v465
	v481 = int32(1)
	goto L94
L96:
	;
	v457 = int32(20)
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v465 = int32(base.Ui32(v459)>>(uint(int32(10))%32))&int32(1023) + int32(2)
	goto L95
L97:
	;
	goto L98
L98:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v472 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 36, 1))))
	if v472&int32(32) != 0 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v475 = int32(20)
	goto L101
L100:
	;
	v475 = int32(788)
	goto L101
L101:
	;
	v478 = v5
	v479 = v475
	v480 = v5
	v481 = int32(0)
	goto L94
L102:
	;
	if v486 == int32(0) {
		goto L106
	} else {
		goto L107
	}
L104:
	;
	v486 = int32(0)
	goto L102
L105:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8574677), int32(222))
	mBase = m.M
	v1029 = m.ExcPending
	if v1029 != 0 {
		goto L22
	} else {
		goto L198
	}
L106:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 36, 4)))
	if v506&int32(1) != 0 {
		goto L110
	} else {
		goto L111
	}
L107:
	;
	goto L108
L108:
	;
	v813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 8, 4)))
	v816 = v492 + v495*int32(12)
	v818 = v479 - int32(20)
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 8, 4))) = v818 + v819
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 4, 4))) = v813 - v818
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 0, 4))) = v497 & int32(65535)
	v827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 8, 4))) = v827 + int32(1)
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 8, 4)))
	v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831+int32(24))), 0, 4)))
	v837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831+int32(36))), 0, 4)))
	v841 = (v479 + int32(7)) & int32(-8)
	v842 = v837 + v841
	if base.Ui32(v834) < base.Ui32(v842) {
		goto L170
	} else {
		goto L171
	}
L109:
	;
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(32))), 0, 4)))
	v628 = v611 & int32(1)
	if v628 != 0 {
		goto L129
	} else {
		goto L130
	}
L110:
	;
	v510 = F__Z27rec_get_converted_size_compPK12dict_index_tPK8dtuple_tPm(m, l0, l2, int32(0))
	mBase = m.M
	v511 = m.ExcPending
	if v511 != 0 {
		goto L22
	} else {
		goto L113
	}
L111:
	;
	goto L112
L112:
	;
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v515 = int32(0)
	v516 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	if v516 != 0 {
		goto L114
	} else {
		goto L115
	}
L113:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 36, 4)))
	v605 = v510
	v611 = v513
	goto L109
L114:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v524 = v517 + int32(16)
	v526 = v516
	v527 = v515
	goto L117
L115:
	;
	v578 = v515
	goto L116
L116:
	;
	v605 = v578 + v516<<(uint(base.B2i32(v514 != int32(0))|base.B2i32(base.Ui32(int32(127)) < base.Ui32(v578)))%32) + int32(6)
	v611 = v506
	goto L109
L117:
	;
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524-int32(8))), 0, 4)))
	if v543 != int32(-1) {
		v564 = v543
		goto L119
	} else {
		goto L120
	}
L118:
	;
	v578 = v568
	goto L116
L119:
	;
	v568 = v564 + v527
	v570 = v526 - int32(1)
	if v570 != 0 {
		v524 = v524 + int32(20)
		v526 = v570
		v527 = v568
		goto L117
	} else {
		goto L126
	}
L120:
	;
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 0, 4)))
	v548 = v546 & int32(255)
	if base.Ui32(int32(14)) < base.Ui32(v548) {
		goto L105
	} else {
		goto L121
	}
L121:
	;
	v552 = int32(1) << (uint(v548) % 32)
	if v552&int32(10060) != 0 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v564 = int32(base.Ui32(v546)>>(uint(int32(8))%32)) & int32(65535)
	goto L119
L123:
	;
	goto L124
L124:
	;
	if v552&int32(22578) == int32(0) {
		goto L105
	} else {
		goto L125
	}
L125:
	;
	v564 = int32(0)
	goto L119
L126:
	;
	goto L118
L127:
	;
	v664 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	v666 = base.B2i32(v454 == int32(52))
	v667 = v664 - v666
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v672 = int32(base.Ui32(v668)>>(uint(int32(10))%32)) & int32(1023)
	v674 = v672 + int32(2)
	if v674 < v667 {
		goto L148
	} else {
		goto L149
	}
L128:
	;
	if v49 != 0 {
		goto L134
	} else {
		goto L135
	}
L129:
	;
	if base.Ui32(v605) <= base.Ui32(int32(16383)) {
		goto L128
	} else {
		goto L132
	}
L130:
	;
	goto L131
L131:
	;
	if base.Ui32(int32(16382)) < base.Ui32(v605) {
		goto L127
	} else {
		goto L133
	}
L132:
	;
	goto L127
L133:
	;
	goto L128
L134:
	;
	v637 = F_compressBound(m, v624&int32(1023)<<(uint(int32(1))%32)+int32(2))
	mBase = m.M
	v640 = v49 - v637 - int32(106)
	v641 = int32(0)
	if v641 < v640 {
		goto L138
	} else {
		goto L139
	}
L135:
	;
	goto L136
L136:
	;
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v628 != 0 {
		goto L143
	} else {
		goto L144
	}
L137:
	;
	if base.Ui32(v644) <= base.Ui32(v605-int32(2)) {
		goto L127
	} else {
		goto L141
	}
L138:
	;
	v644 = v640
	goto L140
L139:
	;
	v644 = v641
	goto L140
L140:
	;
	goto L137
L141:
	;
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if base.Ui32(int32(base.Ui32(v649-int32(132))>>(uint(int32(1))%32))) <= base.Ui32(v605) {
		goto L127
	} else {
		goto L142
	}
L142:
	;
	v1066 = v410
	goto L4
L143:
	;
	v659 = int32(-132)
	goto L145
L144:
	;
	v659 = int32(-137)
	goto L145
L145:
	;
	if base.Ui32(v605) < base.Ui32(int32(base.Ui32(v656+v659)>>(uint(int32(1))%32))) {
		v1066 = v410
		goto L4
	} else {
		goto L146
	}
L146:
	;
	goto L127
L147:
	;
	v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 8, 4)))
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4)))
	v486 = int32(1)
	v489 = v806 + v756*int32(20)
	v492 = v811
	v495 = v810
	v497 = v742
	goto L102
L148:
	;
	v676 = v672 + v666
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v691 = int32(0)
	v697 = v679 + v672*int32(12) + int32(32)
	v698 = v685 + v676*int32(20) + int32(44)
	v699 = v674
	v700 = v676 + int32(2)
	v706 = v691
	v708 = v691
	goto L151
L149:
	;
	goto L150
L150:
	;
	v778 = int32(0)
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 8, 4)))
	if v779 == v778 {
		v1066 = v778
		goto L4
	} else {
		goto L164
	}
L151:
	;
	v714 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 1, 2))))
	if v714&int32(16368) != 0 {
		v741 = v706
		v742 = v708
		goto L153
	} else {
		goto L154
	}
L152:
	;
	v756 = v742 & int32(65535)
	if v756 != 0 {
		goto L147
	} else {
		goto L163
	}
L153:
	;
	v744 = int32(1)
	v751 = v699 + v744
	if base.Ui32(v751&int32(65535)) < base.Ui32(v667) {
		v697 = v697 + int32(12)
		v698 = v698 + int32(20)
		v699 = v751
		v700 = v700 + v744
		v706 = v741
		v708 = v742
		goto L151
	} else {
		goto L162
	}
L154:
	;
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698+int32(4))), 0, 4)))
	if v719 == int32(-1) {
		v741 = v706
		v742 = v708
		goto L153
	} else {
		goto L155
	}
L155:
	;
	if base.Ui32(v719) < base.Ui32(int32(41)) {
		v741 = v706
		v742 = v708
		goto L153
	} else {
		goto L156
	}
L156:
	;
	v724 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 0, 1))))
	if v724&int32(1) != 0 {
		v741 = v706
		v742 = v708
		goto L153
	} else {
		goto L157
	}
L157:
	;
	if base.Ui32(v719) <= base.Ui32(v479) {
		v741 = v706
		v742 = v708
		goto L153
	} else {
		goto L158
	}
L158:
	;
	v728 = v719 - v479
	if base.Ui32(v728) <= base.Ui32(v706) {
		v741 = v706
		v742 = v708
		goto L153
	} else {
		goto L159
	}
L159:
	;
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697-int32(8))), 0, 4)))
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 4, 4)))
	if v733&int32(16711680) != 0 {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	v741 = v728
	v742 = v700
	goto L153
L161:
	;
	switch v733&int32(255) - int32(5) {
	case 0, 9:
		goto L160
	default:
		v741 = v706
		v742 = v708
		goto L153
	}
L162:
	;
	goto L152
L163:
	;
	goto L150
L164:
	;
	v786 = v779
	goto L165
L165:
	;
	v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v371, v786)
	mBase = m.M
	v805 = m.ExcPending
	if v805 != 0 {
		goto L22
	} else {
		goto L167
	}
L166:
	;
	v1066 = v778
	goto L4
L167:
	;
	if v803 != 0 {
		v786 = v803
		goto L165
	} else {
		goto L168
	}
L168:
	;
	goto L166
L169:
	;
	if v818 != 0 {
		goto L175
	} else {
		goto L176
	}
L170:
	;
	v845 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v371, v479)
	mBase = m.M
	v846 = m.ExcPending
	if v846 != 0 {
		goto L22
	} else {
		goto L173
	}
L171:
	;
	v853 = v831
	v854 = v837
	v855 = v842
	goto L172
L172:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853+int32(36))), 0, 4))) = v855
	v861 = v853 + v854
	goto L169
L173:
	;
	if v845 == int32(0) {
		v861 = int32(0)
		goto L169
	} else {
		goto L174
	}
L174:
	;
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v845+int32(36))), 0, 4)))
	v853 = v845
	v854 = v851
	v855 = v851 + v841
	goto L172
L175:
	;
	v863 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 0, 4)))
	base.MemoryCopy(m, v861, v863, v818)
	goto L177
L176:
	;
	goto L177
L177:
	;
	v865 = v818 + v861
	v866 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 16, 4))) = v866
	v868, v868__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v865, v866, v868, v868__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 0, 4))) = v861
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 8, 4))) = v479
	v873 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 4, 1))))
	v874 = int32(1)
	v875 = v873 | v874
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 4, 1))) = uint8(v875)
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v877 + v874
	if l1 == v866 {
		goto L104
	} else {
		goto L178
	}
L178:
	;
	v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v883 != 0 {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	v884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v891 = v884
	v892 = v883
	goto L182
L180:
	;
	goto L181
L181:
	;
	v935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 8, 4)))
	v939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936+int32(24))), 0, 4)))
	v940 = int32(20)
	v941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 8, 4)))
	if v941 == int32(-1) {
		goto L186
	} else {
		goto L187
	}
L182:
	;
	v908 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891)), 0, 2))))
	if v497&int32(65535) == v908 {
		goto L104
	} else {
		goto L184
	}
L183:
	;
	goto L181
L184:
	;
	v913 = v892 - int32(1)
	if v913 != 0 {
		v891 = v891 + int32(32)
		v892 = v913
		goto L182
	} else {
		goto L185
	}
L185:
	;
	goto L183
L186:
	;
	v946 = v940
	goto L188
L187:
	;
	v946 = v941 + v940
	goto L188
L188:
	;
	v950 = (v946 + int32(7)) & int32(-8)
	v953 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936+int32(36))), 0, 4)))
	v954 = v950 + v953
	if base.Ui32(v939) < base.Ui32(v954) {
		goto L189
	} else {
		goto L190
	}
L189:
	;
	v956 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v935, v946)
	mBase = m.M
	v957 = m.ExcPending
	if v957 != 0 {
		goto L22
	} else {
		goto L192
	}
L190:
	;
	v962 = v936
	v963 = v953
	v964 = v954
	goto L191
L191:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v962+int32(36))), 0, 4))) = v964
	v968 = v962 + v963
	v969 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v968)), 4, 1))))
	v972 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 4, 1))))
	v975 = v969&int32(-2) | v972&int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v968)), 4, 1))) = uint8(v975)
	v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v968)), 8, 4))) = v977
	v979 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 12, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v968)), 12, 8))) = v979
	v981 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 4, 1))))
	v986 = v981&int32(6) | v975&int32(249)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v968)), 4, 1))) = uint8(v986)
	v988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 8, 4)))
	if v988 != int32(-1) {
		goto L194
	} else {
		goto L195
	}
L192:
	;
	v960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v956+int32(36))), 0, 4)))
	v962 = v956
	v963 = v960
	v964 = v960 + v950
	goto L191
L193:
	;
	v1003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v968)), 16, 4)))
	v1004 = int32(0)
	v1005, v1005__h = base.Simd_p_v128_load(m, v968, v1004)
	v1006 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v1006 + int32(1)
	v1010 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v1013 = v1010 + v1006<<(uint(int32(5))%32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 0, 2))) = uint16(v497)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 4, 4))) = v1004
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 2, 2))) = uint16(v1004)
	base.Simd_p_v128_store(m, v1013, int32(8), v1005, v1005__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 24, 4))) = v1003
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 28, 4))) = v1004
	goto L104
L194:
	;
	v992 = v968 + int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v968)), 0, 4))) = v992
	v994 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 8, 4)))
	if v994 == int32(0) {
		goto L193
	} else {
		goto L197
	}
L195:
	;
	goto L196
L196:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v968)), 0, 4))) = int32(0)
	goto L193
L197:
	;
	v997 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 0, 4)))
	base.MemoryCopy(m, v992, v997, v994)
	goto L193
L198:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L199:
	;
	goto L1
L200:
	;
	goto L1
L201:
	;
	F__Z12dtuple_printP8_IO_FILEPK8dtuple_t(m, v1106, l2)
	mBase = m.M
	v1110 = m.ExcPending
	if v1110 != 0 {
		goto L22
	} else {
		goto L202
	}
L202:
	;
	F_fputc(m, int32(10), v1106)
	mBase = m.M
	v1113 = m.ExcPending
	if v1113 != 0 {
		goto L22
	} else {
		goto L203
	}
L203:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8864071), int32(8706112), int32(552))
	mBase = m.M
	v1118 = m.ExcPending
	if v1118 != 0 {
		goto L22
	} else {
		goto L204
	}
L204:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z22fts_optimize_add_tableP12dict_table_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v152 int32
	_ = v152
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567800, 0, 4)))
	if v7 != 0 {
		v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 2))))
		if v8&int32(1024) != 0 {
			v12 = v8 & int32(64511)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 2))) = uint16(v12)
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739724, 0, 4)))
			if v15 == int32(0) {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822287), int32(8594848), int32(333))
				mBase = m.M
				v152 = m.ExcPending
				if v152 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739736, 0, 4)))
				v20 = l0 + v19
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
				if v21 != 0 {
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v19)), 0, 4))) = v23
					v28 = v23
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739732, 0, 4))) = v26
					v28 = v26
				}
				if v28 != 0 {
					v31 = v28 + v19
				} else {
					v31 = int32(18739724)
				}
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4))) = v32
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8))) = int64(0)
				v36 = int32(18739724)
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739724, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739724, 0, 4))) = v38 - int32(1)
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739752, 0, 4)))
				v44 = l0 + v43
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4))) = int32(0)
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739748, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = v48
				if v48 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v43)), 4, 4))) = l0
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739748, 0, 4))) = l0
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739744, 0, 4)))
				if v55 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739744, 0, 4))) = l0
				} else {
				}
				v60 = int32(18739740)
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739740, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739740, 0, 4))) = v62 + int32(1)
				v69 = int32(0)
				v72 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v69, int32(40), v69)
				mBase = m.M
				v73 = m.ExcPending
				if v73 != 0 {
					return
				} else {
					if v72 == int32(0) {
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8, 0, 4)))
						v86 = v77
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4))) = int32(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 12, 8))) = int64(16)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4))) = v72
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4))) = v72
						v86 = v72
					}
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(36))), 0, 4)))
					v91 = v89 + int32(16)
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(24))), 0, 4)))
					if base.Ui32(v94) < base.Ui32(v91) {
						v98 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v72, int32(12))
						mBase = m.M
						v99 = m.ExcPending
						if v99 != 0 {
							return
						} else {
							if v98 == int32(0) {
								v117 = int32(0)
							} else {
								v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+int32(36))), 0, 4)))
								v107 = v98
								v108 = v104
								v109 = v104 + int32(16)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(36))), 0, 4))) = v109
								v117 = v107 + v108
							}
							v118 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v118
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4))) = l0
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4))) = v72
							v122 = int32(27567800)
							v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567800, 0, 4)))
							v124 = F___pthread_mutex_lock(m, v123)
							mBase = m.M
							v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567800, 0, 4)))
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4)))
							F__Z13ib_wqueue_addP11ib_wqueue_tPvP16mem_block_info_tb(m, v126, v117, v127, v118)
							mBase = m.M
							v130 = m.ExcPending
							if v130 != 0 {
								return
							} else {
								v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619116, 0, 4)))
								v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
								v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4)))
								m.T0[v135].(func(*base.Module, int32, int32))(m, v132, int32(27567936))
								mBase = m.M
								v137 = m.ExcPending
								if v137 != 0 {
									return
								} else {
									v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
									v139 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 20, 1))) = uint8(v139)
									v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567800, 0, 4)))
									v143 = F___pthread_mutex_unlock(m, v142)
									mBase = m.M
									return
								}
							}
						}
					} else {
						v107 = v86
						v108 = v89
						v109 = v91
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(36))), 0, 4))) = v109
						v117 = v107 + v108
						v118 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v118
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4))) = l0
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4))) = v72
						v122 = int32(27567800)
						v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567800, 0, 4)))
						v124 = F___pthread_mutex_lock(m, v123)
						mBase = m.M
						v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567800, 0, 4)))
						v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4)))
						F__Z13ib_wqueue_addP11ib_wqueue_tPvP16mem_block_info_tb(m, v126, v117, v127, v118)
						mBase = m.M
						v130 = m.ExcPending
						if v130 != 0 {
							return
						} else {
							v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619116, 0, 4)))
							v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
							v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4)))
							m.T0[v135].(func(*base.Module, int32, int32))(m, v132, int32(27567936))
							mBase = m.M
							v137 = m.ExcPending
							if v137 != 0 {
								return
							} else {
								v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
								v139 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 20, 1))) = uint8(v139)
								v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567800, 0, 4)))
								v143 = F___pthread_mutex_unlock(m, v142)
								mBase = m.M
								return
							}
						}
					}
				}
			}
		} else {
			v69 = int32(0)
			v72 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v69, int32(40), v69)
			mBase = m.M
			v73 = m.ExcPending
			if v73 != 0 {
				return
			} else {
				if v72 == int32(0) {
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8, 0, 4)))
					v86 = v77
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 12, 8))) = int64(16)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4))) = v72
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4))) = v72
					v86 = v72
				}
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(36))), 0, 4)))
				v91 = v89 + int32(16)
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(24))), 0, 4)))
				if base.Ui32(v94) < base.Ui32(v91) {
					v98 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v72, int32(12))
					mBase = m.M
					v99 = m.ExcPending
					if v99 != 0 {
						return
					} else {
						if v98 == int32(0) {
							v117 = int32(0)
						} else {
							v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+int32(36))), 0, 4)))
							v107 = v98
							v108 = v104
							v109 = v104 + int32(16)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(36))), 0, 4))) = v109
							v117 = v107 + v108
						}
						v118 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v118
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4))) = l0
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4))) = v72
						v122 = int32(27567800)
						v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567800, 0, 4)))
						v124 = F___pthread_mutex_lock(m, v123)
						mBase = m.M
						v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567800, 0, 4)))
						v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4)))
						F__Z13ib_wqueue_addP11ib_wqueue_tPvP16mem_block_info_tb(m, v126, v117, v127, v118)
						mBase = m.M
						v130 = m.ExcPending
						if v130 != 0 {
							return
						} else {
							v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619116, 0, 4)))
							v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
							v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4)))
							m.T0[v135].(func(*base.Module, int32, int32))(m, v132, int32(27567936))
							mBase = m.M
							v137 = m.ExcPending
							if v137 != 0 {
								return
							} else {
								v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
								v139 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 20, 1))) = uint8(v139)
								v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567800, 0, 4)))
								v143 = F___pthread_mutex_unlock(m, v142)
								mBase = m.M
								return
							}
						}
					}
				} else {
					v107 = v86
					v108 = v89
					v109 = v91
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(36))), 0, 4))) = v109
					v117 = v107 + v108
					v118 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v118
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4))) = l0
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4))) = v72
					v122 = int32(27567800)
					v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567800, 0, 4)))
					v124 = F___pthread_mutex_lock(m, v123)
					mBase = m.M
					v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567800, 0, 4)))
					v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4)))
					F__Z13ib_wqueue_addP11ib_wqueue_tPvP16mem_block_info_tb(m, v126, v117, v127, v118)
					mBase = m.M
					v130 = m.ExcPending
					if v130 != 0 {
						return
					} else {
						v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619116, 0, 4)))
						v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
						v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4)))
						m.T0[v135].(func(*base.Module, int32, int32))(m, v132, int32(27567936))
						mBase = m.M
						v137 = m.ExcPending
						if v137 != 0 {
							return
						} else {
							v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
							v139 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 20, 1))) = uint8(v139)
							v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567800, 0, 4)))
							v143 = F___pthread_mutex_unlock(m, v142)
							mBase = m.M
							return
						}
					}
				}
			}
		}
	} else {
		return
	}
}
func F__Z22fts_update_sync_doc_idPK12dict_table_tyP5trx_t(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v23 int64
	_ = v23
	var v27 int32
	_ = v27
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
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int64
	_ = v113
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	v9 = m.G0
	v11 = v9 - int32(912)
	m.G0 = v11
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	if v15 != 0 {
		v129 = int32(54)
		m.G0 = v11 + int32(912)
		return v129
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 848, 4))) = int32(8768171)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 824, 4))) = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 852, 4))) = l0
		v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 832, 8))) = v23
		if l2 == int32(0) {
			v27 = F__Z10trx_createv(m)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				F__Z22trx_start_internal_lowP5trx_tb(m, v27, int32(1))
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1428, 4))) = int32(8667679)
					v36 = v27
					v37 = F__Z16pars_info_createv(m)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return int32(0)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8))) = l1 + int64(1)
						v44 = v11 + int32(864)
						v49 = F_snprintf(m, v44, int32(32), int32(8427357), v11)
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
							return int32(0)
						} else {
							F__Z30pars_info_bind_varchar_literalP11pars_info_tPKcPKhm(m, v37, int32(8667380), v44, v49)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
								v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
								F__Z18fts_get_table_namePK11fts_table_tPcb(m, v11+int32(824), v11+int32(160), int32(base.Ui32(v58&int32(2))>>(uint(int32(1))%32)))
								mBase = m.M
								v64 = m.ExcPending
								if v64 != 0 {
									return int32(0)
								} else {
									F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m, v37, int32(8637282), v11+int32(160))
									mBase = m.M
									v69 = m.ExcPending
									if v69 != 0 {
										return int32(0)
									} else {
										v73 = F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc(m, v11+int32(824), v37, int32(8806260))
										mBase = m.M
										v74 = m.ExcPending
										if v74 != 0 {
											return int32(0)
										} else {
											v75 = F__Z12fts_eval_sqlP5trx_tP10que_fork_t(m, v36, v73)
											mBase = m.M
											v76 = m.ExcPending
											if v76 != 0 {
												return int32(0)
											} else {
												F__Z14que_graph_freeP10que_fork_t(m, v73)
												mBase = m.M
												v78 = m.ExcPending
												if v78 != 0 {
													return int32(0)
												} else {
													if l2 != 0 {
														v129 = v75
														m.G0 = v11 + int32(912)
														return v129
													} else {
														if v75 == int32(0) {
															F__Z20trx_commit_for_mysqlP5trx_t(m, v36)
															mBase = m.M
															v82 = m.ExcPending
															if v82 != 0 {
																return int32(0)
															} else {
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 152, 8))) = l1
																F__ZN5trx_t4freeEv(m, v36)
																mBase = m.M
																v127 = m.ExcPending
																if v127 != 0 {
																	return int32(0)
																} else {
																	v129 = v75
																	m.G0 = v11 + int32(912)
																	return v129
																}
															}
														} else {
															v85 = v11 + int32(20)
															base.MemoryFill(m, v85, int32(0), int32(140))
															v91 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v85)
															mBase = m.M
															v92 = m.ExcPending
															if v92 != 0 {
																return int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 908, 4))) = int32(8896120)
																v97 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v91, v11+int32(908))
																mBase = m.M
																v98 = m.ExcPending
																if v98 != 0 {
																	v112 = int32(m.ExcTag)
																	v113 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v11
																	F__ZN2ib5errorD2Ev(m, v91)
																	mBase = m.M
																	v117 = m.ExcPending
																	if v117 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v112)
																			m.ExcVals[0] = uint64(v113)
																			m.ExcPending = 1
																		}
																	}
																	return int32(0)
																} else {
																	v99 = F__ZN2ib6loggerlsE7dberr_t(m, v97, v75)
																	mBase = m.M
																	v100 = m.ExcPending
																	if v100 != 0 {
																		v112 = int32(m.ExcTag)
																		v113 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v11
																		F__ZN2ib5errorD2Ev(m, v91)
																		mBase = m.M
																		v117 = m.ExcPending
																		if v117 != 0 {
																		} else {
																			{
																				m.ExcTag = uint32(v112)
																				m.ExcVals[0] = uint64(v113)
																				m.ExcPending = 1
																			}
																		}
																		return int32(0)
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 908, 4))) = int32(8643842)
																		v105 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v99, v11+int32(908))
																		mBase = m.M
																		v106 = m.ExcPending
																		if v106 != 0 {
																			v112 = int32(m.ExcTag)
																			v113 = int64(m.ExcVals[0])
																			m.ExcPending = 0
																			m.G0 = v11
																			F__ZN2ib5errorD2Ev(m, v91)
																			mBase = m.M
																			v117 = m.ExcPending
																			if v117 != 0 {
																			} else {
																				{
																					m.ExcTag = uint32(v112)
																					m.ExcVals[0] = uint64(v113)
																					m.ExcPending = 1
																				}
																			}
																			return int32(0)
																		} else {
																			v109 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v105, l0+int32(12))
																			mBase = m.M
																			v110 = m.ExcPending
																			if v110 != 0 {
																				v112 = int32(m.ExcTag)
																				v113 = int64(m.ExcVals[0])
																				m.ExcPending = 0
																				m.G0 = v11
																				F__ZN2ib5errorD2Ev(m, v91)
																				mBase = m.M
																				v117 = m.ExcPending
																				if v117 != 0 {
																				} else {
																					{
																						m.ExcTag = uint32(v112)
																						m.ExcVals[0] = uint64(v113)
																						m.ExcPending = 1
																					}
																				}
																				return int32(0)
																			} else {
																				F__ZN2ib5errorD2Ev(m, v91)
																				mBase = m.M
																				v120 = m.ExcPending
																				if v120 != 0 {
																					return int32(0)
																				} else {
																					v122 = F__ZN5trx_t8rollbackEPKy(m, v36, int32(0))
																					mBase = m.M
																					v123 = m.ExcPending
																					if v123 != 0 {
																						return int32(0)
																					} else {
																						F__ZN5trx_t4freeEv(m, v36)
																						mBase = m.M
																						v127 = m.ExcPending
																						if v127 != 0 {
																							return int32(0)
																						} else {
																							v129 = v75
																							m.G0 = v11 + int32(912)
																							return v129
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
			v36 = l2
			v37 = F__Z16pars_info_createv(m)
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				return int32(0)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8))) = l1 + int64(1)
				v44 = v11 + int32(864)
				v49 = F_snprintf(m, v44, int32(32), int32(8427357), v11)
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					return int32(0)
				} else {
					F__Z30pars_info_bind_varchar_literalP11pars_info_tPKcPKhm(m, v37, int32(8667380), v44, v49)
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						return int32(0)
					} else {
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
						v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
						F__Z18fts_get_table_namePK11fts_table_tPcb(m, v11+int32(824), v11+int32(160), int32(base.Ui32(v58&int32(2))>>(uint(int32(1))%32)))
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							return int32(0)
						} else {
							F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m, v37, int32(8637282), v11+int32(160))
							mBase = m.M
							v69 = m.ExcPending
							if v69 != 0 {
								return int32(0)
							} else {
								v73 = F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc(m, v11+int32(824), v37, int32(8806260))
								mBase = m.M
								v74 = m.ExcPending
								if v74 != 0 {
									return int32(0)
								} else {
									v75 = F__Z12fts_eval_sqlP5trx_tP10que_fork_t(m, v36, v73)
									mBase = m.M
									v76 = m.ExcPending
									if v76 != 0 {
										return int32(0)
									} else {
										F__Z14que_graph_freeP10que_fork_t(m, v73)
										mBase = m.M
										v78 = m.ExcPending
										if v78 != 0 {
											return int32(0)
										} else {
											if l2 != 0 {
												v129 = v75
												m.G0 = v11 + int32(912)
												return v129
											} else {
												if v75 == int32(0) {
													F__Z20trx_commit_for_mysqlP5trx_t(m, v36)
													mBase = m.M
													v82 = m.ExcPending
													if v82 != 0 {
														return int32(0)
													} else {
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 152, 8))) = l1
														F__ZN5trx_t4freeEv(m, v36)
														mBase = m.M
														v127 = m.ExcPending
														if v127 != 0 {
															return int32(0)
														} else {
															v129 = v75
															m.G0 = v11 + int32(912)
															return v129
														}
													}
												} else {
													v85 = v11 + int32(20)
													base.MemoryFill(m, v85, int32(0), int32(140))
													v91 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v85)
													mBase = m.M
													v92 = m.ExcPending
													if v92 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 908, 4))) = int32(8896120)
														v97 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v91, v11+int32(908))
														mBase = m.M
														v98 = m.ExcPending
														if v98 != 0 {
															v112 = int32(m.ExcTag)
															v113 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v11
															F__ZN2ib5errorD2Ev(m, v91)
															mBase = m.M
															v117 = m.ExcPending
															if v117 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v112)
																	m.ExcVals[0] = uint64(v113)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															v99 = F__ZN2ib6loggerlsE7dberr_t(m, v97, v75)
															mBase = m.M
															v100 = m.ExcPending
															if v100 != 0 {
																v112 = int32(m.ExcTag)
																v113 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v11
																F__ZN2ib5errorD2Ev(m, v91)
																mBase = m.M
																v117 = m.ExcPending
																if v117 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v112)
																		m.ExcVals[0] = uint64(v113)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 908, 4))) = int32(8643842)
																v105 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v99, v11+int32(908))
																mBase = m.M
																v106 = m.ExcPending
																if v106 != 0 {
																	v112 = int32(m.ExcTag)
																	v113 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v11
																	F__ZN2ib5errorD2Ev(m, v91)
																	mBase = m.M
																	v117 = m.ExcPending
																	if v117 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v112)
																			m.ExcVals[0] = uint64(v113)
																			m.ExcPending = 1
																		}
																	}
																	return int32(0)
																} else {
																	v109 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v105, l0+int32(12))
																	mBase = m.M
																	v110 = m.ExcPending
																	if v110 != 0 {
																		v112 = int32(m.ExcTag)
																		v113 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v11
																		F__ZN2ib5errorD2Ev(m, v91)
																		mBase = m.M
																		v117 = m.ExcPending
																		if v117 != 0 {
																		} else {
																			{
																				m.ExcTag = uint32(v112)
																				m.ExcVals[0] = uint64(v113)
																				m.ExcPending = 1
																			}
																		}
																		return int32(0)
																	} else {
																		F__ZN2ib5errorD2Ev(m, v91)
																		mBase = m.M
																		v120 = m.ExcPending
																		if v120 != 0 {
																			return int32(0)
																		} else {
																			v122 = F__ZN5trx_t8rollbackEPKy(m, v36, int32(0))
																			mBase = m.M
																			v123 = m.ExcPending
																			if v123 != 0 {
																				return int32(0)
																			} else {
																				F__ZN5trx_t4freeEv(m, v36)
																				mBase = m.M
																				v127 = m.ExcPending
																				if v127 != 0 {
																					return int32(0)
																				} else {
																					v129 = v75
																					m.G0 = v11 + int32(912)
																					return v129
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
func F__Z22hton_fill_schema_tableP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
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
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	v4 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(128)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 4))) = v4
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 2))) = uint16(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 8))) = int64(343597383680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4))) = v7 + int32(42)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))) = v19
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18630440, 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18630444, 0, 4)))
	v27 = F__ZN6String6appendEPKcm(m, v7+int32(20), v24, v26)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		v85 = int32(m.ExcTag)
		v86 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
		if v89 == int32(1) {
			v92 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v92)
			v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
			F_my_free(m, v94)
			mBase = m.M
			v96 = m.ExcPending
			if v96 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v104 = m.ExcPending
				if v104 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v85)
					m.ExcVals[0] = uint64(v86)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v85)
				m.ExcVals[0] = uint64(v86)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		v29 = int32(46)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 127, 1))) = uint8(v29)
		v36 = F__ZN6String6appendEPKcm(m, v7+int32(20), v7+int32(127), int32(1))
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			v85 = int32(m.ExcTag)
			v86 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
			if v89 == int32(1) {
				v92 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v92)
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
				F_my_free(m, v94)
				mBase = m.M
				v96 = m.ExcPending
				if v96 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v104 = m.ExcPending
					if v104 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v85)
						m.ExcVals[0] = uint64(v86)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				{
					m.ExcTag = uint32(v85)
					m.ExcVals[0] = uint64(v86)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
			v43 = F__ZN6String6appendEPKcm(m, v7+int32(20), v41, v42)
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				v85 = int32(m.ExcTag)
				v86 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
				if v89 == int32(1) {
					v92 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v92)
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
					F_my_free(m, v94)
					mBase = m.M
					v96 = m.ExcPending
					if v96 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v104 = m.ExcPending
						if v104 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v85)
							m.ExcVals[0] = uint64(v86)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v85)
						m.ExcVals[0] = uint64(v86)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
				if v45 == int32(0) {
					v71 = int32(8951523)
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 2724, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v71
					F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1287), v75, v7)
					mBase = m.M
					v82 = m.ExcPending
					if v82 != 0 {
						v85 = int32(m.ExcTag)
						v86 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
						if v89 == int32(1) {
							v92 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v92)
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
							F_my_free(m, v94)
							mBase = m.M
							v96 = m.ExcPending
							if v96 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v104 = m.ExcPending
								if v104 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v85)
									m.ExcVals[0] = uint64(v86)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v85)
								m.ExcVals[0] = uint64(v86)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
						if v106 == int32(1) {
							v109 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v109)
							v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
							F_my_free(m, v111)
							mBase = m.M
							v113 = m.ExcPending
							if v113 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v119 = m.ExcPending
								if v119 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v7 + int32(128)
								return int32(0)
							}
						} else {
							m.G0 = v7 + int32(128)
							return int32(0)
						}
					}
				} else {
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
					v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
					if v50 == int32(0) {
						v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v49)), 0, 1))))
						if v54 == int32(0) {
							v71 = v45
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 2724, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v71
							F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1287), v75, v7)
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
								v85 = int32(m.ExcTag)
								v86 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
								if v89 == int32(1) {
									v92 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v92)
									v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
									F_my_free(m, v94)
									mBase = m.M
									v96 = m.ExcPending
									if v96 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v104 = m.ExcPending
										if v104 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v85)
											m.ExcVals[0] = uint64(v86)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v85)
										m.ExcVals[0] = uint64(v86)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
								if v106 == int32(1) {
									v109 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v109)
									v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
									F_my_free(m, v111)
									mBase = m.M
									v113 = m.ExcPending
									if v113 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v119 = m.ExcPending
										if v119 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v7 + int32(128)
										return int32(0)
									}
								} else {
									m.G0 = v7 + int32(128)
									return int32(0)
								}
							}
						} else {
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4)))
							if base.Ui32(v57) <= base.Ui32(v49) {
								v63 = F__ZN13Binary_string11realloc_rawEm(m, v7+int32(24), v49+int32(1))
								mBase = m.M
								v64 = m.ExcPending
								if v64 != 0 {
									v85 = int32(m.ExcTag)
									v86 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v7
									v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
									if v89 == int32(1) {
										v92 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v92)
										v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
										F_my_free(m, v94)
										mBase = m.M
										v96 = m.ExcPending
										if v96 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v104 = m.ExcPending
											if v104 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v85)
												m.ExcVals[0] = uint64(v86)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v85)
											m.ExcVals[0] = uint64(v86)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									if v63 != 0 {
									} else {
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
										v66 = v65
										v68 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v49)), 0, 1))) = uint8(v68)
									}
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
									v71 = v70
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 2724, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v71
									F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1287), v75, v7)
									mBase = m.M
									v82 = m.ExcPending
									if v82 != 0 {
										v85 = int32(m.ExcTag)
										v86 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v7
										v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
										if v89 == int32(1) {
											v92 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v92)
											v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
											F_my_free(m, v94)
											mBase = m.M
											v96 = m.ExcPending
											if v96 != 0 {
												m.ExcPending = 0
												m.G0 = v7
												F__ZSt9terminatev(m)
												mBase = m.M
												v104 = m.ExcPending
												if v104 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v85)
													m.ExcVals[0] = uint64(v86)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											{
												m.ExcTag = uint32(v85)
												m.ExcVals[0] = uint64(v86)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
										if v106 == int32(1) {
											v109 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v109)
											v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
											F_my_free(m, v111)
											mBase = m.M
											v113 = m.ExcPending
											if v113 != 0 {
												m.ExcPending = 0
												m.G0 = v7
												F__ZSt9terminatev(m)
												mBase = m.M
												v119 = m.ExcPending
												if v119 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												m.G0 = v7 + int32(128)
												return int32(0)
											}
										} else {
											m.G0 = v7 + int32(128)
											return int32(0)
										}
									}
								}
							} else {
								v66 = v45
								v68 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v49)), 0, 1))) = uint8(v68)
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
								v71 = v70
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 2724, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v71
								F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1287), v75, v7)
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
									v85 = int32(m.ExcTag)
									v86 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v7
									v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
									if v89 == int32(1) {
										v92 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v92)
										v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
										F_my_free(m, v94)
										mBase = m.M
										v96 = m.ExcPending
										if v96 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v104 = m.ExcPending
											if v104 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v85)
												m.ExcVals[0] = uint64(v86)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v85)
											m.ExcVals[0] = uint64(v86)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
									if v106 == int32(1) {
										v109 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v109)
										v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
										F_my_free(m, v111)
										mBase = m.M
										v113 = m.ExcPending
										if v113 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v119 = m.ExcPending
											if v119 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v7 + int32(128)
											return int32(0)
										}
									} else {
										m.G0 = v7 + int32(128)
										return int32(0)
									}
								}
							}
						}
					} else {
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4)))
						if base.Ui32(v57) <= base.Ui32(v49) {
							v63 = F__ZN13Binary_string11realloc_rawEm(m, v7+int32(24), v49+int32(1))
							mBase = m.M
							v64 = m.ExcPending
							if v64 != 0 {
								v85 = int32(m.ExcTag)
								v86 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
								if v89 == int32(1) {
									v92 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v92)
									v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
									F_my_free(m, v94)
									mBase = m.M
									v96 = m.ExcPending
									if v96 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v104 = m.ExcPending
										if v104 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v85)
											m.ExcVals[0] = uint64(v86)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v85)
										m.ExcVals[0] = uint64(v86)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								if v63 != 0 {
								} else {
									v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
									v66 = v65
									v68 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v49)), 0, 1))) = uint8(v68)
								}
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
								v71 = v70
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 2724, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v71
								F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1287), v75, v7)
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
									v85 = int32(m.ExcTag)
									v86 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v7
									v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
									if v89 == int32(1) {
										v92 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v92)
										v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
										F_my_free(m, v94)
										mBase = m.M
										v96 = m.ExcPending
										if v96 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v104 = m.ExcPending
											if v104 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v85)
												m.ExcVals[0] = uint64(v86)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v85)
											m.ExcVals[0] = uint64(v86)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
									if v106 == int32(1) {
										v109 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v109)
										v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
										F_my_free(m, v111)
										mBase = m.M
										v113 = m.ExcPending
										if v113 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v119 = m.ExcPending
											if v119 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v7 + int32(128)
											return int32(0)
										}
									} else {
										m.G0 = v7 + int32(128)
										return int32(0)
									}
								}
							}
						} else {
							v66 = v45
							v68 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v49)), 0, 1))) = uint8(v68)
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
							v71 = v70
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 2724, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v71
							F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1287), v75, v7)
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
								v85 = int32(m.ExcTag)
								v86 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
								if v89 == int32(1) {
									v92 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v92)
									v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
									F_my_free(m, v94)
									mBase = m.M
									v96 = m.ExcPending
									if v96 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v104 = m.ExcPending
										if v104 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v85)
											m.ExcVals[0] = uint64(v86)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v85)
										m.ExcVals[0] = uint64(v86)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
								if v106 == int32(1) {
									v109 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v109)
									v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
									F_my_free(m, v111)
									mBase = m.M
									v113 = m.ExcPending
									if v113 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v119 = m.ExcPending
										if v119 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v7 + int32(128)
										return int32(0)
									}
								} else {
									m.G0 = v7 + int32(128)
									return int32(0)
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__Z22maria_checkpoint_stateb(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	v1 = l0
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27393535, 0, 1))) = uint8(v1)
	return
}
func F__Z22mysql_sql_stmt_prepareP3THD(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int64
	_ = v17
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
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int64
	_ = v81
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int64
	_ = v118
	var v120 int32
	_ = v120
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int64
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int64
	_ = v149
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int64
	_ = v158
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v182 int32
	_ = v182
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v214 int32
	_ = v214
	var v215 int64
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v232 int32
	_ = v232
	var v233 int64
	_ = v233
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v253 int64
	_ = v253
	var v256 int64
	_ = v256
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v281 int32
	_ = v281
	v10 = m.G0
	v12 = v10 - int32(320)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 312, 4))) = v15
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 304, 8))) = v17
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4368, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4372, 4)))
	v23 = F_my_hash_search(m, l0+int32(5336), v21, v22)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(320)
	return
L2:
	;
	return
L3:
	;
	if v23 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 288, 4)))
	if v25&int32(1) != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v47 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 2))) = uint16(v47)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8))) = int64(1099511627776)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v12 + int32(38)
	goto L14
L7:
	;
	v29 = int32(0)
	F_my_error(m, int32(1444), v29, v29)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L2
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 180, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 3476, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 3476, 4))) = v34 + int32(1)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4)))
	F__Z7lex_endP3LEX(m, v38)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L2
	} else {
		goto L11
	}
L10:
	;
	goto L1
L11:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 180, 4)))
	F__ZN13Statement_map5eraseEP9Statement(m, v41+int32(5272), v23)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L2
	} else {
		goto L12
	}
L12:
	;
	goto L6
L13:
	;
	v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 1))))
	if v268 != int32(1) {
		goto L1
	} else {
		goto L92
	}
L14:
	;
	v64 = F__ZN17Lex_prepared_stmt22get_dynamic_sql_stringEP3THDP25st_mysql_const_lex_stringP6String(m, v14+int32(4368), l0, v12+int32(296), v12+int32(16))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = v251
	v253 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8))) = v253
	v256 = int64(base.Ui64(v253) >> (uint(int64(32)) % 64))
	if v256 == int64(0) {
		goto L13
	} else {
		goto L91
	}
L16:
	;
	v232 = int32(m.ExcTag)
	v233 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 1))))
	if v236 == int32(1) {
		goto L83
	} else {
		goto L84
	}
L17:
	;
	if v64 != 0 {
		goto L13
	} else {
		goto L18
	}
L18:
	;
	goto L19
L19:
	;
	v68 = F_my_malloc(m, int32(896), int32(4120))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v68 == int32(0) {
		goto L13
	} else {
		goto L24
	}
L21:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L16
	} else {
		goto L23
	}
L22:
	;
	goto L20
L23:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L24:
	;
	goto L25
L25:
	;
	v78 = F__ZN18Prepared_statementC2EP3THD(m, v68, l0)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 288, 4))) = v93 | int32(2)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4372, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 44, 4))) = v97
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 20, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4368, 4)))
	v101 = F_memdup_root(m, v99, v100, v97)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L16
	} else {
		goto L34
	}
L27:
	;
	v80 = int32(m.ExcTag)
	v81 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	goto L29
L28:
	;
	goto L26
L29:
	;
	F_my_free(m, v68)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	{
		m.ExcTag = uint32(v80)
		m.ExcVals[0] = uint64(v81)
		m.ExcPending = 1
	}
	goto L16
L31:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L16
	} else {
		goto L33
	}
L32:
	;
	goto L30
L33:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 40, 4))) = v101
	if v101 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	goto L38
L36:
	;
	goto L37
L37:
	;
	v111 = l0 + int32(5272)
	v112 = F__ZN13Statement_map6insertEP3THDP9Statement(m, v111, v78)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L16
	} else {
		goto L42
	}
L38:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 4)))
	m.T0[v107].(func(*base.Module, int32))(m, v78)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	goto L13
L40:
	;
	goto L16
L41:
	;
	goto L39
L42:
	;
	if v112 != 0 {
		goto L13
	} else {
		goto L43
	}
L43:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = l0 + int32(188)
	v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
	v120 = l0 + int32(184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v120
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 184, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = int32(16008128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v114
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v118
	goto L44
L44:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 296, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 300, 4)))
	v130 = F__ZN18Prepared_statement7prepareEPKcj(m, v78, v128, v129)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	goto L15
L46:
	;
	v214 = int32(m.ExcTag)
	v215 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	if v219 != 0 {
		goto L77
	} else {
		goto L78
	}
L47:
	;
	v133 = l0 + int32(5216)
	v134 = F___pthread_mutex_lock(m, v133)
	mBase = m.M
	v136 = l0 - int32(-64)
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 312, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 8, 4))) = v137
	v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 304, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 8))) = v139
	v141 = F___pthread_mutex_unlock(m, v133)
	mBase = m.M
	if v130 != 0 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	v194 = l0 + int32(188)
	if v192 == v194 {
		goto L70
	} else {
		goto L71
	}
L49:
	;
	F__ZN13Statement_map5eraseEP9Statement(m, v111, v78)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L46
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10064, 8))) = int64(0)
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
	if v147 != 0 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	goto L48
L53:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 564, 1))))
	if v148 != 0 {
		goto L48
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v149 = int64(0)
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 556, 4)))
	switch v153 - int32(3) {
	case 0:
		goto L61
	default:
		goto L60
	case 2, 3:
		goto L58
	}
L56:
	;
	goto L55
L57:
	;
	goto L48
L58:
	;
	goto L57
L59:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 544, 8))) = v149
	goto L66
L60:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 688, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 552, 4))) = v165
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 536, 8))) = v149
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 564, 1))))
	if v170 != 0 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 688, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 60, 4)))
	v158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 536, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 536, 8))) = v158 + v149
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 552, 4))) = v157 + v161
	goto L59
L62:
	;
	v171 = int32(3)
	goto L64
L63:
	;
	v171 = int32(1)
	goto L64
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 556, 4))) = v171
	if v170 == int32(0) {
		goto L59
	} else {
		goto L65
	}
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 560, 4))) = int32(3)
	goto L59
L66:
	;
	v182 = F_strmake(m, v146+int32(18), int32(8680740), int32(511))
	mBase = m.M
	goto L57
L69:
	;
	goto L45
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = v194
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4))) = v120
	goto L69
L71:
	;
	if v192 == int32(0) {
		goto L70
	} else {
		goto L72
	}
L72:
	;
	v199 = v192
	goto L73
L73:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 12, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v202
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 8, 4)))
	if v204 == v194 {
		goto L70
	} else {
		goto L75
	}
L74:
	;
	goto L70
L75:
	;
	if v204 != 0 {
		v199 = v204
		goto L73
	} else {
		goto L76
	}
L76:
	;
	goto L74
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4))) = v218
	goto L79
L78:
	;
	goto L79
L79:
	;
	if v218 != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4))) = v221
	goto L82
L81:
	;
	goto L82
L82:
	;
	{
		m.ExcTag = uint32(v214)
		m.ExcVals[0] = uint64(v215)
		m.ExcPending = 1
	}
	goto L16
L83:
	;
	v239 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 1))) = uint8(v239)
	goto L86
L84:
	;
	goto L85
L85:
	;
	{
		m.ExcTag = uint32(v232)
		m.ExcVals[0] = uint64(v233)
		m.ExcPending = 1
	}
	goto L2
L86:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	F_my_free(m, v241)
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	goto L85
L88:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L2
	} else {
		goto L90
	}
L89:
	;
	goto L87
L90:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v256))), 4, 4))) = v12
	goto L13
L92:
	;
	v271 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 1))) = uint8(v271)
	goto L93
L93:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	F_my_free(m, v273)
	mBase = m.M
	v275 = m.ExcPending
	if v275 != 0 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	goto L1
L95:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L2
	} else {
		goto L97
	}
L96:
	;
	goto L94
L97:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z22row_merge_file_destroyP12merge_file_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v17 int32
	_ = v17
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v3 != int32(-1) {
		v7 = F_my_close(m, v3, int32(16))
		mBase = m.M
		v8 = m.ExcPending
		if v8 != 0 {
			return
		} else {
			if v7 == int32(-1) {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8818478), int32(8705226), int32(4467))
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(-1)
				return
			}
		}
	} else {
		return
	}
}
func F__Z22trx_undo_report_renameP5trx_tPK12dict_table_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v87 int32
	_ = v87
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int64
	_ = v125
	var v130 int64
	_ = v130
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v183 int32
	_ = v183
	var v190 int32
	_ = v190
	var v197 int32
	_ = v197
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v214 int32
	_ = v214
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v231 int32
	_ = v231
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v250 int32
	_ = v250
	var v257 int32
	_ = v257
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v275 int32
	_ = v275
	var v283 int32
	_ = v283
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v300 int32
	_ = v300
	var v307 int32
	_ = v307
	var v313 int32
	_ = v313
	var v321 int32
	_ = v321
	var v328 int32
	_ = v328
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int64
	_ = v341
	var v346 int64
	_ = v346
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v364 int32
	_ = v364
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v380 int32
	_ = v380
	var v386 int32
	_ = v386
	var v392 int32
	_ = v392
	var v399 int32
	_ = v399
	var v406 int32
	_ = v406
	var v413 int32
	_ = v413
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v430 int32
	_ = v430
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v447 int32
	_ = v447
	var v453 int32
	_ = v453
	var v459 int32
	_ = v459
	var v466 int32
	_ = v466
	var v473 int32
	_ = v473
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v491 int32
	_ = v491
	var v499 int32
	_ = v499
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v516 int32
	_ = v516
	var v523 int32
	_ = v523
	var v529 int32
	_ = v529
	var v537 int32
	_ = v537
	var v544 int32
	_ = v544
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v571 int32
	_ = v571
	var v578 int64
	_ = v578
	var v581 int64
	_ = v581
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v592 int32
	_ = v592
	var v597 int32
	_ = v597
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v604 int32
	_ = v604
	var v608 int32
	_ = v608
	var v620 int32
	_ = v620
	var v624 int64
	_ = v624
	var v625 int32
	_ = v625
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v636 int32
	_ = v636
	var v639 int32
	_ = v639
	var v652 int32
	_ = v652
	var v657 int64
	_ = v657
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v668 int32
	_ = v668
	var v671 int32
	_ = v671
	var v674 int32
	_ = v674
	var v676 int32
	_ = v676
	var v682 int32
	_ = v682
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v693 int32
	_ = v693
	var v696 int32
	_ = v696
	var v706 int32
	_ = v706
	var v708 int64
	_ = v708
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v740 int32
	_ = v740
	var v743 int32
	_ = v743
	var v747 int32
	_ = v747
	var v749 int32
	_ = v749
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v771 int32
	_ = v771
	var v787 int32
	_ = v787
	var v788 int64
	_ = v788
	var v794 int32
	_ = v794
	var v796 int32
	_ = v796
	var v798 int32
	_ = v798
	v16 = m.G0
	v18 = v16 - int32(736)
	m.G0 = v18
	goto L1
L1:
	;
	goto L4
L2:
	;
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	F__ZN5mtr_tD2Ev(m, v21)
	mBase = m.M
	v798 = m.ExcPending
	if v798 != 0 {
		goto L141
	} else {
		goto L143
	}
L3:
	;
	v787 = int32(m.ExcTag)
	v788 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	F__ZN5mtr_tD2Ev(m, v21)
	mBase = m.M
	v794 = m.ExcPending
	if v794 != 0 {
		goto L141
	} else {
		goto L142
	}
L4:
	;
	v21 = v18 + int32(16)
	v22 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 688, 4))) = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 160, 4))) = v22
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = l0
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4))) = v18 + int32(48)
	v36 = v18 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 176, 4))) = v36
	v39 = v18 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 168, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 164, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 172, 4))) = v36
	goto L7
L5:
	;
	v43 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 688, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 160, 4))) = v43
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 2))) = uint16(v43)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v43
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 712, 4))) = v43
	v60 = v18 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 176, 4))) = v60
	v63 = v18 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 168, 4))) = v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 164, 4))) = v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 172, 4))) = v60
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 6, 1))))
	v69 = v67 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 6, 1))) = uint8(v69)
	goto L8
L7:
	;
	goto L5
L8:
	;
	v73 = F__Z15trx_undo_assignP5mtr_tP7dberr_t(m, v21, v18+int32(12))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L3
	} else {
		goto L10
	}
L9:
	;
	F__ZN5mtr_t6commitEv(m, v21)
	mBase = m.M
	v771 = m.ExcPending
	if v771 != 0 {
		goto L3
	} else {
		goto L140
	}
L10:
	;
	if v73 == int32(0) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v78 = v18 + int32(176)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1532, 4)))
	v87 = v73
	goto L12
L12:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 168, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 42, 2))))
	v100 = int32(8)
	v104 = v99<<(uint(v100)%32) | int32(base.Ui32(v99)>>(uint(v100)%32))
	v107 = v95 + v104&int32(65535)
	v110 = v95 + v97 - v107 - int32(18)
	v111 = int32(0)
	if v111 < v110 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L9
L14:
	;
	F__ZN5mtr_t6commitEv(m, v21)
	mBase = m.M
	v722 = m.ExcPending
	if v722 != 0 {
		goto L3
	} else {
		goto L136
	}
L15:
	;
	v114 = v110
	goto L17
L16:
	;
	v114 = v111
	goto L17
L17:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v116 = F_strlen(m, v115)
	mBase = m.M
	if base.Ui32(v114) < base.Ui32(v116+int32(27)) {
		goto L14
	} else {
		goto L18
	}
L18:
	;
	v120 = int32(9)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 2, 1))) = uint8(v120)
	v123 = v107 + int32(3)
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1512, 8)))
	v130 = int64(base.Ui64(v125) >> (uint(int64(32)) % 64))
	if v130 == int64(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v340 = v339 + v123
	v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v346 = int64(base.Ui64(v341) >> (uint(int64(32)) % 64))
	if v346 == int64(0) {
		goto L61
	} else {
		goto L62
	}
L20:
	;
	if base.Ui64(v125) <= base.Ui64(int64(127)) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	goto L22
L22:
	;
	v197 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))) = uint8(v197)
	if base.Ui64(v125) <= base.Ui64(int64(549755813887)) {
		goto L36
	} else {
		goto L37
	}
L23:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))) = uint8(v125)
	v339 = int32(1)
	goto L19
L24:
	;
	goto L25
L25:
	;
	v137 = base.I32_wrap_i64(v125)
	if base.Ui64(v125) <= base.Ui64(int64(16383)) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v140 = int32(8)
	v148 = v137<<(uint(v140)%32) | int32(base.Ui32((v137|int32(32768))&int32(65280))>>(uint(v140)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 2))) = uint16(v148)
	v339 = int32(2)
	goto L19
L27:
	;
	goto L28
L28:
	;
	if base.Ui64(v125) <= base.Ui64(int64(2097151)) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 2, 1))) = uint8(v125)
	v154 = int32(65280)
	v156 = int32(8)
	v164 = v137&v154 | int32(base.Ui32((int32(base.Ui32(v137)>>(uint(v156)%32))|int32(49152))&v154)>>(uint(v156)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 2))) = uint16(v164)
	v339 = int32(3)
	goto L19
L30:
	;
	goto L31
L31:
	;
	if base.Ui64(v125) <= base.Ui64(int64(268435455)) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v170 = v137 | int32(-536870912)
	v176 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4))) = int32(base.Ui32((v170^base.I32_rotr(v170, int32(16)))&int32(-16711936))>>(uint(v176)%32)) ^ base.I32_rotr(v170, v176)
	v339 = int32(4)
	goto L19
L33:
	;
	goto L34
L34:
	;
	v183 = int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))) = uint8(v183)
	v190 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 1, 4))) = int32(base.Ui32((v137^base.I32_rotr(v137, int32(16)))&int32(-16711936))>>(uint(v190)%32)) ^ base.I32_rotr(v137, v190)
	v339 = int32(5)
	goto L19
L35:
	;
	v266 = v265 + v123
	v267 = base.I32_wrap_i64(v125)
	if base.Ui32(v267) <= base.Ui32(int32(127)) {
		goto L48
	} else {
		goto L49
	}
L36:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 1, 1))) = uint8(v130)
	v265 = int32(2)
	goto L35
L37:
	;
	goto L38
L38:
	;
	v203 = base.I32_wrap_i64(v130)
	if base.Ui64(v125) <= base.Ui64(int64(70368744177663)) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v206 = int32(8)
	v214 = v203<<(uint(v206)%32) | int32(base.Ui32((v203|int32(32768))&int32(65280))>>(uint(v206)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 1, 2))) = uint16(v214)
	v265 = int32(3)
	goto L35
L40:
	;
	goto L41
L41:
	;
	if base.Ui64(v125) <= base.Ui64(int64(9007199254740991)) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 3, 1))) = uint8(v130)
	v222 = base.I32_wrap_i64(int64(base.Ui64(v125) >> (uint(int64(40)) % 64)))
	v223 = int32(8)
	v231 = v222<<(uint(v223)%32) | int32(base.Ui32((v222|int32(49152))&int32(65280))>>(uint(v223)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 1, 2))) = uint16(v231)
	v265 = int32(4)
	goto L35
L43:
	;
	goto L44
L44:
	;
	if base.Ui64(v125) <= base.Ui64(int64(1152921504606846975)) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v237 = v203 | int32(-536870912)
	v243 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 1, 4))) = int32(base.Ui32((v237^base.I32_rotr(v237, int32(16)))&int32(-16711936))>>(uint(v243)%32)) ^ base.I32_rotr(v237, v243)
	v265 = int32(5)
	goto L35
L46:
	;
	goto L47
L47:
	;
	v250 = int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 1, 1))) = uint8(v250)
	v257 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 2, 4))) = int32(base.Ui32((v203^base.I32_rotr(v203, int32(16)))&int32(-16711936))>>(uint(v257)%32)) ^ base.I32_rotr(v203, v257)
	v265 = int32(6)
	goto L35
L48:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))) = uint8(v125)
	v339 = v265 + int32(1)
	goto L19
L49:
	;
	goto L50
L50:
	;
	if base.Ui32(v267) <= base.Ui32(int32(16383)) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v275 = int32(8)
	v283 = v267<<(uint(v275)%32) | int32(base.Ui32((v267|int32(32768))&int32(65280))>>(uint(v275)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 2))) = uint16(v283)
	v339 = v265 + int32(2)
	goto L19
L52:
	;
	goto L53
L53:
	;
	if base.Ui32(v267) <= base.Ui32(int32(2097151)) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 2, 1))) = uint8(v125)
	v290 = int32(65280)
	v292 = int32(8)
	v300 = v267&v290 | int32(base.Ui32((int32(base.Ui32(v267)>>(uint(v292)%32))|int32(49152))&v290)>>(uint(v292)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 2))) = uint16(v300)
	v339 = v265 + int32(3)
	goto L19
L55:
	;
	goto L56
L56:
	;
	if base.Ui32(v267) <= base.Ui32(int32(268435455)) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v307 = v267 | int32(-536870912)
	v313 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4))) = int32(base.Ui32((v307^base.I32_rotr(v307, int32(16)))&int32(-16711936))>>(uint(v313)%32)) ^ base.I32_rotr(v307, v313)
	v339 = v265 + int32(4)
	goto L19
L58:
	;
	goto L59
L59:
	;
	v321 = int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))) = uint8(v321)
	v328 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 1, 4))) = int32(base.Ui32((v267^base.I32_rotr(v267, int32(16)))&int32(-16711936))>>(uint(v328)%32)) ^ base.I32_rotr(v267, v328)
	v339 = v265 + int32(5)
	goto L19
L60:
	;
	v556 = v555 + v340
	if v116 != 0 {
		goto L101
	} else {
		goto L102
	}
L61:
	;
	if base.Ui64(v341) <= base.Ui64(int64(127)) {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	goto L63
L63:
	;
	v413 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))) = uint8(v413)
	if base.Ui64(v341) <= base.Ui64(int64(549755813887)) {
		goto L77
	} else {
		goto L78
	}
L64:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))) = uint8(v341)
	v555 = int32(1)
	goto L60
L65:
	;
	goto L66
L66:
	;
	v353 = base.I32_wrap_i64(v341)
	if base.Ui64(v341) <= base.Ui64(int64(16383)) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v356 = int32(8)
	v364 = v353<<(uint(v356)%32) | int32(base.Ui32((v353|int32(32768))&int32(65280))>>(uint(v356)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 2))) = uint16(v364)
	v555 = int32(2)
	goto L60
L68:
	;
	goto L69
L69:
	;
	if base.Ui64(v341) <= base.Ui64(int64(2097151)) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 2, 1))) = uint8(v341)
	v370 = int32(65280)
	v372 = int32(8)
	v380 = v353&v370 | int32(base.Ui32((int32(base.Ui32(v353)>>(uint(v372)%32))|int32(49152))&v370)>>(uint(v372)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 2))) = uint16(v380)
	v555 = int32(3)
	goto L60
L71:
	;
	goto L72
L72:
	;
	if base.Ui64(v341) <= base.Ui64(int64(268435455)) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v386 = v353 | int32(-536870912)
	v392 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 4))) = int32(base.Ui32((v386^base.I32_rotr(v386, int32(16)))&int32(-16711936))>>(uint(v392)%32)) ^ base.I32_rotr(v386, v392)
	v555 = int32(4)
	goto L60
L74:
	;
	goto L75
L75:
	;
	v399 = int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))) = uint8(v399)
	v406 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 1, 4))) = int32(base.Ui32((v353^base.I32_rotr(v353, int32(16)))&int32(-16711936))>>(uint(v406)%32)) ^ base.I32_rotr(v353, v406)
	v555 = int32(5)
	goto L60
L76:
	;
	v482 = v481 + v340
	v483 = base.I32_wrap_i64(v341)
	if base.Ui32(v483) <= base.Ui32(int32(127)) {
		goto L89
	} else {
		goto L90
	}
L77:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 1, 1))) = uint8(v346)
	v481 = int32(2)
	goto L76
L78:
	;
	goto L79
L79:
	;
	v419 = base.I32_wrap_i64(v346)
	if base.Ui64(v341) <= base.Ui64(int64(70368744177663)) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v422 = int32(8)
	v430 = v419<<(uint(v422)%32) | int32(base.Ui32((v419|int32(32768))&int32(65280))>>(uint(v422)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 1, 2))) = uint16(v430)
	v481 = int32(3)
	goto L76
L81:
	;
	goto L82
L82:
	;
	if base.Ui64(v341) <= base.Ui64(int64(9007199254740991)) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 3, 1))) = uint8(v346)
	v438 = base.I32_wrap_i64(int64(base.Ui64(v341) >> (uint(int64(40)) % 64)))
	v439 = int32(8)
	v447 = v438<<(uint(v439)%32) | int32(base.Ui32((v438|int32(49152))&int32(65280))>>(uint(v439)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 1, 2))) = uint16(v447)
	v481 = int32(4)
	goto L76
L84:
	;
	goto L85
L85:
	;
	if base.Ui64(v341) <= base.Ui64(int64(1152921504606846975)) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v453 = v419 | int32(-536870912)
	v459 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 1, 4))) = int32(base.Ui32((v453^base.I32_rotr(v453, int32(16)))&int32(-16711936))>>(uint(v459)%32)) ^ base.I32_rotr(v453, v459)
	v481 = int32(5)
	goto L76
L87:
	;
	goto L88
L88:
	;
	v466 = int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 1, 1))) = uint8(v466)
	v473 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 2, 4))) = int32(base.Ui32((v419^base.I32_rotr(v419, int32(16)))&int32(-16711936))>>(uint(v473)%32)) ^ base.I32_rotr(v419, v473)
	v481 = int32(6)
	goto L76
L89:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 0, 1))) = uint8(v341)
	v555 = v481 + int32(1)
	goto L60
L90:
	;
	goto L91
L91:
	;
	if base.Ui32(v483) <= base.Ui32(int32(16383)) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v491 = int32(8)
	v499 = v483<<(uint(v491)%32) | int32(base.Ui32((v483|int32(32768))&int32(65280))>>(uint(v491)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 0, 2))) = uint16(v499)
	v555 = v481 + int32(2)
	goto L60
L93:
	;
	goto L94
L94:
	;
	if base.Ui32(v483) <= base.Ui32(int32(2097151)) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 2, 1))) = uint8(v341)
	v506 = int32(65280)
	v508 = int32(8)
	v516 = v483&v506 | int32(base.Ui32((int32(base.Ui32(v483)>>(uint(v508)%32))|int32(49152))&v506)>>(uint(v508)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 0, 2))) = uint16(v516)
	v555 = v481 + int32(3)
	goto L60
L96:
	;
	goto L97
L97:
	;
	if base.Ui32(v483) <= base.Ui32(int32(268435455)) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v523 = v483 | int32(-536870912)
	v529 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 0, 4))) = int32(base.Ui32((v523^base.I32_rotr(v523, int32(16)))&int32(-16711936))>>(uint(v529)%32)) ^ base.I32_rotr(v523, v529)
	v555 = v481 + int32(4)
	goto L60
L99:
	;
	goto L100
L100:
	;
	v537 = int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 0, 1))) = uint8(v537)
	v544 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 1, 4))) = int32(base.Ui32((v483^base.I32_rotr(v483, int32(16)))&int32(-16711936))>>(uint(v544)%32)) ^ base.I32_rotr(v483, v544)
	v555 = v481 + int32(5)
	goto L60
L101:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	base.MemoryCopy(m, v556, v557, v116)
	goto L103
L102:
	;
	goto L103
L103:
	;
	v559 = v556 + v116
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 2))) = uint16(v99)
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 168, 4)))
	v564 = v559 - v561 + int32(2)
	v565 = int32(8)
	v571 = v564<<(uint(v565)%32) | int32(base.Ui32(v564&int32(65280))>>(uint(v565)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 42, 2))) = uint16(v571)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 2))) = uint16(v571)
	v578 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v578) {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	v652 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 6, 1))))
	if v652&int32(1) == int32(0) {
		goto L122
	} else {
		goto L123
	}
L105:
	;
	v581 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v87, int32(16), 8))), uint64(v581))
	goto L104
L106:
	;
	goto L107
L107:
	;
	v584 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 6, 1))))
	v586 = v584 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 6, 1))) = uint8(v586)
	if v584&int32(3) == int32(1) {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	goto L104
L109:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 4)))
	if v592 == int32(0) {
		goto L108
	} else {
		goto L110
	}
L110:
	;
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4)))
	v600 = v597
	v601 = v592 << (uint(int32(3)) % 32)
	goto L111
L111:
	;
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 0, 4)))
	if v604 != v87 {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	goto L108
L113:
	;
	v636 = int32(8)
	v639 = v601 - v636
	if v639 != 0 {
		v600 = v600 + v636
		v601 = v639
		goto L111
	} else {
		goto L121
	}
L114:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600+int32(4))), 0, 4)))
	if v608&int32(6) == int32(0) {
		goto L113
	} else {
		goto L115
	}
L115:
	;
	if v608&int32(16) != 0 {
		goto L108
	} else {
		goto L116
	}
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600+int32(4))), 0, 4))) = v608 | int32(16)
	v620 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 6, 1))))
	if v620&int32(8) != 0 {
		goto L108
	} else {
		goto L117
	}
L117:
	;
	v624 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v87, int32(16), 8)))))
	v625 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 6, 1))))
	if base.Ui64(v624) < base.Ui64(int64(2)) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v632 = int32(8)
	goto L120
L119:
	;
	v632 = int32(0)
	goto L120
L120:
	;
	v633 = v625&int32(247) | v632
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 6, 1))) = uint8(v633)
	goto L104
L121:
	;
	goto L112
L122:
	;
	v657 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 8)))
	v658 = v559 - v107
	v660 = v658 - int32(1)
	v663 = F__ZN5mtr_t9log_writeILh32EEEPh9page_id_tPK10buf_page_tmbm(m, v21, v657, v87, v660, base.B2i32(base.Ui32(v660) < base.Ui32(int32(491))))
	mBase = m.M
	v664 = m.ExcPending
	if v664 != 0 {
		goto L3
	} else {
		goto L125
	}
L123:
	;
	goto L124
L124:
	;
	if v99 == int32(0) {
		goto L14
	} else {
		goto L135
	}
L125:
	;
	v665 = int32(2)
	v666 = v658 - v665
	v668 = v107 + v665
	if base.Ui32(v660) <= base.Ui32(int32(490)) {
		goto L127
	} else {
		goto L128
	}
L126:
	;
	v696 = int32(24)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 2))) = uint16(v696)
	goto L124
L127:
	;
	v671 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 0, 1))) = uint8(v671)
	v674 = v663 + int32(1)
	if v666 != 0 {
		goto L130
	} else {
		goto L131
	}
L128:
	;
	goto L129
L129:
	;
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v682)), 516, 4))) = v663 - v682 - int32(8)
	v688 = F__ZN9mtr_buf_t4pushIPhEET_j(m, v78, int32(1))
	mBase = m.M
	v689 = m.ExcPending
	if v689 != 0 {
		goto L3
	} else {
		goto L133
	}
L130:
	;
	base.MemoryCopy(m, v674, v668, v666)
	goto L132
L131:
	;
	goto L132
L132:
	;
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 516, 4))) = v666 + v674 - v676 - int32(8)
	goto L126
L133:
	;
	v690 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 0, 1))) = uint8(v690)
	F__ZN9mtr_buf_t4pushEPKhj(m, v78, v668, v666)
	mBase = m.M
	v693 = m.ExcPending
	if v693 != 0 {
		goto L3
	} else {
		goto L134
	}
L134:
	;
	goto L126
L135:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 184, 2))) = uint16(v104)
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 180, 4))) = v706
	v708 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1512, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1512, 8))) = v708 + int64(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 200, 4))) = v87
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 192, 8))) = v708
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = int32(0)
	goto L9
L136:
	;
	v723 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 688, 4))) = v723
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 160, 4))) = v723
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 2))) = uint16(v723)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v723
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4))) = v723
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 712, 4))) = v723
	v740 = v18 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 176, 4))) = v740
	v743 = v18 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 168, 4))) = v743
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 164, 4))) = v743
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 172, 4))) = v740
	v747 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 6, 1))))
	v749 = v747 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 6, 1))) = uint8(v749)
	goto L137
L137:
	;
	v753 = F__Z17trx_undo_add_pageP10trx_undo_tP5mtr_tP7dberr_t(m, v79, v21, v18+int32(12))
	mBase = m.M
	v754 = m.ExcPending
	if v754 != 0 {
		goto L3
	} else {
		goto L138
	}
L138:
	;
	if v753 != 0 {
		v87 = v753
		goto L12
	} else {
		goto L139
	}
L139:
	;
	goto L13
L140:
	;
	goto L2
L141:
	;
	return int32(0)
L142:
	;
	{
		m.ExcTag = uint32(v787)
		m.ExcVals[0] = uint64(v788)
		m.ExcPending = 1
	}
	goto L141
L143:
	;
	m.G0 = v18 + int32(736)
	return v796
}

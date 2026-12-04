package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_OBJ_obj2txt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v234 int32
	_ = v234
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v334 int32
	_ = v334
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v461 int32
	_ = v461
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v480 int32
	_ = v480
	var v484 int32
	_ = v484
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v512 int32
	_ = v512
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v524 int32
	_ = v524
	var v536 int32
	_ = v536
	var v539 int32
	_ = v539
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v552 int32
	_ = v552
	var v555 int32
	_ = v555
	var v574 int32
	_ = v574
	var v592 int32
	_ = v592
	var v595 int32
	_ = v595
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v612 int32
	_ = v612
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v636 int32
	_ = v636
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v669 int32
	_ = v669
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v702 int32
	_ = v702
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v735 int32
	_ = v735
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v768 int32
	_ = v768
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v801 int32
	_ = v801
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v833 int32
	_ = v833
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v851 int32
	_ = v851
	var v853 int32
	_ = v853
	var v855 int32
	_ = v855
	var v857 int32
	_ = v857
	var v861 int32
	_ = v861
	var v868 int32
	_ = v868
	var v871 int32
	_ = v871
	var v877 int32
	_ = v877
	v5 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	if l0 == v5 {
		v877 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return v877
L2:
	;
	if l1 < int32(2) {
		v877 = v5
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v877 = v5
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l3 == int32(1) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v20 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v24 = v10 + int32(8)
	v26 = v10 + int32(7)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4)))
	v30 = int32(-173)
	if v22 == v20 {
		v48 = v30
		goto L9
	} else {
		goto L10
	}
L6:
	;
	goto L7
L7:
	;
	v278 = F_wolfSSL_OBJ_obj2nid(m, l2)
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L58
	} else {
		goto L63
	}
L8:
	;
	if v48 != 0 {
		v877 = v5
		goto L1
	} else {
		goto L14
	}
L9:
	;
	goto L8
L10:
	;
	if v24 == int32(0) {
		v48 = v30
		goto L9
	} else {
		goto L11
	}
L11:
	;
	if v26 == int32(0) {
		v48 = v30
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v40 = v38 + int32(1)
	if base.Ui32(v27) < base.Ui32(v40) {
		v48 = int32(-132)
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v38)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v43)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v40
	v48 = int32(0)
	goto L9
L14:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 7, 1))))
	if v50 != int32(6) {
		v877 = v5
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v53 = int32(-140)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v56 = v10 + int32(8)
	v58 = v10 + int32(12)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4)))
	v60 = int32(0)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = v60
	v71 = int32(-132)
	v73 = v68 + int32(1)
	if base.Ui32(v59) < base.Ui32(v73) {
		v234 = v71
		goto L17
	} else {
		goto L18
	}
L16:
	;
	if v252 < int32(0) {
		v877 = v53
		goto L1
	} else {
		goto L53
	}
L17:
	;
	v252 = v234
	goto L16
L18:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v68)), 0, 1))))
	v77 = base.I32_extend8_s(v76)
	if int32(0) <= v77 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	if base.Ui32(v59) < base.Ui32(v212+v215) {
		v234 = int32(-132)
		goto L17
	} else {
		goto L49
	}
L20:
	;
	v212 = v76
	v215 = v73
	goto L19
L21:
	;
	goto L22
L22:
	;
	v81 = v76 & int32(127)
	if v77 != int32(-128) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	v204 = int32(-140)
	if v196 < int32(0) {
		v234 = v204
		goto L17
	} else {
		goto L47
	}
L24:
	;
	v105 = int32(3)
	v106 = v76 & v105
	if base.Ui32(v105) <= base.Ui32(v81-int32(1)) {
		goto L37
	} else {
		goto L38
	}
L25:
	;
	v101 = v68 + int32(2)
	if base.Ui32(v59) < base.Ui32(v101) {
		v234 = v71
		goto L17
	} else {
		goto L35
	}
L26:
	;
	if v81 == int32(1) {
		goto L25
	} else {
		goto L29
	}
L27:
	;
	v95 = v60
	goto L28
L28:
	;
	v96 = v73 + v81
	if base.Ui32(v59) < base.Ui32(v96) {
		v234 = v71
		goto L17
	} else {
		goto L33
	}
L29:
	;
	if base.Ui32(int32(4)) < base.Ui32(v81) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v252 = int32(-140)
	goto L16
L31:
	;
	goto L32
L32:
	;
	v95 = int32(1) << (uint(v81<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L28
L33:
	;
	if v81 != 0 {
		v103 = v95
		v104 = v96
		goto L24
	} else {
		goto L34
	}
L34:
	;
	v196 = int32(0)
	v199 = v73
	v202 = v95
	goto L23
L35:
	;
	v103 = int32(128)
	v104 = v101
	goto L24
L36:
	;
	v196 = v184
	v199 = v104
	v202 = v103
	goto L23
L37:
	;
	v113 = v76 & int32(124)
	v116 = v68 + v113 + int32(1)
	v121 = v113
	goto L40
L38:
	;
	v151 = int32(0)
	v154 = v73
	goto L39
L39:
	;
	v164 = v151
	v165 = v54 + v154
	v166 = v106
	goto L44
L40:
	;
	v130 = v121 - int32(4)
	if v130 != 0 {
		v121 = v130
		goto L40
	} else {
		goto L42
	}
L41:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v116-int32(4))), 0, 4)))
	v140 = int32(8)
	v144 = int32(base.Ui32((v134^base.I32_rotr(v134, int32(16)))&int32(-16711936))>>(uint(v140)%32)) ^ base.I32_rotr(v134, v140)
	if v106 == int32(0) {
		v184 = v144
		goto L36
	} else {
		goto L43
	}
L42:
	;
	goto L41
L43:
	;
	v151 = v144
	v154 = v116
	goto L39
L44:
	;
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 1))))
	v175 = v172 | v164<<(uint(int32(8))%32)
	v176 = int32(1)
	v179 = v166 - v176
	if v179 != 0 {
		v164 = v175
		v165 = v165 + v176
		v166 = v179
		goto L44
	} else {
		goto L46
	}
L45:
	;
	v184 = v175
	goto L36
L46:
	;
	goto L45
L47:
	;
	if base.Ui32(v196) < base.Ui32(v202) {
		v234 = v204
		goto L17
	} else {
		goto L48
	}
L48:
	;
	v212 = v196
	v215 = v199
	goto L19
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v215
	if v212 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v252 = int32(0)
	goto L16
L51:
	;
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = v212
	v234 = v212
	goto L17
L53:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	if v255 < int32(0) {
		v877 = v53
		goto L1
	} else {
		goto L54
	}
L54:
	;
	v258 = int32(64)
	if base.Ui32(v258) <= base.Ui32(l1) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v263 = v258
	goto L57
L56:
	;
	v263 = l1 - int32(1)
	goto L57
L57:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	v267 = F_DecodePolicyOID(m, l0, v263, v264+v265, v255)
	mBase = m.M
	v270 = m.ExcPending
	if v270 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	return int32(0)
L59:
	;
	if v267 <= int32(0) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v877 = int32(0)
	goto L1
L61:
	;
	goto L62
L62:
	;
	v275 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v267)), 0, 1))) = uint8(v275)
	v877 = v267
	goto L1
L63:
	;
	v284 = int32(-2160)
	goto L70
L64:
	;
	v871 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v868)), 0, 1))) = uint8(v871)
	v877 = v868
	goto L1
L65:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 4)))
	if base.Ui32(int32(6)) < base.Ui32(v334) {
		goto L85
	} else {
		goto L86
	}
L66:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 16, 4)))
	if v316 == int32(0) {
		goto L65
	} else {
		goto L79
	}
L67:
	;
	v315 = v284 + int32(18531552)
	goto L66
L68:
	;
	v315 = v284 + int32(18531572)
	goto L66
L69:
	;
	v315 = v284 + int32(18531592)
	goto L66
L70:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284+int32(18531552))), 0, 4)))
	if v289 == v278 {
		goto L67
	} else {
		goto L72
	}
L71:
	;
	v315 = v284 + int32(18531612)
	goto L66
L72:
	;
	if v284 == int32(0) {
		goto L65
	} else {
		goto L73
	}
L73:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284+int32(18531572))), 0, 4)))
	if v295 == v278 {
		goto L68
	} else {
		goto L74
	}
L74:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284+int32(18531592))), 0, 4)))
	if v299 == v278 {
		goto L69
	} else {
		goto L75
	}
L75:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284+int32(18531612))), 0, 4)))
	if v278 != v303 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v284 = v284 + int32(80)
	goto L70
L77:
	;
	goto L78
L78:
	;
	goto L71
L79:
	;
	v319 = F_strlen(m, v316)
	mBase = m.M
	v320 = int32(1)
	v321 = l1 - v320
	if base.Ui32(v319+v320) < base.Ui32(v321) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v325 = v319
	goto L82
L81:
	;
	v325 = v321
	goto L82
L82:
	;
	if v325 == int32(0) {
		goto L65
	} else {
		goto L83
	}
L83:
	;
	if v325 == int32(0) {
		v868 = v325
		goto L64
	} else {
		goto L84
	}
L84:
	;
	base.MemoryCopy(m, l0, v316, v325)
	v868 = v325
	goto L64
L85:
	;
	v360 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v360
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v365 = v10 + int32(8)
	v367 = v10 + int32(7)
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4)))
	v371 = int32(-173)
	if v363 == v360 {
		v389 = v371
		goto L93
	} else {
		goto L94
	}
L86:
	;
	if int32(1)<<(uint(v334)%32)&int32(70) == int32(0) {
		goto L85
	} else {
		goto L87
	}
L87:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v346 = F_strlen(m, v345)
	mBase = m.M
	if base.Ui32(l1) <= base.Ui32(v346) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v348 = int32(-1)
	goto L90
L89:
	;
	v348 = int32(0)
	goto L90
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v348
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	v356 = v350&l1 | v346&(v352^int32(-1))
	if v356 == int32(0) {
		v868 = v346
		goto L64
	} else {
		goto L91
	}
L91:
	;
	base.MemoryCopy(m, l0, v345, v356)
	v868 = v346
	goto L64
L92:
	;
	if v389 != 0 {
		v868 = v360
		goto L64
	} else {
		goto L98
	}
L93:
	;
	goto L92
L94:
	;
	if v365 == int32(0) {
		v389 = v371
		goto L93
	} else {
		goto L95
	}
L95:
	;
	if v367 == int32(0) {
		v389 = v371
		goto L93
	} else {
		goto L96
	}
L96:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 4)))
	v381 = v379 + int32(1)
	if base.Ui32(v368) < base.Ui32(v381) {
		v389 = int32(-132)
		goto L93
	} else {
		goto L97
	}
L97:
	;
	v384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363+v379)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 1))) = uint8(v384)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 4))) = v381
	v389 = int32(0)
	goto L93
L98:
	;
	v391 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 7, 1))))
	if v391 != int32(6) {
		v868 = v360
		goto L64
	} else {
		goto L99
	}
L99:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v396 = v10 + int32(8)
	v398 = v10 + int32(12)
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4)))
	v400 = int32(0)
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 4))) = v400
	v411 = int32(-132)
	v413 = v408 + int32(1)
	if base.Ui32(v399) < base.Ui32(v413) {
		v574 = v411
		goto L101
	} else {
		goto L102
	}
L100:
	;
	if v592 < int32(0) {
		v868 = v360
		goto L64
	} else {
		goto L137
	}
L101:
	;
	v592 = v574
	goto L100
L102:
	;
	v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394+v408)), 0, 1))))
	v417 = base.I32_extend8_s(v416)
	if int32(0) <= v417 {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	if base.Ui32(v399) < base.Ui32(v552+v555) {
		v574 = int32(-132)
		goto L101
	} else {
		goto L133
	}
L104:
	;
	v552 = v416
	v555 = v413
	goto L103
L105:
	;
	goto L106
L106:
	;
	v421 = v416 & int32(127)
	if v417 != int32(-128) {
		goto L110
	} else {
		goto L111
	}
L107:
	;
	v544 = int32(-140)
	if v536 < int32(0) {
		v574 = v544
		goto L101
	} else {
		goto L131
	}
L108:
	;
	v445 = int32(3)
	v446 = v416 & v445
	if base.Ui32(v445) <= base.Ui32(v421-int32(1)) {
		goto L121
	} else {
		goto L122
	}
L109:
	;
	v441 = v408 + int32(2)
	if base.Ui32(v399) < base.Ui32(v441) {
		v574 = v411
		goto L101
	} else {
		goto L119
	}
L110:
	;
	if v421 == int32(1) {
		goto L109
	} else {
		goto L113
	}
L111:
	;
	v435 = v400
	goto L112
L112:
	;
	v436 = v413 + v421
	if base.Ui32(v399) < base.Ui32(v436) {
		v574 = v411
		goto L101
	} else {
		goto L117
	}
L113:
	;
	if base.Ui32(int32(4)) < base.Ui32(v421) {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v592 = int32(-140)
	goto L100
L115:
	;
	goto L116
L116:
	;
	v435 = int32(1) << (uint(v421<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L112
L117:
	;
	if v421 != 0 {
		v443 = v435
		v444 = v436
		goto L108
	} else {
		goto L118
	}
L118:
	;
	v536 = int32(0)
	v539 = v413
	v542 = v435
	goto L107
L119:
	;
	v443 = int32(128)
	v444 = v441
	goto L108
L120:
	;
	v536 = v524
	v539 = v444
	v542 = v443
	goto L107
L121:
	;
	v453 = v416 & int32(124)
	v456 = v408 + v453 + int32(1)
	v461 = v453
	goto L124
L122:
	;
	v491 = int32(0)
	v494 = v413
	goto L123
L123:
	;
	v504 = v491
	v505 = v394 + v494
	v506 = v446
	goto L128
L124:
	;
	v470 = v461 - int32(4)
	if v470 != 0 {
		v461 = v470
		goto L124
	} else {
		goto L126
	}
L125:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394+v456-int32(4))), 0, 4)))
	v480 = int32(8)
	v484 = int32(base.Ui32((v474^base.I32_rotr(v474, int32(16)))&int32(-16711936))>>(uint(v480)%32)) ^ base.I32_rotr(v474, v480)
	if v446 == int32(0) {
		v524 = v484
		goto L120
	} else {
		goto L127
	}
L126:
	;
	goto L125
L127:
	;
	v491 = v484
	v494 = v456
	goto L123
L128:
	;
	v512 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 0, 1))))
	v515 = v512 | v504<<(uint(int32(8))%32)
	v516 = int32(1)
	v519 = v506 - v516
	if v519 != 0 {
		v504 = v515
		v505 = v505 + v516
		v506 = v519
		goto L128
	} else {
		goto L130
	}
L129:
	;
	v524 = v515
	goto L120
L130:
	;
	goto L129
L131:
	;
	if base.Ui32(v536) < base.Ui32(v542) {
		v574 = v544
		goto L101
	} else {
		goto L132
	}
L132:
	;
	v552 = v536
	v555 = v539
	goto L103
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4))) = v555
	if v552 == int32(0) {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v592 = int32(0)
	goto L100
L135:
	;
	goto L136
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 4))) = v552
	v574 = v552
	goto L101
L137:
	;
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	if v595 < int32(0) {
		v868 = v360
		goto L64
	} else {
		goto L138
	}
L138:
	;
	v598 = int32(64)
	v600 = l1 - int32(1)
	if base.Ui32(v598) <= base.Ui32(l1) {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v603 = v598
	goto L141
L140:
	;
	v603 = v600
	goto L141
L141:
	;
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	v607 = F_DecodePolicyOID(m, l0, v603, v604+v605, v595)
	mBase = m.M
	v608 = m.ExcPending
	if v608 != 0 {
		goto L58
	} else {
		goto L142
	}
L142:
	;
	if v607 <= int32(0) {
		v868 = v360
		goto L64
	} else {
		goto L143
	}
L143:
	;
	v612 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v607)), 0, 1))) = uint8(v612)
	v619 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8822677, 0, 1))))
	v620 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v620 == v612 {
		v643 = v619
		v644 = v620
		goto L147
	} else {
		goto L148
	}
L144:
	;
	if v846 == int32(0) {
		v868 = v607
		goto L64
	} else {
		goto L209
	}
L145:
	;
	v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v844)), 4, 4)))
	v846 = v845
	goto L144
L146:
	;
	if v644-v643 == int32(0) {
		v844 = int32(18534800)
		goto L145
	} else {
		goto L154
	}
L147:
	;
	goto L146
L148:
	;
	if v619 != v620 {
		v643 = v619
		v644 = v620
		goto L147
	} else {
		goto L149
	}
L149:
	;
	v628 = l0 + int32(1)
	v629 = int32(8822678)
	goto L150
L150:
	;
	v632 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 0, 1))))
	v633 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 1))))
	if v633 == int32(0) {
		v643 = v632
		v644 = v633
		goto L147
	} else {
		goto L152
	}
L151:
	;
	v643 = v632
	v644 = v633
	goto L147
L152:
	;
	v636 = int32(1)
	if v632 == v633 {
		v628 = v628 + v636
		v629 = v629 + v636
		goto L150
	} else {
		goto L153
	}
L153:
	;
	goto L151
L154:
	;
	v652 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8820017, 0, 1))))
	v653 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v653 == int32(0) {
		v676 = v652
		v677 = v653
		goto L156
	} else {
		goto L157
	}
L155:
	;
	if v677-v676 == int32(0) {
		v844 = int32(18534808)
		goto L145
	} else {
		goto L163
	}
L156:
	;
	goto L155
L157:
	;
	if v652 != v653 {
		v676 = v652
		v677 = v653
		goto L156
	} else {
		goto L158
	}
L158:
	;
	v661 = l0 + int32(1)
	v662 = int32(8820018)
	goto L159
L159:
	;
	v665 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 0, 1))))
	v666 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 0, 1))))
	if v666 == int32(0) {
		v676 = v665
		v677 = v666
		goto L156
	} else {
		goto L161
	}
L160:
	;
	v676 = v665
	v677 = v666
	goto L156
L161:
	;
	v669 = int32(1)
	if v665 == v666 {
		v661 = v661 + v669
		v662 = v662 + v669
		goto L159
	} else {
		goto L162
	}
L162:
	;
	goto L160
L163:
	;
	v685 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8818051, 0, 1))))
	v686 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v686 == int32(0) {
		v709 = v685
		v710 = v686
		goto L165
	} else {
		goto L166
	}
L164:
	;
	if v710-v709 == int32(0) {
		v844 = int32(18534816)
		goto L145
	} else {
		goto L172
	}
L165:
	;
	goto L164
L166:
	;
	if v685 != v686 {
		v709 = v685
		v710 = v686
		goto L165
	} else {
		goto L167
	}
L167:
	;
	v694 = l0 + int32(1)
	v695 = int32(8818052)
	goto L168
L168:
	;
	v698 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v695)), 0, 1))))
	v699 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 0, 1))))
	if v699 == int32(0) {
		v709 = v698
		v710 = v699
		goto L165
	} else {
		goto L170
	}
L169:
	;
	v709 = v698
	v710 = v699
	goto L165
L170:
	;
	v702 = int32(1)
	if v698 == v699 {
		v694 = v694 + v702
		v695 = v695 + v702
		goto L168
	} else {
		goto L171
	}
L171:
	;
	goto L169
L172:
	;
	v718 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8815791, 0, 1))))
	v719 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v719 == int32(0) {
		v742 = v718
		v743 = v719
		goto L174
	} else {
		goto L175
	}
L173:
	;
	if v743-v742 == int32(0) {
		v844 = int32(18534824)
		goto L145
	} else {
		goto L181
	}
L174:
	;
	goto L173
L175:
	;
	if v718 != v719 {
		v742 = v718
		v743 = v719
		goto L174
	} else {
		goto L176
	}
L176:
	;
	v727 = l0 + int32(1)
	v728 = int32(8815792)
	goto L177
L177:
	;
	v731 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728)), 0, 1))))
	v732 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v727)), 0, 1))))
	if v732 == int32(0) {
		v742 = v731
		v743 = v732
		goto L174
	} else {
		goto L179
	}
L178:
	;
	v742 = v731
	v743 = v732
	goto L174
L179:
	;
	v735 = int32(1)
	if v731 == v732 {
		v727 = v727 + v735
		v728 = v728 + v735
		goto L177
	} else {
		goto L180
	}
L180:
	;
	goto L178
L181:
	;
	v751 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8815108, 0, 1))))
	v752 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v752 == int32(0) {
		v775 = v751
		v776 = v752
		goto L183
	} else {
		goto L184
	}
L182:
	;
	if v776-v775 == int32(0) {
		v844 = int32(18534832)
		goto L145
	} else {
		goto L190
	}
L183:
	;
	goto L182
L184:
	;
	if v751 != v752 {
		v775 = v751
		v776 = v752
		goto L183
	} else {
		goto L185
	}
L185:
	;
	v760 = l0 + int32(1)
	v761 = int32(8815109)
	goto L186
L186:
	;
	v764 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 0, 1))))
	v765 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 0, 1))))
	if v765 == int32(0) {
		v775 = v764
		v776 = v765
		goto L183
	} else {
		goto L188
	}
L187:
	;
	v775 = v764
	v776 = v765
	goto L183
L188:
	;
	v768 = int32(1)
	if v764 == v765 {
		v760 = v760 + v768
		v761 = v761 + v768
		goto L186
	} else {
		goto L189
	}
L189:
	;
	goto L187
L190:
	;
	v784 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8810372, 0, 1))))
	v785 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v785 == int32(0) {
		v808 = v784
		v809 = v785
		goto L192
	} else {
		goto L193
	}
L191:
	;
	if v809-v808 == int32(0) {
		v844 = int32(18534840)
		goto L145
	} else {
		goto L199
	}
L192:
	;
	goto L191
L193:
	;
	if v784 != v785 {
		v808 = v784
		v809 = v785
		goto L192
	} else {
		goto L194
	}
L194:
	;
	v793 = l0 + int32(1)
	v794 = int32(8810373)
	goto L195
L195:
	;
	v797 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 0, 1))))
	v798 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 0, 1))))
	if v798 == int32(0) {
		v808 = v797
		v809 = v798
		goto L192
	} else {
		goto L197
	}
L196:
	;
	v808 = v797
	v809 = v798
	goto L192
L197:
	;
	v801 = int32(1)
	if v797 == v798 {
		v793 = v793 + v801
		v794 = v794 + v801
		goto L195
	} else {
		goto L198
	}
L198:
	;
	goto L196
L199:
	;
	v816 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8809883, 0, 1))))
	v817 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v817 == int32(0) {
		v840 = v816
		v841 = v817
		goto L201
	} else {
		goto L202
	}
L200:
	;
	if v841-v840 != 0 {
		v846 = v612
		goto L144
	} else {
		goto L208
	}
L201:
	;
	goto L200
L202:
	;
	if v816 != v817 {
		v840 = v816
		v841 = v817
		goto L201
	} else {
		goto L203
	}
L203:
	;
	v825 = l0 + int32(1)
	v826 = int32(8809884)
	goto L204
L204:
	;
	v829 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 0, 1))))
	v830 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 0, 1))))
	if v830 == int32(0) {
		v840 = v829
		v841 = v830
		goto L201
	} else {
		goto L206
	}
L205:
	;
	v840 = v829
	v841 = v830
	goto L201
L206:
	;
	v833 = int32(1)
	if v829 == v830 {
		v825 = v825 + v833
		v826 = v826 + v833
		goto L204
	} else {
		goto L207
	}
L207:
	;
	goto L205
L208:
	;
	v844 = int32(18534848)
	goto L145
L209:
	;
	v851 = F_strlen(m, v846)
	mBase = m.M
	if base.Ui32(v600) <= base.Ui32(v851) {
		goto L210
	} else {
		goto L211
	}
L210:
	;
	v853 = int32(-1)
	goto L212
L211:
	;
	v853 = int32(0)
	goto L212
L212:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v853
	v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	v861 = v855&v600 | v851&(v857^int32(-1))
	if v861 == int32(0) {
		v868 = v861
		goto L64
	} else {
		goto L213
	}
L213:
	;
	base.MemoryCopy(m, l0, v846, v861)
	v868 = v861
	goto L64
}

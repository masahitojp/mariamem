package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_Base64_EncodeEsc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v204 int32
	_ = v204
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v360 int32
	_ = v360
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v402 int32
	_ = v402
	var v406 int32
	_ = v406
	var v412 int32
	_ = v412
	var v421 int32
	_ = v421
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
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
	var v519 int32
	_ = v519
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v532 int32
	_ = v532
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v548 int32
	_ = v548
	var v551 int32
	_ = v551
	var v557 int32
	_ = v557
	var v560 int32
	_ = v560
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v586 int32
	_ = v586
	var v589 int32
	_ = v589
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v603 int32
	_ = v603
	var v607 int32
	_ = v607
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v620 int32
	_ = v620
	var v625 int32
	_ = v625
	var v628 int32
	_ = v628
	var v636 int32
	_ = v636
	var v639 int32
	_ = v639
	var v645 int32
	_ = v645
	var v648 int32
	_ = v648
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v657 int32
	_ = v657
	var v664 int32
	_ = v664
	var v674 int32
	_ = v674
	var v677 int32
	_ = v677
	var v682 int32
	_ = v682
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v692 int32
	_ = v692
	var v694 int32
	_ = v694
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v707 int32
	_ = v707
	var v712 int32
	_ = v712
	var v715 int32
	_ = v715
	var v723 int32
	_ = v723
	var v726 int32
	_ = v726
	var v732 int32
	_ = v732
	var v735 int32
	_ = v735
	var v754 int32
	_ = v754
	var v756 int32
	_ = v756
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v764 int32
	_ = v764
	var v769 int32
	_ = v769
	var v777 int32
	_ = v777
	var v783 int32
	_ = v783
	var v786 int32
	_ = v786
	var v799 int32
	_ = v799
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v812 int32
	_ = v812
	var v817 int32
	_ = v817
	var v829 int32
	_ = v829
	var v839 int32
	_ = v839
	var v841 int32
	_ = v841
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v849 int32
	_ = v849
	var v881 int32
	_ = v881
	var v891 int32
	_ = v891
	var v893 int32
	_ = v893
	var v897 int32
	_ = v897
	var v899 int32
	_ = v899
	var v905 int32
	_ = v905
	var v912 int32
	_ = v912
	var v944 int32
	_ = v944
	v6 = int32(0)
	v22 = int32(2)
	v25 = base.I32_div_u_s(l1+v22, int32(3))
	v27 = v25 << (uint(v22) % 32)
	v31 = int32(base.Ui32(v27+int32(60)) >> (uint(int32(6)) % 32))
	switch v6 {
	case 0:
		goto L4
	case 1:
		goto L3
	default:
		v37 = v31
		goto L2
	}
L1:
	;
	return v944
L2:
	;
	v38 = int32(-173)
	if l3 == int32(0) {
		v944 = v38
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v37 = int32(0)
	goto L2
L4:
	;
	v37 = v31 * int32(3)
	goto L2
L5:
	;
	goto L1
L6:
	;
	if l2 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v42) < base.Ui32(v37+v27) {
		v944 = v38
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v44 = int32(0)
	if base.Ui32(l1) < base.Ui32(int32(3)) {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	goto L9
L11:
	;
	v944 = v912
	goto L5
L12:
	;
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v881) < base.Ui32(v897) {
		goto L271
	} else {
		goto L272
	}
L13:
	;
	if v459 == int32(0) {
		v817 = v456
		goto L135
	} else {
		goto L136
	}
L14:
	;
	v456 = v44
	v459 = l1
	v472 = int32(0)
	goto L13
L15:
	;
	goto L16
L16:
	;
	v53 = v44
	v54 = l0
	v62 = v6
	v68 = v6
	goto L17
L17:
	;
	v69 = int32(2)
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v69)), 0, 1))))
	v72 = int32(1)
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v72)), 0, 1))))
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v75)>>(uint(v69)%32))+int32(15941232))), 0, 1))))
	goto L20
L18:
	;
	v456 = v439
	v459 = v446
	v472 = int32(0) - v445
	goto L13
L19:
	;
	v106 = int32(-132)
	if l2 != 0 {
		goto L25
	} else {
		goto L26
	}
L20:
	;
	switch v80 - int32(43) {
	case 0:
		goto L23
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17:
		v101 = v72
		v102 = v72
		v103 = v72
		v104 = v72
		v105 = v72
		goto L19
	case 18:
		goto L22
	default:
		goto L21
	}
L21:
	;
	if v80 != int32(10) {
		v101 = v72
		v102 = v72
		v103 = v72
		v104 = v72
		v105 = v72
		goto L19
	} else {
		goto L24
	}
L22:
	;
	v94 = int32(0)
	v101 = v94
	v102 = int32(3)
	v103 = v72
	v104 = v94
	v105 = v72
	goto L19
L23:
	;
	v91 = int32(0)
	v101 = v91
	v102 = int32(3)
	v103 = v91
	v104 = v72
	v105 = v72
	goto L19
L24:
	;
	v99 = int32(0)
	v101 = v99
	v102 = int32(3)
	v103 = v72
	v104 = v72
	v105 = v99
	goto L19
L25:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v107) < base.Ui32(v53+v102) {
		v881 = v53
		v891 = v106
		v893 = v6
		goto L12
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	if v101 != 0 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L27
L29:
	;
	v154 = int32(4)
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75<<(uint(v154)%32)&int32(48)|int32(base.Ui32(v74&int32(240))>>(uint(v154)%32))+int32(15941232))), 0, 1))))
	v166 = int32(1)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	goto L44
L30:
	;
	v111 = v53 + int32(1)
	if l2 == int32(0) {
		v152 = v111
		goto L29
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	if l2 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v53)), 0, 1))) = uint8(v80)
	v152 = v111
	goto L29
L34:
	;
	v152 = v53 + int32(3)
	goto L29
L35:
	;
	v118 = l2 + v53
	v119 = int32(37)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v119)
	v122 = v53 + int32(1)
	if v103 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v127 = int32(66)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+int32(2))), 0, 1))) = uint8(v127)
	v130 = int32(50)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v122)), 0, 1))) = uint8(v130)
	goto L34
L37:
	;
	goto L38
L38:
	;
	if v104 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v136 = int32(68)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+int32(2))), 0, 1))) = uint8(v136)
	v139 = int32(51)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v122)), 0, 1))) = uint8(v139)
	goto L34
L40:
	;
	goto L41
L41:
	;
	if v105 != 0 {
		v152 = v122
		goto L29
	} else {
		goto L42
	}
L42:
	;
	v143 = int32(65)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+int32(2))), 0, 1))) = uint8(v143)
	v146 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v122)), 0, 1))) = uint8(v146)
	goto L34
L43:
	;
	if l2 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L44:
	;
	switch v165 - int32(43) {
	case 0:
		goto L47
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17:
		v187 = v166
		v188 = v166
		v189 = v166
		v190 = v166
		v191 = v166
		goto L43
	case 18:
		goto L46
	default:
		goto L45
	}
L45:
	;
	if v165 != int32(10) {
		v187 = v166
		v188 = v166
		v189 = v166
		v190 = v166
		v191 = v166
		goto L43
	} else {
		goto L48
	}
L46:
	;
	v180 = int32(0)
	v187 = v180
	v188 = int32(3)
	v189 = v166
	v190 = v180
	v191 = v166
	goto L43
L47:
	;
	v177 = int32(0)
	v187 = v177
	v188 = int32(3)
	v189 = v177
	v190 = v166
	v191 = v166
	goto L43
L48:
	;
	v185 = int32(0)
	v187 = v185
	v188 = int32(3)
	v189 = v166
	v190 = v166
	v191 = v185
	goto L43
L49:
	;
	if v187 != 0 {
		goto L53
	} else {
		goto L54
	}
L50:
	;
	if base.Ui32(v152+v188) <= base.Ui32(v167) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v881 = v152
	v891 = v106
	v893 = v6
	goto L12
L52:
	;
	v247 = int32(1)
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74<<(uint(int32(2))%32)&int32(60)|int32(base.Ui32(v71)>>(uint(int32(6))%32))+int32(15941232))), 0, 1))))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	goto L67
L53:
	;
	v204 = v152 + int32(1)
	if l2 == int32(0) {
		v245 = v204
		goto L52
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	if l2 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v152)), 0, 1))) = uint8(v165)
	v245 = v204
	goto L52
L57:
	;
	v245 = v152 + int32(3)
	goto L52
L58:
	;
	v211 = l2 + v152
	v212 = int32(37)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 1))) = uint8(v212)
	v215 = v152 + int32(1)
	if v189 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v220 = int32(66)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211+int32(2))), 0, 1))) = uint8(v220)
	v223 = int32(50)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v215)), 0, 1))) = uint8(v223)
	goto L57
L60:
	;
	goto L61
L61:
	;
	if v190 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v229 = int32(68)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211+int32(2))), 0, 1))) = uint8(v229)
	v232 = int32(51)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v215)), 0, 1))) = uint8(v232)
	goto L57
L63:
	;
	goto L64
L64:
	;
	if v191 != 0 {
		v245 = v215
		goto L52
	} else {
		goto L65
	}
L65:
	;
	v236 = int32(65)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211+int32(2))), 0, 1))) = uint8(v236)
	v239 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v215)), 0, 1))) = uint8(v239)
	goto L57
L66:
	;
	if base.Ui32(v251) < base.Ui32(v245+v271) {
		goto L72
	} else {
		goto L73
	}
L67:
	;
	switch v250 - int32(43) {
	case 0:
		goto L70
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17:
		v271 = v247
		v272 = v247
		v273 = v247
		v274 = v247
		v275 = v247
		goto L66
	case 18:
		goto L69
	default:
		goto L68
	}
L68:
	;
	if v250 != int32(10) {
		v271 = v247
		v272 = v247
		v273 = v247
		v274 = v247
		v275 = v247
		goto L66
	} else {
		goto L71
	}
L69:
	;
	v264 = int32(0)
	v271 = int32(3)
	v272 = v264
	v273 = v247
	v274 = v264
	v275 = v247
	goto L66
L70:
	;
	v261 = int32(0)
	v271 = int32(3)
	v272 = v261
	v273 = v261
	v274 = v247
	v275 = v247
	goto L66
L71:
	;
	v269 = int32(0)
	v271 = int32(3)
	v272 = v269
	v273 = v247
	v274 = v247
	v275 = v269
	goto L66
L72:
	;
	v279 = l2
	goto L74
L73:
	;
	v279 = int32(0)
	goto L74
L74:
	;
	if v279 != 0 {
		v881 = v245
		v891 = v106
		v893 = v6
		goto L12
	} else {
		goto L75
	}
L75:
	;
	if v272 != 0 {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v326 = int32(1)
	v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71&int32(63)+int32(15941232))), 0, 1))))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	goto L91
L77:
	;
	v283 = v245 + int32(1)
	if l2 == int32(0) {
		v324 = v283
		goto L76
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	if l2 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v245)), 0, 1))) = uint8(v250)
	v324 = v283
	goto L76
L81:
	;
	v324 = v245 + int32(3)
	goto L76
L82:
	;
	v290 = l2 + v245
	v291 = int32(37)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 1))) = uint8(v291)
	v294 = v245 + int32(1)
	if v273 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v299 = int32(66)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290+int32(2))), 0, 1))) = uint8(v299)
	v302 = int32(50)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v294)), 0, 1))) = uint8(v302)
	goto L81
L84:
	;
	goto L85
L85:
	;
	if v274 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v308 = int32(68)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290+int32(2))), 0, 1))) = uint8(v308)
	v311 = int32(51)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v294)), 0, 1))) = uint8(v311)
	goto L81
L87:
	;
	goto L88
L88:
	;
	if v275 != 0 {
		v324 = v294
		goto L76
	} else {
		goto L89
	}
L89:
	;
	v315 = int32(65)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290+int32(2))), 0, 1))) = uint8(v315)
	v318 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v294)), 0, 1))) = uint8(v318)
	goto L81
L90:
	;
	if l2 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L91:
	;
	switch v329 - int32(43) {
	case 0:
		goto L94
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17:
		v350 = v326
		v351 = v326
		v352 = v326
		v353 = v326
		v354 = v326
		goto L90
	case 18:
		goto L93
	default:
		goto L92
	}
L92:
	;
	if v329 != int32(10) {
		v350 = v326
		v351 = v326
		v352 = v326
		v353 = v326
		v354 = v326
		goto L90
	} else {
		goto L95
	}
L93:
	;
	v343 = int32(0)
	v350 = v343
	v351 = int32(3)
	v352 = v343
	v353 = v326
	v354 = v326
	goto L90
L94:
	;
	v340 = int32(0)
	v350 = v340
	v351 = int32(3)
	v352 = v326
	v353 = v326
	v354 = v340
	goto L90
L95:
	;
	v348 = int32(0)
	v350 = v348
	v351 = int32(3)
	v352 = v326
	v353 = v348
	v354 = v326
	goto L90
L96:
	;
	if v350 != 0 {
		goto L100
	} else {
		goto L101
	}
L97:
	;
	if base.Ui32(v351+v324) <= base.Ui32(v330) {
		goto L96
	} else {
		goto L98
	}
L98:
	;
	v881 = v324
	v891 = v106
	v893 = v6
	goto L12
L99:
	;
	goto L115
L100:
	;
	v360 = v324 + int32(1)
	if l2 == int32(0) {
		v402 = v360
		goto L99
	} else {
		goto L103
	}
L101:
	;
	goto L102
L102:
	;
	if l2 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v324)), 0, 1))) = uint8(v329)
	v402 = v360
	goto L99
L104:
	;
	v402 = v324 + int32(3)
	goto L99
L105:
	;
	v367 = l2 + v324
	v368 = int32(37)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 1))) = uint8(v368)
	v371 = v324 + int32(1)
	if v354 == int32(0) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v376 = int32(66)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367+int32(2))), 0, 1))) = uint8(v376)
	v379 = int32(50)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v371)), 0, 1))) = uint8(v379)
	goto L104
L107:
	;
	goto L108
L108:
	;
	if v352 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v385 = int32(68)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367+int32(2))), 0, 1))) = uint8(v385)
	v388 = int32(51)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v371)), 0, 1))) = uint8(v388)
	goto L104
L110:
	;
	goto L111
L111:
	;
	if v353 != 0 {
		v402 = v371
		goto L99
	} else {
		goto L112
	}
L112:
	;
	v392 = int32(65)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367+int32(2))), 0, 1))) = uint8(v392)
	v395 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v371)), 0, 1))) = uint8(v395)
	goto L104
L113:
	;
	v442 = int32(3)
	v445 = v62 - v442
	v446 = l1 + v445
	if base.Ui32(int32(2)) < base.Ui32(v446) {
		v53 = v439
		v54 = v54 + v442
		v62 = v445
		v68 = v406
		goto L17
	} else {
		goto L134
	}
L115:
	;
	goto L116
L116:
	;
	v406 = v68 + int32(1)
	if v406&int32(15) != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v439 = v402
	goto L113
L118:
	;
	goto L119
L119:
	;
	if l1+v62 == int32(3) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v439 = v402
	goto L113
L121:
	;
	goto L122
L122:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	goto L126
L123:
	;
	if l2 == int32(0) {
		v439 = v421
		goto L113
	} else {
		goto L133
	}
L126:
	;
	goto L127
L127:
	;
	v421 = v402 + int32(3)
	if l2 == int32(0) {
		goto L123
	} else {
		goto L130
	}
L130:
	;
	if base.Ui32(v421) <= base.Ui32(v412) {
		goto L123
	} else {
		goto L131
	}
L131:
	;
	v881 = v402
	v891 = v106
	v893 = v6
	goto L12
L133:
	;
	v432 = l2 + v402
	v433 = int32(12325)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 2))) = uint16(v433)
	v437 = int32(65)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432+int32(2))), 0, 1))) = uint8(v437)
	v439 = v421
	goto L113
L134:
	;
	goto L18
L135:
	;
	goto L251
L136:
	;
	v475 = l0 + v472
	v476 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 0, 1))))
	if v459 == int32(2) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v482 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475+int32(1))), 0, 1))))
	v483 = v482
	goto L139
L138:
	;
	v483 = int32(0)
	goto L139
L139:
	;
	v488 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v476)>>(uint(int32(2))%32))+int32(15941232))), 0, 1))))
	v489 = int32(1)
	goto L141
L140:
	;
	v514 = int32(-132)
	if l2 != 0 {
		goto L146
	} else {
		goto L147
	}
L141:
	;
	switch v488 - int32(43) {
	case 0:
		goto L144
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17:
		v509 = v489
		v510 = v489
		v511 = v489
		v512 = v489
		v513 = v489
		goto L140
	case 18:
		goto L143
	default:
		goto L142
	}
L142:
	;
	if v488 != int32(10) {
		v509 = v489
		v510 = v489
		v511 = v489
		v512 = v489
		v513 = v489
		goto L140
	} else {
		goto L145
	}
L143:
	;
	v502 = int32(0)
	v509 = int32(3)
	v510 = v502
	v511 = v502
	v512 = v489
	v513 = v489
	goto L140
L144:
	;
	v499 = int32(0)
	v509 = int32(3)
	v510 = v499
	v511 = v489
	v512 = v499
	v513 = v489
	goto L140
L145:
	;
	v507 = int32(0)
	v509 = int32(3)
	v510 = v507
	v511 = v489
	v512 = v489
	v513 = v507
	goto L140
L146:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v515) < base.Ui32(v456+v509) {
		v881 = v456
		v891 = v514
		v893 = v6
		goto L12
	} else {
		goto L149
	}
L147:
	;
	goto L148
L148:
	;
	if v510 != 0 {
		goto L151
	} else {
		goto L152
	}
L149:
	;
	goto L148
L150:
	;
	v566 = int32(4)
	v575 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v483)>>(uint(v566)%32))+int32(15941232)+v476<<(uint(v566)%32)&int32(48))), 0, 1))))
	v576 = int32(1)
	goto L166
L151:
	;
	v519 = v456 + int32(1)
	if l2 == int32(0) {
		v564 = v519
		goto L150
	} else {
		goto L154
	}
L152:
	;
	goto L153
L153:
	;
	if l2 == int32(0) {
		goto L155
	} else {
		goto L156
	}
L154:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v456)), 0, 1))) = uint8(v488)
	v564 = v519
	goto L150
L155:
	;
	v564 = v456 + int32(3)
	goto L150
L156:
	;
	goto L157
L157:
	;
	v528 = l2 + v456
	v529 = int32(37)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 0, 1))) = uint8(v529)
	v532 = v456 + int32(1)
	if v512 == int32(0) {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v537 = int32(66)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528+int32(2))), 0, 1))) = uint8(v537)
	v540 = int32(50)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v532)), 0, 1))) = uint8(v540)
	v564 = v456 + int32(3)
	goto L150
L159:
	;
	goto L160
L160:
	;
	if v511 == int32(0) {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	v548 = int32(68)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528+int32(2))), 0, 1))) = uint8(v548)
	v551 = int32(51)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v532)), 0, 1))) = uint8(v551)
	v564 = v456 + int32(3)
	goto L150
L162:
	;
	goto L163
L163:
	;
	if v513 != 0 {
		v564 = v532
		goto L150
	} else {
		goto L164
	}
L164:
	;
	v557 = int32(65)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528+int32(2))), 0, 1))) = uint8(v557)
	v560 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v532)), 0, 1))) = uint8(v560)
	v564 = v456 + int32(3)
	goto L150
L165:
	;
	if l2 == int32(0) {
		goto L171
	} else {
		goto L172
	}
L166:
	;
	switch v575 - int32(43) {
	case 0:
		goto L169
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17:
		v596 = v576
		v597 = v576
		v598 = v576
		v599 = v576
		v600 = v576
		goto L165
	case 18:
		goto L168
	default:
		goto L167
	}
L167:
	;
	if v575 != int32(10) {
		v596 = v576
		v597 = v576
		v598 = v576
		v599 = v576
		v600 = v576
		goto L165
	} else {
		goto L170
	}
L168:
	;
	v589 = int32(0)
	v596 = v589
	v597 = int32(3)
	v598 = v576
	v599 = v576
	v600 = v589
	goto L165
L169:
	;
	v586 = int32(0)
	v596 = v586
	v597 = int32(3)
	v598 = v586
	v599 = v576
	v600 = v576
	goto L165
L170:
	;
	v594 = int32(0)
	v596 = v594
	v597 = int32(3)
	v598 = v576
	v599 = v594
	v600 = v576
	goto L165
L171:
	;
	if v596 != 0 {
		goto L175
	} else {
		goto L176
	}
L172:
	;
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v597+v564) <= base.Ui32(v603) {
		goto L171
	} else {
		goto L173
	}
L173:
	;
	v881 = v564
	v891 = v514
	v893 = v6
	goto L12
L174:
	;
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v459 == int32(2) {
		goto L193
	} else {
		goto L194
	}
L175:
	;
	v607 = v564 + int32(1)
	if l2 == int32(0) {
		v653 = v607
		goto L174
	} else {
		goto L178
	}
L176:
	;
	goto L177
L177:
	;
	if l2 == int32(0) {
		goto L179
	} else {
		goto L180
	}
L178:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v564)), 0, 1))) = uint8(v575)
	v653 = v607
	goto L174
L179:
	;
	v653 = v564 + int32(3)
	goto L174
L180:
	;
	goto L181
L181:
	;
	v616 = l2 + v564
	v617 = int32(37)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 0, 1))) = uint8(v617)
	v620 = v564 + int32(1)
	if v598 == int32(0) {
		goto L182
	} else {
		goto L183
	}
L182:
	;
	v625 = int32(66)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616+int32(2))), 0, 1))) = uint8(v625)
	v628 = int32(50)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v620)), 0, 1))) = uint8(v628)
	v653 = v564 + int32(3)
	goto L174
L183:
	;
	goto L184
L184:
	;
	if v600 == int32(0) {
		goto L185
	} else {
		goto L186
	}
L185:
	;
	v636 = int32(68)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616+int32(2))), 0, 1))) = uint8(v636)
	v639 = int32(51)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v620)), 0, 1))) = uint8(v639)
	v653 = v564 + int32(3)
	goto L174
L186:
	;
	goto L187
L187:
	;
	if v599 != 0 {
		v653 = v620
		goto L174
	} else {
		goto L188
	}
L188:
	;
	v645 = int32(65)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616+int32(2))), 0, 1))) = uint8(v645)
	v648 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v620)), 0, 1))) = uint8(v648)
	v653 = v564 + int32(3)
	goto L174
L189:
	;
	v807 = l2 + v777
	v808 = int32(13093)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 0, 2))) = uint16(v808)
	v812 = int32(68)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807+int32(2))), 0, 1))) = uint8(v812)
	v817 = v777 + int32(3)
	goto L135
L190:
	;
	v817 = v799 + int32(3)
	goto L135
L191:
	;
	if l2 == int32(0) {
		goto L237
	} else {
		goto L238
	}
L192:
	;
	goto L234
L193:
	;
	v657 = int32(1)
	v664 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483<<(uint(int32(2))%32)&int32(60)+int32(15941232))), 0, 1))))
	goto L197
L194:
	;
	goto L195
L195:
	;
	goto L222
L196:
	;
	if base.Ui32(v654) < base.Ui32(v653+v684) {
		goto L202
	} else {
		goto L203
	}
L197:
	;
	switch v664 - int32(43) {
	case 0:
		goto L200
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17:
		v684 = v657
		v685 = v657
		v686 = v657
		v687 = v657
		v688 = v657
		goto L196
	case 18:
		goto L199
	default:
		goto L198
	}
L198:
	;
	if v664 != int32(10) {
		v684 = v657
		v685 = v657
		v686 = v657
		v687 = v657
		v688 = v657
		goto L196
	} else {
		goto L201
	}
L199:
	;
	v677 = int32(0)
	v684 = int32(3)
	v685 = v657
	v686 = v677
	v687 = v657
	v688 = v677
	goto L196
L200:
	;
	v674 = int32(0)
	v684 = int32(3)
	v685 = v674
	v686 = v674
	v687 = v657
	v688 = v657
	goto L196
L201:
	;
	v682 = int32(0)
	v684 = int32(3)
	v685 = v657
	v686 = v682
	v687 = v682
	v688 = v657
	goto L196
L202:
	;
	v692 = l2
	goto L204
L203:
	;
	v692 = int32(0)
	goto L204
L204:
	;
	if v692 != 0 {
		v881 = v653
		v891 = v514
		v893 = v6
		goto L12
	} else {
		goto L205
	}
L205:
	;
	if v686 != 0 {
		goto L206
	} else {
		goto L207
	}
L206:
	;
	v694 = v653 + int32(1)
	if l2 == int32(0) {
		v769 = v694
		goto L192
	} else {
		goto L209
	}
L207:
	;
	goto L208
L208:
	;
	if l2 == int32(0) {
		goto L210
	} else {
		goto L211
	}
L209:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v653)), 0, 1))) = uint8(v664)
	v769 = v694
	goto L192
L210:
	;
	v769 = v653 + int32(3)
	goto L192
L211:
	;
	goto L212
L212:
	;
	v703 = l2 + v653
	v704 = int32(37)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 0, 1))) = uint8(v704)
	v707 = v653 + int32(1)
	if v685 == int32(0) {
		goto L213
	} else {
		goto L214
	}
L213:
	;
	v712 = int32(66)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703+int32(2))), 0, 1))) = uint8(v712)
	v715 = int32(50)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v707)), 0, 1))) = uint8(v715)
	v769 = v653 + int32(3)
	goto L192
L214:
	;
	goto L215
L215:
	;
	if v688 == int32(0) {
		goto L216
	} else {
		goto L217
	}
L216:
	;
	v723 = int32(68)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703+int32(2))), 0, 1))) = uint8(v723)
	v726 = int32(51)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v707)), 0, 1))) = uint8(v726)
	v769 = v653 + int32(3)
	goto L192
L217:
	;
	goto L218
L218:
	;
	if v687 != 0 {
		v769 = v707
		goto L192
	} else {
		goto L219
	}
L219:
	;
	v732 = int32(65)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703+int32(2))), 0, 1))) = uint8(v732)
	v735 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v707)), 0, 1))) = uint8(v735)
	v769 = v653 + int32(3)
	goto L192
L222:
	;
	goto L223
L223:
	;
	v754 = v653 + int32(3)
	if base.Ui32(v654) < base.Ui32(v754) {
		goto L229
	} else {
		goto L230
	}
L229:
	;
	v756 = l2
	goto L231
L230:
	;
	v756 = int32(0)
	goto L231
L231:
	;
	if v756 != 0 {
		v881 = v653
		v891 = v514
		v893 = v6
		goto L12
	} else {
		goto L232
	}
L232:
	;
	if l2 == int32(0) {
		v799 = v754
		goto L190
	} else {
		goto L233
	}
L233:
	;
	v759 = l2 + v653
	v760 = int32(13093)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 0, 2))) = uint16(v760)
	v764 = int32(68)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759+int32(2))), 0, 1))) = uint8(v764)
	v777 = v754
	v783 = int32(3)
	goto L191
L234:
	;
	goto L236
L236:
	;
	v777 = v769
	v783 = int32(3)
	goto L191
L237:
	;
	goto L241
L238:
	;
	v786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v783+v777) <= base.Ui32(v786) {
		goto L237
	} else {
		goto L239
	}
L239:
	;
	v881 = v777
	v891 = v514
	v893 = v6
	goto L12
L241:
	;
	goto L242
L242:
	;
	if l2 != 0 {
		goto L189
	} else {
		goto L244
	}
L244:
	;
	v799 = v777
	goto L190
L245:
	;
	v881 = v817
	v891 = int32(-132)
	v893 = v6
	goto L12
L246:
	;
	v881 = v839
	v891 = int32(0)
	v893 = int32(1)
	goto L12
L247:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v839
	v912 = int32(-202)
	goto L11
L251:
	;
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	goto L255
L255:
	;
	goto L256
L256:
	;
	v839 = v817 + int32(3)
	if base.Ui32(v829) < base.Ui32(v839) {
		goto L259
	} else {
		goto L260
	}
L259:
	;
	v841 = l2
	goto L261
L260:
	;
	v841 = int32(0)
	goto L261
L261:
	;
	if v841 != 0 {
		goto L245
	} else {
		goto L262
	}
L262:
	;
	if l2 == int32(0) {
		goto L247
	} else {
		goto L263
	}
L263:
	;
	v844 = l2 + v817
	v845 = int32(12325)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v844)), 0, 2))) = uint16(v845)
	v849 = int32(65)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v844+int32(2))), 0, 1))) = uint8(v849)
	goto L246
L271:
	;
	v899 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v881)), 0, 1))) = uint8(v899)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v881
	if v893 != 0 {
		v912 = v899
		goto L11
	} else {
		goto L274
	}
L272:
	;
	goto L273
L273:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v881
	v905 = int32(0)
	if v893 == v905 {
		v944 = v891
		goto L5
	} else {
		goto L275
	}
L274:
	;
	v944 = v891
	goto L5
L275:
	;
	v912 = v905
	goto L11
}
func F_bind(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	v5 = m.G0
	v7 = v5 - int32(112)
	m.G0 = v7
	base.MemoryFill(m, v7+int32(2), int32(0), int32(110))
	v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	if v14 == int32(1) {
		v17 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2, 1))) = uint8(v17)
		v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
		v20 = int32(8)
		v26 = (v19<<(uint(v20)%32) | int32(base.Ui32(v19)>>(uint(v20)%32))) & int32(65535)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 2))) = uint16(v26)
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 6, 4))) = v28
		v44 = int32(0)
		v47 = m.Wasix_32v1.Sock_bind(m, l0, v7+int32(2))
		mBase = m.M
		v49 = v47 & int32(65535)
		if v49 == v44 {
			v60 = v44
		} else {
			v52 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = v49
			v60 = int32(-1)
		}
	} else {
		if v14 != int32(3) {
			v54 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = int32(65535)
			v60 = int32(-1)
		} else {
			v32 = int32(3)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2, 1))) = uint8(v32)
			base.MemoryCopy(m, v7+int32(4), l1+int32(2), int32(14))
			v42 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(18))), 0, 1))) = uint8(v42)
			v44 = int32(0)
			v47 = m.Wasix_32v1.Sock_bind(m, l0, v7+int32(2))
			mBase = m.M
			v49 = v47 & int32(65535)
			if v49 == v44 {
				v60 = v44
			} else {
				v52 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = v49
				v60 = int32(-1)
			}
		}
	}
	m.G0 = v7 + int32(112)
	return v60
}

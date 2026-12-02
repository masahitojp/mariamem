package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_PKCS12_PBKDF_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v30, v30__h uint64
	_, _ = v30, v30__h
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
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
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v134 int32
	_ = v134
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v191 int32
	_ = v191
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v283 int32
	_ = v283
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v340 int32
	_ = v340
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v429 int32
	_ = v429
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v510 int32
	_ = v510
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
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
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v558 int32
	_ = v558
	var v565 int32
	_ = v565
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v602 int32
	_ = v602
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v619 int32
	_ = v619
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v640 int32
	_ = v640
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v655 int32
	_ = v655
	var v686 int32
	_ = v686
	var v712 int32
	_ = v712
	var v716 int32
	_ = v716
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v724 int32
	_ = v724
	var v726 int32
	_ = v726
	var v730 int32
	_ = v730
	var v732 int32
	_ = v732
	var v742 int32
	_ = v742
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v775 int32
	_ = v775
	var v777 int32
	_ = v777
	var v781 int32
	_ = v781
	var v783 int32
	_ = v783
	var v786 int32
	_ = v786
	var v834 int32
	_ = v834
	var v841 int32
	_ = v841
	var v871 int32
	_ = v871
	var v872, v872__h uint64
	_, _ = v872, v872__h
	var v874, v874__h uint64
	_, _ = v874, v874__h
	var v880 int32
	_ = v880
	var v891 int32
	_ = v891
	var v929 int32
	_ = v929
	var v934 int32
	_ = v934
	var v964 int32
	_ = v964
	var v970 int32
	_ = v970
	var v979 int32
	_ = v979
	var v1021 int32
	_ = v1021
	var v1028 int32
	_ = v1028
	var v1058 int32
	_ = v1058
	var v1060 int32
	_ = v1060
	var v1111 int32
	_ = v1111
	var v1116 int32
	_ = v1116
	var v1123 int32
	_ = v1123
	var v1153 int32
	_ = v1153
	var v1154, v1154__h uint64
	_, _ = v1154, v1154__h
	var v1156, v1156__h uint64
	_, _ = v1156, v1156__h
	var v1162 int32
	_ = v1162
	var v1173 int32
	_ = v1173
	var v1211 int32
	_ = v1211
	var v1216 int32
	_ = v1216
	var v1246 int32
	_ = v1246
	var v1252 int32
	_ = v1252
	var v1261 int32
	_ = v1261
	var v1311 int32
	_ = v1311
	var v1321 int32
	_ = v1321
	var v1343 int64
	_ = v1343
	var v1348 int32
	_ = v1348
	var v1349 int32
	_ = v1349
	var v1350 int32
	_ = v1350
	var v1355 int32
	_ = v1355
	var v1361 int64
	_ = v1361
	var v1385 int32
	_ = v1385
	var v1386 int32
	_ = v1386
	var v1389 int64
	_ = v1389
	var v1390 int64
	_ = v1390
	var v1392 int64
	_ = v1392
	var v1394 int64
	_ = v1394
	var v1395 int64
	_ = v1395
	var v1396 int64
	_ = v1396
	var v1399 int64
	_ = v1399
	var v1402 int64
	_ = v1402
	var v1403 int32
	_ = v1403
	var v1407 int32
	_ = v1407
	var v1408 int32
	_ = v1408
	var v1410 int32
	_ = v1410
	var v1417 int32
	_ = v1417
	var v1428 int64
	_ = v1428
	var v1455 int32
	_ = v1455
	var v1458 int32
	_ = v1458
	var v1460 int32
	_ = v1460
	var v1461 int32
	_ = v1461
	var v1507 int32
	_ = v1507
	var v1550 int32
	_ = v1550
	var v1555 int32
	_ = v1555
	var v1562 int32
	_ = v1562
	var v1592 int32
	_ = v1592
	var v1593, v1593__h uint64
	_, _ = v1593, v1593__h
	var v1595, v1595__h uint64
	_, _ = v1595, v1595__h
	var v1601 int32
	_ = v1601
	var v1612 int32
	_ = v1612
	var v1650 int32
	_ = v1650
	var v1655 int32
	_ = v1655
	var v1685 int32
	_ = v1685
	var v1691 int32
	_ = v1691
	var v1700 int32
	_ = v1700
	var v1741 int32
	_ = v1741
	var v1753 int32
	_ = v1753
	var v1787 int32
	_ = v1787
	var v1797 int32
	_ = v1797
	v30, v30__h = 0x0, 0x0
	v40 = m.G0
	v42 = v40 - int32(1392)
	m.G0 = v42
	v44 = int32(-173)
	if l0 == int32(0) {
		v1797 = v44
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v42 + int32(1392)
	return v1797
L2:
	;
	if l2 <= int32(0) {
		v1797 = v44
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l4 <= int32(0) {
		v1797 = v44
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l6 < int32(0) {
		v1797 = v44
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if base.Ui32(l7-int32(1)) < base.Ui32(int32(20)) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v62 = v58 - int32(1)
	if base.Ui32(v62) <= base.Ui32(int32(19)) {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	v58 = l7
	goto L9
L8:
	;
	v58 = int32(0)
	goto L9
L9:
	;
	goto L6
L10:
	;
	if v70 < int32(0) {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62<<(uint(int32(2))%32)+int32(15988176))), 0, 4)))
	v70 = v69
	goto L13
L12:
	;
	v70 = int32(-173)
	goto L13
L13:
	;
	goto L10
L14:
	;
	v1797 = v70
	goto L1
L15:
	;
	goto L16
L16:
	;
	v73 = int32(-192)
	if v70 == int32(0) {
		v1797 = v73
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v79 = v58 - int32(1)
	if base.Ui32(v79) <= base.Ui32(int32(19)) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	if v87 < int32(0) {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79<<(uint(int32(2))%32)+int32(15988256))), 0, 4)))
	v87 = v86
	goto L21
L20:
	;
	v87 = int32(-173)
	goto L21
L21:
	;
	goto L18
L22:
	;
	v1797 = v87
	goto L1
L23:
	;
	goto L24
L24:
	;
	if v87 == int32(0) {
		v1797 = v73
		goto L1
	} else {
		goto L25
	}
L25:
	;
	v93 = int32(1)
	v94 = l2 + v87 - v93
	v95 = base.I32_rem_u_s(v94, v87)
	v96 = v94 - v95
	v99 = l4 + v87 - v93
	v100 = base.I32_rem_u_s(v99, v87)
	v101 = v99 - v100
	v102 = v96 + v101
	v103 = base.I32_div_u_s(v102, v87)
	v106 = v87 + v102
	if base.Ui32(v106) < base.Ui32(int32(1025)) {
		v114 = v42 + int32(128)
		goto L26
	} else {
		goto L27
	}
L26:
	;
	if v87 != 0 {
		goto L31
	} else {
		goto L32
	}
L27:
	;
	v109 = F_wolfSSL_Malloc(m, v106)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	return int32(0)
L29:
	;
	if v109 != 0 {
		v114 = v109
		goto L26
	} else {
		goto L30
	}
L30:
	;
	v1797 = int32(-125)
	goto L1
L31:
	;
	base.MemoryFill(m, v114, l8, v87)
	goto L33
L32:
	;
	goto L33
L33:
	;
	v116 = v87 + v114
	if v100 == v99 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	if v94 == v95 {
		goto L43
	} else {
		goto L44
	}
L35:
	;
	v118 = int32(0)
	if v101 != int32(1) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v134 = v118
	goto L39
L37:
	;
	v191 = v118
	goto L38
L38:
	;
	v222 = base.I32_rem_u_s(v191, l4)
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v222)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v116)), 0, 1))) = uint8(v224)
	goto L34
L39:
	;
	v164 = v134 + v116
	v165 = base.I32_rem_u_s(v134, l4)
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v165)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))) = uint8(v167)
	v169 = int32(1)
	v173 = base.I32_rem_u_s(v134+v169, l4)
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v173)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164+v169)), 0, 1))) = uint8(v175)
	v178 = v134 + int32(2)
	if v101&int32(-2) != v178 {
		v134 = v178
		goto L39
	} else {
		goto L41
	}
L40:
	;
	if v101&int32(1) == int32(0) {
		goto L34
	} else {
		goto L42
	}
L41:
	;
	goto L40
L42:
	;
	v191 = v178
	goto L38
L43:
	;
	if l6 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L44:
	;
	v266 = v101 + v116
	v267 = int32(0)
	if v96 != int32(1) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v283 = v267
	goto L48
L46:
	;
	v340 = v267
	goto L47
L47:
	;
	v371 = base.I32_rem_u_s(v340, l2)
	v373 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v371)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266+v340)), 0, 1))) = uint8(v373)
	goto L43
L48:
	;
	v313 = v266 + v283
	v314 = base.I32_rem_u_s(v283, l2)
	v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v314)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 1))) = uint8(v316)
	v318 = int32(1)
	v322 = base.I32_rem_u_s(v283+v318, l2)
	v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v322)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313+v318)), 0, 1))) = uint8(v324)
	v327 = v283 + int32(2)
	if v96&int32(-2) != v327 {
		v283 = v327
		goto L48
	} else {
		goto L50
	}
L49:
	;
	if v96&int32(1) == int32(0) {
		goto L43
	} else {
		goto L51
	}
L50:
	;
	goto L49
L51:
	;
	v340 = v327
	goto L47
L52:
	;
	if v114 == v42+int32(128) {
		v1797 = v1753
		goto L1
	} else {
		goto L215
	}
L53:
	;
	v1753 = int32(0)
	goto L52
L54:
	;
	goto L55
L55:
	;
	v417 = v87 + v114
	v418 = int32(2)
	v419 = int32(base.Ui32(v87) >> (uint(v418) % 32))
	v420 = int32(1)
	v424 = int32(4)
	v429 = v419 & int32(536870908)
	v438 = v419 << (uint(v418) % 32)
	v439 = v438 + v42
	v440 = int32(8)
	v444 = v87 * v103
	v446 = int32(base.Ui32(v444) >> (uint(v418) % 32))
	v448 = v446 & int32(1073741820)
	v455 = v70 + v420
	v458 = base.B2i32(base.Ui32(v444) < base.Ui32(int32(16)))
	v459 = l0
	v465 = l6
	goto L56
L56:
	;
	v502 = F_wc_HashInit_ex(m, v42+int32(1152), v58, int32(0), int32(-2))
	mBase = m.M
	goto L58
L57:
	;
	v1753 = v1741
	goto L52
L58:
	;
	if v502 != 0 {
		v1753 = v502
		goto L52
	} else {
		goto L59
	}
L59:
	;
	v504 = v42 + int32(1152)
	v506 = int32(-173)
	if v504 == int32(0) {
		v525 = v506
		goto L61
	} else {
		goto L62
	}
L60:
	;
	if v527 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L61:
	;
	v527 = v525
	goto L60
L62:
	;
	if v106 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v510 = v114
	goto L65
L64:
	;
	v510 = int32(1)
	goto L65
L65:
	;
	if v510 == int32(0) {
		v525 = v506
		goto L61
	} else {
		goto L66
	}
L66:
	;
	switch v58 - int32(1) {
	case 0, 1, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19:
		v525 = int32(-232)
		goto L61
	case 2:
		goto L75
	case 3:
		goto L74
	case 4:
		goto L73
	case 5:
		goto L72
	case 6:
		goto L71
	case 7:
		goto L70
	case 15:
		goto L69
	case 16:
		goto L68
	default:
		goto L67
	}
L67:
	;
	v525 = int32(-173)
	goto L61
L68:
	;
	v523 = F_wc_Sha512Update(m, v504, v114, v106)
	mBase = m.M
	v527 = v523
	goto L60
L69:
	;
	v522 = F_wc_Sha512Update(m, v504, v114, v106)
	mBase = m.M
	v527 = v522
	goto L60
L70:
	;
	v521 = F_wc_Sha512Update(m, v504, v114, v106)
	mBase = m.M
	v527 = v521
	goto L60
L71:
	;
	v520 = F_wc_Sha512Update(m, v504, v114, v106)
	mBase = m.M
	v527 = v520
	goto L60
L72:
	;
	v519 = F_wc_Sha256Update(m, v504, v114, v106)
	mBase = m.M
	v527 = v519
	goto L60
L73:
	;
	v518 = F_wc_Sha256Update(m, v504, v114, v106)
	mBase = m.M
	v527 = v518
	goto L60
L74:
	;
	v517 = F_wc_ShaUpdate(m, v504, v114, v106)
	mBase = m.M
	v527 = v517
	goto L60
L75:
	;
	v516 = F_wc_Md5Update(m, v504, v114, v106)
	mBase = m.M
	v527 = v516
	goto L60
L76:
	;
	v531 = v42 + int32(1152)
	v533 = int32(-173)
	if v531 == int32(0) {
		v550 = v533
		goto L80
	} else {
		goto L81
	}
L77:
	;
	v553 = v527
	goto L78
L78:
	;
	if int32(2) <= l5 {
		goto L92
	} else {
		goto L93
	}
L79:
	;
	v553 = v552
	goto L78
L80:
	;
	v552 = v550
	goto L79
L81:
	;
	if v42 == int32(0) {
		v550 = v533
		goto L80
	} else {
		goto L82
	}
L82:
	;
	switch v58 - int32(1) {
	case 0, 1, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19:
		v550 = int32(-232)
		goto L80
	case 2:
		goto L91
	case 3:
		goto L90
	case 4:
		goto L89
	case 5:
		goto L88
	case 6:
		goto L87
	case 7:
		goto L86
	case 15:
		goto L85
	case 16:
		goto L84
	default:
		goto L83
	}
L83:
	;
	v550 = int32(-173)
	goto L80
L84:
	;
	v548 = F_wc_Sha512_256Final(m, v531, v42)
	mBase = m.M
	v552 = v548
	goto L79
L85:
	;
	v547 = F_wc_Sha512_224Final(m, v531, v42)
	mBase = m.M
	v552 = v547
	goto L79
L86:
	;
	v546 = F_wc_Sha512Final(m, v531, v42)
	mBase = m.M
	v552 = v546
	goto L79
L87:
	;
	v545 = F_wc_Sha384Final(m, v531, v42)
	mBase = m.M
	v552 = v545
	goto L79
L88:
	;
	v544 = F_wc_Sha256Final(m, v531, v42)
	mBase = m.M
	v552 = v544
	goto L79
L89:
	;
	v543 = F_wc_Sha224Final(m, v531, v42)
	mBase = m.M
	v552 = v543
	goto L79
L90:
	;
	v542 = F_wc_ShaFinal(m, v531, v42)
	mBase = m.M
	v552 = v542
	goto L79
L91:
	;
	v541 = F_wc_Md5Final(m, v531, v42)
	mBase = m.M
	v552 = v541
	goto L79
L92:
	;
	v558 = l5 - v420
	v565 = v553
	goto L95
L93:
	;
	v655 = v553
	goto L94
L94:
	;
	v686 = v42 + int32(1152)
	if v686 == int32(0) {
		goto L131
	} else {
		goto L132
	}
L95:
	;
	if v565 != 0 {
		v643 = v565
		goto L97
	} else {
		goto L98
	}
L96:
	;
	v655 = v643
	goto L94
L97:
	;
	v645 = v558 - int32(1)
	if v645 != 0 {
		v558 = v645
		v565 = v643
		goto L95
	} else {
		goto L129
	}
L98:
	;
	v596 = v42 + int32(1152)
	v598 = int32(-173)
	if v596 == int32(0) {
		v617 = v598
		goto L100
	} else {
		goto L101
	}
L99:
	;
	if v619 != 0 {
		v643 = v619
		goto L97
	} else {
		goto L115
	}
L100:
	;
	v619 = v617
	goto L99
L101:
	;
	if v70 != 0 {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v602 = v42
	goto L104
L103:
	;
	v602 = int32(1)
	goto L104
L104:
	;
	if v602 == int32(0) {
		v617 = v598
		goto L100
	} else {
		goto L105
	}
L105:
	;
	switch v58 - int32(1) {
	case 0, 1, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19:
		v617 = int32(-232)
		goto L100
	case 2:
		goto L114
	case 3:
		goto L113
	case 4:
		goto L112
	case 5:
		goto L111
	case 6:
		goto L110
	case 7:
		goto L109
	case 15:
		goto L108
	case 16:
		goto L107
	default:
		goto L106
	}
L106:
	;
	v617 = int32(-173)
	goto L100
L107:
	;
	v615 = F_wc_Sha512Update(m, v596, v42, v70)
	mBase = m.M
	v619 = v615
	goto L99
L108:
	;
	v614 = F_wc_Sha512Update(m, v596, v42, v70)
	mBase = m.M
	v619 = v614
	goto L99
L109:
	;
	v613 = F_wc_Sha512Update(m, v596, v42, v70)
	mBase = m.M
	v619 = v613
	goto L99
L110:
	;
	v612 = F_wc_Sha512Update(m, v596, v42, v70)
	mBase = m.M
	v619 = v612
	goto L99
L111:
	;
	v611 = F_wc_Sha256Update(m, v596, v42, v70)
	mBase = m.M
	v619 = v611
	goto L99
L112:
	;
	v610 = F_wc_Sha256Update(m, v596, v42, v70)
	mBase = m.M
	v619 = v610
	goto L99
L113:
	;
	v609 = F_wc_ShaUpdate(m, v596, v42, v70)
	mBase = m.M
	v619 = v609
	goto L99
L114:
	;
	v608 = F_wc_Md5Update(m, v596, v42, v70)
	mBase = m.M
	v619 = v608
	goto L99
L115:
	;
	v621 = v42 + int32(1152)
	v623 = int32(-173)
	if v621 == int32(0) {
		v640 = v623
		goto L117
	} else {
		goto L118
	}
L116:
	;
	v643 = v642
	goto L97
L117:
	;
	v642 = v640
	goto L116
L118:
	;
	if v42 == int32(0) {
		v640 = v623
		goto L117
	} else {
		goto L119
	}
L119:
	;
	switch v58 - int32(1) {
	case 0, 1, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19:
		v640 = int32(-232)
		goto L117
	case 2:
		goto L128
	case 3:
		goto L127
	case 4:
		goto L126
	case 5:
		goto L125
	case 6:
		goto L124
	case 7:
		goto L123
	case 15:
		goto L122
	case 16:
		goto L121
	default:
		goto L120
	}
L120:
	;
	v640 = int32(-173)
	goto L117
L121:
	;
	v638 = F_wc_Sha512_256Final(m, v621, v42)
	mBase = m.M
	v642 = v638
	goto L116
L122:
	;
	v637 = F_wc_Sha512_224Final(m, v621, v42)
	mBase = m.M
	v642 = v637
	goto L116
L123:
	;
	v636 = F_wc_Sha512Final(m, v621, v42)
	mBase = m.M
	v642 = v636
	goto L116
L124:
	;
	v635 = F_wc_Sha384Final(m, v621, v42)
	mBase = m.M
	v642 = v635
	goto L116
L125:
	;
	v634 = F_wc_Sha256Final(m, v621, v42)
	mBase = m.M
	v642 = v634
	goto L116
L126:
	;
	v633 = F_wc_Sha224Final(m, v621, v42)
	mBase = m.M
	v642 = v633
	goto L116
L127:
	;
	v632 = F_wc_ShaFinal(m, v621, v42)
	mBase = m.M
	v642 = v632
	goto L116
L128:
	;
	v631 = F_wc_Md5Final(m, v621, v42)
	mBase = m.M
	v642 = v631
	goto L116
L129:
	;
	goto L96
L130:
	;
	if v655 != 0 {
		v1753 = v655
		goto L52
	} else {
		goto L142
	}
L131:
	;
	goto L130
L132:
	;
	switch v58 - int32(1) {
	case 0, 1, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19:
		goto L131
	case 2:
		goto L141
	case 3:
		goto L140
	case 4:
		goto L139
	case 5:
		goto L138
	case 6:
		goto L137
	case 7:
		goto L136
	case 15:
		goto L135
	case 16:
		goto L134
	default:
		goto L133
	}
L133:
	;
	goto L131
L134:
	;
	F_wc_Sha512_224Free(m, v686)
	mBase = m.M
	goto L130
L135:
	;
	F_wc_Sha512_224Free(m, v686)
	mBase = m.M
	goto L130
L136:
	;
	F_wc_Sha512Free(m, v686)
	mBase = m.M
	goto L130
L137:
	;
	F_wc_Sha512Free(m, v686)
	mBase = m.M
	goto L130
L138:
	;
	F_wc_Sha224Free(m, v686)
	mBase = m.M
	goto L130
L139:
	;
	F_wc_Sha224Free(m, v686)
	mBase = m.M
	goto L130
L140:
	;
	goto L130
L141:
	;
	goto L130
L142:
	;
	v712 = int32(0)
	if base.Ui32(v70) <= base.Ui32(v465) {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v716 = int32(-1)
	goto L145
L144:
	;
	v716 = v712
	goto L145
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1152, 4))) = v716
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1152, 4)))
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1152, 4)))
	v724 = v718&v70 | v465&(v720^int32(-1))
	if v724 != 0 {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	base.MemoryCopy(m, v459, v42, v724)
	goto L148
L147:
	;
	goto L148
L148:
	;
	v726 = v465 - v724
	if v726 == int32(0) {
		v1753 = v712
		goto L52
	} else {
		goto L149
	}
L149:
	;
	if base.Ui32(v87) <= base.Ui32(v70) {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	if v419 == int32(0) {
		goto L159
	} else {
		goto L160
	}
L151:
	;
	if (v87-v70)&v420 != 0 {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v730 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v70)), 0, 1))) = uint8(v730)
	v732 = v455
	goto L154
L153:
	;
	v732 = v70
	goto L154
L154:
	;
	if v87 == v455 {
		goto L150
	} else {
		goto L155
	}
L155:
	;
	v742 = v732
	goto L156
L156:
	;
	v772 = v742 + v42
	v773 = base.I32_rem_u_s(v742, v70)
	v775 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v773)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v772)), 0, 1))) = uint8(v775)
	v777 = int32(1)
	v781 = base.I32_rem_u_s(v742+v777, v70)
	v783 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v781)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v772+v777)), 0, 1))) = uint8(v783)
	v786 = v742 + int32(2)
	if v87 != v786 {
		v742 = v786
		goto L156
	} else {
		goto L158
	}
L157:
	;
	goto L150
L158:
	;
	goto L157
L159:
	;
	if v446 == int32(0) {
		goto L176
	} else {
		goto L177
	}
L160:
	;
	if base.Ui32(int32(16)) <= base.Ui32(v87) {
		goto L162
	} else {
		goto L163
	}
L161:
	;
	v1021 = v419 - v420
	v1028 = v439 - v424
	goto L172
L162:
	;
	v834 = v429
	v841 = v42
	goto L165
L163:
	;
	v891 = int32(0)
	goto L164
L164:
	;
	v929 = v419 - v891
	v934 = v42 + v891<<(uint(int32(2))%32)
	goto L169
L165:
	;
	v871 = int32(0)
	base.Simd_p_fx41(m, v841, v30, v30__h)
	v880 = v834 - int32(4)
	if v880 != 0 {
		v834 = v880
		v841 = v841 + int32(16)
		goto L165
	} else {
		goto L167
	}
L166:
	;
	if v429 == v419 {
		goto L161
	} else {
		goto L168
	}
L167:
	;
	goto L166
L168:
	;
	v891 = v429
	goto L164
L169:
	;
	v964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v934)), 0, 4)))
	v970 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v934)), 0, 4))) = int32(base.Ui32((v964^base.I32_rotr(v964, int32(16)))&int32(-16711936))>>(uint(v970)%32)) ^ base.I32_rotr(v964, v970)
	v979 = v929 - int32(1)
	if v979 != 0 {
		v929 = v979
		v934 = v934 + int32(4)
		goto L169
	} else {
		goto L171
	}
L170:
	;
	goto L161
L171:
	;
	goto L170
L172:
	;
	v1058 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 0, 4)))
	v1060 = v1058 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 0, 4))) = v1060
	if v1021 == int32(0) {
		goto L159
	} else {
		goto L174
	}
L173:
	;
	goto L159
L174:
	;
	if v1060 == int32(0) {
		v1021 = v1021 - int32(1)
		v1028 = v1028 - int32(4)
		goto L172
	} else {
		goto L175
	}
L175:
	;
	goto L173
L176:
	;
	if base.B2i32(v419 == int32(0))|base.B2i32(base.Ui32(v102) < base.Ui32(v87)) == int32(0) {
		goto L188
	} else {
		goto L189
	}
L177:
	;
	v1111 = int32(0)
	if v458 == v1111 {
		goto L178
	} else {
		goto L179
	}
L178:
	;
	v1116 = v448
	v1123 = v116
	goto L181
L179:
	;
	v1173 = v1111
	goto L180
L180:
	;
	v1211 = v446 - v1173
	v1216 = v417 + v1173<<(uint(int32(2))%32)
	goto L185
L181:
	;
	v1153 = int32(0)
	base.Simd_p_fx41(m, v1123, v30, v30__h)
	v1162 = v1116 - int32(4)
	if v1162 != 0 {
		v1116 = v1162
		v1123 = v1123 + int32(16)
		goto L181
	} else {
		goto L183
	}
L182:
	;
	if v448 == v446 {
		goto L176
	} else {
		goto L184
	}
L183:
	;
	goto L182
L184:
	;
	v1173 = v448
	goto L180
L185:
	;
	v1246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 0, 4)))
	v1252 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 0, 4))) = int32(base.Ui32((v1246^base.I32_rotr(v1246, int32(16)))&int32(-16711936))>>(uint(v1252)%32)) ^ base.I32_rotr(v1246, v1252)
	v1261 = v1211 - int32(1)
	if v1261 != 0 {
		v1211 = v1261
		v1216 = v1216 + int32(4)
		goto L185
	} else {
		goto L187
	}
L186:
	;
	goto L176
L187:
	;
	goto L186
L188:
	;
	v1311 = int32(0)
	v1321 = v438 + v87 + v114 - v440
	goto L191
L189:
	;
	goto L190
L190:
	;
	if v446 == int32(0) {
		goto L202
	} else {
		goto L203
	}
L191:
	;
	v1343 = int64(0)
	if v419 != int32(1) {
		goto L194
	} else {
		goto L195
	}
L192:
	;
	goto L190
L193:
	;
	v1507 = v1311 + int32(1)
	if base.Ui32(v1507) < base.Ui32(v103) {
		v1311 = v1507
		v1321 = v87 + v1321
		goto L191
	} else {
		goto L201
	}
L194:
	;
	v1348 = v439 - v440
	v1349 = v419 & int32(536870910)
	v1350 = v419
	v1355 = v1321
	v1361 = v1343
	goto L197
L195:
	;
	v1417 = v419
	v1428 = v1343
	goto L196
L196:
	;
	v1455 = v1417<<(uint(int32(2))%32) - int32(4)
	v1458 = v1455 + (v116 + v1311*v87)
	v1460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1455+v42)), 0, 4)))
	v1461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1458)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1458)), 0, 4))) = v1460 + (v1461 + base.I32_wrap_i64(v1428))
	goto L193
L197:
	;
	v1385 = int32(4)
	v1386 = v1355 + v1385
	v1389 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1348+v1385)), 0, 4))))
	v1390 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 0, 4))))
	v1392 = v1389 + (v1361 + v1390)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 0, 4))) = uint32(v1392)
	v1394 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1348)), 0, 4))))
	v1395 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1355)), 0, 4))))
	v1396 = int64(32)
	v1399 = v1394 + (v1395 + int64(base.Ui64(v1392)>>(uint(v1396)%64)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1355)), 0, 4))) = uint32(v1399)
	v1402 = int64(base.Ui64(v1399) >> (uint(v1396) % 64))
	v1403 = int32(8)
	v1407 = int32(2)
	v1408 = v1350 - v1407
	v1410 = v1349 - v1407
	if v1410 != 0 {
		v1348 = v1348 - v1403
		v1349 = v1410
		v1350 = v1408
		v1355 = v1355 - v1403
		v1361 = v1402
		goto L197
	} else {
		goto L199
	}
L198:
	;
	if v87&v424 == int32(0) {
		goto L193
	} else {
		goto L200
	}
L199:
	;
	goto L198
L200:
	;
	v1417 = v1408
	v1428 = v1402
	goto L196
L201:
	;
	goto L192
L202:
	;
	v1741 = int32(0)
	if v1741 < v726 {
		v459 = v459 + v724
		v465 = v726
		goto L56
	} else {
		goto L214
	}
L203:
	;
	v1550 = int32(0)
	if v458 == v1550 {
		goto L204
	} else {
		goto L205
	}
L204:
	;
	v1555 = v448
	v1562 = v116
	goto L207
L205:
	;
	v1612 = v1550
	goto L206
L206:
	;
	v1650 = v446 - v1612
	v1655 = v417 + v1612<<(uint(int32(2))%32)
	goto L211
L207:
	;
	v1592 = int32(0)
	base.Simd_p_fx41(m, v1562, v30, v30__h)
	v1601 = v1555 - int32(4)
	if v1601 != 0 {
		v1555 = v1601
		v1562 = v1562 + int32(16)
		goto L207
	} else {
		goto L209
	}
L208:
	;
	if v448 == v446 {
		goto L202
	} else {
		goto L210
	}
L209:
	;
	goto L208
L210:
	;
	v1612 = v448
	goto L206
L211:
	;
	v1685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1655)), 0, 4)))
	v1691 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1655)), 0, 4))) = int32(base.Ui32((v1685^base.I32_rotr(v1685, int32(16)))&int32(-16711936))>>(uint(v1691)%32)) ^ base.I32_rotr(v1685, v1691)
	v1700 = v1650 - int32(1)
	if v1700 != 0 {
		v1650 = v1700
		v1655 = v1655 + int32(4)
		goto L211
	} else {
		goto L213
	}
L212:
	;
	goto L202
L213:
	;
	goto L212
L214:
	;
	goto L57
L215:
	;
	F_wolfSSL_Free(m, v114)
	mBase = m.M
	v1787 = m.ExcPending
	if v1787 != 0 {
		goto L28
	} else {
		goto L216
	}
L216:
	;
	v1797 = v1753
	goto L1
}
func F_wc_PKCS12_parse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v9 = F_wc_PKCS12_parse_ex(m, l0, l1, l2, l3, l4, l5, l6, int32(0))
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return v9
	}
}

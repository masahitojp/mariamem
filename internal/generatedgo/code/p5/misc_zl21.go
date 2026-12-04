package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL21loc_read_query_resultP8st_mysql(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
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
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int64
	_ = v72
	var v74 int32
	_ = v74
	var v75 int64
	_ = v75
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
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
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 412, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 412, 4))) = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 548, 4)))
	if v12 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v59
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = v62
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4))) = v64
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 544, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4))) = v67
	if v67 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 544, 4)))
	if v15 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v12
	goto L6
L4:
	;
	v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 611, 2))) = uint16(v47)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 607, 4))) = v49
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = v51
	F_my_free(m, v7)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L13
	} else {
		goto L14
	}
L5:
	;
	goto L4
L6:
	;
	v23 = l0 + int32(95)
	v24 = v11 + int32(32)
	v25 = int32(511)
	goto L9
L8:
	;
	v41 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v41)
	goto L5
L9:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v27)
	if v27 == int32(0) {
		goto L5
	} else {
		goto L11
	}
L10:
	;
	goto L8
L11:
	;
	v31 = int32(1)
	v32 = v23 + v31
	v36 = v25 - v31
	if v36 != 0 {
		v23 = v32
		v24 = v24 + v31
		v25 = v36
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	return int32(0)
L14:
	;
	return int32(1)
L15:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 8))) = v72
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 704, 8))) = v75
	goto L17
L16:
	;
	goto L17
L17:
	;
	v77 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 95, 1))) = uint8(v77)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v77
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550824, 0, 4)))
	v85 = F_strcpy(m, l0+int32(607), v84)
	mBase = m.M
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = int32(0)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 32, 1))))
	if v89 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 956, 4)))
	goto L24
L20:
	;
	v122 = v88
	goto L21
L21:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 544, 4)))
	if v123 != 0 {
		goto L31
	} else {
		goto L32
	}
L22:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 956, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = v119
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	v122 = v121
	goto L21
L23:
	;
	goto L22
L24:
	;
	v95 = v90
	v96 = v88 + int32(32)
	v97 = int32(511)
	goto L27
L26:
	;
	v113 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 1))) = uint8(v113)
	goto L23
L27:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))) = uint8(v99)
	if v99 == int32(0) {
		goto L23
	} else {
		goto L29
	}
L28:
	;
	goto L26
L29:
	;
	v103 = int32(1)
	v104 = v95 + v103
	v108 = v97 - v103
	if v108 != 0 {
		v95 = v104
		v96 = v96 + v103
		v97 = v108
		goto L27
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 408, 4))) = v7
	return int32(0)
L32:
	;
	goto L33
L33:
	;
	F_my_free(m, v7)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L13
	} else {
		goto L34
	}
L34:
	;
	return int32(0)
}
func F__ZL21lock_rec_add_to_queueRK21conflicting_lock_infojRK11hash_cell_t9page_id_tPKhmP12dict_index_tP5trx_tbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	mBase := m.M
	_ = mBase
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v47 int64
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v132 int32
	_ = v132
	var v135 int64
	_ = v135
	var v137 int32
	_ = v137
	var v141 int64
	_ = v141
	var v143 int32
	_ = v143
	var v160 int32
	_ = v160
	var v164 int64
	_ = v164
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v194 int32
	_ = v194
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v218 int64
	_ = v218
	var v221 int32
	_ = v221
	var v237 int32
	_ = v237
	var v238 int64
	_ = v238
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v280 int32
	_ = v280
	var v292 int32
	_ = v292
	var v299 int32
	_ = v299
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v371 int32
	_ = v371
	var v383 int32
	_ = v383
	var v389 int32
	_ = v389
	var v396 int32
	_ = v396
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v416 int32
	_ = v416
	var v421 int32
	_ = v421
	var v428 int32
	_ = v428
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v453 int32
	_ = v453
	var v465 int32
	_ = v465
	var v472 int32
	_ = v472
	var v484 int32
	_ = v484
	var v489 int32
	_ = v489
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v502 int32
	_ = v502
	var v506 int32
	_ = v506
	var v510 int32
	_ = v510
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v532 int32
	_ = v532
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v544 int32
	_ = v544
	var v556 int32
	_ = v556
	var v562 int32
	_ = v562
	var v569 int32
	_ = v569
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v589 int32
	_ = v589
	var v599 int32
	_ = v599
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v624 int32
	_ = v624
	var v636 int32
	_ = v636
	var v643 int32
	_ = v643
	var v655 int32
	_ = v655
	var v660 int32
	_ = v660
	var v666 int32
	_ = v666
	var v668 int32
	_ = v668
	var v673 int32
	_ = v673
	var v677 int32
	_ = v677
	var v681 int32
	_ = v681
	var v687 int32
	_ = v687
	var v690 int32
	_ = v690
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v703 int32
	_ = v703
	var v706 int32
	_ = v706
	var v709 int32
	_ = v709
	var v715 int32
	_ = v715
	var v727 int32
	_ = v727
	var v733 int32
	_ = v733
	var v740 int32
	_ = v740
	var v747 int32
	_ = v747
	var v770 int32
	_ = v770
	var v771 int32
	_ = v771
	if l5 != int32(1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v770 = F__Z15lock_rec_createRK21conflicting_lock_infoj9page_id_tPKhmP12dict_index_tP5trx_tb(m, l0, v24, l3, l4, l5, l6, l7, l8)
	mBase = m.M
	v771 = m.ExcPending
	if v771 != 0 {
		goto L124
	} else {
		goto L238
	}
L2:
	;
	v24 = l1
	goto L4
L3:
	;
	v24 = l1 & int32(-1537)
	goto L4
L4:
	;
	if v24&int32(256) != 0 {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if l2 == int32(0) {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v31 = l2
	goto L7
L7:
	;
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 40, 8)))
	if l3 != v47 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v52 = int32(3)
	v54 = int32(1)
	v56 = base.B2i32(l1&int32(519) == v52) & base.B2i32(l5 != v54)
	v58 = int32(base.Ui32(l5) >> (uint(v52) % 32))
	v62 = v54 << (uint(l5&int32(7)) % 32)
	v64 = v31
	v72 = int32(0)
	goto L13
L9:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 4)))
	if v49 != 0 {
		v31 = v49
		goto L7
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	goto L8
L12:
	;
	goto L1
L13:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 48, 4)))
	if base.Ui32(v81) <= base.Ui32(l5) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v137 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L15:
	;
	v115 = v64
	goto L32
L16:
	;
	v112 = v72
	goto L15
L17:
	;
	goto L18
L18:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v58)), 64, 1))))
	if v62&v84 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v112 = v72
	goto L15
L20:
	;
	goto L21
L21:
	;
	if v56 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 56, 4)))
	if v99&int32(256) == int32(0) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	if v90 != l7 {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 56, 4)))
	if v93&int32(774) == int32(2) {
		v112 = int32(1)
		goto L15
	} else {
		goto L25
	}
L25:
	;
	goto L22
L26:
	;
	v112 = v72
	goto L15
L27:
	;
	goto L28
L28:
	;
	if v72&v56 == int32(0) {
		goto L1
	} else {
		goto L29
	}
L29:
	;
	if v99&int32(512) == int32(0) {
		goto L1
	} else {
		goto L30
	}
L30:
	;
	v112 = int32(1)
	goto L15
L31:
	;
	goto L14
L32:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
	if v132 == int32(0) {
		goto L31
	} else {
		goto L34
	}
L33:
	;
	v64 = v132
	v72 = v112
	goto L13
L34:
	;
	v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 40, 8)))
	if v135 != l3 {
		v115 = v132
		goto L32
	} else {
		goto L35
	}
L35:
	;
	goto L33
L36:
	;
	if v174 == v31 {
		goto L1
	} else {
		goto L48
	}
L37:
	;
	v174 = int32(0)
	goto L36
L38:
	;
	goto L39
L39:
	;
	v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 40, 8)))
	v143 = v137
	goto L40
L40:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 16, 4)))
	if v160 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v174 = v160
	goto L36
L42:
	;
	v174 = int32(0)
	goto L36
L43:
	;
	goto L44
L44:
	;
	v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 40, 8)))
	if v164 != v141 {
		v143 = v160
		goto L40
	} else {
		goto L45
	}
L45:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 48, 4)))
	if base.Ui32(v166) <= base.Ui32(l5) {
		v143 = v160
		goto L40
	} else {
		goto L46
	}
L46:
	;
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v58)), 64, 1))))
	if v62&v169 == int32(0) {
		v143 = v160
		goto L40
	} else {
		goto L47
	}
L47:
	;
	goto L41
L48:
	;
	v194 = v31
	goto L49
L49:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
	if v210 != l7 {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	if l8 != 0 {
		goto L65
	} else {
		goto L66
	}
L51:
	;
	goto L50
L52:
	;
	v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 40, 8)))
	v221 = v194
	goto L56
L53:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 56, 4)))
	if v212 != v24 {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194+int32(48))), 0, 4)))
	if base.Ui32(l5) < base.Ui32(v216) {
		goto L51
	} else {
		goto L55
	}
L55:
	;
	goto L52
L56:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 16, 4)))
	if v237 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	if v174 != v237 {
		v194 = v237
		goto L49
	} else {
		goto L62
	}
L58:
	;
	v238 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 40, 8)))
	if v238 != v218 {
		v221 = v237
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
	goto L60
L62:
	;
	goto L1
L63:
	;
	return
L64:
	;
	goto L129
L65:
	;
	goto L68
L66:
	;
	goto L67
L67:
	;
	goto L71
L68:
	;
	v242 = l7 + int32(88)
	v243 = F___pthread_mutex_unlock(m, v242)
	mBase = m.M
	goto L64
L71:
	;
	v248 = v210 + int32(88)
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))))
	if v255&int32(15) == int32(0) {
		goto L75
	} else {
		goto L76
	}
L72:
	;
	if v396 != 0 {
		goto L121
	} else {
		goto L122
	}
L74:
	;
	goto L72
L75:
	;
	v261 = int32(10)
	v263 = base.AtomicRmwCmpxchg32(m, v248, int32(4), int32(0), v261)
	v396 = v263 & v261
	goto L74
L76:
	;
	goto L77
L77:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 4, 4)))
	v269 = v267 & int32(1073741823)
	v270 = m.G1
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+int32(4))), 0, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 20, 4)))
	if v269 != v274 {
		goto L82
	} else {
		goto L83
	}
L78:
	;
	v396 = v389
	goto L74
L79:
	;
	v389 = v383
	goto L78
L80:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 16, 4))) = v359
	v362 = v273 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 12, 4))) = v362
	v365 = v210 + int32(104)
	if v359 != v362 {
		goto L117
	} else {
		goto L118
	}
L81:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 8, 4)))
	if v346 == int32(0) {
		v356 = v343
		goto L80
	} else {
		goto L113
	}
L82:
	;
	v299 = int32(56)
	if v269 == int32(1073741822) {
		v383 = v299
		goto L79
	} else {
		goto L89
	}
L83:
	;
	if v266&int32(8) == int32(0) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	if v266&int32(3) != int32(1) {
		goto L82
	} else {
		goto L87
	}
L85:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 20, 4)))
	if int32(0) <= v280 {
		goto L84
	} else {
		goto L86
	}
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 20, 4))) = int32(0)
	v343 = v267 & int32(1073741824)
	goto L81
L87:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v292) {
		v383 = int32(6)
		goto L79
	} else {
		goto L88
	}
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 20, 4))) = v292 + int32(1)
	v389 = int32(0)
	goto L78
L89:
	;
	if v269 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	if v266&int32(128) != 0 {
		goto L96
	} else {
		goto L97
	}
L91:
	;
	if v267 == int32(0) {
		goto L90
	} else {
		goto L94
	}
L92:
	;
	goto L93
L93:
	;
	v389 = int32(10)
	goto L78
L94:
	;
	if v266&int32(4) != 0 {
		goto L90
	} else {
		goto L95
	}
L95:
	;
	goto L93
L96:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 76, 4)))
	if v311 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L97:
	;
	v324 = v274
	goto L98
L98:
	;
	v329 = base.AtomicRmwCmpxchg32(m, v248, int32(4), v267, v324|v267&int32(1073741824))
	if v267 != v329 {
		goto L105
	} else {
		goto L106
	}
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 76, 4))) = int32(-12)
	goto L101
L100:
	;
	goto L101
L101:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 80, 4))) = v210 + int32(104)
	if v316 != 0 {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v322 = v274 | int32(-2147483648)
	goto L104
L103:
	;
	v322 = v274
	goto L104
L104:
	;
	v324 = v322
	goto L98
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 80, 4))) = int32(0)
	v333 = int32(12)
	if v266&v333 == v333 {
		goto L108
	} else {
		goto L109
	}
L106:
	;
	goto L107
L107:
	;
	if v266&int32(8) == int32(0) {
		v356 = v267
		goto L80
	} else {
		goto L112
	}
L108:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 8, 4)))
	if v337 != 0 {
		v383 = v299
		goto L79
	} else {
		goto L111
	}
L109:
	;
	goto L110
L110:
	;
	v389 = int32(10)
	goto L78
L111:
	;
	goto L110
L112:
	;
	v343 = v267
	goto L81
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 80, 4))) = int32(0)
	if v266&int32(4) != 0 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v355 = int32(56)
	goto L116
L115:
	;
	v355 = int32(10)
	goto L116
L116:
	;
	v389 = v355
	goto L78
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359-int32(4))), 0, 4))) = v365
	goto L119
L118:
	;
	goto L119
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 72, 4))) = v365
	v371 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 80, 4))) = v371
	if v356 == v371 {
		v383 = v371
		goto L79
	} else {
		goto L120
	}
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 20, 4))) = int32(0)
	v383 = int32(62)
	goto L79
L121:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v248)
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L124
	} else {
		goto L125
	}
L122:
	;
	goto L123
L123:
	;
	v402 = v194 + v58
	v403 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 64, 1))))
	v404 = v403 | v62
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 64, 1))) = uint8(v404)
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 1328, 4)))
	v408 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 1328, 4))) = v407 + v408
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 1332, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 1332, 4))) = v412 + v408
	goto L126
L124:
	;
	return
L125:
	;
	goto L123
L126:
	;
	v416 = F___pthread_mutex_unlock(m, v248)
	mBase = m.M
	goto L63
L129:
	;
	v421 = v210 + int32(88)
	v428 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 1))))
	if v428&int32(15) == int32(0) {
		goto L133
	} else {
		goto L134
	}
L130:
	;
	if v569 != 0 {
		goto L179
	} else {
		goto L180
	}
L132:
	;
	goto L130
L133:
	;
	v434 = int32(10)
	v436 = base.AtomicRmwCmpxchg32(m, v421, int32(4), int32(0), v434)
	v569 = v436 & v434
	goto L132
L134:
	;
	goto L135
L135:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 4)))
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 4, 4)))
	v442 = v440 & int32(1073741823)
	v443 = m.G1
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+int32(4))), 0, 4)))
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 20, 4)))
	if v442 != v447 {
		goto L140
	} else {
		goto L141
	}
L136:
	;
	v569 = v562
	goto L132
L137:
	;
	v562 = v556
	goto L136
L138:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 16, 4))) = v532
	v535 = v446 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 12, 4))) = v535
	v538 = v210 + int32(104)
	if v532 != v535 {
		goto L175
	} else {
		goto L176
	}
L139:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 8, 4)))
	if v519 == int32(0) {
		v529 = v516
		goto L138
	} else {
		goto L171
	}
L140:
	;
	v472 = int32(56)
	if v442 == int32(1073741822) {
		v556 = v472
		goto L137
	} else {
		goto L147
	}
L141:
	;
	if v439&int32(8) == int32(0) {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	if v439&int32(3) != int32(1) {
		goto L140
	} else {
		goto L145
	}
L143:
	;
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 20, 4)))
	if int32(0) <= v453 {
		goto L142
	} else {
		goto L144
	}
L144:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 20, 4))) = int32(0)
	v516 = v440 & int32(1073741824)
	goto L139
L145:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v465) {
		v556 = int32(6)
		goto L137
	} else {
		goto L146
	}
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 20, 4))) = v465 + int32(1)
	v562 = int32(0)
	goto L136
L147:
	;
	if v442 == int32(0) {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	if v439&int32(128) != 0 {
		goto L154
	} else {
		goto L155
	}
L149:
	;
	if v440 == int32(0) {
		goto L148
	} else {
		goto L152
	}
L150:
	;
	goto L151
L151:
	;
	v562 = int32(10)
	goto L136
L152:
	;
	if v439&int32(4) != 0 {
		goto L148
	} else {
		goto L153
	}
L153:
	;
	goto L151
L154:
	;
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 76, 4)))
	if v484 == int32(0) {
		goto L157
	} else {
		goto L158
	}
L155:
	;
	v497 = v447
	goto L156
L156:
	;
	v502 = base.AtomicRmwCmpxchg32(m, v421, int32(4), v440, v497|v440&int32(1073741824))
	if v440 != v502 {
		goto L163
	} else {
		goto L164
	}
L157:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 76, 4))) = int32(-12)
	goto L159
L158:
	;
	goto L159
L159:
	;
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 80, 4))) = v210 + int32(104)
	if v489 != 0 {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	v495 = v447 | int32(-2147483648)
	goto L162
L161:
	;
	v495 = v447
	goto L162
L162:
	;
	v497 = v495
	goto L156
L163:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 80, 4))) = int32(0)
	v506 = int32(12)
	if v439&v506 == v506 {
		goto L166
	} else {
		goto L167
	}
L164:
	;
	goto L165
L165:
	;
	if v439&int32(8) == int32(0) {
		v529 = v440
		goto L138
	} else {
		goto L170
	}
L166:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 8, 4)))
	if v510 != 0 {
		v556 = v472
		goto L137
	} else {
		goto L169
	}
L167:
	;
	goto L168
L168:
	;
	v562 = int32(10)
	goto L136
L169:
	;
	goto L168
L170:
	;
	v516 = v440
	goto L139
L171:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 80, 4))) = int32(0)
	if v439&int32(4) != 0 {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v528 = int32(56)
	goto L174
L173:
	;
	v528 = int32(10)
	goto L174
L174:
	;
	v562 = v528
	goto L136
L175:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532-int32(4))), 0, 4))) = v538
	goto L177
L176:
	;
	goto L177
L177:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 72, 4))) = v538
	v544 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 80, 4))) = v544
	if v529 == v544 {
		v556 = v544
		goto L137
	} else {
		goto L178
	}
L178:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 20, 4))) = int32(0)
	v556 = int32(62)
	goto L137
L179:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v421)
	mBase = m.M
	v574 = m.ExcPending
	if v574 != 0 {
		goto L124
	} else {
		goto L182
	}
L180:
	;
	goto L181
L181:
	;
	v575 = v194 + v58
	v576 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 64, 1))))
	v577 = v576 | v62
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 64, 1))) = uint8(v577)
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579)), 1328, 4)))
	v581 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579)), 1328, 4))) = v580 + v581
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 1332, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 1332, 4))) = v585 + v581
	goto L183
L182:
	;
	goto L181
L183:
	;
	v589 = F___pthread_mutex_unlock(m, v421)
	mBase = m.M
	goto L184
L184:
	;
	goto L186
L186:
	;
	v599 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))))
	if v599&int32(15) == int32(0) {
		goto L190
	} else {
		goto L191
	}
L187:
	;
	if v740 == int32(0) {
		goto L63
	} else {
		goto L236
	}
L189:
	;
	goto L187
L190:
	;
	v605 = int32(10)
	v607 = base.AtomicRmwCmpxchg32(m, v242, int32(4), int32(0), v605)
	v740 = v607 & v605
	goto L189
L191:
	;
	goto L192
L192:
	;
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4)))
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 4, 4)))
	v613 = v611 & int32(1073741823)
	v614 = m.G1
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614+int32(4))), 0, 4)))
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 20, 4)))
	if v613 != v618 {
		goto L197
	} else {
		goto L198
	}
L193:
	;
	v740 = v733
	goto L189
L194:
	;
	v733 = v727
	goto L193
L195:
	;
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 16, 4))) = v703
	v706 = v617 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 12, 4))) = v706
	v709 = l7 + int32(104)
	if v703 != v706 {
		goto L232
	} else {
		goto L233
	}
L196:
	;
	v690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 8, 4)))
	if v690 == int32(0) {
		v700 = v687
		goto L195
	} else {
		goto L228
	}
L197:
	;
	v643 = int32(56)
	if v613 == int32(1073741822) {
		v727 = v643
		goto L194
	} else {
		goto L204
	}
L198:
	;
	if v610&int32(8) == int32(0) {
		goto L199
	} else {
		goto L200
	}
L199:
	;
	if v610&int32(3) != int32(1) {
		goto L197
	} else {
		goto L202
	}
L200:
	;
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 20, 4)))
	if int32(0) <= v624 {
		goto L199
	} else {
		goto L201
	}
L201:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 20, 4))) = int32(0)
	v687 = v611 & int32(1073741824)
	goto L196
L202:
	;
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v636) {
		v727 = int32(6)
		goto L194
	} else {
		goto L203
	}
L203:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 20, 4))) = v636 + int32(1)
	v733 = int32(0)
	goto L193
L204:
	;
	if v613 == int32(0) {
		goto L206
	} else {
		goto L207
	}
L205:
	;
	if v610&int32(128) != 0 {
		goto L211
	} else {
		goto L212
	}
L206:
	;
	if v611 == int32(0) {
		goto L205
	} else {
		goto L209
	}
L207:
	;
	goto L208
L208:
	;
	v733 = int32(10)
	goto L193
L209:
	;
	if v610&int32(4) != 0 {
		goto L205
	} else {
		goto L210
	}
L210:
	;
	goto L208
L211:
	;
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 76, 4)))
	if v655 == int32(0) {
		goto L214
	} else {
		goto L215
	}
L212:
	;
	v668 = v618
	goto L213
L213:
	;
	v673 = base.AtomicRmwCmpxchg32(m, v242, int32(4), v611, v668|v611&int32(1073741824))
	if v611 != v673 {
		goto L220
	} else {
		goto L221
	}
L214:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 76, 4))) = int32(-12)
	goto L216
L215:
	;
	goto L216
L216:
	;
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 80, 4))) = l7 + int32(104)
	if v660 != 0 {
		goto L217
	} else {
		goto L218
	}
L217:
	;
	v666 = v618 | int32(-2147483648)
	goto L219
L218:
	;
	v666 = v618
	goto L219
L219:
	;
	v668 = v666
	goto L213
L220:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 80, 4))) = int32(0)
	v677 = int32(12)
	if v610&v677 == v677 {
		goto L223
	} else {
		goto L224
	}
L221:
	;
	goto L222
L222:
	;
	if v610&int32(8) == int32(0) {
		v700 = v611
		goto L195
	} else {
		goto L227
	}
L223:
	;
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 8, 4)))
	if v681 != 0 {
		v727 = v643
		goto L194
	} else {
		goto L226
	}
L224:
	;
	goto L225
L225:
	;
	v733 = int32(10)
	goto L193
L226:
	;
	goto L225
L227:
	;
	v687 = v611
	goto L196
L228:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 80, 4))) = int32(0)
	if v610&int32(4) != 0 {
		goto L229
	} else {
		goto L230
	}
L229:
	;
	v699 = int32(56)
	goto L231
L230:
	;
	v699 = int32(10)
	goto L231
L231:
	;
	v733 = v699
	goto L193
L232:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703-int32(4))), 0, 4))) = v709
	goto L234
L233:
	;
	goto L234
L234:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 72, 4))) = v709
	v715 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 80, 4))) = v715
	if v700 == v715 {
		v727 = v715
		goto L194
	} else {
		goto L235
	}
L235:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 20, 4))) = int32(0)
	v727 = int32(62)
	goto L194
L236:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v242)
	mBase = m.M
	v747 = m.ExcPending
	if v747 != 0 {
		goto L124
	} else {
		goto L237
	}
L237:
	;
	return
L238:
	;
	return
}
func F__ZL21my_xpath_parse_NCNameP11my_xpath_st(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int64
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int64
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int64
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int64
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int64
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	v4 = l0 + int32(20)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	switch v5 - int32(67) {
	case 0:
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
		if v21 != 0 {
			v54 = int32(0)
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			if v55 != int32(69) {
				v70 = v54
				return v70
			} else {
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
				if v58 != 0 {
					v70 = v54
					return v70
				} else {
					v60 = l0 + int32(20)
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v61
					v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v63
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v60, v65, v66)
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
						return int32(0)
					} else {
						v70 = int32(1)
						return v70
					}
				}
			}
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v22
			v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v24
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v4, v26, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				return int32(1)
			}
		}
	case 1:
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
		if v32 != 0 {
			v54 = int32(0)
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			if v55 != int32(69) {
				v70 = v54
				return v70
			} else {
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
				if v58 != 0 {
					v70 = v54
					return v70
				} else {
					v60 = l0 + int32(20)
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v61
					v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v63
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v60, v65, v66)
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
						return int32(0)
					} else {
						v70 = int32(1)
						return v70
					}
				}
			}
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v33
			v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v35
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v4, v37, v38)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return int32(0)
			} else {
				return int32(1)
			}
		}
	default:
		v54 = int32(0)
		v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		if v55 != int32(69) {
			v70 = v54
			return v70
		} else {
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			if v58 != 0 {
				v70 = v54
				return v70
			} else {
				v60 = l0 + int32(20)
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v61
				v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v63
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v60, v65, v66)
				mBase = m.M
				v68 = m.ExcPending
				if v68 != 0 {
					return int32(0)
				} else {
					v70 = int32(1)
					return v70
				}
			}
		}
	case 3:
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
		if v43 != 0 {
			v54 = int32(0)
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			if v55 != int32(69) {
				v70 = v54
				return v70
			} else {
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
				if v58 != 0 {
					v70 = v54
					return v70
				} else {
					v60 = l0 + int32(20)
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v61
					v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v63
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v60, v65, v66)
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
						return int32(0)
					} else {
						v70 = int32(1)
						return v70
					}
				}
			}
		} else {
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v44
			v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v46
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v4, v48, v49)
			mBase = m.M
			v51 = m.ExcPending
			if v51 != 0 {
				return int32(0)
			} else {
				return int32(1)
			}
		}
	case 38:
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
		if v8 != 0 {
			v54 = int32(0)
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			if v55 != int32(69) {
				v70 = v54
				return v70
			} else {
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
				if v58 != 0 {
					v70 = v54
					return v70
				} else {
					v60 = l0 + int32(20)
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v61
					v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v63
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v60, v65, v66)
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
						return int32(0)
					} else {
						v70 = int32(1)
						return v70
					}
				}
			}
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v9
			v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v11
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v4, v13, v14)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				return int32(1)
			}
		}
	}
}

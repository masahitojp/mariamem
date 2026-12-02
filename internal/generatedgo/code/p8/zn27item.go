package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN27Item_func_hybrid_field_type11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 632, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32, int32) int32)(m, v4, l0, l1)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZN27Item_func_json_schema_valid8val_boolEv(m *base.Module, l0 int32) int32 {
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
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v158 int32
	_ = v158
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))))
	if v11 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v9 + int32(16)
	return v158
L2:
	;
	v158 = int32(0)
	goto L1
L3:
	;
	v14 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v14)
	goto L2
L4:
	;
	goto L5
L5:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 164, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32, int32) int32)(m, v17, l0+int32(160))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(0)
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = v22
	if v22 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v29 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v29)
	goto L2
L9:
	;
	goto L10
L10:
	;
	v31 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v31)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	if v33 == v31 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v158 = int32(1)
	goto L1
L12:
	;
	goto L13
L13:
	;
	v38 = l0 + int32(316)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v42 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4))) = v39
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 104, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4))) = v40 + v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 4))) = v46
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 100, 4))) = int32(15988984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 96, 4))) = v42
	goto L14
L14:
	;
	v60 = m.G1
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+int32(372))), 0, 4)))
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4))) = v63 + int32(10404)
	v67 = F_json_read_value(m, v38)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L6
	} else {
		goto L18
	}
L16:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
	if v134 == int32(0) {
		v158 = v129
		goto L1
	} else {
		goto L37
	}
L17:
	;
	v129 = int32(1)
	goto L16
L18:
	;
	if v67 != 0 {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	if v69 == int32(18584248) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
	if v104 != 0 {
		goto L17
	} else {
		goto L28
	}
L21:
	;
	v79 = l0 + int32(188)
	goto L22
L22:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
	if v81 == int32(0) {
		goto L20
	} else {
		goto L24
	}
L23:
	;
	v129 = int32(0)
	goto L16
L24:
	;
	v85 = m.G1
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(372))), 0, 4)))
	goto L25
L25:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 20, 4)))
	v90 = int32(0)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
	v94 = m.T0[v93].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v81, v38, v89, v90, v90)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L6
	} else {
		goto L26
	}
L26:
	;
	if v94 == int32(0) {
		v79 = v80
		goto L22
	} else {
		goto L27
	}
L27:
	;
	goto L23
L28:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4)))
	if v105 == int32(5) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 412, 4)))
	if v108 == int32(0) {
		goto L17
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	goto L33
L32:
	;
	goto L31
L33:
	;
	v117 = F_json_scan_next(m, v38)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L6
	} else {
		goto L35
	}
L34:
	;
	goto L17
L35:
	;
	if v117 == int32(0) {
		goto L33
	} else {
		goto L36
	}
L36:
	;
	goto L34
L37:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 4, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 860, 4)))
	m.T0[v142].(func(*base.Module, int32, int32))(m, v9+int32(8), l0)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L6
	} else {
		goto L38
	}
L38:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v146 = int32(1)
	F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m, v138, v38, v145, v146, v146)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L6
	} else {
		goto L39
	}
L39:
	;
	goto L2
}
func F__ZN27Item_func_spatial_operation7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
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
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 float64
	_ = v88
	var v89 float64
	_ = v89
	var v93 float64
	_ = v93
	var v94 float64
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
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
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v132 float64
	_ = v132
	var v133 float64
	_ = v133
	var v135 int32
	_ = v135
	var v137 float64
	_ = v137
	var v138 float64
	_ = v138
	var v142 int32
	_ = v142
	var v145 float64
	_ = v145
	var v148 float64
	_ = v148
	var v149 float64
	_ = v149
	var v152 float64
	_ = v152
	var v153 float64
	_ = v153
	var v156 float64
	_ = v156
	var v157 float64
	_ = v157
	var v160 float64
	_ = v160
	var v162 float64
	_ = v162
	var v163 float64
	_ = v163
	var v164 float64
	_ = v164
	var v166 float64
	_ = v166
	var v167 float64
	_ = v167
	var v168 float64
	_ = v168
	var v170 float64
	_ = v170
	var v172 float64
	_ = v172
	var v180 float64
	_ = v180
	var v182 float64
	_ = v182
	var v189 float64
	_ = v189
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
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
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v430 int32
	_ = v430
	var v436 int32
	_ = v436
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v486 int32
	_ = v486
	var v491 int32
	_ = v491
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var __phi519 int32
	_ = __phi519
	var v520 int32
	_ = v520
	var __phi520 int32
	_ = __phi520
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v560 int32
	_ = v560
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var __phi570 int32
	_ = __phi570
	var v571 int32
	_ = v571
	var __phi571 int32
	_ = __phi571
	var v581 int32
	_ = v581
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v611 int32
	_ = v611
	var v618 int32
	_ = v618
	var v622 int32
	_ = v622
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v654 int32
	_ = v654
	var v668 int32
	_ = v668
	var v674 int32
	_ = v674
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v683 int32
	_ = v683
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v692 int32
	_ = v692
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v738 int32
	_ = v738
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v749 int32
	_ = v749
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v759 int32
	_ = v759
	var v762 int32
	_ = v762
	var v764 int32
	_ = v764
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v782 int32
	_ = v782
	var v789 int32
	_ = v789
	var v792 int32
	_ = v792
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v799 int32
	_ = v799
	var v810 int32
	_ = v810
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v824 int32
	_ = v824
	v3 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(144)
	m.G0 = v18
	v20, v20__h = 0xffefffffffffffff, 0xffefffffffffffff
	base.Simd_p_v128_store(m, v18, int32(120), v20, v20__h)
	v23, v23__h = 0x7fefffffffffffff, 0x7fefffffffffffff
	base.Simd_p_v128_store(m, v18, int32(104), v23, v23__h)
	base.Simd_p_v128_store(m, v18, int32(72), v20, v20__h)
	base.Simd_p_v128_store(m, v18, int32(56), v23, v23__h)
	v31 = l0 + int32(136)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4))) = v3
	v38 = l0 + int32(192)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = int32(16841840)
	v43 = F__ZN14Gcalc_function17reserve_op_bufferEj(m, v38, int32(1))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v43 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 28, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v52)), 0, 4))) = v49 + int32(2)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4))) = v56 + int32(4)
	goto L6
L4:
	;
	v824 = v3
	goto L5
L5:
	;
	m.G0 = v18 + int32(144)
	return v824
L6:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 148, 4)))
	v66 = m.T0[v65].(func(*base.Module, int32, int32) int32)(m, v61, l0+int32(424))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 74, 1))))
	if v68 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 48, 4)))
	if v775 != 0 {
		goto L243
	} else {
		goto L244
	}
L9:
	;
	v762 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v762)
	v764 = v135
	goto L8
L10:
	;
	v759 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v759)
	v764 = int32(0)
	goto L8
L11:
	;
	v72 = v18 + int32(88) | int32(4)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 4)))
	v75 = F__ZN8Geometry9constructEP15Geometry_bufferPKcj(m, v72, v73, v74)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 4))) = v75
	if v75 == int32(0) {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 40, 4)))
	v86 = m.T0[v85].(func(*base.Module, int32, int32, int32) int32)(m, v75, v18+int32(104), v18+int32(140))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L1
	} else {
		goto L14
	}
L14:
	;
	if v86 != 0 {
		goto L10
	} else {
		goto L15
	}
L15:
	;
	v88 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 8)))
	v89 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 8)))
	if base.F64_le(v88, v89) == int32(0) {
		goto L10
	} else {
		goto L16
	}
L16:
	;
	v93 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 8)))
	v94 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 128, 8)))
	if base.F64_le(v93, v94) == int32(0) {
		goto L10
	} else {
		goto L17
	}
L17:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 148, 4)))
	v104 = m.T0[v103].(func(*base.Module, int32, int32) int32)(m, v99, l0+int32(448))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 74, 1))))
	if v106 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v132 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 56, 8)))
	v133 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 72, 8)))
	v135 = int32(0)
	v137 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 64, 8)))
	v138 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 8)))
	v142 = base.B2i32(base.F64_le(v132, v133) == v135) | base.B2i32(base.F64_le(v137, v138) == v135)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v142)
	if v142 != 0 {
		v764 = v135
		goto L8
	} else {
		goto L26
	}
L20:
	;
	v129 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v129)
	v764 = int32(0)
	goto L8
L21:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 8, 4)))
	v113 = F__ZN8Geometry9constructEP15Geometry_bufferPKcj(m, v18+int32(40)|int32(4), v111, v112)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L1
	} else {
		goto L22
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 4))) = v113
	if v113 == int32(0) {
		goto L20
	} else {
		goto L23
	}
L23:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 40, 4)))
	v124 = m.T0[v123].(func(*base.Module, int32, int32, int32) int32)(m, v113, v18+int32(56), v18+int32(140))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L1
	} else {
		goto L24
	}
L24:
	;
	if v124 == int32(0) {
		goto L19
	} else {
		goto L25
	}
L25:
	;
	goto L20
L26:
	;
	v145 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 8)))
	if base.F64_gt(v145, v132) != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 8))) = v132
	v148 = v132
	goto L29
L28:
	;
	v148 = v145
	goto L29
L29:
	;
	v149 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 8)))
	if base.F64_lt(v149, v133) != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 8))) = v133
	v152 = v133
	goto L32
L31:
	;
	v152 = v149
	goto L32
L32:
	;
	v153 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 8)))
	if base.F64_gt(v153, v137) != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 8))) = v137
	v156 = v137
	goto L35
L34:
	;
	v156 = v153
	goto L35
L35:
	;
	v157 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 128, 8)))
	if base.F64_lt(v157, v138) != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 128, 8))) = v138
	v160 = v138
	goto L38
L37:
	;
	v160 = v157
	goto L38
L38:
	;
	v162 = float64(0.01)
	v163 = base.F64_abs(v148)
	v164 = base.F64_abs(v152)
	if base.F64_gt(v163, v164) != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 116, 4)))
	v200 = m.T0[v199].(func(*base.Module, int32, int32) int32)(m, v195, v18+int32(8))
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L1
	} else {
		goto L55
	}
L40:
	;
	v166 = v163
	goto L42
L41:
	;
	v166 = v164
	goto L42
L42:
	;
	v167 = base.F64_abs(v156)
	v168 = base.F64_abs(v160)
	if base.F64_gt(v167, v168) != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v170 = v167
	goto L45
L44:
	;
	v170 = v168
	goto L45
L45:
	;
	if base.F64_gt(v166, v170) != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v172 = v166
	goto L48
L47:
	;
	v172 = v170
	goto L48
L48:
	;
	if base.F64_gt(v172, float64(0.01)) != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v180 = v162
	goto L52
L50:
	;
	v189 = v162
	goto L51
L51:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 8))) = base.F64_div(base.F64_div(float64(1e+18), v189), float64(10))
	goto L39
L52:
	;
	v182 = base.F64_mul(v180, float64(10))
	if base.F64_lt(v182, v172) != 0 {
		v180 = v182
		goto L52
	} else {
		goto L54
	}
L53:
	;
	v189 = v182
	goto L51
L54:
	;
	goto L53
L55:
	;
	if v200 != 0 {
		goto L9
	} else {
		goto L56
	}
L56:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 116, 4)))
	v207 = m.T0[v206].(func(*base.Module, int32, int32) int32)(m, v202, v18+int32(8))
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L1
	} else {
		goto L57
	}
L57:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v207 != int32(0)))
	if v207 != 0 {
		v764 = v135
		goto L8
	} else {
		goto L58
	}
L58:
	;
	v212 = int32(0)
	v224 = m.G0
	v226 = v224 - int32(768)
	m.G0 = v226
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4))) = v212
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 44, 4))) = v212
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 40, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 48, 4)))
	if v234 < int32(2) {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	v709 = F__ZN14Gcalc_function12alloc_statesEv(m, v38)
	mBase = m.M
	v710 = m.ExcPending
	if v710 != 0 {
		goto L1
	} else {
		goto L232
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 40, 4))) = v654
	if v654 != 0 {
		goto L213
	} else {
		goto L214
	}
L61:
	;
	v654 = v233
	goto L60
L62:
	;
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 8, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = v234
	v241 = v226
	v242 = v233
	v245 = v234
	goto L64
L64:
	;
	if int32(4) <= v245 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v256 = v241
	v260 = v245
	goto L69
L67:
	;
	v286 = v241
	v290 = v245
	goto L68
L68:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4)))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 4)))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 48, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 48, 4)))
	if v300 != v301 {
		v317 = v301
		v318 = v300
		goto L76
	} else {
		goto L77
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+int32(20))), 0, 4))) = int32(0)
	v275 = int32(base.Ui32(v260) >> (uint(int32(1)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+int32(16))), 0, 4))) = v275
	v277 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v277)), 0, 4))) = v260 - v275
	v282 = v256 + int32(12)
	if v277 <= v275 {
		v256 = v282
		v260 = v275
		goto L69
	} else {
		goto L71
	}
L70:
	;
	v286 = v282
	v290 = v275
	goto L68
L71:
	;
	goto L70
L72:
	;
	if v290 == int32(2) {
		goto L92
	} else {
		goto L93
	}
L73:
	;
	v334 = v298
	v335 = v242
	goto L72
L74:
	;
	v334 = v242
	v335 = v298
	goto L72
L75:
	;
	if int32(0) <= v307 {
		goto L73
	} else {
		goto L90
	}
L76:
	;
	if base.Ui32(v317) < base.Ui32(v318) {
		goto L85
	} else {
		goto L86
	}
L77:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 52, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 52, 4)))
	if v303 != v304 {
		v317 = v304
		v318 = v303
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 40, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 40, 4)))
	if v306 == v307 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 44, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 44, 4)))
	if v309 == v310 {
		goto L73
	} else {
		goto L82
	}
L80:
	;
	v312 = v307
	v313 = v306
	goto L81
L81:
	;
	if base.Ui32(v313) <= base.Ui32(v312) {
		goto L75
	} else {
		goto L83
	}
L82:
	;
	v312 = v310
	v313 = v309
	goto L81
L83:
	;
	if v306 < int32(0) {
		goto L73
	} else {
		goto L84
	}
L84:
	;
	goto L74
L85:
	;
	if v300 < int32(0) {
		goto L73
	} else {
		goto L88
	}
L86:
	;
	goto L87
L87:
	;
	if v301 < int32(0) {
		goto L74
	} else {
		goto L89
	}
L88:
	;
	goto L74
L89:
	;
	goto L73
L90:
	;
	goto L74
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 4))) = int32(0)
	v430 = v286
	v436 = v424
	goto L132
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4))) = v334
	v419 = v334
	v424 = v335
	v426 = v299
	goto L91
L93:
	;
	goto L94
L94:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 48, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 48, 4)))
	if v342 != v343 {
		v359 = v342
		v360 = v343
		goto L99
	} else {
		goto L100
	}
L95:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 4))) = v410
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = v409
	v419 = v409
	v424 = v414
	v426 = v416
	goto L91
L96:
	;
	v409 = v299
	v410 = v334
	v414 = v335
	goto L95
L97:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 48, 4)))
	if v372 != v343 {
		v388 = v372
		v389 = v343
		goto L117
	} else {
		goto L118
	}
L98:
	;
	if int32(0) <= v349 {
		goto L96
	} else {
		goto L113
	}
L99:
	;
	if base.Ui32(v360) < base.Ui32(v359) {
		goto L108
	} else {
		goto L109
	}
L100:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 52, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 52, 4)))
	if v345 != v346 {
		v359 = v345
		v360 = v346
		goto L99
	} else {
		goto L101
	}
L101:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 40, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 40, 4)))
	if v348 == v349 {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 44, 4)))
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 44, 4)))
	if v351 == v352 {
		goto L96
	} else {
		goto L105
	}
L103:
	;
	v354 = v349
	v355 = v348
	goto L104
L104:
	;
	if base.Ui32(v355) <= base.Ui32(v354) {
		goto L98
	} else {
		goto L106
	}
L105:
	;
	v354 = v352
	v355 = v351
	goto L104
L106:
	;
	if v348 < int32(0) {
		goto L96
	} else {
		goto L107
	}
L107:
	;
	goto L97
L108:
	;
	if v342 < int32(0) {
		goto L96
	} else {
		goto L111
	}
L109:
	;
	goto L110
L110:
	;
	if v343 < int32(0) {
		goto L97
	} else {
		goto L112
	}
L111:
	;
	goto L97
L112:
	;
	goto L96
L113:
	;
	goto L97
L114:
	;
	v409 = v334
	v410 = v299
	v414 = v335
	goto L95
L115:
	;
	v409 = v334
	v410 = v335
	v414 = v299
	goto L95
L116:
	;
	if int32(0) <= v378 {
		goto L114
	} else {
		goto L131
	}
L117:
	;
	if base.Ui32(v389) < base.Ui32(v388) {
		goto L126
	} else {
		goto L127
	}
L118:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 52, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 52, 4)))
	if v374 != v375 {
		v388 = v374
		v389 = v375
		goto L117
	} else {
		goto L119
	}
L119:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 40, 4)))
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 40, 4)))
	if v378 == v377 {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 44, 4)))
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 44, 4)))
	if v380 == v381 {
		goto L114
	} else {
		goto L123
	}
L121:
	;
	v383 = v377
	v384 = v378
	goto L122
L122:
	;
	if base.Ui32(v383) <= base.Ui32(v384) {
		goto L116
	} else {
		goto L124
	}
L123:
	;
	v383 = v380
	v384 = v381
	goto L122
L124:
	;
	if v377 < int32(0) {
		goto L114
	} else {
		goto L125
	}
L125:
	;
	goto L115
L126:
	;
	if v372 < int32(0) {
		goto L114
	} else {
		goto L129
	}
L127:
	;
	goto L128
L128:
	;
	if v343 < int32(0) {
		goto L115
	} else {
		goto L130
	}
L129:
	;
	goto L115
L130:
	;
	goto L114
L131:
	;
	goto L115
L132:
	;
	v443 = v430 - int32(12)
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 8, 4)))
	if v444 != int32(1) {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	if v444 != 0 {
		v654 = v436
		goto L60
	} else {
		goto L137
	}
L135:
	;
	goto L136
L136:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 0, 4)))
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 48, 4)))
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 48, 4)))
	if v455 != v456 {
		v475 = v455
		v476 = v456
		goto L140
	} else {
		goto L141
	}
L137:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 0, 4))) = v436
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 8, 4))) = int32(1)
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430-int32(8))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 4, 4))) = v452
	v241 = v430
	v242 = v426
	v245 = v452
	goto L64
L138:
	;
	v498 = base.B2i32(v496 <= int32(0))
	if v496 <= int32(0) {
		goto L155
	} else {
		goto L156
	}
L139:
	;
	if int32(0) <= v462 {
		goto L152
	} else {
		goto L153
	}
L140:
	;
	if base.Ui32(v476) < base.Ui32(v475) {
		v496 = v455>>(uint(int32(31))%32) | int32(1)
		goto L138
	} else {
		goto L148
	}
L141:
	;
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 52, 4)))
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 52, 4)))
	if v458 != v459 {
		v475 = v458
		v476 = v459
		goto L140
	} else {
		goto L142
	}
L142:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 40, 4)))
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 40, 4)))
	if v462 == v461 {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 44, 4)))
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 44, 4)))
	if v465 == v466 {
		v496 = int32(0)
		goto L138
	} else {
		goto L146
	}
L144:
	;
	v468 = v461
	v469 = v462
	goto L145
L145:
	;
	if base.Ui32(v468) <= base.Ui32(v469) {
		goto L139
	} else {
		goto L147
	}
L146:
	;
	v468 = v465
	v469 = v466
	goto L145
L147:
	;
	v496 = v461>>(uint(int32(31))%32) | int32(1)
	goto L138
L148:
	;
	if int32(0) <= v456 {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v486 = int32(-1)
	goto L151
L150:
	;
	v486 = int32(1)
	goto L151
L151:
	;
	v496 = v486
	goto L138
L152:
	;
	v491 = int32(-1)
	goto L154
L153:
	;
	v491 = int32(1)
	goto L154
L154:
	;
	v496 = v491
	goto L138
L155:
	;
	v499 = v436
	goto L157
L156:
	;
	v499 = v454
	goto L157
L157:
	;
	if v496 <= int32(0) {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v500 = v454
	goto L160
L159:
	;
	v500 = v436
	goto L160
L160:
	;
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 0, 4)))
	if v501 == int32(0) {
		v634 = v500
		v636 = v499
		goto L161
	} else {
		goto L162
	}
L161:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 0, 4))) = v636
	v430 = v443
	v436 = v500
	goto L132
L162:
	;
	v505 = v500
	v506 = v501
	v507 = v499
	goto L163
L163:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 48, 4)))
	__phi519 = v505
	__phi520 = v506
	v519 = __phi519
	v520 = __phi520
	goto L165
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 0, 4))) = v520
	v430 = v443
	v436 = v500
	goto L132
L165:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 48, 4)))
	if v531 == v517 {
		goto L170
	} else {
		goto L171
	}
L166:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 4))) = v507
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 0, 4)))
	if v566 != 0 {
		goto L189
	} else {
		goto L190
	}
L167:
	;
	goto L166
L168:
	;
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4)))
	if v560 != 0 {
		__phi519 = v520
		__phi520 = v560
		v519 = __phi519
		v520 = __phi520
		goto L165
	} else {
		goto L188
	}
L169:
	;
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 40, 4)))
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 40, 4)))
	if v543 == v544 {
		goto L179
	} else {
		goto L180
	}
L170:
	;
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 52, 4)))
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 52, 4)))
	if v533 == v534 {
		goto L169
	} else {
		goto L173
	}
L171:
	;
	v536 = v517
	v537 = v531
	goto L172
L172:
	;
	if base.Ui32(v537) < base.Ui32(v536) {
		goto L174
	} else {
		goto L175
	}
L173:
	;
	v536 = v533
	v537 = v534
	goto L172
L174:
	;
	if int32(0) <= v517 {
		goto L168
	} else {
		goto L177
	}
L175:
	;
	goto L176
L176:
	;
	if v531 < int32(0) {
		goto L168
	} else {
		goto L178
	}
L177:
	;
	goto L167
L178:
	;
	goto L167
L179:
	;
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 44, 4)))
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 44, 4)))
	if v546 == v547 {
		goto L167
	} else {
		goto L182
	}
L180:
	;
	v549 = v543
	v550 = v544
	goto L181
L181:
	;
	if base.Ui32(v550) < base.Ui32(v549) {
		goto L183
	} else {
		goto L184
	}
L182:
	;
	v549 = v546
	v550 = v547
	goto L181
L183:
	;
	if int32(0) <= v543 {
		goto L168
	} else {
		goto L186
	}
L184:
	;
	goto L185
L185:
	;
	if int32(0) <= v544 {
		goto L167
	} else {
		goto L187
	}
L186:
	;
	goto L167
L187:
	;
	goto L168
L188:
	;
	v634 = v520
	v636 = v507
	goto L161
L189:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 48, 4)))
	__phi570 = v566
	__phi571 = v507
	v570 = __phi570
	v571 = __phi571
	goto L192
L190:
	;
	v622 = v507
	goto L191
L191:
	;
	goto L164
L192:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 48, 4)))
	if v581 != v567 {
		v597 = v567
		v598 = v581
		goto L198
	} else {
		goto L199
	}
L193:
	;
	v622 = v570
	goto L191
L194:
	;
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 0, 4)))
	if v618 != 0 {
		__phi570 = v618
		__phi571 = v570
		v570 = __phi570
		v571 = __phi571
		goto L192
	} else {
		goto L212
	}
L195:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v571)), 0, 4))) = v520
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4)))
	if v611 == int32(0) {
		v634 = v520
		v636 = v570
		goto L161
	} else {
		goto L211
	}
L196:
	;
	if v581 < int32(0) {
		goto L194
	} else {
		goto L210
	}
L197:
	;
	if int32(0) <= v587 {
		goto L195
	} else {
		goto L209
	}
L198:
	;
	if base.Ui32(v597) <= base.Ui32(v598) {
		goto L196
	} else {
		goto L207
	}
L199:
	;
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 52, 4)))
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 52, 4)))
	if v583 != v584 {
		v597 = v583
		v598 = v584
		goto L198
	} else {
		goto L200
	}
L200:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 40, 4)))
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 40, 4)))
	if v586 == v587 {
		goto L201
	} else {
		goto L202
	}
L201:
	;
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 44, 4)))
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 44, 4)))
	if v589 == v590 {
		goto L195
	} else {
		goto L204
	}
L202:
	;
	v592 = v586
	v593 = v587
	goto L203
L203:
	;
	if base.Ui32(v592) <= base.Ui32(v593) {
		goto L197
	} else {
		goto L205
	}
L204:
	;
	v592 = v589
	v593 = v590
	goto L203
L205:
	;
	if int32(0) <= v586 {
		goto L194
	} else {
		goto L206
	}
L206:
	;
	goto L195
L207:
	;
	if int32(0) <= v567 {
		goto L194
	} else {
		goto L208
	}
L208:
	;
	goto L195
L209:
	;
	goto L194
L210:
	;
	goto L195
L211:
	;
	v505 = v520
	v506 = v611
	v507 = v570
	goto L163
L212:
	;
	goto L193
L213:
	;
	v668 = v654
	goto L216
L214:
	;
	goto L215
L215:
	;
	m.G0 = v226 + int32(768)
	goto L59
L216:
	;
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 12, 4)))
	if v674 != 0 {
		goto L218
	} else {
		goto L219
	}
L217:
	;
	goto L215
L218:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 56, 4))) = int32(0)
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 12, 4)))
	if v668 == v677 {
		goto L221
	} else {
		goto L222
	}
L219:
	;
	goto L220
L220:
	;
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 16, 4)))
	if v683 != 0 {
		goto L224
	} else {
		goto L225
	}
L221:
	;
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 12, 4))) = v679
	goto L223
L222:
	;
	goto L223
L223:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 16, 4))) = int32(0)
	goto L220
L224:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 56, 4))) = int32(0)
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 12, 4)))
	if v668 == v686 {
		goto L227
	} else {
		goto L228
	}
L225:
	;
	goto L226
L226:
	;
	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 0, 4)))
	if v692 != 0 {
		v668 = v692
		goto L216
	} else {
		goto L230
	}
L227:
	;
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 12, 4))) = v688
	goto L229
L228:
	;
	goto L229
L229:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 16, 4))) = int32(0)
	goto L226
L230:
	;
	goto L217
L231:
	;
	v764 = l1
	goto L8
L232:
	;
	if v709 != 0 {
		goto L231
	} else {
		goto L233
	}
L233:
	;
	v712 = l0 + int32(352)
	v713 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 68, 4))) = v713
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 60, 4))) = v713
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 48, 4))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 40, 4))) = v713
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 28, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 44, 4))) = l0 + int32(392)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 36, 4))) = l0 + int32(384)
	goto L234
L234:
	;
	v728 = F__ZN23Gcalc_operation_reducer9count_allEP10Gcalc_heap(m, v712, v31)
	mBase = m.M
	v729 = m.ExcPending
	if v729 != 0 {
		goto L1
	} else {
		goto L235
	}
L235:
	;
	if v728 != 0 {
		goto L231
	} else {
		goto L236
	}
L236:
	;
	v731 = l0 + int32(256)
	v732 = F__ZN23Gcalc_operation_reducer10get_resultEP21Gcalc_result_receiver(m, v712, v731)
	mBase = m.M
	v733 = m.ExcPending
	if v733 != 0 {
		goto L1
	} else {
		goto L237
	}
L237:
	;
	if v732 != 0 {
		goto L231
	} else {
		goto L238
	}
L238:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519724)
	v738 = int32(4)
	v742 = F__ZN13Binary_string7reserveEmm(m, l1+v738, v738, int32(512))
	mBase = m.M
	v743 = m.ExcPending
	if v743 != 0 {
		goto L1
	} else {
		goto L239
	}
L239:
	;
	if v742 != 0 {
		goto L231
	} else {
		goto L240
	}
L240:
	;
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744+v745)), 0, 4))) = int32(0)
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v749 + int32(4)
	v753 = F__ZN8Geometry20create_from_opresultEP15Geometry_bufferP6StringR21Gcalc_result_receiver(m, v72, l1, v731)
	mBase = m.M
	v754 = m.ExcPending
	if v754 != 0 {
		goto L1
	} else {
		goto L241
	}
L241:
	;
	goto L231
L242:
	;
	v810 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4))) = v810
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4))) = v810
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 60, 4))) = v810
	goto L256
L243:
	;
	v776 = m.G0
	v778 = v776 - int32(16)
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 44, 4)))
	if v779 != 0 {
		goto L246
	} else {
		goto L247
	}
L244:
	;
	goto L245
L245:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 44, 4))) = l0 + int32(176)
	goto L242
L246:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 0, 4))) = int32(0)
	goto L248
L247:
	;
	goto L248
L248:
	;
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 12, 4))) = v782
	if v782 == int32(0) {
		goto L250
	} else {
		goto L251
	}
L249:
	;
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 0, 4))) = v797
	v799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4))) = v799
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 48, 4))) = int32(0)
	goto L245
L250:
	;
	v796 = v778 + int32(12)
	goto L249
L251:
	;
	goto L252
L252:
	;
	v789 = v782
	goto L253
L253:
	;
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789)), 0, 4)))
	if v792 != 0 {
		v789 = v792
		goto L253
	} else {
		goto L255
	}
L254:
	;
	v796 = v789
	goto L249
L255:
	;
	goto L254
L256:
	;
	v817 = l0 + int32(256)
	v818 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 32, 1))) = uint8(v818)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 8, 4))) = v818
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 36, 8))) = int64(0)
	goto L257
L257:
	;
	v824 = v764
	goto L5
}

package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_b_gets(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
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
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	v4 = int32(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v13 = base.B2i32(v11 == int32(2))
	if v11 == int32(2) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v108
	v114 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 1))) = uint8(v114)
	return v107 - l1
L2:
	;
	return v101
L3:
	;
	v43 = l1
	v44 = v37
	v45 = v38
	v47 = l2 - int32(1)
	goto L17
L4:
	;
	v14 = int32(44)
	goto L6
L5:
	;
	v14 = int32(20)
	goto L6
L6:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v14)), 0, 4)))
	if v11 == int32(2) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v19 = int32(40)
	goto L9
L8:
	;
	v19 = int32(16)
	goto L9
L9:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v19)), 0, 4)))
	v22 = v16 - v21
	if v22 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v37 = v23
	v38 = v22
	goto L3
L11:
	;
	goto L12
L12:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v24
	v26 = int32(0)
	v28 = F__my_b_read(m, l0, v26, v26)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(0)
L14:
	;
	if v28 != 0 {
		v101 = v4
		goto L2
	} else {
		goto L15
	}
L15:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v34 = v32 - v33
	if v34 == int32(0) {
		v101 = v4
		goto L2
	} else {
		goto L16
	}
L16:
	;
	v37 = v33
	v38 = v34
	goto L3
L17:
	;
	if base.Ui32(v45) < base.Ui32(v47) {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	v101 = v88
	goto L2
L19:
	;
	v83 = v47 - v50
	if v83 == int32(0) {
		v107 = v77
		v108 = v78
		goto L1
	} else {
		goto L29
	}
L20:
	;
	v50 = v45
	goto L22
L21:
	;
	v50 = v47
	goto L22
L22:
	;
	if v50 == int32(0) {
		v77 = v43
		v78 = v44
		goto L19
	} else {
		goto L23
	}
L23:
	;
	v56 = v43
	v57 = v44
	goto L24
L24:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))) = uint8(v62)
	if v62 == int32(10) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v71 = int32(1)
	v107 = v56 + v71
	v108 = v57 + v71
	goto L1
L26:
	;
	goto L25
L27:
	;
	v66 = int32(1)
	v67 = v56 + v66
	v69 = v57 + v66
	if base.Ui32(v69) < base.Ui32(v44+v50) {
		v56 = v67
		v57 = v69
		goto L24
	} else {
		goto L28
	}
L28:
	;
	v77 = v67
	v78 = v69
	goto L19
L29:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v86
	v88 = int32(0)
	v91 = F__my_b_read(m, l0, v88, v88)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L13
	} else {
		goto L30
	}
L30:
	;
	if v91 != 0 {
		v101 = v88
		goto L2
	} else {
		goto L31
	}
L31:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v95 = v93 - v94
	if v95 != 0 {
		v43 = v77
		v44 = v94
		v45 = v95
		v47 = v83
		goto L17
	} else {
		goto L32
	}
L32:
	;
	goto L18
}
func F_my_b_printf(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v238 int32
	_ = v238
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v376 int32
	_ = v376
	var v391 int32
	_ = v391
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v459 int32
	_ = v459
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v498 int32
	_ = v498
	var v535 int32
	_ = v535
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v549 int32
	_ = v549
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v556 int32
	_ = v556
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v566 int32
	_ = v566
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v585 int32
	_ = v585
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v595 int32
	_ = v595
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v604 int32
	_ = v604
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v620 int32
	_ = v620
	var v623 int32
	_ = v623
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v639 int32
	_ = v639
	var v646 int32
	_ = v646
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v661 int32
	_ = v661
	var v663 int32
	_ = v663
	var v668 int32
	_ = v668
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v683 int32
	_ = v683
	var v686 int32
	_ = v686
	var v687 int32
	_ = v687
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v698 int32
	_ = v698
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v708 int32
	_ = v708
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v718 int32
	_ = v718
	var v721 int32
	_ = v721
	var v723 int32
	_ = v723
	var v727 int32
	_ = v727
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v743 int32
	_ = v743
	var v746 int32
	_ = v746
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v755 int32
	_ = v755
	var v757 int32
	_ = v757
	var v762 int32
	_ = v762
	var v769 int32
	_ = v769
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v786 int32
	_ = v786
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v796 int32
	_ = v796
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v811 int32
	_ = v811
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v821 int32
	_ = v821
	var v826 int32
	_ = v826
	var v828 int32
	_ = v828
	var v833 int32
	_ = v833
	var v840 int32
	_ = v840
	var v875 int32
	_ = v875
	v4 = int32(0)
	v20 = m.G0
	v22 = v20 - int32(16)
	m.G0 = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = l2
	v25 = m.G0
	v27 = v25 - int32(32)
	m.G0 = v27
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v29 == v4 {
		v875 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v27 + int32(32)
	m.G0 = v22 + int32(16)
	return base.B2i32(v875 == int32(-1))
L2:
	;
	v33 = int32(0) - v27
	v34 = v29
	v36 = l2
	v40 = l1
	v43 = v4
	v48 = v27
	goto L3
L3:
	;
	v54 = v34
	v58 = int32(0)
	goto L5
L4:
	;
	v875 = int32(-1)
	goto L1
L5:
	;
	v74 = v54 & int32(255)
	if v74 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if base.Ui32(v86+v58) <= base.Ui32(v85) {
		goto L12
	} else {
		goto L13
	}
L7:
	;
	goto L6
L8:
	;
	if v74 == int32(37) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v80 = int32(1)
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v40+v80)), 0, 1))))
	v54 = v82
	v58 = v58 + v80
	goto L5
L10:
	;
	goto L4
L11:
	;
	v99 = v58 + v40
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
	if v100 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L12:
	;
	if v58 == int32(0) {
		goto L11
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v95 = F__my_b_write(m, l0, v40, v58)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	if v58 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	base.MemoryCopy(m, v86, v40, v58)
	goto L18
L17:
	;
	goto L18
L18:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v92 + v58
	goto L11
L19:
	;
	return int32(0)
L20:
	;
	if v95 != 0 {
		goto L10
	} else {
		goto L21
	}
L21:
	;
	goto L11
L22:
	;
	v875 = v58 + v43
	goto L1
L23:
	;
	goto L24
L24:
	;
	v104 = v58 + v43
	v105 = int32(1)
	v115 = v99
	v120 = v105
	v125 = v105
	v126 = int32(0)
	goto L25
L25:
	;
	v129 = v115 + int32(2)
	goto L34
L27:
	;
	v115 = v149
	v125 = int32(0)
	goto L25
L28:
	;
	v115 = v149
	v126 = int32(1)
	goto L25
L29:
	;
	v115 = v129 - int32(1)
	v120 = int32(-1)
	goto L25
L30:
	;
	if v227&int32(255) != int32(46) {
		goto L43
	} else {
		goto L44
	}
L31:
	;
	v226 = v206
	v227 = v207
	v231 = int32(0)
	v238 = v225
	v245 = v36
	goto L30
L32:
	;
	v173 = v156
	v174 = v150
	v180 = int32(0)
	goto L39
L33:
	;
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v226 = v129
	v227 = v167
	v231 = v168
	v238 = int32(0)
	v245 = v36 + int32(4)
	goto L30
L34:
	;
	v149 = v129 - int32(1)
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
	switch v150 - int32(32) {
	case 0, 3, 11:
		goto L37
	default:
		goto L36
	case 10:
		goto L33
	case 13:
		goto L29
	case 16:
		goto L28
	case 64:
		goto L27
	}
L35:
	;
	v155 = int32(1)
	v156 = v129 - v155
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v161 = v159 + v155
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161+v150)), 0, 1))))
	if v163&int32(4) != 0 {
		goto L32
	} else {
		goto L38
	}
L36:
	;
	goto L35
L37:
	;
	v129 = v129 + int32(1)
	goto L34
L38:
	;
	v206 = v156
	v207 = v150
	v225 = int32(0)
	goto L31
L39:
	;
	v197 = base.I32_extend8_s(v174) + v180*int32(10) - int32(48)
	v199 = v173 + int32(1)
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))))
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161+v200)), 0, 1))))
	if v202&int32(4) != 0 {
		v173 = v199
		v174 = v200
		v180 = v197
		goto L39
	} else {
		goto L41
	}
L40:
	;
	v206 = v199
	v207 = v200
	v225 = v197 * v120
	goto L31
L41:
	;
	goto L40
L42:
	;
	v341 = v321 & int32(255)
	switch v341 - int32(98) {
	case 0:
		goto L59
	case 1:
		goto L60
	case 2, 19:
		goto L58
	default:
		goto L56
	case 10:
		goto L57
	case 17:
		goto L61
	}
L43:
	;
	v321 = v227
	v325 = v231
	v327 = v226
	v339 = v245
	goto L42
L44:
	;
	goto L45
L45:
	;
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 1, 1))))
	if v250 != int32(42) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v253 = int32(1)
	v254 = v226 + v253
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v258 = v256 + v253
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+v250)), 0, 1))))
	if v260&int32(4) != 0 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	goto L48
L48:
	;
	v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 2, 1))))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4)))
	v321 = v316
	v325 = v317
	v327 = v226 + int32(2)
	v339 = v245 + int32(4)
	goto L42
L49:
	;
	v264 = v250
	v268 = v231
	v270 = v254
	goto L52
L50:
	;
	v296 = v250
	v300 = v231
	v302 = v254
	goto L51
L51:
	;
	v321 = v296
	v325 = v300
	v327 = v302
	v339 = v245
	goto L42
L52:
	;
	v287 = base.I32_extend8_s(v264) + v268*int32(10) - int32(48)
	v289 = v270 + int32(1)
	v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))))
	v292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+v290)), 0, 1))))
	if v292&int32(4) != 0 {
		v264 = v290
		v268 = v287
		v270 = v289
		goto L52
	} else {
		goto L54
	}
L53:
	;
	v296 = v290
	v300 = v287
	v302 = v289
	goto L51
L54:
	;
	goto L53
L55:
	;
	v840 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 1, 1))))
	if v840 != 0 {
		v34 = v840
		v36 = v821
		v40 = v826 + int32(1)
		v43 = v828
		v48 = v833
		goto L3
	} else {
		goto L212
	}
L56:
	;
	v802 = v327 - v40
	v803 = v802 - v58
	v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if base.Ui32(v802+v805-v58) <= base.Ui32(v804) {
		goto L203
	} else {
		goto L204
	}
L57:
	;
	v708 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 1, 1))))
	switch v708 - int32(100) {
	case 0, 17:
		goto L176
	default:
		goto L56
	}
L58:
	;
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4)))
	if v341 == int32(100) {
		goto L135
	} else {
		goto L136
	}
L59:
	;
	v574 = v339 + int32(4)
	v576 = v325 + v43 + v58
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4)))
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if base.Ui32(v579+v325) <= base.Ui32(v578) {
		goto L123
	} else {
		goto L124
	}
L60:
	;
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))) = uint8(v556)
	v559 = v339 + int32(4)
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if base.Ui32(v561+int32(1)) <= base.Ui32(v560) {
		goto L118
	} else {
		goto L119
	}
L61:
	;
	v345 = v339 + int32(4)
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4)))
	v347 = F_strlen(m, v346)
	mBase = m.M
	if v125 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v351 = int32(1)
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if base.Ui32(v353+v351) <= base.Ui32(v352) {
		goto L68
	} else {
		goto L69
	}
L63:
	;
	goto L64
L64:
	;
	v541 = v347 + v43 + v58
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if base.Ui32(v543+v347) <= base.Ui32(v542) {
		goto L107
	} else {
		goto L108
	}
L65:
	;
	if v535 == int32(-1) {
		v875 = int32(-1)
		goto L1
	} else {
		goto L106
	}
L66:
	;
	v535 = base.I32_extend8_s(v498)
	goto L65
L67:
	;
	if v347 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L68:
	;
	v357 = int32(96)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 1))) = uint8(v357)
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v359 + int32(1)
	goto L67
L69:
	;
	goto L70
L70:
	;
	v365 = F__my_b_write(m, l0, int32(8714154), int32(1))
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L19
	} else {
		goto L71
	}
L71:
	;
	if v365 != 0 {
		v498 = v351
		goto L66
	} else {
		goto L72
	}
L72:
	;
	goto L67
L73:
	;
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if base.Ui32(v481+int32(1)) <= base.Ui32(v480) {
		goto L102
	} else {
		goto L103
	}
L74:
	;
	v369 = v347 + v346
	v376 = v346
	goto L75
L75:
	;
	v391 = int32(0)
	goto L78
L76:
	;
	goto L73
L77:
	;
	if v418 == v376 {
		goto L83
	} else {
		goto L84
	}
L78:
	;
	v410 = v391 + v376
	v411 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 1))))
	v413 = base.B2i32(v411 == int32(96))
	if v411 == int32(96) {
		v418 = v410
		goto L77
	} else {
		goto L80
	}
L79:
	;
	v418 = v369
	goto L77
L80:
	;
	v415 = v391 + int32(1)
	if v369-v376 != v415 {
		v391 = v415
		goto L78
	} else {
		goto L81
	}
L81:
	;
	goto L79
L82:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if base.Ui32(v441+int32(2)) <= base.Ui32(v440) {
		goto L96
	} else {
		goto L97
	}
L83:
	;
	if v411 != int32(96) {
		goto L73
	} else {
		goto L94
	}
L84:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v422 = v418 - v376
	if base.Ui32(v421+v422) <= base.Ui32(v420) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	if v422 != 0 {
		goto L88
	} else {
		goto L89
	}
L86:
	;
	goto L87
L87:
	;
	v429 = F__my_b_write(m, l0, v376, v422)
	mBase = m.M
	v430 = m.ExcPending
	if v430 != 0 {
		goto L19
	} else {
		goto L92
	}
L88:
	;
	base.MemoryCopy(m, v421, v376, v422)
	goto L90
L89:
	;
	goto L90
L90:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v426 + v422
	if v411 == int32(96) {
		goto L82
	} else {
		goto L91
	}
L91:
	;
	goto L73
L92:
	;
	if v429 == int32(0) {
		goto L83
	} else {
		goto L93
	}
L93:
	;
	v535 = int32(1)
	goto L65
L94:
	;
	goto L82
L95:
	;
	v459 = v418 + int32(1)
	if base.Ui32(v459) < base.Ui32(v369) {
		v376 = v459
		goto L75
	} else {
		goto L101
	}
L96:
	;
	v445 = int32(24672)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 2))) = uint16(v445)
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v447 + int32(2)
	goto L95
L97:
	;
	goto L98
L98:
	;
	v453 = F__my_b_write(m, l0, int32(8714125), int32(2))
	mBase = m.M
	v454 = m.ExcPending
	if v454 != 0 {
		goto L19
	} else {
		goto L99
	}
L99:
	;
	if v453 == int32(0) {
		goto L95
	} else {
		goto L100
	}
L100:
	;
	v535 = int32(1)
	goto L65
L101:
	;
	goto L76
L102:
	;
	v485 = int32(96)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 1))) = uint8(v485)
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v487 + int32(1)
	v535 = int32(0)
	goto L65
L103:
	;
	goto L104
L104:
	;
	v494 = F__my_b_write(m, l0, int32(8714154), int32(1))
	mBase = m.M
	v495 = m.ExcPending
	if v495 != 0 {
		goto L19
	} else {
		goto L105
	}
L105:
	;
	v498 = v494
	goto L66
L106:
	;
	v821 = v345
	v826 = v327
	v828 = v535 + v43 + v58
	v833 = v48
	goto L55
L107:
	;
	if v347 == int32(0) {
		goto L110
	} else {
		goto L111
	}
L108:
	;
	goto L109
L109:
	;
	v552 = F__my_b_write(m, l0, v346, v347)
	mBase = m.M
	v553 = m.ExcPending
	if v553 != 0 {
		goto L19
	} else {
		goto L116
	}
L110:
	;
	v821 = v345
	v826 = v327
	v828 = v541
	v833 = v48
	goto L55
L111:
	;
	goto L112
L112:
	;
	if v347 != 0 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	base.MemoryCopy(m, v543, v346, v347)
	goto L115
L114:
	;
	goto L115
L115:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v549 + v347
	v821 = v345
	v826 = v327
	v828 = v541
	v833 = v48
	goto L55
L116:
	;
	if v552 == int32(0) {
		v821 = v345
		v826 = v327
		v828 = v541
		v833 = v48
		goto L55
	} else {
		goto L117
	}
L117:
	;
	goto L10
L118:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 0, 1))) = uint8(v556)
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v566 + int32(1)
	v821 = v559
	v826 = v327
	v828 = v104
	v833 = v48
	goto L55
L119:
	;
	goto L120
L120:
	;
	v571 = F__my_b_write(m, l0, v27, int32(1))
	mBase = m.M
	v572 = m.ExcPending
	if v572 != 0 {
		goto L19
	} else {
		goto L121
	}
L121:
	;
	if v571 != 0 {
		goto L10
	} else {
		goto L122
	}
L122:
	;
	v821 = v559
	v826 = v327
	v828 = v104
	v833 = v48
	goto L55
L123:
	;
	if v325 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L124:
	;
	goto L125
L125:
	;
	v588 = F__my_b_write(m, l0, v577, v325)
	mBase = m.M
	v589 = m.ExcPending
	if v589 != 0 {
		goto L19
	} else {
		goto L132
	}
L126:
	;
	v821 = v574
	v826 = v327
	v828 = v576
	v833 = v48
	goto L55
L127:
	;
	goto L128
L128:
	;
	if v325 != 0 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	base.MemoryCopy(m, v579, v577, v325)
	goto L131
L130:
	;
	goto L131
L131:
	;
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v585 + v325
	v821 = v574
	v826 = v327
	v828 = v576
	v833 = v48
	goto L55
L132:
	;
	if v588 != 0 {
		goto L10
	} else {
		goto L133
	}
L133:
	;
	v821 = v574
	v826 = v327
	v828 = v576
	v833 = v48
	goto L55
L134:
	;
	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if base.Ui32(v693+v661) <= base.Ui32(v692) {
		goto L167
	} else {
		goto L168
	}
L135:
	;
	v595 = int32(-10)
	goto L137
L136:
	;
	v595 = int32(10)
	goto L137
L137:
	;
	v598 = m.G0
	v600 = v598 - int32(80)
	if v590&v595 < int32(0) {
		goto L139
	} else {
		goto L140
	}
L138:
	;
	v661 = v656 - v27
	if base.Ui32(v238) <= base.Ui32(v661) {
		v691 = v48
		goto L134
	} else {
		goto L151
	}
L139:
	;
	v604 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))) = uint8(v604)
	v610 = int32(0) - v590
	v611 = v27 + int32(1)
	goto L141
L140:
	;
	v610 = v590
	v611 = v27
	goto L141
L141:
	;
	v612 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 64, 1))) = uint8(v612)
	v614 = int32(10)
	v615 = base.I32_div_u_s(v610, v614)
	v620 = v615*int32(246) + v610 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 63, 1))) = uint8(v620)
	v623 = v600 + int32(63)
	if base.Ui32(v614) <= base.Ui32(v610) {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v628 = v615
	v629 = v623
	goto L145
L143:
	;
	v646 = v623
	goto L144
L144:
	;
	v652 = v611 - int32(1)
	v653 = v646
	goto L148
L145:
	;
	v632 = v629 - int32(1)
	v634 = base.I32_div_u_s(v628, int32(10))
	v639 = v634*int32(246) + v628 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 0, 1))) = uint8(v639)
	if base.Ui32(int32(9)) < base.Ui32(v628) {
		v628 = v634
		v629 = v632
		goto L145
	} else {
		goto L147
	}
L146:
	;
	v646 = v632
	goto L144
L147:
	;
	goto L146
L148:
	;
	v655 = int32(1)
	v656 = v652 + v655
	v657 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 0, 1))) = uint8(v657)
	if v657 != 0 {
		v652 = v656
		v653 = v653 + v655
		goto L148
	} else {
		goto L150
	}
L149:
	;
	goto L138
L150:
	;
	goto L149
L151:
	;
	v663 = v238 - v661
	v668 = v48 - (v663+int32(15))&int32(-16)
	m.G0 = v668
	if v126 != 0 {
		goto L153
	} else {
		goto L154
	}
L152:
	;
	v678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if base.Ui32(v679+v663) <= base.Ui32(v678) {
		goto L158
	} else {
		goto L159
	}
L153:
	;
	if v663 == int32(0) {
		goto L152
	} else {
		goto L156
	}
L154:
	;
	goto L155
L155:
	;
	if v663 == int32(0) {
		goto L152
	} else {
		goto L157
	}
L156:
	;
	base.MemoryFill(m, v668, int32(48), v663)
	goto L152
L157:
	;
	base.MemoryFill(m, v668, int32(32), v663)
	goto L152
L158:
	;
	if v663 != 0 {
		goto L161
	} else {
		goto L162
	}
L159:
	;
	goto L160
L160:
	;
	v686 = F__my_b_write(m, l0, v668, v663)
	mBase = m.M
	v687 = m.ExcPending
	if v687 != 0 {
		goto L19
	} else {
		goto L164
	}
L161:
	;
	base.MemoryCopy(m, v679, v668, v663)
	goto L163
L162:
	;
	goto L163
L163:
	;
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v683 + v663
	v691 = v668
	goto L134
L164:
	;
	if v686 != 0 {
		goto L10
	} else {
		goto L165
	}
L165:
	;
	v691 = v668
	goto L134
L166:
	;
	v821 = v339 + int32(4)
	v826 = v327
	v828 = v656 + (v43 + v33) + v58
	v833 = v691
	goto L55
L167:
	;
	if v656 == v27 {
		goto L166
	} else {
		goto L170
	}
L168:
	;
	goto L169
L169:
	;
	v701 = F__my_b_write(m, l0, v27, v661)
	mBase = m.M
	v702 = m.ExcPending
	if v702 != 0 {
		goto L19
	} else {
		goto L174
	}
L170:
	;
	if v661 != 0 {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	base.MemoryCopy(m, v693, v27, v661)
	goto L173
L172:
	;
	goto L173
L173:
	;
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v698 + v661
	goto L166
L174:
	;
	if v701 != 0 {
		goto L10
	} else {
		goto L175
	}
L175:
	;
	goto L166
L176:
	;
	v712 = v327 + int32(1)
	v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4)))
	if v708 == int32(100) {
		goto L177
	} else {
		goto L178
	}
L177:
	;
	v718 = int32(-10)
	goto L179
L178:
	;
	v718 = int32(10)
	goto L179
L179:
	;
	v721 = m.G0
	v723 = v721 - int32(80)
	if v713&v718 < int32(0) {
		goto L181
	} else {
		goto L182
	}
L180:
	;
	v786 = v779 + (v43 + v33) + v58
	v788 = v339 + int32(4)
	v789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v791 = v779 - v27
	if base.Ui32(v790+v791) <= base.Ui32(v789) {
		goto L193
	} else {
		goto L194
	}
L181:
	;
	v727 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))) = uint8(v727)
	v733 = int32(0) - v713
	v734 = v27 + int32(1)
	goto L183
L182:
	;
	v733 = v713
	v734 = v27
	goto L183
L183:
	;
	v735 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 64, 1))) = uint8(v735)
	v737 = int32(10)
	v738 = base.I32_div_u_s(v733, v737)
	v743 = v738*int32(246) + v733 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 63, 1))) = uint8(v743)
	v746 = v723 + int32(63)
	if base.Ui32(v737) <= base.Ui32(v733) {
		goto L184
	} else {
		goto L185
	}
L184:
	;
	v751 = v738
	v752 = v746
	goto L187
L185:
	;
	v769 = v746
	goto L186
L186:
	;
	v775 = v734 - int32(1)
	v776 = v769
	goto L190
L187:
	;
	v755 = v752 - int32(1)
	v757 = base.I32_div_u_s(v751, int32(10))
	v762 = v757*int32(246) + v751 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755)), 0, 1))) = uint8(v762)
	if base.Ui32(int32(9)) < base.Ui32(v751) {
		v751 = v757
		v752 = v755
		goto L187
	} else {
		goto L189
	}
L188:
	;
	v769 = v755
	goto L186
L189:
	;
	goto L188
L190:
	;
	v778 = int32(1)
	v779 = v775 + v778
	v780 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 0, 1))) = uint8(v780)
	if v780 != 0 {
		v775 = v779
		v776 = v776 + v778
		goto L190
	} else {
		goto L192
	}
L191:
	;
	goto L180
L192:
	;
	goto L191
L193:
	;
	if v779 == v27 {
		v821 = v788
		v826 = v712
		v828 = v786
		v833 = v48
		goto L55
	} else {
		goto L196
	}
L194:
	;
	goto L195
L195:
	;
	v799 = F__my_b_write(m, l0, v27, v791)
	mBase = m.M
	v800 = m.ExcPending
	if v800 != 0 {
		goto L19
	} else {
		goto L200
	}
L196:
	;
	if v791 != 0 {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	base.MemoryCopy(m, v790, v27, v791)
	goto L199
L198:
	;
	goto L199
L199:
	;
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v796 + v791
	v821 = v788
	v826 = v712
	v828 = v786
	v833 = v48
	goto L55
L200:
	;
	if v799 != 0 {
		goto L10
	} else {
		goto L201
	}
L201:
	;
	v821 = v788
	v826 = v712
	v828 = v786
	v833 = v48
	goto L55
L202:
	;
	v821 = v339
	v826 = v327
	v828 = v803 + v104
	v833 = v48
	goto L55
L203:
	;
	if v327 == v99 {
		goto L202
	} else {
		goto L206
	}
L204:
	;
	goto L205
L205:
	;
	v816 = F__my_b_write(m, l0, v99, v803)
	mBase = m.M
	v817 = m.ExcPending
	if v817 != 0 {
		goto L19
	} else {
		goto L210
	}
L206:
	;
	if v803 != 0 {
		goto L207
	} else {
		goto L208
	}
L207:
	;
	base.MemoryCopy(m, v805, v99, v803)
	goto L209
L208:
	;
	goto L209
L209:
	;
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v811 + v327 - v40 - v58
	goto L202
L210:
	;
	if v816 != 0 {
		goto L10
	} else {
		goto L211
	}
L211:
	;
	goto L202
L212:
	;
	v875 = v828
	goto L1
}

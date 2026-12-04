package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN7Manager10tryCaptureERK5Frame(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v31 int64
	_ = v31
	var v33 int64
	_ = v33
	var v36 int64
	_ = v36
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int64
	_ = v71
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v93 int64
	_ = v93
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int64
	_ = v121
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v137 int64
	_ = v137
	var v141 int32
	_ = v141
	var v142 int64
	_ = v142
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v160 int64
	_ = v160
	var v165 int32
	_ = v165
	var v166 int64
	_ = v166
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v184 int64
	_ = v184
	var v186 int32
	_ = v186
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int64
	_ = v214
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int64
	_ = v251
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v267 int64
	_ = v267
	var v271 int32
	_ = v271
	var v272 int64
	_ = v272
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v409 int32
	_ = v409
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int64
	_ = v415
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v428 int32
	_ = v428
	var v431 int64
	_ = v431
	var v435 int32
	_ = v435
	var v436 int64
	_ = v436
	var v439 int32
	_ = v439
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v454 int64
	_ = v454
	var v459 int32
	_ = v459
	var v460 int64
	_ = v460
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v478 int32
	_ = v478
	var v481 int64
	_ = v481
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v491 int32
	_ = v491
	var v495 int32
	_ = v495
	var v498 int64
	_ = v498
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v519 int32
	_ = v519
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v525 int64
	_ = v525
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v534 int32
	_ = v534
	var v538 int32
	_ = v538
	var v541 int64
	_ = v541
	var v545 int32
	_ = v545
	var v546 int64
	_ = v546
	var v549 int32
	_ = v549
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v557 int32
	_ = v557
	var v561 int32
	_ = v561
	var v564 int64
	_ = v564
	var v569 int32
	_ = v569
	var v570 int64
	_ = v570
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v584 int32
	_ = v584
	var v588 int32
	_ = v588
	var v591 int64
	_ = v591
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v601 int32
	_ = v601
	var v605 int32
	_ = v605
	var v608 int64
	_ = v608
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v618 int32
	_ = v618
	var v622 int32
	_ = v622
	var v626 int32
	_ = v626
	var v629 int64
	_ = v629
	var v646 int32
	_ = v646
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v661 int32
	_ = v661
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v667 int64
	_ = v667
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v676 int32
	_ = v676
	var v680 int32
	_ = v680
	var v683 int64
	_ = v683
	var v687 int32
	_ = v687
	var v688 int64
	_ = v688
	var v691 int32
	_ = v691
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v699 int32
	_ = v699
	var v703 int32
	_ = v703
	var v706 int64
	_ = v706
	var v711 int32
	_ = v711
	var v712 int64
	_ = v712
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v722 int32
	_ = v722
	var v726 int32
	_ = v726
	var v730 int32
	_ = v730
	var v733 int64
	_ = v733
	var v735 int32
	_ = v735
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v743 int32
	_ = v743
	var v747 int32
	_ = v747
	var v750 int64
	_ = v750
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v758 int32
	_ = v758
	var v762 int32
	_ = v762
	var v766 int32
	_ = v766
	var v769 int64
	_ = v769
	var v771 int32
	_ = v771
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v779 int32
	_ = v779
	var v783 int32
	_ = v783
	var v786 int64
	_ = v786
	var v791 int32
	_ = v791
	var v793 int32
	_ = v793
	var v794, v794__h uint64
	_, _ = v794, v794__h
	var v799 int32
	_ = v799
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v807 int64
	_ = v807
	var v810 int32
	_ = v810
	var v812 int32
	_ = v812
	var v816 int32
	_ = v816
	var v820 int32
	_ = v820
	var v823 int64
	_ = v823
	var v845 int32
	_ = v845
	var v846 int64
	_ = v846
	var v852 int32
	_ = v852
	var v873 int32
	_ = v873
	var v874 int64
	_ = v874
	var v878 int32
	_ = v878
	var v880 int32
	_ = v880
	var v884 int32
	_ = v884
	var v888 int32
	_ = v888
	var v892 int32
	_ = v892
	var v895 int64
	_ = v895
	var v917 int32
	_ = v917
	v24 = m.G0
	v26 = v24 - int32(432)
	m.G0 = v26
	F__ZNSt3__25mutex4lockEv(m, l0)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	goto L4
L3:
	;
	F__ZNSt3__25mutex6unlockEv(m, l0)
	mBase = m.M
	v917 = m.ExcPending
	if v917 != 0 {
		goto L1
	} else {
		goto L395
	}
L4:
	;
	goto L7
L5:
	;
	v880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 392, 4)))
	if v880 == int32(0) {
		goto L3
	} else {
		goto L390
	}
L6:
	;
	v873 = int32(m.ExcTag)
	v874 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	F__ZNSt3__25mutex6unlockEv(m, l0)
	mBase = m.M
	v878 = m.ExcPending
	if v878 != 0 {
		goto L1
	} else {
		goto L389
	}
L7:
	;
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 8)))
	if v30 != v31 {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	goto L5
L9:
	;
	v845 = int32(m.ExcTag)
	v846 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v26+int32(344))
	mBase = m.M
	v852 = m.ExcPending
	if v852 != 0 {
		goto L6
	} else {
		goto L388
	}
L10:
	;
	v793 = int32(0)
	base.Simd_p_fx783(m, v68)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 392, 4))) = v68
	v799 = v68 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 400, 4))) = v799
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 396, 4))) = v799
	goto L377
L11:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 529, 1))))
	v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 8)))
	if v33 == v93 {
		goto L30
	} else {
		goto L31
	}
L12:
	;
	v41 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 376, 8))) = v41
	v43 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 360, 4))) = v43
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 392, 8))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 400, 4))) = v43
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 384, 8))) = int64(5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 368, 8))) = v31
	v52 = int32(110)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 352, 1))) = uint8(v52)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 356, 4))) = v54
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 344, 8))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 420, 4))) = v43
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 412, 8))) = v41
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 428, 1))) = uint8(v43)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 424, 4))) = v26 + int32(412)
	goto L16
L13:
	;
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
	if v33 == int64(0) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	if base.Ui64(v36) < base.Ui64(int64(2)) {
		goto L11
	} else {
		goto L15
	}
L15:
	;
	goto L12
L16:
	;
	v68 = F__Znwm(m, int32(16))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v70 = int32(m.ExcTag)
	v71 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v75 = v26 + int32(424)
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 1))))
	if v78 != 0 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L10
L20:
	;
	{
		m.ExcTag = uint32(v70)
		m.ExcVals[0] = uint64(v71)
		m.ExcPending = 1
	}
	goto L9
L21:
	;
	goto L20
L22:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	if v80 == int32(0) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4))) = v80
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 4)))
	F___wrap_free(m, v85)
	mBase = m.M
	goto L21
L24:
	;
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 328, 4)))
	if v756 != 0 {
		goto L362
	} else {
		goto L363
	}
L25:
	;
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 412, 8))) = int64(0)
	goto L317
L26:
	;
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 256, 4)))
	if v614 == int32(0) {
		goto L3
	} else {
		goto L312
	}
L27:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	if v280 != 0 {
		goto L97
	} else {
		goto L98
	}
L28:
	;
	v184 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 240, 8))) = v184
	v186 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 224, 4))) = v186
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 256, 8))) = v184
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 264, 4))) = v186
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 248, 8))) = int64(4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 232, 8))) = v30
	v195 = int32(110)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 216, 1))) = uint8(v195)
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 220, 4))) = v197
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 344, 8))) = v184
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 420, 4))) = v186
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 412, 8))) = v184
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 428, 1))) = uint8(v186)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 424, 4))) = v26 + int32(412)
	goto L71
L29:
	;
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 530, 1))))
	if v176 != 0 {
		goto L28
	} else {
		goto L67
	}
L30:
	;
	if v92&int32(1) == int32(0) {
		goto L29
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	if v92&int32(1) != 0 {
		goto L28
	} else {
		goto L66
	}
L33:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 531, 1))))
	if v99 != 0 {
		goto L28
	} else {
		goto L34
	}
L34:
	;
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 530, 1))))
	if v100 != 0 {
		goto L28
	} else {
		goto L35
	}
L35:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 412, 8))) = int64(0)
	goto L36
L36:
	;
	v107 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc(m, v26+int32(276), int32(8693047))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v165 = int32(m.ExcTag)
	v166 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v26+int32(412))
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L9
	} else {
		goto L62
	}
L39:
	;
	goto L40
L40:
	;
	F__ZN7Manager5frameEijRKNSt3__210shared_ptrI7SessionEEyNS0_12basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE(m, v26+int32(288), l0, int32(112), v101, v26+int32(412), v33, v107)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v141 = int32(m.ExcTag)
	v142 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v145 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 11, 1))))
	if v145 < int32(0) {
		goto L55
	} else {
		goto L56
	}
L43:
	;
	goto L44
L44:
	;
	F__ZN7Manager4emitE5Frame(m, l0, v26+int32(288))
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v120 = int32(m.ExcTag)
	v121 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 328, 4)))
	if v124 != 0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	goto L24
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 332, 4))) = v124
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 336, 4)))
	if v124 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	goto L50
L50:
	;
	{
		m.ExcTag = uint32(v120)
		m.ExcVals[0] = uint64(v121)
		m.ExcPending = 1
	}
	goto L42
L51:
	;
	goto L50
L52:
	;
	F_dlfree(m, v124)
	mBase = m.M
	goto L51
L53:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v130 == int32(0) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v134 = F_malloc_usable_size(m, v124)
	mBase = m.M
	v137 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v134))
	goto L52
L55:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 8, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	if v149 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	goto L57
L57:
	;
	{
		m.ExcTag = uint32(v141)
		m.ExcVals[0] = uint64(v142)
		m.ExcPending = 1
	}
	goto L38
L58:
	;
	goto L57
L59:
	;
	F_dlfree(m, v149)
	mBase = m.M
	goto L58
L60:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v153 == int32(0) {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v157 = F_malloc_usable_size(m, v149)
	mBase = m.M
	v160 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v157))
	goto L59
L62:
	;
	goto L63
L63:
	;
	{
		m.ExcTag = uint32(v165)
		m.ExcVals[0] = uint64(v166)
		m.ExcPending = 1
	}
	goto L65
L65:
	;
	goto L6
L66:
	;
	goto L29
L67:
	;
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 531, 1))))
	if v177 != 0 {
		goto L28
	} else {
		goto L68
	}
L68:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
	if v178 == int32(0) {
		goto L27
	} else {
		goto L69
	}
L69:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 232, 4)))
	if v181 == int32(1) {
		goto L27
	} else {
		goto L70
	}
L70:
	;
	goto L25
L71:
	;
	goto L74
L73:
	;
	v271 = int32(m.ExcTag)
	v272 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v26+int32(344))
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L9
	} else {
		goto L93
	}
L74:
	;
	v211 = F__Znwm(m, int32(7))
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8602472, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 3, 4))) = v236
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8602469, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4))) = v239
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 256, 4))) = v211
	v243 = v211 + int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 264, 4))) = v243
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 260, 4))) = v243
	goto L82
L76:
	;
	v213 = int32(m.ExcTag)
	v214 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v218 = v26 + int32(424)
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 1))))
	if v221 != 0 {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	goto L75
L78:
	;
	{
		m.ExcTag = uint32(v213)
		m.ExcVals[0] = uint64(v214)
		m.ExcPending = 1
	}
	goto L73
L79:
	;
	goto L78
L80:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
	if v223 == int32(0) {
		goto L79
	} else {
		goto L81
	}
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 4, 4))) = v223
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 8, 4)))
	F___wrap_free(m, v228)
	mBase = m.M
	goto L79
L82:
	;
	F__ZN7Manager4emitE5Frame(m, l0, v26+int32(216))
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v250 = int32(m.ExcTag)
	v251 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 256, 4)))
	if v254 != 0 {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	goto L26
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 260, 4))) = v254
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 264, 4)))
	if v254 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L87:
	;
	goto L88
L88:
	;
	{
		m.ExcTag = uint32(v250)
		m.ExcVals[0] = uint64(v251)
		m.ExcPending = 1
	}
	goto L73
L89:
	;
	goto L88
L90:
	;
	F_dlfree(m, v254)
	mBase = m.M
	goto L89
L91:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v260 == int32(0) {
		goto L90
	} else {
		goto L92
	}
L92:
	;
	v264 = F_malloc_usable_size(m, v254)
	mBase = m.M
	v267 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v264))
	goto L90
L93:
	;
	goto L94
L94:
	;
	{
		m.ExcTag = uint32(v271)
		m.ExcVals[0] = uint64(v272)
		m.ExcPending = 1
	}
	goto L96
L96:
	;
	goto L6
L97:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 232, 4)))
	if v281 != int32(1) {
		goto L25
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v284 != 0 {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	goto L99
L101:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 232, 4)))
	if v285 != int32(1) {
		goto L25
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
	if v288 != 0 {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	goto L103
L105:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 232, 4)))
	if v289 != int32(1) {
		goto L25
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
	if v292 != 0 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	goto L107
L109:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 232, 4)))
	if v293 != int32(1) {
		goto L25
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	if v296 != 0 {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	goto L111
L113:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 232, 4)))
	if v297 != int32(1) {
		goto L25
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	if v300 != 0 {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	goto L115
L117:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 232, 4)))
	if v301 != int32(1) {
		goto L25
	} else {
		goto L120
	}
L118:
	;
	goto L119
L119:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4)))
	if v304 != 0 {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	goto L119
L121:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 232, 4)))
	if v305 != int32(1) {
		goto L25
	} else {
		goto L124
	}
L122:
	;
	goto L123
L123:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	if v308 != 0 {
		goto L125
	} else {
		goto L126
	}
L124:
	;
	goto L123
L125:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 232, 4)))
	if v309 != int32(1) {
		goto L25
	} else {
		goto L128
	}
L126:
	;
	goto L127
L127:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4)))
	if v312 != 0 {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	goto L127
L129:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 232, 4)))
	if v313 != int32(1) {
		goto L25
	} else {
		goto L132
	}
L130:
	;
	goto L131
L131:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4)))
	if v316 != 0 {
		goto L133
	} else {
		goto L134
	}
L132:
	;
	goto L131
L133:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 232, 4)))
	if v317 != int32(1) {
		goto L25
	} else {
		goto L136
	}
L134:
	;
	goto L135
L135:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4)))
	if v320 != 0 {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	goto L135
L137:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 232, 4)))
	if v321 != int32(1) {
		goto L25
	} else {
		goto L140
	}
L138:
	;
	goto L139
L139:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4)))
	if v324 != 0 {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	goto L139
L141:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 232, 4)))
	if v325 != int32(1) {
		goto L25
	} else {
		goto L144
	}
L142:
	;
	goto L143
L143:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	if v328 != 0 {
		goto L145
	} else {
		goto L146
	}
L144:
	;
	goto L143
L145:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 232, 4)))
	if v329 != int32(1) {
		goto L25
	} else {
		goto L148
	}
L146:
	;
	goto L147
L147:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	if v332 != 0 {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	goto L147
L149:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 232, 4)))
	if v333 != int32(1) {
		goto L25
	} else {
		goto L152
	}
L150:
	;
	goto L151
L151:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	if v336 != 0 {
		goto L153
	} else {
		goto L154
	}
L152:
	;
	goto L151
L153:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 232, 4)))
	if v337 != int32(1) {
		goto L25
	} else {
		goto L156
	}
L154:
	;
	goto L155
L155:
	;
	if v36 != int64(0) {
		goto L158
	} else {
		goto L159
	}
L156:
	;
	goto L155
L157:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 412, 8))) = int64(0)
	goto L267
L158:
	;
	v392 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 529, 1))) = uint8(v392)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 8))) = v33
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 412, 8))) = int64(0)
	goto L222
L159:
	;
	if v178 != 0 {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	v342 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 240, 1))))
	if v342&int32(1) != 0 {
		goto L157
	} else {
		goto L163
	}
L161:
	;
	goto L162
L162:
	;
	if v280 != 0 {
		goto L164
	} else {
		goto L165
	}
L163:
	;
	goto L162
L164:
	;
	v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 240, 1))))
	if v345&int32(1) != 0 {
		goto L157
	} else {
		goto L167
	}
L165:
	;
	goto L166
L166:
	;
	if v284 != 0 {
		goto L168
	} else {
		goto L169
	}
L167:
	;
	goto L166
L168:
	;
	v348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 240, 1))))
	if v348&int32(1) != 0 {
		goto L157
	} else {
		goto L171
	}
L169:
	;
	goto L170
L170:
	;
	if v288 != 0 {
		goto L172
	} else {
		goto L173
	}
L171:
	;
	goto L170
L172:
	;
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 240, 1))))
	if v351&int32(1) != 0 {
		goto L157
	} else {
		goto L175
	}
L173:
	;
	goto L174
L174:
	;
	if v292 != 0 {
		goto L176
	} else {
		goto L177
	}
L175:
	;
	goto L174
L176:
	;
	v354 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 240, 1))))
	if v354&int32(1) != 0 {
		goto L157
	} else {
		goto L179
	}
L177:
	;
	goto L178
L178:
	;
	if v296 != 0 {
		goto L180
	} else {
		goto L181
	}
L179:
	;
	goto L178
L180:
	;
	v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 240, 1))))
	if v357&int32(1) != 0 {
		goto L157
	} else {
		goto L183
	}
L181:
	;
	goto L182
L182:
	;
	if v300 != 0 {
		goto L184
	} else {
		goto L185
	}
L183:
	;
	goto L182
L184:
	;
	v360 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 240, 1))))
	if v360&int32(1) != 0 {
		goto L157
	} else {
		goto L187
	}
L185:
	;
	goto L186
L186:
	;
	if v304 != 0 {
		goto L188
	} else {
		goto L189
	}
L187:
	;
	goto L186
L188:
	;
	v363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 240, 1))))
	if v363&int32(1) != 0 {
		goto L157
	} else {
		goto L191
	}
L189:
	;
	goto L190
L190:
	;
	if v308 != 0 {
		goto L192
	} else {
		goto L193
	}
L191:
	;
	goto L190
L192:
	;
	v366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 240, 1))))
	if v366&int32(1) != 0 {
		goto L157
	} else {
		goto L195
	}
L193:
	;
	goto L194
L194:
	;
	if v312 != 0 {
		goto L196
	} else {
		goto L197
	}
L195:
	;
	goto L194
L196:
	;
	v369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 240, 1))))
	if v369&int32(1) != 0 {
		goto L157
	} else {
		goto L199
	}
L197:
	;
	goto L198
L198:
	;
	if v316 != 0 {
		goto L200
	} else {
		goto L201
	}
L199:
	;
	goto L198
L200:
	;
	v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 240, 1))))
	if v372&int32(1) != 0 {
		goto L157
	} else {
		goto L203
	}
L201:
	;
	goto L202
L202:
	;
	if v320 != 0 {
		goto L204
	} else {
		goto L205
	}
L203:
	;
	goto L202
L204:
	;
	v375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 240, 1))))
	if v375&int32(1) != 0 {
		goto L157
	} else {
		goto L207
	}
L205:
	;
	goto L206
L206:
	;
	if v324 != 0 {
		goto L208
	} else {
		goto L209
	}
L207:
	;
	goto L206
L208:
	;
	v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 240, 1))))
	if v378&int32(1) != 0 {
		goto L157
	} else {
		goto L211
	}
L209:
	;
	goto L210
L210:
	;
	if v328 != 0 {
		goto L212
	} else {
		goto L213
	}
L211:
	;
	goto L210
L212:
	;
	v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 240, 1))))
	if v381&int32(1) != 0 {
		goto L157
	} else {
		goto L215
	}
L213:
	;
	goto L214
L214:
	;
	if v332 != 0 {
		goto L216
	} else {
		goto L217
	}
L215:
	;
	goto L214
L216:
	;
	v384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 240, 1))))
	if v384&int32(1) != 0 {
		goto L157
	} else {
		goto L219
	}
L217:
	;
	goto L218
L218:
	;
	if v336 == int32(0) {
		goto L158
	} else {
		goto L220
	}
L219:
	;
	goto L218
L220:
	;
	v389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 240, 1))))
	if v389&int32(1) != 0 {
		goto L157
	} else {
		goto L221
	}
L221:
	;
	goto L158
L222:
	;
	v401 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc(m, v26+int32(4), int32(8693047))
	mBase = m.M
	v402 = m.ExcPending
	if v402 != 0 {
		goto L224
	} else {
		goto L225
	}
L223:
	;
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 56, 4)))
	if v468 != 0 {
		goto L252
	} else {
		goto L253
	}
L224:
	;
	v459 = int32(m.ExcTag)
	v460 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v26+int32(412))
	mBase = m.M
	v466 = m.ExcPending
	if v466 != 0 {
		goto L9
	} else {
		goto L248
	}
L225:
	;
	goto L226
L226:
	;
	F__ZN7Manager5frameEijRKNSt3__210shared_ptrI7SessionEEyNS0_12basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE(m, v26+int32(16), l0, int32(112), v395, v26+int32(412), v33, v401)
	mBase = m.M
	v409 = m.ExcPending
	if v409 != 0 {
		goto L228
	} else {
		goto L229
	}
L227:
	;
	goto L223
L228:
	;
	v435 = int32(m.ExcTag)
	v436 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v439 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 11, 1))))
	if v439 < int32(0) {
		goto L241
	} else {
		goto L242
	}
L229:
	;
	goto L230
L230:
	;
	F__ZN7Manager4emitE5Frame(m, l0, v26+int32(16))
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L232
	} else {
		goto L233
	}
L231:
	;
	goto L227
L232:
	;
	v414 = int32(m.ExcTag)
	v415 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 56, 4)))
	if v418 != 0 {
		goto L234
	} else {
		goto L235
	}
L233:
	;
	goto L231
L234:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 60, 4))) = v418
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 4)))
	if v418 == int32(0) {
		goto L238
	} else {
		goto L239
	}
L235:
	;
	goto L236
L236:
	;
	{
		m.ExcTag = uint32(v414)
		m.ExcVals[0] = uint64(v415)
		m.ExcPending = 1
	}
	goto L228
L237:
	;
	goto L236
L238:
	;
	F_dlfree(m, v418)
	mBase = m.M
	goto L237
L239:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v424 == int32(0) {
		goto L238
	} else {
		goto L240
	}
L240:
	;
	v428 = F_malloc_usable_size(m, v418)
	mBase = m.M
	v431 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v428))
	goto L238
L241:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 8, 4)))
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 4)))
	if v443 == int32(0) {
		goto L245
	} else {
		goto L246
	}
L242:
	;
	goto L243
L243:
	;
	{
		m.ExcTag = uint32(v435)
		m.ExcVals[0] = uint64(v436)
		m.ExcPending = 1
	}
	goto L224
L244:
	;
	goto L243
L245:
	;
	F_dlfree(m, v443)
	mBase = m.M
	goto L244
L246:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v447 == int32(0) {
		goto L245
	} else {
		goto L247
	}
L247:
	;
	v451 = F_malloc_usable_size(m, v443)
	mBase = m.M
	v454 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v451))
	goto L245
L248:
	;
	goto L249
L249:
	;
	{
		m.ExcTag = uint32(v459)
		m.ExcVals[0] = uint64(v460)
		m.ExcPending = 1
	}
	goto L251
L251:
	;
	goto L6
L252:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 60, 4))) = v468
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 4)))
	if v468 == int32(0) {
		goto L256
	} else {
		goto L257
	}
L253:
	;
	goto L254
L254:
	;
	v483 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 11, 1))))
	if v483 < int32(0) {
		goto L259
	} else {
		goto L260
	}
L255:
	;
	goto L254
L256:
	;
	F_dlfree(m, v468)
	mBase = m.M
	goto L255
L257:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v474 == int32(0) {
		goto L256
	} else {
		goto L258
	}
L258:
	;
	v478 = F_malloc_usable_size(m, v468)
	mBase = m.M
	v481 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v478))
	goto L256
L259:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 8, 4)))
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 4)))
	if v487 == int32(0) {
		goto L263
	} else {
		goto L264
	}
L260:
	;
	goto L261
L261:
	;
	F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v26+int32(412))
	mBase = m.M
	v503 = m.ExcPending
	if v503 != 0 {
		goto L9
	} else {
		goto L266
	}
L262:
	;
	goto L261
L263:
	;
	F_dlfree(m, v487)
	mBase = m.M
	goto L262
L264:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v491 == int32(0) {
		goto L263
	} else {
		goto L265
	}
L265:
	;
	v495 = F_malloc_usable_size(m, v487)
	mBase = m.M
	v498 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v495))
	goto L263
L266:
	;
	goto L3
L267:
	;
	v510 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc(m, v26+int32(76), int32(8613695))
	mBase = m.M
	v511 = m.ExcPending
	if v511 != 0 {
		goto L269
	} else {
		goto L270
	}
L268:
	;
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 128, 4)))
	if v578 != 0 {
		goto L297
	} else {
		goto L298
	}
L269:
	;
	v569 = int32(m.ExcTag)
	v570 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v26+int32(412))
	mBase = m.M
	v576 = m.ExcPending
	if v576 != 0 {
		goto L9
	} else {
		goto L293
	}
L270:
	;
	goto L271
L271:
	;
	F__ZN7Manager5frameEijRKNSt3__210shared_ptrI7SessionEEyNS0_12basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE(m, v26+int32(88), l0, int32(110), v504, v26+int32(412), int64(2), v510)
	mBase = m.M
	v519 = m.ExcPending
	if v519 != 0 {
		goto L273
	} else {
		goto L274
	}
L272:
	;
	goto L268
L273:
	;
	v545 = int32(m.ExcTag)
	v546 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v549 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 11, 1))))
	if v549 < int32(0) {
		goto L286
	} else {
		goto L287
	}
L274:
	;
	goto L275
L275:
	;
	F__ZN7Manager4emitE5Frame(m, l0, v26+int32(88))
	mBase = m.M
	v523 = m.ExcPending
	if v523 != 0 {
		goto L277
	} else {
		goto L278
	}
L276:
	;
	goto L272
L277:
	;
	v524 = int32(m.ExcTag)
	v525 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 128, 4)))
	if v528 != 0 {
		goto L279
	} else {
		goto L280
	}
L278:
	;
	goto L276
L279:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 132, 4))) = v528
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 136, 4)))
	if v528 == int32(0) {
		goto L283
	} else {
		goto L284
	}
L280:
	;
	goto L281
L281:
	;
	{
		m.ExcTag = uint32(v524)
		m.ExcVals[0] = uint64(v525)
		m.ExcPending = 1
	}
	goto L273
L282:
	;
	goto L281
L283:
	;
	F_dlfree(m, v528)
	mBase = m.M
	goto L282
L284:
	;
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v534 == int32(0) {
		goto L283
	} else {
		goto L285
	}
L285:
	;
	v538 = F_malloc_usable_size(m, v528)
	mBase = m.M
	v541 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v538))
	goto L283
L286:
	;
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 8, 4)))
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 4)))
	if v553 == int32(0) {
		goto L290
	} else {
		goto L291
	}
L287:
	;
	goto L288
L288:
	;
	{
		m.ExcTag = uint32(v545)
		m.ExcVals[0] = uint64(v546)
		m.ExcPending = 1
	}
	goto L269
L289:
	;
	goto L288
L290:
	;
	F_dlfree(m, v553)
	mBase = m.M
	goto L289
L291:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v557 == int32(0) {
		goto L290
	} else {
		goto L292
	}
L292:
	;
	v561 = F_malloc_usable_size(m, v553)
	mBase = m.M
	v564 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v561))
	goto L290
L293:
	;
	goto L294
L294:
	;
	{
		m.ExcTag = uint32(v569)
		m.ExcVals[0] = uint64(v570)
		m.ExcPending = 1
	}
	goto L296
L296:
	;
	goto L6
L297:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 132, 4))) = v578
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 136, 4)))
	if v578 == int32(0) {
		goto L301
	} else {
		goto L302
	}
L298:
	;
	goto L299
L299:
	;
	v593 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 11, 1))))
	if v593 < int32(0) {
		goto L304
	} else {
		goto L305
	}
L300:
	;
	goto L299
L301:
	;
	F_dlfree(m, v578)
	mBase = m.M
	goto L300
L302:
	;
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v584 == int32(0) {
		goto L301
	} else {
		goto L303
	}
L303:
	;
	v588 = F_malloc_usable_size(m, v578)
	mBase = m.M
	v591 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v588))
	goto L301
L304:
	;
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 8, 4)))
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 4)))
	if v597 == int32(0) {
		goto L308
	} else {
		goto L309
	}
L305:
	;
	goto L306
L306:
	;
	F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v26+int32(412))
	mBase = m.M
	v613 = m.ExcPending
	if v613 != 0 {
		goto L9
	} else {
		goto L311
	}
L307:
	;
	goto L306
L308:
	;
	F_dlfree(m, v597)
	mBase = m.M
	goto L307
L309:
	;
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v601 == int32(0) {
		goto L308
	} else {
		goto L310
	}
L310:
	;
	v605 = F_malloc_usable_size(m, v597)
	mBase = m.M
	v608 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v605))
	goto L308
L311:
	;
	goto L3
L312:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 260, 4))) = v614
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 264, 4)))
	if v614 == int32(0) {
		goto L314
	} else {
		goto L315
	}
L313:
	;
	goto L3
L314:
	;
	F_dlfree(m, v614)
	mBase = m.M
	goto L313
L315:
	;
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v622 == int32(0) {
		goto L314
	} else {
		goto L316
	}
L316:
	;
	v626 = F_malloc_usable_size(m, v614)
	mBase = m.M
	v629 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v626))
	goto L314
L317:
	;
	v652 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc(m, v26+int32(148), int32(8408975))
	mBase = m.M
	v653 = m.ExcPending
	if v653 != 0 {
		goto L319
	} else {
		goto L320
	}
L318:
	;
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 200, 4)))
	if v720 != 0 {
		goto L347
	} else {
		goto L348
	}
L319:
	;
	v711 = int32(m.ExcTag)
	v712 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v26+int32(412))
	mBase = m.M
	v718 = m.ExcPending
	if v718 != 0 {
		goto L9
	} else {
		goto L343
	}
L320:
	;
	goto L321
L321:
	;
	F__ZN7Manager5frameEijRKNSt3__210shared_ptrI7SessionEEyNS0_12basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE(m, v26+int32(160), l0, int32(110), v646, v26+int32(412), int64(1), v652)
	mBase = m.M
	v661 = m.ExcPending
	if v661 != 0 {
		goto L323
	} else {
		goto L324
	}
L322:
	;
	goto L318
L323:
	;
	v687 = int32(m.ExcTag)
	v688 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v691 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 11, 1))))
	if v691 < int32(0) {
		goto L336
	} else {
		goto L337
	}
L324:
	;
	goto L325
L325:
	;
	F__ZN7Manager4emitE5Frame(m, l0, v26+int32(160))
	mBase = m.M
	v665 = m.ExcPending
	if v665 != 0 {
		goto L327
	} else {
		goto L328
	}
L326:
	;
	goto L322
L327:
	;
	v666 = int32(m.ExcTag)
	v667 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 200, 4)))
	if v670 != 0 {
		goto L329
	} else {
		goto L330
	}
L328:
	;
	goto L326
L329:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 204, 4))) = v670
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 208, 4)))
	if v670 == int32(0) {
		goto L333
	} else {
		goto L334
	}
L330:
	;
	goto L331
L331:
	;
	{
		m.ExcTag = uint32(v666)
		m.ExcVals[0] = uint64(v667)
		m.ExcPending = 1
	}
	goto L323
L332:
	;
	goto L331
L333:
	;
	F_dlfree(m, v670)
	mBase = m.M
	goto L332
L334:
	;
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v676 == int32(0) {
		goto L333
	} else {
		goto L335
	}
L335:
	;
	v680 = F_malloc_usable_size(m, v670)
	mBase = m.M
	v683 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v680))
	goto L333
L336:
	;
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 8, 4)))
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 0, 4)))
	if v695 == int32(0) {
		goto L340
	} else {
		goto L341
	}
L337:
	;
	goto L338
L338:
	;
	{
		m.ExcTag = uint32(v687)
		m.ExcVals[0] = uint64(v688)
		m.ExcPending = 1
	}
	goto L319
L339:
	;
	goto L338
L340:
	;
	F_dlfree(m, v695)
	mBase = m.M
	goto L339
L341:
	;
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v699 == int32(0) {
		goto L340
	} else {
		goto L342
	}
L342:
	;
	v703 = F_malloc_usable_size(m, v695)
	mBase = m.M
	v706 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v703))
	goto L340
L343:
	;
	goto L344
L344:
	;
	{
		m.ExcTag = uint32(v711)
		m.ExcVals[0] = uint64(v712)
		m.ExcPending = 1
	}
	goto L346
L346:
	;
	goto L6
L347:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 204, 4))) = v720
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 208, 4)))
	if v720 == int32(0) {
		goto L351
	} else {
		goto L352
	}
L348:
	;
	goto L349
L349:
	;
	v735 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 11, 1))))
	if v735 < int32(0) {
		goto L354
	} else {
		goto L355
	}
L350:
	;
	goto L349
L351:
	;
	F_dlfree(m, v720)
	mBase = m.M
	goto L350
L352:
	;
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v726 == int32(0) {
		goto L351
	} else {
		goto L353
	}
L353:
	;
	v730 = F_malloc_usable_size(m, v720)
	mBase = m.M
	v733 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v730))
	goto L351
L354:
	;
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 8, 4)))
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 0, 4)))
	if v739 == int32(0) {
		goto L358
	} else {
		goto L359
	}
L355:
	;
	goto L356
L356:
	;
	F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v26+int32(412))
	mBase = m.M
	v755 = m.ExcPending
	if v755 != 0 {
		goto L9
	} else {
		goto L361
	}
L357:
	;
	goto L356
L358:
	;
	F_dlfree(m, v739)
	mBase = m.M
	goto L357
L359:
	;
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v743 == int32(0) {
		goto L358
	} else {
		goto L360
	}
L360:
	;
	v747 = F_malloc_usable_size(m, v739)
	mBase = m.M
	v750 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v747))
	goto L358
L361:
	;
	goto L3
L362:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 332, 4))) = v756
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 336, 4)))
	if v756 == int32(0) {
		goto L366
	} else {
		goto L367
	}
L363:
	;
	goto L364
L364:
	;
	v771 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 11, 1))))
	if v771 < int32(0) {
		goto L369
	} else {
		goto L370
	}
L365:
	;
	goto L364
L366:
	;
	F_dlfree(m, v756)
	mBase = m.M
	goto L365
L367:
	;
	v762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v762 == int32(0) {
		goto L366
	} else {
		goto L368
	}
L368:
	;
	v766 = F_malloc_usable_size(m, v756)
	mBase = m.M
	v769 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v766))
	goto L366
L369:
	;
	v774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 8, 4)))
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	if v775 == int32(0) {
		goto L373
	} else {
		goto L374
	}
L370:
	;
	goto L371
L371:
	;
	F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v26+int32(412))
	mBase = m.M
	v791 = m.ExcPending
	if v791 != 0 {
		goto L9
	} else {
		goto L376
	}
L372:
	;
	goto L371
L373:
	;
	F_dlfree(m, v775)
	mBase = m.M
	goto L372
L374:
	;
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v779 == int32(0) {
		goto L373
	} else {
		goto L375
	}
L375:
	;
	v783 = F_malloc_usable_size(m, v775)
	mBase = m.M
	v786 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v783))
	goto L373
L376:
	;
	goto L3
L377:
	;
	F__ZN7Manager4emitE5Frame(m, l0, v26+int32(352))
	mBase = m.M
	v805 = m.ExcPending
	if v805 != 0 {
		goto L379
	} else {
		goto L380
	}
L378:
	;
	goto L8
L379:
	;
	v806 = int32(m.ExcTag)
	v807 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 392, 4)))
	if v810 != 0 {
		goto L381
	} else {
		goto L382
	}
L380:
	;
	goto L378
L381:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 396, 4))) = v810
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 400, 4)))
	if v810 == int32(0) {
		goto L385
	} else {
		goto L386
	}
L382:
	;
	goto L383
L383:
	;
	{
		m.ExcTag = uint32(v806)
		m.ExcVals[0] = uint64(v807)
		m.ExcPending = 1
	}
	goto L9
L384:
	;
	goto L383
L385:
	;
	F_dlfree(m, v810)
	mBase = m.M
	goto L384
L386:
	;
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v816 == int32(0) {
		goto L385
	} else {
		goto L387
	}
L387:
	;
	v820 = F_malloc_usable_size(m, v810)
	mBase = m.M
	v823 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v820))
	goto L385
L388:
	;
	{
		m.ExcTag = uint32(v845)
		m.ExcVals[0] = uint64(v846)
		m.ExcPending = 1
	}
	goto L6
L389:
	;
	{
		m.ExcTag = uint32(v873)
		m.ExcVals[0] = uint64(v874)
		m.ExcPending = 1
	}
	goto L1
L390:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 396, 4))) = v880
	v884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 400, 4)))
	if v880 == int32(0) {
		goto L392
	} else {
		goto L393
	}
L391:
	;
	goto L3
L392:
	;
	F_dlfree(m, v880)
	mBase = m.M
	goto L391
L393:
	;
	v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v888 == int32(0) {
		goto L392
	} else {
		goto L394
	}
L394:
	;
	v892 = F_malloc_usable_size(m, v880)
	mBase = m.M
	v895 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v892))
	goto L392
L395:
	;
	m.G0 = v26 + int32(432)
	return
}
func F__ZN7Manager7quiesceERK5Frame(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int64
	_ = v28
	var v29 int64
	_ = v29
	var v31 int64
	_ = v31
	var v35 int64
	_ = v35
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int64
	_ = v65
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v95 int64
	_ = v95
	var v97 int32
	_ = v97
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int64
	_ = v125
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int64
	_ = v162
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v178 int64
	_ = v178
	var v182 int32
	_ = v182
	var v183 int64
	_ = v183
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v251 int64
	_ = v251
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v306 int64
	_ = v306
	var v308 int32
	_ = v308
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int64
	_ = v336
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int64
	_ = v373
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v386 int32
	_ = v386
	var v389 int64
	_ = v389
	var v393 int32
	_ = v393
	var v394 int64
	_ = v394
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v414 int32
	_ = v414
	var v417 int64
	_ = v417
	var v419 int32
	_ = v419
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int64
	_ = v440
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v453 int32
	_ = v453
	var v456 int64
	_ = v456
	var v460 int32
	_ = v460
	var v461 int64
	_ = v461
	var v464 int32
	_ = v464
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v472 int32
	_ = v472
	var v476 int32
	_ = v476
	var v479 int64
	_ = v479
	var v484 int32
	_ = v484
	var v485 int64
	_ = v485
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v499 int32
	_ = v499
	var v503 int32
	_ = v503
	var v506 int64
	_ = v506
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v520 int32
	_ = v520
	var v523 int64
	_ = v523
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v533 int32
	_ = v533
	var v537 int32
	_ = v537
	var v541 int32
	_ = v541
	var v544 int64
	_ = v544
	var v561 int64
	_ = v561
	var v563 int32
	_ = v563
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v591 int64
	_ = v591
	var v595 int32
	_ = v595
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v616 int32
	_ = v616
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v624 int64
	_ = v624
	var v627 int32
	_ = v627
	var v629 int32
	_ = v629
	var v633 int32
	_ = v633
	var v637 int32
	_ = v637
	var v640 int64
	_ = v640
	var v644 int32
	_ = v644
	var v645 int64
	_ = v645
	var v651 int32
	_ = v651
	var v653 int32
	_ = v653
	var v657 int32
	_ = v657
	var v661 int32
	_ = v661
	var v665 int32
	_ = v665
	var v668 int64
	_ = v668
	var v671 int32
	_ = v671
	var v674 int32
	_ = v674
	var v678 int32
	_ = v678
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v686 int64
	_ = v686
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v695 int32
	_ = v695
	var v699 int32
	_ = v699
	var v702 int64
	_ = v702
	var v722 int32
	_ = v722
	var v723 int64
	_ = v723
	var v729 int32
	_ = v729
	var v748 int32
	_ = v748
	var v749 int64
	_ = v749
	var v753 int32
	_ = v753
	var v755 int32
	_ = v755
	var v759 int32
	_ = v759
	var v763 int32
	_ = v763
	var v767 int32
	_ = v767
	var v770 int64
	_ = v770
	var v790 int32
	_ = v790
	v22 = m.G0
	v24 = v22 - int32(336)
	m.G0 = v24
	F__ZNSt3__25mutex4lockEv(m, l0)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	goto L4
L3:
	;
	F__ZNSt3__25mutex6unlockEv(m, l0)
	mBase = m.M
	v790 = m.ExcPending
	if v790 != 0 {
		goto L1
	} else {
		goto L312
	}
L4:
	;
	goto L7
L5:
	;
	v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 296, 4)))
	if v755 == int32(0) {
		goto L3
	} else {
		goto L307
	}
L6:
	;
	v748 = int32(m.ExcTag)
	v749 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	F__ZNSt3__25mutex6unlockEv(m, l0)
	mBase = m.M
	v753 = m.ExcPending
	if v753 != 0 {
		goto L1
	} else {
		goto L306
	}
L7:
	;
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 8)))
	if v28 != v29 {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	goto L5
L9:
	;
	v722 = int32(m.ExcTag)
	v723 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v24+int32(248))
	mBase = m.M
	v729 = m.ExcPending
	if v729 != 0 {
		goto L6
	} else {
		goto L305
	}
L10:
	;
	v671 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8649094, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 1))) = uint8(v671)
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8649090, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = v674
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 296, 4))) = v62
	v678 = v62 + int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 304, 4))) = v678
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 300, 4))) = v678
	goto L294
L11:
	;
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 8))) = v31 + int64(1)
	v35 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 280, 8))) = v35
	v37 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 264, 4))) = v37
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 296, 8))) = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 304, 4))) = v37
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 288, 8))) = int64(5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 272, 8))) = v29
	v46 = int32(110)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 256, 1))) = uint8(v46)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 260, 4))) = v48
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 248, 8))) = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 324, 4))) = v37
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 316, 8))) = v35
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 332, 1))) = uint8(v37)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 328, 4))) = v24 + int32(316)
	goto L14
L12:
	;
	goto L13
L13:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 529, 1))))
	if v86 != 0 {
		goto L25
	} else {
		goto L26
	}
L14:
	;
	v62 = F__Znwm(m, int32(5))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v64 = int32(m.ExcTag)
	v65 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	v69 = v24 + int32(328)
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 1))))
	if v72 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L10
L18:
	;
	{
		m.ExcTag = uint32(v64)
		m.ExcVals[0] = uint64(v65)
		m.ExcPending = 1
	}
	goto L9
L19:
	;
	goto L18
L20:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	if v74 == int32(0) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4))) = v74
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 8, 4)))
	F___wrap_free(m, v79)
	mBase = m.M
	goto L19
L22:
	;
	v561 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 160, 8))) = v561
	v563 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 144, 4))) = v563
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 176, 8))) = v561
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 184, 4))) = v563
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 168, 8))) = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 152, 8))) = v28
	v572 = int32(110)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 136, 1))) = uint8(v572)
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 140, 4))) = v574
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 248, 8))) = v561
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 324, 4))) = v563
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 316, 8))) = v561
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 332, 1))) = uint8(v563)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 328, 4))) = v24 + int32(316)
	goto L263
L23:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 232, 4)))
	if v529 == int32(0) {
		goto L3
	} else {
		goto L258
	}
L24:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	if v191 != 0 {
		goto L57
	} else {
		goto L58
	}
L25:
	;
	v95 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 216, 8))) = v95
	v97 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 200, 4))) = v97
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 232, 8))) = v95
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 240, 4))) = v97
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 224, 8))) = int64(4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 208, 8))) = v28
	v106 = int32(110)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 192, 1))) = uint8(v106)
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 196, 4))) = v108
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 248, 8))) = v95
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 324, 4))) = v97
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 316, 8))) = v95
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 332, 1))) = uint8(v97)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 328, 4))) = v24 + int32(316)
	goto L31
L26:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 531, 1))))
	if v87 != 0 {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 530, 1))))
	if v88 != 0 {
		goto L25
	} else {
		goto L28
	}
L28:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
	if v89 == int32(0) {
		goto L24
	} else {
		goto L29
	}
L29:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 232, 4)))
	if v92 == int32(1) {
		goto L24
	} else {
		goto L30
	}
L30:
	;
	goto L22
L31:
	;
	goto L34
L33:
	;
	v182 = int32(m.ExcTag)
	v183 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v24+int32(248))
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L9
	} else {
		goto L53
	}
L34:
	;
	v122 = F__Znwm(m, int32(7))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8602472, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 3, 4))) = v147
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8602469, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = v150
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 232, 4))) = v122
	v154 = v122 + int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 240, 4))) = v154
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 236, 4))) = v154
	goto L42
L36:
	;
	v124 = int32(m.ExcTag)
	v125 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	v129 = v24 + int32(328)
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 1))))
	if v132 != 0 {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	goto L35
L38:
	;
	{
		m.ExcTag = uint32(v124)
		m.ExcVals[0] = uint64(v125)
		m.ExcPending = 1
	}
	goto L33
L39:
	;
	goto L38
L40:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	if v134 == int32(0) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4))) = v134
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 8, 4)))
	F___wrap_free(m, v139)
	mBase = m.M
	goto L39
L42:
	;
	F__ZN7Manager4emitE5Frame(m, l0, v24+int32(192))
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v161 = int32(m.ExcTag)
	v162 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 232, 4)))
	if v165 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	goto L23
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 236, 4))) = v165
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 240, 4)))
	if v165 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L47:
	;
	goto L48
L48:
	;
	{
		m.ExcTag = uint32(v161)
		m.ExcVals[0] = uint64(v162)
		m.ExcPending = 1
	}
	goto L33
L49:
	;
	goto L48
L50:
	;
	F_dlfree(m, v165)
	mBase = m.M
	goto L49
L51:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v171 == int32(0) {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v175 = F_malloc_usable_size(m, v165)
	mBase = m.M
	v178 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v175))
	goto L50
L53:
	;
	goto L54
L54:
	;
	{
		m.ExcTag = uint32(v182)
		m.ExcVals[0] = uint64(v183)
		m.ExcPending = 1
	}
	goto L56
L56:
	;
	goto L6
L57:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 232, 4)))
	if v192 != int32(1) {
		goto L22
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v195 != 0 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	goto L59
L61:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 232, 4)))
	if v196 != int32(1) {
		goto L22
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
	if v199 != 0 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	goto L63
L65:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 232, 4)))
	if v200 != int32(1) {
		goto L22
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
	if v203 != 0 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	goto L67
L69:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 232, 4)))
	if v204 != int32(1) {
		goto L22
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	if v207 != 0 {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	goto L71
L73:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 232, 4)))
	if v208 != int32(1) {
		goto L22
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	if v211 != 0 {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	goto L75
L77:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 232, 4)))
	if v212 != int32(1) {
		goto L22
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4)))
	if v215 != 0 {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	goto L79
L81:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 232, 4)))
	if v216 != int32(1) {
		goto L22
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	if v219 != 0 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	goto L83
L85:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 232, 4)))
	if v220 != int32(1) {
		goto L22
	} else {
		goto L88
	}
L86:
	;
	goto L87
L87:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4)))
	if v223 != 0 {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	goto L87
L89:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 232, 4)))
	if v224 != int32(1) {
		goto L22
	} else {
		goto L92
	}
L90:
	;
	goto L91
L91:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4)))
	if v227 != 0 {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	goto L91
L93:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 232, 4)))
	if v228 != int32(1) {
		goto L22
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4)))
	if v231 != 0 {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	goto L95
L97:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 232, 4)))
	if v232 != int32(1) {
		goto L22
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4)))
	if v235 != 0 {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	goto L99
L101:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 232, 4)))
	if v236 != int32(1) {
		goto L22
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	if v239 != 0 {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	goto L103
L105:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 232, 4)))
	if v240 != int32(1) {
		goto L22
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	if v243 != 0 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	goto L107
L109:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 232, 4)))
	if v244 != int32(1) {
		goto L22
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	if v247 != 0 {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	goto L111
L113:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 232, 4)))
	if v248 != int32(1) {
		goto L22
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	v251 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
	if v251 != int64(0) {
		goto L118
	} else {
		goto L119
	}
L116:
	;
	goto L115
L117:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 316, 8))) = int64(0)
	goto L213
L118:
	;
	v304 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 529, 1))) = uint8(v304)
	v306 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 8))) = v306
	v308 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4))) = v308
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 48, 8))) = v306
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 56, 4))) = v308
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 8))) = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 8))) = v28
	v317 = int32(109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 1))) = uint8(v317)
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v319
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 248, 8))) = v306
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 324, 4))) = v308
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 316, 8))) = v306
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 332, 1))) = uint8(v308)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 328, 4))) = v24 + int32(316)
	goto L182
L119:
	;
	if v89 != 0 {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 240, 1))))
	if v254&int32(1) != 0 {
		goto L117
	} else {
		goto L123
	}
L121:
	;
	goto L122
L122:
	;
	if v191 != 0 {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	goto L122
L124:
	;
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 240, 1))))
	if v257&int32(1) != 0 {
		goto L117
	} else {
		goto L127
	}
L125:
	;
	goto L126
L126:
	;
	if v195 != 0 {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	goto L126
L128:
	;
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 240, 1))))
	if v260&int32(1) != 0 {
		goto L117
	} else {
		goto L131
	}
L129:
	;
	goto L130
L130:
	;
	if v199 != 0 {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	goto L130
L132:
	;
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 240, 1))))
	if v263&int32(1) != 0 {
		goto L117
	} else {
		goto L135
	}
L133:
	;
	goto L134
L134:
	;
	if v203 != 0 {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	goto L134
L136:
	;
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 240, 1))))
	if v266&int32(1) != 0 {
		goto L117
	} else {
		goto L139
	}
L137:
	;
	goto L138
L138:
	;
	if v207 != 0 {
		goto L140
	} else {
		goto L141
	}
L139:
	;
	goto L138
L140:
	;
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 240, 1))))
	if v269&int32(1) != 0 {
		goto L117
	} else {
		goto L143
	}
L141:
	;
	goto L142
L142:
	;
	if v211 != 0 {
		goto L144
	} else {
		goto L145
	}
L143:
	;
	goto L142
L144:
	;
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 240, 1))))
	if v272&int32(1) != 0 {
		goto L117
	} else {
		goto L147
	}
L145:
	;
	goto L146
L146:
	;
	if v215 != 0 {
		goto L148
	} else {
		goto L149
	}
L147:
	;
	goto L146
L148:
	;
	v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 240, 1))))
	if v275&int32(1) != 0 {
		goto L117
	} else {
		goto L151
	}
L149:
	;
	goto L150
L150:
	;
	if v219 != 0 {
		goto L152
	} else {
		goto L153
	}
L151:
	;
	goto L150
L152:
	;
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 240, 1))))
	if v278&int32(1) != 0 {
		goto L117
	} else {
		goto L155
	}
L153:
	;
	goto L154
L154:
	;
	if v223 != 0 {
		goto L156
	} else {
		goto L157
	}
L155:
	;
	goto L154
L156:
	;
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 240, 1))))
	if v281&int32(1) != 0 {
		goto L117
	} else {
		goto L159
	}
L157:
	;
	goto L158
L158:
	;
	if v227 != 0 {
		goto L160
	} else {
		goto L161
	}
L159:
	;
	goto L158
L160:
	;
	v284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 240, 1))))
	if v284&int32(1) != 0 {
		goto L117
	} else {
		goto L163
	}
L161:
	;
	goto L162
L162:
	;
	if v231 != 0 {
		goto L164
	} else {
		goto L165
	}
L163:
	;
	goto L162
L164:
	;
	v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 240, 1))))
	if v287&int32(1) != 0 {
		goto L117
	} else {
		goto L167
	}
L165:
	;
	goto L166
L166:
	;
	if v235 != 0 {
		goto L168
	} else {
		goto L169
	}
L167:
	;
	goto L166
L168:
	;
	v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 240, 1))))
	if v290&int32(1) != 0 {
		goto L117
	} else {
		goto L171
	}
L169:
	;
	goto L170
L170:
	;
	if v239 != 0 {
		goto L172
	} else {
		goto L173
	}
L171:
	;
	goto L170
L172:
	;
	v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 240, 1))))
	if v293&int32(1) != 0 {
		goto L117
	} else {
		goto L175
	}
L173:
	;
	goto L174
L174:
	;
	if v243 != 0 {
		goto L176
	} else {
		goto L177
	}
L175:
	;
	goto L174
L176:
	;
	v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 240, 1))))
	if v296&int32(1) != 0 {
		goto L117
	} else {
		goto L179
	}
L177:
	;
	goto L178
L178:
	;
	if v247 == int32(0) {
		goto L118
	} else {
		goto L180
	}
L179:
	;
	goto L178
L180:
	;
	v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 240, 1))))
	if v301&int32(1) != 0 {
		goto L117
	} else {
		goto L181
	}
L181:
	;
	goto L118
L182:
	;
	goto L185
L183:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 48, 4)))
	if v402 == int32(0) {
		goto L3
	} else {
		goto L208
	}
L184:
	;
	v393 = int32(m.ExcTag)
	v394 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v24+int32(248))
	mBase = m.M
	v400 = m.ExcPending
	if v400 != 0 {
		goto L9
	} else {
		goto L204
	}
L185:
	;
	v333 = F__Znwm(m, int32(6))
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L187
	} else {
		goto L188
	}
L186:
	;
	v358 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8693051, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 4, 2))) = uint16(v358)
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8693047, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 4))) = v361
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 48, 4))) = v333
	v365 = v333 + int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 56, 4))) = v365
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 52, 4))) = v365
	goto L193
L187:
	;
	v335 = int32(m.ExcTag)
	v336 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	v340 = v24 + int32(328)
	v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 4, 1))))
	if v343 != 0 {
		goto L190
	} else {
		goto L191
	}
L188:
	;
	goto L186
L189:
	;
	{
		m.ExcTag = uint32(v335)
		m.ExcVals[0] = uint64(v336)
		m.ExcPending = 1
	}
	goto L184
L190:
	;
	goto L189
L191:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 4)))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 4)))
	if v345 == int32(0) {
		goto L190
	} else {
		goto L192
	}
L192:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 4, 4))) = v345
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 4)))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 8, 4)))
	F___wrap_free(m, v350)
	mBase = m.M
	goto L190
L193:
	;
	F__ZN7Manager4emitE5Frame(m, l0, v24+int32(8))
	mBase = m.M
	v371 = m.ExcPending
	if v371 != 0 {
		goto L195
	} else {
		goto L196
	}
L194:
	;
	goto L183
L195:
	;
	v372 = int32(m.ExcTag)
	v373 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 48, 4)))
	if v376 != 0 {
		goto L197
	} else {
		goto L198
	}
L196:
	;
	goto L194
L197:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 52, 4))) = v376
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 56, 4)))
	if v376 == int32(0) {
		goto L201
	} else {
		goto L202
	}
L198:
	;
	goto L199
L199:
	;
	{
		m.ExcTag = uint32(v372)
		m.ExcVals[0] = uint64(v373)
		m.ExcPending = 1
	}
	goto L184
L200:
	;
	goto L199
L201:
	;
	F_dlfree(m, v376)
	mBase = m.M
	goto L200
L202:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v382 == int32(0) {
		goto L201
	} else {
		goto L203
	}
L203:
	;
	v386 = F_malloc_usable_size(m, v376)
	mBase = m.M
	v389 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v386))
	goto L201
L204:
	;
	goto L205
L205:
	;
	{
		m.ExcTag = uint32(v393)
		m.ExcVals[0] = uint64(v394)
		m.ExcPending = 1
	}
	goto L207
L207:
	;
	goto L6
L208:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 52, 4))) = v402
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 56, 4)))
	if v402 == int32(0) {
		goto L210
	} else {
		goto L211
	}
L209:
	;
	goto L3
L210:
	;
	F_dlfree(m, v402)
	mBase = m.M
	goto L209
L211:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v410 == int32(0) {
		goto L210
	} else {
		goto L212
	}
L212:
	;
	v414 = F_malloc_usable_size(m, v402)
	mBase = m.M
	v417 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v414))
	goto L210
L213:
	;
	v425 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc(m, v24+int32(68), int32(8613695))
	mBase = m.M
	v426 = m.ExcPending
	if v426 != 0 {
		goto L215
	} else {
		goto L216
	}
L214:
	;
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 120, 4)))
	if v493 != 0 {
		goto L243
	} else {
		goto L244
	}
L215:
	;
	v484 = int32(m.ExcTag)
	v485 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v24+int32(316))
	mBase = m.M
	v491 = m.ExcPending
	if v491 != 0 {
		goto L9
	} else {
		goto L239
	}
L216:
	;
	goto L217
L217:
	;
	F__ZN7Manager5frameEijRKNSt3__210shared_ptrI7SessionEEyNS0_12basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE(m, v24+int32(80), l0, int32(110), v419, v24+int32(316), int64(2), v425)
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L219
	} else {
		goto L220
	}
L218:
	;
	goto L214
L219:
	;
	v460 = int32(m.ExcTag)
	v461 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	v464 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 11, 1))))
	if v464 < int32(0) {
		goto L232
	} else {
		goto L233
	}
L220:
	;
	goto L221
L221:
	;
	F__ZN7Manager4emitE5Frame(m, l0, v24+int32(80))
	mBase = m.M
	v438 = m.ExcPending
	if v438 != 0 {
		goto L223
	} else {
		goto L224
	}
L222:
	;
	goto L218
L223:
	;
	v439 = int32(m.ExcTag)
	v440 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 120, 4)))
	if v443 != 0 {
		goto L225
	} else {
		goto L226
	}
L224:
	;
	goto L222
L225:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 124, 4))) = v443
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 128, 4)))
	if v443 == int32(0) {
		goto L229
	} else {
		goto L230
	}
L226:
	;
	goto L227
L227:
	;
	{
		m.ExcTag = uint32(v439)
		m.ExcVals[0] = uint64(v440)
		m.ExcPending = 1
	}
	goto L219
L228:
	;
	goto L227
L229:
	;
	F_dlfree(m, v443)
	mBase = m.M
	goto L228
L230:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v449 == int32(0) {
		goto L229
	} else {
		goto L231
	}
L231:
	;
	v453 = F_malloc_usable_size(m, v443)
	mBase = m.M
	v456 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v453))
	goto L229
L232:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 8, 4)))
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 4)))
	if v468 == int32(0) {
		goto L236
	} else {
		goto L237
	}
L233:
	;
	goto L234
L234:
	;
	{
		m.ExcTag = uint32(v460)
		m.ExcVals[0] = uint64(v461)
		m.ExcPending = 1
	}
	goto L215
L235:
	;
	goto L234
L236:
	;
	F_dlfree(m, v468)
	mBase = m.M
	goto L235
L237:
	;
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v472 == int32(0) {
		goto L236
	} else {
		goto L238
	}
L238:
	;
	v476 = F_malloc_usable_size(m, v468)
	mBase = m.M
	v479 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v476))
	goto L236
L239:
	;
	goto L240
L240:
	;
	{
		m.ExcTag = uint32(v484)
		m.ExcVals[0] = uint64(v485)
		m.ExcPending = 1
	}
	goto L242
L242:
	;
	goto L6
L243:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 124, 4))) = v493
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 128, 4)))
	if v493 == int32(0) {
		goto L247
	} else {
		goto L248
	}
L244:
	;
	goto L245
L245:
	;
	v508 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 11, 1))))
	if v508 < int32(0) {
		goto L250
	} else {
		goto L251
	}
L246:
	;
	goto L245
L247:
	;
	F_dlfree(m, v493)
	mBase = m.M
	goto L246
L248:
	;
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v499 == int32(0) {
		goto L247
	} else {
		goto L249
	}
L249:
	;
	v503 = F_malloc_usable_size(m, v493)
	mBase = m.M
	v506 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v503))
	goto L247
L250:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 8, 4)))
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 4)))
	if v512 == int32(0) {
		goto L254
	} else {
		goto L255
	}
L251:
	;
	goto L252
L252:
	;
	F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v24+int32(316))
	mBase = m.M
	v528 = m.ExcPending
	if v528 != 0 {
		goto L9
	} else {
		goto L257
	}
L253:
	;
	goto L252
L254:
	;
	F_dlfree(m, v512)
	mBase = m.M
	goto L253
L255:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v516 == int32(0) {
		goto L254
	} else {
		goto L256
	}
L256:
	;
	v520 = F_malloc_usable_size(m, v512)
	mBase = m.M
	v523 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v520))
	goto L254
L257:
	;
	goto L3
L258:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 236, 4))) = v529
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 240, 4)))
	if v529 == int32(0) {
		goto L260
	} else {
		goto L261
	}
L259:
	;
	goto L3
L260:
	;
	F_dlfree(m, v529)
	mBase = m.M
	goto L259
L261:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v537 == int32(0) {
		goto L260
	} else {
		goto L262
	}
L262:
	;
	v541 = F_malloc_usable_size(m, v529)
	mBase = m.M
	v544 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v541))
	goto L260
L263:
	;
	goto L266
L264:
	;
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 176, 4)))
	if v653 == int32(0) {
		goto L3
	} else {
		goto L289
	}
L265:
	;
	v644 = int32(m.ExcTag)
	v645 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v24+int32(248))
	mBase = m.M
	v651 = m.ExcPending
	if v651 != 0 {
		goto L9
	} else {
		goto L285
	}
L266:
	;
	v588 = F__Znwm(m, int32(4))
	mBase = m.M
	v589 = m.ExcPending
	if v589 != 0 {
		goto L268
	} else {
		goto L269
	}
L267:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 0, 4))) = int32(2037609826)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 176, 4))) = v588
	v616 = v588 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 184, 4))) = v616
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 180, 4))) = v616
	goto L274
L268:
	;
	v590 = int32(m.ExcTag)
	v591 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	v595 = v24 + int32(328)
	v598 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 4, 1))))
	if v598 != 0 {
		goto L271
	} else {
		goto L272
	}
L269:
	;
	goto L267
L270:
	;
	{
		m.ExcTag = uint32(v590)
		m.ExcVals[0] = uint64(v591)
		m.ExcPending = 1
	}
	goto L265
L271:
	;
	goto L270
L272:
	;
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 0, 4)))
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 0, 4)))
	if v600 == int32(0) {
		goto L271
	} else {
		goto L273
	}
L273:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 4, 4))) = v600
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 0, 4)))
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 4)))
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 8, 4)))
	F___wrap_free(m, v605)
	mBase = m.M
	goto L271
L274:
	;
	F__ZN7Manager4emitE5Frame(m, l0, v24+int32(136))
	mBase = m.M
	v622 = m.ExcPending
	if v622 != 0 {
		goto L276
	} else {
		goto L277
	}
L275:
	;
	goto L264
L276:
	;
	v623 = int32(m.ExcTag)
	v624 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 176, 4)))
	if v627 != 0 {
		goto L278
	} else {
		goto L279
	}
L277:
	;
	goto L275
L278:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 180, 4))) = v627
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 184, 4)))
	if v627 == int32(0) {
		goto L282
	} else {
		goto L283
	}
L279:
	;
	goto L280
L280:
	;
	{
		m.ExcTag = uint32(v623)
		m.ExcVals[0] = uint64(v624)
		m.ExcPending = 1
	}
	goto L265
L281:
	;
	goto L280
L282:
	;
	F_dlfree(m, v627)
	mBase = m.M
	goto L281
L283:
	;
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v633 == int32(0) {
		goto L282
	} else {
		goto L284
	}
L284:
	;
	v637 = F_malloc_usable_size(m, v627)
	mBase = m.M
	v640 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v637))
	goto L282
L285:
	;
	goto L286
L286:
	;
	{
		m.ExcTag = uint32(v644)
		m.ExcVals[0] = uint64(v645)
		m.ExcPending = 1
	}
	goto L288
L288:
	;
	goto L6
L289:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 180, 4))) = v653
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 184, 4)))
	if v653 == int32(0) {
		goto L291
	} else {
		goto L292
	}
L290:
	;
	goto L3
L291:
	;
	F_dlfree(m, v653)
	mBase = m.M
	goto L290
L292:
	;
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v661 == int32(0) {
		goto L291
	} else {
		goto L293
	}
L293:
	;
	v665 = F_malloc_usable_size(m, v653)
	mBase = m.M
	v668 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v665))
	goto L291
L294:
	;
	F__ZN7Manager4emitE5Frame(m, l0, v24+int32(256))
	mBase = m.M
	v684 = m.ExcPending
	if v684 != 0 {
		goto L296
	} else {
		goto L297
	}
L295:
	;
	goto L8
L296:
	;
	v685 = int32(m.ExcTag)
	v686 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 296, 4)))
	if v689 != 0 {
		goto L298
	} else {
		goto L299
	}
L297:
	;
	goto L295
L298:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 300, 4))) = v689
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 304, 4)))
	if v689 == int32(0) {
		goto L302
	} else {
		goto L303
	}
L299:
	;
	goto L300
L300:
	;
	{
		m.ExcTag = uint32(v685)
		m.ExcVals[0] = uint64(v686)
		m.ExcPending = 1
	}
	goto L9
L301:
	;
	goto L300
L302:
	;
	F_dlfree(m, v689)
	mBase = m.M
	goto L301
L303:
	;
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v695 == int32(0) {
		goto L302
	} else {
		goto L304
	}
L304:
	;
	v699 = F_malloc_usable_size(m, v689)
	mBase = m.M
	v702 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v699))
	goto L302
L305:
	;
	{
		m.ExcTag = uint32(v722)
		m.ExcVals[0] = uint64(v723)
		m.ExcPending = 1
	}
	goto L6
L306:
	;
	{
		m.ExcTag = uint32(v748)
		m.ExcVals[0] = uint64(v749)
		m.ExcPending = 1
	}
	goto L1
L307:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 300, 4))) = v755
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 304, 4)))
	if v755 == int32(0) {
		goto L309
	} else {
		goto L310
	}
L308:
	;
	goto L3
L309:
	;
	F_dlfree(m, v755)
	mBase = m.M
	goto L308
L310:
	;
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v763 == int32(0) {
		goto L309
	} else {
		goto L311
	}
L311:
	;
	v767 = F_malloc_usable_size(m, v755)
	mBase = m.M
	v770 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v767))
	goto L309
L312:
	;
	m.G0 = v24 + int32(336)
	return
}
func F__ZN7Manager8pickDataER5FrameRm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int64
	_ = v100
	var v101 int64
	_ = v101
	var v102 int64
	_ = v102
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v127 int64
	_ = v127
	var v134 int32
	_ = v134
	var v145 int32
	_ = v145
	var v158 int64
	_ = v158
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int64
	_ = v225
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v254 int64
	_ = v254
	var v258 int32
	_ = v258
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v285 int64
	_ = v285
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v315 int32
	_ = v315
	var v316 int64
	_ = v316
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v387 int32
	_ = v387
	var v388 int64
	_ = v388
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v404 int32
	_ = v404
	var v409 int32
	_ = v409
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v422 int64
	_ = v422
	var v424 int32
	_ = v424
	var v434 int32
	_ = v434
	var v463 int32
	_ = v463
	var v464 int64
	_ = v464
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v492 int32
	_ = v492
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v529 int32
	_ = v529
	var v533 int32
	_ = v533
	var v537 int32
	_ = v537
	var v540 int64
	_ = v540
	var v567 int32
	_ = v567
	var v579 int32
	_ = v579
	var v584 int32
	_ = v584
	var v601 int32
	_ = v601
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v614 int32
	_ = v614
	var v616 int32
	_ = v616
	var v621 int32
	_ = v621
	var v636 int32
	_ = v636
	var v640 int32
	_ = v640
	var v644 int32
	_ = v644
	var v647 int64
	_ = v647
	v4 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(32)
	m.G0 = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 8))) = int64(0)
	goto L2
L1:
	;
	if v567 != 0 {
		goto L156
	} else {
		goto L157
	}
L2:
	;
	F__ZNSt3__25mutex4lockEv(m, l0)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v463 = int32(m.ExcTag)
	v464 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	v468 = v21 + int32(20)
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 4)))
	if v469 != 0 {
		goto L137
	} else {
		goto L138
	}
L5:
	;
	v33 = v4
	v34 = int32(216)
	goto L6
L6:
	;
	if v34 == int32(344) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	F__ZNSt3__25mutex6unlockEv(m, l0)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L4
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v344 = l0 + v34
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 4)))
	if v345 != 0 {
		goto L97
	} else {
		goto L98
	}
L11:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4)))
	v57 = v33
	v60 = v53
	v61 = int32(0)
	goto L12
L12:
	;
	v74 = (v57 - v60) >> (uint(int32(3)) % 32)
	if base.Ui32(v74) <= base.Ui32(v61) {
		v567 = v60
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v78 = base.I32_rem_u_s(v76+v61, v74)
	v81 = v60 + v78<<(uint(int32(3))%32)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v82
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4))) = v84
	if v84 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v88 = base.AtomicRmwAdd32(m, v84, int32(4), int32(1))
	goto L17
L16:
	;
	goto L17
L17:
	;
	goto L19
L18:
	;
	F__ZNSt3__25mutex6unlockEv(m, v90)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L4
	} else {
		goto L88
	}
L19:
	;
	v90 = v82 + int32(16)
	F__ZNSt3__25mutex4lockEv(m, v90)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v315 = int32(m.ExcTag)
	v316 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v21+int32(12))
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L4
	} else {
		goto L87
	}
L22:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 221, 1))))
	if v93 != int32(1) {
		goto L18
	} else {
		goto L23
	}
L23:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 156, 4)))
	if v96 == int32(0) {
		goto L18
	} else {
		goto L24
	}
L24:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4)))
	v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 8)))
	v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 8, 8)))
	v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 184, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8))) = v102
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = v101
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v99
	v107 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v107
	v110 = int32(103)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v110)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	if v114 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))) = v114
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	if v114 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L26:
	;
	goto L27
L27:
	;
	if base.Ui32(v96) < base.Ui32(int32(4096)) {
		goto L32
	} else {
		goto L33
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8))) = int64(0)
	goto L27
L29:
	;
	F_dlfree(m, v114)
	mBase = m.M
	goto L28
L30:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v120 == int32(0) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v124 = F_malloc_usable_size(m, v114)
	mBase = m.M
	v127 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v124))
	goto L29
L32:
	;
	v134 = v96
	goto L34
L33:
	;
	v134 = int32(4096)
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8))) = int64(0)
	v145 = v107
	goto L35
L35:
	;
	if base.Ui32(v134) <= base.Ui32(v145) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 184, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 184, 8))) = v158 + base.I64_extend_i32_u(v134)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v166 = base.I32_rem_u_s(v61+v162+int32(1), v74)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v166
	F__ZNSt3__25mutex6unlockEv(m, v90)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L21
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 140, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 152, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182+int32(base.Ui32(v183)>>(uint(int32(10))%32))&int32(4194300))), 0, 4)))
	v192 = v189 + v183&int32(4095)
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	if base.Ui32(v193) < base.Ui32(v194) {
		goto L50
	} else {
		goto L51
	}
L40:
	;
	if v84 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4)))
	v567 = v181
	goto L1
L42:
	;
	v174 = base.AtomicRmwAdd32(m, v84, int32(4), int32(-1))
	if v174 != 0 {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	goto L44
L44:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 8, 4)))
	m.T0[v176].(func(*base.Module, int32))(m, v84)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v84)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L21
	} else {
		goto L48
	}
L46:
	;
	goto L21
L47:
	;
	goto L45
L48:
	;
	goto L41
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))) = v258
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 156, 4)))
	v264 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 156, 4))) = v263 - v264
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 152, 4)))
	v269 = v267 + v264
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 152, 4))) = v269
	if base.Ui32(int32(8192)) <= base.Ui32(v269) {
		goto L80
	} else {
		goto L81
	}
L50:
	;
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 1))) = uint8(v196)
	v258 = v193 + int32(1)
	goto L49
L51:
	;
	goto L52
L52:
	;
	goto L54
L53:
	;
	v232 = v231 + v201
	v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 1))) = uint8(v233)
	if v201 != 0 {
		goto L72
	} else {
		goto L73
	}
L54:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v201 = v193 - v200
	v203 = v201 + int32(1)
	if v203 < int32(0) {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	v231 = v220
	goto L53
L56:
	;
	v224 = int32(m.ExcTag)
	v225 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	F__ZNSt3__25mutex6unlockEv(m, v90)
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L21
	} else {
		goto L71
	}
L57:
	;
	F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L56
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v209 = v194 - v200
	v211 = v209 << (uint(int32(1)) % 32)
	if base.Ui32(v203) < base.Ui32(v211) {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L61:
	;
	v213 = v211
	goto L63
L62:
	;
	v213 = v203
	goto L63
L63:
	;
	if base.Ui32(int32(1073741823)) <= base.Ui32(v209) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v216 = int32(2147483647)
	goto L66
L65:
	;
	v216 = v213
	goto L66
L66:
	;
	if v216 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v231 = int32(0)
	goto L53
L68:
	;
	goto L69
L69:
	;
	v220 = F__Znwm(m, v216)
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L56
	} else {
		goto L70
	}
L70:
	;
	goto L55
L71:
	;
	{
		m.ExcTag = uint32(v224)
		m.ExcVals[0] = uint64(v225)
		m.ExcPending = 1
	}
	goto L21
L72:
	;
	base.MemoryCopy(m, v231, v200, v201)
	goto L74
L73:
	;
	goto L74
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v231 + v216
	v239 = v232 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))) = v239
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))) = v231
	if v200 == int32(0) {
		v258 = v239
		goto L49
	} else {
		goto L75
	}
L75:
	;
	if v200 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v258 = v239
	goto L49
L77:
	;
	F_dlfree(m, v200)
	mBase = m.M
	goto L76
L78:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v247 == int32(0) {
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v251 = F_malloc_usable_size(m, v200)
	mBase = m.M
	v254 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v251))
	goto L77
L80:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 140, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4)))
	if v274 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L81:
	;
	goto L82
L82:
	;
	v145 = v145 + int32(1)
	goto L35
L83:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 140, 4))) = v287 + int32(4)
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 152, 4))) = v291 - int32(4096)
	goto L82
L84:
	;
	F_dlfree(m, v274)
	mBase = m.M
	goto L83
L85:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v278 == int32(0) {
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v282 = F_malloc_usable_size(m, v274)
	mBase = m.M
	v285 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v282))
	goto L84
L87:
	;
	{
		m.ExcTag = uint32(v315)
		m.ExcVals[0] = uint64(v316)
		m.ExcPending = 1
	}
	goto L4
L88:
	;
	if v84 == int32(0) {
		v340 = v60
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 4)))
	v57 = v343
	v60 = v340
	v61 = v61 + int32(1)
	goto L12
L90:
	;
	v331 = base.AtomicRmwAdd32(m, v84, int32(4), int32(-1))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4)))
	if v331 != 0 {
		v340 = v332
		goto L89
	} else {
		goto L91
	}
L91:
	;
	goto L92
L92:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 8, 4)))
	m.T0[v334].(func(*base.Module, int32))(m, v84)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v84)
	mBase = m.M
	v338 = m.ExcPending
	if v338 != 0 {
		goto L4
	} else {
		goto L96
	}
L94:
	;
	goto L4
L95:
	;
	goto L93
L96:
	;
	v340 = v332
	goto L89
L97:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4)))
	if base.Ui32(v33) < base.Ui32(v346) {
		goto L101
	} else {
		goto L102
	}
L98:
	;
	v434 = v33
	goto L99
L99:
	;
	v33 = v434
	v34 = v34 + int32(8)
	goto L6
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 4))) = v424
	v434 = v424
	goto L99
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v345
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4))) = v349
	if v349 != 0 {
		goto L104
	} else {
		goto L105
	}
L102:
	;
	goto L103
L103:
	;
	goto L107
L104:
	;
	v353 = base.AtomicRmwAdd32(m, v349, int32(4), int32(1))
	goto L106
L105:
	;
	goto L106
L106:
	;
	v424 = v33 + int32(8)
	goto L100
L107:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4)))
	v357 = v33 - v356
	v359 = v357 >> (uint(int32(3)) % 32)
	v361 = v359 + int32(1)
	if base.Ui32(int32(536870912)) <= base.Ui32(v361) {
		goto L110
	} else {
		goto L111
	}
L108:
	;
	v394 = v381 + v357
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4))) = v345
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 4, 4))) = v396
	if v396 != 0 {
		goto L126
	} else {
		goto L127
	}
L109:
	;
	v387 = int32(m.ExcTag)
	v388 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	F__ZNSt3__25mutex6unlockEv(m, l0)
	mBase = m.M
	v392 = m.ExcPending
	if v392 != 0 {
		goto L4
	} else {
		goto L125
	}
L110:
	;
	F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L109
	} else {
		goto L113
	}
L111:
	;
	goto L112
L112:
	;
	v367 = v346 - v356
	v369 = v367 >> (uint(int32(2)) % 32)
	if base.Ui32(v361) < base.Ui32(v369) {
		goto L114
	} else {
		goto L115
	}
L113:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L114:
	;
	v371 = v369
	goto L116
L115:
	;
	v371 = v361
	goto L116
L116:
	;
	if base.Ui32(int32(2147483640)) <= base.Ui32(v367) {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v374 = int32(536870911)
	goto L119
L118:
	;
	v374 = v371
	goto L119
L119:
	;
	if base.Ui32(int32(536870912)) <= base.Ui32(v374) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L109
	} else {
		goto L123
	}
L121:
	;
	goto L122
L122:
	;
	v380 = v374 << (uint(int32(3)) % 32)
	v381 = F__Znwm(m, v380)
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L109
	} else {
		goto L124
	}
L123:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L124:
	;
	goto L108
L125:
	;
	{
		m.ExcTag = uint32(v387)
		m.ExcVals[0] = uint64(v388)
		m.ExcPending = 1
	}
	goto L4
L126:
	;
	v400 = base.AtomicRmwAdd32(m, v396, int32(4), int32(1))
	goto L128
L127:
	;
	goto L128
L128:
	;
	v404 = v394 - v359<<(uint(int32(3))%32)
	if v357 != 0 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	base.MemoryCopy(m, v404, v356, v357)
	goto L131
L130:
	;
	goto L131
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4))) = v381 + v380
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4))) = v404
	v409 = v394 + int32(8)
	if v356 == int32(0) {
		v424 = v409
		goto L100
	} else {
		goto L132
	}
L132:
	;
	if v356 == int32(0) {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	v424 = v409
	goto L100
L134:
	;
	F_dlfree(m, v356)
	mBase = m.M
	goto L133
L135:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v415 == int32(0) {
		goto L134
	} else {
		goto L136
	}
L136:
	;
	v419 = F_malloc_usable_size(m, v356)
	mBase = m.M
	v422 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v419))
	goto L134
L137:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 4, 4)))
	if v469 != v470 {
		goto L140
	} else {
		goto L141
	}
L138:
	;
	goto L139
L139:
	;
	{
		m.ExcTag = uint32(v463)
		m.ExcVals[0] = uint64(v464)
		m.ExcPending = 1
	}
	goto L148
L140:
	;
	v474 = v470
	goto L143
L141:
	;
	v510 = v469
	goto L142
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 4, 4))) = v469
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 8, 4)))
	if v510 == int32(0) {
		goto L153
	} else {
		goto L154
	}
L143:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474-int32(4))), 0, 4)))
	if v492 == int32(0) {
		goto L145
	} else {
		goto L146
	}
L144:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 4)))
	v510 = v509
	goto L142
L145:
	;
	v507 = v474 - int32(8)
	if v507 != v469 {
		v474 = v507
		goto L143
	} else {
		goto L151
	}
L146:
	;
	v497 = base.AtomicRmwAdd32(m, v492, int32(4), int32(-1))
	if v497 != 0 {
		goto L145
	} else {
		goto L147
	}
L147:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 0, 4)))
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 8, 4)))
	m.T0[v499].(func(*base.Module, int32))(m, v492)
	mBase = m.M
	v503 = m.ExcPending
	if v503 != 0 {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	return int32(0)
L149:
	;
	F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v492)
	mBase = m.M
	v505 = m.ExcPending
	if v505 != 0 {
		goto L148
	} else {
		goto L150
	}
L150:
	;
	goto L145
L151:
	;
	goto L144
L152:
	;
	goto L139
L153:
	;
	F_dlfree(m, v510)
	mBase = m.M
	goto L152
L154:
	;
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v533 == int32(0) {
		goto L153
	} else {
		goto L155
	}
L155:
	;
	v537 = F_malloc_usable_size(m, v510)
	mBase = m.M
	v540 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v537))
	goto L153
L156:
	;
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 4)))
	if v567 != v579 {
		goto L159
	} else {
		goto L160
	}
L157:
	;
	goto L158
L158:
	;
	m.G0 = v21 + int32(32)
	return base.B2i32(base.Ui32(v61) < base.Ui32(v74))
L159:
	;
	v584 = v579
	goto L162
L160:
	;
	v621 = v567
	goto L161
L161:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 4))) = v567
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4)))
	if v621 == int32(0) {
		goto L171
	} else {
		goto L172
	}
L162:
	;
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584-int32(4))), 0, 4)))
	if v601 == int32(0) {
		goto L164
	} else {
		goto L165
	}
L163:
	;
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4)))
	v621 = v616
	goto L161
L164:
	;
	v614 = v584 - int32(8)
	if v614 != v567 {
		v584 = v614
		goto L162
	} else {
		goto L169
	}
L165:
	;
	v606 = base.AtomicRmwAdd32(m, v601, int32(4), int32(-1))
	if v606 != 0 {
		goto L164
	} else {
		goto L166
	}
L166:
	;
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 0, 4)))
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 8, 4)))
	m.T0[v608].(func(*base.Module, int32))(m, v601)
	mBase = m.M
	v610 = m.ExcPending
	if v610 != 0 {
		goto L148
	} else {
		goto L167
	}
L167:
	;
	F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v601)
	mBase = m.M
	v612 = m.ExcPending
	if v612 != 0 {
		goto L148
	} else {
		goto L168
	}
L168:
	;
	goto L164
L169:
	;
	goto L163
L170:
	;
	goto L158
L171:
	;
	F_dlfree(m, v621)
	mBase = m.M
	goto L170
L172:
	;
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v640 == int32(0) {
		goto L171
	} else {
		goto L173
	}
L173:
	;
	v644 = F_malloc_usable_size(m, v621)
	mBase = m.M
	v647 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v644))
	goto L171
}

package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9ha_myisam16restart_rnd_nextEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int64
	_ = v9
	var v10 int64
	_ = v10
	var v12 int64
	_ = v12
	var v14 int64
	_ = v14
	var v17 int64
	_ = v17
	var v19 int64
	_ = v19
	var v21 int64
	_ = v21
	var v23 int64
	_ = v23
	var v45 int64
	_ = v45
	var v54 int64
	_ = v54
	var v62 int64
	_ = v62
	var v68 int64
	_ = v68
	var v74 int64
	_ = v74
	var v84 int64
	_ = v84
	var v95 int64
	_ = v95
	var v107 int64
	_ = v107
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v125 int64
	_ = v125
	var v126 int64
	_ = v126
	var v130 int64
	_ = v130
	var v134 int64
	_ = v134
	var v138 int64
	_ = v138
	var v139 int64
	_ = v139
	var v143 int64
	_ = v143
	var v147 int64
	_ = v147
	var v148 int64
	_ = v148
	var v152 int64
	_ = v152
	var v153 int64
	_ = v153
	var v156 int64
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	switch v5 - int32(1) {
	case 0:
		v152 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
		v153 = v152
		v156 = v153
	case 1:
		v147 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1, 1))))
		v148 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
		v156 = v147 | v148<<(uint(int64(8))%64)
	case 2:
		v138 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 2, 1))))
		v139 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1, 1))))
		v143 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
		v156 = v138 | v139<<(uint(int64(8))%64) | v143<<(uint(int64(16))%64)
	case 3:
		v125 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 3, 1))))
		v126 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 2, 1))))
		v130 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1, 1))))
		v134 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
		v156 = v125 | v126<<(uint(int64(8))%64) | v130<<(uint(int64(16))%64) | v134<<(uint(int64(24))%64)
	case 4:
		v107 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
		v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(1))), 0, 4)))
		v118 = int32(8)
		v156 = v107<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v112^base.I32_rotr(v112, int32(16)))&int32(-16711936))>>(uint(v118)%32))^base.I32_rotr(v112, v118))
	case 5:
		v74 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))))
		v84 = int64(8)
		v95 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(4))), 0, 2))))
		v156 = v74<<(uint(int64(40))%64)&int64(280375465082880) | v74<<(uint(int64(24))%64)&int64(1095216660480) | (v74<<(uint(v84)%64)&int64(4278190080) | int64(base.Ui64(v74)>>(uint(v84)%64))&int64(16711680) | (v95<<(uint(v84)%64)&int64(65280) | int64(base.Ui64(v95<<(uint(int64(48))%64))>>(uint(int64(56))%64))))
	case 6:
		v45 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))))
		v54 = int64(16)
		v62 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 2))))
		v68 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 6, 1))))
		v156 = v45<<(uint(int64(48))%64)&int64(71776119061217280) | (v45<<(uint(int64(32))%64)&int64(280375465082880) | v45<<(uint(v54)%64)&int64(1095216660480)) | (v45&int64(4278190080) | v62<<(uint(v54)%64)&int64(16711680) | (v68 | v62&int64(65280)))
	case 7:
		v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 8)))
		v10 = int64(56)
		v12 = int64(65280)
		v14 = int64(40)
		v17 = int64(16711680)
		v19 = int64(24)
		v21 = int64(4278190080)
		v23 = int64(8)
		v156 = v9<<(uint(v10)%64) | v9&v12<<(uint(v14)%64) | (v9&v17<<(uint(v19)%64) | v9&v21<<(uint(v23)%64)) | (int64(base.Ui64(v9)>>(uint(v23)%64))&v21 | int64(base.Ui64(v9)>>(uint(v19)%64))&v17 | (int64(base.Ui64(v9)>>(uint(v14)%64))&v12 | int64(base.Ui64(v9)>>(uint(v10)%64))))
	default:
		v153 = int64(0)
		v156 = v153
	}
	v157 = F_mi_rrnd(m, v3, l1, v156)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		return int32(0)
	} else {
		return v157
	}
}
func F__ZN9ha_myisam20reset_auto_incrementEy(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 96, 8))) = l1
	return int32(0)
}
func F__ZN9ha_myisam29multi_range_read_explain_infoEjPcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v9 int32
	_ = v9
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	if l1&int32(64) != 0 {
		v29 = int32(0)
	} else {
		v9 = int32(1536)
		if l1&v9 == v9 {
			v21 = int32(8570444)
		} else {
			if l1&int32(512) != 0 {
				v21 = int32(8570427)
			} else {
				if l1&int32(1024) != 0 {
					v20 = int32(8570456)
				} else {
					v20 = int32(8953159)
				}
				v21 = v20
			}
		}
		v22 = F_strlen(m, v21)
		if base.Ui32(v22) < base.Ui32(l3) {
			v24 = v22
		} else {
			v24 = l3
		}
		if v24 == int32(0) {
			v29 = v24
		} else {
			base.MemoryCopy(m, l2, v21, v24)
			v29 = v24
		}
	}
	return v29
}
func F__ZN9ha_myisam4openEPKcij(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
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
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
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
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v115 int32
	_ = v115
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
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v267 int32
	_ = v267
	var v281 int32
	_ = v281
	var v286 int32
	_ = v286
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
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v307 int32
	_ = v307
	var v316 int32
	_ = v316
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v401 int32
	_ = v401
	var v420 int32
	_ = v420
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v491 int32
	_ = v491
	var v502 int32
	_ = v502
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v536 int32
	_ = v536
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v547 int32
	_ = v547
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v629 int64
	_ = v629
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v635 int32
	_ = v635
	var v644 int32
	_ = v644
	var v645 int64
	_ = v645
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v655 int64
	_ = v655
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v665 int32
	_ = v665
	var v668 int32
	_ = v668
	var v671 int64
	_ = v671
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v684 int32
	_ = v684
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v716 int32
	_ = v716
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v724 int32
	_ = v724
	var v728 int32
	_ = v728
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v749 int32
	_ = v749
	var v752 int32
	_ = v752
	var v757 int32
	_ = v757
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v764 int32
	_ = v764
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v769 int32
	_ = v769
	var v775 int32
	_ = v775
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v782 int32
	_ = v782
	var v784 int32
	_ = v784
	var v797 int32
	_ = v797
	var v801 int32
	_ = v801
	var v811 int32
	_ = v811
	var v814 int32
	_ = v814
	var v815 int32
	_ = v815
	var v825 int32
	_ = v825
	v5 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(1056)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1048, 4))) = v5
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397926, 0, 1))))
	if v19 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v20 = l3 | int32(128)
	goto L3
L2:
	;
	v20 = l3
	goto L3
L3:
	;
	if l3&int32(4) != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v23 = l3
	goto L6
L5:
	;
	v23 = v20
	goto L6
L6:
	;
	v26 = F_mi_open(m, l1, l2, v23|int32(64))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4))) = v26
	if v26 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	m.G0 = v12 + int32(1056)
	return v825
L10:
	;
	v811 = m.G1
	v814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811+int32(368))), 0, 4)))
	goto L182
L11:
	;
	v33 = m.G1
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(368))), 0, 4)))
	goto L14
L12:
	;
	goto L13
L13:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 544, 4))) = int32(926)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 144, 4))) = v43
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 552, 4)))
	if v46 != 0 {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if v37 != 0 {
		goto L10
	} else {
		goto L15
	}
L15:
	;
	v825 = int32(-1)
	goto L9
L16:
	;
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1048, 4)))
	if v797 == int32(0) {
		goto L10
	} else {
		goto L180
	}
L17:
	;
	if v23&int32(6) != 0 {
		goto L124
	} else {
		goto L125
	}
L18:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 608, 4)))
	if v49 != int32(1) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v58 = F__Z12table2myisamP5TABLEPP12st_mi_keydefPP12st_columndefPj(m, v43, v12+int32(1052), v12+int32(1048), v12+int32(12))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L7
	} else {
		goto L20
	}
L20:
	;
	v60 = m.G1
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+int32(368))), 0, 4)))
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = v58
	if v58 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1052, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1048, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 644, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 420, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 432, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 304, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 288, 4)))
	v80 = int32(0)
	if v69 != 0 {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	goto L24
L24:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	if v536 == int32(0) {
		goto L16
	} else {
		goto L122
	}
L25:
	;
	if v525 == int32(0) {
		goto L17
	} else {
		goto L120
	}
L26:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 712, 1))))
	v91 = base.B2i32(base.Ui32(v87) < base.Ui32(int32(10)))
	goto L28
L27:
	;
	v91 = int32(0)
	goto L28
L28:
	;
	goto L31
L29:
	;
	v525 = v502
	goto L25
L30:
	;
	if v71 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L31:
	;
	v92 = int32(1)
	if v71 != v77 {
		v502 = v92
		goto L29
	} else {
		goto L34
	}
L34:
	;
	if v72 == v78 {
		goto L30
	} else {
		goto L35
	}
L35:
	;
	v502 = v92
	goto L29
L38:
	;
	if v72 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L39:
	;
	if v91 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v115 = v80
	goto L43
L41:
	;
	goto L42
L42:
	;
	v281 = v80
	goto L75
L43:
	;
	v120 = v115 * int32(68)
	v121 = v75 + v120
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 8, 1))))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 32, 4)))
	v124 = v67 + v120
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 32, 4)))
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 1))))
	switch v126 - int32(2) {
	case 0:
		goto L48
	default:
		goto L46
	case 2:
		goto L47
	}
L44:
	;
	goto L38
L45:
	;
	v267 = v115 + int32(1)
	if v267 != v71 {
		v115 = v267
		goto L43
	} else {
		goto L74
	}
L46:
	;
	v137 = int32(1)
	if v126 != v122&int32(255) {
		v502 = v137
		goto L29
	} else {
		goto L51
	}
L47:
	;
	if v122&int32(255) == int32(4) {
		goto L45
	} else {
		goto L50
	}
L48:
	;
	if v122&int32(255) == int32(2) {
		goto L45
	} else {
		goto L49
	}
L49:
	;
	goto L46
L50:
	;
	goto L46
L51:
	;
	v141 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 2))))
	v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 2))))
	if v141 != v142 {
		v502 = v137
		goto L29
	} else {
		goto L52
	}
L52:
	;
	if v141 == int32(0) {
		goto L45
	} else {
		goto L53
	}
L53:
	;
	v147 = v141 * int32(24)
	v156 = v123
	v162 = v125
	v163 = int32(0)
	goto L54
L54:
	;
	v165 = v147 + v162
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165-int32(4))), 0, 1))))
	v171 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165-int32(10))), 0, 2))))
	if v171&int32(32) == int32(0) {
		v203 = v168
		goto L56
	} else {
		goto L57
	}
L55:
	;
	goto L45
L56:
	;
	v204 = int32(6)
	v206 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165-v204)), 0, 2))))
	v207 = v156 + v147
	v210 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207-v204)), 0, 2))))
	if v206 != v210 {
		v502 = v137
		goto L29
	} else {
		goto L67
	}
L57:
	;
	v176 = v156 + v147
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176-int32(10))), 0, 1))))
	if v179&int32(32) == int32(0) {
		v203 = v168
		goto L56
	} else {
		goto L58
	}
L58:
	;
	switch v168 - int32(17) {
	case 0:
		goto L60
	case 1:
		goto L59
	default:
		v203 = v168
		goto L56
	}
L59:
	;
	v194 = int32(16)
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176-int32(4))), 0, 1))))
	if v198 == v194 {
		goto L64
	} else {
		goto L65
	}
L60:
	;
	v186 = int32(15)
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176-int32(4))), 0, 1))))
	if v190 == v186 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v193 = v186
	goto L63
L62:
	;
	v193 = int32(17)
	goto L63
L63:
	;
	v203 = v193
	goto L56
L64:
	;
	v201 = v194
	goto L66
L65:
	;
	v201 = int32(18)
	goto L66
L66:
	;
	v203 = v201
	goto L56
L67:
	;
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207-int32(4))), 0, 1))))
	if v203 != v214 {
		v502 = v137
		goto L29
	} else {
		goto L68
	}
L68:
	;
	v216 = int32(3)
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165-v216)), 0, 1))))
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207-v216)), 0, 1))))
	if v218 != v221 {
		v502 = v137
		goto L29
	} else {
		goto L69
	}
L69:
	;
	v223 = int32(8)
	v225 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165-v223)), 0, 2))))
	v228 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207-v223)), 0, 2))))
	if v225 != v228 {
		v502 = v137
		goto L29
	} else {
		goto L70
	}
L70:
	;
	v230 = int32(20)
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165-v230)), 0, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207-v230)), 0, 4)))
	if v232 != v235 {
		v502 = v137
		goto L29
	} else {
		goto L71
	}
L71:
	;
	v239 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207-int32(10))), 0, 2))))
	if (v239^v171)&int32(128) != 0 {
		v502 = v137
		goto L29
	} else {
		goto L72
	}
L72:
	;
	v243 = int32(24)
	v248 = v163 + v243
	if v147 != v248 {
		v156 = v156 - v243
		v162 = v162 - v243
		v163 = v248
		goto L54
	} else {
		goto L73
	}
L73:
	;
	goto L55
L74:
	;
	goto L44
L75:
	;
	v286 = v281 * int32(68)
	v287 = v75 + v286
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 32, 4)))
	v289 = v67 + v286
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 32, 4)))
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 8, 1))))
	switch v291 - int32(2) {
	case 0:
		goto L79
	default:
		goto L78
	case 2:
		goto L80
	}
L76:
	;
	goto L38
L77:
	;
	v420 = v281 + int32(1)
	if v420 != v71 {
		v281 = v420
		goto L75
	} else {
		goto L104
	}
L78:
	;
	v300 = int32(1)
	v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 4, 2))))
	v302 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 4, 2))))
	if v301 != v302 {
		v502 = v300
		goto L29
	} else {
		goto L83
	}
L79:
	;
	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 8, 1))))
	if v297 == int32(2) {
		goto L77
	} else {
		goto L82
	}
L80:
	;
	v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 8, 1))))
	if v294 == int32(4) {
		goto L77
	} else {
		goto L81
	}
L81:
	;
	goto L78
L82:
	;
	goto L78
L83:
	;
	if v301 == int32(0) {
		goto L77
	} else {
		goto L84
	}
L84:
	;
	v307 = v301 * int32(24)
	v316 = v288
	v322 = v290
	v323 = int32(0)
	goto L85
L85:
	;
	v325 = v307 + v322
	v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325-int32(4))), 0, 1))))
	v331 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325-int32(10))), 0, 2))))
	if v331&int32(32) == int32(0) {
		v363 = v328
		goto L87
	} else {
		goto L88
	}
L86:
	;
	goto L77
L87:
	;
	v364 = v316 + v307
	v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364-int32(4))), 0, 1))))
	if v363 != v367 {
		v502 = v300
		goto L29
	} else {
		goto L98
	}
L88:
	;
	v336 = v316 + v307
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336-int32(10))), 0, 1))))
	if v339&int32(32) == int32(0) {
		v363 = v328
		goto L87
	} else {
		goto L89
	}
L89:
	;
	switch v328 - int32(17) {
	case 0:
		goto L90
	case 1:
		goto L91
	default:
		v363 = v328
		goto L87
	}
L90:
	;
	v354 = int32(15)
	v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336-int32(4))), 0, 1))))
	if v358 == v354 {
		goto L95
	} else {
		goto L96
	}
L91:
	;
	v346 = int32(16)
	v350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336-int32(4))), 0, 1))))
	if v350 == v346 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v353 = v346
	goto L94
L93:
	;
	v353 = int32(18)
	goto L94
L94:
	;
	v363 = v353
	goto L87
L95:
	;
	v361 = v354
	goto L97
L96:
	;
	v361 = int32(17)
	goto L97
L97:
	;
	v363 = v361
	goto L87
L98:
	;
	v369 = int32(3)
	v371 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325-v369)), 0, 1))))
	v374 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364-v369)), 0, 1))))
	if v371 != v374 {
		v502 = v300
		goto L29
	} else {
		goto L99
	}
L99:
	;
	v376 = int32(8)
	v378 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325-v376)), 0, 2))))
	v381 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364-v376)), 0, 2))))
	if v378 != v381 {
		v502 = v300
		goto L29
	} else {
		goto L100
	}
L100:
	;
	v383 = int32(20)
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325-v383)), 0, 4)))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364-v383)), 0, 4)))
	if v385 != v388 {
		v502 = v300
		goto L29
	} else {
		goto L101
	}
L101:
	;
	v392 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364-int32(10))), 0, 2))))
	if (v392^v331)&int32(128) != 0 {
		v502 = v300
		goto L29
	} else {
		goto L102
	}
L102:
	;
	v396 = int32(24)
	v401 = v323 + v396
	if v307 != v401 {
		v316 = v316 - v396
		v322 = v322 - v396
		v323 = v401
		goto L85
	} else {
		goto L103
	}
L103:
	;
	goto L86
L104:
	;
	goto L76
L105:
	;
	v525 = int32(0)
	goto L25
L106:
	;
	goto L107
L107:
	;
	v442 = v68
	v444 = v72
	v446 = v76
	goto L108
L108:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 4)))
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 4)))
	if v457 == v458 {
		goto L111
	} else {
		goto L112
	}
L109:
	;
	v525 = int32(0)
	goto L25
L110:
	;
	v474 = int32(1)
	v477 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446+int32(4))), 0, 2))))
	if v471&int32(65535) != v477 {
		v502 = v474
		goto L29
	} else {
		goto L117
	}
L111:
	;
	v462 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442+int32(4))), 0, 2))))
	v471 = v462
	goto L110
L112:
	;
	goto L113
L113:
	;
	v463 = int32(1)
	if v457 != int32(3) {
		v502 = v463
		goto L29
	} else {
		goto L114
	}
L114:
	;
	if v458 != 0 {
		v502 = v463
		goto L29
	} else {
		goto L115
	}
L115:
	;
	v468 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442+int32(4))), 0, 2))))
	if v468 != int32(1) {
		v502 = v463
		goto L29
	} else {
		goto L116
	}
L116:
	;
	v471 = v463
	goto L110
L117:
	;
	v479 = int32(12)
	v481 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442+v479)), 0, 1))))
	v484 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446+v479)), 0, 1))))
	if v481 != v484 {
		v502 = v474
		goto L29
	} else {
		goto L118
	}
L118:
	;
	v486 = int32(36)
	v491 = v444 - int32(1)
	if v491 != 0 {
		v442 = v442 + v486
		v444 = v491
		v446 = v446 + v486
		goto L108
	} else {
		goto L119
	}
L119:
	;
	goto L109
L120:
	;
	v528 = m.G1
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528+int32(368))), 0, 4)))
	goto L121
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 0, 4))) = int32(190)
	goto L24
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4))) = int32(0)
	v541 = F_mi_close(m, v536)
	mBase = m.M
	v542 = m.ExcPending
	if v542 != 0 {
		goto L7
	} else {
		goto L123
	}
L123:
	;
	goto L16
L124:
	;
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v550 = F_mi_extra(m, v547, int32(13), int32(0))
	mBase = m.M
	v551 = m.ExcPending
	if v551 != 0 {
		goto L7
	} else {
		goto L127
	}
L125:
	;
	goto L126
L126:
	;
	v553 = F__ZN9ha_myisam4infoEj(m, l0, int32(26))
	mBase = m.M
	v554 = m.ExcPending
	if v554 != 0 {
		goto L7
	} else {
		goto L128
	}
L127:
	;
	goto L126
L128:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 160, 4)))
	v562 = F_fn_format(m, v12+int32(16), v558, int32(8953159), int32(8785391), int32(260))
	mBase = m.M
	v563 = m.ExcPending
	if v563 != 0 {
		goto L7
	} else {
		goto L129
	}
L129:
	;
	v564 = int32(0)
	v568 = F_my_is_symlink(m, v12+int32(16))
	mBase = m.M
	v569 = m.ExcPending
	if v569 != 0 {
		goto L7
	} else {
		goto L130
	}
L130:
	;
	if v568 != 0 {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v575 = F_my_readlink(m, v12+int32(528), v12+int32(16), int32(0))
	mBase = m.M
	v576 = m.ExcPending
	if v576 != 0 {
		goto L7
	} else {
		goto L134
	}
L132:
	;
	v584 = v564
	goto L133
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1256, 4))) = v584
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 160, 4)))
	v593 = F_fn_format(m, v12+int32(16), v589, int32(8953159), int32(8764617), int32(260))
	mBase = m.M
	v594 = m.ExcPending
	if v594 != 0 {
		goto L7
	} else {
		goto L136
	}
L134:
	;
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v582 = F_strdup_root(m, v577+int32(560), v12+int32(528))
	mBase = m.M
	v583 = m.ExcPending
	if v583 != 0 {
		goto L7
	} else {
		goto L135
	}
L135:
	;
	v584 = v582
	goto L133
L136:
	;
	v597 = F_my_is_symlink(m, v12+int32(16))
	mBase = m.M
	v598 = m.ExcPending
	if v598 != 0 {
		goto L7
	} else {
		goto L137
	}
L137:
	;
	if v597 != 0 {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v604 = F_my_readlink(m, v12+int32(528), v12+int32(16), int32(0))
	mBase = m.M
	v605 = m.ExcPending
	if v605 != 0 {
		goto L7
	} else {
		goto L141
	}
L139:
	;
	v613 = v564
	goto L140
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1260, 4))) = v613
	if v23&int32(1) == int32(0) {
		goto L143
	} else {
		goto L144
	}
L141:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v611 = F_strdup_root(m, v606+int32(560), v12+int32(528))
	mBase = m.M
	v612 = m.ExcPending
	if v612 != 0 {
		goto L7
	} else {
		goto L142
	}
L142:
	;
	v613 = v611
	goto L140
L143:
	;
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v622 = F_mi_extra(m, v619, int32(12), int32(0))
	mBase = m.M
	v623 = m.ExcPending
	if v623 != 0 {
		goto L7
	} else {
		goto L146
	}
L144:
	;
	goto L145
L145:
	;
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 0, 4)))
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 676, 4)))
	if v626 == int32(0) {
		goto L147
	} else {
		goto L148
	}
L146:
	;
	goto L145
L147:
	;
	v629 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8))) = v629 | int64(8)
	goto L149
L148:
	;
	goto L149
L149:
	;
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 0, 4)))
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 560, 4)))
	if v635&int32(36) == int32(0) {
		v661 = v634
		v662 = v635
		goto L150
	} else {
		goto L151
	}
L150:
	;
	if v662&int32(5) != 0 {
		goto L158
	} else {
		goto L159
	}
L151:
	;
	if v635&int32(1024) == int32(0) {
		goto L153
	} else {
		goto L154
	}
L152:
	;
	if v652&int32(1024) != 0 {
		v661 = v651
		v662 = v652
		goto L150
	} else {
		goto L157
	}
L153:
	;
	v644 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 637, 1))))
	if v644 != 0 {
		v651 = v634
		v652 = v635
		goto L152
	} else {
		goto L156
	}
L154:
	;
	goto L155
L155:
	;
	v645 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8))) = v645 | int64(274877906944)
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 0, 4)))
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 560, 4)))
	v651 = v649
	v652 = v650
	goto L152
L156:
	;
	goto L155
L157:
	;
	v655 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8))) = v655 | int64(16777216)
	v659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 0, 4)))
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 560, 4)))
	v661 = v659
	v662 = v660
	goto L150
L158:
	;
	v675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 0, 4)))
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v675)), 644, 4)))
	if v676 != 0 {
		goto L164
	} else {
		goto L165
	}
L159:
	;
	v665 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 638, 1))))
	if v665 == int32(0) {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	v668 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 637, 1))))
	if v668 == int32(0) {
		goto L158
	} else {
		goto L163
	}
L161:
	;
	goto L162
L162:
	;
	v671 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8))) = v671 | int64(2199023255552)
	goto L158
L163:
	;
	goto L162
L164:
	;
	v681 = int32(40)
	v682 = int32(0)
	v684 = v624
	v686 = v5
	goto L167
L165:
	;
	goto L166
L166:
	;
	v749 = m.G1
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v749+int32(368))), 0, 4)))
	goto L173
L167:
	;
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684)), 112, 4)))
	v690 = v689 + v682
	v691 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 1, 1))))
	if v691&int32(64) != 0 {
		goto L169
	} else {
		goto L170
	}
L168:
	;
	goto L166
L169:
	;
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 0, 4)))
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 420, 4)))
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690+int32(68))), 0, 4)))
	v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 8, 4)))
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v695+v681)), 0, 4))) = v701
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 112, 4)))
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v706 = v705
	v707 = v704
	goto L171
L170:
	;
	v706 = v688
	v707 = v689
	goto L171
L171:
	;
	v709 = int32(28)
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706)), 0, 4)))
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 420, 4)))
	v716 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712+v681-int32(30))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v682+v707+v709)), 0, 4))) = v716
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718)), 0, 4)))
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 260, 4)))
	v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718)), 112, 4)))
	v728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724+v682+v709)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v720+v682+v709)), 0, 4))) = v728
	v735 = v686 + int32(1)
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 0, 4)))
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 644, 4)))
	if base.Ui32(v735) < base.Ui32(v738) {
		v681 = v681 + int32(68)
		v682 = v682 + int32(120)
		v684 = v736
		v686 = v735
		goto L167
	} else {
		goto L172
	}
L172:
	;
	goto L168
L173:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 0, 4))) = int32(0)
	if v23&int32(4) != 0 {
		goto L16
	} else {
		goto L174
	}
L174:
	;
	v757 = int32(1)
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v758)), 0, 4)))
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 608, 4)))
	if v760 != v757 {
		goto L16
	} else {
		goto L175
	}
L175:
	;
	v764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397968, 0, 4)))
	switch v764 - int32(1) {
	case 0:
		goto L178
	case 1:
		v775 = v757
		goto L176
	default:
		goto L177
	}
L176:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 643, 1))) = uint8(v775)
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 0, 4)))
	v779 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 643, 1))))
	if v779 == int32(0) {
		goto L16
	} else {
		goto L179
	}
L177:
	;
	v775 = int32(0)
	goto L176
L178:
	;
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 0, 4)))
	v769 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 668, 1))))
	v775 = int32(base.Ui32(v769&int32(64)) >> (uint(int32(6)) % 32))
	goto L176
L179:
	;
	v782 = int32(27398264)
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398264, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398264, 0, 4))) = v784 + int32(1)
	goto L16
L180:
	;
	F_my_free(m, v797)
	mBase = m.M
	v801 = m.ExcPending
	if v801 != 0 {
		goto L7
	} else {
		goto L181
	}
L181:
	;
	goto L10
L182:
	;
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v814)), 0, 4)))
	v825 = v815
	goto L9
}
func F__ZN9ha_myisam7ft_initEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 4)))
	if v2 == int32(0) {
		return int32(1)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
		m.T0[v8].(func(*base.Module, int32))(m, v2)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	}
}
func F__ZN9ha_myisam7ft_readEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 4)))
	if v4 == int32(0) {
		return int32(-1)
	} else {
		v9 = int32(27406220)
		v10 = F___pthread_mutex_lock(m, v9)
		mBase = m.M
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 3516, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 3516, 4))) = v13 + int32(1)
		v18 = F___pthread_mutex_unlock(m, v9)
		mBase = m.M
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
		v22 = m.T0[v21].(func(*base.Module, int32, int32) int32)(m, v19, l1)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			return v22
		}
	}
}
func F__ZN9ha_myisam7rnd_endEv(m *base.Module, l0 int32) int32 {
	var v7 int32
	_ = v7
	F__ZN10DsMrr_impl11dsmrr_closeEv(m, l0+int32(1268))
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return int32(0)
	}
}

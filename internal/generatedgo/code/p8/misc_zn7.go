package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN7BtrBulk10pageCommitEP8PageBulkS1_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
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
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v299 int32
	_ = v299
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v321 int32
	_ = v321
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v342 int64
	_ = v342
	var v345 int64
	_ = v345
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v356 int32
	_ = v356
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v384 int32
	_ = v384
	var v388 int64
	_ = v388
	var v389 int32
	_ = v389
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v458 int32
	_ = v458
	var v461 int32
	_ = v461
	var v465, v465__h uint64
	_, _ = v465, v465__h
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v509 int32
	_ = v509
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v552 int32
	_ = v552
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v577 int32
	_ = v577
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v595 int32
	_ = v595
	var v599 int32
	_ = v599
	var v603 int32
	_ = v603
	var v606 int32
	_ = v606
	var v609 int32
	_ = v609
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v657 int32
	_ = v657
	var v659 int32
	_ = v659
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v676 int32
	_ = v676
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v701 int32
	_ = v701
	var v707 int32
	_ = v707
	var v713 int32
	_ = v713
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v726 int32
	_ = v726
	var v729 int32
	_ = v729
	var v732 int32
	_ = v732
	var v745 int32
	_ = v745
	var v747 int32
	_ = v747
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v759 int32
	_ = v759
	var v762 int32
	_ = v762
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v769 int32
	_ = v769
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v792 int32
	_ = v792
	var v796 int32
	_ = v796
	var v802 int32
	_ = v802
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v829 int32
	_ = v829
	var v831 int32
	_ = v831
	var v832 int32
	_ = v832
	var v835 int32
	_ = v835
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v858 int32
	_ = v858
	var v862 int32
	_ = v862
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v870 int32
	_ = v870
	var v873 int32
	_ = v873
	var v878 int32
	_ = v878
	var v880 int32
	_ = v880
	var v881 int32
	_ = v881
	var v882 int32
	_ = v882
	var v885 int32
	_ = v885
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v898 int32
	_ = v898
	var v901 int32
	_ = v901
	var v905 int32
	_ = v905
	var v910 int32
	_ = v910
	var v912 int32
	_ = v912
	var v913 int32
	_ = v913
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v926 int32
	_ = v926
	var v940 int32
	_ = v940
	var v941 int32
	_ = v941
	var v943 int32
	_ = v943
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v951 int32
	_ = v951
	var v970 int32
	_ = v970
	var v971 int64
	_ = v971
	var v975 int32
	_ = v975
	var v981 int32
	_ = v981
	var v995 int32
	_ = v995
	var v996 int32
	_ = v996
	var v998 int32
	_ = v998
	var v1015 int32
	_ = v1015
	var v1017 int32
	_ = v1017
	var v1023 int32
	_ = v1023
	var v1043 int32
	_ = v1043
	var v1048 int32
	_ = v1048
	var v1066 int32
	_ = v1066
	var v1069 int32
	_ = v1069
	var v1072 int32
	_ = v1072
	var v1073 int32
	_ = v1073
	var v1076 int32
	_ = v1076
	var v1077 int32
	_ = v1077
	var v1083 int32
	_ = v1083
	var v1084 int32
	_ = v1084
	var v1088 int32
	_ = v1088
	var v1090 int32
	_ = v1090
	var v1091 int32
	_ = v1091
	var v1101 int32
	_ = v1101
	var v1102 int32
	_ = v1102
	var v1108 int32
	_ = v1108
	var v1109 int32
	_ = v1109
	var v1117 int32
	_ = v1117
	var v1120 int32
	_ = v1120
	var v1121 int32
	_ = v1121
	var v1127 int32
	_ = v1127
	var v1135 int32
	_ = v1135
	var v1136 int32
	_ = v1136
	var v1137 int32
	_ = v1137
	var v1138 int32
	_ = v1138
	var v1139 int32
	_ = v1139
	var v1140 int32
	_ = v1140
	var v1141 int32
	_ = v1141
	var v1142 int32
	_ = v1142
	var v1145 int32
	_ = v1145
	var v1146 int32
	_ = v1146
	var v1155 int32
	_ = v1155
	var v1157 int32
	_ = v1157
	var v1169 int32
	_ = v1169
	v5 = int32(0)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 732, 4)))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 51, 1))))
	if v20 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 732, 4)))
	v289 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 51, 1))) = uint8(v289)
	if l2 != 0 {
		goto L40
	} else {
		goto L41
	}
L2:
	;
	v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(42))), 0, 2))))
	v24 = int32(8)
	v28 = v23<<(uint(v24)%32) | int32(base.Ui32(v23)>>(uint(v24)%32))
	v30 = v28 & int32(65535)
	if base.I32_extend16_s(v28) < int32(0) {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	goto L4
L4:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 736, 4)))
	if v82 != 0 {
		goto L15
	} else {
		goto L16
	}
L5:
	;
	if v75-int32(1) == v76 {
		goto L1
	} else {
		goto L14
	}
L6:
	;
	v75 = v72
	v76 = int32(0)
	goto L5
L7:
	;
	v35 = v30 & int32(32767)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 740, 4)))
	v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36-int32(4))), 0, 2))))
	v40 = int32(8)
	v48 = int32(base.Ui32((v39<<(uint(v40)%32)|int32(base.Ui32(v39)>>(uint(v40)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
	if v48 != 0 {
		v75 = v35
		v76 = v48
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 740, 4)))
	v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54-int32(5))), 0, 2))))
	v58 = int32(8)
	v66 = int32(base.Ui32((v57<<(uint(v58)%32)|int32(base.Ui32(v57)>>(uint(v58)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
	if v66 != 0 {
		v75 = v30
		v76 = v66
		goto L5
	} else {
		goto L12
	}
L10:
	;
	v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(40))), 0, 2))))
	if v51 != int32(30720) {
		v72 = v35
		goto L6
	} else {
		goto L11
	}
L11:
	;
	goto L1
L12:
	;
	v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(40))), 0, 2))))
	if v69 == int32(32000) {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v72 = v30
	goto L6
L14:
	;
	goto L4
L15:
	;
	v83 = int32(0)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 732, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v93 = v90 + v92
	v94 = int32(-10)
	v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 97, 2))))
	v96 = int32(8)
	v102 = v95<<(uint(v96)%32) | int32(base.Ui32(v95)>>(uint(v96)%32)) + int32(99)
	if v102&int32(65535) == int32(112) {
		v200 = v83
		v201 = v94
		goto L20
	} else {
		goto L21
	}
L16:
	;
	goto L17
L17:
	;
	v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 752, 1))))
	if v277 == int32(1) {
		goto L33
	} else {
		goto L34
	}
L18:
	;
	goto L1
L19:
	;
	v216 = int32(28672)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 2))) = uint16(v216)
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 732, 4)))
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 107, 1))))
	v224 = v211 + int32(1) | v221&int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 107, 1))) = uint8(v224)
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 760, 4)))
	if v226 != 0 {
		goto L30
	} else {
		goto L31
	}
L20:
	;
	v209 = v201 + v93 - int32(2)
	v211 = v200
	goto L19
L21:
	;
	v109 = v102
	v110 = v83
	v111 = v94
	v113 = v90
	v114 = v92
	goto L22
L22:
	;
	v116 = v109 & int32(65535)
	v118 = v110 + int32(1)
	if v118 == int32(4) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if v148 == int32(-10) {
		v200 = v147
		v201 = v148
		goto L20
	} else {
		goto L28
	}
L24:
	;
	v122 = v111 - int32(2)
	v124 = int32(8)
	v130 = v109<<(uint(v124)%32) | int32(base.Ui32(v109&int32(65280))>>(uint(v124)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v122)), 0, 2))) = uint16(v130)
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 732, 4)))
	v135 = v132 + v116 - int32(5)
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))))
	v140 = v136&int32(240) | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))) = uint8(v140)
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 732, 4)))
	v147 = int32(0)
	v148 = v122
	v149 = v144
	v150 = v143
	goto L26
L25:
	;
	v147 = v118
	v148 = v111
	v149 = v113
	v150 = v114
	goto L26
L26:
	;
	v154 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+v149-int32(2))), 0, 2))))
	v155 = int32(8)
	v160 = int32(65535)
	v165 = ((v154<<(uint(v155)%32)|int32(base.Ui32(v154)>>(uint(v155)%32)))&v160 + v116) & (v150 + v160)
	if v165&v160 != int32(112) {
		v109 = v165
		v110 = v147
		v111 = v148
		v113 = v149
		v114 = v150
		goto L22
	} else {
		goto L27
	}
L27:
	;
	goto L23
L28:
	;
	if base.Ui32(int32(8)) < base.Ui32(v147+int32(5)) {
		v200 = v147
		v201 = v148
		goto L20
	} else {
		goto L29
	}
L29:
	;
	v176 = v148 + v93
	v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 2))))
	v181 = int32(8)
	v190 = v176&(int32(0)-v150) + (v180<<(uint(v181)%32)|int32(base.Ui32(v180)>>(uint(v181)%32)))&int32(65535) - int32(5)
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))))
	v193 = v191 & int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))) = uint8(v193)
	v209 = v176
	v211 = v147 + int32(4)
	goto L19
L30:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 732, 4)))
	v231 = int32(2)
	v232 = base.I32_div_s(v93-int32(10)-v209, v231)
	v234 = v232 + int32(1)
	v235 = int32(8)
	v237 = int32(65280)
	v241 = v234<<(uint(v235)%32) | int32(base.Ui32(v234&v237)>>(uint(v235)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 38, 2))) = uint16(v241)
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 732, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 756, 4)))
	v245 = v244 - v243
	v252 = v245<<(uint(v235)%32) | int32(base.Ui32(v245&v237)>>(uint(v235)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 40, 2))) = uint16(v252)
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 732, 4)))
	v255 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 760, 2))))
	v257 = v255 + v231
	v266 = v257<<(uint(v235)%32) | int32(base.Ui32((v257|int32(32768))&v237)>>(uint(v235)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 42, 2))) = uint16(v266)
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 732, 4)))
	v269 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 760, 2))))
	v274 = v269<<(uint(v235)%32) | int32(base.Ui32(v269)>>(uint(v235)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 54, 2))) = uint16(v274)
	goto L32
L31:
	;
	goto L32
L32:
	;
	goto L18
L33:
	;
	F__ZN8PageBulk10finishPageILNS_6formatE1EEEvv(m, l1)
	mBase = m.M
	v283 = m.ExcPending
	if v283 != 0 {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	goto L35
L35:
	;
	F__ZN8PageBulk10finishPageILNS_6formatE0EEEvv(m, l1)
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L36
	} else {
		goto L38
	}
L36:
	;
	return int32(0)
L37:
	;
	goto L1
L38:
	;
	goto L1
L39:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 736, 4)))
	if v417 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L40:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 744, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 736, 4)))
	if v292 != 0 {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	goto L42
L42:
	;
	v336 = l1 + int32(8)
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 728, 4)))
	v342 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v342) {
		goto L53
	} else {
		goto L54
	}
L43:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 744, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 736, 4)))
	if v314 != 0 {
		goto L48
	} else {
		goto L49
	}
L44:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 732, 4)))
	v299 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 12, 4))) = int32(base.Ui32((v291^base.I32_rotr(v291, int32(16)))&int32(-16711936))>>(uint(v299)%32)) ^ base.I32_rotr(v291, v299)
	goto L43
L45:
	;
	goto L46
L46:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 728, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 732, 4)))
	v311 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l1+int32(8), v307, v308+int32(12), v291)
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L36
	} else {
		goto L47
	}
L47:
	;
	goto L43
L48:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 732, 4)))
	v321 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 8, 4))) = int32(base.Ui32((v313^base.I32_rotr(v313, int32(16)))&int32(-16711936))>>(uint(v321)%32)) ^ base.I32_rotr(v313, v321)
	goto L39
L49:
	;
	goto L50
L50:
	;
	v327 = int32(8)
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 728, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 732, 4)))
	v333 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l2+v327, v329, v330+v327, v313)
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L36
	} else {
		goto L51
	}
L51:
	;
	goto L39
L52:
	;
	goto L39
L53:
	;
	v345 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v337, int32(16), 8))), uint64(v345))
	goto L52
L54:
	;
	goto L55
L55:
	;
	v348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 6, 1))))
	v350 = v348 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 6, 1))) = uint8(v350)
	if v348&int32(3) == int32(1) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	goto L52
L57:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 24, 4)))
	if v356 == int32(0) {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 20, 4)))
	v364 = v361
	v365 = v356 << (uint(int32(3)) % 32)
	goto L59
L59:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 4)))
	if v368 != v337 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	goto L56
L61:
	;
	v400 = int32(8)
	v403 = v365 - v400
	if v403 != 0 {
		v364 = v364 + v400
		v365 = v403
		goto L59
	} else {
		goto L69
	}
L62:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364+int32(4))), 0, 4)))
	if v372&int32(6) == int32(0) {
		goto L61
	} else {
		goto L63
	}
L63:
	;
	if v372&int32(16) != 0 {
		goto L56
	} else {
		goto L64
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364+int32(4))), 0, 4))) = v372 | int32(16)
	v384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 6, 1))))
	if v384&int32(8) != 0 {
		goto L56
	} else {
		goto L65
	}
L65:
	;
	v388 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v337, int32(16), 8)))))
	v389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 6, 1))))
	if base.Ui64(v388) < base.Ui64(int64(2)) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v396 = int32(8)
	goto L68
L67:
	;
	v396 = int32(0)
	goto L68
L68:
	;
	v397 = v389&int32(247) | v396
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 6, 1))) = uint8(v397)
	goto L52
L69:
	;
	goto L60
L70:
	;
	if l3 != 0 {
		goto L191
	} else {
		goto L192
	}
L71:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 728, 4)))
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619276, 0, 4)))
	v426 = F__Z17page_zip_compressP11buf_block_tP12dict_index_tmP5mtr_t(m, v420, v421, v423, l1+int32(8))
	mBase = m.M
	v427 = m.ExcPending
	if v427 != 0 {
		goto L36
	} else {
		goto L72
	}
L72:
	;
	if v426 != 0 {
		goto L70
	} else {
		goto L73
	}
L73:
	;
	v428 = m.G0
	v430 = v428 - int32(784)
	m.G0 = v430
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 760, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v433) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v436 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 0, 4))) = v436
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 4, 4))) = v438
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 748, 4)))
	v442 = v430 + int32(8)
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 688, 4))) = v436
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 160, 4))) = v436
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 12, 4))) = v443
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 20, 4))) = v430 + int32(40)
	v458 = v430 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 176, 4))) = v458
	v461 = v430 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 168, 4))) = v461
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 164, 4))) = v461
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 172, 4))) = v458
	goto L77
L75:
	;
	v1048 = int32(32)
	goto L76
L76:
	;
	m.G0 = v430 + int32(784)
	return v1048
L77:
	;
	v465, v465__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v430, int32(728), v465, v465__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 748, 4))) = v440
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 744, 4))) = int32(-1)
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 16, 4)))
	v472 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 36, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 776, 4))) = int32(0)
	base.Simd_p_v128_store(m, v430, int32(756), v465, v465__h)
	v479 = v472 & int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 752, 1))) = uint8(v479)
	goto L79
L78:
	;
	v995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 0, 4)))
	v996 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v995)), 8, 4)))
	if v996 != 0 {
		goto L177
	} else {
		goto L178
	}
L79:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 744, 4)))
	v482 = F__ZN8PageBulk4initEj(m, v430, v481)
	mBase = m.M
	v483 = m.ExcPending
	if v483 != 0 {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	v981 = v945
	goto L78
L81:
	;
	v970 = int32(m.ExcTag)
	v971 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v430
	F__ZN8PageBulkD2Ev(m, v430)
	mBase = m.M
	v975 = m.ExcPending
	if v975 != 0 {
		goto L36
	} else {
		goto L176
	}
L82:
	;
	if v482 != 0 {
		v981 = v482
		goto L78
	} else {
		goto L83
	}
L83:
	;
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v488 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 752, 1))))
	if v488 != 0 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	F__ZN8PageBulk6copyInEPh(m, v430, v713)
	mBase = m.M
	v715 = m.ExcPending
	if v715 != 0 {
		goto L81
	} else {
		goto L130
	}
L85:
	;
	v489 = int32(-132)
	goto L87
L86:
	;
	v489 = int32(-137)
	goto L87
L87:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 764, 4)))
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 732, 4)))
	v496 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 42, 1))))
	if int32(0) <= v496 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v499 = int32(101)
	goto L90
L89:
	;
	v499 = int32(99)
	goto L90
L90:
	;
	v500 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 64, 2))))
	if v500 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 32, 4)))
	v509 = int32(base.Ui32(v504)>>(uint(int32(20))%32)) & int32(1023)
	goto L93
L92:
	;
	v509 = v5
	goto L93
L93:
	;
	v519 = v495 + v499
	v520 = int32(0)
	v524 = int32(4)
	v527 = v5
	goto L94
L94:
	;
	v535 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519-int32(2))), 0, 2))))
	v536 = int32(8)
	v542 = (v535<<(uint(v536)%32) | int32(base.Ui32(v535)>>(uint(v536)%32))) & int32(65535)
	v544 = int32(0)
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v548 = (v544 - v546) & v519
	v549 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 42, 1))))
	if v549 < v544 {
		goto L97
	} else {
		goto L98
	}
L95:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 732, 4)))
	v609 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 42, 1))))
	if int32(0) <= v609 {
		goto L107
	} else {
		goto L108
	}
L96:
	;
	v582 = int32(2)
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v588 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v581, v586, v520, v509, int32(-1), l1)
	mBase = m.M
	v589 = m.ExcPending
	if v589 != 0 {
		goto L81
	} else {
		goto L105
	}
L97:
	;
	v552 = int32(0)
	if v535 == v552 {
		v581 = v552
		goto L96
	} else {
		goto L100
	}
L98:
	;
	v560 = v542
	v561 = int32(116)
	goto L99
L99:
	;
	if base.Ui32(v560) < base.Ui32(v561) {
		v581 = int32(0)
		goto L96
	} else {
		goto L101
	}
L100:
	;
	v560 = (v546 - int32(1)) & (v542 + v519)
	v561 = int32(112)
	goto L99
L101:
	;
	v568 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548+int32(40))), 0, 2))))
	v569 = int32(8)
	if base.Ui32(v560) <= base.Ui32((v568<<(uint(v569)%32)|int32(base.Ui32(v568)>>(uint(v569)%32)))&int32(65535)) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v577 = v560 + v548
	goto L104
L103:
	;
	v577 = int32(0)
	goto L104
L104:
	;
	v581 = v577
	goto L96
L105:
	;
	v590 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 4, 2))))
	v595 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 2, 2))))
	v599 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588+int32(4)+v595<<(uint(int32(1))%32))), 0, 2))))
	v603 = v527 + (v590&int32(8191) + v599&int32(16383))
	if base.Ui32(int32(base.Ui32(v524)>>(uint(v582)%32))+v603) < base.Ui32(int32(base.Ui32(v485+v489-v491)>>(uint(int32(1))%32))) {
		v519 = v581
		v520 = v588
		v524 = v524 + v582
		v527 = v603
		goto L94
	} else {
		goto L106
	}
L106:
	;
	goto L95
L107:
	;
	v612 = int32(101)
	goto L109
L108:
	;
	v612 = int32(99)
	goto L109
L109:
	;
	v613 = v606 + v612
	v616 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613-int32(2))), 0, 2))))
	v617 = int32(8)
	v623 = (v616<<(uint(v617)%32) | int32(base.Ui32(v616)>>(uint(v617)%32))) & int32(65535)
	v624 = int32(0)
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v628 = v624 - v627
	v629 = v613 & v628
	v630 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 42, 1))))
	if v630 < v624 {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	if v581 == v659 {
		goto L119
	} else {
		goto L120
	}
L111:
	;
	if v616 == int32(0) {
		v659 = v624
		goto L110
	} else {
		goto L114
	}
L112:
	;
	v641 = v623
	v642 = int32(116)
	goto L113
L113:
	;
	if base.Ui32(v641) < base.Ui32(v642) {
		v659 = v624
		goto L110
	} else {
		goto L115
	}
L114:
	;
	v641 = (v627 - int32(1)) & (v623 + v613)
	v642 = int32(112)
	goto L113
L115:
	;
	v648 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629+int32(40))), 0, 2))))
	v649 = int32(8)
	if base.Ui32(v641) <= base.Ui32((v648<<(uint(v649)%32)|int32(base.Ui32(v648)>>(uint(v649)%32)))&int32(65535)) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v657 = v641 + v629
	goto L118
L117:
	;
	v657 = int32(0)
	goto L118
L118:
	;
	v659 = v657
	goto L110
L119:
	;
	v663 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581-int32(2))), 0, 2))))
	v664 = int32(8)
	v670 = (v663<<(uint(v664)%32) | int32(base.Ui32(v663)>>(uint(v664)%32))) & int32(65535)
	v672 = v581 & v628
	v673 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 42, 1))))
	if v673 < int32(0) {
		goto L122
	} else {
		goto L123
	}
L120:
	;
	v707 = v581
	goto L121
L121:
	;
	v713 = v707
	goto L84
L122:
	;
	v676 = int32(0)
	if v663 == v676 {
		v713 = v676
		goto L84
	} else {
		goto L125
	}
L123:
	;
	v684 = v670
	v685 = int32(116)
	goto L124
L124:
	;
	if base.Ui32(v684) < base.Ui32(v685) {
		v713 = int32(0)
		goto L84
	} else {
		goto L126
	}
L125:
	;
	v684 = (v627 - int32(1)) & (v670 + v581)
	v685 = int32(112)
	goto L124
L126:
	;
	v692 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672+int32(40))), 0, 2))))
	v693 = int32(8)
	if base.Ui32(v684) <= base.Ui32((v692<<(uint(v693)%32)|int32(base.Ui32(v692)>>(uint(v693)%32)))&int32(65535)) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v701 = v684 + v672
	goto L129
L128:
	;
	v701 = int32(0)
	goto L129
L129:
	;
	v707 = v701
	goto L121
L130:
	;
	v716 = int32(0)
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v720 = v718 - int32(1)
	v722 = v716 - v718
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 732, 4)))
	v726 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 42, 1))))
	if v716 <= v726 {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v729 = int32(101)
	goto L133
L132:
	;
	v729 = int32(99)
	goto L133
L133:
	;
	v732 = v723 + v729
	v745 = v716
	v747 = int32(-1)
	goto L134
L134:
	;
	v750 = int32(2)
	v751 = v732 - v750
	v752 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 0, 2))))
	v753 = int32(8)
	v759 = (v752<<(uint(v753)%32) | int32(base.Ui32(v752)>>(uint(v753)%32))) & int32(65535)
	v762 = v747 + int32(1)
	v764 = v745 + v750
	v765 = v732 & v722
	v766 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v765)), 42, 1))))
	if v766 < int32(0) {
		goto L137
	} else {
		goto L138
	}
L135:
	;
	v802 = v713
	goto L146
L136:
	;
	if v796 != v713 {
		v732 = v796
		v745 = v764
		v747 = v762
		goto L134
	} else {
		goto L145
	}
L137:
	;
	v769 = int32(0)
	if v752 == v769 {
		v796 = v769
		goto L136
	} else {
		goto L140
	}
L138:
	;
	v775 = v759
	v776 = int32(116)
	goto L139
L139:
	;
	if base.Ui32(v775) < base.Ui32(v776) {
		v796 = int32(0)
		goto L136
	} else {
		goto L141
	}
L140:
	;
	v775 = v720 & (v759 + v732)
	v776 = int32(112)
	goto L139
L141:
	;
	v783 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v765+int32(40))), 0, 2))))
	v784 = int32(8)
	if base.Ui32(v775) <= base.Ui32((v783<<(uint(v784)%32)|int32(base.Ui32(v783)>>(uint(v784)%32)))&int32(65535)) {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v792 = v775 + v765
	goto L144
L143:
	;
	v792 = int32(0)
	goto L144
L144:
	;
	v796 = v792
	goto L136
L145:
	;
	goto L135
L146:
	;
	v822 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802-int32(2))), 0, 2))))
	v823 = int32(8)
	v829 = (v822<<(uint(v823)%32) | int32(base.Ui32(v822)>>(uint(v823)%32))) & int32(65535)
	v831 = v802 & v722
	v832 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 42, 1))))
	if v832 < int32(0) {
		goto L149
	} else {
		goto L150
	}
L147:
	;
	v866 = int32(0)
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v870 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713&v722)), 64, 2))))
	if v870 == v866 {
		goto L158
	} else {
		goto L159
	}
L148:
	;
	if (v718-int32(1))&int32(65531)&v862 != int32(112) {
		v802 = v862
		goto L146
	} else {
		goto L157
	}
L149:
	;
	v835 = int32(0)
	if v822 == v835 {
		v862 = v835
		goto L148
	} else {
		goto L152
	}
L150:
	;
	v841 = v829
	v842 = int32(116)
	goto L151
L151:
	;
	if base.Ui32(v841) < base.Ui32(v842) {
		v862 = int32(0)
		goto L148
	} else {
		goto L153
	}
L152:
	;
	v841 = v720 & (v829 + v802)
	v842 = int32(112)
	goto L151
L153:
	;
	v849 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831+int32(40))), 0, 2))))
	v850 = int32(8)
	if base.Ui32(v841) <= base.Ui32((v849<<(uint(v850)%32)|int32(base.Ui32(v849)>>(uint(v850)%32)))&int32(65535)) {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	v858 = v841 + v831
	goto L156
L155:
	;
	v858 = int32(0)
	goto L156
L156:
	;
	v862 = v858
	goto L148
L157:
	;
	goto L147
L158:
	;
	v873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 32, 4)))
	v878 = int32(base.Ui32(v873)>>(uint(int32(20))%32)) & int32(1023)
	goto L160
L159:
	;
	v878 = v866
	goto L160
L160:
	;
	v880 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v732, v867, v866, v878, int32(-1), l1)
	mBase = m.M
	v881 = m.ExcPending
	if v881 != 0 {
		goto L81
	} else {
		goto L161
	}
L161:
	;
	v882 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 752, 1))))
	if v882 == int32(1) {
		goto L162
	} else {
		goto L163
	}
L162:
	;
	v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 732, 4)))
	v888 = v885 - v732 + int32(112)
	v889 = int32(8)
	v898 = v888<<(uint(v889)%32) | int32(base.Ui32(v888&int32(65280))>>(uint(v889)%32))
	goto L164
L163:
	;
	v898 = int32(29696)
	goto L164
L164:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 0, 2))) = uint16(v898)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 740, 4))) = v732
	v901 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 2, 2))))
	v905 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880+v901<<(uint(int32(1))%32))), 4, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 756, 4))) = v732 + v905&int32(16383)
	v910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v912 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v802, v910, v880, v878, int32(-1), l1)
	mBase = m.M
	v913 = m.ExcPending
	if v913 != 0 {
		goto L81
	} else {
		goto L165
	}
L165:
	;
	v914 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v912)), 2, 2))))
	v915 = int32(1)
	v918 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v912+v914<<(uint(v915)%32))), 4, 2))))
	v919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 760, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 760, 4))) = v762
	v924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 764, 4)))
	v925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 756, 4)))
	v926 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 764, 4))) = v802 + v918&int32(16383) + (v924 - (v925 + int32(base.Ui32(v764)>>(uint(v926)%32)))) + int32(base.Ui32(v919<<(uint(v915)%32)+v926)>>(uint(v926)%32))
	v940 = F__ZN7BtrBulk10pageCommitEP8PageBulkS1_b(m, l0, l1, v430, v915)
	mBase = m.M
	v941 = m.ExcPending
	if v941 != 0 {
		goto L81
	} else {
		goto L166
	}
L166:
	;
	if v940 != 0 {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	F__ZN8PageBulk6commitEb(m, v430)
	mBase = m.M
	v943 = m.ExcPending
	if v943 != 0 {
		goto L81
	} else {
		goto L170
	}
L168:
	;
	goto L169
L169:
	;
	v945 = F__ZN7BtrBulk10pageCommitEP8PageBulkS1_b(m, l0, v430, l2, int32(1))
	mBase = m.M
	v946 = m.ExcPending
	if v946 != 0 {
		goto L81
	} else {
		goto L171
	}
L170:
	;
	v981 = v940
	goto L78
L171:
	;
	if v945 == int32(0) {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v981 = int32(0)
	goto L78
L173:
	;
	goto L174
L174:
	;
	F__ZN8PageBulk6commitEb(m, v430)
	mBase = m.M
	v951 = m.ExcPending
	if v951 != 0 {
		goto L81
	} else {
		goto L175
	}
L175:
	;
	goto L80
L176:
	;
	{
		m.ExcTag = uint32(v970)
		m.ExcVals[0] = uint64(v971)
		m.ExcPending = 1
	}
	goto L36
L177:
	;
	v998 = v996
	goto L180
L178:
	;
	goto L179
L179:
	;
	F__ZN5mtr_tD2Ev(m, v442)
	mBase = m.M
	v1043 = m.ExcPending
	if v1043 != 0 {
		goto L36
	} else {
		goto L188
	}
L180:
	;
	v1015 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 16, 4)))
	goto L182
L181:
	;
	goto L179
L182:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v995, v998)
	mBase = m.M
	v1017 = m.ExcPending
	if v1017 != 0 {
		goto L184
	} else {
		goto L185
	}
L183:
	;
	if v1015 != 0 {
		v998 = v1015
		goto L180
	} else {
		goto L187
	}
L184:
	;
	m.ExcPending = 0
	m.G0 = v430
	F__ZSt9terminatev(m)
	mBase = m.M
	v1023 = m.ExcPending
	if v1023 != 0 {
		goto L36
	} else {
		goto L186
	}
L185:
	;
	goto L183
L186:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L187:
	;
	goto L181
L188:
	;
	v1048 = v981
	goto L76
L189:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8884668), int32(8704383), int32(579))
	mBase = m.M
	v1169 = m.ExcPending
	if v1169 != 0 {
		goto L36
	} else {
		goto L214
	}
L190:
	;
	return v1157
L191:
	;
	v1066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 732, 4)))
	v1069 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1066)), 42, 1))))
	if int32(0) <= v1069 {
		goto L194
	} else {
		goto L195
	}
L192:
	;
	goto L193
L193:
	;
	F__ZN8PageBulk6commitEb(m, l1)
	mBase = m.M
	v1155 = m.ExcPending
	if v1155 != 0 {
		goto L36
	} else {
		goto L213
	}
L194:
	;
	v1072 = int32(101)
	goto L196
L195:
	;
	v1072 = int32(99)
	goto L196
L196:
	;
	v1073 = v1066 + v1072
	v1076 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1073-int32(2))), 0, 2))))
	v1077 = int32(8)
	v1083 = (v1076<<(uint(v1077)%32) | int32(base.Ui32(v1076)>>(uint(v1077)%32))) & int32(65535)
	v1084 = int32(0)
	v1088 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v1090 = v1073 & (v1084 - v1088)
	v1091 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1090)), 42, 1))))
	if v1091 < v1084 {
		goto L198
	} else {
		goto L199
	}
L197:
	;
	v1121 = int32(1)
	v1127 = (v1088-v1121)&v1120&int32(65535) - int32(99)
	if v1121<<(uint(v1127)%32)&int32(139269) != 0 {
		goto L206
	} else {
		goto L207
	}
L198:
	;
	if v1076 == int32(0) {
		v1120 = v1084
		goto L197
	} else {
		goto L201
	}
L199:
	;
	v1101 = v1083
	v1102 = int32(116)
	goto L200
L200:
	;
	if base.Ui32(v1101) < base.Ui32(v1102) {
		v1120 = v1084
		goto L197
	} else {
		goto L202
	}
L201:
	;
	v1101 = (v1088 - int32(1)) & (v1083 + v1073)
	v1102 = int32(112)
	goto L200
L202:
	;
	v1108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1090+int32(40))), 0, 2))))
	v1109 = int32(8)
	if base.Ui32(v1101) <= base.Ui32((v1108<<(uint(v1109)%32)|int32(base.Ui32(v1108)>>(uint(v1109)%32)))&int32(65535)) {
		goto L203
	} else {
		goto L204
	}
L203:
	;
	v1117 = v1101 + v1090
	goto L205
L204:
	;
	v1117 = int32(0)
	goto L205
L205:
	;
	v1120 = v1117
	goto L197
L206:
	;
	v1135 = base.B2i32(base.Ui32(v1127) <= base.Ui32(int32(17)))
	goto L208
L207:
	;
	v1135 = int32(0)
	goto L208
L208:
	;
	if v1135 != 0 {
		goto L189
	} else {
		goto L209
	}
L209:
	;
	v1136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v1137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 744, 4)))
	v1138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v1139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 748, 4)))
	v1140 = F__Z25dict_index_build_node_ptrPK12dict_index_tPKhmP16mem_block_info_tm(m, v1136, v1120, v1137, v1138, v1139)
	mBase = m.M
	v1141 = m.ExcPending
	if v1141 != 0 {
		goto L36
	} else {
		goto L210
	}
L210:
	;
	v1142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 748, 4)))
	v1145 = F__ZN7BtrBulk6insertEP8dtuple_tm(m, l0, v1140, v1142+int32(1))
	mBase = m.M
	v1146 = m.ExcPending
	if v1146 != 0 {
		goto L36
	} else {
		goto L211
	}
L211:
	;
	if v1145 != 0 {
		v1157 = v1145
		goto L190
	} else {
		goto L212
	}
L212:
	;
	goto L193
L213:
	;
	v1157 = int32(0)
	goto L190
L214:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN7Trigger20change_on_table_nameEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int64
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v98 int64
	_ = v98
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	v6 = m.G0
	v8 = v6 - int32(560)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if l0 == v10 {
		v154 = int32(0)
		m.G0 = v8 + int32(560)
		return v154
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v20 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v8+int32(32), int32(511), v16, v17, int32(8749918), int32(0))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v8 + int32(32)
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8))) = v29
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v32 = m.G1
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(372))), 0, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 4)))
			v37 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 592, 4))) = v37
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 576, 4))) = v31 + int32(572)
			v42 = int32(18586424)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 572, 4))) = v42
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 580, 4))) = v37
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 664, 4))) = v37
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 588, 4))) = v31 + int32(584)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 584, 4))) = v42
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 660, 4))) = v31 + int32(656)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 656, 4))) = v42
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 616, 4))) = v37
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 628, 4))) = v37
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 612, 4))) = v31 + int32(608)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 608, 4))) = v42
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 640, 4))) = v37
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 624, 4))) = v31 + int32(620)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 620, 4))) = v42
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 652, 4))) = v37
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 636, 4))) = v31 + int32(632)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 632, 4))) = v42
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 648, 4))) = v31 + int32(644)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 644, 4))) = v42
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 604, 4))) = v37
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 596, 4))) = v42
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 600, 4))) = v31 + int32(596)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 556, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4))) = v37
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 548, 4))) = int32(11643)
			v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 548, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = v98
			v100 = int32(1)
			v105 = F__ZN19Table_triggers_list16for_all_triggersEM7TriggerFbPvES1_(m, v31, v8+int32(8), v8+int32(556))
			mBase = m.M
			v106 = m.ExcPending
			if v106 != 0 {
				return int32(0)
			} else {
				if v105 != 0 {
					v154 = v100
					m.G0 = v8 + int32(560)
					return v154
				} else {
					v114 = F__Z26sql_create_definition_filePK25st_mysql_const_lex_stringS1_S1_PhP11File_option(m, int32(0), v8+int32(16), int32(16842696), v8+int32(24), int32(18631360))
					mBase = m.M
					v115 = m.ExcPending
					if v115 != 0 {
						return int32(0)
					} else {
						if v114 != 0 {
							v154 = v100
							m.G0 = v8 + int32(560)
							return v154
						} else {
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							if v116 == int32(0) {
								v154 = int32(0)
								m.G0 = v8 + int32(560)
								return v154
							} else {
								v120 = int32(0)
								v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								v128 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v8+int32(32), int32(511), v124, v125, int32(8749918), v120)
								mBase = m.M
								v129 = m.ExcPending
								if v129 != 0 {
									return int32(0)
								} else {
									v133 = F_my_delete(m, v8+int32(32), int32(16))
									mBase = m.M
									v134 = m.ExcPending
									if v134 != 0 {
										return int32(0)
									} else {
										if v133 == int32(0) {
											v154 = v120
											m.G0 = v8 + int32(560)
											return v154
										} else {
											v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
											v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
											v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
											v145 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v8+int32(32), int32(511), v141, v142, int32(8749918), int32(0))
											mBase = m.M
											v146 = m.ExcPending
											if v146 != 0 {
												return int32(0)
											} else {
												v150 = F_my_delete(m, v8+int32(32), int32(16))
												mBase = m.M
												v151 = m.ExcPending
												if v151 != 0 {
													return int32(0)
												} else {
													v154 = int32(1)
													m.G0 = v8 + int32(560)
													return v154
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
func F__ZN7Visited3cmpEPvPKvS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 float32
	_ = v7
	var v8 float32
	_ = v8
	var v11 int32
	_ = v11
	v7 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v8 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if base.F32_lt(v7, v8) != 0 {
		v11 = int32(-1)
	} else {
		v11 = base.F32_gt(v7, v8)
	}
	return v11
}
func F__ZN7analyseD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16829568)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v7 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return l0
L2:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v7 == v10 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v13 = v7
	v14 = v10
	goto L4
L4:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	if v16 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L1
L6:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	m.T0[v18].(func(*base.Module, int32))(m, v16)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v24 = v14
	goto L8
L8:
	;
	v26 = v13 + int32(4)
	if v26 != v24 {
		v13 = v26
		v14 = v24
		goto L4
	} else {
		goto L11
	}
L9:
	;
	return int32(0)
L10:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v24 = v23
	goto L8
L11:
	;
	goto L5
}
func F__ZN7dtype_t6assignERK10dict_col_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v4
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = v6 | v7&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v10
	v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 2))))
	v17 = v10&int32(-16776961) | v14<<(uint(int32(8))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v17
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v24 = v17&int32(-117440513) | v21&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v24
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v24&int32(-939524097) | v28&int32(939524096)
	return
}
func F__ZN7handler10drop_tableEPKc(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int64
	_ = v6
	var v7 int64
	_ = v7
	var v10 int32
	_ = v10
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 32, 4)))
	if v5 != 0 {
		v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 3816, 8)))
		v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 456, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 3816, 8))) = v6 + v7
	} else {
	}
	v10 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 4))) = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1132, 4))) = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v10
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 228, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 620, 4)))
		v22 = m.T0[v21].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZN7handler10index_typeEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 260, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+l1*int32(120))), 64, 4)))
	if v9 != 0 {
		v23 = v9
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23<<(uint(int32(2))%32))), 16073232, 4)))
		return v26
	} else {
		v10 = int32(1)
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 468, 4)))
		v16 = m.T0[v15].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, int32(0), v10)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			if v16&int32(8) != 0 {
				v22 = v10
			} else {
				v22 = int32(3)
			}
			v23 = v22
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23<<(uint(int32(2))%32))), 16073232, 4)))
			return v26
		}
	}
}
func F__ZN7handler12rnd_pos_timeEy(m *base.Module, l0 int32, l1 int32, l2 int64) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 float64
	_ = v6
	var v7 float64
	_ = v7
	var v10 int32
	_ = v10
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
	v6 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 8)))
	v7 = base.F64_convert_i64_u(l2)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = base.F64_mul(v6, v7)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 240, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.F64_mul(v7, base.F64_convert_i32_u(int32(base.Ui32(v10+int32(4095))>>(uint(int32(12))%32))))
	return
}
func F__ZN7handler13ha_index_nextEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int64
	_ = v28
	var v29 int64
	_ = v29
	var v34 int64
	_ = v34
	var v37 int64
	_ = v37
	var v44 int32
	_ = v44
	var v45 int64
	_ = v45
	var v46 int64
	_ = v46
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int64
	_ = v60
	var v64 int64
	_ = v64
	var v65 int64
	_ = v65
	var v67 int64
	_ = v67
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int64
	_ = v83
	var v85 int64
	_ = v85
	var v87 int32
	_ = v87
	var v88 int64
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int64
	_ = v98
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int64
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 4)))
	if v7 == int32(0) {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 204, 4)))
		v12 = m.T0[v11].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			v73 = v12
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 32, 4)))
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 3516, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 3516, 4))) = v77 + int32(1)
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 32, 4)))
			v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 10112, 8)))
			v85 = v83 + int64(1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 10112, 8))) = v85
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 48, 4)))
			v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4544, 8)))
			if base.Ui64(v88) < base.Ui64(v85) {
				F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v82)
				mBase = m.M
				v91 = m.ExcPending
				if v91 != 0 {
					return int32(0)
				} else {
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v73 != 0 {
						v121 = v92
						v122 = int32(2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
						return v73
					} else {
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
						v97 = l0 + v94<<(uint(int32(3))%32)
						v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 504, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 504, 8))) = v98 + int64(1)
						v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 367, 1))))
						if v104 != 0 {
							v105 = int32(456)
						} else {
							v105 = int32(448)
						}
						v106 = l0 + v105
						v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8))) = v107 + int64(1)
						v111 = int32(0)
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 120, 4)))
						if v112 == v111 {
							v121 = v92
							v122 = v111
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
							return v73
						} else {
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 36, 4)))
							if l1 != v115 {
								v121 = v92
								v122 = v111
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
								return v73
							} else {
								v118 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, v92, l0, int32(0))
								mBase = m.M
								v119 = m.ExcPending
								if v119 != 0 {
									return int32(0)
								} else {
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v121 = v120
									v122 = v111
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
									return v73
								}
							}
						}
					}
				}
			} else {
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v73 != 0 {
					v121 = v92
					v122 = int32(2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
					return v73
				} else {
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
					v97 = l0 + v94<<(uint(int32(3))%32)
					v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 504, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 504, 8))) = v98 + int64(1)
					v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 367, 1))))
					if v104 != 0 {
						v105 = int32(456)
					} else {
						v105 = int32(448)
					}
					v106 = l0 + v105
					v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8))) = v107 + int64(1)
					v111 = int32(0)
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 120, 4)))
					if v112 == v111 {
						v121 = v92
						v122 = v111
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
						return v73
					} else {
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 36, 4)))
						if l1 != v115 {
							v121 = v92
							v122 = v111
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
							return v73
						} else {
							v118 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, v92, l0, int32(0))
							mBase = m.M
							v119 = m.ExcPending
							if v119 != 0 {
								return int32(0)
							} else {
								v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v121 = v120
								v122 = v111
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
								return v73
							}
						}
					}
				}
			}
		}
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
		v20 = m.G0
		v22 = v20 - int32(16)
		m.G0 = v22
		v25 = F_gettimeofday(m, v22)
		mBase = m.M
		if v25 == int32(0) {
			v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 8)))
			v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
			v37 = v28 + v29*int64(1000000)
		} else {
			v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8)))
			v37 = v34 + int64(1)
		}
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8))) = v37
		m.G0 = v22 + int32(16)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 8))) = v37
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10640, 4)))
		if v44 != 0 {
			v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 8)))
			v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10648, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 8))) = v45 + (v37 - v46)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10640, 4))) = int32(0)
		} else {
		}
		v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 204, 4)))
		v54 = m.T0[v53].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		mBase = m.M
		v55 = m.ExcPending
		if v55 != 0 {
			return int32(0)
		} else {
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 4)))
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 32, 4)))
			v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8))) = v60 + int64(1)
			v64 = F_my_timer_microseconds(m)
			mBase = m.M
			v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 8)))
			v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 8))) = v64 - v65 + v67
			F__Z24process_gap_time_trackerP3THDy(m, v58, v64)
			mBase = m.M
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 24, 4)))
			if v71 != 0 {
				F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v58, v71, v64)
				mBase = m.M
			} else {
			}
			v73 = v54
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 32, 4)))
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 3516, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 3516, 4))) = v77 + int32(1)
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 32, 4)))
			v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 10112, 8)))
			v85 = v83 + int64(1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 10112, 8))) = v85
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 48, 4)))
			v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4544, 8)))
			if base.Ui64(v88) < base.Ui64(v85) {
				F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v82)
				mBase = m.M
				v91 = m.ExcPending
				if v91 != 0 {
					return int32(0)
				} else {
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v73 != 0 {
						v121 = v92
						v122 = int32(2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
						return v73
					} else {
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
						v97 = l0 + v94<<(uint(int32(3))%32)
						v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 504, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 504, 8))) = v98 + int64(1)
						v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 367, 1))))
						if v104 != 0 {
							v105 = int32(456)
						} else {
							v105 = int32(448)
						}
						v106 = l0 + v105
						v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8))) = v107 + int64(1)
						v111 = int32(0)
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 120, 4)))
						if v112 == v111 {
							v121 = v92
							v122 = v111
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
							return v73
						} else {
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 36, 4)))
							if l1 != v115 {
								v121 = v92
								v122 = v111
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
								return v73
							} else {
								v118 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, v92, l0, int32(0))
								mBase = m.M
								v119 = m.ExcPending
								if v119 != 0 {
									return int32(0)
								} else {
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v121 = v120
									v122 = v111
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
									return v73
								}
							}
						}
					}
				}
			} else {
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v73 != 0 {
					v121 = v92
					v122 = int32(2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
					return v73
				} else {
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
					v97 = l0 + v94<<(uint(int32(3))%32)
					v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 504, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 504, 8))) = v98 + int64(1)
					v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 367, 1))))
					if v104 != 0 {
						v105 = int32(456)
					} else {
						v105 = int32(448)
					}
					v106 = l0 + v105
					v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8))) = v107 + int64(1)
					v111 = int32(0)
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 120, 4)))
					if v112 == v111 {
						v121 = v92
						v122 = v111
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
						return v73
					} else {
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 36, 4)))
						if l1 != v115 {
							v121 = v92
							v122 = v111
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
							return v73
						} else {
							v118 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, v92, l0, int32(0))
							mBase = m.M
							v119 = m.ExcPending
							if v119 != 0 {
								return int32(0)
							} else {
								v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v121 = v120
								v122 = v111
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
								return v73
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN7handler15bulk_update_rowEPKhS1_Py(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return int32(131)
}
func F__ZN7handler15end_bulk_deleteEv(m *base.Module, l0 int32) int32 {
	return int32(131)
}
func F__ZN7handler15index_read_lastEPhPKhj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	v5 = m.G1
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(368))), 0, 4)))
	v9 = int32(131)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v9
	return v9
}
func F__ZN7handler16exec_bulk_updateEPy(m *base.Module, l0 int32, l1 int32) int32 {
	return int32(131)
}
func F__ZN7handler16get_ha_share_ptrEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1216, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	return v3
}
func F__ZN7handler16ha_write_tmp_rowEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int64
	_ = v14
	var v16 int64
	_ = v16
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int64
	_ = v45
	var v46 int64
	_ = v46
	var v51 int64
	_ = v51
	var v54 int64
	_ = v54
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v63 int64
	_ = v63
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
	var v77 int64
	_ = v77
	var v81 int64
	_ = v81
	var v82 int64
	_ = v82
	var v84 int64
	_ = v84
	var v88 int32
	_ = v88
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 3568, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 3568, 4))) = v8 + int32(1)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10112, 8)))
	v16 = v14 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10112, 8))) = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4)))
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4544, 8)))
	if base.Ui64(v19) < base.Ui64(v16) {
		F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v13)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 4)))
			if v25 == int32(0) {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 648, 4)))
				v30 = m.T0[v29].(func(*base.Module, int32, int32) int32)(m, l0, l1)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					return v30
				}
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 4)))
				v37 = m.G0
				v39 = v37 - int32(16)
				m.G0 = v39
				v42 = F_gettimeofday(m, v39)
				mBase = m.M
				if v42 == int32(0) {
					v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 8)))
					v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8)))
					v54 = v45 + v46*int64(1000000)
				} else {
					v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8)))
					v54 = v51 + int64(1)
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8))) = v54
				m.G0 = v39 + int32(16)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 8))) = v54
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 10640, 4)))
				if v61 != 0 {
					v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 8)))
					v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 10648, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 8))) = v62 + (v54 - v63)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 10640, 4))) = int32(0)
				} else {
				}
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 648, 4)))
				v71 = m.T0[v70].(func(*base.Module, int32, int32) int32)(m, l0, l1)
				mBase = m.M
				v72 = m.ExcPending
				if v72 != 0 {
					return int32(0)
				} else {
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 4)))
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 32, 4)))
					v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 8))) = v77 + int64(1)
					v81 = F_my_timer_microseconds(m)
					mBase = m.M
					v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 16, 8)))
					v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 8, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 8, 8))) = v81 - v82 + v84
					F__Z24process_gap_time_trackerP3THDy(m, v75, v81)
					mBase = m.M
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 24, 4)))
					if v88 != 0 {
						F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v75, v88, v81)
						mBase = m.M
					} else {
					}
					return v71
				}
			}
		}
	} else {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 4)))
		if v25 == int32(0) {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 648, 4)))
			v30 = m.T0[v29].(func(*base.Module, int32, int32) int32)(m, l0, l1)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				return v30
			}
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 4)))
			v37 = m.G0
			v39 = v37 - int32(16)
			m.G0 = v39
			v42 = F_gettimeofday(m, v39)
			mBase = m.M
			if v42 == int32(0) {
				v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 8)))
				v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8)))
				v54 = v45 + v46*int64(1000000)
			} else {
				v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8)))
				v54 = v51 + int64(1)
			}
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8))) = v54
			m.G0 = v39 + int32(16)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 8))) = v54
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 10640, 4)))
			if v61 != 0 {
				v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 8)))
				v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 10648, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 8))) = v62 + (v54 - v63)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 10640, 4))) = int32(0)
			} else {
			}
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 648, 4)))
			v71 = m.T0[v70].(func(*base.Module, int32, int32) int32)(m, l0, l1)
			mBase = m.M
			v72 = m.ExcPending
			if v72 != 0 {
				return int32(0)
			} else {
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 4)))
				v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 32, 4)))
				v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 8))) = v77 + int64(1)
				v81 = F_my_timer_microseconds(m)
				mBase = m.M
				v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 16, 8)))
				v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 8, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 8, 8))) = v81 - v82 + v84
				F__Z24process_gap_time_trackerP3THDy(m, v75, v81)
				mBase = m.M
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 24, 4)))
				if v88 != 0 {
					F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v75, v88, v81)
					mBase = m.M
				} else {
				}
				return v71
			}
		}
	}
}
func F__ZN7handler17rnd_pos_by_recordEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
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
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 640, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32) int32)(m, l0, int32(0))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v11
		if v7 != 0 {
			v15 = v11
		} else {
			v15 = int32(2)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4))) = v15
		if v7 == int32(0) {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 316, 4)))
			m.T0[v20].(func(*base.Module, int32, int32))(m, l0, l1)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
				v24 = F__ZN7handler10ha_rnd_posEPhS0_(m, l0, l1, v23)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					v26 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v26
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4))) = v26
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 644, 4)))
					v32 = m.T0[v31].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return int32(0)
					} else {
						v34 = v24
						return v34
					}
				}
			}
		} else {
			v34 = v7
			return v34
		}
	}
}
func F__ZN7handler18get_auto_incrementEyyyPyS0_(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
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
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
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
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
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
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int64
	_ = v143
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int64
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v167 int64
	_ = v167
	var v172 int32
	_ = v172
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	v13 = m.G0
	v15 = v13 - int32(3168)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 112, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 688, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v20*int32(120))), 72, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 696, 4)))
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v25*int32(28))), 24, 2))))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4)))
	if v30 == int32(2) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v15 + int32(3168)
	return
L2:
	;
	v33 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4))) = v33
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 644, 4)))
	v39 = m.T0[v38].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v44 = v17
	v45 = v20
	goto L4
L4:
	;
	v48 = F__ZN5TABLE19prepare_for_keyreadEjP9st_bitmap(m, v44, v45, v44+int32(240))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L5
	} else {
		goto L8
	}
L5:
	;
	return
L6:
	;
	if v39 != 0 {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 688, 4)))
	v44 = v41
	v45 = v43
	goto L4
L8:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 688, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 632, 4)))
	v56 = m.T0[v55].(func(*base.Module, int32, int32, int32) int32)(m, l0, v52, int32(1))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	if v56 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 340, 4)))
	v61 = m.T0[v60].(func(*base.Module, int32, int32) int32)(m, l0, int32(8))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L5
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v88 = v29 & int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4))) = int32(1)
	v92 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v92
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 696, 4)))
	if v96 == v92 {
		goto L22
	} else {
		goto L23
	}
L13:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = int64(-1)
	if v30 != int32(2) {
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 640, 4)))
	v70 = m.T0[v69].(func(*base.Module, int32, int32) int32)(m, l0, int32(0))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L5
	} else {
		goto L15
	}
L15:
	;
	v72 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v72
	if v70 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v76 = v72
	goto L18
L17:
	;
	v76 = int32(2)
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4))) = v76
	if v70 == int32(0) {
		goto L1
	} else {
		goto L19
	}
L19:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 40, 4)))
	m.T0[v84].(func(*base.Module, int32, int32, int32))(m, v81, v70, int32(0))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L5
	} else {
		goto L20
	}
L20:
	;
	goto L1
L21:
	;
	if v142 != 0 {
		goto L40
	} else {
		goto L41
	}
L22:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 40, 4)))
	if v88 != 0 {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	goto L24
L24:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 36, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 112, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 688, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 692, 4)))
	F__Z8key_copyPhPKhPK6st_keyjb(m, v15, v107, v108+v109*int32(120), v113, int32(0))
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L5
	} else {
		goto L31
	}
L25:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = int64(-1)
	v142 = v104
	goto L21
L26:
	;
	v100 = F__ZN7handler14ha_index_firstEPh(m, l0, v99)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L5
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v102 = F__ZN7handler13ha_index_lastEPh(m, l0, v99)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L5
	} else {
		goto L30
	}
L29:
	;
	v104 = v100
	goto L25
L30:
	;
	v104 = v102
	goto L25
L31:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 40, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 696, 4)))
	if v120 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v122 = int32(1)
	v134 = (base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v120-v122))%64))^int32(-1))<<(uint(v122)%32) | v122
	goto L34
L33:
	;
	v134 = int32(0)
	goto L34
L34:
	;
	if v88 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v137 = int32(0)
	goto L37
L36:
	;
	v137 = int32(6)
	goto L37
L37:
	;
	v138 = F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function(m, l0, v118, v15, v134, v137)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L5
	} else {
		goto L38
	}
L38:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = int64(1)
	v142 = v138
	goto L21
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4))) = int32(64)
	v172 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4))) = v172
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v172
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4))) = v172
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 636, 4)))
	v180 = m.T0[v179].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L5
	} else {
		goto L46
	}
L40:
	;
	v143 = int64(1)
	switch v142 - int32(120) {
	case 0, 17:
		v167 = v143
		goto L39
	default:
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 128, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 640, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4))) = v154 + v155
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 116, 4)))
	v160 = m.T0[v159].(func(*base.Module, int32) int64)(m, v152)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L5
	} else {
		goto L45
	}
L43:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 40, 4)))
	m.T0[v148].(func(*base.Module, int32, int32, int32))(m, l0, v142, int32(0))
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L5
	} else {
		goto L44
	}
L44:
	;
	v167 = v143
	goto L39
L45:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4))) = v162 - v154
	v167 = v160 + int64(1)
	goto L39
L46:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 4, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 392, 4)))
	if base.Ui32(v184) <= base.Ui32(int32(63)) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 392, 4))) = int32(64)
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 340, 4)))
	v192 = m.T0[v191].(func(*base.Module, int32, int32) int32)(m, v183, int32(8))
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L5
	} else {
		goto L50
	}
L48:
	;
	v195 = v183
	goto L49
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 336, 4))) = v48
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 120, 4)))
	m.T0[v199].(func(*base.Module, int32, int32))(m, v195, int32(0))
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L5
	} else {
		goto L51
	}
L50:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 4, 4)))
	v195 = v194
	goto L49
L51:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v167
	if v30 != int32(2) {
		goto L1
	} else {
		goto L52
	}
L52:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 640, 4)))
	v208 = m.T0[v207].(func(*base.Module, int32, int32) int32)(m, l0, int32(0))
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L5
	} else {
		goto L53
	}
L53:
	;
	v210 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v210
	if v208 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v214 = v210
	goto L56
L55:
	;
	v214 = int32(2)
	goto L56
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4))) = v214
	if v208 == int32(0) {
		goto L1
	} else {
		goto L57
	}
L57:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 40, 4)))
	m.T0[v222].(func(*base.Module, int32, int32, int32))(m, v219, v208, int32(0))
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L5
	} else {
		goto L58
	}
L58:
	;
	goto L1
}
func F__ZN7handler18ha_disable_indexesE6BitmapILj64EEb(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 369, 1))))
	if v4 == int32(0) {
		v7 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 369, 1))) = uint8(v7)
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v12 != 0 {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
			if v13 != 0 {
				v16 = v13
			} else {
				v15 = F__current_thd(m)
				mBase = m.M
				v16 = v15
			}
		} else {
			v15 = F__current_thd(m)
			mBase = m.M
			v16 = v15
		}
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		v21 = v16 + v18<<(uint(int32(5))%32)
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 7560, 4)))
		if v22 == int32(0) {
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v25 != 0 {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 552, 4)))
				if v26 != 0 {
					v32 = v17
				} else {
					v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 7564, 1))))
					v29 = v27 | int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 7564, 1))) = uint8(v29)
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
					v32 = v31
				}
			} else {
				v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 7564, 1))))
				v29 = v27 | int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 7564, 1))) = uint8(v29)
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
				v32 = v31
			}
			v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10, 1))))
			if v33&int32(1) == int32(0) {
			} else {
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 7564, 1))))
				v40 = v38 | int32(2)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 7564, 1))) = uint8(v40)
			}
		}
	} else {
	}
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 768, 4)))
	v46 = m.T0[v45].(func(*base.Module, int32, int64, int32) int32)(m, l0, l1, l2)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		return int32(0)
	} else {
		return v46
	}
}
func F__ZN7handler21ha_direct_delete_rowsEPy(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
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
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 369, 1))))
	if v3 == int32(0) {
		v6 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 369, 1))) = uint8(v6)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v11 != 0 {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4)))
			if v12 != 0 {
				v15 = v12
			} else {
				v14 = F__current_thd(m)
				mBase = m.M
				v15 = v14
			}
		} else {
			v14 = F__current_thd(m)
			mBase = m.M
			v15 = v14
		}
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
		v20 = v15 + v17<<(uint(int32(5))%32)
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 7560, 4)))
		if v21 == int32(0) {
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v24 != 0 {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 552, 4)))
				if v25 != 0 {
					v31 = v16
				} else {
					v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 7564, 1))))
					v28 = v26 | int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 7564, 1))) = uint8(v28)
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
					v31 = v30
				}
			} else {
				v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 7564, 1))))
				v28 = v26 | int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 7564, 1))) = uint8(v28)
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
				v31 = v30
			}
			v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 10, 1))))
			if v32&int32(1) == int32(0) {
			} else {
				v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 7564, 1))))
				v39 = v37 | int32(2)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 7564, 1))) = uint8(v39)
			}
		}
	} else {
	}
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 688, 4)))
	v45 = m.T0[v44].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		return int32(0)
	} else {
		return v45
	}
}
func F__ZN7handler22use_hidden_primary_keyEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 336, 4))) = v3 + int32(312)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 4, 4)))
	if v7 != 0 {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 4)))
		m.T0[v10].(func(*base.Module, int32, int32))(m, v7, int32(0))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F__ZN7handler25estimate_rows_upper_boundEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	v2 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
	return v2 + int64(10)
}
func F__ZN7handler26prepare_index_key_scan_mapEPKhj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	v4 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 112, 4)))
	v12 = v9 + v7*int32(120)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4)))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1867, 1))))
	if v16&int32(8) != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 32, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, v49)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L12
	} else {
		goto L13
	}
L2:
	;
	goto L1
L3:
	;
	v19 = int32(24)
	goto L5
L4:
	;
	v19 = int32(16)
	goto L5
L5:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v19)), 0, 4)))
	if v21 == int32(0) {
		v49 = v4
		goto L2
	} else {
		goto L6
	}
L6:
	;
	if l2 == int32(0) {
		v49 = v4
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
	v33 = v26 + int32(16)
	v35 = l2
	v36 = int32(0)
	goto L8
L8:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v38 = v37 + v36
	if base.Ui32(v26+v21*int32(28)) <= base.Ui32(v33+int32(12)) {
		v49 = v38
		goto L2
	} else {
		goto L10
	}
L9:
	;
	v49 = v38
	goto L2
L10:
	;
	v45 = int32(base.Ui32(v35) >> (uint(int32(1)) % 32))
	if v45 != 0 {
		v33 = v33 + int32(28)
		v35 = v45
		v36 = v38
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	return int32(0)
L13:
	;
	return v52
}
func F__ZN7handler31ha_create_partitioning_metadataEPKcS1_16chf_create_flagsb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 788, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}
func F__ZN7handler5cloneEPKcP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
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
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v14 = l0 + int32(112)
	goto L2
L1:
	;
	return int32(0)
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v17 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 40, 4)))
	m.T0[v82].(func(*base.Module, int32, int32, int32))(m, v23, v79, int32(0))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L8
	} else {
		goto L31
	}
L4:
	;
	goto L3
L5:
	;
	v67 = m.G1
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(372))), 0, 4)))
	goto L26
L6:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 104, 4)))
	if v20 == int32(0) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v23 = m.T0[v20].(func(*base.Module, int32, int32, int32) int32)(m, v17, v10, l2)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	if v23 == int32(0) {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 700, 4)))
	v31 = m.T0[v30].(func(*base.Module, int32) int64)(m, v23)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L8
	} else {
		goto L11
	}
L11:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 8))) = v31
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1216, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 808, 4)))
	v38 = m.T0[v37].(func(*base.Module, int32, int32) int32)(m, v23, v35)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L8
	} else {
		goto L12
	}
L12:
	;
	if v38 != 0 {
		v79 = int32(1041)
		goto L4
	} else {
		goto L13
	}
L13:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 476, 4)))
	if v43&int32(16) != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v46 = int32(67108864)
	goto L16
L15:
	;
	v46 = int32(335544320)
	goto L16
L16:
	;
	v49 = F__ZN7handler7ha_openEP5TABLEPKcijP11st_mem_rootP4ListI6StringE(m, v23, v40, l1, v46, int32(2), l2, int32(0))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L8
	} else {
		goto L17
	}
L17:
	;
	if v49 != 0 {
		v79 = v49
		goto L4
	} else {
		goto L18
	}
L18:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 256, 4))) = v51
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v53 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 76, 4)))
	m.T0[v62].(func(*base.Module, int32, int32))(m, v23, v60)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L8
	} else {
		goto L25
	}
L20:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 32, 4)))
	if v54 != 0 {
		v60 = v54
		goto L19
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v56 = m.G1
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(372))), 0, 4)))
	goto L24
L23:
	;
	goto L22
L24:
	;
	v60 = v59
	goto L19
L25:
	;
	return v23
L26:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 2468, 4)))
	if v71 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v76 = v71
	goto L29
L28:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403524, 0, 4)))
	v74 = F__Z11plugin_lockP3THDP13st_plugin_int(m, v70, v73)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L8
	} else {
		goto L30
	}
L29:
	;
	v14 = v76 + int32(36)
	goto L2
L30:
	;
	v76 = v74
	goto L29
L31:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
	m.T0[v86].(func(*base.Module, int32))(m, v23)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L8
	} else {
		goto L32
	}
L32:
	;
	goto L1
}
func F__ZN7set_var6updateEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int64
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int64
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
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
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v7 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v144
L2:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v11 = int32(44)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 104, 4)))
	if v14&int32(1023) != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v32 = m.G0
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v33 != int32(2) {
		goto L19
	} else {
		goto L20
	}
L5:
	;
	v17 = int32(40)
	goto L7
L6:
	;
	v17 = v11
	goto L7
L7:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v18 == int32(2) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v21 = v11
	goto L10
L9:
	;
	v21 = v17
	goto L10
L10:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+v21)), 0, 4)))
	m.T0[v23].(func(*base.Module, int32, int32, int32))(m, v6, l1, l0)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	v29 = F__ZN7sys_var5checkEP3THDP7set_var(m, v6, l1, l0)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	if v29 != 0 {
		v144 = int32(1)
		goto L1
	} else {
		goto L14
	}
L14:
	;
	goto L4
L15:
	;
	v144 = v140
	goto L1
L16:
	;
	v140 = v135
	goto L15
L17:
	;
	if v45 != 0 {
		goto L59
	} else {
		goto L60
	}
L18:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 48, 4)))
	v101 = m.T0[v100].(func(*base.Module, int32, int32, int32) int32)(m, v6, l1, l0)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L11
	} else {
		goto L55
	}
L19:
	;
	v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 104, 2))))
	if v36&int32(1023) != 0 {
		goto L18
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v39 = int32(18561184)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	m.T0[v42].(func(*base.Module, int32))(m, v39)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L11
	} else {
		goto L23
	}
L22:
	;
	goto L21
L23:
	;
	goto L24
L24:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 112, 4)))
	if v45 != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v81 = int32(m.ExcTag)
	v82 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v32
	goto L50
L27:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	m.T0[v47].(func(*base.Module, int32))(m, v45)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L26
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 96, 4))) = int32(3)
	goto L31
L30:
	;
	goto L29
L31:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 52, 4)))
	v54 = m.T0[v53].(func(*base.Module, int32, int32, int32) int32)(m, v6, l1, l0)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v65 = int32(m.ExcTag)
	v66 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v32
	if v45 != 0 {
		goto L42
	} else {
		goto L43
	}
L34:
	;
	if v54 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v111 = int32(1)
	goto L17
L36:
	;
	goto L37
L37:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 124, 4)))
	if v57 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v111 = int32(0)
	goto L17
L39:
	;
	goto L40
L40:
	;
	v62 = m.T0[v57].(func(*base.Module, int32, int32, int32) int32)(m, v6, l1, int32(2))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L33
	} else {
		goto L41
	}
L41:
	;
	v111 = v62
	goto L17
L42:
	;
	goto L45
L43:
	;
	goto L44
L44:
	;
	{
		m.ExcTag = uint32(v65)
		m.ExcVals[0] = uint64(v66)
		m.ExcPending = 1
	}
	goto L26
L45:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 4)))
	m.T0[v70].(func(*base.Module, int32))(m, v45)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	goto L44
L47:
	;
	m.ExcPending = 0
	m.G0 = v32
	F__ZSt9terminatev(m)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L26
	} else {
		goto L49
	}
L48:
	;
	goto L46
L49:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L50:
	;
	v85 = int32(18561184)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 4)))
	m.T0[v88].(func(*base.Module, int32))(m, v85)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	{
		m.ExcTag = uint32(v81)
		m.ExcVals[0] = uint64(v82)
		m.ExcPending = 1
	}
	goto L11
L52:
	;
	m.ExcPending = 0
	m.G0 = v32
	F__ZSt9terminatev(m)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L11
	} else {
		goto L54
	}
L53:
	;
	goto L51
L54:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L55:
	;
	if v101 != 0 {
		v140 = int32(1)
		goto L15
	} else {
		goto L56
	}
L56:
	;
	v103 = int32(0)
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 124, 4)))
	if v104 == v103 {
		v140 = v103
		goto L15
	} else {
		goto L57
	}
L57:
	;
	v108 = m.T0[v104].(func(*base.Module, int32, int32, int32) int32)(m, v6, l1, int32(1))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L11
	} else {
		goto L58
	}
L58:
	;
	v135 = v108
	goto L16
L59:
	;
	goto L62
L60:
	;
	goto L61
L61:
	;
	goto L67
L62:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 8, 4)))
	m.T0[v113].(func(*base.Module, int32))(m, v45)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	goto L61
L64:
	;
	m.ExcPending = 0
	m.G0 = v32
	F__ZSt9terminatev(m)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L11
	} else {
		goto L66
	}
L65:
	;
	goto L63
L66:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L67:
	;
	v122 = int32(18561184)
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4)))
	m.T0[v125].(func(*base.Module, int32))(m, v122)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	v135 = v111
	goto L16
L69:
	;
	m.ExcPending = 0
	m.G0 = v32
	F__ZSt9terminatev(m)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L11
	} else {
		goto L71
	}
L70:
	;
	goto L68
L71:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN7sys_varC2EP13sys_var_chainPKcS3_ili16get_opt_arg_type20enum_mysql_show_typexP8PolyLockNS_18binlog_status_enumEPFbPS_P3THDP7set_varEPFbS9_SB_13enum_var_typeES3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v35 int32
	_ = v35
	var v36, v36__h uint64
	_, _ = v36, v36__h
	var v45 int32
	_ = v45
	var v67 int32
	_ = v67
	v17 = m.G0
	v19 = v17 - int32(16)
	m.G0 = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = l13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = l12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = l10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = l8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = l11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16765264)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
	v35 = F_strlen(m, l2)
	mBase = m.M
	v36, v36__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(40), v36, v36__h)
	base.Simd_p_v128_store(m, l0, int32(80), v36, v36__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v35
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = l9
	v45 = int32(64)
	base.Simd_p_v128_store(m, l0, v45, v36, v36__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = l5 + int32(27402856)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(base.Ui32(l4)>>(uint(int32(8))%32)) & v45
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = l7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = l14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = l0
	if l4&int32(2047) != int32(1024) {
	} else {
	}
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v67 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4))) = l0
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = l0
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(18561192)
	m.G0 = v19 + int32(16)
	return l0
}

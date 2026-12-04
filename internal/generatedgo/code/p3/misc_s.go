package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_SendServerKeyExchange(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41, v41__h uint64
	_, _ = v41, v41__h
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v258 int32
	_ = v258
	var v267 int32
	_ = v267
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v422 int32
	_ = v422
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v456 int32
	_ = v456
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v487 int32
	_ = v487
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v502 int32
	_ = v502
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v518 int32
	_ = v518
	var v520 int32
	_ = v520
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v534 int32
	_ = v534
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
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
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v570 int32
	_ = v570
	var v572 int32
	_ = v572
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v600 int32
	_ = v600
	var v602 int32
	_ = v602
	var v604 int32
	_ = v604
	var v606 int32
	_ = v606
	var v609 int32
	_ = v609
	var v613 int32
	_ = v613
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v638 int32
	_ = v638
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v654 int32
	_ = v654
	var v662 int32
	_ = v662
	var v665 int32
	_ = v665
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v683 int32
	_ = v683
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v693 int32
	_ = v693
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v699 int32
	_ = v699
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v709 int32
	_ = v709
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v715 int32
	_ = v715
	var v717 int32
	_ = v717
	var v720 int32
	_ = v720
	var v724 int32
	_ = v724
	var v730 int32
	_ = v730
	var v733 int32
	_ = v733
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v754 int32
	_ = v754
	var v758 int32
	_ = v758
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v772 int32
	_ = v772
	var v776 int32
	_ = v776
	var v779 int32
	_ = v779
	var v789 int32
	_ = v789
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v804 int32
	_ = v804
	var v806 int32
	_ = v806
	var v810 int32
	_ = v810
	var v811 int32
	_ = v811
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v818 int32
	_ = v818
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v829 int32
	_ = v829
	var v837 int32
	_ = v837
	var v841 int32
	_ = v841
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v853 int32
	_ = v853
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v864 int32
	_ = v864
	var v865 int32
	_ = v865
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v870 int32
	_ = v870
	var v871 int32
	_ = v871
	var v877 int32
	_ = v877
	var v879 int32
	_ = v879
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
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v898 int32
	_ = v898
	var v901 int32
	_ = v901
	var v904 int32
	_ = v904
	var v912 int32
	_ = v912
	var v916 int32
	_ = v916
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v921 int32
	_ = v921
	var v925 int32
	_ = v925
	var v926 int32
	_ = v926
	var v931 int32
	_ = v931
	var v932 int32
	_ = v932
	var v933 int32
	_ = v933
	var v936 int32
	_ = v936
	var v937 int32
	_ = v937
	var v939 int32
	_ = v939
	var v940 int32
	_ = v940
	var v941 int32
	_ = v941
	var v942 int32
	_ = v942
	var v943 int32
	_ = v943
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v948 int32
	_ = v948
	var v949 int32
	_ = v949
	var v950 int32
	_ = v950
	var v952 int32
	_ = v952
	var v953 int32
	_ = v953
	var v957 int32
	_ = v957
	var v959 int32
	_ = v959
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v962 int32
	_ = v962
	var v965 int32
	_ = v965
	var v968 int32
	_ = v968
	var v971 int32
	_ = v971
	var v974 int32
	_ = v974
	var v976 int32
	_ = v976
	var v979 int32
	_ = v979
	var v983 int32
	_ = v983
	var v984 int32
	_ = v984
	var v989 int32
	_ = v989
	var v990 int32
	_ = v990
	var v991 int32
	_ = v991
	var v994 int32
	_ = v994
	var v995 int32
	_ = v995
	var v996 int32
	_ = v996
	var v997 int32
	_ = v997
	var v998 int32
	_ = v998
	var v999 int32
	_ = v999
	var v1000 int32
	_ = v1000
	var v1001 int32
	_ = v1001
	var v1002 int32
	_ = v1002
	var v1003 int32
	_ = v1003
	var v1007 int32
	_ = v1007
	var v1011 int32
	_ = v1011
	var v1019 int32
	_ = v1019
	var v1024 int32
	_ = v1024
	var v1028 int32
	_ = v1028
	var v1029 int32
	_ = v1029
	var v1031 int32
	_ = v1031
	var v1033 int32
	_ = v1033
	var v1037 int32
	_ = v1037
	var v1040 int32
	_ = v1040
	var v1042 int32
	_ = v1042
	var v1048 int32
	_ = v1048
	var v1049 int32
	_ = v1049
	var v1055 int32
	_ = v1055
	var v1059 int32
	_ = v1059
	var v1062 int32
	_ = v1062
	var v1065 int32
	_ = v1065
	var v1071 int32
	_ = v1071
	var v1080 int32
	_ = v1080
	var v1081 int32
	_ = v1081
	var v1082 int32
	_ = v1082
	var v1083 int32
	_ = v1083
	var v1084 int32
	_ = v1084
	var v1087 int32
	_ = v1087
	var v1094 int32
	_ = v1094
	var v1097 int32
	_ = v1097
	var v1104 int32
	_ = v1104
	var v1106 int32
	_ = v1106
	var v1109 int32
	_ = v1109
	var v1112 int32
	_ = v1112
	var v1118 int32
	_ = v1118
	var v1119 int32
	_ = v1119
	var v1131 int32
	_ = v1131
	var v1133 int32
	_ = v1133
	var v1137 int32
	_ = v1137
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v15 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v1137
L2:
	;
	F_FreeKeyExchange(m, l0)
	mBase = m.M
	v1133 = m.ExcPending
	if v1133 != 0 {
		goto L6
	} else {
		goto L311
	}
L3:
	;
	v19 = F_wolfSSL_Malloc(m, int32(76))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v31 = v15
	goto L5
L5:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))))
	if v32 != 0 {
		goto L12
	} else {
		goto L13
	}
L6:
	;
	return int32(0)
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v19
	if v19 == int32(0) {
		v1131 = int32(-125)
		goto L2
	} else {
		goto L8
	}
L8:
	;
	base.MemoryFill(m, v19, int32(0), int32(76))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v31 = v30
	goto L5
L9:
	;
	v1104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 4)))
	if v1104 != 0 {
		goto L303
	} else {
		goto L304
	}
L10:
	;
	v1094 = int32(-327)
	if v1087 == v1094 {
		v1137 = v1094
		goto L1
	} else {
		goto L302
	}
L11:
	;
	v1080 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v1081 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 4)))
	v1082 = F_SendHandshakeMsg(m, l0, v1080, v1081)
	mBase = m.M
	v1083 = m.ExcPending
	if v1083 != 0 {
		goto L6
	} else {
		goto L300
	}
L12:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))))
	if v33 == int32(5) {
		goto L11
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v37 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v37)
	v40 = v31 + int32(4)
	v41, v41__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v40, int32(32), v41, v41__h)
	base.Simd_p_v128_store(m, v40, int32(16), v41, v41__h)
	base.Simd_p_v128_store(m, v40, v37, v41, v41__h)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = int32(721)
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))))
	switch v54 {
	case 0:
		goto L20
	case 1:
		goto L19
	case 2:
		goto L18
	case 3:
		goto L17
	case 4:
		goto L16
	case 5:
		goto L11
	default:
		v1097 = int32(-301)
		goto L9
	}
L15:
	;
	v1097 = int32(-192)
	goto L9
L16:
	;
	v1019 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 509, 1))))
	if v1019&int32(254) == int32(6) {
		goto L285
	} else {
		goto L286
	}
L17:
	;
	v912 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 509, 1))))
	switch v912 - int32(2) {
	case 0:
		goto L250
	default:
		goto L248
	case 5:
		goto L251
	}
L18:
	;
	v837 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 509, 1))))
	switch v837 - int32(2) {
	case 0:
		goto L236
	default:
		goto L234
	case 5:
		goto L237
	}
L19:
	;
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 509, 1))))
	switch v159 - int32(2) {
	case 0:
		goto L70
	default:
		goto L69
	case 5:
		goto L71
	}
L20:
	;
	v55 = int32(0)
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 509, 1))))
	switch v56 - int32(2) {
	case 0:
		goto L24
	default:
		v1097 = v55
		goto L9
	case 5:
		goto L23
	}
L21:
	;
	v155 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v155)
	goto L19
L22:
	;
	if v151 != 0 {
		v1087 = v151
		goto L10
	} else {
		goto L68
	}
L23:
	;
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 513, 1))))
	if v130 != 0 {
		v1097 = v55
		goto L9
	} else {
		goto L56
	}
L24:
	;
	v59 = int32(-319)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4)))
	if v60 == int32(0) {
		v1097 = v59
		goto L9
	} else {
		goto L25
	}
L25:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
	if v63 == int32(0) {
		v1097 = v59
		goto L9
	} else {
		goto L26
	}
L26:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4)))
	if v66 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	v70 = F_wolfSSL_Malloc(m, v69)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L6
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 4)))
	if v80 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4))) = v70
	if v70 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v1097 = int32(-125)
	goto L9
L32:
	;
	goto L33
L33:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4))) = v76
	goto L29
L34:
	;
	v83 = F_wolfSSL_Malloc(m, v79)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L6
	} else {
		goto L37
	}
L35:
	;
	v91 = v79
	goto L36
L36:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 840, 2))) = uint16(v91)
	v95 = l0 + int32(380)
	v96 = F_AllocKey(m, l0, int32(15), v95)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L6
	} else {
		goto L41
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 4))) = v83
	if v83 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v1097 = int32(-125)
	goto L9
L39:
	;
	goto L40
L40:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4))) = v89
	v91 = v89
	goto L36
L41:
	;
	if v96 != 0 {
		v1087 = v96
		goto L10
	} else {
		goto L42
	}
L42:
	;
	v98 = F_DhSetKey(m, l0)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L6
	} else {
		goto L43
	}
L43:
	;
	if v98 != 0 {
		v1087 = v98
		goto L10
	} else {
		goto L44
	}
L44:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	if base.Ui32(v101) < base.Ui32(v100) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4)))
	v106 = F_wolfSSL_Realloc(m, v103, v100+int32(2))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L6
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	if v117 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L48:
	;
	if v106 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v1097 = int32(-125)
	goto L9
L50:
	;
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4))) = v106
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4))) = v112 + int32(2)
	goto L47
L52:
	;
	v1097 = int32(-173)
	goto L9
L53:
	;
	goto L54
L54:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4)))
	v128 = F_wc_DhGenerateKeyPair(m, v117, v121, v122, l0+int32(376), v125, l0+int32(368))
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L6
	} else {
		goto L55
	}
L55:
	;
	v151 = v128
	goto L22
L56:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1008, 4)))
	if v131 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v137 = F_AllocKey(m, l0, int32(37), l0+int32(1008))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L6
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1012, 1))))
	if v140 != 0 {
		goto L21
	} else {
		goto L62
	}
L60:
	;
	if v137 != 0 {
		v1087 = v137
		goto L10
	} else {
		goto L61
	}
L61:
	;
	goto L59
L62:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1008, 4)))
	v143 = F_EccMakeKey(m, l0, v141, int32(0))
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L6
	} else {
		goto L63
	}
L63:
	;
	if v143 != int32(-108) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v148 = v143
	goto L66
L65:
	;
	v148 = int32(0)
	goto L66
L66:
	;
	if v148 != 0 {
		v1087 = v143
		goto L10
	} else {
		goto L67
	}
L67:
	;
	v149 = int32(37)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1012, 1))) = uint8(v149)
	v151 = v143
	goto L22
L68:
	;
	goto L21
L69:
	;
	v829 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v829)
	goto L18
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4))) = int32(9)
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
	v560 = v556 + (v557 + v558)
	v562 = v560 + int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 4))) = v562
	v564 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 1))))
	if v564&int32(64) != 0 {
		v602 = v562
		goto L169
	} else {
		goto L170
	}
L71:
	;
	v162 = int32(256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 40, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4))) = int32(9)
	v169 = F_wolfSSL_Malloc(m, v162)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L6
	} else {
		goto L72
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4))) = v169
	if v169 == int32(0) {
		v1087 = int32(-125)
		goto L10
	} else {
		goto L73
	}
L73:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1008, 4)))
	v177 = v31 + int32(40)
	v185 = m.G0
	v187 = v185 - int32(272)
	m.G0 = v187
	if v169 != 0 {
		goto L76
	} else {
		goto L77
	}
L74:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 4)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 40, 4)))
	v278 = v276 + v277
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 4))) = v278
	if v267 != 0 {
		goto L104
	} else {
		goto L105
	}
L75:
	;
	m.G0 = v187 + int32(272)
	goto L74
L76:
	;
	v203 = int32(-170)
	if v169 == int32(0) {
		v267 = v203
		goto L75
	} else {
		goto L83
	}
L77:
	;
	if v175 == int32(0) {
		goto L76
	} else {
		goto L78
	}
L78:
	;
	if v177 == int32(0) {
		goto L76
	} else {
		goto L79
	}
L79:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 16, 4)))
	if v193 != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
	v195 = int32(1)
	v200 = v194<<(uint(v195)%32) | v195
	goto L82
L81:
	;
	v200 = int32(133)
	goto L82
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4))) = v200
	v267 = int32(-202)
	goto L75
L83:
	;
	if v175 == int32(0) {
		v267 = v203
		goto L75
	} else {
		goto L84
	}
L84:
	;
	if v177 == int32(0) {
		v267 = v203
		goto L75
	} else {
		goto L85
	}
L85:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4)))
	switch v211 {
	case 0:
		goto L87
	default:
		goto L88
	case 3:
		v267 = int32(-246)
		goto L75
	}
L86:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4)))
	v221 = int32(1)
	v222 = v220 << (uint(v221) % 32)
	v224 = v222 | v221
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
	if base.Ui32(v225) <= base.Ui32(v222) {
		goto L91
	} else {
		goto L92
	}
L87:
	;
	v267 = int32(-170)
	goto L75
L88:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4)))
	if base.Ui32(v212-int32(5)) < base.Ui32(int32(-6)) {
		goto L87
	} else {
		goto L89
	}
L89:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 16, 4)))
	if v217 != 0 {
		goto L86
	} else {
		goto L90
	}
L90:
	;
	goto L87
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4))) = v224
	v267 = int32(-132)
	goto L75
L92:
	;
	goto L93
L93:
	;
	v230 = v175 + int32(24)
	v231 = F_sp_unsigned_bin_size(m, v230)
	mBase = m.M
	v232 = int32(-132)
	v234 = v175 + int32(2084)
	v235 = F_sp_unsigned_bin_size(m, v234)
	mBase = m.M
	if base.Ui32(v220) < base.Ui32(v231) {
		v267 = v232
		goto L75
	} else {
		goto L94
	}
L94:
	;
	if base.Ui32(v220) < base.Ui32(v235) {
		v267 = v232
		goto L75
	} else {
		goto L95
	}
L95:
	;
	v238 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 1))) = uint8(v238)
	base.MemoryFill(m, v187, int32(0), int32(257))
	v245 = F_sp_to_unsigned_bin(m, v230, v187+(v220-v231))
	mBase = m.M
	if v245 != 0 {
		v267 = v245
		goto L75
	} else {
		goto L96
	}
L96:
	;
	v247 = v169 + int32(1)
	v248 = int32(0)
	v249 = base.B2i32(v220 == v248)
	if v249 == v248 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	base.MemoryCopy(m, v247, v187, v220)
	goto L99
L98:
	;
	goto L99
L99:
	;
	base.MemoryFill(m, v187, int32(0), int32(257))
	v258 = F_sp_to_unsigned_bin(m, v234, v187+(v220-v235))
	mBase = m.M
	if v258 != 0 {
		v267 = v258
		goto L75
	} else {
		goto L100
	}
L100:
	;
	if v249 == int32(0) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	base.MemoryCopy(m, v247+v220, v187, v220)
	goto L103
L102:
	;
	goto L103
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4))) = v224
	v267 = int32(0)
	goto L75
L104:
	;
	v1087 = int32(-354)
	goto L10
L105:
	;
	goto L106
L106:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	if v281 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v1087 = int32(-317)
	goto L10
L108:
	;
	goto L109
L109:
	;
	v285 = m.G0
	v287 = v285 - int32(16)
	m.G0 = v287
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 12, 4))) = int32(0)
	v292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))))
	switch v292 - int32(1) {
	case 0, 7:
		goto L114
	default:
		v320 = int32(-133)
		goto L110
	case 2:
		goto L113
	case 8:
		goto L112
	}
L110:
	;
	m.G0 = v287 + int32(16)
	if v320 != 0 {
		v1087 = v320
		goto L10
	} else {
		goto L118
	}
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 20, 4))) = v316
	v320 = v317
	goto L110
L112:
	;
	v309 = int32(9)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 1))) = uint8(v309)
	v314 = F_DecodePrivateKey(m, l0, v287+int32(12))
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L6
	} else {
		goto L117
	}
L113:
	;
	v302 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 1))) = uint8(v302)
	v306 = F_DecodePrivateKey(m, l0, v287+int32(12))
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L6
	} else {
		goto L116
	}
L114:
	;
	v295 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 1))) = uint8(v295)
	v299 = F_DecodePrivateKey(m, l0, v287+int32(12))
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L6
	} else {
		goto L115
	}
L115:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 12, 4)))
	v316 = v301
	v317 = v299
	goto L111
L116:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 12, 4)))
	v316 = v308
	v317 = v306
	goto L111
L117:
	;
	v316 = int32(64)
	v317 = v314
	goto L111
L118:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 24, 4)))
	v326 = v324 + v325
	v328 = v326 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 4))) = v328
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v330 != int32(3) {
		v339 = v328
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v341 = v339 + int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 44, 4))) = v341
	v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
	if v343 == int32(0) {
		v352 = v341
		goto L122
	} else {
		goto L123
	}
L120:
	;
	v333 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if base.Ui32(v333) < base.Ui32(int32(3)) {
		v339 = v328
		goto L119
	} else {
		goto L121
	}
L121:
	;
	v337 = v326 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 4))) = v337
	v339 = v337
	goto L119
L122:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4)))
	v354 = F_wolfSSL_Malloc(m, v352)
	mBase = m.M
	v355 = m.ExcPending
	if v355 != 0 {
		goto L6
	} else {
		goto L125
	}
L123:
	;
	v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 213, 1))))
	if v346 == int32(0) {
		v352 = v341
		goto L122
	} else {
		goto L124
	}
L124:
	;
	v350 = v339 + int32(111)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 44, 4))) = v350
	v352 = v350
	goto L122
L125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 4))) = v354
	if v354 == int32(0) {
		v1087 = int32(-125)
		goto L10
	} else {
		goto L126
	}
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4))) = v354
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
	v362 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4))) = v361 + v362
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v367 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361+v365)), 0, 1))) = uint8(v367)
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4))) = v369 + v362
	v373 = int32(0)
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369+v374)), 0, 1))) = uint8(v373)
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1008, 4)))
	if v378 == v373 {
		v395 = v373
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
	v397 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4))) = v396 + v397
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396+v400)), 0, 1))) = uint8(v395)
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4))) = v403 + v397
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 36, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403+v407)), 0, 1))) = uint8(v409)
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 36, 4)))
	if v411 != 0 {
		goto L135
	} else {
		goto L136
	}
L128:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 16, 4)))
	if v381 == int32(0) {
		v395 = v373
		goto L127
	} else {
		goto L129
	}
L129:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 44, 4)))
	switch v385 - int32(2131000840) {
	case 0:
		goto L131
	case 1:
		goto L132
	case 2:
		v395 = int32(21)
		goto L127
	default:
		goto L133
	}
L130:
	;
	v395 = int32(0)
	goto L127
L131:
	;
	v395 = int32(25)
	goto L127
L132:
	;
	v395 = int32(24)
	goto L127
L133:
	;
	if v385 != int32(1229554967) {
		goto L130
	} else {
		goto L134
	}
L134:
	;
	v395 = int32(23)
	goto L127
L135:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
	base.MemoryCopy(m, v412+v413, v415, v411)
	goto L137
L136:
	;
	goto L137
L137:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4)))
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4))) = v417 + v418
	v422 = v13 + int32(12)
	v428 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v428 != int32(3) {
		goto L141
	} else {
		goto L142
	}
L138:
	;
	if v487 != 0 {
		v1087 = v487
		goto L10
	} else {
		goto L155
	}
L139:
	;
	goto L138
L140:
	;
	v487 = int32(0)
	goto L139
L141:
	;
	v470 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 4))) = v470
	v474 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))))
	if v474 == int32(1) {
		goto L152
	} else {
		goto L153
	}
L142:
	;
	v431 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if base.Ui32(v431) < base.Ui32(int32(3)) {
		goto L141
	} else {
		goto L143
	}
L143:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v436 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))))
	v437 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))))
	switch v437 - int32(1) {
	case 0, 2:
		v443 = v436
		v444 = v437
		goto L145
	default:
		v449 = v434
		goto L144
	case 7:
		goto L146
	case 8:
		goto L147
	}
L144:
	;
	v452 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4))) = v449 + v452
	v456 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))))
	v464 = base.B2i32(base.Ui32((v456-int32(7))&int32(255)) < base.Ui32(int32(251)))
	if base.Ui32((v456-int32(7))&int32(255)) < base.Ui32(int32(251)) {
		goto L148
	} else {
		goto L149
	}
L145:
	;
	v445 = v434 + v435
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 1, 1))) = uint8(v444)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))) = uint8(v443)
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
	v449 = v448
	goto L144
L146:
	;
	v443 = int32(8)
	v444 = v436
	goto L145
L147:
	;
	v443 = int32(8)
	v444 = int32(7)
	goto L145
L148:
	;
	v465 = int32(0)
	goto L150
L149:
	;
	v465 = v456 + v452
	goto L150
L150:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 4))) = v465
	if v464 == int32(0) {
		goto L140
	} else {
		goto L151
	}
L151:
	;
	v487 = int32(-133)
	goto L139
L152:
	;
	v477 = int32(9)
	goto L154
L153:
	;
	v477 = v470
	goto L154
L154:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 4))) = v477
	goto L140
L155:
	;
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))))
	v498 = F_HashSkeData(m, l0, v494, v495+v353, v278, v497)
	mBase = m.M
	v499 = m.ExcPending
	if v499 != 0 {
		goto L6
	} else {
		goto L156
	}
L156:
	;
	if v498 != 0 {
		v1087 = v498
		goto L10
	} else {
		goto L157
	}
L157:
	;
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 4))) = v500
	v502 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))))
	switch v502 - int32(1) {
	case 0:
		goto L160
	default:
		goto L69
	case 7:
		v508 = v500
		goto L159
	case 8:
		goto L158
	}
L158:
	;
	v524 = int32(0)
	v527 = m.G0
	v529 = v527 - int32(16)
	m.G0 = v529
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v531 == v524 {
		v548 = v524
		goto L164
	} else {
		goto L165
	}
L159:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4)))
	v512 = int32(8)
	v518 = v508<<(uint(v512)%32) | int32(base.Ui32(v508&int32(65280))>>(uint(v512)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509+v510)), 0, 2))) = uint16(v518)
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4))) = v520 + int32(2)
	goto L69
L160:
	;
	v505 = F_ReEncodeSig(m, l0)
	mBase = m.M
	v506 = m.ExcPending
	if v506 != 0 {
		goto L6
	} else {
		goto L161
	}
L161:
	;
	if v505 != 0 {
		v1087 = v505
		goto L10
	} else {
		goto L162
	}
L162:
	;
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 4)))
	v508 = v507
	goto L159
L163:
	;
	if v548 == int32(0) {
		goto L69
	} else {
		goto L168
	}
L164:
	;
	m.G0 = v529 + int32(16)
	goto L163
L165:
	;
	v534 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 96, 1))))
	if v534&int32(2) != 0 {
		v548 = v524
		goto L164
	} else {
		goto L166
	}
L166:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 0, 4)))
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 8, 4)))
	v544 = F_wc_CertGetPubKey(m, v538, v539, v529+int32(12), v529+int32(8))
	mBase = m.M
	if v544 != 0 {
		v548 = v544
		goto L164
	} else {
		goto L167
	}
L167:
	;
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 12, 4)))
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 8, 4)))
	v547 = F_wc_ed25519_import_public(m, v545, v546, v531)
	mBase = m.M
	v548 = v547
	goto L164
L168:
	;
	v1087 = v548
	goto L10
L169:
	;
	v604 = v602 + int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 44, 4))) = v604
	v606 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
	if v606 == int32(0) {
		v615 = v604
		goto L184
	} else {
		goto L185
	}
L170:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 4))) = v560 + int32(8)
	v570 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v570
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	if v572 == v570 {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	v1087 = int32(-317)
	goto L10
L172:
	;
	goto L173
L173:
	;
	v576 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 1))))
	if v576 == int32(0) {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v579 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 1))) = uint8(v579)
	goto L176
L175:
	;
	goto L176
L176:
	;
	v583 = F_DecodePrivateKey(m, l0, v13+int32(4))
	mBase = m.M
	v584 = m.ExcPending
	if v584 != 0 {
		goto L6
	} else {
		goto L177
	}
L177:
	;
	if v583 != 0 {
		v1087 = v583
		goto L10
	} else {
		goto L178
	}
L178:
	;
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	if v585 == int32(0) {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	v1087 = int32(0)
	goto L10
L180:
	;
	goto L181
L181:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 24, 4))) = v585
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 4)))
	v591 = v590 + v585
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 4))) = v591
	v593 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v593 != int32(3) {
		v602 = v591
		goto L169
	} else {
		goto L182
	}
L182:
	;
	v596 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if base.Ui32(v596) < base.Ui32(int32(3)) {
		v602 = v591
		goto L169
	} else {
		goto L183
	}
L183:
	;
	v600 = v591 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 4))) = v600
	v602 = v600
	goto L169
L184:
	;
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4)))
	v617 = F_wolfSSL_Malloc(m, v615)
	mBase = m.M
	v618 = m.ExcPending
	if v618 != 0 {
		goto L6
	} else {
		goto L187
	}
L185:
	;
	v609 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 213, 1))))
	if v609 == int32(0) {
		v615 = v604
		goto L184
	} else {
		goto L186
	}
L186:
	;
	v613 = v602 + int32(111)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 44, 4))) = v613
	v615 = v613
	goto L184
L187:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 4))) = v617
	if v617 == int32(0) {
		goto L188
	} else {
		goto L189
	}
L188:
	;
	v1087 = int32(-125)
	goto L10
L189:
	;
	goto L190
L190:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4))) = v617
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 4)))
	v625 = int32(12)
	if v617 == int32(0) {
		goto L192
	} else {
		goto L193
	}
L191:
	;
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4)))
	v671 = l0 + int32(240)
	v672 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 112, 2))))
	v673 = int32(8)
	v677 = v672<<(uint(v673)%32) | int32(base.Ui32(v672)>>(uint(v673)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667+v668)), 0, 2))) = uint16(v677)
	v680 = v668 + int32(2)
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 112, 4)))
	if v681 != 0 {
		goto L201
	} else {
		goto L202
	}
L192:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 8, 1))) = uint8(v624)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 5, 1))) = uint8(v625)
	v662 = int32(base.Ui32(v624) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 7, 1))) = uint8(v662)
	v665 = int32(base.Ui32(v624) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 6, 1))) = uint8(v665)
	goto L191
L193:
	;
	v630 = int32(22)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 0, 1))) = uint8(v630)
	v632 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 1, 1))) = uint8(v632)
	v634 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if base.Ui32(int32(4)) <= base.Ui32(v634) {
		goto L194
	} else {
		goto L195
	}
L194:
	;
	v638 = int32(3)
	goto L196
L195:
	;
	v638 = v634
	goto L196
L196:
	;
	if v632 != int32(3) {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	v641 = v634
	goto L199
L198:
	;
	v641 = v638
	goto L199
L199:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 2, 1))) = uint8(v641)
	v643 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v643&int32(64) != 0 {
		goto L192
	} else {
		goto L200
	}
L200:
	;
	v647 = v624 + int32(4)
	v648 = int32(8)
	v654 = v647<<(uint(v648)%32) | int32(base.Ui32(v647&int32(65280))>>(uint(v648)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 3, 2))) = uint16(v654)
	goto L192
L201:
	;
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 108, 4)))
	base.MemoryCopy(m, v680+v667, v683, v681)
	goto L203
L202:
	;
	goto L203
L203:
	;
	v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 112, 4)))
	v686 = v685 + v680
	v688 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 120, 2))))
	v689 = int32(8)
	v693 = v688<<(uint(v689)%32) | int32(base.Ui32(v688)>>(uint(v689)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667+v686)), 0, 2))) = uint16(v693)
	v696 = v686 + int32(2)
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 120, 4)))
	if v697 != 0 {
		goto L204
	} else {
		goto L205
	}
L204:
	;
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 116, 4)))
	base.MemoryCopy(m, v696+v667, v699, v697)
	goto L206
L205:
	;
	goto L206
L206:
	;
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 120, 4)))
	v702 = v701 + v696
	v704 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 128, 2))))
	v705 = int32(8)
	v709 = v704<<(uint(v705)%32) | int32(base.Ui32(v704)>>(uint(v705)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667+v702)), 0, 2))) = uint16(v709)
	v712 = v702 + int32(2)
	v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 128, 4)))
	if v713 != 0 {
		goto L207
	} else {
		goto L208
	}
L207:
	;
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 124, 4)))
	base.MemoryCopy(m, v712+v667, v715, v713)
	goto L209
L208:
	;
	goto L209
L209:
	;
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4))) = v717 + v712
	v720 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 1))))
	if v720&int32(64) != 0 {
		goto L69
	} else {
		goto L210
	}
L210:
	;
	v724 = v13 + int32(8)
	v730 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v730 != int32(3) {
		goto L214
	} else {
		goto L215
	}
L211:
	;
	if v789 != 0 {
		v1087 = v789
		goto L10
	} else {
		goto L228
	}
L212:
	;
	goto L211
L213:
	;
	v789 = int32(0)
	goto L212
L214:
	;
	v772 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 0, 4))) = v772
	v776 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))))
	if v776 == int32(1) {
		goto L225
	} else {
		goto L226
	}
L215:
	;
	v733 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if base.Ui32(v733) < base.Ui32(int32(3)) {
		goto L214
	} else {
		goto L216
	}
L216:
	;
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v738 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))))
	v739 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))))
	switch v739 - int32(1) {
	case 0, 2:
		v745 = v738
		v746 = v739
		goto L218
	default:
		v751 = v736
		goto L217
	case 7:
		goto L219
	case 8:
		goto L220
	}
L217:
	;
	v754 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4))) = v751 + v754
	v758 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))))
	v766 = base.B2i32(base.Ui32((v758-int32(7))&int32(255)) < base.Ui32(int32(251)))
	if base.Ui32((v758-int32(7))&int32(255)) < base.Ui32(int32(251)) {
		goto L221
	} else {
		goto L222
	}
L218:
	;
	v747 = v736 + v737
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v747)), 1, 1))) = uint8(v746)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v747)), 0, 1))) = uint8(v745)
	v750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
	v751 = v750
	goto L217
L219:
	;
	v745 = int32(8)
	v746 = v738
	goto L218
L220:
	;
	v745 = int32(8)
	v746 = int32(7)
	goto L218
L221:
	;
	v767 = int32(0)
	goto L223
L222:
	;
	v767 = v758 + v754
	goto L223
L223:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 0, 4))) = v767
	if v766 == int32(0) {
		goto L213
	} else {
		goto L224
	}
L224:
	;
	v789 = int32(-133)
	goto L212
L225:
	;
	v779 = int32(9)
	goto L227
L226:
	;
	v779 = v772
	goto L227
L227:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 0, 4))) = v779
	goto L213
L228:
	;
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4)))
	v799 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 24, 2))))
	v800 = int32(8)
	v804 = v799<<(uint(v800)%32) | int32(base.Ui32(v799)>>(uint(v800)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796+v797)), 0, 2))) = uint16(v804)
	v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4))) = v806 + int32(2)
	v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v813 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))))
	v814 = F_HashSkeData(m, l0, v810, v811+v616, v562, v813)
	mBase = m.M
	v815 = m.ExcPending
	if v815 != 0 {
		goto L6
	} else {
		goto L229
	}
L229:
	;
	if v814 != 0 {
		v1087 = v814
		goto L10
	} else {
		goto L230
	}
L230:
	;
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 4))) = v816
	v818 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))))
	if v818 != int32(1) {
		goto L69
	} else {
		goto L231
	}
L231:
	;
	v821 = F_ReEncodeSig(m, l0)
	mBase = m.M
	v822 = m.ExcPending
	if v822 != 0 {
		goto L6
	} else {
		goto L232
	}
L232:
	;
	if v821 != 0 {
		v1097 = v821
		goto L9
	} else {
		goto L233
	}
L233:
	;
	goto L69
L234:
	;
	v904 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v904)
	goto L17
L235:
	;
	if v901 != 0 {
		v1087 = v901
		goto L10
	} else {
		goto L247
	}
L236:
	;
	v882 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))))
	switch v882 - int32(1) {
	case 0, 7:
		goto L244
	default:
		goto L234
	}
L237:
	;
	v841 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))))
	switch v841 - int32(1) {
	case 0, 7:
		goto L240
	default:
		v1097 = int32(-133)
		goto L9
	case 2:
		goto L239
	case 8:
		goto L238
	}
L238:
	;
	v868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	v869 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
	v870 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4)))
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v879 = int32(0)
	v881 = F_wc_ed25519_sign_msg_ex(m, v868, v869, v870+v871+int32(2), v31+int32(32), v877, int32(255), v879, v879)
	mBase = m.M
	goto L243
L239:
	;
	v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4)))
	v864 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v865 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v866 = F_wc_ecc_sign_hash(m, v855, v856, v857+v858+int32(2), v31+int32(32), v864, v865)
	mBase = m.M
	v867 = m.ExcPending
	if v867 != 0 {
		goto L6
	} else {
		goto L242
	}
L240:
	;
	v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
	v846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4)))
	v851 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))))
	v852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v853 = F_RsaSign(m, l0, v844, v845, v846+v847, v31+int32(32), v841, v851, v852, l0)
	mBase = m.M
	v854 = m.ExcPending
	if v854 != 0 {
		goto L6
	} else {
		goto L241
	}
L241:
	;
	v901 = v853
	goto L235
L242:
	;
	v901 = v866
	goto L235
L243:
	;
	v901 = v881
	goto L235
L244:
	;
	v885 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 1))))
	if v885&int32(64) != 0 {
		goto L234
	} else {
		goto L245
	}
L245:
	;
	v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
	v890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4)))
	v895 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))))
	v896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v897 = F_RsaSign(m, l0, v888, v889, v890+v891, v31+int32(32), v882, v895, v896, l0)
	mBase = m.M
	v898 = m.ExcPending
	if v898 != 0 {
		goto L6
	} else {
		goto L246
	}
L246:
	;
	v901 = v897
	goto L235
L247:
	;
	goto L234
L248:
	;
	v1011 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v1011)
	goto L16
L249:
	;
	if v1007 != 0 {
		v1087 = v1007
		goto L10
	} else {
		goto L284
	}
L250:
	;
	v968 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))))
	if v968 != int32(1) {
		goto L248
	} else {
		goto L268
	}
L251:
	;
	v916 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))))
	switch v916 - int32(1) {
	case 0, 7:
		goto L253
	default:
		v1097 = int32(-133)
		goto L9
	case 2, 8:
		goto L252
	}
L252:
	;
	v949 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v950 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4)))
	v952 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 2))))
	v953 = int32(8)
	v957 = v952<<(uint(v953)%32) | int32(base.Ui32(v952)>>(uint(v953)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v949+v950)), 0, 2))) = uint16(v957)
	v959 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 4)))
	v960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 24, 4)))
	v961 = v959 - v960
	v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 4))) = v961 + v962
	v965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 44, 4))) = v965 + v961
	goto L248
L253:
	;
	v919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4)))
	if v920 != 0 {
		goto L254
	} else {
		goto L255
	}
L254:
	;
	v939 = v916
	v940 = v920
	goto L256
L255:
	;
	v921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 4)))
	if v921 == int32(0) {
		goto L257
	} else {
		goto L258
	}
L256:
	;
	v941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 4)))
	v942 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	v943 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
	v946 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))))
	v947 = F_VerifyRsaSign(m, l0, v940, v941, v942, v943, v939&int32(255), v946, v919, l0)
	mBase = m.M
	v948 = m.ExcPending
	if v948 != 0 {
		goto L6
	} else {
		goto L267
	}
L257:
	;
	v1097 = int32(-230)
	goto L9
L258:
	;
	goto L259
L259:
	;
	v925 = F_wolfSSL_Malloc(m, v921)
	mBase = m.M
	v926 = m.ExcPending
	if v926 != 0 {
		goto L6
	} else {
		goto L260
	}
L260:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4))) = v925
	if v925 == int32(0) {
		goto L261
	} else {
		goto L262
	}
L261:
	;
	v1097 = int32(-125)
	goto L9
L262:
	;
	goto L263
L263:
	;
	v931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 4)))
	if v931 != 0 {
		goto L264
	} else {
		goto L265
	}
L264:
	;
	v932 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4)))
	base.MemoryCopy(m, v925, v932+v933, v931)
	goto L266
L265:
	;
	goto L266
L266:
	;
	v936 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))))
	v937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4)))
	v939 = v936
	v940 = v937
	goto L256
L267:
	;
	v1007 = v947
	goto L249
L268:
	;
	v971 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 1))))
	if v971&int32(64) != 0 {
		goto L248
	} else {
		goto L269
	}
L269:
	;
	v974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4)))
	if v976 == int32(0) {
		goto L270
	} else {
		goto L271
	}
L270:
	;
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 4)))
	if v979 == int32(0) {
		goto L273
	} else {
		goto L274
	}
L271:
	;
	v996 = int32(1)
	v997 = v976
	goto L272
L272:
	;
	v998 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 4)))
	v999 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	v1000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
	v1001 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))))
	v1002 = F_VerifyRsaSign(m, l0, v997, v998, v999, v1000, v996, v1001, v974, l0)
	mBase = m.M
	v1003 = m.ExcPending
	if v1003 != 0 {
		goto L6
	} else {
		goto L283
	}
L273:
	;
	v1097 = int32(-230)
	goto L9
L274:
	;
	goto L275
L275:
	;
	v983 = F_wolfSSL_Malloc(m, v979)
	mBase = m.M
	v984 = m.ExcPending
	if v984 != 0 {
		goto L6
	} else {
		goto L276
	}
L276:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4))) = v983
	if v983 == int32(0) {
		goto L277
	} else {
		goto L278
	}
L277:
	;
	v1097 = int32(-125)
	goto L9
L278:
	;
	goto L279
L279:
	;
	v989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 4)))
	if v989 != 0 {
		goto L280
	} else {
		goto L281
	}
L280:
	;
	v990 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v991 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4)))
	base.MemoryCopy(m, v983, v990+v991, v989)
	goto L282
L281:
	;
	goto L282
L282:
	;
	v994 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4)))
	v995 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))))
	v996 = v995
	v997 = v994
	goto L272
L283:
	;
	v1007 = v1002
	goto L249
L284:
	;
	goto L248
L285:
	;
	v1024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	if v1024 == int32(0) {
		goto L288
	} else {
		goto L289
	}
L286:
	;
	goto L287
L287:
	;
	v1071 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v1071)
	goto L11
L288:
	;
	v1097 = int32(-328)
	goto L9
L289:
	;
	goto L290
L290:
	;
	v1028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 4)))
	v1029 = int32(22)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1024)), 0, 1))) = uint8(v1029)
	v1031 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1024)), 1, 1))) = uint8(v1031)
	v1033 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if base.Ui32(int32(4)) <= base.Ui32(v1033) {
		goto L291
	} else {
		goto L292
	}
L291:
	;
	v1037 = int32(3)
	goto L293
L292:
	;
	v1037 = v1033
	goto L293
L293:
	;
	if v1031 != int32(3) {
		goto L294
	} else {
		goto L295
	}
L294:
	;
	v1040 = v1033
	goto L296
L295:
	;
	v1040 = v1037
	goto L296
L296:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1024)), 2, 1))) = uint8(v1040)
	v1042 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v1042&int32(64) == int32(0) {
		goto L297
	} else {
		goto L298
	}
L297:
	;
	v1048 = v1028 + int32(4)
	v1049 = int32(8)
	v1055 = v1048<<(uint(v1049)%32) | int32(base.Ui32(v1048&int32(65280))>>(uint(v1049)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1024)), 3, 2))) = uint16(v1055)
	goto L299
L298:
	;
	goto L299
L299:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1024)), 8, 1))) = uint8(v1028)
	v1059 = int32(12)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1024)), 5, 1))) = uint8(v1059)
	v1062 = int32(base.Ui32(v1028) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1024)), 7, 1))) = uint8(v1062)
	v1065 = int32(base.Ui32(v1028) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1024)), 6, 1))) = uint8(v1065)
	goto L287
L300:
	;
	if v1082 != 0 {
		v1087 = v1082
		goto L10
	} else {
		goto L301
	}
L301:
	;
	v1084 = int32(7)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))) = uint8(v1084)
	v1097 = int32(0)
	goto L9
L302:
	;
	v1097 = v1087
	goto L9
L303:
	;
	F_wolfSSL_Free(m, v1104)
	mBase = m.M
	v1106 = m.ExcPending
	if v1106 != 0 {
		goto L6
	} else {
		goto L306
	}
L304:
	;
	goto L305
L305:
	;
	v1109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v1109 == int32(0) {
		goto L307
	} else {
		goto L308
	}
L306:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 4))) = int32(0)
	goto L305
L307:
	;
	v1131 = v1097
	goto L2
L308:
	;
	v1112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1109)), 0, 4)))
	if v1112 == int32(0) {
		goto L307
	} else {
		goto L309
	}
L309:
	;
	m.T0[v1112].(func(*base.Module, int32, int32))(m, l0, v1109+int32(4))
	mBase = m.M
	v1118 = m.ExcPending
	if v1118 != 0 {
		goto L6
	} else {
		goto L310
	}
L310:
	;
	v1119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1119)), 0, 4))) = int32(0)
	goto L307
L311:
	;
	v1137 = v1131
	goto L1
}
func F_SetAlgoIDImpl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	v6 = int32(0)
	v8, v8__h = 0x0, 0x0
	v9 = m.G0
	v11 = v9 - int32(80)
	m.G0 = v11
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = int64(0)
	base.Simd_p_v128_store(m, v11, int32(24), v8, v8__h)
	base.Simd_p_v128_store(m, v11, int32(40), v8, v8__h)
	base.Simd_p_v128_store(m, v11, int32(56), v8, v8__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v6
	v28 = F_OidFromId(m, l0, l2, v11+int32(12))
	mBase = m.M
	if v28 != 0 {
		v31 = F_OidFromId(m, l0, l2, v11+int32(48))
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4))) = v31
		switch l2 {
		case 0:
		case 1:
			if l0 <= int32(1280016918) {
				if l0 == int32(826901015) {
					v49 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 73, 1))) = uint8(v49)
				} else {
					if l0 == int32(1246462487) {
						v49 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 73, 1))) = uint8(v49)
					} else {
					}
				}
			} else {
				if l0 == int32(1280016919) {
					v49 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 73, 1))) = uint8(v49)
				} else {
					if l0 == int32(1296794135) {
						v49 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 73, 1))) = uint8(v49)
					} else {
						if l0 == int32(2140104148) {
							v49 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 73, 1))) = uint8(v49)
						} else {
						}
					}
				}
			}
		default:
			if l0 != int32(2025223203) {
				v49 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 73, 1))) = uint8(v49)
			} else {
				if l2 == int32(2) {
				} else {
					v49 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 73, 1))) = uint8(v49)
				}
			}
		}
		v51 = int32(1)
		if l4 == v51 {
			v54 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 73, 1))) = uint8(v54)
		} else {
		}
		if l0 == int32(826901010) {
			v72 = v11 + int32(36)
			v73 = v51
		} else {
			v61 = v11 + int32(16)
			v62 = int32(0)
			if l3 <= v62 {
				v72 = v61
				v73 = v62
			} else {
				v65 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 4))) = v65
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 73, 1))) = uint8(v65)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 68, 4))) = l3 - int32(2)
				v72 = v61
				v73 = v62
			}
		}
		v77 = v73<<(uint(int32(2))%32) + int32(15942384)
		v79 = v73 ^ int32(3)
		v82 = F_SizeASN_Items(m, v77, v72, v79, v11+int32(8))
		mBase = m.M
		if l1 == int32(0) {
		} else {
			if v82 != 0 {
			} else {
				v85 = F_SetASN_Items(m, v77, v72, v79, l1)
				mBase = m.M
				if l3 <= int32(0) {
				} else {
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v88 - v89
				}
			}
		}
		v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
		if v82 != 0 {
			v94 = int32(0)
		} else {
			v94 = v93
		}
		v98 = v94
	} else {
		v98 = v6
	}
	m.G0 = v11 + int32(80)
	return v98
}
func F_SetDhExternal_ex(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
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
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v178 int32
	_ = v178
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v213 int32
	_ = v213
	if l0 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if l1&int32(1) == int32(0) {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v6 != 0 {
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	return int32(-1)
L5:
	;
	goto L4
L6:
	;
	if l1&int32(4) == int32(0) {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	v14 = F_wolfssl_bn_set_value(m, l0, v6)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	if v14 == int32(1) {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	return int32(-1)
L11:
	;
	if l1&int32(2) == int32(0) {
		goto L45
	} else {
		goto L46
	}
L12:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v26 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	return int32(-1)
L14:
	;
	if v96 == int32(0) {
		goto L11
	} else {
		goto L44
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	goto L13
L16:
	;
	v30 = F_wolfSSL_Malloc(m, int32(2068))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L8
	} else {
		goto L19
	}
L17:
	;
	v54 = v26
	v55 = int32(0)
	goto L18
L18:
	;
	v57 = v6 + int32(2060)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
	v59 = int32(0)
	v68 = base.B2i32(v57 == v59) | base.B2i32(v58 == v59)
	if v68 != 0 {
		goto L26
	} else {
		goto L27
	}
L19:
	;
	if v30 == int32(0) {
		goto L15
	} else {
		goto L20
	}
L20:
	;
	v34 = int32(0)
	base.MemoryFill(m, v30, v34, int32(2068))
	v38 = v30 + int32(8)
	if v38 == v34 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v30
	v54 = v30
	v55 = v30
	goto L18
L22:
	;
	goto L21
L23:
	;
	goto L24
L24:
	;
	v42 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))) = uint16(v42)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4))) = v42
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 1))) = uint8(v42)
	v48 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2, 2))) = uint16(v48)
	goto L21
L25:
	;
	if v55 == int32(0) {
		goto L14
	} else {
		goto L41
	}
L26:
	;
	v69 = int32(-98)
	goto L28
L27:
	;
	v69 = v59
	goto L28
L28:
	;
	v71 = base.B2i32(v57 == v58)
	if v57 == v58 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v72 = v69
	goto L31
L30:
	;
	v72 = int32(-98)
	goto L31
L31:
	;
	if v57 == v58 {
		v96 = v72
		goto L32
	} else {
		goto L33
	}
L32:
	;
	goto L25
L33:
	;
	if v68 != 0 {
		v96 = v72
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 2))))
	v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 2, 2))))
	if base.Ui32(v75) < base.Ui32(v74) {
		v96 = int32(-98)
		goto L32
	} else {
		goto L35
	}
L35:
	;
	if v74 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 2))) = uint16(v91)
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 1))) = uint8(v93)
	v96 = int32(0)
	goto L32
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4))) = int32(0)
	goto L36
L38:
	;
	goto L39
L39:
	;
	v82 = v74 << (uint(int32(2)) % 32)
	if v82 == int32(0) {
		goto L36
	} else {
		goto L40
	}
L40:
	;
	base.MemoryCopy(m, v58+int32(8), v6+int32(2068), v82)
	goto L36
L41:
	;
	if v96 == int32(0) {
		goto L14
	} else {
		goto L42
	}
L42:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	F_wolfSSL_Free(m, v55)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L8
	} else {
		goto L43
	}
L43:
	;
	goto L15
L44:
	;
	goto L13
L45:
	;
	v213 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 25, 1))) = uint8(v213)
	return v213
L46:
	;
	v121 = int32(0)
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v122 == v121 {
		goto L50
	} else {
		goto L51
	}
L47:
	;
	return int32(-1)
L48:
	;
	if v192 == int32(0) {
		goto L45
	} else {
		goto L78
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
	goto L47
L50:
	;
	v126 = F_wolfSSL_Malloc(m, int32(2068))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L8
	} else {
		goto L53
	}
L51:
	;
	v150 = v122
	v151 = v121
	goto L52
L52:
	;
	v153 = v6 + int32(4120)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 4, 4)))
	v155 = int32(0)
	v164 = base.B2i32(v153 == v155) | base.B2i32(v154 == v155)
	if v164 != 0 {
		goto L60
	} else {
		goto L61
	}
L53:
	;
	if v126 == int32(0) {
		goto L49
	} else {
		goto L54
	}
L54:
	;
	v130 = int32(0)
	base.MemoryFill(m, v126, v130, int32(2068))
	v134 = v126 + int32(8)
	if v134 == v130 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 4))) = v134
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v126
	v150 = v126
	v151 = v126
	goto L52
L56:
	;
	goto L55
L57:
	;
	goto L58
L58:
	;
	v138 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 2))) = uint16(v138)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 8, 4))) = v138
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 1))) = uint8(v138)
	v144 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 2, 2))) = uint16(v144)
	goto L55
L59:
	;
	if v151 == int32(0) {
		goto L48
	} else {
		goto L75
	}
L60:
	;
	v165 = int32(-98)
	goto L62
L61:
	;
	v165 = v155
	goto L62
L62:
	;
	v167 = base.B2i32(v153 == v154)
	if v153 == v154 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v168 = v165
	goto L65
L64:
	;
	v168 = int32(-98)
	goto L65
L65:
	;
	if v153 == v154 {
		v192 = v168
		goto L66
	} else {
		goto L67
	}
L66:
	;
	goto L59
L67:
	;
	if v164 != 0 {
		v192 = v168
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v170 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 2))))
	v171 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 2, 2))))
	if base.Ui32(v171) < base.Ui32(v170) {
		v192 = int32(-98)
		goto L66
	} else {
		goto L69
	}
L69:
	;
	if v170 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v187 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 2))) = uint16(v187)
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 1))) = uint8(v189)
	v192 = int32(0)
	goto L66
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 8, 4))) = int32(0)
	goto L70
L72:
	;
	goto L73
L73:
	;
	v178 = v170 << (uint(int32(2)) % 32)
	if v178 == int32(0) {
		goto L70
	} else {
		goto L74
	}
L74:
	;
	base.MemoryCopy(m, v154+int32(8), v6+int32(4128), v178)
	goto L70
L75:
	;
	if v192 == int32(0) {
		goto L48
	} else {
		goto L76
	}
L76:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 4, 4)))
	F_wolfSSL_Free(m, v151)
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L8
	} else {
		goto L77
	}
L77:
	;
	goto L49
L78:
	;
	goto L47
}
func F_SetOthername(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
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
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v177 int32
	_ = v177
	v3 = int32(0)
	if l0 == v3 {
		v177 = v3
		return v177
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v10 == int32(0) {
			v177 = v3
			return v177
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4)))
			if l1 == int32(0) {
				v17 = int32(2)
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 60, 4)))
				v22 = v14 + v17
				if base.Ui32(int32(128)) <= base.Ui32(v22) {
					if base.Ui32(int32(16777215)) < base.Ui32(v22) {
						v39 = int32(6)
						if base.Ui32(v14) <= base.Ui32(int32(16777215)) {
							v43 = v39
							if base.Ui32(int32(65535)) < base.Ui32(v14) {
								v52 = v43
								v53 = int32(5)
							} else {
								if base.Ui32(v14) < base.Ui32(int32(256)) {
									v51 = int32(3)
								} else {
									v51 = int32(4)
								}
								v52 = v43
								v53 = v51
							}
						} else {
							v52 = v39
							v53 = int32(6)
						}
					} else {
						if base.Ui32(int32(65535)) < base.Ui32(v22) {
							v43 = int32(5)
							if base.Ui32(int32(65535)) < base.Ui32(v14) {
								v52 = v43
								v53 = int32(5)
							} else {
								if base.Ui32(v14) < base.Ui32(int32(256)) {
									v51 = int32(3)
								} else {
									v51 = int32(4)
								}
								v52 = v43
								v53 = v51
							}
						} else {
							if base.Ui32(v22) < base.Ui32(int32(256)) {
								v35 = int32(3)
							} else {
								v35 = int32(4)
							}
							v36 = v35
							if base.Ui32(v14) < base.Ui32(int32(128)) {
								v52 = v36
								v53 = v17
							} else {
								v39 = v36
								if base.Ui32(v14) <= base.Ui32(int32(16777215)) {
									v43 = v39
									if base.Ui32(int32(65535)) < base.Ui32(v14) {
										v52 = v43
										v53 = int32(5)
									} else {
										if base.Ui32(v14) < base.Ui32(int32(256)) {
											v51 = int32(3)
										} else {
											v51 = int32(4)
										}
										v52 = v43
										v53 = v51
									}
								} else {
									v52 = v39
									v53 = int32(6)
								}
							}
						}
					}
				} else {
					v36 = v17
					if base.Ui32(v14) < base.Ui32(int32(128)) {
						v52 = v36
						v53 = v17
					} else {
						v39 = v36
						if base.Ui32(v14) <= base.Ui32(int32(16777215)) {
							v43 = v39
							if base.Ui32(int32(65535)) < base.Ui32(v14) {
								v52 = v43
								v53 = int32(5)
							} else {
								if base.Ui32(v14) < base.Ui32(int32(256)) {
									v51 = int32(3)
								} else {
									v51 = int32(4)
								}
								v52 = v43
								v53 = v51
							}
						} else {
							v52 = v39
							v53 = int32(6)
						}
					}
				}
				return v19 + v14 + v52 + v53
			} else {
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 4)))
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 60, 4)))
				if v60 != 0 {
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
					base.MemoryCopy(m, l1, v61, v60)
				} else {
				}
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 60, 4)))
				v65 = l1 + v64
				v66 = int32(160)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))) = uint8(v66)
				v68 = int32(2)
				v70 = v14 + v68
				if base.Ui32(v70) <= base.Ui32(int32(127)) {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 1, 1))) = uint8(v70)
					v111 = v68
				} else {
					if base.Ui32(int32(16777215)) < base.Ui32(v70) {
						v85 = int32(4)
					} else {
						if base.Ui32(int32(65535)) < base.Ui32(v70) {
							v85 = int32(3)
						} else {
							if base.Ui32(v70) < base.Ui32(int32(256)) {
								v84 = int32(1)
							} else {
								v84 = int32(2)
							}
							v85 = v84
						}
					}
					v87 = v85 | int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 1, 1))) = uint8(v87)
					v89 = v68
					v91 = v85
					for {
						v97 = int32(255)
						v103 = int32(base.Ui32(v70) >> (uint(v91&v97<<(uint(int32(3))%32)-int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+v65)), 0, 1))) = uint8(v103)
						v105 = int32(1)
						v106 = v89 + v105
						v108 = v91 - v105
						if v108&v97 != 0 {
							v89 = v106
							v91 = v108
							continue
						} else {
							break
						}
						break
					}
					v111 = v106
				}
				v118 = v111 + v65
				v119 = int32(12)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v119)
				if base.Ui32(v14) <= base.Ui32(int32(127)) {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 1, 1))) = uint8(v14)
					v165 = int32(2)
				} else {
					if base.Ui32(int32(16777215)) < base.Ui32(v14) {
						v136 = int32(4)
					} else {
						if base.Ui32(int32(65535)) < base.Ui32(v14) {
							v136 = int32(3)
						} else {
							if base.Ui32(v14) < base.Ui32(int32(256)) {
								v135 = int32(1)
							} else {
								v135 = int32(2)
							}
							v136 = v135
						}
					}
					v138 = v136 | int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 1, 1))) = uint8(v138)
					v142 = v136
					v143 = int32(2)
					for {
						v149 = int32(255)
						v155 = int32(base.Ui32(v14) >> (uint(v142&v149<<(uint(int32(3))%32)-int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143+v118)), 0, 1))) = uint8(v155)
						v157 = int32(1)
						v158 = v143 + v157
						v160 = v142 - v157
						if v160&v149 != 0 {
							v142 = v160
							v143 = v158
							continue
						} else {
							break
						}
						break
					}
					v165 = v158
				}
				if v14 != 0 {
					base.MemoryCopy(m, v165+v118, v58, v14)
				} else {
				}
				v177 = v14 + v64 + v111 + v165
				return v177
			}
		}
	}
}
func F_SetSequenceEx(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	v1 = l0
	v4 = int32(0)
	if l1 == v4 {
		v8 = int32(1)
		if base.Ui32(v1) < base.Ui32(int32(128)) {
			v63 = v8
		} else {
			if l2 != 0 {
				v63 = v8
			} else {
				v21 = v8
				v22 = v4
				if base.Ui32(int32(16777215)) < base.Ui32(v1) {
					v34 = int32(4)
				} else {
					if base.Ui32(int32(65535)) < base.Ui32(v1) {
						v34 = int32(3)
					} else {
						if base.Ui32(v1) < base.Ui32(int32(256)) {
							v33 = int32(1)
						} else {
							v33 = int32(2)
						}
						v34 = v33
					}
				}
				if l1 != 0 {
					v36 = v34 | int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v36)
					v40 = v34
					v41 = v21
					for {
						v44 = int32(255)
						v50 = int32(base.Ui32(v1) >> (uint(v40&v44<<(uint(int32(3))%32)-int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v22)), 0, 1))) = uint8(v50)
						v52 = int32(1)
						v53 = v41 + v52
						v55 = v40 - v52
						if v55&v44 != 0 {
							v40 = v55
							v41 = v53
							continue
						} else {
							break
						}
						break
					}
					v63 = v53
				} else {
					v63 = v34 + int32(1)
				}
			}
		}
	} else {
		v11 = int32(48)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v11)
		v13 = int32(1)
		v15 = l1 + v13
		if l2 != 0 {
			v16 = int32(128)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))) = uint8(v16)
			v63 = v13
		} else {
			if base.Ui32(int32(127)) < base.Ui32(v1) {
				v21 = v13
				v22 = v15
				if base.Ui32(int32(16777215)) < base.Ui32(v1) {
					v34 = int32(4)
				} else {
					if base.Ui32(int32(65535)) < base.Ui32(v1) {
						v34 = int32(3)
					} else {
						if base.Ui32(v1) < base.Ui32(int32(256)) {
							v33 = int32(1)
						} else {
							v33 = int32(2)
						}
						v34 = v33
					}
				}
				if l1 != 0 {
					v36 = v34 | int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v36)
					v40 = v34
					v41 = v21
					for {
						v44 = int32(255)
						v50 = int32(base.Ui32(v1) >> (uint(v40&v44<<(uint(int32(3))%32)-int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v22)), 0, 1))) = uint8(v50)
						v52 = int32(1)
						v53 = v41 + v52
						v55 = v40 - v52
						if v55&v44 != 0 {
							v40 = v55
							v41 = v53
							continue
						} else {
							break
						}
						break
					}
					v63 = v53
				} else {
					v63 = v34 + int32(1)
				}
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))) = uint8(v1)
				v63 = v13
			}
		}
	}
	return v63 + int32(1)
}
func F_SetShortInt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v15 int32
	_ = v15
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56, v56__h uint64
	_, _ = v56, v56__h
	var v58, v58__h uint64
	_, _ = v58, v58__h
	var v59 int32
	_ = v59
	var v61, v61__h uint64
	_, _ = v61, v61__h
	var v63, v63__h uint64
	_, _ = v63, v63__h
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v115, v115__h uint64
	_, _ = v115, v115__h
	var v117, v117__h uint64
	_, _ = v117, v117__h
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v142 int32
	_ = v142
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v166 int32
	_ = v166
	var v177 int32
	_ = v177
	v3 = l2
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v3 == int32(0) {
		v31 = int32(1)
	} else {
		if base.Ui32(int32(16777215)) < base.Ui32(v3) {
			v31 = int32(4)
		} else {
			if base.Ui32(int32(65535)) < base.Ui32(v3) {
				v31 = int32(3)
			} else {
				if base.Ui32(v3) < base.Ui32(int32(256)) {
					v30 = int32(1)
				} else {
					v30 = int32(2)
				}
				v31 = v30
			}
		}
	}
	v36 = int32(base.Ui32(v3) >> (uint(v31<<(uint(int32(3))%32)-int32(1)) % 32))
	v39 = base.B2i32(v36 != int32(0)) + v31
	v41 = v15 + int32(2)
	if base.Ui32(v39+v41) <= base.Ui32(l3) {
		v44 = l0 + v15
		v45 = int32(2)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))) = uint8(v45)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(1))), 0, 1))) = uint8(v39)
		if v36 != 0 {
			v51 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v41)), 0, 1))) = uint8(v51)
			v55 = v15 + int32(3)
		} else {
			v55 = v41
		}
		v59 = int32(1)
		v56, v56__h, v58, v58__h, v61, v61__h, v63, v63__h = base.Simd_p_fx57(m, v31, v31-v59, 0xfffffffeffffffff, 0xfffffffcfffffffd, 0x100000000, 0x300000002)
		if base.Simd_p_i32x4_extract_lane(v63, v63__h, int32(0))&v59 != 0 {
			v73 = int32(base.Ui32(v3) >> (uint(base.Simd_p_i32x4_extract_lane(v58, v58__h, int32(0))<<(uint(int32(3))%32)) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v55)), 0, 1))) = uint8(v73)
		} else {
		}
		v75 = int32(1)
		if base.Simd_p_i32x4_extract_lane(v63, v63__h, v75)&v75 != 0 {
			v80 = int32(1)
			v86 = int32(base.Ui32(v3) >> (uint(base.Simd_p_i32x4_extract_lane(v58, v58__h, v80)<<(uint(int32(3))%32)) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v55+v80)), 0, 1))) = uint8(v86)
		} else {
		}
		if base.Simd_p_i32x4_extract_lane(v63, v63__h, int32(2))&int32(1) != 0 {
			v93 = int32(2)
			v99 = int32(base.Ui32(v3) >> (uint(base.Simd_p_i32x4_extract_lane(v58, v58__h, v93)<<(uint(int32(3))%32)) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v55+v93)), 0, 1))) = uint8(v99)
		} else {
		}
		if base.Simd_p_i32x4_extract_lane(v63, v63__h, int32(3))&int32(1) != 0 {
			v106 = int32(3)
			v112 = int32(base.Ui32(v3) >> (uint(base.Simd_p_i32x4_extract_lane(v58, v58__h, v106)<<(uint(v106)%32)) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v55+v106)), 0, 1))) = uint8(v112)
		} else {
		}
		v115, v115__h = base.Simd_p_i32x4_add(v56, v56__h, 0xfffffffafffffffb, 0xfffffff9)
		v117, v117__h = base.Simd_p_i32x4_ge_u(v61, v61__h, 0x500000004, 0x700000006)
		if base.Simd_p_i32x4_extract_lane(v117, v117__h, int32(0))&int32(1) != 0 {
			v129 = int32(base.Ui32(v3) >> (uint(base.Simd_p_i32x4_extract_lane(v115, v115__h, int32(0))<<(uint(int32(3))%32)) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v55+int32(4))), 0, 1))) = uint8(v129)
		} else {
		}
		v131 = int32(1)
		if base.Simd_p_i32x4_extract_lane(v117, v117__h, v131)&v131 != 0 {
			v142 = int32(base.Ui32(v3) >> (uint(base.Simd_p_i32x4_extract_lane(v115, v115__h, int32(1))<<(uint(int32(3))%32)) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v55+int32(5))), 0, 1))) = uint8(v142)
		} else {
		}
		if base.Simd_p_i32x4_extract_lane(v117, v117__h, int32(2))&int32(1) != 0 {
			v155 = int32(base.Ui32(v3) >> (uint(base.Simd_p_i32x4_extract_lane(v115, v115__h, int32(2))<<(uint(int32(3))%32)) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v55+int32(6))), 0, 1))) = uint8(v155)
		} else {
		}
		v157 = v55 + v31
		if base.Simd_p_i32x4_extract_lane(v117, v117__h, int32(3))&int32(1) != 0 {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v55+int32(7))), 0, 1))) = uint8(v3)
		} else {
		}
		v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v157
		v177 = v157 - v166
	} else {
		v177 = int32(-132)
	}
	return v177
}
func F_save_pack_length(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	v3 = l2
	if base.Ui32(v3) <= base.Ui32(int32(253)) {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v3)
		return int32(1)
	} else {
		if base.Ui32(v3) <= base.Ui32(int32(65535)) {
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 2))) = uint16(v3)
			v12 = int32(254)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v12)
			return int32(3)
		} else {
			v16 = int32(255)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v16)
			if l0 == int32(1) {
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 2))) = uint16(v3)
				v22 = int32(base.Ui32(v3) >> (uint(int32(16)) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))) = uint8(v22)
				return int32(4)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 4))) = v3
				return int32(5)
			}
		}
	}
}
func F_set_curves_list(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h uint64
	_, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v214 int64
	_ = v214
	var v217 int64
	_ = v217
	var v228 int64
	_ = v228
	var v231 int64
	_ = v231
	var v239 int64
	_ = v239
	var v242 int64
	_ = v242
	var v248 int64
	_ = v248
	var v251 int64
	_ = v251
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v337 int32
	_ = v337
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v352 int32
	_ = v352
	var v357 int32
	_ = v357
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v402 int32
	_ = v402
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v443 int32
	_ = v443
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v465 int32
	_ = v465
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v486 int32
	_ = v486
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v510 int32
	_ = v510
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v531 int32
	_ = v531
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v551 int32
	_ = v551
	var v561 int32
	_ = v561
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v574, v574__h uint64
	_, _ = v574, v574__h
	var v576 int32
	_ = v576
	var v577, v577__h uint64
	_, _ = v577, v577__h
	var v579, v579__h uint64
	_, _ = v579, v579__h
	var v582 int32
	_ = v582
	var v589, v589__h uint64
	_, _ = v589, v589__h
	var v601 int32
	_ = v601
	var v607 int32
	_ = v607
	var v614, v614__h uint64
	_, _ = v614, v614__h
	var v618 int32
	_ = v618
	var v621, v621__h uint64
	_, _ = v621, v621__h
	var v626 int32
	_ = v626
	var v632 int32
	_ = v632
	var v635 int32
	_ = v635
	var v650 int32
	_ = v650
	var v652 int32
	_ = v652
	var v654 int32
	_ = v654
	var v660 int32
	_ = v660
	var v673 int32
	_ = v673
	var v677 int32
	_ = v677
	var v682 int32
	_ = v682
	var v698 int32
	_ = v698
	var v710 int32
	_ = v710
	var v723 int32
	_ = v723
	v5 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(80)
	m.G0 = v17
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v19 == v5 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v17 + int32(80)
	return v723
L2:
	;
	v710 = int32(1)
	if l1 == int32(0) {
		v723 = v710
		goto L1
	} else {
		goto L154
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 908, 4))) = v698
	v723 = int32(1)
	goto L1
L4:
	;
	if l0 == int32(0) {
		goto L2
	} else {
		goto L153
	}
L5:
	;
	v682 = int32(-1)
	goto L4
L6:
	;
	goto L7
L7:
	;
	v23 = int32(1)
	v33 = v23
	v34 = l2 + v23
	v35 = v5
	v37 = v5
	goto L8
L8:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
	if v40 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v416 = v409 & int32(255)
	if v416 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L10:
	;
	v414 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v33)), 0, 1))))
	if v414 != 0 {
		v33 = v402
		v34 = l2 + v402
		v35 = v407
		v37 = v409
		goto L8
	} else {
		goto L89
	}
L11:
	;
	v47 = v33 - v35
	if int32(19) < v47 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	if v40 == int32(58) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v402 = v33 + int32(1)
	v407 = v35
	v409 = v37
	goto L10
L14:
	;
	v723 = int32(0)
	goto L1
L15:
	;
	goto L16
L16:
	;
	if v47 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	base.MemoryCopy(m, v17+int32(48), l2+v35, v47)
	goto L19
L18:
	;
	goto L19
L19:
	;
	v58 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(48)+v47)), 0, 1))) = uint8(v58)
	switch v47 - int32(5) {
	case 0:
		goto L25
	default:
		goto L21
	case 2:
		goto L26
	case 4:
		goto L23
	case 5:
		goto L24
	}
L20:
	;
	v326 = int32(0)
	if base.B2i32(l3 != v326)&base.B2i32(base.Ui32(int32(45)) < base.Ui32(v324&int32(65535))) != 0 {
		v723 = v326
		goto L1
	} else {
		goto L78
	}
L21:
	;
	v265 = int32(0)
	v267 = v17 + int32(48)
	if v267 == v265 {
		goto L47
	} else {
		goto L48
	}
L22:
	;
	v262 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 12, 2))))
	if v262 != 0 {
		v324 = v262
		goto L20
	} else {
		goto L45
	}
L23:
	;
	v228 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 8)))
	v231 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 1))))
	if v228^int64(8229823859816359283)|(v231^int64(49)) == int64(0) {
		v261 = int32(18531824)
		goto L22
	} else {
		goto L42
	}
L24:
	;
	v214 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 8)))
	v217 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 2))))
	if v214^int64(3906083663022486128)|(v217^int64(12662)) != int64(0) {
		goto L21
	} else {
		goto L41
	}
L25:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4)))
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 1))))
	if v73^int32(909192528)|(v76^int32(48)) == int32(0) {
		v261 = int32(18531584)
		goto L22
	} else {
		goto L28
	}
L26:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 51, 4)))
	if v63^int32(909192528)|(v66^int32(841822262)) != 0 {
		goto L21
	} else {
		goto L27
	}
L27:
	;
	v261 = int32(18531600)
	goto L22
L28:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4)))
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 1))))
	if v85^int32(959524176)|(v88^int32(50)) == int32(0) {
		v261 = int32(18531616)
		goto L22
	} else {
		goto L29
	}
L29:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4)))
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 1))))
	if v96^int32(842149200)|(v99^int32(52)) == int32(0) {
		v261 = int32(18531632)
		goto L22
	} else {
		goto L30
	}
L30:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4)))
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 1))))
	if v107^int32(892480848)|(v110^int32(54)) == int32(0) {
		v261 = int32(18531648)
		goto L22
	} else {
		goto L31
	}
L31:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4)))
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 1))))
	if v118^int32(942878032)|(v121^int32(52)) == int32(0) {
		v261 = int32(18531664)
		goto L22
	} else {
		goto L32
	}
L32:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4)))
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 1))))
	if v129^int32(842345808)|(v132^int32(49)) == int32(0) {
		v261 = int32(18531680)
		goto L22
	} else {
		goto L33
	}
L33:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4)))
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 1))))
	if v140^int32(909192523)|(v143^int32(48)) == int32(0) {
		v261 = int32(18531696)
		goto L22
	} else {
		goto L34
	}
L34:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4)))
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 1))))
	if v151^int32(959524171)|(v154^int32(50)) == int32(0) {
		v261 = int32(18531712)
		goto L22
	} else {
		goto L35
	}
L35:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4)))
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 1))))
	if v162^int32(842149195)|(v165^int32(52)) == int32(0) {
		v261 = int32(18531728)
		goto L22
	} else {
		goto L36
	}
L36:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4)))
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 1))))
	if v173^int32(892480843)|(v176^int32(54)) == int32(0) {
		v261 = int32(18531744)
		goto L22
	} else {
		goto L37
	}
L37:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4)))
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 1))))
	if v184^int32(892480834)|(v187^int32(54)) == int32(0) {
		v261 = int32(18531760)
		goto L22
	} else {
		goto L38
	}
L38:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4)))
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 1))))
	if v195^int32(942878018)|(v198^int32(52)) == int32(0) {
		v261 = int32(18531776)
		goto L22
	} else {
		goto L39
	}
L39:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4)))
	v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 1))))
	if v204^int32(825568578)|(v207^int32(50)) != 0 {
		goto L21
	} else {
		goto L40
	}
L40:
	;
	v261 = int32(18531792)
	goto L22
L41:
	;
	v261 = int32(18531808)
	goto L22
L42:
	;
	v239 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 8)))
	v242 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 1))))
	if v239^int64(8229264212692788595)|(v242^int64(49)) == int64(0) {
		v261 = int32(18531840)
		goto L22
	} else {
		goto L43
	}
L43:
	;
	v248 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 8)))
	v251 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 1))))
	if v248^int64(8228413199282824563)|(v251^int64(49)) != int64(0) {
		goto L21
	} else {
		goto L44
	}
L44:
	;
	v261 = int32(18531856)
	goto L22
L45:
	;
	goto L21
L46:
	;
	if v296 < int32(0) {
		v723 = v265
		goto L1
	} else {
		goto L65
	}
L47:
	;
	v296 = int32(-173)
	goto L46
L48:
	;
	goto L49
L49:
	;
	v272 = F_strcasecmp(m, int32(8819018), v267)
	mBase = m.M
	if v272 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v296 = int32(0)
	goto L46
L51:
	;
	goto L52
L52:
	;
	v277 = F_strcasecmp(m, int32(8818977), v267)
	mBase = m.M
	if v277 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v296 = int32(1)
	goto L46
L54:
	;
	goto L55
L55:
	;
	v282 = F_strcasecmp(m, int32(8818998), v267)
	mBase = m.M
	if v282 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v296 = int32(2)
	goto L46
L57:
	;
	goto L58
L58:
	;
	v287 = F_strcasecmp(m, int32(8819008), v267)
	mBase = m.M
	if v287 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v296 = int32(3)
	goto L46
L60:
	;
	goto L61
L61:
	;
	v294 = F_strcasecmp(m, int32(8819028), v267)
	mBase = m.M
	if v294 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v295 = int32(-1)
	goto L64
L63:
	;
	v295 = int32(4)
	goto L64
L64:
	;
	v296 = v295
	goto L46
L65:
	;
	if base.Ui32(v296) < base.Ui32(int32(6)) {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	if v306 == int32(0) {
		v723 = v265
		goto L1
	} else {
		goto L70
	}
L67:
	;
	v306 = v296*int32(52) + int32(18537440)
	goto L69
L68:
	;
	v306 = int32(0)
	goto L69
L69:
	;
	goto L66
L70:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 44, 4)))
	switch v309 - int32(2131000840) {
	case 0:
		goto L74
	case 1:
		goto L75
	case 2:
		v320 = int32(21)
		goto L72
	default:
		goto L76
	}
L71:
	;
	v324 = v322
	goto L20
L72:
	;
	v322 = v320
	goto L71
L73:
	;
	v320 = int32(0)
	goto L72
L74:
	;
	v322 = int32(25)
	goto L71
L75:
	;
	v322 = int32(24)
	goto L71
L76:
	;
	if v309 != int32(1229554967) {
		goto L73
	} else {
		goto L77
	}
L77:
	;
	v322 = int32(23)
	goto L71
L78:
	;
	if v324 == int32(0) {
		v723 = v326
		goto L1
	} else {
		goto L79
	}
L79:
	;
	v337 = v37 & int32(255)
	if v337 != 0 {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	v397 = v33 + int32(1)
	v402 = v397
	v407 = v397
	v409 = v393
	goto L10
L81:
	;
	v342 = v17
	v346 = v337
	goto L84
L82:
	;
	goto L83
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v337<<(uint(int32(2))%32))), 0, 4))) = v324
	v393 = v37 + int32(1)
	goto L80
L84:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 4)))
	if v352 == v324 {
		v393 = v37
		goto L80
	} else {
		goto L86
	}
L85:
	;
	if base.Ui32(int32(9)) < base.Ui32(v37&int32(255)) {
		v723 = v326
		goto L1
	} else {
		goto L88
	}
L86:
	;
	v357 = v346 - int32(1)
	if v357 != 0 {
		v342 = v342 + int32(4)
		v346 = v357
		goto L84
	} else {
		goto L87
	}
L87:
	;
	goto L85
L88:
	;
	goto L83
L89:
	;
	goto L9
L90:
	;
	v682 = int32(-1)
	goto L4
L91:
	;
	goto L92
L92:
	;
	if l0 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v409&int32(255)) {
		goto L138
	} else {
		goto L139
	}
L94:
	;
	if l1 == int32(0) {
		goto L93
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	if l1 != 0 {
		goto L111
	} else {
		goto L112
	}
L97:
	;
	v432 = int32(-1)
	v434 = int32(0)
	goto L98
L98:
	;
	v443 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v434)), 0, 2))))
	if base.Ui32(int32(63)) < base.Ui32(v443) {
		v456 = v432
		goto L100
	} else {
		goto L101
	}
L99:
	;
	v682 = v456
	goto L4
L100:
	;
	v457 = F_wolfSSL_CTX_set_groups(m, l1, v17, v416)
	mBase = m.M
	v460 = m.ExcPending
	if v460 != 0 {
		goto L105
	} else {
		goto L106
	}
L101:
	;
	if base.Ui32(v443) <= base.Ui32(int32(31)) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v456 = v432 & base.I32_rotl(int32(-2), v443)
	goto L100
L103:
	;
	goto L104
L104:
	;
	v456 = v432 & base.I32_rotl(int32(-2), v443-int32(32))
	goto L100
L105:
	;
	return int32(0)
L106:
	;
	if v457 != int32(1) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v723 = int32(0)
	goto L1
L108:
	;
	goto L109
L109:
	;
	v465 = v434 + int32(4)
	if v416<<(uint(int32(2))%32) != v465 {
		v432 = v456
		v434 = v465
		goto L98
	} else {
		goto L110
	}
L110:
	;
	goto L99
L111:
	;
	v475 = int32(-1)
	v477 = int32(0)
	goto L114
L112:
	;
	goto L113
L113:
	;
	v520 = int32(-1)
	v522 = int32(0)
	goto L126
L114:
	;
	v486 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v477)), 0, 2))))
	if base.Ui32(int32(63)) < base.Ui32(v486) {
		v499 = v475
		goto L116
	} else {
		goto L117
	}
L115:
	;
	v698 = v499
	goto L3
L116:
	;
	v500 = int32(0)
	v501 = F_wolfSSL_set_groups(m, l0, v17, v416)
	mBase = m.M
	v502 = m.ExcPending
	if v502 != 0 {
		goto L105
	} else {
		goto L121
	}
L117:
	;
	if base.Ui32(int32(32)) <= base.Ui32(v486) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v499 = v475 & base.I32_rotl(int32(-2), v486-int32(32))
	goto L116
L119:
	;
	goto L120
L120:
	;
	v499 = v475 & base.I32_rotl(int32(-2), v486)
	goto L116
L121:
	;
	if v501 != int32(1) {
		v723 = v500
		goto L1
	} else {
		goto L122
	}
L122:
	;
	v505 = F_wolfSSL_CTX_set_groups(m, l1, v17, v416)
	mBase = m.M
	v506 = m.ExcPending
	if v506 != 0 {
		goto L105
	} else {
		goto L123
	}
L123:
	;
	if v505 != int32(1) {
		v723 = v500
		goto L1
	} else {
		goto L124
	}
L124:
	;
	v510 = v477 + int32(4)
	if v416<<(uint(int32(2))%32) != v510 {
		v475 = v499
		v477 = v510
		goto L114
	} else {
		goto L125
	}
L125:
	;
	goto L115
L126:
	;
	v531 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v522)), 0, 2))))
	if base.Ui32(int32(63)) < base.Ui32(v531) {
		v544 = v520
		goto L128
	} else {
		goto L129
	}
L127:
	;
	v698 = v544
	goto L3
L128:
	;
	v545 = F_wolfSSL_set_groups(m, l0, v17, v416)
	mBase = m.M
	v546 = m.ExcPending
	if v546 != 0 {
		goto L105
	} else {
		goto L133
	}
L129:
	;
	if base.Ui32(v531) <= base.Ui32(int32(31)) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v544 = v520 & base.I32_rotl(int32(-2), v531)
	goto L128
L131:
	;
	goto L132
L132:
	;
	v544 = v520 & base.I32_rotl(int32(-2), v531-int32(32))
	goto L128
L133:
	;
	if v545 != int32(1) {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v723 = int32(0)
	goto L1
L135:
	;
	goto L136
L136:
	;
	v551 = v522 + int32(4)
	if v416<<(uint(int32(2))%32) != v551 {
		v520 = v544
		v522 = v551
		goto L126
	} else {
		goto L137
	}
L137:
	;
	goto L127
L138:
	;
	v561 = v416 & int32(252)
	v566 = v17
	v568 = v561
	v574, v574__h = 0xffffffffffffffff, 0xffffffffffffffff
	goto L141
L139:
	;
	v632 = int32(-1)
	v635 = int32(0)
	goto L140
L140:
	;
	v650 = v632
	v652 = v416 - v635
	v654 = v17 + v635<<(uint(int32(2))%32)
	goto L145
L141:
	;
	v576 = int32(0)
	v582 = int32(1)
	v579, v579__h, v589, v589__h = base.Simd_p_fx509(m, v566, 0xffff0000ffff, 0xffff0000ffff, 0xffffffe0ffffffe0, 0xffffffe0ffffffe0, 0xffe00000ffe0, 0xffe00000ffe0, 0x0, 0x0)
	v601 = int32(2)
	v607 = int32(3)
	__sv4, __sv4__h = base.Simd_p_i32x4_splat(v582 << (uint(base.Simd_p_i32x4_extract_lane(v589, v589__h, v576)) % 32))
	__sv3, __sv3__h = base.Simd_p_i32x4_replace_lane(__sv4, __sv4__h, v582, v582<<(uint(base.Simd_p_i32x4_extract_lane(v589, v589__h, v582))%32))
	__sv2, __sv2__h = base.Simd_p_i32x4_replace_lane(__sv3, __sv3__h, v601, v582<<(uint(base.Simd_p_i32x4_extract_lane(v589, v589__h, v601))%32))
	__sv1, __sv1__h = base.Simd_p_i32x4_replace_lane(__sv2, __sv2__h, v607, v582<<(uint(base.Simd_p_i32x4_extract_lane(v589, v589__h, v607))%32))
	v614, v614__h = base.Simd_p_fx510(m, v574, v574__h, v579, v579__h, 0x4000000040, 0x4000000040, __sv1, __sv1__h)
	v618 = v568 - int32(4)
	if v618 != 0 {
		v566 = v566 + int32(16)
		v568 = v618
		v574, v574__h = v614, v614__h
		goto L141
	} else {
		goto L143
	}
L142:
	;
	v621, v621__h = base.Simd_p_fx511(m, v614, v614__h, v589, v589__h)
	__sv5, __sv5__h = base.Simd_p_fx512(m, v621, v621__h)
	v626 = base.Simd_p_i32x4_extract_lane(__sv5, __sv5__h, int32(0))
	if v561 == v416 {
		v682 = v626
		goto L4
	} else {
		goto L144
	}
L143:
	;
	goto L142
L144:
	;
	v632 = v626
	v635 = v561
	goto L140
L145:
	;
	v660 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 0, 2))))
	if base.Ui32(int32(63)) < base.Ui32(v660) {
		v673 = v650
		goto L147
	} else {
		goto L148
	}
L146:
	;
	v682 = v673
	goto L4
L147:
	;
	v677 = v652 - int32(1)
	if v677 != 0 {
		v650 = v673
		v652 = v677
		v654 = v654 + int32(4)
		goto L145
	} else {
		goto L152
	}
L148:
	;
	if base.Ui32(v660) <= base.Ui32(int32(31)) {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v673 = v650 & base.I32_rotl(int32(-2), v660)
	goto L147
L150:
	;
	goto L151
L151:
	;
	v673 = v650 & base.I32_rotl(int32(-2), v660-int32(32))
	goto L147
L152:
	;
	goto L146
L153:
	;
	v698 = v682
	goto L3
L154:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 4))) = v682
	v723 = v710
	goto L1
}
func F_set_stmt_error(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = l1
	if base.Ui32(int32(62)) <= base.Ui32(l1-int32(2000)) {
		v16 = int32(18550560)
	} else {
		v16 = l1<<(uint(int32(2))%32) + int32(18542560)
	}
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v18 = F___stpcpy(m, l0+int32(184), v17)
	mBase = m.M
	v21 = F___stpcpy(m, l0+int32(696), l2)
	mBase = m.M
	return
}
func F_setlocale(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int64
	_ = v38
	var v41 int64
	_ = v41
	var v44 int64
	_ = v44
	var v56 int32
	_ = v56
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v160 int32
	_ = v160
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v198 int32
	_ = v198
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v302 int32
	_ = v302
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v338 int32
	_ = v338
	var v347 int32
	_ = v347
	var v352 int32
	_ = v352
	var v359 int32
	_ = v359
	var v364 int32
	_ = v364
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v376 int32
	_ = v376
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v429 int32
	_ = v429
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v442 int32
	_ = v442
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v456 int32
	_ = v456
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v478 int32
	_ = v478
	var v487 int32
	_ = v487
	var v492 int32
	_ = v492
	var v499 int32
	_ = v499
	var v504 int32
	_ = v504
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v516 int32
	_ = v516
	var v524 int32
	_ = v524
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v543 int32
	_ = v543
	var v546 int32
	_ = v546
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v556 int32
	_ = v556
	var v560 int32
	_ = v560
	var v569 int32
	_ = v569
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v582 int32
	_ = v582
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v596 int32
	_ = v596
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v618 int32
	_ = v618
	var v627 int32
	_ = v627
	var v632 int32
	_ = v632
	var v639 int32
	_ = v639
	var v644 int32
	_ = v644
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v656 int32
	_ = v656
	var v664 int32
	_ = v664
	var v668 int32
	_ = v668
	var v671 int32
	_ = v671
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v683 int32
	_ = v683
	var v686 int32
	_ = v686
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v696 int32
	_ = v696
	var v700 int32
	_ = v700
	var v709 int32
	_ = v709
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v722 int32
	_ = v722
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v736 int32
	_ = v736
	var v740 int32
	_ = v740
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v758 int32
	_ = v758
	var v767 int32
	_ = v767
	var v772 int32
	_ = v772
	var v779 int32
	_ = v779
	var v784 int32
	_ = v784
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v796 int32
	_ = v796
	var v804 int32
	_ = v804
	var v808 int32
	_ = v808
	var v811 int32
	_ = v811
	var v817 int32
	_ = v817
	var v819 int32
	_ = v819
	var v823 int32
	_ = v823
	var v826 int32
	_ = v826
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v836 int32
	_ = v836
	var v840 int32
	_ = v840
	var v849 int32
	_ = v849
	var v853 int32
	_ = v853
	var v854 int32
	_ = v854
	var v862 int32
	_ = v862
	var v870 int32
	_ = v870
	var v871 int32
	_ = v871
	var v876 int32
	_ = v876
	var v879 int32
	_ = v879
	var v880 int32
	_ = v880
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v901 int32
	_ = v901
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v909 int32
	_ = v909
	var v912 int32
	_ = v912
	var v916 int32
	_ = v916
	var v917 int32
	_ = v917
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v923 int32
	_ = v923
	var v927 int32
	_ = v927
	var v928 int32
	_ = v928
	var v930 int32
	_ = v930
	var v931 int32
	_ = v931
	var v934 int32
	_ = v934
	var v938 int32
	_ = v938
	var v939 int32
	_ = v939
	var v941 int32
	_ = v941
	var v942 int32
	_ = v942
	var v945 int32
	_ = v945
	var v949 int32
	_ = v949
	var v950 int32
	_ = v950
	var v952 int32
	_ = v952
	var v953 int32
	_ = v953
	var v956 int32
	_ = v956
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v964 int32
	_ = v964
	var v966 int32
	_ = v966
	var v968 int32
	_ = v968
	var v973 int32
	_ = v973
	var v977 int32
	_ = v977
	var v990 int32
	_ = v990
	var v1000 int32
	_ = v1000
	var v1001 int32
	_ = v1001
	var v1002 int32
	_ = v1002
	var v1005 int32
	_ = v1005
	var v1007 int32
	_ = v1007
	var v1012 int32
	_ = v1012
	var v1016 int32
	_ = v1016
	var v1029 int32
	_ = v1029
	var v1030 int32
	_ = v1030
	var v1031 int32
	_ = v1031
	var v1033 int32
	_ = v1033
	var v1038 int32
	_ = v1038
	var v1042 int32
	_ = v1042
	var v1053 int32
	_ = v1053
	var v1060 int32
	_ = v1060
	var v1062 int32
	_ = v1062
	var v1067 int32
	_ = v1067
	var v1071 int32
	_ = v1071
	var v1083 int32
	_ = v1083
	v3 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	if base.Ui32(int32(6)) < base.Ui32(l0) {
		v1083 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v13 + int32(32)
	return v1083
L2:
	;
	F___lock(m, int32(18919124))
	mBase = m.M
	if l0 == int32(6) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v1060 = int32(18919124)
	v1062 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919124, 0, 4)))
	if int32(0) <= v1062 {
		goto L372
	} else {
		goto L373
	}
L4:
	;
	if l1 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	goto L6
L6:
	;
	if l1 != 0 {
		goto L347
	} else {
		goto L348
	}
L7:
	;
	if v895 != 0 {
		goto L297
	} else {
		goto L298
	}
L8:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772188, 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772184, 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772180, 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772176, 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772172, 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772168, 0, 4)))
	v895 = v34
	v896 = v24
	v898 = v32
	v899 = v26
	v900 = v28
	v901 = v30
	goto L7
L9:
	;
	goto L10
L10:
	;
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15897824, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(16))), 0, 8))) = v38
	v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15897816, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v41
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15897808, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = v44
	goto L15
L11:
	;
	v169 = v168 - l1
	if v169 <= int32(23) {
		goto L48
	} else {
		goto L49
	}
L12:
	;
	v168 = v160
	goto L11
L13:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v109 = int32(-2139062144)
	if (int32(16843008)-v106|v106)&v109 != v109 {
		v138 = v102
		goto L38
	} else {
		goto L39
	}
L14:
	;
	v65 = l1 + int32(1)
	if v65&int32(3) == int32(0) {
		goto L23
	} else {
		goto L24
	}
L15:
	;
	if l1&int32(3) == int32(0) {
		v102 = l1
		goto L13
	} else {
		goto L18
	}
L18:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v56 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v168 = l1
	goto L11
L20:
	;
	goto L21
L21:
	;
	if v56 != int32(59) {
		goto L14
	} else {
		goto L22
	}
L22:
	;
	v168 = l1
	goto L11
L23:
	;
	v102 = v65
	goto L13
L24:
	;
	goto L25
L25:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
	if v70 == int32(0) {
		v160 = v65
		goto L12
	} else {
		goto L26
	}
L26:
	;
	if v70 == int32(59) {
		v160 = v65
		goto L12
	} else {
		goto L27
	}
L27:
	;
	v77 = l1 + int32(2)
	if v77&int32(3) == int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v102 = v77
	goto L13
L29:
	;
	goto L30
L30:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
	if v82 == int32(0) {
		v160 = v77
		goto L12
	} else {
		goto L31
	}
L31:
	;
	if v82 == int32(59) {
		v160 = v77
		goto L12
	} else {
		goto L32
	}
L32:
	;
	v88 = int32(3)
	v89 = l1 + v88
	if v89&v88 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v102 = v89
	goto L13
L34:
	;
	goto L35
L35:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))))
	if v94 == int32(0) {
		v160 = v89
		goto L12
	} else {
		goto L36
	}
L36:
	;
	if v94 == int32(59) {
		v160 = v89
		goto L12
	} else {
		goto L37
	}
L37:
	;
	v102 = l1 + int32(4)
	goto L13
L38:
	;
	v147 = v138 - int32(1)
	goto L44
L39:
	;
	v115 = v102
	v117 = v106
	goto L40
L40:
	;
	v121 = v117 ^ int32(993737531)
	v124 = int32(-2139062144)
	if (int32(16843008)-v121|v121)&v124 != v124 {
		v138 = v115
		goto L38
	} else {
		goto L42
	}
L41:
	;
	v138 = v130
	goto L38
L42:
	;
	v130 = v115 + int32(4)
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v134 = int32(-2139062144)
	if (int32(16843008)-v131|v131)&v134 == v134 {
		v115 = v130
		v117 = v131
		goto L40
	} else {
		goto L43
	}
L43:
	;
	goto L41
L44:
	;
	v151 = v147 + int32(1)
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))))
	if v152 == int32(0) {
		v160 = v151
		goto L12
	} else {
		goto L46
	}
L45:
	;
	v160 = v151
	goto L12
L46:
	;
	if v152 != int32(59) {
		v147 = v151
		goto L44
	} else {
		goto L47
	}
L47:
	;
	goto L45
L48:
	;
	if v169 != 0 {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	v180 = l1
	goto L50
L50:
	;
	v182 = F___get_locale(m, int32(0), v13)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L57
	} else {
		goto L58
	}
L51:
	;
	base.MemoryCopy(m, v13, l1, v169)
	goto L53
L52:
	;
	goto L53
L53:
	;
	v174 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169+v13)), 0, 1))) = uint8(v174)
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))))
	if v178 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v179 = v168 + int32(1)
	goto L56
L55:
	;
	v179 = l1
	goto L56
L56:
	;
	v180 = v179
	goto L50
L57:
	;
	return int32(0)
L58:
	;
	if v182 == int32(-1) {
		goto L3
	} else {
		goto L59
	}
L59:
	;
	goto L64
L60:
	;
	v311 = v310 - v180
	if v311 <= int32(23) {
		goto L97
	} else {
		goto L98
	}
L61:
	;
	v310 = v302
	goto L60
L62:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4)))
	v251 = int32(-2139062144)
	if (int32(16843008)-v248|v248)&v251 != v251 {
		v280 = v244
		goto L87
	} else {
		goto L88
	}
L63:
	;
	v207 = v180 + int32(1)
	if v207&int32(3) == int32(0) {
		goto L72
	} else {
		goto L73
	}
L64:
	;
	if v180&int32(3) == int32(0) {
		v244 = v180
		goto L62
	} else {
		goto L67
	}
L67:
	;
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))))
	if v198 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v310 = v180
	goto L60
L69:
	;
	goto L70
L70:
	;
	if v198 != int32(59) {
		goto L63
	} else {
		goto L71
	}
L71:
	;
	v310 = v180
	goto L60
L72:
	;
	v244 = v207
	goto L62
L73:
	;
	goto L74
L74:
	;
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 1))))
	if v212 == int32(0) {
		v302 = v207
		goto L61
	} else {
		goto L75
	}
L75:
	;
	if v212 == int32(59) {
		v302 = v207
		goto L61
	} else {
		goto L76
	}
L76:
	;
	v219 = v180 + int32(2)
	if v219&int32(3) == int32(0) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v244 = v219
	goto L62
L78:
	;
	goto L79
L79:
	;
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	if v224 == int32(0) {
		v302 = v219
		goto L61
	} else {
		goto L80
	}
L80:
	;
	if v224 == int32(59) {
		v302 = v219
		goto L61
	} else {
		goto L81
	}
L81:
	;
	v230 = int32(3)
	v231 = v180 + v230
	if v231&v230 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v244 = v231
	goto L62
L83:
	;
	goto L84
L84:
	;
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))))
	if v236 == int32(0) {
		v302 = v231
		goto L61
	} else {
		goto L85
	}
L85:
	;
	if v236 == int32(59) {
		v302 = v231
		goto L61
	} else {
		goto L86
	}
L86:
	;
	v244 = v180 + int32(4)
	goto L62
L87:
	;
	v289 = v280 - int32(1)
	goto L93
L88:
	;
	v257 = v244
	v259 = v248
	goto L89
L89:
	;
	v263 = v259 ^ int32(993737531)
	v266 = int32(-2139062144)
	if (int32(16843008)-v263|v263)&v266 != v266 {
		v280 = v257
		goto L87
	} else {
		goto L91
	}
L90:
	;
	v280 = v272
	goto L87
L91:
	;
	v272 = v257 + int32(4)
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4)))
	v276 = int32(-2139062144)
	if (int32(16843008)-v273|v273)&v276 == v276 {
		v257 = v272
		v259 = v273
		goto L89
	} else {
		goto L92
	}
L92:
	;
	goto L90
L93:
	;
	v293 = v289 + int32(1)
	v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 1))))
	if v294 == int32(0) {
		v302 = v293
		goto L61
	} else {
		goto L95
	}
L94:
	;
	v302 = v293
	goto L61
L95:
	;
	if v294 != int32(59) {
		v289 = v293
		goto L93
	} else {
		goto L96
	}
L96:
	;
	goto L94
L97:
	;
	if v311 != 0 {
		goto L100
	} else {
		goto L101
	}
L98:
	;
	v322 = v180
	goto L99
L99:
	;
	v324 = F___get_locale(m, int32(1), v13)
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L57
	} else {
		goto L106
	}
L100:
	;
	base.MemoryCopy(m, v13, v180, v311)
	goto L102
L101:
	;
	goto L102
L102:
	;
	v316 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v311)), 0, 1))) = uint8(v316)
	v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 1))))
	if v320 != 0 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v321 = v310 + int32(1)
	goto L105
L104:
	;
	v321 = v180
	goto L105
L105:
	;
	v322 = v321
	goto L99
L106:
	;
	if v324 == int32(-1) {
		goto L3
	} else {
		goto L107
	}
L107:
	;
	goto L112
L108:
	;
	v451 = v450 - v322
	if v451 <= int32(23) {
		goto L145
	} else {
		goto L146
	}
L109:
	;
	v450 = v442
	goto L108
L110:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4)))
	v391 = int32(-2139062144)
	if (int32(16843008)-v388|v388)&v391 != v391 {
		v420 = v384
		goto L135
	} else {
		goto L136
	}
L111:
	;
	v347 = v322 + int32(1)
	if v347&int32(3) == int32(0) {
		goto L120
	} else {
		goto L121
	}
L112:
	;
	if v322&int32(3) == int32(0) {
		v384 = v322
		goto L110
	} else {
		goto L115
	}
L115:
	;
	v338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 1))))
	if v338 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v450 = v322
	goto L108
L117:
	;
	goto L118
L118:
	;
	if v338 != int32(59) {
		goto L111
	} else {
		goto L119
	}
L119:
	;
	v450 = v322
	goto L108
L120:
	;
	v384 = v347
	goto L110
L121:
	;
	goto L122
L122:
	;
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 1))))
	if v352 == int32(0) {
		v442 = v347
		goto L109
	} else {
		goto L123
	}
L123:
	;
	if v352 == int32(59) {
		v442 = v347
		goto L109
	} else {
		goto L124
	}
L124:
	;
	v359 = v322 + int32(2)
	if v359&int32(3) == int32(0) {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v384 = v359
	goto L110
L126:
	;
	goto L127
L127:
	;
	v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 1))))
	if v364 == int32(0) {
		v442 = v359
		goto L109
	} else {
		goto L128
	}
L128:
	;
	if v364 == int32(59) {
		v442 = v359
		goto L109
	} else {
		goto L129
	}
L129:
	;
	v370 = int32(3)
	v371 = v322 + v370
	if v371&v370 == int32(0) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v384 = v371
	goto L110
L131:
	;
	goto L132
L132:
	;
	v376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 1))))
	if v376 == int32(0) {
		v442 = v371
		goto L109
	} else {
		goto L133
	}
L133:
	;
	if v376 == int32(59) {
		v442 = v371
		goto L109
	} else {
		goto L134
	}
L134:
	;
	v384 = v322 + int32(4)
	goto L110
L135:
	;
	v429 = v420 - int32(1)
	goto L141
L136:
	;
	v397 = v384
	v399 = v388
	goto L137
L137:
	;
	v403 = v399 ^ int32(993737531)
	v406 = int32(-2139062144)
	if (int32(16843008)-v403|v403)&v406 != v406 {
		v420 = v397
		goto L135
	} else {
		goto L139
	}
L138:
	;
	v420 = v412
	goto L135
L139:
	;
	v412 = v397 + int32(4)
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4)))
	v416 = int32(-2139062144)
	if (int32(16843008)-v413|v413)&v416 == v416 {
		v397 = v412
		v399 = v413
		goto L137
	} else {
		goto L140
	}
L140:
	;
	goto L138
L141:
	;
	v433 = v429 + int32(1)
	v434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 1))))
	if v434 == int32(0) {
		v442 = v433
		goto L109
	} else {
		goto L143
	}
L142:
	;
	v442 = v433
	goto L109
L143:
	;
	if v434 != int32(59) {
		v429 = v433
		goto L141
	} else {
		goto L144
	}
L144:
	;
	goto L142
L145:
	;
	if v451 != 0 {
		goto L148
	} else {
		goto L149
	}
L146:
	;
	v462 = v322
	goto L147
L147:
	;
	v464 = F___get_locale(m, int32(2), v13)
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L57
	} else {
		goto L154
	}
L148:
	;
	base.MemoryCopy(m, v13, v322, v451)
	goto L150
L149:
	;
	goto L150
L150:
	;
	v456 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v451)), 0, 1))) = uint8(v456)
	v460 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 1))))
	if v460 != 0 {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v461 = v450 + int32(1)
	goto L153
L152:
	;
	v461 = v322
	goto L153
L153:
	;
	v462 = v461
	goto L147
L154:
	;
	if v464 == int32(-1) {
		goto L3
	} else {
		goto L155
	}
L155:
	;
	goto L160
L156:
	;
	v591 = v590 - v462
	if v591 <= int32(23) {
		goto L193
	} else {
		goto L194
	}
L157:
	;
	v590 = v582
	goto L156
L158:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 0, 4)))
	v531 = int32(-2139062144)
	if (int32(16843008)-v528|v528)&v531 != v531 {
		v560 = v524
		goto L183
	} else {
		goto L184
	}
L159:
	;
	v487 = v462 + int32(1)
	if v487&int32(3) == int32(0) {
		goto L168
	} else {
		goto L169
	}
L160:
	;
	if v462&int32(3) == int32(0) {
		v524 = v462
		goto L158
	} else {
		goto L163
	}
L163:
	;
	v478 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 1))))
	if v478 == int32(0) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v590 = v462
	goto L156
L165:
	;
	goto L166
L166:
	;
	if v478 != int32(59) {
		goto L159
	} else {
		goto L167
	}
L167:
	;
	v590 = v462
	goto L156
L168:
	;
	v524 = v487
	goto L158
L169:
	;
	goto L170
L170:
	;
	v492 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 1))))
	if v492 == int32(0) {
		v582 = v487
		goto L157
	} else {
		goto L171
	}
L171:
	;
	if v492 == int32(59) {
		v582 = v487
		goto L157
	} else {
		goto L172
	}
L172:
	;
	v499 = v462 + int32(2)
	if v499&int32(3) == int32(0) {
		goto L173
	} else {
		goto L174
	}
L173:
	;
	v524 = v499
	goto L158
L174:
	;
	goto L175
L175:
	;
	v504 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 0, 1))))
	if v504 == int32(0) {
		v582 = v499
		goto L157
	} else {
		goto L176
	}
L176:
	;
	if v504 == int32(59) {
		v582 = v499
		goto L157
	} else {
		goto L177
	}
L177:
	;
	v510 = int32(3)
	v511 = v462 + v510
	if v511&v510 == int32(0) {
		goto L178
	} else {
		goto L179
	}
L178:
	;
	v524 = v511
	goto L158
L179:
	;
	goto L180
L180:
	;
	v516 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 1))))
	if v516 == int32(0) {
		v582 = v511
		goto L157
	} else {
		goto L181
	}
L181:
	;
	if v516 == int32(59) {
		v582 = v511
		goto L157
	} else {
		goto L182
	}
L182:
	;
	v524 = v462 + int32(4)
	goto L158
L183:
	;
	v569 = v560 - int32(1)
	goto L189
L184:
	;
	v537 = v524
	v539 = v528
	goto L185
L185:
	;
	v543 = v539 ^ int32(993737531)
	v546 = int32(-2139062144)
	if (int32(16843008)-v543|v543)&v546 != v546 {
		v560 = v537
		goto L183
	} else {
		goto L187
	}
L186:
	;
	v560 = v552
	goto L183
L187:
	;
	v552 = v537 + int32(4)
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 0, 4)))
	v556 = int32(-2139062144)
	if (int32(16843008)-v553|v553)&v556 == v556 {
		v537 = v552
		v539 = v553
		goto L185
	} else {
		goto L188
	}
L188:
	;
	goto L186
L189:
	;
	v573 = v569 + int32(1)
	v574 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 1))))
	if v574 == int32(0) {
		v582 = v573
		goto L157
	} else {
		goto L191
	}
L190:
	;
	v582 = v573
	goto L157
L191:
	;
	if v574 != int32(59) {
		v569 = v573
		goto L189
	} else {
		goto L192
	}
L192:
	;
	goto L190
L193:
	;
	if v591 != 0 {
		goto L196
	} else {
		goto L197
	}
L194:
	;
	v602 = v462
	goto L195
L195:
	;
	v604 = F___get_locale(m, int32(3), v13)
	mBase = m.M
	v605 = m.ExcPending
	if v605 != 0 {
		goto L57
	} else {
		goto L202
	}
L196:
	;
	base.MemoryCopy(m, v13, v462, v591)
	goto L198
L197:
	;
	goto L198
L198:
	;
	v596 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v591)), 0, 1))) = uint8(v596)
	v600 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 0, 1))))
	if v600 != 0 {
		goto L199
	} else {
		goto L200
	}
L199:
	;
	v601 = v590 + int32(1)
	goto L201
L200:
	;
	v601 = v462
	goto L201
L201:
	;
	v602 = v601
	goto L195
L202:
	;
	if v604 == int32(-1) {
		goto L3
	} else {
		goto L203
	}
L203:
	;
	goto L208
L204:
	;
	v731 = v730 - v602
	if v731 <= int32(23) {
		goto L241
	} else {
		goto L242
	}
L205:
	;
	v730 = v722
	goto L204
L206:
	;
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 0, 4)))
	v671 = int32(-2139062144)
	if (int32(16843008)-v668|v668)&v671 != v671 {
		v700 = v664
		goto L231
	} else {
		goto L232
	}
L207:
	;
	v627 = v602 + int32(1)
	if v627&int32(3) == int32(0) {
		goto L216
	} else {
		goto L217
	}
L208:
	;
	if v602&int32(3) == int32(0) {
		v664 = v602
		goto L206
	} else {
		goto L211
	}
L211:
	;
	v618 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 0, 1))))
	if v618 == int32(0) {
		goto L212
	} else {
		goto L213
	}
L212:
	;
	v730 = v602
	goto L204
L213:
	;
	goto L214
L214:
	;
	if v618 != int32(59) {
		goto L207
	} else {
		goto L215
	}
L215:
	;
	v730 = v602
	goto L204
L216:
	;
	v664 = v627
	goto L206
L217:
	;
	goto L218
L218:
	;
	v632 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v627)), 0, 1))))
	if v632 == int32(0) {
		v722 = v627
		goto L205
	} else {
		goto L219
	}
L219:
	;
	if v632 == int32(59) {
		v722 = v627
		goto L205
	} else {
		goto L220
	}
L220:
	;
	v639 = v602 + int32(2)
	if v639&int32(3) == int32(0) {
		goto L221
	} else {
		goto L222
	}
L221:
	;
	v664 = v639
	goto L206
L222:
	;
	goto L223
L223:
	;
	v644 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 0, 1))))
	if v644 == int32(0) {
		v722 = v639
		goto L205
	} else {
		goto L224
	}
L224:
	;
	if v644 == int32(59) {
		v722 = v639
		goto L205
	} else {
		goto L225
	}
L225:
	;
	v650 = int32(3)
	v651 = v602 + v650
	if v651&v650 == int32(0) {
		goto L226
	} else {
		goto L227
	}
L226:
	;
	v664 = v651
	goto L206
L227:
	;
	goto L228
L228:
	;
	v656 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 0, 1))))
	if v656 == int32(0) {
		v722 = v651
		goto L205
	} else {
		goto L229
	}
L229:
	;
	if v656 == int32(59) {
		v722 = v651
		goto L205
	} else {
		goto L230
	}
L230:
	;
	v664 = v602 + int32(4)
	goto L206
L231:
	;
	v709 = v700 - int32(1)
	goto L237
L232:
	;
	v677 = v664
	v679 = v668
	goto L233
L233:
	;
	v683 = v679 ^ int32(993737531)
	v686 = int32(-2139062144)
	if (int32(16843008)-v683|v683)&v686 != v686 {
		v700 = v677
		goto L231
	} else {
		goto L235
	}
L234:
	;
	v700 = v692
	goto L231
L235:
	;
	v692 = v677 + int32(4)
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 0, 4)))
	v696 = int32(-2139062144)
	if (int32(16843008)-v693|v693)&v696 == v696 {
		v677 = v692
		v679 = v693
		goto L233
	} else {
		goto L236
	}
L236:
	;
	goto L234
L237:
	;
	v713 = v709 + int32(1)
	v714 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 1))))
	if v714 == int32(0) {
		v722 = v713
		goto L205
	} else {
		goto L239
	}
L238:
	;
	v722 = v713
	goto L205
L239:
	;
	if v714 != int32(59) {
		v709 = v713
		goto L237
	} else {
		goto L240
	}
L240:
	;
	goto L238
L241:
	;
	if v731 != 0 {
		goto L244
	} else {
		goto L245
	}
L242:
	;
	v742 = v602
	goto L243
L243:
	;
	v744 = F___get_locale(m, int32(4), v13)
	mBase = m.M
	v745 = m.ExcPending
	if v745 != 0 {
		goto L57
	} else {
		goto L250
	}
L244:
	;
	base.MemoryCopy(m, v13, v602, v731)
	goto L246
L245:
	;
	goto L246
L246:
	;
	v736 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v731)), 0, 1))) = uint8(v736)
	v740 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 0, 1))))
	if v740 != 0 {
		goto L247
	} else {
		goto L248
	}
L247:
	;
	v741 = v730 + int32(1)
	goto L249
L248:
	;
	v741 = v602
	goto L249
L249:
	;
	v742 = v741
	goto L243
L250:
	;
	if v744 == int32(-1) {
		goto L3
	} else {
		goto L251
	}
L251:
	;
	goto L256
L252:
	;
	v871 = v870 - v742
	if v871 <= int32(23) {
		goto L289
	} else {
		goto L290
	}
L253:
	;
	v870 = v862
	goto L252
L254:
	;
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804)), 0, 4)))
	v811 = int32(-2139062144)
	if (int32(16843008)-v808|v808)&v811 != v811 {
		v840 = v804
		goto L279
	} else {
		goto L280
	}
L255:
	;
	v767 = v742 + int32(1)
	if v767&int32(3) == int32(0) {
		goto L264
	} else {
		goto L265
	}
L256:
	;
	if v742&int32(3) == int32(0) {
		v804 = v742
		goto L254
	} else {
		goto L259
	}
L259:
	;
	v758 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 0, 1))))
	if v758 == int32(0) {
		goto L260
	} else {
		goto L261
	}
L260:
	;
	v870 = v742
	goto L252
L261:
	;
	goto L262
L262:
	;
	if v758 != int32(59) {
		goto L255
	} else {
		goto L263
	}
L263:
	;
	v870 = v742
	goto L252
L264:
	;
	v804 = v767
	goto L254
L265:
	;
	goto L266
L266:
	;
	v772 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 0, 1))))
	if v772 == int32(0) {
		v862 = v767
		goto L253
	} else {
		goto L267
	}
L267:
	;
	if v772 == int32(59) {
		v862 = v767
		goto L253
	} else {
		goto L268
	}
L268:
	;
	v779 = v742 + int32(2)
	if v779&int32(3) == int32(0) {
		goto L269
	} else {
		goto L270
	}
L269:
	;
	v804 = v779
	goto L254
L270:
	;
	goto L271
L271:
	;
	v784 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 0, 1))))
	if v784 == int32(0) {
		v862 = v779
		goto L253
	} else {
		goto L272
	}
L272:
	;
	if v784 == int32(59) {
		v862 = v779
		goto L253
	} else {
		goto L273
	}
L273:
	;
	v790 = int32(3)
	v791 = v742 + v790
	if v791&v790 == int32(0) {
		goto L274
	} else {
		goto L275
	}
L274:
	;
	v804 = v791
	goto L254
L275:
	;
	goto L276
L276:
	;
	v796 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 0, 1))))
	if v796 == int32(0) {
		v862 = v791
		goto L253
	} else {
		goto L277
	}
L277:
	;
	if v796 == int32(59) {
		v862 = v791
		goto L253
	} else {
		goto L278
	}
L278:
	;
	v804 = v742 + int32(4)
	goto L254
L279:
	;
	v849 = v840 - int32(1)
	goto L285
L280:
	;
	v817 = v804
	v819 = v808
	goto L281
L281:
	;
	v823 = v819 ^ int32(993737531)
	v826 = int32(-2139062144)
	if (int32(16843008)-v823|v823)&v826 != v826 {
		v840 = v817
		goto L279
	} else {
		goto L283
	}
L282:
	;
	v840 = v832
	goto L279
L283:
	;
	v832 = v817 + int32(4)
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 0, 4)))
	v836 = int32(-2139062144)
	if (int32(16843008)-v833|v833)&v836 == v836 {
		v817 = v832
		v819 = v833
		goto L281
	} else {
		goto L284
	}
L284:
	;
	goto L282
L285:
	;
	v853 = v849 + int32(1)
	v854 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 0, 1))))
	if v854 == int32(0) {
		v862 = v853
		goto L253
	} else {
		goto L287
	}
L286:
	;
	v862 = v853
	goto L253
L287:
	;
	if v854 != int32(59) {
		v849 = v853
		goto L285
	} else {
		goto L288
	}
L288:
	;
	goto L286
L289:
	;
	if v871 != 0 {
		goto L292
	} else {
		goto L293
	}
L290:
	;
	goto L291
L291:
	;
	v879 = F___get_locale(m, int32(5), v13)
	mBase = m.M
	v880 = m.ExcPending
	if v880 != 0 {
		goto L57
	} else {
		goto L295
	}
L292:
	;
	base.MemoryCopy(m, v13, v742, v871)
	goto L294
L293:
	;
	goto L294
L294:
	;
	v876 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871+v13)), 0, 1))) = uint8(v876)
	goto L291
L295:
	;
	if v879 == int32(-1) {
		goto L3
	} else {
		goto L296
	}
L296:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772188, 0, 4))) = v879
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772184, 0, 4))) = v744
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772180, 0, 4))) = v604
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772176, 0, 4))) = v464
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772172, 0, 4))) = v324
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772168, 0, 4))) = v182
	v895 = v182
	v896 = v879
	v898 = v324
	v899 = v744
	v900 = v604
	v901 = v464
	goto L7
L297:
	;
	v905 = v895 + int32(8)
	goto L299
L298:
	;
	v905 = int32(8796641)
	goto L299
L299:
	;
	v906 = F_strlen(m, v905)
	mBase = m.M
	if v906 != 0 {
		goto L300
	} else {
		goto L301
	}
L300:
	;
	base.MemoryCopy(m, int32(18919136), v905, v906)
	goto L302
L301:
	;
	goto L302
L302:
	;
	v909 = int32(59)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 18919136, 1))) = uint8(v909)
	v912 = v906 + int32(18919137)
	if v898 != 0 {
		goto L303
	} else {
		goto L304
	}
L303:
	;
	v916 = v898 + int32(8)
	goto L305
L304:
	;
	v916 = int32(8796641)
	goto L305
L305:
	;
	v917 = F_strlen(m, v916)
	mBase = m.M
	if v917 != 0 {
		goto L306
	} else {
		goto L307
	}
L306:
	;
	base.MemoryCopy(m, v912, v916, v917)
	goto L308
L307:
	;
	goto L308
L308:
	;
	v919 = v912 + v917
	v920 = int32(59)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v919)), 0, 1))) = uint8(v920)
	v923 = v919 + int32(1)
	if v901 != 0 {
		goto L309
	} else {
		goto L310
	}
L309:
	;
	v927 = v901 + int32(8)
	goto L311
L310:
	;
	v927 = int32(8796641)
	goto L311
L311:
	;
	v928 = F_strlen(m, v927)
	mBase = m.M
	if v928 != 0 {
		goto L312
	} else {
		goto L313
	}
L312:
	;
	base.MemoryCopy(m, v923, v927, v928)
	goto L314
L313:
	;
	goto L314
L314:
	;
	v930 = v923 + v928
	v931 = int32(59)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v930)), 0, 1))) = uint8(v931)
	v934 = v930 + int32(1)
	if v900 != 0 {
		goto L315
	} else {
		goto L316
	}
L315:
	;
	v938 = v900 + int32(8)
	goto L317
L316:
	;
	v938 = int32(8796641)
	goto L317
L317:
	;
	v939 = F_strlen(m, v938)
	mBase = m.M
	if v939 != 0 {
		goto L318
	} else {
		goto L319
	}
L318:
	;
	base.MemoryCopy(m, v934, v938, v939)
	goto L320
L319:
	;
	goto L320
L320:
	;
	v941 = v934 + v939
	v942 = int32(59)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v941)), 0, 1))) = uint8(v942)
	v945 = v941 + int32(1)
	if v899 != 0 {
		goto L321
	} else {
		goto L322
	}
L321:
	;
	v949 = v899 + int32(8)
	goto L323
L322:
	;
	v949 = int32(8796641)
	goto L323
L323:
	;
	v950 = F_strlen(m, v949)
	mBase = m.M
	if v950 != 0 {
		goto L324
	} else {
		goto L325
	}
L324:
	;
	base.MemoryCopy(m, v945, v949, v950)
	goto L326
L325:
	;
	goto L326
L326:
	;
	v952 = v945 + v950
	v953 = int32(59)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v952)), 0, 1))) = uint8(v953)
	v956 = v952 + int32(1)
	if v896 != 0 {
		goto L327
	} else {
		goto L328
	}
L327:
	;
	v960 = v896 + int32(8)
	goto L329
L328:
	;
	v960 = int32(8796641)
	goto L329
L329:
	;
	v961 = F_strlen(m, v960)
	mBase = m.M
	if v961 != 0 {
		goto L330
	} else {
		goto L331
	}
L330:
	;
	base.MemoryCopy(m, v956, v960, v961)
	goto L332
L331:
	;
	goto L332
L332:
	;
	v964 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v956+v961)), 0, 1))) = uint8(v964)
	v966 = int32(18919124)
	v968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919124, 0, 4)))
	if v964 <= v968 {
		goto L334
	} else {
		goto L335
	}
L333:
	;
	if v895 == v898 {
		goto L340
	} else {
		goto L341
	}
L334:
	;
	goto L333
L335:
	;
	goto L336
L336:
	;
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919124, 0, 4)))
	v977 = base.AtomicRmwCmpxchg32(m, v966, int32(0), v973, v973+int32(2147483647))
	if v973 != v977 {
		goto L336
	} else {
		goto L338
	}
L337:
	;
	if v973 == int32(-2147483647) {
		goto L334
	} else {
		goto L339
	}
L338:
	;
	goto L337
L339:
	;
	F___wasilibc_futex_wake_wasix(m, v966, int32(1))
	mBase = m.M
	goto L334
L340:
	;
	v990 = int32(2)
	goto L342
L341:
	;
	v990 = int32(1)
	goto L342
L342:
	;
	if base.B2i32(v895 == v901)+v990+base.B2i32(v895 == v900)+base.B2i32(v895 == v899)+base.B2i32(v895 == v896) != int32(6) {
		goto L343
	} else {
		goto L344
	}
L343:
	;
	v1000 = int32(18919136)
	goto L345
L344:
	;
	v1000 = v960
	goto L345
L345:
	;
	v1083 = v1000
	goto L1
L346:
	;
	v1031 = int32(18919124)
	v1033 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919124, 0, 4)))
	if int32(0) <= v1033 {
		goto L362
	} else {
		goto L363
	}
L347:
	;
	v1001 = F___get_locale(m, l0, l1)
	mBase = m.M
	v1002 = m.ExcPending
	if v1002 != 0 {
		goto L57
	} else {
		goto L350
	}
L348:
	;
	goto L349
L349:
	;
	v1029 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0<<(uint(int32(2))%32))), 18772168, 4)))
	v1030 = v1029
	goto L346
L350:
	;
	if v1001 == int32(-1) {
		goto L351
	} else {
		goto L352
	}
L351:
	;
	v1005 = int32(18919124)
	v1007 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919124, 0, 4)))
	if int32(0) <= v1007 {
		goto L355
	} else {
		goto L356
	}
L352:
	;
	goto L353
L353:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0<<(uint(int32(2))%32))), 18772168, 4))) = v1001
	v1030 = v1001
	goto L346
L354:
	;
	v1083 = v3
	goto L1
L355:
	;
	goto L354
L356:
	;
	goto L357
L357:
	;
	v1012 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919124, 0, 4)))
	v1016 = base.AtomicRmwCmpxchg32(m, v1005, int32(0), v1012, v1012+int32(2147483647))
	if v1012 != v1016 {
		goto L357
	} else {
		goto L359
	}
L358:
	;
	if v1012 == int32(-2147483647) {
		goto L355
	} else {
		goto L360
	}
L359:
	;
	goto L358
L360:
	;
	F___wasilibc_futex_wake_wasix(m, v1005, int32(1))
	mBase = m.M
	goto L355
L361:
	;
	if v1030 != 0 {
		goto L368
	} else {
		goto L369
	}
L362:
	;
	goto L361
L363:
	;
	goto L364
L364:
	;
	v1038 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919124, 0, 4)))
	v1042 = base.AtomicRmwCmpxchg32(m, v1031, int32(0), v1038, v1038+int32(2147483647))
	if v1038 != v1042 {
		goto L364
	} else {
		goto L366
	}
L365:
	;
	if v1038 == int32(-2147483647) {
		goto L362
	} else {
		goto L367
	}
L366:
	;
	goto L365
L367:
	;
	F___wasilibc_futex_wake_wasix(m, v1031, int32(1))
	mBase = m.M
	goto L362
L368:
	;
	v1053 = v1030 + int32(8)
	goto L370
L369:
	;
	v1053 = int32(8796641)
	goto L370
L370:
	;
	v1083 = v1053
	goto L1
L371:
	;
	v1083 = int32(0)
	goto L1
L372:
	;
	goto L371
L373:
	;
	goto L374
L374:
	;
	v1067 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919124, 0, 4)))
	v1071 = base.AtomicRmwCmpxchg32(m, v1060, int32(0), v1067, v1067+int32(2147483647))
	if v1067 != v1071 {
		goto L374
	} else {
		goto L376
	}
L375:
	;
	if v1067 == int32(-2147483647) {
		goto L372
	} else {
		goto L377
	}
L376:
	;
	goto L375
L377:
	;
	F___wasilibc_futex_wake_wasix(m, v1060, int32(1))
	mBase = m.M
	goto L372
}
func F_sha512_sum(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v75 int64
	_ = v75
	var v76 int64
	_ = v76
	var v78 int64
	_ = v78
	var v80 int64
	_ = v80
	var v83 int64
	_ = v83
	var v85 int64
	_ = v85
	var v87 int64
	_ = v87
	var v89 int64
	_ = v89
	var v113 int32
	_ = v113
	var v117 int64
	_ = v117
	var v119 int32
	_ = v119
	var v122 int64
	_ = v122
	var v140 int32
	_ = v140
	var v145 int64
	_ = v145
	var v148 int64
	_ = v148
	var v159 int32
	_ = v159
	var v161 int64
	_ = v161
	var v173 int32
	_ = v173
	var v177 int64
	_ = v177
	var v178 int64
	_ = v178
	var v179 int64
	_ = v179
	var v180 int64
	_ = v180
	var v181 int64
	_ = v181
	var v182 int64
	_ = v182
	var v183 int64
	_ = v183
	var v184 int64
	_ = v184
	var v187 int64
	_ = v187
	var __phi187 int64
	_ = __phi187
	var v188 int32
	_ = v188
	var __phi188 int32
	_ = __phi188
	var v191 int64
	_ = v191
	var __phi191 int64
	_ = __phi191
	var v192 int64
	_ = v192
	var __phi192 int64
	_ = __phi192
	var v193 int64
	_ = v193
	var __phi193 int64
	_ = __phi193
	var v194 int64
	_ = v194
	var __phi194 int64
	_ = __phi194
	var v195 int64
	_ = v195
	var __phi195 int64
	_ = __phi195
	var v196 int64
	_ = v196
	var __phi196 int64
	_ = __phi196
	var v197 int64
	_ = v197
	var __phi197 int64
	_ = __phi197
	var v208 int64
	_ = v208
	var v211 int64
	_ = v211
	var v226 int64
	_ = v226
	var v240 int64
	_ = v240
	var v241 int64
	_ = v241
	var v243 int32
	_ = v243
	var v265 int64
	_ = v265
	var v267 int64
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v276 int64
	_ = v276
	var v279 int64
	_ = v279
	var v282 int64
	_ = v282
	var v285 int64
	_ = v285
	var v288 int64
	_ = v288
	var v291 int64
	_ = v291
	var v294 int64
	_ = v294
	var v297 int64
	_ = v297
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v327 int32
	_ = v327
	var v348 int64
	_ = v348
	var v349 int64
	_ = v349
	var v351 int64
	_ = v351
	var v353 int64
	_ = v353
	var v356 int64
	_ = v356
	var v358 int64
	_ = v358
	var v360 int64
	_ = v360
	var v362 int64
	_ = v362
	var v386 int32
	_ = v386
	var v390 int64
	_ = v390
	var v392 int32
	_ = v392
	var v395 int64
	_ = v395
	var v413 int32
	_ = v413
	var v418 int64
	_ = v418
	var v421 int64
	_ = v421
	var v432 int32
	_ = v432
	var v434 int64
	_ = v434
	var v446 int32
	_ = v446
	var v450 int64
	_ = v450
	var v451 int64
	_ = v451
	var v452 int64
	_ = v452
	var v453 int64
	_ = v453
	var v454 int64
	_ = v454
	var v455 int64
	_ = v455
	var v456 int64
	_ = v456
	var v457 int64
	_ = v457
	var v460 int64
	_ = v460
	var __phi460 int64
	_ = __phi460
	var v461 int32
	_ = v461
	var __phi461 int32
	_ = __phi461
	var v464 int64
	_ = v464
	var __phi464 int64
	_ = __phi464
	var v465 int64
	_ = v465
	var __phi465 int64
	_ = __phi465
	var v466 int64
	_ = v466
	var __phi466 int64
	_ = __phi466
	var v467 int64
	_ = v467
	var __phi467 int64
	_ = __phi467
	var v468 int64
	_ = v468
	var __phi468 int64
	_ = __phi468
	var v469 int64
	_ = v469
	var __phi469 int64
	_ = __phi469
	var v470 int64
	_ = v470
	var __phi470 int64
	_ = __phi470
	var v481 int64
	_ = v481
	var v484 int64
	_ = v484
	var v499 int64
	_ = v499
	var v513 int64
	_ = v513
	var v514 int64
	_ = v514
	var v516 int32
	_ = v516
	var v544 int32
	_ = v544
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v550 int64
	_ = v550
	var v554 int64
	_ = v554
	var v558 int64
	_ = v558
	var v560 int64
	_ = v560
	var v564 int64
	_ = v564
	var v568 int64
	_ = v568
	var v570 int64
	_ = v570
	var v574 int64
	_ = v574
	var v576 int64
	_ = v576
	var v580 int64
	_ = v580
	var v582 int64
	_ = v582
	var v586 int64
	_ = v586
	var v589 int32
	_ = v589
	v10 = l0 + int32(72)
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v14 = base.I32_wrap_i64(v11) & int32(127)
	v16 = int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+v14)), 0, 1))) = uint8(v16)
	v19 = v14 + int32(1)
	if base.Ui32(v14) < base.Ui32(int32(112)) {
		v267 = v11
		v268 = v19
	} else {
		v23 = v14 ^ int32(127)
		if v23 != 0 {
			base.MemoryFill(m, v19+v10, int32(0), v23)
		} else {
		}
		v47 = m.G0
		v49 = v47 - int32(640)
		m.G0 = v49
		v54 = int32(0)
		for {
			v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+v54)), 0, 8)))
			v76 = int64(56)
			v78 = int64(65280)
			v80 = int64(40)
			v83 = int64(16711680)
			v85 = int64(24)
			v87 = int64(4278190080)
			v89 = int64(8)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v49)), 0, 8))) = v75<<(uint(v76)%64) | v75&v78<<(uint(v80)%64) | (v75&v83<<(uint(v85)%64) | v75&v87<<(uint(v89)%64)) | (int64(base.Ui64(v75)>>(uint(v89)%64))&v87 | int64(base.Ui64(v75)>>(uint(v85)%64))&v83 | (int64(base.Ui64(v75)>>(uint(v80)%64))&v78 | int64(base.Ui64(v75)>>(uint(v76)%64))))
			v113 = v54 + int32(8)
			if v113 != int32(128) {
				v54 = v113
				continue
			} else {
				break
			}
			break
		}
		v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8)))
		v119 = int32(0)
		v122 = v117
		for {
			v140 = v119 + v49
			v145 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140+int32(72))), 0, 8)))
			v148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140+int32(112))), 0, 8)))
			v159 = int32(8)
			v161 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140+v159)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140+int32(128))), 0, 8))) = v145 + (base.I64_rotl(v148, int64(45)) ^ base.I64_rotl(v148, int64(3)) ^ int64(base.Ui64(v148)>>(uint(int64(6))%64))) + v122 + (base.I64_rotl(v161, int64(63)) ^ base.I64_rotl(v161, int64(56)) ^ int64(base.Ui64(v161)>>(uint(int64(7))%64)))
			v173 = v119 + v159
			if v173 != int32(512) {
				v119 = v173
				v122 = v161
				continue
			} else {
				break
			}
			break
		}
		v177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
		v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
		v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
		v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
		v181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
		v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
		v183 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
		v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
		__phi187 = v183
		__phi188 = int32(0)
		__phi191 = v180
		__phi192 = v177
		__phi193 = v182
		__phi194 = v178
		__phi195 = v184
		__phi196 = v179
		__phi197 = v181
		v187 = __phi187
		v188 = __phi188
		v191 = __phi191
		v192 = __phi192
		v193 = __phi193
		v194 = __phi194
		v195 = __phi195
		v196 = __phi196
		v197 = __phi197
		for {
			v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188+v49)), 0, 8)))
			v211 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188+int32(16518448))), 0, 8)))
			v226 = v208 + (v211 + (v192 + (base.I64_rotl(v191, int64(50)) ^ base.I64_rotl(v191, int64(46)) ^ base.I64_rotl(v191, int64(23))) + ((v194^v196)&v191 ^ v194)))
			v240 = v226 + (v193&(v187|v195) | v195&v187 + (base.I64_rotl(v195, int64(36)) ^ base.I64_rotl(v195, int64(30)) ^ base.I64_rotl(v195, int64(25))))
			v241 = v226 + v197
			v243 = v188 + int32(8)
			if v243 != int32(640) {
				__phi187 = v195
				__phi188 = v243
				__phi191 = v241
				__phi192 = v194
				__phi193 = v187
				__phi194 = v196
				__phi195 = v240
				__phi196 = v191
				__phi197 = v193
				v187 = __phi187
				v188 = __phi188
				v191 = __phi191
				v192 = __phi192
				v193 = __phi193
				v194 = __phi194
				v195 = __phi195
				v196 = __phi196
				v197 = __phi197
				continue
			} else {
				break
			}
			break
		}
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = v194 + v177
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = v196 + v178
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v191 + v179
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v241 + v180
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v193 + v181
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v187 + v182
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v195 + v183
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v240 + v184
		m.G0 = v49 + int32(640)
		v265 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
		v267 = v265
		v268 = int32(0)
	}
	v271 = int32(120) - v268
	if v271 != 0 {
		base.MemoryFill(m, v10+v268, int32(0), v271)
	} else {
	}
	v276 = v267 << (uint(int64(3)) % 64)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 199, 1))) = uint8(v276)
	v279 = int64(base.Ui64(v267) >> (uint(int64(5)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 198, 1))) = uint8(v279)
	v282 = int64(base.Ui64(v267) >> (uint(int64(13)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 197, 1))) = uint8(v282)
	v285 = int64(base.Ui64(v267) >> (uint(int64(21)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 1))) = uint8(v285)
	v288 = int64(base.Ui64(v267) >> (uint(int64(29)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 195, 1))) = uint8(v288)
	v291 = int64(base.Ui64(v267) >> (uint(int64(37)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 194, 1))) = uint8(v291)
	v294 = int64(base.Ui64(v267) >> (uint(int64(45)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 193, 1))) = uint8(v294)
	v297 = int64(base.Ui64(v267) >> (uint(int64(53)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 1))) = uint8(v297)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v276
	v320 = m.G0
	v322 = v320 - int32(640)
	m.G0 = v322
	v327 = int32(0)
	for {
		v348 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+v327)), 0, 8)))
		v349 = int64(56)
		v351 = int64(65280)
		v353 = int64(40)
		v356 = int64(16711680)
		v358 = int64(24)
		v360 = int64(4278190080)
		v362 = int64(8)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327+v322)), 0, 8))) = v348<<(uint(v349)%64) | v348&v351<<(uint(v353)%64) | (v348&v356<<(uint(v358)%64) | v348&v360<<(uint(v362)%64)) | (int64(base.Ui64(v348)>>(uint(v362)%64))&v360 | int64(base.Ui64(v348)>>(uint(v358)%64))&v356 | (int64(base.Ui64(v348)>>(uint(v353)%64))&v351 | int64(base.Ui64(v348)>>(uint(v349)%64))))
		v386 = v327 + int32(8)
		if v386 != int32(128) {
			v327 = v386
			continue
		} else {
			break
		}
		break
	}
	v390 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 8)))
	v392 = int32(0)
	v395 = v390
	for {
		v413 = v392 + v322
		v418 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413+int32(72))), 0, 8)))
		v421 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413+int32(112))), 0, 8)))
		v432 = int32(8)
		v434 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413+v432)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413+int32(128))), 0, 8))) = v418 + (base.I64_rotl(v421, int64(45)) ^ base.I64_rotl(v421, int64(3)) ^ int64(base.Ui64(v421)>>(uint(int64(6))%64))) + v395 + (base.I64_rotl(v434, int64(63)) ^ base.I64_rotl(v434, int64(56)) ^ int64(base.Ui64(v434)>>(uint(int64(7))%64)))
		v446 = v392 + v432
		if v446 != int32(512) {
			v392 = v446
			v395 = v434
			continue
		} else {
			break
		}
		break
	}
	v450 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
	v451 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	v452 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
	v453 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v454 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
	v455 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
	v456 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v457 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	__phi460 = v456
	__phi461 = int32(0)
	__phi464 = v453
	__phi465 = v450
	__phi466 = v455
	__phi467 = v451
	__phi468 = v457
	__phi469 = v452
	__phi470 = v454
	v460 = __phi460
	v461 = __phi461
	v464 = __phi464
	v465 = __phi465
	v466 = __phi466
	v467 = __phi467
	v468 = __phi468
	v469 = __phi469
	v470 = __phi470
	for {
		v481 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461+v322)), 0, 8)))
		v484 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461+int32(16518448))), 0, 8)))
		v499 = v481 + (v484 + (v465 + (base.I64_rotl(v464, int64(50)) ^ base.I64_rotl(v464, int64(46)) ^ base.I64_rotl(v464, int64(23))) + ((v467^v469)&v464 ^ v467)))
		v513 = v499 + (v466&(v460|v468) | v468&v460 + (base.I64_rotl(v468, int64(36)) ^ base.I64_rotl(v468, int64(30)) ^ base.I64_rotl(v468, int64(25))))
		v514 = v499 + v470
		v516 = v461 + int32(8)
		if v516 != int32(640) {
			__phi460 = v468
			__phi461 = v516
			__phi464 = v514
			__phi465 = v467
			__phi466 = v460
			__phi467 = v469
			__phi468 = v513
			__phi469 = v464
			__phi470 = v466
			v460 = __phi460
			v461 = __phi461
			v464 = __phi464
			v465 = __phi465
			v466 = __phi466
			v467 = __phi467
			v468 = __phi468
			v469 = __phi469
			v470 = __phi470
			continue
		} else {
			break
		}
		break
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = v467 + v450
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = v469 + v451
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v464 + v452
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v514 + v453
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v466 + v454
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v460 + v455
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v468 + v456
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v513 + v457
	m.G0 = v322 + int32(640)
	v544 = int32(0)
	for {
		v548 = l1 + v544
		v549 = v544 + (l0 + int32(8))
		v550 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 7, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 0, 1))) = uint8(v550)
		v554 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 6, 2))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548+int32(1))), 0, 1))) = uint8(v554)
		v558 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 8)))
		v560 = int64(base.Ui64(v558) >> (uint(int64(40)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548+int32(2))), 0, 1))) = uint8(v560)
		v564 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 4, 4))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548+int32(3))), 0, 1))) = uint8(v564)
		v568 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 8)))
		v570 = int64(base.Ui64(v568) >> (uint(int64(24)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548+int32(4))), 0, 1))) = uint8(v570)
		v574 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 8)))
		v576 = int64(base.Ui64(v574) >> (uint(int64(16)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548+int32(5))), 0, 1))) = uint8(v576)
		v580 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 8)))
		v582 = int64(base.Ui64(v580) >> (uint(int64(8)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548+int32(6))), 0, 1))) = uint8(v582)
		v586 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 8)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548+int32(7))), 0, 1))) = uint8(v586)
		v589 = v544 + int32(8)
		if v589 != int32(64) {
			v544 = v589
			continue
		} else {
			break
		}
		break
	}
	return
}
func F_sift(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v90 int32
	_ = v90
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	v14 = m.G0
	v16 = v14 - int32(496)
	m.G0 = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = l0
	if l3 <= int32(1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v16 + int32(496)
	return
L2:
	;
	v29 = l3
	v31 = l0
	v32 = v16 | int32(4)
	v33 = int32(1)
	goto L3
L3:
	;
	v39 = v31 + (int32(0) - l1)
	v40 = int32(2)
	v41 = v29 - v40
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v41<<(uint(v40)%32))), 0, 4)))
	v46 = v39 - v45
	v47 = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, v46)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	if base.Ui32(v73) < base.Ui32(int32(2)) {
		goto L1
	} else {
		goto L21
	}
L5:
	;
	goto L4
L6:
	;
	return
L7:
	;
	if int32(0) <= v47 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v51 = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, v39)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v55 = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, v46, v39)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L6
	} else {
		goto L13
	}
L11:
	;
	if int32(0) <= v51 {
		v73 = v33
		goto L5
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	v58 = base.B2i32(int32(0) <= v55)
	if int32(0) <= v55 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v59 = v46
	goto L16
L15:
	;
	v59 = v39
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v59
	v63 = int32(1)
	v64 = v33 + v63
	if int32(0) <= v55 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v67 = v29 - v63
	goto L19
L18:
	;
	v67 = v41
	goto L19
L19:
	;
	if int32(1) < v67 {
		v29 = v67
		v31 = v59
		v32 = v32 + int32(4)
		v33 = v64
		goto L3
	} else {
		goto L20
	}
L20:
	;
	v73 = v64
	goto L5
L21:
	;
	v79 = v16 + v73<<(uint(int32(2))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4))) = v16 + int32(240)
	if l1 == int32(0) {
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v90 = l1
	goto L23
L23:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v103 = int32(256)
	if base.Ui32(v103) <= base.Ui32(v90) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L1
L25:
	;
	v106 = v103
	goto L27
L26:
	;
	v106 = v90
	goto L27
L27:
	;
	v107 = int32(0)
	v108 = base.B2i32(v106 == v107)
	if v108 == v107 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	base.MemoryCopy(m, v111, v102, v106)
	goto L30
L29:
	;
	goto L30
L30:
	;
	v118 = v16
	v119 = v102
	v120 = v73 & int32(-2)
	goto L31
L31:
	;
	v127 = v118 + int32(4)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	if v108 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if v73&int32(1) != 0 {
		goto L40
	} else {
		goto L41
	}
L33:
	;
	base.MemoryCopy(m, v119, v128, v106)
	goto L35
L34:
	;
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = v106 + v119
	v135 = v118 + int32(8)
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	if v108 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	base.MemoryCopy(m, v128, v136, v106)
	goto L38
L37:
	;
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4))) = v106 + v128
	v143 = v120 - int32(2)
	if v143 != 0 {
		v118 = v135
		v119 = v136
		v120 = v143
		goto L31
	} else {
		goto L39
	}
L39:
	;
	goto L32
L40:
	;
	if v108 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L42
L42:
	;
	v152 = v90 - v106
	if v152 != 0 {
		v90 = v152
		goto L23
	} else {
		goto L46
	}
L43:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+int32(12))), 0, 4)))
	base.MemoryCopy(m, v136, v148, v106)
	goto L45
L44:
	;
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = v106 + v136
	goto L42
L46:
	;
	goto L24
}
func F_stat(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int64
	_ = v49
	var v51 int64
	_ = v51
	var v53 int64
	_ = v53
	var v55 int64
	_ = v55
	var v59 int64
	_ = v59
	var v61 int32
	_ = v61
	var v78 int64
	_ = v78
	var v79 int64
	_ = v79
	var v80 int64
	_ = v80
	var v82 int64
	_ = v82
	var v84 int64
	_ = v84
	var v86 int64
	_ = v86
	var v88 int64
	_ = v88
	var v92 int64
	_ = v92
	var v96 int64
	_ = v96
	var v100 int64
	_ = v100
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v140 int32
	_ = v140
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v13 = m.G1
	v15 = v13 + int32(328)
	v18 = F___wasilibc_find_relpath_alloc(m, l0, v8+int32(12), v15, v13+int32(332))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		if v18 == int32(-1) {
			v24 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(44)
			v140 = int32(-1)
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
			v37 = m.G0
			v39 = v37 + int32(-64)
			m.G0 = v39
			v46 = F___wasi_path_filestat_get(m, v18, int32(1), v27, v39)
			mBase = m.M
			if v46 != 0 {
				v47 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v46
				v130 = int32(-1)
			} else {
				v49 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = v49
				v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v51
				v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v53
				v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v55
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8))) = v49
				v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 32, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8))) = v59
				v61 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4))) = v61
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4))) = v61
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(32))), 0, 8))) = v49
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(40))), 0, 8))) = v49
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(-64))), 0, 8))) = v49
				v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 56, 8)))
				v79 = int64(1000000000)
				v80 = base.I64_div_u_s(v78, v79)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 8))) = v80
				v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 48, 8)))
				v84 = base.I64_div_u_s(v82, v79)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = v84
				v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 40, 8)))
				v88 = base.I64_div_u_s(v86, v79)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 8))) = v88
				v92 = v86 - v88*v79
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))) = uint32(v92)
				v96 = v82 - v84*v79
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4))) = uint32(v96)
				v100 = v78 - v80*v79
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4))) = uint32(v100)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(140))), 0, 4))) = v61
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(132))), 0, 8))) = v49
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(124))), 0, 8))) = v49
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 8))) = v49
				v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 1))))
				v120 = (v116 - int32(1)) & int32(255)
				if base.Ui32(int32(8)) < base.Ui32(v120) {
					v130 = v61
				} else {
					v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120<<(uint(int32(2))%32))), 8954352, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(24))), 0, 4))) = v127
					v130 = v61
				}
			}
			m.G0 = v39 - int32(-64)
			v140 = v130
		}
		m.G0 = v8 + int32(16)
		return v140
	}
}
func F_str_to_datetime_or_date_or_time(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v30, v30__h uint64
	_, _ = v30, v30__h
	var v37 int32
	_ = v37
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v227 int32
	_ = v227
	var v231, v231__h uint64
	_, _ = v231, v231__h
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v274 int32
	_ = v274
	v6 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v6
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = int64(0)
	v18 = int32(1)
	v20 = v10 + int32(7)
	v22 = v10 + int32(12)
	v24 = v10 + int32(8)
	v30, v30__h = 0x0, 0x0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v6
	if l1 == v6 {
		v70 = l0
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return v274
L2:
	;
	if v252 != 0 {
		v274 = v18
		goto L1
	} else {
		goto L49
	}
L3:
	;
	v77 = l0 - v70 + l1
	if v77 != 0 {
		goto L10
	} else {
		goto L11
	}
L4:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v47 = l0
	goto L5
L5:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(1)+v53)), 0, 1))))
	if v55&int32(8) == int32(0) {
		v70 = v47
		goto L3
	} else {
		goto L7
	}
L6:
	;
	v70 = v61
	goto L3
L7:
	;
	v61 = v47 + int32(1)
	if base.Ui32(v61) < base.Ui32(l1+l0) {
		v47 = v61
		goto L5
	} else {
		goto L8
	}
L8:
	;
	goto L6
L9:
	;
	v94 = v70 - v92 + v77
	if v94 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L10:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
	v80 = base.B2i32(v78 == int32(45))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v80)
	if v80 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	v89 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v89)
	v92 = v70
	goto L9
L13:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
	if v84 != int32(43) {
		v92 = v70
		goto L9
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v92 = v70 + int32(1)
	goto L9
L16:
	;
	goto L15
L17:
	;
	v139 = v92 - v132 + v94
	if v139 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L18:
	;
	v132 = v92
	goto L17
L19:
	;
	goto L20
L20:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v109 = v92
	goto L21
L21:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))))
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+int32(1)+v115)), 0, 1))))
	if v117&int32(8) == int32(0) {
		v132 = v109
		goto L17
	} else {
		goto L23
	}
L22:
	;
	v132 = v123
	goto L17
L23:
	;
	v123 = v109 + int32(1)
	if base.Ui32(v123) < base.Ui32(v92+v94) {
		v109 = v123
		goto L21
	} else {
		goto L24
	}
L24:
	;
	goto L22
L25:
	;
	goto L2
L26:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v227 | int32(4)
	v231, v231__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l2, int32(16), v231, v231__h)
	base.Simd_p_v128_store(m, l2, int32(0), v30, v30__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(-1)
	v252 = int32(1)
	goto L25
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v132
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(0)
	goto L26
L28:
	;
	goto L29
L29:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v150 = v148 + int32(1)
	v160 = int32(0)
	v161 = v139
	goto L31
L30:
	;
	if v194&int32(255) != 0 {
		goto L44
	} else {
		goto L45
	}
L31:
	;
	v165 = v161 + (v132 - int32(2))
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+int32(1))), 0, 1))))
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v168)), 0, 1))))
	if v170&int32(20) == int32(0) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	v194 = v190
	v195 = int32(0)
	goto L30
L33:
	;
	v192 = v161 - int32(1)
	if v192 != 0 {
		v160 = v190
		v161 = v192
		goto L31
	} else {
		goto L43
	}
L34:
	;
	if v170&int32(8) != 0 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	v194 = v160
	v195 = v161
	goto L30
L37:
	;
	v190 = v160
	goto L33
L38:
	;
	goto L39
L39:
	;
	v177 = int32(1)
	if v161 == v177 {
		v190 = v177
		goto L33
	} else {
		goto L40
	}
L40:
	;
	if v168 != int32(84) {
		v190 = v177
		goto L33
	} else {
		goto L41
	}
L41:
	;
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 1))))
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v182)), 0, 1))))
	if v184&int32(4) == int32(0) {
		v190 = v177
		goto L33
	} else {
		goto L42
	}
L42:
	;
	goto L36
L43:
	;
	goto L32
L44:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v198 | int32(1)
	goto L46
L45:
	;
	goto L46
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v132
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v195
	if v195 == int32(0) {
		goto L26
	} else {
		goto L47
	}
L47:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))))
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208+v209)), 1, 1))))
	if v211&int32(4) != 0 {
		v252 = int32(0)
		goto L25
	} else {
		goto L48
	}
L48:
	;
	goto L26
L49:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	v257 = int32(0)
	v259 = F_str_to_datetime_or_date_or_time_body(m, v253, v254, l2, l3, l4, int32(838), int32(-1), v257, v257)
	mBase = m.M
	if v259 != 0 {
		v274 = v18
		goto L1
	} else {
		goto L50
	}
L50:
	;
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 7, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))) = uint8(v260)
	v262 = int32(0)
	if v260 == v262 {
		v274 = v262
		goto L1
	} else {
		goto L51
	}
L51:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	if v265 == int32(2) {
		v274 = v262
		goto L1
	} else {
		goto L52
	}
L52:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v268 | int32(2)
	v274 = int32(1)
	goto L1
}
func F_strcpy(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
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
	if (l0^l1)&int32(3) != 0 {
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		v86 = l0
		v87 = l1
		v88 = v8
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))) = uint8(v88)
		if v88&int32(255) == int32(0) {
		} else {
			v99 = v87 + int32(1)
			v100 = v86
			for {
				v101 = int32(1)
				v102 = v100 + v101
				v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))) = uint8(v103)
				if v103 != 0 {
					v99 = v99 + v101
					v100 = v102
					continue
				} else {
					break
				}
				break
			}
		}
	} else {
		if l1&int32(3) == int32(0) {
			v57 = l0
			v58 = l1
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
			v65 = int32(-2139062144)
			if (int32(16843008)-v62|v62)&v65 != v65 {
				v86 = v57
				v87 = v58
				v88 = v62
			} else {
				v69 = v57
				v70 = v58
				v71 = v62
				for {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v71
					v74 = int32(4)
					v75 = v69 + v74
					v78 = v70 + v74
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
					v82 = int32(-2139062144)
					if (int32(16843008)-v79|v79)&v82 == v82 {
						v69 = v75
						v70 = v78
						v71 = v79
						continue
					} else {
						break
					}
					break
				}
				v86 = v75
				v87 = v78
				v88 = v79
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))) = uint8(v88)
			if v88&int32(255) == int32(0) {
			} else {
				v99 = v87 + int32(1)
				v100 = v86
				for {
					v101 = int32(1)
					v102 = v100 + v101
					v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))) = uint8(v103)
					if v103 != 0 {
						v99 = v99 + v101
						v100 = v102
						continue
					} else {
						break
					}
					break
				}
			}
		} else {
			v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v13)
			if v13 == int32(0) {
			} else {
				v17 = int32(1)
				v18 = l0 + v17
				v20 = l1 + v17
				if v20&int32(3) == int32(0) {
					v57 = v18
					v58 = v20
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
					v65 = int32(-2139062144)
					if (int32(16843008)-v62|v62)&v65 != v65 {
						v86 = v57
						v87 = v58
						v88 = v62
					} else {
						v69 = v57
						v70 = v58
						v71 = v62
						for {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v71
							v74 = int32(4)
							v75 = v69 + v74
							v78 = v70 + v74
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
							v82 = int32(-2139062144)
							if (int32(16843008)-v79|v79)&v82 == v82 {
								v69 = v75
								v70 = v78
								v71 = v79
								continue
							} else {
								break
							}
							break
						}
						v86 = v75
						v87 = v78
						v88 = v79
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))) = uint8(v88)
					if v88&int32(255) == int32(0) {
					} else {
						v99 = v87 + int32(1)
						v100 = v86
						for {
							v101 = int32(1)
							v102 = v100 + v101
							v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))) = uint8(v103)
							if v103 != 0 {
								v99 = v99 + v101
								v100 = v102
								continue
							} else {
								break
							}
							break
						}
					}
				} else {
					v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v25)
					if v25 == int32(0) {
					} else {
						v29 = int32(2)
						v30 = l0 + v29
						v32 = l1 + v29
						if v32&int32(3) == int32(0) {
							v57 = v30
							v58 = v32
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
							v65 = int32(-2139062144)
							if (int32(16843008)-v62|v62)&v65 != v65 {
								v86 = v57
								v87 = v58
								v88 = v62
							} else {
								v69 = v57
								v70 = v58
								v71 = v62
								for {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v71
									v74 = int32(4)
									v75 = v69 + v74
									v78 = v70 + v74
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
									v82 = int32(-2139062144)
									if (int32(16843008)-v79|v79)&v82 == v82 {
										v69 = v75
										v70 = v78
										v71 = v79
										continue
									} else {
										break
									}
									break
								}
								v86 = v75
								v87 = v78
								v88 = v79
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))) = uint8(v88)
							if v88&int32(255) == int32(0) {
							} else {
								v99 = v87 + int32(1)
								v100 = v86
								for {
									v101 = int32(1)
									v102 = v100 + v101
									v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))) = uint8(v103)
									if v103 != 0 {
										v99 = v99 + v101
										v100 = v102
										continue
									} else {
										break
									}
									break
								}
							}
						} else {
							v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))) = uint8(v37)
							if v37 == int32(0) {
							} else {
								v41 = int32(3)
								v42 = l0 + v41
								v44 = l1 + v41
								if v44&v41 == int32(0) {
									v57 = v42
									v58 = v44
									v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
									v65 = int32(-2139062144)
									if (int32(16843008)-v62|v62)&v65 != v65 {
										v86 = v57
										v87 = v58
										v88 = v62
									} else {
										v69 = v57
										v70 = v58
										v71 = v62
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v71
											v74 = int32(4)
											v75 = v69 + v74
											v78 = v70 + v74
											v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
											v82 = int32(-2139062144)
											if (int32(16843008)-v79|v79)&v82 == v82 {
												v69 = v75
												v70 = v78
												v71 = v79
												continue
											} else {
												break
											}
											break
										}
										v86 = v75
										v87 = v78
										v88 = v79
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))) = uint8(v88)
									if v88&int32(255) == int32(0) {
									} else {
										v99 = v87 + int32(1)
										v100 = v86
										for {
											v101 = int32(1)
											v102 = v100 + v101
											v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))) = uint8(v103)
											if v103 != 0 {
												v99 = v99 + v101
												v100 = v102
												continue
											} else {
												break
											}
											break
										}
									}
								} else {
									v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))) = uint8(v49)
									if v49 == int32(0) {
									} else {
										v53 = int32(4)
										v57 = l0 + v53
										v58 = l1 + v53
										v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
										v65 = int32(-2139062144)
										if (int32(16843008)-v62|v62)&v65 != v65 {
											v86 = v57
											v87 = v58
											v88 = v62
										} else {
											v69 = v57
											v70 = v58
											v71 = v62
											for {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v71
												v74 = int32(4)
												v75 = v69 + v74
												v78 = v70 + v74
												v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
												v82 = int32(-2139062144)
												if (int32(16843008)-v79|v79)&v82 == v82 {
													v69 = v75
													v70 = v78
													v71 = v79
													continue
												} else {
													break
												}
												break
											}
											v86 = v75
											v87 = v78
											v88 = v79
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))) = uint8(v88)
										if v88&int32(255) == int32(0) {
										} else {
											v99 = v87 + int32(1)
											v100 = v86
											for {
												v101 = int32(1)
												v102 = v100 + v101
												v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))) = uint8(v103)
												if v103 != 0 {
													v99 = v99 + v101
													v100 = v102
													continue
												} else {
													break
												}
												break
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
	return l0
}
func F_strerror(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
	if v5 == int32(0) {
		v9 = int32(18772168)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v9
		v12 = v9
	} else {
		v12 = v5
	}
	v14 = l0 >> (uint(int32(31)) % 32)
	v16 = l0 ^ v14 - v14
	if base.Ui32(v16) <= base.Ui32(int32(79)) {
		v20 = v16
	} else {
		v20 = int32(0)
	}
	v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20<<(uint(int32(1))%32))), 8390192, 2))))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	v27 = F___lctrans_impl(m, v23+int32(8388608), v26)
	mBase = m.M
	return v27
}
func F_strmake(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	if l2 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v25
L2:
	;
	v5 = l0
	v6 = l1
	v7 = l2
	goto L5
L3:
	;
	v19 = l0
	goto L4
L4:
	;
	v23 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))) = uint8(v23)
	v25 = v19
	goto L1
L5:
	;
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 1))) = uint8(v9)
	if v9 == int32(0) {
		v25 = v5
		goto L1
	} else {
		goto L7
	}
L6:
	;
	v19 = v14
	goto L4
L7:
	;
	v13 = int32(1)
	v14 = v5 + v13
	v18 = v7 - v13
	if v18 != 0 {
		v5 = v14
		v6 = v6 + v13
		v7 = v18
		goto L5
	} else {
		goto L8
	}
L8:
	;
	goto L6
}
func F_strmake_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	v6 = F_alloc_root(m, l0, l2+int32(1))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 != 0 {
			if l2 == int32(0) {
			} else {
				if l2 == int32(0) {
				} else {
					base.MemoryCopy(m, v6, l1, l2)
				}
			}
			v16 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+l2)), 0, 1))) = uint8(v16)
		} else {
		}
		return v6
	}
}
func F_strrchr(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	v5 = F_strlen(m, l0)
	mBase = m.M
	v12 = v5 + int32(1)
	goto L2
L1:
	;
	return v24
L2:
	;
	v14 = int32(0)
	if v12 == v14 {
		v24 = v14
		goto L1
	} else {
		goto L4
	}
L3:
	;
	v24 = v19
	goto L1
L4:
	;
	v18 = v12 - int32(1)
	v19 = v18 + l0
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	if v20 != l1&int32(255) {
		v12 = v18
		goto L2
	} else {
		goto L5
	}
L5:
	;
	goto L3
}
func F_strspn(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int64
	_ = v11
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	v6 = m.G0
	v8 = v6 - int32(32)
	v11 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(24))), 0, 8))) = v11
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(16))), 0, 8))) = v11
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = v11
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v11
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v21 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if v26 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v30 = l1 + int32(1)
	v31 = v21
	goto L7
L5:
	;
	goto L6
L6:
	;
	v78 = int32(0)
	goto L16
L7:
	;
	v38 = v8 + int32(base.Ui32(v31)>>(uint(int32(3))%32))&int32(28)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v40 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = v39 | v40<<(uint(v31)%32)
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	if v44 != 0 {
		v30 = v30 + v40
		v31 = v44
		goto L7
	} else {
		goto L9
	}
L8:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v47 == int32(0) {
		v70 = l0
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L8
L10:
	;
	return v70 - l0
L11:
	;
	v51 = l0
	v52 = v47
	goto L12
L12:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(base.Ui32(v52)>>(uint(int32(3))%32))&int32(28))), 0, 4)))
	if int32(base.Ui32(v60)>>(uint(v52)%32))&int32(1) == int32(0) {
		v70 = v51
		goto L10
	} else {
		goto L14
	}
L13:
	;
	v70 = v67
	goto L10
L14:
	;
	v67 = v51 + int32(1)
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))))
	if v68 != 0 {
		v51 = v67
		v52 = v68
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	v84 = v78 + int32(1)
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v78)), 0, 1))))
	if v85 == v21 {
		v78 = v84
		goto L16
	} else {
		goto L18
	}
L17:
	;
	return v84 - int32(1)
L18:
	;
	goto L17
}
func F_struct_end_cb(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v3 != 0 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+v4<<(uint(int32(2))%32))), 0, 4)))
		v10 = v8
	} else {
		v10 = int32(0)
	}
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10*int32(60)+int32(15992152))), 0, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		return v16
	}
}

package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL11binlog_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v31 int32
	_ = v31
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	base.MemoryFill(m, int32(27471048), int32(0), int32(84))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471076, 0, 4))) = int32(9376)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471064, 0, 4))) = int32(9377)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471060, 0, 4))) = int32(9378)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471052, 0, 4))) = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471084, 0, 4))) = int32(9379)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471080, 0, 4))) = int32(9380)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471072, 0, 4))) = int32(9381)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471068, 0, 4))) = int32(9382)
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397790, 0, 1))))
	if v31 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471112, 0, 4))) = int32(9383)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471088, 0, 4))) = int32(9384)
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(27471048)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471056, 0, 4))) = int32(65536)
	v43 = F__Z29setup_transaction_participantPv(m, l0)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		return int32(0)
	} else {
		return v43
	}
}
func F__ZL11create_fileP3THDPcP12sql_exchangeP11st_io_cache(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v19 = v12
	v20 = v12 - int32(1)
	goto L2
L1:
	;
	if v20-v12+int32(1) == int32(0) {
		goto L9
	} else {
		goto L10
	}
L2:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	if v22 != int32(47) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v19 = v19 + int32(1)
	v20 = v28
	goto L2
L5:
	;
	if v22 != 0 {
		v28 = v20
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v28 = v19
	goto L4
L8:
	;
	goto L1
L9:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = int32(0)
	if v33 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v83 = int32(27400544)
	goto L11
L11:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v87 = F_fn_format(m, l1, v84, v83, int32(8953159), int32(132))
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L29
	} else {
		goto L30
	}
L12:
	;
	v37 = v33
	goto L14
L13:
	;
	v37 = int32(8953159)
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v37
	v44 = m.G0
	v46 = v44 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4))) = v9 + int32(32)
	goto L17
L15:
	;
	v83 = l1
	goto L11
L16:
	;
	v81 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))) = uint8(v81)
	goto L15
L17:
	;
	v50 = l1 + int32(511)
	v51 = l1
	v53 = int32(27400544)
	goto L18
L18:
	;
	if v51 == v50 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v76 = v57
	goto L16
L20:
	;
	v76 = v50
	goto L16
L21:
	;
	goto L22
L22:
	;
	v57 = v51
	v59 = v53
	goto L24
L23:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4))) = v71 + int32(4)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	if v75 != 0 {
		v51 = v57
		v53 = v75
		goto L18
	} else {
		goto L28
	}
L24:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))) = uint8(v62)
	if v62 == int32(0) {
		goto L23
	} else {
		goto L26
	}
L25:
	;
	v76 = v50
	goto L16
L26:
	;
	v66 = int32(1)
	v69 = v57 + v66
	if v69 != v50 {
		v57 = v69
		v59 = v59 + v66
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	goto L19
L29:
	;
	return int32(0)
L30:
	;
	v91 = F__Z19is_secure_file_pathPc(m, l1)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L29
	} else {
		goto L33
	}
L31:
	;
	m.G0 = v9 + int32(48)
	return v138
L32:
	;
	v138 = int32(-1)
	goto L31
L33:
	;
	if v91 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = int32(8423614)
	F_my_error(m, int32(1290), int32(0), v9+int32(16))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L29
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v104 = F_access(m, l1, int32(0))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L29
	} else {
		goto L38
	}
L37:
	;
	goto L32
L38:
	;
	if v104 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v108
	F_my_error(m, int32(1086), int32(0), v9)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L29
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v117 = F_my_create(m, l1, int32(420), int32(268451840), int32(16))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L29
	} else {
		goto L43
	}
L42:
	;
	goto L32
L43:
	;
	if v117 < int32(0) {
		v138 = v117
		goto L31
	} else {
		goto L44
	}
L44:
	;
	v126 = F_init_io_cache_ext(m, l3, v117, int32(0), int32(2), int64(0), int32(1), int32(16))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L29
	} else {
		goto L45
	}
L45:
	;
	if v126 == int32(0) {
		v138 = v117
		goto L31
	} else {
		goto L46
	}
L46:
	;
	v131 = F_my_close(m, v117, int32(0))
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L29
	} else {
		goto L47
	}
L47:
	;
	v134 = F_my_delete(m, l1, int32(0))
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L29
	} else {
		goto L48
	}
L48:
	;
	goto L32
}
func F__ZL11innodb_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v258 float64
	_ = v258
	var v266 int32
	_ = v266
	var v267 float64
	_ = v267
	var v275 int32
	_ = v275
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v348 int32
	_ = v348
	var v353 int32
	_ = v353
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v382 int32
	_ = v382
	var v385 int64
	_ = v385
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v397 int64
	_ = v397
	var v400 int32
	_ = v400
	var v408 int32
	_ = v408
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v435 int32
	_ = v435
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v464 int32
	_ = v464
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v486 int32
	_ = v486
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v504 int32
	_ = v504
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v561 int32
	_ = v561
	var v586 int32
	_ = v586
	var v590 int32
	_ = v590
	var v592 int32
	_ = v592
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v606 int32
	_ = v606
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v620 int32
	_ = v620
	var v628 int32
	_ = v628
	var v631 int32
	_ = v631
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v645 int32
	_ = v645
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v659 int32
	_ = v659
	var v667 int32
	_ = v667
	var v671 int32
	_ = v671
	var v676 int32
	_ = v676
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v686 int32
	_ = v686
	var v690 int32
	_ = v690
	var v693 int32
	_ = v693
	var v698 int32
	_ = v698
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v704 int32
	_ = v704
	var v708 int32
	_ = v708
	var v712 int32
	_ = v712
	var v715 float64
	_ = v715
	var v717 float64
	_ = v717
	var v724 int32
	_ = v724
	var v727 float64
	_ = v727
	var v730 int32
	_ = v730
	var v732 int32
	_ = v732
	var v738 int32
	_ = v738
	var v740 int32
	_ = v740
	var v743 int32
	_ = v743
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
	var v769 int64
	_ = v769
	var v772 int64
	_ = v772
	var v773 int64
	_ = v773
	var v775 int64
	_ = v775
	var v780 int32
	_ = v780
	var v782 int32
	_ = v782
	var v786 int32
	_ = v786
	var v789 int32
	_ = v789
	var v791 int32
	_ = v791
	var v794 int32
	_ = v794
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v800 int32
	_ = v800
	var v808 int32
	_ = v808
	var v810 int32
	_ = v810
	var v812 int32
	_ = v812
	var v816 int32
	_ = v816
	var v819 int32
	_ = v819
	var v821 int32
	_ = v821
	var v823 int32
	_ = v823
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v829 int32
	_ = v829
	var v831 int32
	_ = v831
	var v834 int32
	_ = v834
	var v837 int32
	_ = v837
	var v846 int32
	_ = v846
	var v849 int32
	_ = v849
	var v854 int32
	_ = v854
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v863 int32
	_ = v863
	var v868 int32
	_ = v868
	var v896 int32
	_ = v896
	var v900 int32
	_ = v900
	var v910 int32
	_ = v910
	var v917 int32
	_ = v917
	var v920 int32
	_ = v920
	var v923 int32
	_ = v923
	var v931 int32
	_ = v931
	var v932 int32
	_ = v932
	var v934 int32
	_ = v934
	var v936 int32
	_ = v936
	var v938 int32
	_ = v938
	var v941 int32
	_ = v941
	var v942 int32
	_ = v942
	var v944 int32
	_ = v944
	var v948 int32
	_ = v948
	var v951 int32
	_ = v951
	var v954 int32
	_ = v954
	var v955 int32
	_ = v955
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v959 int32
	_ = v959
	var v961 int32
	_ = v961
	var v963 int32
	_ = v963
	var v965 int32
	_ = v965
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v971 int32
	_ = v971
	var v975 int32
	_ = v975
	var v978 int32
	_ = v978
	var v981 int32
	_ = v981
	var v984 int32
	_ = v984
	var v989 int32
	_ = v989
	var v991 int64
	_ = v991
	var v1002 int32
	_ = v1002
	var v1004 int32
	_ = v1004
	var v1006 int32
	_ = v1006
	var v1007 int32
	_ = v1007
	var v1017 int32
	_ = v1017
	var v1019 int32
	_ = v1019
	var v1021 int32
	_ = v1021
	var v1022 int64
	_ = v1022
	var v1025 int32
	_ = v1025
	var v1030 int64
	_ = v1030
	var v1034 int64
	_ = v1034
	var v1038 int64
	_ = v1038
	var v1044 int32
	_ = v1044
	var v1048 int32
	_ = v1048
	var v1052 int32
	_ = v1052
	var v1054 int32
	_ = v1054
	var v1056 int32
	_ = v1056
	var v1058 int32
	_ = v1058
	var v1059 int32
	_ = v1059
	var v1060 int32
	_ = v1060
	var v1063 int32
	_ = v1063
	var v1067 int32
	_ = v1067
	var v1068 int32
	_ = v1068
	var v1069 int32
	_ = v1069
	var v1070 int32
	_ = v1070
	var v1079 int32
	_ = v1079
	var v1084 int32
	_ = v1084
	var v1094 int32
	_ = v1094
	var v1095 int32
	_ = v1095
	var v1098 int32
	_ = v1098
	var v1104 int32
	_ = v1104
	var v1110 int32
	_ = v1110
	var v1113 int32
	_ = v1113
	var v1115 int32
	_ = v1115
	var v1119 int32
	_ = v1119
	var v1120 int32
	_ = v1120
	var v1121 int32
	_ = v1121
	var v1124 int32
	_ = v1124
	var v1128 int32
	_ = v1128
	var v1129 int32
	_ = v1129
	var v1130 int32
	_ = v1130
	var v1131 int32
	_ = v1131
	var v1140 int32
	_ = v1140
	var v1153 int32
	_ = v1153
	var v1157 int32
	_ = v1157
	var v1159 int32
	_ = v1159
	var v1160 int32
	_ = v1160
	var v1167 int32
	_ = v1167
	var v1177 int32
	_ = v1177
	var v1179 int32
	_ = v1179
	var v1180 int32
	_ = v1180
	var v1182 int32
	_ = v1182
	var v1183 int64
	_ = v1183
	var v1187 int32
	_ = v1187
	var v1188 int64
	_ = v1188
	var v1193 int64
	_ = v1193
	var v1199 int64
	_ = v1199
	var v1212 int32
	_ = v1212
	var v1214 int32
	_ = v1214
	var v1219 int64
	_ = v1219
	var v1222 int32
	_ = v1222
	var v1223 int64
	_ = v1223
	var v1225 int64
	_ = v1225
	var v1239 int32
	_ = v1239
	var v1242 int32
	_ = v1242
	v12 = m.G0
	v14 = v12 - int32(224)
	m.G0 = v14
	F_mariamem_init_mark(m, int32(8563754))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746660, 0, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = int32(12648)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(12649)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(12650)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(12651)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(12652)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(12653)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = int32(12654)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = int32(12655)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = int32(12656)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = int32(12657)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = int32(12658)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(12659)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = int32(12660)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(12661)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = int32(12662)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(12663)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(12664)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(12665)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = int32(12666)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(12667)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(12668)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(12669)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(1846273)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4))) = int32(12670)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = int32(12671)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = int32(27749744)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(18755392)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(12672)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = int32(12673)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = int32(12674)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = int32(12675)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = int32(12676)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = int32(12677)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = int32(12678)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = int32(12679)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = int32(12680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4))) = int32(12681)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4))) = int32(12682)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = int32(12683)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = int32(12684)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = int32(12685)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = int32(12686)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = int32(12687)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = int32(12688)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4))) = int32(12689)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4))) = int32(12690)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4))) = int32(12691)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4))) = int32(12692)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4))) = int32(12693)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = int32(12694)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = int32(12695)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = int32(12696)
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18756588, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746672, 0, 4))) = v135
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18756620, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746676, 0, 4))) = v139
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if base.I32_popcnt(v142) == int32(1) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	m.G0 = v14 + int32(224)
	return v1242
L4:
	;
	v162 = int32(27621284)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4))) = v146
	v164 = int32(320)
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v168 = v166 - int32(12)
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168<<(uint(int32(2))%32))), 16876992, 4)))
	v172 = base.I32_div_u_s(v164, v171)
	v174 = v172 << (uint(int32(21)) % 32)
	v178 = v164 - v171*v172
	if v178 != 0 {
		goto L10
	} else {
		goto L11
	}
L5:
	;
	v146 = base.I32_ctz(v142)
	if base.Ui32(v146-int32(12)) < base.Ui32(int32(5)) {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4))) = v142
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4))) = int32(0)
	F__Z15sql_print_errorPKcz(m, int32(8948311), v14+int32(192))
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L1
	} else {
		goto L9
	}
L8:
	;
	goto L7
L9:
	;
	v1242 = int32(174)
	goto L3
L10:
	;
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 16877012, 1))))
	v183 = (v178+v179)<<(uint(v166)%32) + v174
	goto L12
L11:
	;
	v183 = v174
	goto L12
L12:
	;
	v185 = v183 + int32(1048575)
	v187 = v185 & int32(-1048576)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18756676, 0, 4))) = v187
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742044, 0, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742048, 0, 4)))
	if base.Ui32(v190) <= base.Ui32(v192) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18756680, 0, 4))) = v204
	if base.Ui32(v190) < base.Ui32(v187) {
		goto L18
	} else {
		goto L19
	}
L14:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919120, 0, 4)))
	if v195 == int32(0) {
		v204 = v192
		goto L13
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v202 = (v190 + int32(2097151)) & int32(-2097152)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742048, 0, 4))) = v202
	v204 = v202
	goto L13
L17:
	;
	goto L16
L18:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v209
	v211 = int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = int32(base.Ui32(v185) >> (uint(v211) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = int32(base.Ui32(v190) >> (uint(v211) % 32))
	F__Z15sql_print_errorPKcz(m, int32(8796667), v14)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L1
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746400, 0, 4)))
	if v222&(v222-int32(1)) != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v1242 = int32(174)
	goto L3
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 176, 4))) = v222
	F__Z15sql_print_errorPKcz(m, int32(8541566), v14+int32(176))
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L1
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18756716, 0, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18673668, 0, 4)))
	if base.Ui32(v236) <= base.Ui32(v234) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v1242 = int32(174)
	goto L3
L26:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18673672, 0, 4)))
	v244 = base.I32_div_u_s(int32(base.Ui32(v190)>>(uint(int32(9))%32)), v243)
	v249 = v244 + int32(100)
	v251 = int32(1)
	goto L30
L27:
	;
	goto L28
L28:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621252, 0, 4)))
	v323 = int32(257)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 212, 2))) = uint16(v323)
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18622452, 0, 4)))
	v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 214, 1))) = uint8(v327)
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18622368, 0, 4)))
	v331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 8, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 215, 1))) = uint8(v331)
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18622352, 0, 4)))
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 8, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 216, 1))) = uint8(v335)
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18622408, 0, 4)))
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 32, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 217, 1))) = uint8(v339)
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18622432, 0, 4)))
	v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 16, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 218, 1))) = uint8(v343)
	v348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+(v14+int32(212)))), 0, 1))))
	if v348 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L29:
	;
	if base.Ui32(int32(1073741823)) <= base.Ui32(v313) {
		goto L53
	} else {
		goto L54
	}
L30:
	;
	v256 = v251 << (uint(int32(1)) % 32)
	if base.Ui32(v256) < base.Ui32(v249) {
		v251 = v256
		goto L30
	} else {
		goto L32
	}
L31:
	;
	v258 = base.F64_convert_i32_u(v249)
	if base.F64_gt(base.F64_mul(base.F64_convert_i32_u(v251), float64(1.05)), v258) != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	goto L31
L33:
	;
	v266 = base.I32_trunc_sat_f64_u(base.F64_mul(v258, float64(1.0412321)))
	goto L35
L34:
	;
	v266 = v249
	goto L35
L35:
	;
	v267 = base.F64_convert_i32_u(v266)
	if base.F64_lt(base.F64_mul(base.F64_convert_i32_u(v256), float64(0.95)), v267) != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v275 = base.I32_trunc_sat_f64_u(base.F64_mul(v267, float64(1.1131347)))
	goto L38
L37:
	;
	v275 = v266
	goto L38
L38:
	;
	if base.Ui32(v256-int32(20)) < base.Ui32(v275) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v281 = v275 + int32(30)
	goto L41
L40:
	;
	v281 = v275
	goto L41
L41:
	;
	v285 = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(v281), float64(1.0132677)))
	if base.Ui32(v285) < base.Ui32(int32(4)) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v313 = v285
	goto L29
L43:
	;
	goto L44
L44:
	;
	v289 = v285
	goto L45
L45:
	;
	v293 = int32(2)
	goto L48
L46:
	;
	v313 = int32(0)
	goto L29
L47:
	;
	v305 = v289 + int32(1)
	if base.Ui32(int32(3)) < base.Ui32(v305) {
		v289 = v305
		goto L45
	} else {
		goto L52
	}
L48:
	;
	v297 = base.I32_rem_u_s(v289, v293)
	if v297 == int32(0) {
		goto L47
	} else {
		goto L50
	}
L49:
	;
	v313 = v289
	goto L29
L50:
	;
	v301 = v293 + int32(1)
	if base.Ui32(v301*v301) <= base.Ui32(v289) {
		v293 = v301
		goto L48
	} else {
		goto L51
	}
L51:
	;
	goto L49
L52:
	;
	goto L46
L53:
	;
	v316 = int32(1073741823)
	goto L55
L54:
	;
	v316 = v313
	goto L55
L55:
	;
	if base.Ui32(v316) < base.Ui32(v234) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v318 = v234
	goto L58
L57:
	;
	v318 = v316
	goto L58
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18673668, 0, 4))) = v318
	goto L28
L59:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322<<(uint(int32(2))%32))), 18755920, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 164, 4))) = v322
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 160, 4))) = v353
	F_my_printf_error(m, int32(138), int32(8842498), int32(64), v14+int32(160))
	mBase = m.M
	v362 = m.ExcPending
	if v362 != 0 {
		goto L1
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589024, 0, 4)))
	if v365 != 0 {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	v1242 = int32(129)
	goto L3
L63:
	;
	v385 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614424, 0, 8)))
	if v385 == int64(0) {
		goto L73
	} else {
		goto L74
	}
L64:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752080, 0, 4)))
	v375 = m.T0[v374].(func(*base.Module, int32) int32)(m, int32(1))
	mBase = m.M
	v376 = m.ExcPending
	if v376 != 0 {
		goto L1
	} else {
		goto L68
	}
L65:
	;
	v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746560, 0, 1))))
	if v367 != 0 {
		goto L64
	} else {
		goto L66
	}
L66:
	;
	v369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744976, 0, 1))))
	if v369 == int32(0) {
		goto L63
	} else {
		goto L67
	}
L67:
	;
	goto L64
L68:
	;
	if v375 != int32(-1) {
		goto L63
	} else {
		goto L69
	}
L69:
	;
	F__Z15sql_print_errorPKcz(m, int32(8648120), int32(0))
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L1
	} else {
		goto L70
	}
L70:
	;
	v1242 = int32(174)
	goto L3
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27549968, 0, 4))) = int32(0)
	v417 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18547164, 0, 1))))
	if v417 != 0 {
		goto L79
	} else {
		goto L80
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = int32(base.Ui32(v400) >> (uint(int32(10)) % 32))
	F__Z15sql_print_errorPKcz(m, int32(8796872), v14+int32(16))
	mBase = m.M
	v408 = m.ExcPending
	if v408 != 0 {
		goto L1
	} else {
		goto L78
	}
L73:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739268, 0, 4)))
	v400 = v389
	goto L72
L74:
	;
	goto L75
L75:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739268, 0, 4)))
	if v385 != int64(base.Ui64(int64(-9223372036854775807-1))>>(uint(base.I64_clz(v385))%64)) {
		v400 = v391
		goto L72
	} else {
		goto L76
	}
L76:
	;
	v397 = base.I64_rem_u_s(v385, base.I64_extend_i32_u(v391))
	if v397 == int64(0) {
		goto L71
	} else {
		goto L77
	}
L77:
	;
	v400 = v391
	goto L72
L78:
	;
	v1242 = int32(174)
	goto L3
L79:
	;
	v418 = int32(27400544)
	goto L81
L80:
	;
	v418 = int32(8827001)
	goto L81
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618848, 0, 4))) = v418
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749764, 0, 4)))
	if v422 != 0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v423 = v422
	goto L84
L83:
	;
	v423 = v418
	goto L84
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621200, 0, 4))) = v423
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v431 = v427 - int32(9) | int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550036, 0, 4))) = v431
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621300, 0, 4)))
	if v435&int32(-2) != int32(2) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v446 != int32(16384) {
		goto L88
	} else {
		goto L89
	}
L86:
	;
	v450 = v431
	goto L87
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27549972, 0, 4))) = v450
	F__ZN10Tablespace8set_pathEPKc(m, int32(27549952), v423)
	mBase = m.M
	v454 = m.ExcPending
	if v454 != 0 {
		goto L1
	} else {
		goto L91
	}
L88:
	;
	v449 = v427<<(uint(int32(6))%32) - int32(576)
	goto L90
L89:
	;
	v449 = int32(0)
	goto L90
L90:
	;
	v450 = v449
	goto L87
L91:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749768, 0, 4)))
	v459 = F__ZN13SysTablespace12parse_paramsEPKcb(m, int32(27549952), v457, int32(1))
	mBase = m.M
	v460 = m.ExcPending
	if v460 != 0 {
		goto L1
	} else {
		goto L92
	}
L92:
	;
	if v459 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749768, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 144, 4))) = v464
	F__Z15sql_print_errorPKcz(m, int32(8505856), v14+int32(144))
	mBase = m.M
	v470 = m.ExcPending
	if v470 != 0 {
		goto L1
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621200, 0, 4)))
	F__ZN10Tablespace8set_pathEPKc(m, int32(27550016), v474)
	mBase = m.M
	v476 = m.ExcPending
	if v476 != 0 {
		goto L1
	} else {
		goto L97
	}
L96:
	;
	v1242 = int32(174)
	goto L3
L97:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749772, 0, 4)))
	v481 = F__ZN13SysTablespace12parse_paramsEPKcb(m, int32(27550016), v479, int32(0))
	mBase = m.M
	v482 = m.ExcPending
	if v482 != 0 {
		goto L1
	} else {
		goto L98
	}
L98:
	;
	if v481 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749772, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 128, 4))) = v486
	F__Z15sql_print_errorPKcz(m, int32(8505802), v14+int32(128))
	mBase = m.M
	v492 = m.ExcPending
	if v492 != 0 {
		goto L1
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550020, 0, 4)))
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550024, 0, 4)))
	if v495 != v497 {
		goto L104
	} else {
		goto L105
	}
L102:
	;
	v1242 = int32(174)
	goto L3
L103:
	;
	if v586 != 0 {
		goto L125
	} else {
		goto L126
	}
L104:
	;
	v504 = v495
	goto L107
L105:
	;
	goto L106
L106:
	;
	v586 = int32(0)
	goto L103
L107:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 8, 4)))
	if v511 != 0 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	goto L106
L109:
	;
	v512 = F_strlen(m, v511)
	mBase = m.M
	v513 = v512
	goto L111
L110:
	;
	v513 = int32(0)
	goto L111
L111:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27549956, 0, 4)))
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27549960, 0, 4)))
	if v515 == v517 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v561 = v504 + int32(208)
	if v561 != v497 {
		v504 = v561
		goto L107
	} else {
		goto L124
	}
L113:
	;
	v519 = v515
	goto L114
L114:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519+int32(8))), 0, 4)))
	if v532 != 0 {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	v586 = int32(1)
	goto L103
L116:
	;
	v533 = F_strlen(m, v532)
	mBase = m.M
	v535 = v533
	goto L118
L117:
	;
	v535 = int32(0)
	goto L118
L118:
	;
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 4, 4)))
	v541 = m.T0[v540].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), v511, v513, v532, v535, int32(0))
	mBase = m.M
	v542 = m.ExcPending
	if v542 != 0 {
		goto L1
	} else {
		goto L119
	}
L119:
	;
	if v541 != 0 {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v544 = v519 + int32(208)
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27549960, 0, 4)))
	if v544 == v546 {
		goto L112
	} else {
		goto L123
	}
L121:
	;
	goto L122
L122:
	;
	goto L115
L123:
	;
	v519 = v544
	goto L114
L124:
	;
	goto L108
L125:
	;
	F__Z15sql_print_errorPKcz(m, int32(8849009), int32(0))
	mBase = m.M
	v590 = m.ExcPending
	if v590 != 0 {
		goto L1
	} else {
		goto L128
	}
L126:
	;
	goto L127
L127:
	;
	v592 = int32(27549952)
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v601 = int32(20) - v600
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27549952, 4, 4)))
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27549952, 8, 4)))
	if v602 != v603 {
		goto L130
	} else {
		goto L131
	}
L128:
	;
	v1242 = int32(174)
	goto L3
L129:
	;
	v631 = int32(27550016)
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v640 = int32(20) - v639
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550016, 4, 4)))
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550016, 8, 4)))
	if v641 != v642 {
		goto L137
	} else {
		goto L138
	}
L130:
	;
	v606 = v602
	goto L133
L131:
	;
	goto L132
L132:
	;
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27549952, 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27549952, 40, 4))) = v628 << (uint(v601) % 32)
	goto L129
L133:
	;
	v614 = v606 + int32(20)
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614)), 0, 4)))
	v616 = v615 << (uint(v601) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606+int32(24))), 0, 4))) = v616
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614)), 0, 4))) = v616
	v620 = v606 + int32(208)
	if v620 != v603 {
		v606 = v620
		goto L133
	} else {
		goto L135
	}
L134:
	;
	goto L132
L135:
	;
	goto L134
L136:
	;
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621204, 0, 4)))
	if v671 == int32(0) {
		goto L143
	} else {
		goto L144
	}
L137:
	;
	v645 = v641
	goto L140
L138:
	;
	goto L139
L139:
	;
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550016, 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550016, 40, 4))) = v667 << (uint(v640) % 32)
	goto L136
L140:
	;
	v653 = v645 + int32(20)
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 0, 4)))
	v655 = v654 << (uint(v640) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645+int32(24))), 0, 4))) = v655
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 0, 4))) = v655
	v659 = v645 + int32(208)
	if v659 != v642 {
		v645 = v659
		goto L140
	} else {
		goto L142
	}
L141:
	;
	goto L139
L142:
	;
	goto L141
L143:
	;
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618848, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621204, 0, 4))) = v676
	v678 = v676
	goto L145
L144:
	;
	v678 = v671
	goto L145
L145:
	;
	v679 = int32(59)
	v680 = F___strchrnul(m, v678, v679)
	mBase = m.M
	v682 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 1))))
	if v682 == v679 {
		goto L147
	} else {
		goto L148
	}
L146:
	;
	if v686 != 0 {
		goto L150
	} else {
		goto L151
	}
L147:
	;
	v686 = v680
	goto L149
L148:
	;
	v686 = int32(0)
	goto L149
L149:
	;
	goto L146
L150:
	;
	F__Z15sql_print_errorPKcz(m, int32(8409580), int32(0))
	mBase = m.M
	v690 = m.ExcPending
	if v690 != 0 {
		goto L1
	} else {
		goto L153
	}
L151:
	;
	goto L152
L152:
	;
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621256, 0, 4)))
	if v693 == int32(0) {
		goto L154
	} else {
		goto L155
	}
L153:
	;
	v1242 = int32(174)
	goto L3
L154:
	;
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618848, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621256, 0, 4))) = v698
	v700 = v698
	goto L156
L155:
	;
	v700 = v693
	goto L156
L156:
	;
	v701 = int32(59)
	v702 = F___strchrnul(m, v700, v701)
	mBase = m.M
	v704 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 0, 1))))
	if v704 == v701 {
		goto L158
	} else {
		goto L159
	}
L157:
	;
	if v708 != 0 {
		goto L161
	} else {
		goto L162
	}
L158:
	;
	v708 = v702
	goto L160
L159:
	;
	v708 = int32(0)
	goto L160
L160:
	;
	goto L157
L161:
	;
	F__Z15sql_print_errorPKcz(m, int32(8525913), int32(0))
	mBase = m.M
	v712 = m.ExcPending
	if v712 != 0 {
		goto L1
	} else {
		goto L164
	}
L162:
	;
	goto L163
L163:
	;
	v715 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27621336, 0, 8)))
	v717 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27621344, 0, 8)))
	if base.F64_lt(v715, v717) != 0 {
		goto L165
	} else {
		goto L166
	}
L164:
	;
	v1242 = int32(174)
	goto L3
L165:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 112, 8))) = v715
	F__Z17sql_print_warningPKcz(m, int32(8937263), v14+int32(112))
	mBase = m.M
	v724 = m.ExcPending
	if v724 != 0 {
		goto L1
	} else {
		goto L168
	}
L166:
	;
	goto L167
L167:
	;
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621324, 0, 4)))
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621328, 0, 4)))
	if v732 == int32(-1) {
		goto L170
	} else {
		goto L171
	}
L168:
	;
	v727 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27621336, 0, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27621344, 0, 8))) = v727
	goto L167
L169:
	;
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v758 != int32(16384) {
		goto L179
	} else {
		goto L180
	}
L170:
	;
	if base.Ui32(int32(2147483646)) < base.Ui32(v730) {
		goto L169
	} else {
		goto L173
	}
L171:
	;
	goto L172
L172:
	;
	if base.Ui32(v730) <= base.Ui32(v732) {
		goto L169
	} else {
		goto L177
	}
L173:
	;
	v738 = int32(2000)
	v740 = v730 << (uint(int32(1)) % 32)
	if base.Ui32(v740) <= base.Ui32(v738) {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v743 = v738
	goto L176
L175:
	;
	v743 = v740
	goto L176
L176:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621328, 0, 4))) = v743
	goto L169
L177:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 96, 4))) = v732
	F__Z17sql_print_warningPKcz(m, int32(8427382), v14+int32(96))
	mBase = m.M
	v751 = m.ExcPending
	if v751 != 0 {
		goto L1
	} else {
		goto L178
	}
L178:
	;
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621328, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621324, 0, 4))) = v754
	goto L169
L179:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 4))) = v758
	F__Z21sql_print_informationPKcz(m, int32(8427549), v14+int32(80))
	mBase = m.M
	v766 = m.ExcPending
	if v766 != 0 {
		goto L1
	} else {
		goto L182
	}
L180:
	;
	goto L181
L181:
	;
	v780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398020, 0, 4)))
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749776, 0, 4)))
	if base.Ui32(v782) <= base.Ui32(int32(9)) {
		goto L186
	} else {
		goto L187
	}
L182:
	;
	v767 = int32(27621224)
	v769 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27621224, 0, 8)))
	v772 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4))))
	v773 = int64(640) << (uint(v772) % 64)
	if base.Ui64(v773) < base.Ui64(v769) {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	v775 = v769
	goto L185
L184:
	;
	v775 = v773
	goto L185
L185:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27621224, 0, 8))) = v775
	goto L181
L186:
	;
	v786 = int32(300)
	v789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751900, 0, 4)))
	if base.Ui32(v780) <= base.Ui32(v789) {
		goto L189
	} else {
		goto L190
	}
L187:
	;
	v800 = v782
	goto L188
L188:
	;
	if base.Ui32(v800) <= base.Ui32(v780) {
		v816 = v800
		goto L198
	} else {
		goto L199
	}
L189:
	;
	v791 = v786
	goto L191
L190:
	;
	v791 = v789
	goto L191
L191:
	;
	if base.Ui32(v789) <= base.Ui32(int32(300)) {
		goto L192
	} else {
		goto L193
	}
L192:
	;
	v794 = v786
	goto L194
L193:
	;
	v794 = v791
	goto L194
L194:
	;
	v797 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621233, 0, 1))))
	if v797 != 0 {
		goto L195
	} else {
		goto L196
	}
L195:
	;
	v798 = v794
	goto L197
L196:
	;
	v798 = int32(300)
	goto L197
L197:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749776, 0, 4))) = v798
	v800 = v798
	goto L188
L198:
	;
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621208, 0, 4)))
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27549960, 0, 4)))
	v823 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27549956, 0, 4)))
	v825 = int32(208)
	v826 = base.I32_div_s(v821-v823, v825)
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550024, 0, 4)))
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550020, 0, 4)))
	v834 = base.I32_div_s(v829-v831, v825)
	v837 = v819 + v826 + v834 + int32(1)
	if base.Ui32(v837) <= base.Ui32(v816) {
		goto L203
	} else {
		goto L204
	}
L199:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 4))) = v780
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4))) = v800
	F__Z17sql_print_warningPKcz(m, int32(8428047), v14-int32(-64))
	mBase = m.M
	v808 = m.ExcPending
	if v808 != 0 {
		goto L1
	} else {
		goto L200
	}
L200:
	;
	v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749776, 0, 4)))
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751900, 0, 4)))
	if base.Ui32(v810) <= base.Ui32(v812) {
		v816 = v810
		goto L198
	} else {
		goto L201
	}
L201:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749776, 0, 4))) = v812
	v816 = v812
	goto L198
L202:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621320, 0, 4))) = v849
	v854 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27749780, 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744916, 0, 4))) = v854
	v858 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18547164, 0, 1))))
	v859 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744968, 0, 4))) = v858 ^ v859
	v863 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639624, 0, 4)))
	if v863&(v863-v859) != 0 {
		goto L207
	} else {
		goto L208
	}
L203:
	;
	v849 = v816
	goto L202
L204:
	;
	goto L205
L205:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 4))) = v837
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4))) = v819
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4))) = v816
	F__Z17sql_print_warningPKcz(m, int32(8423973), v14+int32(48))
	mBase = m.M
	v846 = m.ExcPending
	if v846 != 0 {
		goto L1
	} else {
		goto L206
	}
L206:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749776, 0, 4))) = v837
	v849 = v837
	goto L202
L207:
	;
	v868 = int32(1)
	goto L210
L208:
	;
	goto L209
L209:
	;
	v896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749784, 0, 4)))
	if v896 == int32(1) {
		goto L214
	} else {
		goto L215
	}
L210:
	;
	if base.Ui32(v868) < base.Ui32(v863) {
		v868 = v868 << (uint(int32(1)) % 32)
		goto L210
	} else {
		goto L212
	}
L211:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639624, 0, 4))) = v868
	goto L209
L212:
	;
	goto L211
L213:
	;
	v923 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621248, 0, 1))) = uint8(v923)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 211, 1))) = uint8(v923)
	v931 = F__ZN13SysTablespace15check_file_specEPbm(m, int32(27549952), v14+int32(211), int32(5242880))
	mBase = m.M
	v932 = m.ExcPending
	if v932 != 0 {
		goto L1
	} else {
		goto L222
	}
L214:
	;
	v900 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 18741616, 0, 2))) = uint16(v900)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746409, 0, 1))) = uint8(v900)
	goto L213
L215:
	;
	goto L216
L216:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v896) {
		goto L217
	} else {
		goto L218
	}
L217:
	;
	if v896 != int32(5) {
		goto L213
	} else {
		goto L220
	}
L218:
	;
	goto L219
L219:
	;
	v917 = int32(256)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 18741616, 0, 2))) = uint16(v917)
	v920 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746409, 0, 1))) = uint8(v920)
	goto L213
L220:
	;
	v910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589020, 0, 4)))
	if v910 == int32(0) {
		goto L213
	} else {
		goto L221
	}
L221:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589020, 0, 4))) = int32(2)
	goto L213
L222:
	;
	if v931 != 0 {
		goto L223
	} else {
		goto L224
	}
L223:
	;
	F__ZN10recv_sys_t8tmp_freeEv(m)
	mBase = m.M
	v934 = m.ExcPending
	if v934 != 0 {
		goto L1
	} else {
		goto L226
	}
L224:
	;
	goto L225
L225:
	;
	F_mariamem_init_mark(m, int32(8620125))
	mBase = m.M
	v954 = m.ExcPending
	if v954 != 0 {
		goto L1
	} else {
		goto L237
	}
L226:
	;
	v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741604, 0, 4)))
	if v936 != 0 {
		goto L227
	} else {
		goto L228
	}
L227:
	;
	F__ZN11fil_space_t5closeEv(m, v936)
	mBase = m.M
	v938 = m.ExcPending
	if v938 != 0 {
		goto L1
	} else {
		goto L230
	}
L228:
	;
	goto L229
L229:
	;
	F__ZN13SysTablespace8shutdownEv(m, int32(27549952))
	mBase = m.M
	v941 = m.ExcPending
	if v941 != 0 {
		goto L1
	} else {
		goto L231
	}
L230:
	;
	goto L229
L231:
	;
	v942 = int32(1)
	v944 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27550062, 0, 1))))
	if v944 == v942 {
		goto L232
	} else {
		goto L233
	}
L232:
	;
	F__ZN10Tablespace12delete_filesEv(m)
	mBase = m.M
	v948 = m.ExcPending
	if v948 != 0 {
		goto L1
	} else {
		goto L235
	}
L233:
	;
	goto L234
L234:
	;
	F__ZN13SysTablespace8shutdownEv(m, int32(27550016))
	mBase = m.M
	v951 = m.ExcPending
	if v951 != 0 {
		goto L1
	} else {
		goto L236
	}
L235:
	;
	goto L234
L236:
	;
	v1242 = v942
	goto L3
L237:
	;
	v955 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 211, 1))))
	v956 = F__Z9srv_startb(m, v955)
	mBase = m.M
	v957 = m.ExcPending
	if v957 != 0 {
		goto L1
	} else {
		goto L238
	}
L238:
	;
	if v956 != 0 {
		goto L239
	} else {
		goto L240
	}
L239:
	;
	F__Z15innodb_shutdownv(m)
	mBase = m.M
	v959 = m.ExcPending
	if v959 != 0 {
		goto L1
	} else {
		goto L242
	}
L240:
	;
	goto L241
L241:
	;
	F_mariamem_init_mark(m, int32(8620034))
	mBase = m.M
	v981 = m.ExcPending
	if v981 != 0 {
		goto L1
	} else {
		goto L254
	}
L242:
	;
	F__ZN10recv_sys_t8tmp_freeEv(m)
	mBase = m.M
	v961 = m.ExcPending
	if v961 != 0 {
		goto L1
	} else {
		goto L243
	}
L243:
	;
	v963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741604, 0, 4)))
	if v963 != 0 {
		goto L244
	} else {
		goto L245
	}
L244:
	;
	F__ZN11fil_space_t5closeEv(m, v963)
	mBase = m.M
	v965 = m.ExcPending
	if v965 != 0 {
		goto L1
	} else {
		goto L247
	}
L245:
	;
	goto L246
L246:
	;
	F__ZN13SysTablespace8shutdownEv(m, int32(27549952))
	mBase = m.M
	v968 = m.ExcPending
	if v968 != 0 {
		goto L1
	} else {
		goto L248
	}
L247:
	;
	goto L246
L248:
	;
	v969 = int32(1)
	v971 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27550062, 0, 1))))
	if v971 == v969 {
		goto L249
	} else {
		goto L250
	}
L249:
	;
	F__ZN10Tablespace12delete_filesEv(m)
	mBase = m.M
	v975 = m.ExcPending
	if v975 != 0 {
		goto L1
	} else {
		goto L252
	}
L250:
	;
	goto L251
L251:
	;
	F__ZN13SysTablespace8shutdownEv(m, int32(27550016))
	mBase = m.M
	v978 = m.ExcPending
	if v978 != 0 {
		goto L1
	} else {
		goto L253
	}
L252:
	;
	goto L251
L253:
	;
	v1242 = v969
	goto L3
L254:
	;
	v984 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746558, 0, 1))) = uint8(v984)
	v989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v991 = int64(640) << (uint(base.I64_extend_i32_u(v989)) % 64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18756760, 0, 8))) = v991
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18756752, 0, 8))) = v991
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18756768, 0, 8))) = int64(1) << (uint(base.I64_extend_i32_u(v989+int32(32))) % 64)
	v1002 = int32(27749756)
	v1004 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749756, 0, 4)))
	v1006 = F__Z24buf_LRU_old_ratio_updatejb(m, v1004, v984)
	mBase = m.M
	v1007 = m.ExcPending
	if v1007 != 0 {
		goto L1
	} else {
		goto L255
	}
L255:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749756, 0, 4))) = v1006
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746720, 0, 4))) = int32(0)
	v1017 = m.G0
	v1019 = v1017 - int32(32)
	v1021 = v1019 + int32(16)
	v1022 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1021)), 0, 8))) = v1022
	v1025 = v1019 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 0, 8))) = v1022
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1019)), 8, 8))) = v1022
	v1030 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1019)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746696, 0, 8))) = v1030
	v1034 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1021)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746704, 0, 8))) = v1034
	v1038 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746712, 0, 8))) = v1038
	goto L258
L256:
	;
	v1044 = int32(0)
	base.MemoryFill(m, int32(27550640), v1044, int32(18816))
	v1048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749760, 0, 4)))
	if v1048 == v1044 {
		goto L260
	} else {
		goto L261
	}
L258:
	;
	goto L259
L259:
	;
	goto L256
L260:
	;
	v1153 = int32(0)
	v1157 = v1153
	v1159 = v1153
	v1160 = int32(18634748)
	goto L293
L261:
	;
	v1052 = v14 + int32(212)
	if v1048 != 0 {
		v1056 = v1048
		goto L263
	} else {
		goto L264
	}
L262:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 220, 4))) = v1079
	if v1079 == int32(0) {
		goto L260
	} else {
		goto L272
	}
L263:
	;
	v1058 = F_strspn(m, v1056, int32(8864752))
	mBase = m.M
	v1059 = v1058 + v1056
	v1060 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1059)), 0, 1))))
	if v1060 == int32(0) {
		goto L266
	} else {
		goto L267
	}
L264:
	;
	v1054 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1052)), 0, 4)))
	if v1054 != 0 {
		v1056 = v1054
		goto L263
	} else {
		goto L265
	}
L265:
	;
	v1079 = int32(0)
	goto L262
L266:
	;
	v1063 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1052)), 0, 4))) = v1063
	v1079 = v1063
	goto L262
L267:
	;
	goto L268
L268:
	;
	v1067 = F_strcspn(m, v1059, int32(8864752))
	mBase = m.M
	v1068 = v1067 + v1059
	v1069 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1068)), 0, 1))))
	if v1069 != 0 {
		goto L269
	} else {
		goto L270
	}
L269:
	;
	v1070 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1068)), 0, 1))) = uint8(v1070)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1052)), 0, 4))) = v1068 + int32(1)
	v1079 = v1059
	goto L262
L270:
	;
	goto L271
L271:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1052)), 0, 4))) = int32(0)
	v1079 = v1059
	goto L262
L272:
	;
	v1084 = v1079
	goto L273
L273:
	;
	v1094 = F__ZL27innodb_monitor_valid_bynamePKc(m, v1084)
	mBase = m.M
	v1095 = m.ExcPending
	if v1095 != 0 {
		goto L1
	} else {
		goto L276
	}
L274:
	;
	goto L260
L275:
	;
	v1113 = v14 + int32(212)
	goto L284
L276:
	;
	if v1094 == int32(0) {
		goto L277
	} else {
		goto L278
	}
L277:
	;
	v1098 = int32(0)
	F__ZL21innodb_monitor_updateP3THDPvPKv12mon_option_t(m, v1098, v1098, v14+int32(220), int32(1))
	mBase = m.M
	v1104 = m.ExcPending
	if v1104 != 0 {
		goto L1
	} else {
		goto L280
	}
L278:
	;
	goto L279
L279:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = v1084
	F__Z17sql_print_warningPKcz(m, int32(8909778), v14+int32(32))
	mBase = m.M
	v1110 = m.ExcPending
	if v1110 != 0 {
		goto L1
	} else {
		goto L281
	}
L280:
	;
	goto L275
L281:
	;
	goto L275
L282:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 220, 4))) = v1140
	if v1140 != 0 {
		v1084 = v1140
		goto L273
	} else {
		goto L292
	}
L283:
	;
	v1119 = F_strspn(m, v1115, int32(8864752))
	mBase = m.M
	v1120 = v1119 + v1115
	v1121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 0, 1))))
	if v1121 == int32(0) {
		goto L286
	} else {
		goto L287
	}
L284:
	;
	v1115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1113)), 0, 4)))
	if v1115 != 0 {
		goto L283
	} else {
		goto L285
	}
L285:
	;
	v1140 = int32(0)
	goto L282
L286:
	;
	v1124 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1113)), 0, 4))) = v1124
	v1140 = v1124
	goto L282
L287:
	;
	goto L288
L288:
	;
	v1128 = F_strcspn(m, v1120, int32(8864752))
	mBase = m.M
	v1129 = v1128 + v1120
	v1130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1129)), 0, 1))))
	if v1130 != 0 {
		goto L289
	} else {
		goto L290
	}
L289:
	;
	v1131 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1129)), 0, 1))) = uint8(v1131)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1113)), 0, 4))) = v1129 + int32(1)
	v1140 = v1120
	goto L282
L290:
	;
	goto L291
L291:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1113)), 0, 4))) = int32(0)
	v1140 = v1120
	goto L282
L292:
	;
	goto L274
L293:
	;
	v1167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 0, 1))))
	if v1167&int32(32) != 0 {
		goto L295
	} else {
		goto L296
	}
L294:
	;
	v1242 = int32(0)
	goto L3
L295:
	;
	v1177 = base.AtomicRmwOr32(m, int32(base.Ui32(v1159)>>(uint(int32(3))%32))&int32(536870908), int32(27569456), int32(1)<<(uint(v1159)%32))
	v1179 = v1157 + int32(27550728)
	v1180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1179)), 0, 4)))
	if v1180 != 0 {
		goto L298
	} else {
		goto L299
	}
L296:
	;
	goto L297
L297:
	;
	v1239 = v1157 + int32(96)
	if v1239 != int32(18816) {
		v1157 = v1239
		v1159 = v1159 + int32(1)
		v1160 = v1160 + int32(24)
		goto L293
	} else {
		goto L306
	}
L298:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1179)), 0, 4))) = int32(1)
	v1212 = m.G0
	v1214 = v1212 - int32(16)
	m.G0 = v1214
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 8, 8))) = int64(0)
	v1219 = int64(1000000000)
	v1222 = F___wasi_clock_time_get(m, int32(0), v1219, v1214+int32(8))
	mBase = m.M
	v1223 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 8, 8)))
	v1225 = base.I64_div_u_s(v1223, v1219)
	goto L304
L299:
	;
	v1182 = v1157 + int32(27550680)
	v1183 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1182)), 0, 8)))
	if v1183 != int64(0) {
		goto L298
	} else {
		goto L300
	}
L300:
	;
	v1187 = v1157 + int32(27550672)
	v1188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1187)), 0, 8)))
	if v1188 != int64(0) {
		goto L298
	} else {
		goto L301
	}
L301:
	;
	v1193 = int64(9223372036854775807)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1157+int32(27550704))), 0, 8))) = v1193
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1182)), 0, 8))) = v1193
	v1199 = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1157+int32(27550696))), 0, 8))) = v1199
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1187)), 0, 8))) = v1199
	goto L298
L302:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1157+int32(27550640))), 0, 8))) = v1225
	goto L297
L304:
	;
	goto L305
L305:
	;
	m.G0 = v1214 + int32(16)
	goto L302
L306:
	;
	goto L294
}
func F__ZL11sort_keyusePKvS0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v21 int64
	_ = v21
	var v22 int64
	_ = v22
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int64
	_ = v35
	var v36 int64
	_ = v36
	var v38 int64
	_ = v38
	var v40 int64
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 460, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 460, 4)))
	if v8 != v10 {
		return v8 - v10
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
		if v14 != v15 {
			return v14 - v15
		} else {
			if v14 != int32(64) {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				if v30 != v31 {
					return v30 - v31
				} else {
					v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
					v36 = int64(-4611686018427387905)
					v38 = int64(0)
					v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
					v45 = base.B2i32(v35&v36 != v38) - base.B2i32(v40&v36 != v38)
					if v45 != 0 {
						v53 = v45
					} else {
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v47 = int32(2)
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
						v53 = v46&v47 - v49&v47
					}
					return v53
				}
			} else {
				v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
				v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
				if v21 == v22 {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					if v30 != v31 {
						return v30 - v31
					} else {
						v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
						v36 = int64(-4611686018427387905)
						v38 = int64(0)
						v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
						v45 = base.B2i32(v35&v36 != v38) - base.B2i32(v40&v36 != v38)
						if v45 != 0 {
							v53 = v45
						} else {
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							v47 = int32(2)
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
							v53 = v46&v47 - v49&v47
						}
						return v53
					}
				} else {
					return base.I32_wrap_i64(v21) - base.I32_wrap_i64(v22)
				}
			}
		}
	}
}
func F__ZL11spike_errnoP6st_vio(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	return v2
}

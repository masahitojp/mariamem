package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z7fts_addP15fts_trx_table_tP13fts_trx_row_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int64
	_ = v62
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v74 int32
	_ = v74
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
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
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v212 int64
	_ = v212
	var v214 int64
	_ = v214
	var v216 int64
	_ = v216
	var v219 int64
	_ = v219
	var v221 int64
	_ = v221
	var v223 int64
	_ = v223
	var v225 int64
	_ = v225
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v284 int32
	_ = v284
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v302 int32
	_ = v302
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v316 int64
	_ = v316
	var v318, v318__h uint64
	_, _ = v318, v318__h
	var v328 int32
	_ = v328
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v348 int32
	_ = v348
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v424 int32
	_ = v424
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v464 int32
	_ = v464
	var v469 int32
	_ = v469
	var v484 int32
	_ = v484
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v515 int32
	_ = v515
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v558 int32
	_ = v558
	var v571 int32
	_ = v571
	var v575 int32
	_ = v575
	var v579 int32
	_ = v579
	var v582 int64
	_ = v582
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v612 int32
	_ = v612
	var v614, v614__h uint64
	_, _ = v614, v614__h
	var v615 int32
	_ = v615
	var v620 int32
	_ = v620
	var v623 int32
	_ = v623
	var v626 int32
	_ = v626
	var v628 int32
	_ = v628
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v638 int32
	_ = v638
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v651 int32
	_ = v651
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v674 int32
	_ = v674
	var v680 int32
	_ = v680
	var v696 int32
	_ = v696
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v706 int32
	_ = v706
	var v709 int32
	_ = v709
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v740 int32
	_ = v740
	var v743 int32
	_ = v743
	var v748 int32
	_ = v748
	var v754 int32
	_ = v754
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v781 int32
	_ = v781
	var v783 int32
	_ = v783
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v791 int32
	_ = v791
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v814 int32
	_ = v814
	var v815 int32
	_ = v815
	var v819 int32
	_ = v819
	var v821 int32
	_ = v821
	var v823 int32
	_ = v823
	var v827 int32
	_ = v827
	var v829 int32
	_ = v829
	var v831 int32
	_ = v831
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v841 int32
	_ = v841
	var v845 int32
	_ = v845
	var v855 int32
	_ = v855
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v863 int32
	_ = v863
	var v864 int32
	_ = v864
	var v874 int32
	_ = v874
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v882 int32
	_ = v882
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v916 int32
	_ = v916
	var v920 int32
	_ = v920
	var v922 int32
	_ = v922
	var v923 int32
	_ = v923
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v926 int32
	_ = v926
	var v927 int32
	_ = v927
	var v928 int32
	_ = v928
	var v931 int32
	_ = v931
	var v933 int32
	_ = v933
	var v935 int32
	_ = v935
	var v936 int32
	_ = v936
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v939 int32
	_ = v939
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
	var v948 int32
	_ = v948
	var v951 int32
	_ = v951
	var v952 int32
	_ = v952
	var v953 int32
	_ = v953
	var v957 int32
	_ = v957
	var v959 int32
	_ = v959
	var v961 int32
	_ = v961
	var v964 int32
	_ = v964
	var v965 int32
	_ = v965
	var v966 int32
	_ = v966
	var v967 int32
	_ = v967
	var v968 int32
	_ = v968
	var v970 int32
	_ = v970
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v976 int32
	_ = v976
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v986 int32
	_ = v986
	var v987 int32
	_ = v987
	var v990 int32
	_ = v990
	var v991 int32
	_ = v991
	var v996 int32
	_ = v996
	var v997 int32
	_ = v997
	var v999 int32
	_ = v999
	var v1000 int64
	_ = v1000
	var v1004 int32
	_ = v1004
	var v1006 int32
	_ = v1006
	var v1007 int32
	_ = v1007
	var v1008 int32
	_ = v1008
	var v1011 int32
	_ = v1011
	var v1012 int32
	_ = v1012
	var v1016 int32
	_ = v1016
	var v1025 int32
	_ = v1025
	var v1028 int32
	_ = v1028
	var v1030 int32
	_ = v1030
	var v1033 int32
	_ = v1033
	var v1036 int32
	_ = v1036
	var v1037 int32
	_ = v1037
	var v1040 int32
	_ = v1040
	var v1043 int32
	_ = v1043
	var v1044 int32
	_ = v1044
	var v1045 int32
	_ = v1045
	var v1049 int32
	_ = v1049
	var v1055 int32
	_ = v1055
	var v1058 int32
	_ = v1058
	var v1060 int32
	_ = v1060
	var v1062 int32
	_ = v1062
	var v1063 int32
	_ = v1063
	var v1065 int32
	_ = v1065
	var v1066 int32
	_ = v1066
	var v1067 int32
	_ = v1067
	var v1070 int32
	_ = v1070
	var v1077 int32
	_ = v1077
	var v1078 int32
	_ = v1078
	var v1093 int32
	_ = v1093
	var v1110 int32
	_ = v1110
	var v1113 int32
	_ = v1113
	var v1117 int32
	_ = v1117
	var v1119 int32
	_ = v1119
	var v1123 int32
	_ = v1123
	var v1124 int32
	_ = v1124
	var v1125 int32
	_ = v1125
	var v1132 int32
	_ = v1132
	var v1133 int32
	_ = v1133
	var v1134 int32
	_ = v1134
	var v1135 int32
	_ = v1135
	var v1136 int32
	_ = v1136
	var v1137 int32
	_ = v1137
	var v1139 int32
	_ = v1139
	var v1142 int32
	_ = v1142
	var v1143 int32
	_ = v1143
	var v1170 int32
	_ = v1170
	var v1172 int32
	_ = v1172
	var v1206 int32
	_ = v1206
	var v1208 int32
	_ = v1208
	var v1237 int32
	_ = v1237
	var v1238 int32
	_ = v1238
	var v1242 int32
	_ = v1242
	var v1246 int32
	_ = v1246
	var v1249 int64
	_ = v1249
	var v1251 int32
	_ = v1251
	var v1252 int32
	_ = v1252
	var v1253 int32
	_ = v1253
	var v1280 int32
	_ = v1280
	var v1282 int32
	_ = v1282
	var v1311 int32
	_ = v1311
	var v1312 int32
	_ = v1312
	var v1313 int32
	_ = v1313
	var v1314 int32
	_ = v1314
	var v1316 int32
	_ = v1316
	var v1317 int32
	_ = v1317
	var v1318 int32
	_ = v1318
	var v1319 int32
	_ = v1319
	var v1323 int32
	_ = v1323
	var v1324 int32
	_ = v1324
	var v1327 int32
	_ = v1327
	var v1328 int32
	_ = v1328
	var v1331 int32
	_ = v1331
	var v1332 int32
	_ = v1332
	var v1333 int64
	_ = v1333
	var v1352 int32
	_ = v1352
	var v1369 int32
	_ = v1369
	var v1370 int64
	_ = v1370
	var v1374 int32
	_ = v1374
	v3 = int32(0)
	v28 = m.G0
	v30 = v28 - int32(1136)
	m.G0 = v30
	goto L2
L1:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v32) < base.Ui32(int32(2)) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v1369 = int32(m.ExcTag)
	v1370 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v30
	F__ZN5mtr_tD2Ev(m, v1352)
	mBase = m.M
	v1374 = m.ExcPending
	if v1374 != 0 {
		goto L230
	} else {
		goto L231
	}
L5:
	;
	F__ZN5mtr_t6commitEv(m, v38)
	mBase = m.M
	v1237 = m.ExcPending
	if v1237 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L211
	}
L6:
	;
	F__ZN2ib5fatalD2Ev(m, v797)
	mBase = m.M
	v1208 = m.ExcPending
	if v1208 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L210
	}
L7:
	;
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	goto L10
L8:
	;
	goto L9
L9:
	;
	goto L206
L10:
	;
	v38 = v30 + int32(264)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v41 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 688, 4))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 160, 4))) = v41
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4))) = v40
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4))) = v30 + int32(296)
	v55 = v30 + int32(428)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 176, 4))) = v55
	v58 = v30 + int32(436)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 168, 4))) = v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 164, 4))) = v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 172, 4))) = v55
	goto L13
L11:
	;
	v62 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 184, 8))) = v62
	v64, v64__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v30, int32(168), v64, v64__h)
	base.Simd_p_v128_store(m, v30, int32(152), v64, v64__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 200, 8))) = v62
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 192, 8))) = int64(34359738368)
	v74 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 208, 4))) = v74
	base.Simd_p_v128_store(m, v30, int32(216), v64, v64__h)
	base.Simd_p_v128_store(m, v30, int32(232), v64, v64__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 248, 4))) = v74
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 340, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	if v87&int32(1) == v74 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L11
L14:
	;
	F__Z14fts_init_indexP12dict_table_tb(m, v84, int32(0))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 120, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 4)))
	if v96 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L16
L18:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8675994), int32(8574831), int32(130))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 16, 4)))
	v108 = int32(0)
	v111 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v108, int32(512), v108)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L22
	}
L21:
	;
	goto L1
L22:
	;
	if v111 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 4))) = v111
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4))) = v111
	goto L25
L24:
	;
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 260, 4))) = v111
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 84, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 92, 4)))
	v124 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 688, 4))) = v124
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 160, 4))) = v124
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 2))) = uint16(v124)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = v124
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4))) = v124
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 712, 4))) = v124
	v141 = v30 + int32(428)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 176, 4))) = v141
	v144 = v30 + int32(436)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 168, 4))) = v144
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 164, 4))) = v144
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 172, 4))) = v141
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 6, 1))))
	v150 = v148 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 6, 1))) = uint8(v150)
	goto L26
L26:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 260, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 8, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+int32(24))), 0, 4)))
	v157 = int32(20)
	v158 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 76, 2))))
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(78))), 0, 1))))
	v166 = (v158 | v161<<(uint(int32(16))%32)) & int32(1048575)
	v169 = v157 << (uint(base.B2i32(v166 != int32(0))) % 32)
	v173 = (v169 + v157) & int32(120)
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+int32(36))), 0, 4)))
	v177 = v173 + v176
	if base.Ui32(v156) < base.Ui32(v177) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v181 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v152, v169+int32(16))
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L30
	}
L28:
	;
	v187 = v153
	v188 = v176
	v189 = v177
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+int32(36))), 0, 4))) = v189
	v193 = v187 + v188
	v194 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 6, 2))) = uint16(v194)
	if v166 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181+int32(36))), 0, 4)))
	v187 = v181
	v188 = v185
	v189 = v185 + v173
	goto L29
L31:
	;
	v198 = int32(2)
	goto L33
L32:
	;
	v198 = int32(1)
	goto L33
L33:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 2, 2))) = uint16(v198)
	v200 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 1))) = uint8(v200)
	v202 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 32, 1))) = uint8(v202)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 12, 4))) = v200
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 8, 4))) = v193 + int32(16)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 4, 2))) = uint16(v198)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 28, 4))) = int32(1792)
	v212 = int64(56)
	v214 = int64(65280)
	v216 = int64(40)
	v219 = int64(16711680)
	v221 = int64(24)
	v223 = int64(4278190080)
	v225 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 144, 8))) = v35<<(uint(v212)%64) | v35&v214<<(uint(v216)%64) | (v35&v219<<(uint(v221)%64) | v35&v223<<(uint(v225)%64)) | (int64(base.Ui64(v35)>>(uint(v225)%64))&v223 | int64(base.Ui64(v35)>>(uint(v221)%64))&v219 | (int64(base.Ui64(v35)>>(uint(v216)%64))&v214 | int64(base.Ui64(v35)>>(uint(v212)%64))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 24, 4))) = int32(8)
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 20, 1))))
	v252 = v250 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 20, 1))) = uint8(v252)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 16, 4))) = v30 + int32(144)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 152, 4))) = v122
	if v166 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 8, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 40, 4)))
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 12, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 36, 1))) = uint8(v261)
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 40, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 12, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 32, 4))) = v265
	v267 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 76, 2))))
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(78))), 0, 1))))
	v273 = v267 | v270<<(uint(int32(16))%32)
	if v273&int32(1048575) == int32(0) {
		goto L38
	} else {
		goto L39
	}
L35:
	;
	goto L36
L36:
	;
	v302 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 196, 4))) = v302
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 240, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 232, 8))) = int64(17179869187)
	v312 = F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t(m, v30+int32(152), v193, int32(4), v302, v38)
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L41
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 20, 4))) = v291
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 28, 4))) = v292
	v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 24, 1))))
	v297 = v295 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 24, 1))) = uint8(v297)
	goto L36
L38:
	;
	v291 = int32(16875155)
	v292 = int32(7)
	goto L37
L39:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 52, 4)))
	v284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278+v273&int32(1023)*int32(20))), 4, 1))))
	if v284 != int32(6) {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v291 = int32(16875147)
	v292 = int32(8)
	goto L37
L41:
	;
	if v312 != 0 {
		goto L5
	} else {
		goto L42
	}
L42:
	;
	v314 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 180, 2))))
	if v314 != v198 {
		goto L5
	} else {
		goto L43
	}
L43:
	;
	v316 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 72, 8))) = v316
	v318, v318__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v30, int32(56), v318, v318__h)
	base.Simd_p_v128_store(m, v30, int32(40), v318, v318__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 88, 8))) = v316
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 80, 8))) = int64(34359738368)
	v328 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 96, 4))) = v328
	base.Simd_p_v128_store(m, v30, int32(104), v318, v318__h)
	base.Simd_p_v128_store(m, v30, int32(120), v318, v318__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 136, 4))) = v328
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 156, 4)))
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	switch v338&(v340-int32(1))&int32(65535) - int32(99) {
	case 0, 2:
		goto L5
	default:
		goto L44
	}
L44:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 36, 4)))
	v354 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+v348&int32(1)-int32(6))), 0, 1))))
	if v354&int32(32) != 0 {
		goto L5
	} else {
		goto L45
	}
L45:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 120, 4)))
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357+int32(8))), 0, 4)))
	v361 = base.B2i32(v122 == v123)
	if v122 == v123 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v515 = v338
	v523 = v30 + int32(152)
	goto L48
L47:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 260, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 8, 4)))
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365+int32(24))), 0, 4)))
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+int32(28))), 0, 4)))
	v375 = int32(base.Ui32(v371)>>(uint(int32(10))%32)) & int32(1023)
	v376 = int32(20)
	v377 = v375 * v376
	v381 = (v377 + v376) & int32(65528)
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365+int32(36))), 0, 4)))
	v385 = v381 + v384
	if base.Ui32(v368) < base.Ui32(v385) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 32, 4)))
	v533 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v515, v123, int32(0), int32(base.Ui32(v525)>>(uint(int32(20))%32))&int32(1023), int32(-1), v30+int32(260))
	mBase = m.M
	v534 = m.ExcPending
	if v534 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L66
	}
L49:
	;
	v389 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v364, v377+int32(16))
	mBase = m.M
	v390 = m.ExcPending
	if v390 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L52
	}
L50:
	;
	v395 = v365
	v396 = v384
	v397 = v385
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395+int32(36))), 0, 4))) = v397
	v401 = v395 + v396
	v402 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 6, 2))) = uint16(v402)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 2, 2))) = uint16(v375)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 1))) = uint8(v402)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 12, 4))) = v402
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 8, 4))) = v401 + int32(16)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 4, 2))) = uint16(v375)
	if v375 != 0 {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389+int32(36))), 0, 4)))
	v395 = v389
	v396 = v393
	v397 = v393 + v381
	goto L51
L53:
	;
	F__Z26row_build_row_ref_in_tupleP8dtuple_tPKhPK12dict_index_tPt(m, v401, v338, v122, int32(0))
	mBase = m.M
	v498 = m.ExcPending
	if v498 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L63
	}
L54:
	;
	v424 = v375
	v428 = v402
	v429 = int32(16)
	goto L57
L55:
	;
	goto L56
L56:
	;
	goto L53
L57:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 8, 4)))
	v434 = v433 + v429
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 40, 4)))
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435+v428)), 0, 4)))
	v438 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 4, 1))))
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 4)))
	v442 = v438 | v439&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 4))) = v442
	v445 = v434 - int32(4)
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 4))) = v446
	v450 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 5, 2))))
	v453 = v442&int32(-16776961) | v450<<(uint(int32(8))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 4))) = v453
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 4, 4)))
	v460 = v453&int32(-117440513) | v457&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 4))) = v460
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 4))) = v460&int32(-939524097) | v464&int32(939524096)
	v469 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 25, 1))))
	if v469&int32(16) == int32(0) {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	goto L56
L59:
	;
	v484 = v424 - int32(1)
	if v484 != 0 {
		v424 = v484
		v428 = v428 + int32(12)
		v429 = v429 + int32(20)
		goto L57
	} else {
		goto L62
	}
L60:
	;
	if v438 != int32(14) {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 4))) = v446 | int32(2048)
	goto L59
L62:
	;
	goto L58
L63:
	;
	v499 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 84, 4))) = v499
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 40, 4))) = v123
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 128, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 120, 8))) = int64(17179869187)
	v510 = F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t(m, v30+int32(40), v401, int32(4), v499, v38)
	mBase = m.M
	v511 = m.ExcPending
	if v511 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L64
	}
L64:
	;
	if v510 != 0 {
		goto L5
	} else {
		goto L65
	}
L65:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 44, 4)))
	v515 = v512
	v523 = v30 + int32(40)
	goto L48
L66:
	;
	v536 = v360 - int32(1)
	v537 = int32(4)
	v558 = v3
	goto L67
L67:
	;
	if base.Ui32(v360) <= base.Ui32(v558) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	if v122 == v123 {
		goto L5
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 120, 4)))
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 8, 4)))
	if base.Ui32(v585) <= base.Ui32(v558) {
		goto L77
	} else {
		goto L78
	}
L72:
	;
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 92, 4)))
	if v571 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	goto L5
L74:
	;
	F_dlfree(m, v571)
	mBase = m.M
	goto L73
L75:
	;
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v575 == int32(0) {
		goto L74
	} else {
		goto L76
	}
L76:
	;
	v579 = F_malloc_usable_size(m, v571)
	mBase = m.M
	v582 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v579))
	goto L74
L77:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8675994), int32(8574831), int32(130))
	mBase = m.M
	v591 = m.ExcPending
	if v591 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 4, 4)))
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 16, 4)))
	v595 = v592 + v593*v558
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 0, 4)))
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 4)))
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 16, 4)))
	v599 = int32(0)
	v602 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v599, int32(32), v599)
	mBase = m.M
	v603 = m.ExcPending
	if v603 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L81
	}
L80:
	;
	goto L1
L81:
	;
	if v602 != 0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 8, 4))) = v602
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 4, 4))) = v602
	goto L84
L83:
	;
	goto L84
L84:
	;
	v612 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 32, 4))) = v612
	v614, v614__h = 0x0, 0x0
	v615 = int32(16)
	base.Simd_p_v128_store(m, v30, v615, v614, v614__h)
	base.Simd_p_v128_store(m, v30, v612, v614, v614__h)
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 8, 4)))
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620+int32(24))), 0, 4)))
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620+int32(36))), 0, 4)))
	v628 = v626 + v615
	if base.Ui32(v623) < base.Ui32(v628) {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 4, 4))) = int32(12399)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 12, 4))) = v602
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 8, 4))) = int32(12400)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 0, 4))) = int32(12401)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 4))) = v651
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 0, 4)))
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 0, 4)))
	v662 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 32, 2))))
	if v662&int32(1023) != 0 {
		goto L91
	} else {
		goto L92
	}
L86:
	;
	v632 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v602, int32(16))
	mBase = m.M
	v633 = m.ExcPending
	if v633 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L89
	}
L87:
	;
	v641 = v620
	v642 = v626
	v643 = v628
	goto L88
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641+int32(36))), 0, 4))) = v643
	v651 = v641 + v642
	goto L85
L89:
	;
	if v632 == int32(0) {
		v651 = int32(0)
		goto L85
	} else {
		goto L90
	}
L90:
	;
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632+int32(36))), 0, 4)))
	v641 = v632
	v642 = v638
	v643 = v638 + int32(16)
	goto L88
L91:
	;
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 4, 4)))
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 44, 4)))
	v667 = int32(0)
	v674 = v667
	v680 = v667
	goto L94
L92:
	;
	goto L93
L93:
	;
	v916 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
	if v916 == int32(0) {
		v1132 = v558
		goto L142
	} else {
		goto L143
	}
L94:
	;
	v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 40, 4)))
	v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696+v674*int32(12))), 0, 4)))
	v701 = int32(-1)
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 28, 4)))
	v706 = int32(base.Ui32(v702)>>(uint(int32(20))%32)) & int32(1023)
	if v706 == int32(0) {
		v754 = v701
		goto L96
	} else {
		goto L97
	}
L95:
	;
	goto L93
L96:
	;
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 0, 4)))
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 20, 4)))
	if v778 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L97:
	;
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 40, 4)))
	v711 = v709
	v712 = int32(0)
	goto L98
L98:
	;
	v740 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711+int32(8))), 0, 2))))
	if v740&int32(4095) != 0 {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	v754 = v701
	goto L96
L100:
	;
	v748 = v712 + int32(1)
	if v706 != v748 {
		v711 = v711 + int32(12)
		v712 = v748
		goto L98
	} else {
		goto L103
	}
L101:
	;
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 4)))
	if v743 != v700 {
		goto L100
	} else {
		goto L102
	}
L102:
	;
	v754 = v712
	goto L96
L103:
	;
	goto L99
L104:
	;
	v781 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 2, 2))))
	v783 = v781 & int32(32767)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1128, 4))) = v783
	v786 = F_get_charset(m, v783, int32(16))
	mBase = m.M
	v787 = m.ExcPending
	if v787 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	v819 = v754 << (uint(int32(1)) % 32)
	v821 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533+int32(6)+v819)), 0, 2))))
	v823 = v821 & int32(49152)
	if v823 == int32(16384) {
		goto L119
	} else {
		goto L120
	}
L107:
	;
	if v786 == int32(0) {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v791 = v30 + int32(988)
	base.MemoryFill(m, v791, int32(0), int32(140))
	v797 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v791)
	mBase = m.M
	v798 = m.ExcPending
	if v798 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L111
	}
L109:
	;
	goto L110
L110:
	;
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 20, 4))) = v786
	goto L106
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1132, 4))) = int32(8919445)
	goto L112
L112:
	;
	v803 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v797, v30+int32(1132))
	mBase = m.M
	v804 = m.ExcPending
	if v804 != 0 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	m.ExcPending = 0
	m.G0 = v30
	F__ZN2ib5fatalD2Ev(m, v797)
	mBase = m.M
	v814 = m.ExcPending
	if v814 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L117
	}
L115:
	;
	v807 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v803, v30+int32(1128))
	mBase = m.M
	v808 = m.ExcPending
	if v808 != 0 {
		goto L114
	} else {
		goto L116
	}
L116:
	;
	goto L6
L117:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L118:
	;
	v860 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4))) = v860
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v859
	v863 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 0, 4)))
	v864 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 4))) = v864
	if base.Ui32(v858-v860) <= base.Ui32(int32(-3)) {
		goto L132
	} else {
		goto L133
	}
L119:
	;
	v827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 12, 4)))
	v829 = base.AtomicLoad32_16u(m, v827, int32(178))
	v831 = v829 & int32(7)
	if v831 != 0 {
		goto L122
	} else {
		goto L123
	}
L120:
	;
	goto L121
L121:
	;
	if v754 != 0 {
		goto L126
	} else {
		goto L127
	}
L122:
	;
	v834 = int32(512) << (uint(v831) % 32)
	goto L124
L123:
	;
	v834 = int32(0)
	goto L124
L124:
	;
	v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 4)))
	v836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v835)), 12, 4)))
	v837 = F__Z36btr_rec_copy_externally_stored_fieldPKhPKtmmPmP16mem_block_info_t(m, v665, v533, v834, v754, v30+v537, v836)
	mBase = m.M
	v838 = m.ExcPending
	if v838 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L125
	}
L125:
	;
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	v858 = v839
	v859 = v837
	goto L118
L126:
	;
	v841 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819+(v533+v537))), 0, 2))))
	v845 = v841 & int32(16383)
	goto L128
L127:
	;
	v845 = int32(0)
	goto L128
L128:
	;
	if v823 == int32(32768) {
		v855 = int32(-1)
		goto L129
	} else {
		goto L130
	}
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4))) = v855
	v858 = v855
	v859 = v845 + v665
	goto L118
L130:
	;
	if v823 == int32(49152) {
		v855 = int32(-2)
		goto L129
	} else {
		goto L131
	}
L131:
	;
	v855 = v821&int32(16383) - v845
	goto L129
L132:
	;
	if v680 == int32(0) {
		goto L136
	} else {
		goto L137
	}
L133:
	;
	v882 = v680
	goto L134
L134:
	;
	v884 = v674 + int32(1)
	v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 32, 4)))
	if base.Ui32(v884) < base.Ui32(v885&int32(1023)) {
		v674 = v884
		v680 = v882
		goto L94
	} else {
		goto L141
	}
L135:
	;
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	v882 = v680 + v878 + int32(1)
	goto L134
L136:
	;
	F__ZL21fts_tokenize_documentP9fts_doc_tS0_P17st_mysql_ftparser(m, v30, int32(0), v666)
	mBase = m.M
	v874 = m.ExcPending
	if v874 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L139
	}
L137:
	;
	goto L138
L138:
	;
	F__ZL26fts_tokenize_document_nextP9fts_doc_tmS0_P17st_mysql_ftparser(m, v30, v680, int32(0), v666)
	mBase = m.M
	v877 = m.ExcPending
	if v877 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L140
	}
L139:
	;
	goto L135
L140:
	;
	goto L135
L141:
	;
	goto L95
L142:
	;
	v1133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 4)))
	v1134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1133)), 12, 4)))
	v1135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4)))
	if v1135 != 0 {
		goto L195
	} else {
		goto L196
	}
L143:
	;
	F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t(m, v523)
	mBase = m.M
	v920 = m.ExcPending
	if v920 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L144
	}
L144:
	;
	F__ZN5mtr_t6commitEv(m, v38)
	mBase = m.M
	v922 = m.ExcPending
	if v922 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L145
	}
L145:
	;
	v923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 340, 4)))
	v924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v923)), 8, 4)))
	v925 = F___pthread_mutex_lock(m, v924)
	mBase = m.M
	v926 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 340, 4)))
	v927 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v926)), 8, 4)))
	v928 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v927)), 176, 1))))
	if v928&int32(1) != 0 {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v931 = int32(0)
	v933 = int32(1)
	v935 = F__Z17fts_load_stopwordPK12dict_table_tP5trx_tPKcbb(m, v598, v931, v931, v933, v933)
	mBase = m.M
	v936 = m.ExcPending
	if v936 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L149
	}
L147:
	;
	v939 = v927
	goto L148
L148:
	;
	v940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 0, 4)))
	v941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4)))
	F__ZL17fts_cache_add_docP11fts_cache_tP17fts_index_cache_tyP8ib_rbt_t(m, v939, v940, v35, v941)
	mBase = m.M
	v943 = m.ExcPending
	if v943 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L150
	}
L149:
	;
	v937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 340, 4)))
	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 8, 4)))
	v939 = v938
	goto L148
L150:
	;
	v945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 132, 4)))
	v946 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945)), 48, 1))))
	if v946 != 0 {
		v964 = int32(0)
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 340, 4)))
	v966 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v965)), 8, 4)))
	v967 = F___pthread_mutex_unlock(m, v966)
	mBase = m.M
	if v964 != 0 {
		goto L157
	} else {
		goto L158
	}
L152:
	;
	v948 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27568140, 0, 1))))
	if v948 == int32(0) {
		goto L153
	} else {
		goto L154
	}
L153:
	;
	v951 = int32(0)
	v952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 124, 4)))
	v953 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 128, 4)))
	v957 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27568136), int32(0), 4)))))
	v959 = base.I32_div_u_s(v957, int32(10))
	if base.Ui32(v952-v953) <= base.Ui32(v959) {
		v964 = v951
		goto L151
	} else {
		goto L156
	}
L154:
	;
	goto L155
L155:
	;
	v961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 124, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 128, 4))) = v961
	v964 = int32(1)
	goto L151
L156:
	;
	goto L155
L157:
	;
	v968 = m.G0
	v970 = v968 - int32(144)
	m.G0 = v970
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567800, 0, 4)))
	if v973 != 0 {
		goto L160
	} else {
		goto L161
	}
L158:
	;
	goto L159
L159:
	;
	v1093 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 688, 4))) = v1093
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 160, 4))) = v1093
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 2))) = uint16(v1093)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = v1093
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4))) = v1093
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 712, 4))) = v1093
	v1110 = v30 + int32(428)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 176, 4))) = v1110
	v1113 = v30 + int32(436)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 168, 4))) = v1113
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 164, 4))) = v1113
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 172, 4))) = v1110
	v1117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 6, 1))))
	v1119 = v1117 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 6, 1))) = uint8(v1119)
	goto L189
L160:
	;
	v974 = F___pthread_mutex_lock(m, v973)
	mBase = m.M
	v976 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27568040, 0, 1))))
	if v976 != 0 {
		goto L165
	} else {
		goto L166
	}
L161:
	;
	goto L162
L162:
	;
	m.G0 = v970 + int32(144)
	goto L159
L163:
	;
	v1077 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567800, 0, 4)))
	v1078 = F___pthread_mutex_unlock(m, v1077)
	mBase = m.M
	goto L162
L164:
	;
	F__ZN2ib4infoD2Ev(m, v980)
	mBase = m.M
	v1070 = m.ExcPending
	if v1070 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L188
	}
L165:
	;
	base.MemoryFill(m, v970, int32(0), int32(140))
	v980 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v970)
	mBase = m.M
	v981 = m.ExcPending
	if v981 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L168
	}
L166:
	;
	goto L167
L167:
	;
	v1006 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 340, 4)))
	v1007 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1006)), 21, 1))))
	if v1007 != 0 {
		goto L163
	} else {
		goto L176
	}
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 140, 4))) = int32(8923634)
	goto L169
L169:
	;
	v986 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v980, v970+int32(140))
	mBase = m.M
	v987 = m.ExcPending
	if v987 != 0 {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	v999 = int32(m.ExcTag)
	v1000 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v970
	F__ZN2ib4infoD2Ev(m, v980)
	mBase = m.M
	v1004 = m.ExcPending
	if v1004 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L175
	}
L172:
	;
	v990 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v986, v598+int32(12))
	mBase = m.M
	v991 = m.ExcPending
	if v991 != 0 {
		goto L171
	} else {
		goto L173
	}
L173:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 140, 4))) = int32(8843968)
	v996 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v990, v970+int32(140))
	mBase = m.M
	v997 = m.ExcPending
	if v997 != 0 {
		goto L171
	} else {
		goto L174
	}
L174:
	;
	goto L164
L175:
	;
	{
		m.ExcTag = uint32(v999)
		m.ExcVals[0] = uint64(v1000)
		m.ExcPending = 1
	}
	v1352 = v38
	goto L4
L176:
	;
	v1008 = int32(0)
	v1011 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v1008, int32(40), v1008)
	mBase = m.M
	v1012 = m.ExcPending
	if v1012 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L178
	}
L177:
	;
	v1028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025+int32(36))), 0, 4)))
	v1030 = v1028 + int32(16)
	v1033 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025+int32(24))), 0, 4)))
	if base.Ui32(v1033) < base.Ui32(v1030) {
		goto L182
	} else {
		goto L183
	}
L178:
	;
	if v1011 == int32(0) {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	v1016 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8, 0, 4)))
	v1025 = v1016
	goto L177
L180:
	;
	goto L181
L181:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 8, 4))) = v1011
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 4, 4))) = v1011
	v1025 = v1011
	goto L177
L182:
	;
	v1036 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v1011, int32(12))
	mBase = m.M
	v1037 = m.ExcPending
	if v1037 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L185
	}
L183:
	;
	v1043 = v1025
	v1044 = v1030
	v1045 = v1028
	goto L184
L184:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1043+int32(36))), 0, 4))) = v1044
	v1049 = v1043 + v1045
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1049)), 8, 4))) = v1011
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1049)), 0, 4))) = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1049)), 4, 4))) = v598
	v1055 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567800, 0, 4)))
	F__Z13ib_wqueue_addP11ib_wqueue_tPvP16mem_block_info_tb(m, v1055, v1049, v1011, int32(1))
	mBase = m.M
	v1058 = m.ExcPending
	if v1058 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L186
	}
L185:
	;
	v1040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036+int32(36))), 0, 4)))
	v1043 = v1036
	v1044 = v1040 + int32(16)
	v1045 = v1040
	goto L184
L186:
	;
	v1060 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619116, 0, 4)))
	v1062 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 0, 4)))
	v1063 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 4, 4)))
	m.T0[v1063].(func(*base.Module, int32, int32))(m, v1060, int32(27567936))
	mBase = m.M
	v1065 = m.ExcPending
	if v1065 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L187
	}
L187:
	;
	v1066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 340, 4)))
	v1067 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1066)), 21, 1))) = uint8(v1067)
	goto L163
L188:
	;
	goto L163
L189:
	;
	if base.Ui32(v536) <= base.Ui32(v558) {
		v1132 = v558
		goto L142
	} else {
		goto L190
	}
L190:
	;
	v1123 = F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t(m, v523, int32(1), v38)
	mBase = m.M
	v1124 = m.ExcPending
	if v1124 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L191
	}
L191:
	;
	if v1123 != 0 {
		goto L192
	} else {
		goto L193
	}
L192:
	;
	v1125 = v536
	goto L194
L193:
	;
	v1125 = v558
	goto L194
L194:
	;
	v1132 = v1125
	goto L142
L195:
	;
	v1136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135)), 4, 4)))
	v1137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135)), 0, 4)))
	F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v1136, v1137)
	mBase = m.M
	v1139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135)), 0, 4)))
	F___wrap_free(m, v1139)
	mBase = m.M
	F___wrap_free(m, v1135)
	mBase = m.M
	goto L198
L196:
	;
	goto L197
L197:
	;
	v1142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1134)), 8, 4)))
	if v1142 != 0 {
		goto L199
	} else {
		goto L200
	}
L198:
	;
	goto L197
L199:
	;
	v1143 = v1142
	goto L202
L200:
	;
	goto L201
L201:
	;
	v558 = v1132 + int32(1)
	goto L67
L202:
	;
	v1170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1143)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1134, v1143)
	mBase = m.M
	v1172 = m.ExcPending
	if v1172 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L204
	}
L203:
	;
	goto L201
L204:
	;
	if v1170 != 0 {
		v1143 = v1170
		goto L202
	} else {
		goto L205
	}
L205:
	;
	goto L203
L206:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8718674), int32(8702557), int32(2587))
	mBase = m.M
	v1206 = m.ExcPending
	if v1206 != 0 {
		goto L208
	} else {
		goto L209
	}
L207:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L208:
	;
	v1352 = v3
	goto L4
L209:
	;
	goto L207
L210:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L211:
	;
	v1238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 244, 4)))
	if v1238 == int32(0) {
		goto L213
	} else {
		goto L214
	}
L212:
	;
	v1251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 260, 4)))
	v1252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1251)), 8, 4)))
	if v1252 != 0 {
		goto L216
	} else {
		goto L217
	}
L213:
	;
	F_dlfree(m, v1238)
	mBase = m.M
	goto L212
L214:
	;
	v1242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1242 == int32(0) {
		goto L213
	} else {
		goto L215
	}
L215:
	;
	v1246 = F_malloc_usable_size(m, v1238)
	mBase = m.M
	v1249 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1246))
	goto L213
L216:
	;
	v1253 = v1252
	goto L219
L217:
	;
	goto L218
L218:
	;
	F__ZN5mtr_tD2Ev(m, v38)
	mBase = m.M
	v1311 = m.ExcPending
	if v1311 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L223
	}
L219:
	;
	v1280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1253)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1251, v1253)
	mBase = m.M
	v1282 = m.ExcPending
	if v1282 != 0 {
		v1352 = v38
		goto L4
	} else {
		goto L221
	}
L220:
	;
	goto L218
L221:
	;
	if v1280 != 0 {
		v1253 = v1280
		goto L219
	} else {
		goto L222
	}
L222:
	;
	goto L220
L223:
	;
	goto L224
L224:
	;
	v1312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 340, 4)))
	v1313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1312)), 8, 4)))
	v1314 = int32(56)
	v1316 = F___pthread_mutex_lock(m, v1313+v1314)
	mBase = m.M
	v1317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 340, 4)))
	v1318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1317)), 8, 4)))
	v1319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1318)), 172, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1318)), 172, 4))) = v1319 + int32(1)
	v1323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 340, 4)))
	v1324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323)), 8, 4)))
	v1327 = F___pthread_mutex_unlock(m, v1324+v1314)
	mBase = m.M
	goto L225
L225:
	;
	v1328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 37, 1))))
	if v1328&int32(128) != 0 {
		goto L227
	} else {
		goto L228
	}
L227:
	;
	m.G0 = v30 + int32(1136)
	return
L228:
	;
	v1331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 340, 4)))
	v1332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1331)), 8, 4)))
	v1333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1332)), 144, 8)))
	if base.Ui64(v35) < base.Ui64(v1333) {
		goto L227
	} else {
		goto L229
	}
L229:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1332)), 144, 8))) = v35 + int64(1)
	goto L227
L230:
	;
	return
L231:
	;
	{
		m.ExcTag = uint32(v1369)
		m.ExcVals[0] = uint64(v1370)
		m.ExcPending = 1
	}
	goto L230
}

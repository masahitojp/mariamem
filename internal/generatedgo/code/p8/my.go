package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_base64_encode(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	v4 = int32(0)
	if l1 != 0 {
		v13 = l2
		v15 = v4
		v17 = v4
		for {
			if v17 == int32(76) {
				v21 = int32(10)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))) = uint8(v21)
				v26 = v13 + int32(1)
				v27 = int32(0)
			} else {
				v26 = v13
				v27 = v17
			}
			v28 = l0 + v15
			v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
			v31 = v29 << (uint(int32(8)) % 32)
			if base.Ui32(v15+int32(1)) < base.Ui32(l1) {
				v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(1))), 0, 1))))
				v39 = v31 | v37
			} else {
				v39 = v31
			}
			v41 = v39 << (uint(int32(8)) % 32)
			if base.Ui32(v15+int32(2)) < base.Ui32(l1) {
				v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(2))), 0, 1))))
				v49 = v41 | v47
			} else {
				v49 = v41
			}
			v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v49)>>(uint(int32(18))%32)))), 16006944, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v52)
			v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v49)>>(uint(int32(12))%32))&int32(63))), 16006944, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))) = uint8(v58)
			v60 = int32(61)
			v62 = v15 + int32(3)
			if base.Ui32(v62) <= base.Ui32(l1+int32(1)) {
				v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v49)>>(uint(int32(6))%32))&int32(63))), 16006944, 1))))
				v69 = v68
			} else {
				v69 = v60
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2, 1))) = uint8(v69)
			if base.Ui32(v62) <= base.Ui32(l1) {
				v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49&int32(63))), 16006944, 1))))
				v75 = v74
			} else {
				v75 = v60
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 3, 1))) = uint8(v75)
			v77 = int32(4)
			v80 = v26 + v77
			if base.Ui32(v62) < base.Ui32(l1) {
				v13 = v80
				v15 = v62
				v17 = v27 + v77
				continue
			} else {
				break
			}
			break
		}
		v84 = v80
	} else {
		v84 = l2
	}
	v90 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))) = uint8(v90)
	return v90
}
func F_my_coll_init_uca(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30, v30__h uint64
	_, _ = v30, v30__h
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v150 int32
	_ = v150
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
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
	var v196 int32
	_ = v196
	var v212 int32
	_ = v212
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v274 int32
	_ = v274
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
	var v291 int32
	_ = v291
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v332 int32
	_ = v332
	var v339 int32
	_ = v339
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v366 int32
	_ = v366
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v390 int32
	_ = v390
	var v397 int32
	_ = v397
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v448 int32
	_ = v448
	var v455 int32
	_ = v455
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v482 int32
	_ = v482
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v504 int64
	_ = v504
	var v507, v507__h uint64
	_, _ = v507, v507__h
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v518 int32
	_ = v518
	var v526 int32
	_ = v526
	var v530 int32
	_ = v530
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v551 int64
	_ = v551
	var v554, v554__h uint64
	_, _ = v554, v554__h
	var v558 int32
	_ = v558
	var v562 int32
	_ = v562
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v577 int32
	_ = v577
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v604 int32
	_ = v604
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v628 int32
	_ = v628
	var v635 int32
	_ = v635
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v654 int32
	_ = v654
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v662 int32
	_ = v662
	var v668 int32
	_ = v668
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v686 int32
	_ = v686
	var v693 int32
	_ = v693
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v703 int32
	_ = v703
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v712 int32
	_ = v712
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v720 int32
	_ = v720
	var v726 int32
	_ = v726
	var v728 int32
	_ = v728
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v742 int32
	_ = v742
	var v749 int32
	_ = v749
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v759 int32
	_ = v759
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v768 int32
	_ = v768
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v776 int32
	_ = v776
	var v782 int32
	_ = v782
	var v784 int32
	_ = v784
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v800 int32
	_ = v800
	var v807 int32
	_ = v807
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v815 int32
	_ = v815
	var v817 int32
	_ = v817
	var v823 int32
	_ = v823
	var v824 int32
	_ = v824
	var v826 int32
	_ = v826
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v834 int32
	_ = v834
	var v840 int32
	_ = v840
	var v842 int32
	_ = v842
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v856 int32
	_ = v856
	var v863 int32
	_ = v863
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v870 int32
	_ = v870
	var v871 int32
	_ = v871
	var v873 int32
	_ = v873
	var v879 int32
	_ = v879
	var v880 int32
	_ = v880
	var v882 int32
	_ = v882
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v890 int32
	_ = v890
	var v896 int32
	_ = v896
	var v898 int32
	_ = v898
	var v900 int32
	_ = v900
	var v901 int32
	_ = v901
	var v902 int32
	_ = v902
	var v914 int32
	_ = v914
	var v921 int32
	_ = v921
	var v926 int32
	_ = v926
	var v927 int32
	_ = v927
	var v928 int32
	_ = v928
	var v929 int32
	_ = v929
	var v931 int32
	_ = v931
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v940 int32
	_ = v940
	var v943 int32
	_ = v943
	var v944 int32
	_ = v944
	var v948 int32
	_ = v948
	var v954 int32
	_ = v954
	var v956 int32
	_ = v956
	var v958 int32
	_ = v958
	var v959 int32
	_ = v959
	var v960 int32
	_ = v960
	var v970 int32
	_ = v970
	var v977 int32
	_ = v977
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v984 int32
	_ = v984
	var v985 int32
	_ = v985
	var v987 int32
	_ = v987
	var v993 int32
	_ = v993
	var v994 int32
	_ = v994
	var v996 int32
	_ = v996
	var v999 int32
	_ = v999
	var v1000 int32
	_ = v1000
	var v1004 int32
	_ = v1004
	var v1010 int32
	_ = v1010
	var v1012 int32
	_ = v1012
	var v1014 int32
	_ = v1014
	var v1015 int32
	_ = v1015
	var v1016 int32
	_ = v1016
	var v1025 int32
	_ = v1025
	var v1027 int64
	_ = v1027
	var v1030, v1030__h uint64
	_, _ = v1030, v1030__h
	var v1034 int32
	_ = v1034
	var v1035 int32
	_ = v1035
	var v1038 int32
	_ = v1038
	var v1039 int32
	_ = v1039
	var v1040 int32
	_ = v1040
	var v1041 int32
	_ = v1041
	var v1042 int32
	_ = v1042
	var v1043 int32
	_ = v1043
	var v1047 int32
	_ = v1047
	var v1054 int32
	_ = v1054
	var v1059 int32
	_ = v1059
	var v1060 int32
	_ = v1060
	var v1061 int32
	_ = v1061
	var v1062 int32
	_ = v1062
	var v1064 int32
	_ = v1064
	var v1070 int32
	_ = v1070
	var v1071 int32
	_ = v1071
	var v1073 int32
	_ = v1073
	var v1076 int32
	_ = v1076
	var v1077 int32
	_ = v1077
	var v1081 int32
	_ = v1081
	var v1087 int32
	_ = v1087
	var v1089 int32
	_ = v1089
	var v1091 int32
	_ = v1091
	var v1092 int32
	_ = v1092
	var v1093 int32
	_ = v1093
	var v1104 int32
	_ = v1104
	var v1111 int32
	_ = v1111
	var v1116 int32
	_ = v1116
	var v1117 int32
	_ = v1117
	var v1118 int32
	_ = v1118
	var v1119 int32
	_ = v1119
	var v1121 int32
	_ = v1121
	var v1127 int32
	_ = v1127
	var v1128 int32
	_ = v1128
	var v1130 int32
	_ = v1130
	var v1133 int32
	_ = v1133
	var v1134 int32
	_ = v1134
	var v1138 int32
	_ = v1138
	var v1144 int32
	_ = v1144
	var v1146 int32
	_ = v1146
	var v1148 int32
	_ = v1148
	var v1149 int32
	_ = v1149
	var v1150 int32
	_ = v1150
	var v1163 int32
	_ = v1163
	var v1170 int32
	_ = v1170
	var v1175 int32
	_ = v1175
	var v1176 int32
	_ = v1176
	var v1177 int32
	_ = v1177
	var v1178 int32
	_ = v1178
	var v1180 int32
	_ = v1180
	var v1186 int32
	_ = v1186
	var v1187 int32
	_ = v1187
	var v1189 int32
	_ = v1189
	var v1192 int32
	_ = v1192
	var v1193 int32
	_ = v1193
	var v1197 int32
	_ = v1197
	var v1203 int32
	_ = v1203
	var v1205 int32
	_ = v1205
	var v1207 int32
	_ = v1207
	var v1208 int32
	_ = v1208
	var v1209 int32
	_ = v1209
	var v1219 int32
	_ = v1219
	var v1226 int32
	_ = v1226
	var v1231 int32
	_ = v1231
	var v1232 int32
	_ = v1232
	var v1233 int32
	_ = v1233
	var v1234 int32
	_ = v1234
	var v1236 int32
	_ = v1236
	var v1242 int32
	_ = v1242
	var v1243 int32
	_ = v1243
	var v1245 int32
	_ = v1245
	var v1248 int32
	_ = v1248
	var v1249 int32
	_ = v1249
	var v1253 int32
	_ = v1253
	var v1259 int32
	_ = v1259
	var v1261 int32
	_ = v1261
	var v1263 int32
	_ = v1263
	var v1264 int32
	_ = v1264
	var v1265 int32
	_ = v1265
	var v1276 int32
	_ = v1276
	var v1283 int32
	_ = v1283
	var v1288 int32
	_ = v1288
	var v1289 int32
	_ = v1289
	var v1290 int32
	_ = v1290
	var v1291 int32
	_ = v1291
	var v1293 int32
	_ = v1293
	var v1299 int32
	_ = v1299
	var v1300 int32
	_ = v1300
	var v1302 int32
	_ = v1302
	var v1305 int32
	_ = v1305
	var v1306 int32
	_ = v1306
	var v1310 int32
	_ = v1310
	var v1316 int32
	_ = v1316
	var v1318 int32
	_ = v1318
	var v1320 int32
	_ = v1320
	var v1321 int32
	_ = v1321
	var v1322 int32
	_ = v1322
	var v1333 int32
	_ = v1333
	var v1340 int32
	_ = v1340
	var v1345 int32
	_ = v1345
	var v1346 int32
	_ = v1346
	var v1347 int32
	_ = v1347
	var v1348 int32
	_ = v1348
	var v1350 int32
	_ = v1350
	var v1356 int32
	_ = v1356
	var v1357 int32
	_ = v1357
	var v1359 int32
	_ = v1359
	var v1362 int32
	_ = v1362
	var v1363 int32
	_ = v1363
	var v1367 int32
	_ = v1367
	var v1373 int32
	_ = v1373
	var v1375 int32
	_ = v1375
	var v1377 int32
	_ = v1377
	var v1378 int32
	_ = v1378
	var v1379 int32
	_ = v1379
	var v1391 int32
	_ = v1391
	var v1398 int32
	_ = v1398
	var v1403 int32
	_ = v1403
	var v1404 int32
	_ = v1404
	var v1405 int32
	_ = v1405
	var v1406 int32
	_ = v1406
	var v1408 int32
	_ = v1408
	var v1414 int32
	_ = v1414
	var v1415 int32
	_ = v1415
	var v1417 int32
	_ = v1417
	var v1420 int32
	_ = v1420
	var v1421 int32
	_ = v1421
	var v1425 int32
	_ = v1425
	var v1431 int32
	_ = v1431
	var v1433 int32
	_ = v1433
	var v1435 int32
	_ = v1435
	var v1436 int32
	_ = v1436
	var v1437 int32
	_ = v1437
	var v1447 int32
	_ = v1447
	var v1454 int32
	_ = v1454
	var v1459 int32
	_ = v1459
	var v1460 int32
	_ = v1460
	var v1461 int32
	_ = v1461
	var v1462 int32
	_ = v1462
	var v1464 int32
	_ = v1464
	var v1470 int32
	_ = v1470
	var v1471 int32
	_ = v1471
	var v1473 int32
	_ = v1473
	var v1476 int32
	_ = v1476
	var v1477 int32
	_ = v1477
	var v1481 int32
	_ = v1481
	var v1487 int32
	_ = v1487
	var v1489 int32
	_ = v1489
	var v1491 int32
	_ = v1491
	var v1492 int32
	_ = v1492
	var v1493 int32
	_ = v1493
	var v1502 int32
	_ = v1502
	var v1509 int32
	_ = v1509
	var v1514 int32
	_ = v1514
	var v1515 int32
	_ = v1515
	var v1516 int32
	_ = v1516
	var v1517 int32
	_ = v1517
	var v1519 int32
	_ = v1519
	var v1525 int32
	_ = v1525
	var v1526 int32
	_ = v1526
	var v1528 int32
	_ = v1528
	var v1531 int32
	_ = v1531
	var v1532 int32
	_ = v1532
	var v1536 int32
	_ = v1536
	var v1542 int32
	_ = v1542
	var v1544 int32
	_ = v1544
	var v1546 int32
	_ = v1546
	var v1547 int32
	_ = v1547
	var v1548 int32
	_ = v1548
	var v1563 int32
	_ = v1563
	var v1570 int32
	_ = v1570
	var v1575 int32
	_ = v1575
	var v1576 int32
	_ = v1576
	var v1577 int32
	_ = v1577
	var v1578 int32
	_ = v1578
	var v1580 int32
	_ = v1580
	var v1586 int32
	_ = v1586
	var v1587 int32
	_ = v1587
	var v1589 int32
	_ = v1589
	var v1592 int32
	_ = v1592
	var v1593 int32
	_ = v1593
	var v1597 int32
	_ = v1597
	var v1603 int32
	_ = v1603
	var v1605 int32
	_ = v1605
	var v1607 int32
	_ = v1607
	var v1608 int32
	_ = v1608
	var v1609 int32
	_ = v1609
	var v1625 int32
	_ = v1625
	var v1626 int32
	_ = v1626
	var v1629 int64
	_ = v1629
	var v1632, v1632__h uint64
	_, _ = v1632, v1632__h
	var v1636 int32
	_ = v1636
	var v1637 int32
	_ = v1637
	var v1648 int32
	_ = v1648
	var v1650 int32
	_ = v1650
	var v1651 int32
	_ = v1651
	var v1657 int32
	_ = v1657
	var v1659 int32
	_ = v1659
	var v1661 int32
	_ = v1661
	var v1663 int32
	_ = v1663
	var v1665 int32
	_ = v1665
	var v1666 int32
	_ = v1666
	var v1668 int32
	_ = v1668
	var v1669 int32
	_ = v1669
	var v1672 int32
	_ = v1672
	var v1674 int32
	_ = v1674
	var v1677 int32
	_ = v1677
	var v1681 int32
	_ = v1681
	var v1682 int32
	_ = v1682
	var v1686 int32
	_ = v1686
	var v1691 int32
	_ = v1691
	var v1700 int32
	_ = v1700
	var v1715 int32
	_ = v1715
	var v1716 int32
	_ = v1716
	var v1720 int32
	_ = v1720
	var v1721 int32
	_ = v1721
	var v1740 int32
	_ = v1740
	var v1741 int32
	_ = v1741
	var v1745 int32
	_ = v1745
	var v1746 int32
	_ = v1746
	var v1749 int32
	_ = v1749
	var v1755 int32
	_ = v1755
	var v1756 int32
	_ = v1756
	var v1757 int32
	_ = v1757
	var v1763 int32
	_ = v1763
	var v1764 int32
	_ = v1764
	var v1765 int32
	_ = v1765
	var v1766 int32
	_ = v1766
	var v1771 int32
	_ = v1771
	var v1774 int32
	_ = v1774
	var v1779 int32
	_ = v1779
	var v1782 int32
	_ = v1782
	var v1784 int32
	_ = v1784
	var v1785 int32
	_ = v1785
	var v1787 int32
	_ = v1787
	var v1789 int32
	_ = v1789
	var v1796 int32
	_ = v1796
	var v1801 int32
	_ = v1801
	var v1802 int32
	_ = v1802
	var v1803 int32
	_ = v1803
	var v1804 int32
	_ = v1804
	var v1806 int32
	_ = v1806
	var v1812 int32
	_ = v1812
	var v1813 int32
	_ = v1813
	var v1815 int32
	_ = v1815
	var v1818 int32
	_ = v1818
	var v1819 int32
	_ = v1819
	var v1823 int32
	_ = v1823
	var v1829 int32
	_ = v1829
	var v1831 int32
	_ = v1831
	var v1833 int32
	_ = v1833
	var v1834 int32
	_ = v1834
	var v1835 int32
	_ = v1835
	var v1845 int32
	_ = v1845
	var v1852 int32
	_ = v1852
	var v1857 int32
	_ = v1857
	var v1858 int32
	_ = v1858
	var v1859 int32
	_ = v1859
	var v1860 int32
	_ = v1860
	var v1862 int32
	_ = v1862
	var v1868 int32
	_ = v1868
	var v1869 int32
	_ = v1869
	var v1871 int32
	_ = v1871
	var v1874 int32
	_ = v1874
	var v1875 int32
	_ = v1875
	var v1879 int32
	_ = v1879
	var v1885 int32
	_ = v1885
	var v1887 int32
	_ = v1887
	var v1889 int32
	_ = v1889
	var v1890 int32
	_ = v1890
	var v1891 int32
	_ = v1891
	var v1902 int32
	_ = v1902
	var v1909 int32
	_ = v1909
	var v1914 int32
	_ = v1914
	var v1915 int32
	_ = v1915
	var v1916 int32
	_ = v1916
	var v1917 int32
	_ = v1917
	var v1919 int32
	_ = v1919
	var v1925 int32
	_ = v1925
	var v1926 int32
	_ = v1926
	var v1928 int32
	_ = v1928
	var v1931 int32
	_ = v1931
	var v1932 int32
	_ = v1932
	var v1936 int32
	_ = v1936
	var v1942 int32
	_ = v1942
	var v1944 int32
	_ = v1944
	var v1946 int32
	_ = v1946
	var v1947 int32
	_ = v1947
	var v1948 int32
	_ = v1948
	var v1958 int32
	_ = v1958
	var v1965 int32
	_ = v1965
	var v1970 int32
	_ = v1970
	var v1971 int32
	_ = v1971
	var v1972 int32
	_ = v1972
	var v1973 int32
	_ = v1973
	var v1975 int32
	_ = v1975
	var v1981 int32
	_ = v1981
	var v1982 int32
	_ = v1982
	var v1984 int32
	_ = v1984
	var v1987 int32
	_ = v1987
	var v1988 int32
	_ = v1988
	var v1992 int32
	_ = v1992
	var v1998 int32
	_ = v1998
	var v2000 int32
	_ = v2000
	var v2002 int32
	_ = v2002
	var v2003 int32
	_ = v2003
	var v2004 int32
	_ = v2004
	var v2013 int32
	_ = v2013
	var v2020 int32
	_ = v2020
	var v2025 int32
	_ = v2025
	var v2026 int32
	_ = v2026
	var v2027 int32
	_ = v2027
	var v2028 int32
	_ = v2028
	var v2030 int32
	_ = v2030
	var v2036 int32
	_ = v2036
	var v2037 int32
	_ = v2037
	var v2039 int32
	_ = v2039
	var v2042 int32
	_ = v2042
	var v2043 int32
	_ = v2043
	var v2047 int32
	_ = v2047
	var v2053 int32
	_ = v2053
	var v2055 int32
	_ = v2055
	var v2057 int32
	_ = v2057
	var v2058 int32
	_ = v2058
	var v2059 int32
	_ = v2059
	var v2068 int32
	_ = v2068
	var v2069 int32
	_ = v2069
	var v2071 int32
	_ = v2071
	var v2073 int32
	_ = v2073
	var v2082 int32
	_ = v2082
	var v2083 int32
	_ = v2083
	var v2085 int64
	_ = v2085
	var v2088, v2088__h uint64
	_, _ = v2088, v2088__h
	var v2092 int32
	_ = v2092
	var v2097 int32
	_ = v2097
	var v2100 int32
	_ = v2100
	var v2105 int32
	_ = v2105
	var v2111 int32
	_ = v2111
	var v2116 int32
	_ = v2116
	var v2120, v2120__h uint64
	_, _ = v2120, v2120__h
	var v2131 int32
	_ = v2131
	var v2132 int32
	_ = v2132
	var v2133 int32
	_ = v2133
	var v2137 int64
	_ = v2137
	var v2140, v2140__h uint64
	_, _ = v2140, v2140__h
	var v2144 int32
	_ = v2144
	var v2147 int32
	_ = v2147
	var v2148 int32
	_ = v2148
	var v2161 int32
	_ = v2161
	var v2164 int32
	_ = v2164
	var v2167 int32
	_ = v2167
	var v2173 int32
	_ = v2173
	var v2179 int32
	_ = v2179
	var v2184 int32
	_ = v2184
	var v2188, v2188__h uint64
	_, _ = v2188, v2188__h
	var v2191 int64
	_ = v2191
	var v2194, v2194__h uint64
	_, _ = v2194, v2194__h
	var v2198 int32
	_ = v2198
	var v2201 int32
	_ = v2201
	var v2202 int32
	_ = v2202
	var v2213 int32
	_ = v2213
	var v2215 int32
	_ = v2215
	var v2216 int32
	_ = v2216
	var v2217 int32
	_ = v2217
	var v2218 int32
	_ = v2218
	var v2219 int32
	_ = v2219
	var v2222 int32
	_ = v2222
	var v2224 int32
	_ = v2224
	var v2225 int32
	_ = v2225
	var v2226 int32
	_ = v2226
	var v2228 int32
	_ = v2228
	var v2232 int32
	_ = v2232
	var v2233 int32
	_ = v2233
	var v2237 int32
	_ = v2237
	var v2238 int32
	_ = v2238
	var v2242 int32
	_ = v2242
	var v2248 int32
	_ = v2248
	var v2253 int32
	_ = v2253
	var v2254 int32
	_ = v2254
	var v2263 int32
	_ = v2263
	var v2264 int32
	_ = v2264
	var v2275 int32
	_ = v2275
	var v2276 int32
	_ = v2276
	var v2278 int32
	_ = v2278
	var v2279 int32
	_ = v2279
	var v2280 int32
	_ = v2280
	var v2283 int32
	_ = v2283
	var v2288 int32
	_ = v2288
	var v2292 int32
	_ = v2292
	v3 = int32(0)
	v9, v9__h = 0x0, 0x0
	v11 = m.G0
	v13 = v11 - int32(416)
	m.G0 = v13
	v15 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 1))) = uint8(v15)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18428572, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v20 == v3 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = int32(9102752)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v25 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v25)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v27 == v25 {
		v2292 = v3
		goto L4
	} else {
		goto L5
	}
L4:
	;
	m.G0 = v13 + int32(416)
	return v2292
L5:
	;
	v30, v30__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v13, int32(88), v30, v30__h)
	base.Simd_p_v128_store(m, v13, int32(72), v9, v9__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 104, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 96, 4))) = l1
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v38 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v40 = v38
	goto L8
L7:
	;
	v40 = int32(18410000)
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = v40
	v42 = F_strlen(m, v27)
	mBase = m.M
	v44 = v13 + int32(112)
	base.MemoryFill(m, v44, int32(0), int32(268))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 124, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 116, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4))) = v42 + v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 248, 4))) = v13 + int32(72)
	F_my_coll_lexem_next(m, v44)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 8))) = v61
	v65 = int32(136)
	base.Simd_p_fx989(m, v13)
	v68 = v13 + v65
	F_my_coll_lexem_next(m, v68)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 112, 4)))
	if v71 == int32(7) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v2275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 92, 4)))
	v2276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
	m.T0[v2276].(func(*base.Module, int32))(m, v2275)
	mBase = m.M
	v2278 = m.ExcPending
	if v2278 != 0 {
		goto L9
	} else {
		goto L730
	}
L13:
	;
	v2213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 96, 4)))
	v2215 = v13 + int32(384)
	v2216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 124, 4)))
	v2217 = int32(29)
	v2218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4)))
	v2219 = v2218 - v2216
	if base.Ui32(v2217) <= base.Ui32(v2219) {
		goto L714
	} else {
		goto L715
	}
L14:
	;
	goto L17
L15:
	;
	v518 = v71
	goto L16
L16:
	;
	v526 = v13 + int32(160)
	v530 = v518
	goto L165
L17:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 248, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 116, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 124, 4)))
	v87 = v85 - v86
	if base.Ui32(int32(15)) <= base.Ui32(v87) {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	v518 = v512
	goto L16
L19:
	;
	v504 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 8))) = v504
	base.Simd_p_fx156(m, v68, v13)
	F_my_coll_lexem_next(m, v68)
	mBase = m.M
	v511 = m.ExcPending
	if v511 != 0 {
		goto L9
	} else {
		goto L163
	}
L20:
	;
	v390 = int32(8716830)
	goto L127
L21:
	;
	v90 = int32(8717010)
	goto L26
L22:
	;
	goto L23
L23:
	;
	if base.Ui32(v87) < base.Ui32(int32(12)) {
		goto L13
	} else {
		goto L124
	}
L24:
	;
	if v134-v136 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L26:
	;
	goto L27
L27:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	if v97 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v134 = F_tolower(m, v132)
	mBase = m.M
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))))
	v136 = F_tolower(m, v135)
	mBase = m.M
	goto L24
L29:
	;
	v102 = v86 + int32(1)
	v103 = v90
	v104 = int32(14)
	v105 = v97
	goto L32
L30:
	;
	v124 = v90
	goto L31
L31:
	;
	v130 = v124
	v132 = int32(0)
	goto L28
L32:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))))
	if v107 == int32(0) {
		v130 = v103
		v132 = v105
		goto L28
	} else {
		goto L34
	}
L33:
	;
	v124 = v119
	goto L31
L34:
	;
	if v104 == int32(0) {
		v130 = v103
		v132 = v105
		goto L28
	} else {
		goto L35
	}
L35:
	;
	if v105 != v107 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v113 = F_tolower(m, v105)
	mBase = m.M
	v114 = F_tolower(m, v107)
	mBase = m.M
	if v113 != v114 {
		v130 = v103
		v132 = v105
		goto L28
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v116 = int32(1)
	v119 = v103 + v116
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))))
	if v120 != 0 {
		v102 = v102 + v116
		v103 = v119
		v104 = v104 - v116
		v105 = v120
		goto L32
	} else {
		goto L40
	}
L39:
	;
	goto L38
L40:
	;
	goto L33
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 4))) = int32(18410000)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))) = int32(400)
	goto L19
L42:
	;
	goto L43
L43:
	;
	v150 = int32(8716977)
	goto L46
L44:
	;
	if v194-v196 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L46:
	;
	goto L47
L47:
	;
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	if v157 != 0 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v194 = F_tolower(m, v192)
	mBase = m.M
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))))
	v196 = F_tolower(m, v195)
	mBase = m.M
	goto L44
L49:
	;
	v162 = v86 + int32(1)
	v163 = v150
	v164 = int32(14)
	v165 = v157
	goto L52
L50:
	;
	v184 = v150
	goto L51
L51:
	;
	v190 = v184
	v192 = int32(0)
	goto L48
L52:
	;
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 1))))
	if v167 == int32(0) {
		v190 = v163
		v192 = v165
		goto L48
	} else {
		goto L54
	}
L53:
	;
	v184 = v179
	goto L51
L54:
	;
	if v164 == int32(0) {
		v190 = v163
		v192 = v165
		goto L48
	} else {
		goto L55
	}
L55:
	;
	if v165 != v167 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v173 = F_tolower(m, v165)
	mBase = m.M
	v174 = F_tolower(m, v167)
	mBase = m.M
	if v173 != v174 {
		v190 = v163
		v192 = v165
		goto L48
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v176 = int32(1)
	v179 = v163 + v176
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))))
	if v180 != 0 {
		v162 = v162 + v176
		v163 = v179
		v164 = v164 - v176
		v165 = v180
		goto L52
	} else {
		goto L60
	}
L59:
	;
	goto L58
L60:
	;
	goto L53
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 4))) = int32(18424280)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))) = int32(520)
	goto L19
L62:
	;
	goto L63
L63:
	;
	if v87 == int32(15) {
		goto L20
	} else {
		goto L64
	}
L64:
	;
	v212 = int32(8716993)
	goto L67
L65:
	;
	if v256-v258 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L67:
	;
	goto L68
L68:
	;
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	if v219 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v256 = F_tolower(m, v254)
	mBase = m.M
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 1))))
	v258 = F_tolower(m, v257)
	mBase = m.M
	goto L65
L70:
	;
	v224 = v86 + int32(1)
	v225 = v212
	v226 = int32(15)
	v227 = v219
	goto L73
L71:
	;
	v246 = v212
	goto L72
L72:
	;
	v252 = v246
	v254 = int32(0)
	goto L69
L73:
	;
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))))
	if v229 == int32(0) {
		v252 = v225
		v254 = v227
		goto L69
	} else {
		goto L75
	}
L74:
	;
	v246 = v241
	goto L72
L75:
	;
	if v226 == int32(0) {
		v252 = v225
		v254 = v227
		goto L69
	} else {
		goto L76
	}
L76:
	;
	if v227 != v229 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v235 = F_tolower(m, v227)
	mBase = m.M
	v236 = F_tolower(m, v229)
	mBase = m.M
	if v235 != v236 {
		v252 = v225
		v254 = v227
		goto L69
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v238 = int32(1)
	v241 = v225 + v238
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 1))))
	if v242 != 0 {
		v224 = v224 + v238
		v225 = v241
		v226 = v226 - v238
		v227 = v242
		goto L73
	} else {
		goto L81
	}
L80:
	;
	goto L79
L81:
	;
	goto L74
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 4))) = int32(18185760)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))) = int32(1400)
	goto L19
L83:
	;
	goto L84
L84:
	;
	if base.Ui32(v87) < base.Ui32(int32(27)) {
		goto L20
	} else {
		goto L85
	}
L85:
	;
	v274 = int32(8716103)
	goto L88
L86:
	;
	if v318-v320 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L88:
	;
	goto L89
L89:
	;
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	if v281 != 0 {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	v318 = F_tolower(m, v316)
	mBase = m.M
	v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 1))))
	v320 = F_tolower(m, v319)
	mBase = m.M
	goto L86
L91:
	;
	v286 = v86 + int32(1)
	v287 = v274
	v288 = int32(26)
	v289 = v281
	goto L94
L92:
	;
	v308 = v274
	goto L93
L93:
	;
	v314 = v308
	v316 = int32(0)
	goto L90
L94:
	;
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 1))))
	if v291 == int32(0) {
		v314 = v287
		v316 = v289
		goto L90
	} else {
		goto L96
	}
L95:
	;
	v308 = v303
	goto L93
L96:
	;
	if v288 == int32(0) {
		v314 = v287
		v316 = v289
		goto L90
	} else {
		goto L97
	}
L97:
	;
	if v289 != v291 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v297 = F_tolower(m, v289)
	mBase = m.M
	v298 = F_tolower(m, v291)
	mBase = m.M
	if v297 != v298 {
		v314 = v287
		v316 = v289
		goto L90
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	v300 = int32(1)
	v303 = v287 + v300
	v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 1))))
	if v304 != 0 {
		v286 = v286 + v300
		v287 = v303
		v288 = v288 - v300
		v289 = v304
		goto L94
	} else {
		goto L102
	}
L101:
	;
	goto L100
L102:
	;
	goto L95
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 28, 4))) = int32(1)
	goto L19
L104:
	;
	goto L105
L105:
	;
	v332 = int32(8715825)
	goto L108
L106:
	;
	if v376-v378 != 0 {
		goto L20
	} else {
		goto L123
	}
L108:
	;
	goto L109
L109:
	;
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	if v339 != 0 {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	v376 = F_tolower(m, v374)
	mBase = m.M
	v377 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 1))))
	v378 = F_tolower(m, v377)
	mBase = m.M
	goto L106
L111:
	;
	v344 = v86 + int32(1)
	v345 = v332
	v346 = int32(26)
	v347 = v339
	goto L114
L112:
	;
	v366 = v332
	goto L113
L113:
	;
	v372 = v366
	v374 = int32(0)
	goto L110
L114:
	;
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 1))))
	if v349 == int32(0) {
		v372 = v345
		v374 = v347
		goto L110
	} else {
		goto L116
	}
L115:
	;
	v366 = v361
	goto L113
L116:
	;
	if v346 == int32(0) {
		v372 = v345
		v374 = v347
		goto L110
	} else {
		goto L117
	}
L117:
	;
	if v347 != v349 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v355 = F_tolower(m, v347)
	mBase = m.M
	v356 = F_tolower(m, v349)
	mBase = m.M
	if v355 != v356 {
		v372 = v345
		v374 = v347
		goto L110
	} else {
		goto L121
	}
L119:
	;
	goto L120
L120:
	;
	v358 = int32(1)
	v361 = v345 + v358
	v362 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 1))))
	if v362 != 0 {
		v344 = v344 + v358
		v345 = v361
		v346 = v346 - v358
		v347 = v362
		goto L114
	} else {
		goto L122
	}
L121:
	;
	goto L120
L122:
	;
	goto L115
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 28, 4))) = int32(0)
	goto L19
L124:
	;
	goto L20
L125:
	;
	if v434-v436 == int32(0) {
		goto L142
	} else {
		goto L143
	}
L127:
	;
	goto L128
L128:
	;
	v397 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	if v397 != 0 {
		goto L130
	} else {
		goto L131
	}
L129:
	;
	v434 = F_tolower(m, v432)
	mBase = m.M
	v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 0, 1))))
	v436 = F_tolower(m, v435)
	mBase = m.M
	goto L125
L130:
	;
	v402 = v86 + int32(1)
	v403 = v390
	v404 = int32(11)
	v405 = v397
	goto L133
L131:
	;
	v424 = v390
	goto L132
L132:
	;
	v430 = v424
	v432 = int32(0)
	goto L129
L133:
	;
	v407 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	if v407 == int32(0) {
		v430 = v403
		v432 = v405
		goto L129
	} else {
		goto L135
	}
L134:
	;
	v424 = v419
	goto L132
L135:
	;
	if v404 == int32(0) {
		v430 = v403
		v432 = v405
		goto L129
	} else {
		goto L136
	}
L136:
	;
	if v405 != v407 {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v413 = F_tolower(m, v405)
	mBase = m.M
	v414 = F_tolower(m, v407)
	mBase = m.M
	if v413 != v414 {
		v430 = v403
		v432 = v405
		goto L129
	} else {
		goto L140
	}
L138:
	;
	goto L139
L139:
	;
	v416 = int32(1)
	v419 = v403 + v416
	v420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 1))))
	if v420 != 0 {
		v402 = v402 + v416
		v403 = v419
		v404 = v404 - v416
		v405 = v420
		goto L133
	} else {
		goto L141
	}
L140:
	;
	goto L139
L141:
	;
	goto L134
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4))) = int32(1)
	goto L19
L143:
	;
	goto L144
L144:
	;
	v448 = int32(8716743)
	goto L147
L145:
	;
	if v492-v494 != 0 {
		goto L13
	} else {
		goto L162
	}
L147:
	;
	goto L148
L148:
	;
	v455 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	if v455 != 0 {
		goto L150
	} else {
		goto L151
	}
L149:
	;
	v492 = F_tolower(m, v490)
	mBase = m.M
	v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 1))))
	v494 = F_tolower(m, v493)
	mBase = m.M
	goto L145
L150:
	;
	v460 = v86 + int32(1)
	v461 = v448
	v462 = int32(11)
	v463 = v455
	goto L153
L151:
	;
	v482 = v448
	goto L152
L152:
	;
	v488 = v482
	v490 = int32(0)
	goto L149
L153:
	;
	v465 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 1))))
	if v465 == int32(0) {
		v488 = v461
		v490 = v463
		goto L149
	} else {
		goto L155
	}
L154:
	;
	v482 = v477
	goto L152
L155:
	;
	if v462 == int32(0) {
		v488 = v461
		v490 = v463
		goto L149
	} else {
		goto L156
	}
L156:
	;
	if v463 != v465 {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	v471 = F_tolower(m, v463)
	mBase = m.M
	v472 = F_tolower(m, v465)
	mBase = m.M
	if v471 != v472 {
		v488 = v461
		v490 = v463
		goto L149
	} else {
		goto L160
	}
L158:
	;
	goto L159
L159:
	;
	v474 = int32(1)
	v477 = v461 + v474
	v478 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 0, 1))))
	if v478 != 0 {
		v460 = v460 + v474
		v461 = v477
		v462 = v462 - v474
		v463 = v478
		goto L153
	} else {
		goto L161
	}
L160:
	;
	goto L159
L161:
	;
	goto L154
L162:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4))) = int32(2)
	goto L19
L163:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 112, 4)))
	if v512 == int32(7) {
		goto L17
	} else {
		goto L164
	}
L164:
	;
	goto L18
L165:
	;
	if v530 != int32(4) {
		goto L173
	} else {
		goto L174
	}
L166:
	;
	goto L13
L167:
	;
	v2097 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 112, 4)))
	if v2097 == int32(1) {
		goto L693
	} else {
		goto L694
	}
L168:
	;
	v2069 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1042)), 8, 4)))
	v2071 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2068+v2069)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4))) = v2071
	v2073 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 160, 4)))
	if v2073 != 0 {
		goto L686
	} else {
		goto L687
	}
L169:
	;
	v2013 = int32(8716072)
	goto L670
L170:
	;
	v1845 = int32(8715720)
	goto L616
L171:
	;
	v1789 = int32(8715875)
	goto L598
L172:
	;
	v1629 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 8))) = v1629
	base.Simd_p_fx156(m, v68, v13)
	F_my_coll_lexem_next(m, v68)
	mBase = m.M
	v1636 = m.ExcPending
	if v1636 != 0 {
		goto L9
	} else {
		goto L541
	}
L173:
	;
	if v530 == int32(0) {
		goto L172
	} else {
		goto L176
	}
L174:
	;
	goto L175
L175:
	;
	v551 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 8))) = v551
	base.Simd_p_fx156(m, v68, v13)
	F_my_coll_lexem_next(m, v68)
	mBase = m.M
	v558 = m.ExcPending
	if v558 != 0 {
		goto L9
	} else {
		goto L178
	}
L176:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = int32(8768908)
	v549 = F_my_snprintf(m, v13+int32(252), int32(128), int32(8674284), v13+int32(32))
	mBase = m.M
	v550 = m.ExcPending
	if v550 != 0 {
		goto L9
	} else {
		goto L177
	}
L177:
	;
	goto L13
L178:
	;
	base.MemoryFill(m, v526, int32(0), int32(88))
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 112, 4)))
	if v562 != int32(7) {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	v1625 = F_my_coll_parser_scan_character_list(m, v13+int32(112), v526, int32(10), int32(8560967))
	mBase = m.M
	v1626 = m.ExcPending
	if v1626 != 0 {
		goto L9
	} else {
		goto L539
	}
L180:
	;
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 116, 4)))
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 124, 4)))
	v567 = v565 - v566
	if base.Ui32(int32(16)) <= base.Ui32(v567) {
		goto L184
	} else {
		goto L185
	}
L181:
	;
	v1042 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 248, 4)))
	v1043 = v1041 - v1040
	if base.Ui32(int32(21)) <= base.Ui32(v1043) {
		goto L342
	} else {
		goto L343
	}
L182:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 240, 4))) = v1025
	v1027 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 112, 8))) = v1027
	base.Simd_p_fx990(m, v68, v13)
	F_my_coll_lexem_next(m, v68)
	mBase = m.M
	v1034 = m.ExcPending
	if v1034 != 0 {
		goto L9
	} else {
		goto L340
	}
L183:
	;
	v628 = int32(8716843)
	goto L208
L184:
	;
	v570 = int32(8714455)
	goto L189
L185:
	;
	goto L186
L186:
	;
	if base.Ui32(v567) < base.Ui32(int32(10)) {
		v1040 = v566
		v1041 = v565
		goto L181
	} else {
		goto L205
	}
L187:
	;
	if v614-v616 != 0 {
		goto L183
	} else {
		goto L204
	}
L189:
	;
	goto L190
L190:
	;
	v577 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 0, 1))))
	if v577 != 0 {
		goto L192
	} else {
		goto L193
	}
L191:
	;
	v614 = F_tolower(m, v612)
	mBase = m.M
	v615 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 0, 1))))
	v616 = F_tolower(m, v615)
	mBase = m.M
	goto L187
L192:
	;
	v582 = v566 + int32(1)
	v583 = v570
	v584 = int32(15)
	v585 = v577
	goto L195
L193:
	;
	v604 = v570
	goto L194
L194:
	;
	v610 = v604
	v612 = int32(0)
	goto L191
L195:
	;
	v587 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 1))))
	if v587 == int32(0) {
		v610 = v583
		v612 = v585
		goto L191
	} else {
		goto L197
	}
L196:
	;
	v604 = v599
	goto L194
L197:
	;
	if v584 == int32(0) {
		v610 = v583
		v612 = v585
		goto L191
	} else {
		goto L198
	}
L198:
	;
	if v585 != v587 {
		goto L199
	} else {
		goto L200
	}
L199:
	;
	v593 = F_tolower(m, v585)
	mBase = m.M
	v594 = F_tolower(m, v587)
	mBase = m.M
	if v593 != v594 {
		v610 = v583
		v612 = v585
		goto L191
	} else {
		goto L202
	}
L200:
	;
	goto L201
L201:
	;
	v596 = int32(1)
	v599 = v583 + v596
	v600 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 0, 1))))
	if v600 != 0 {
		v582 = v582 + v596
		v583 = v599
		v584 = v584 - v596
		v585 = v600
		goto L195
	} else {
		goto L203
	}
L202:
	;
	goto L201
L203:
	;
	goto L196
L204:
	;
	v1025 = int32(1)
	goto L182
L205:
	;
	goto L183
L206:
	;
	if v672-v674 == int32(0) {
		v1025 = int32(1)
		goto L182
	} else {
		goto L223
	}
L208:
	;
	goto L209
L209:
	;
	v635 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 0, 1))))
	if v635 != 0 {
		goto L211
	} else {
		goto L212
	}
L210:
	;
	v672 = F_tolower(m, v670)
	mBase = m.M
	v673 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 0, 1))))
	v674 = F_tolower(m, v673)
	mBase = m.M
	goto L206
L211:
	;
	v640 = v566 + int32(1)
	v641 = v628
	v642 = int32(9)
	v643 = v635
	goto L214
L212:
	;
	v662 = v628
	goto L213
L213:
	;
	v668 = v662
	v670 = int32(0)
	goto L210
L214:
	;
	v645 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 0, 1))))
	if v645 == int32(0) {
		v668 = v641
		v670 = v643
		goto L210
	} else {
		goto L216
	}
L215:
	;
	v662 = v657
	goto L213
L216:
	;
	if v642 == int32(0) {
		v668 = v641
		v670 = v643
		goto L210
	} else {
		goto L217
	}
L217:
	;
	if v643 != v645 {
		goto L218
	} else {
		goto L219
	}
L218:
	;
	v651 = F_tolower(m, v643)
	mBase = m.M
	v652 = F_tolower(m, v645)
	mBase = m.M
	if v651 != v652 {
		v668 = v641
		v670 = v643
		goto L210
	} else {
		goto L221
	}
L219:
	;
	goto L220
L220:
	;
	v654 = int32(1)
	v657 = v641 + v654
	v658 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 0, 1))))
	if v658 != 0 {
		v640 = v640 + v654
		v641 = v657
		v642 = v642 - v654
		v643 = v658
		goto L214
	} else {
		goto L222
	}
L221:
	;
	goto L220
L222:
	;
	goto L215
L223:
	;
	if base.Ui32(v567) < base.Ui32(int32(18)) {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	v742 = int32(8716756)
	goto L246
L225:
	;
	v686 = int32(8714490)
	goto L228
L226:
	;
	if v730-v732 != 0 {
		goto L224
	} else {
		goto L243
	}
L228:
	;
	goto L229
L229:
	;
	v693 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 0, 1))))
	if v693 != 0 {
		goto L231
	} else {
		goto L232
	}
L230:
	;
	v730 = F_tolower(m, v728)
	mBase = m.M
	v731 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726)), 0, 1))))
	v732 = F_tolower(m, v731)
	mBase = m.M
	goto L226
L231:
	;
	v698 = v566 + int32(1)
	v699 = v686
	v700 = int32(17)
	v701 = v693
	goto L234
L232:
	;
	v720 = v686
	goto L233
L233:
	;
	v726 = v720
	v728 = int32(0)
	goto L230
L234:
	;
	v703 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 0, 1))))
	if v703 == int32(0) {
		v726 = v699
		v728 = v701
		goto L230
	} else {
		goto L236
	}
L235:
	;
	v720 = v715
	goto L233
L236:
	;
	if v700 == int32(0) {
		v726 = v699
		v728 = v701
		goto L230
	} else {
		goto L237
	}
L237:
	;
	if v701 != v703 {
		goto L238
	} else {
		goto L239
	}
L238:
	;
	v709 = F_tolower(m, v701)
	mBase = m.M
	v710 = F_tolower(m, v703)
	mBase = m.M
	if v709 != v710 {
		v726 = v699
		v728 = v701
		goto L230
	} else {
		goto L241
	}
L239:
	;
	goto L240
L240:
	;
	v712 = int32(1)
	v715 = v699 + v712
	v716 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 0, 1))))
	if v716 != 0 {
		v698 = v698 + v712
		v699 = v715
		v700 = v700 - v712
		v701 = v716
		goto L234
	} else {
		goto L242
	}
L241:
	;
	goto L240
L242:
	;
	goto L235
L243:
	;
	v1025 = int32(2)
	goto L182
L244:
	;
	if v786-v788 == int32(0) {
		v1025 = int32(2)
		goto L182
	} else {
		goto L261
	}
L246:
	;
	goto L247
L247:
	;
	v749 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 0, 1))))
	if v749 != 0 {
		goto L249
	} else {
		goto L250
	}
L248:
	;
	v786 = F_tolower(m, v784)
	mBase = m.M
	v787 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v782)), 0, 1))))
	v788 = F_tolower(m, v787)
	mBase = m.M
	goto L244
L249:
	;
	v754 = v566 + int32(1)
	v755 = v742
	v756 = int32(9)
	v757 = v749
	goto L252
L250:
	;
	v776 = v742
	goto L251
L251:
	;
	v782 = v776
	v784 = int32(0)
	goto L248
L252:
	;
	v759 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755)), 0, 1))))
	if v759 == int32(0) {
		v782 = v755
		v784 = v757
		goto L248
	} else {
		goto L254
	}
L253:
	;
	v776 = v771
	goto L251
L254:
	;
	if v756 == int32(0) {
		v782 = v755
		v784 = v757
		goto L248
	} else {
		goto L255
	}
L255:
	;
	if v757 != v759 {
		goto L256
	} else {
		goto L257
	}
L256:
	;
	v765 = F_tolower(m, v757)
	mBase = m.M
	v766 = F_tolower(m, v759)
	mBase = m.M
	if v765 != v766 {
		v782 = v755
		v784 = v757
		goto L248
	} else {
		goto L259
	}
L257:
	;
	goto L258
L258:
	;
	v768 = int32(1)
	v771 = v755 + v768
	v772 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 0, 1))))
	if v772 != 0 {
		v754 = v754 + v768
		v755 = v771
		v756 = v756 - v768
		v757 = v772
		goto L252
	} else {
		goto L260
	}
L259:
	;
	goto L258
L260:
	;
	goto L253
L261:
	;
	if base.Ui32(v567) < base.Ui32(int32(17)) {
		goto L262
	} else {
		goto L263
	}
L262:
	;
	v856 = int32(8716732)
	goto L284
L263:
	;
	v800 = int32(8714472)
	goto L266
L264:
	;
	if v844-v846 != 0 {
		goto L262
	} else {
		goto L281
	}
L266:
	;
	goto L267
L267:
	;
	v807 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 0, 1))))
	if v807 != 0 {
		goto L269
	} else {
		goto L270
	}
L268:
	;
	v844 = F_tolower(m, v842)
	mBase = m.M
	v845 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 0, 1))))
	v846 = F_tolower(m, v845)
	mBase = m.M
	goto L264
L269:
	;
	v812 = v566 + int32(1)
	v813 = v800
	v814 = int32(16)
	v815 = v807
	goto L272
L270:
	;
	v834 = v800
	goto L271
L271:
	;
	v840 = v834
	v842 = int32(0)
	goto L268
L272:
	;
	v817 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v813)), 0, 1))))
	if v817 == int32(0) {
		v840 = v813
		v842 = v815
		goto L268
	} else {
		goto L274
	}
L273:
	;
	v834 = v829
	goto L271
L274:
	;
	if v814 == int32(0) {
		v840 = v813
		v842 = v815
		goto L268
	} else {
		goto L275
	}
L275:
	;
	if v815 != v817 {
		goto L276
	} else {
		goto L277
	}
L276:
	;
	v823 = F_tolower(m, v815)
	mBase = m.M
	v824 = F_tolower(m, v817)
	mBase = m.M
	if v823 != v824 {
		v840 = v813
		v842 = v815
		goto L268
	} else {
		goto L279
	}
L277:
	;
	goto L278
L278:
	;
	v826 = int32(1)
	v829 = v813 + v826
	v830 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 0, 1))))
	if v830 != 0 {
		v812 = v812 + v826
		v813 = v829
		v814 = v814 - v826
		v815 = v830
		goto L272
	} else {
		goto L280
	}
L279:
	;
	goto L278
L280:
	;
	goto L273
L281:
	;
	v1025 = int32(3)
	goto L182
L282:
	;
	if v900-v902 == int32(0) {
		v1025 = int32(3)
		goto L182
	} else {
		goto L299
	}
L284:
	;
	goto L285
L285:
	;
	v863 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 0, 1))))
	if v863 != 0 {
		goto L287
	} else {
		goto L288
	}
L286:
	;
	v900 = F_tolower(m, v898)
	mBase = m.M
	v901 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v896)), 0, 1))))
	v902 = F_tolower(m, v901)
	mBase = m.M
	goto L282
L287:
	;
	v868 = v566 + int32(1)
	v869 = v856
	v870 = int32(9)
	v871 = v863
	goto L290
L288:
	;
	v890 = v856
	goto L289
L289:
	;
	v896 = v890
	v898 = int32(0)
	goto L286
L290:
	;
	v873 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 0, 1))))
	if v873 == int32(0) {
		v896 = v869
		v898 = v871
		goto L286
	} else {
		goto L292
	}
L291:
	;
	v890 = v885
	goto L289
L292:
	;
	if v870 == int32(0) {
		v896 = v869
		v898 = v871
		goto L286
	} else {
		goto L293
	}
L293:
	;
	if v871 != v873 {
		goto L294
	} else {
		goto L295
	}
L294:
	;
	v879 = F_tolower(m, v871)
	mBase = m.M
	v880 = F_tolower(m, v873)
	mBase = m.M
	if v879 != v880 {
		v896 = v869
		v898 = v871
		goto L286
	} else {
		goto L297
	}
L295:
	;
	goto L296
L296:
	;
	v882 = int32(1)
	v885 = v869 + v882
	v886 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v868)), 0, 1))))
	if v886 != 0 {
		v868 = v868 + v882
		v869 = v885
		v870 = v870 - v882
		v871 = v886
		goto L290
	} else {
		goto L298
	}
L297:
	;
	goto L296
L298:
	;
	goto L291
L299:
	;
	if base.Ui32(int32(19)) <= base.Ui32(v567) {
		goto L301
	} else {
		goto L302
	}
L300:
	;
	v1025 = int32(4)
	goto L182
L301:
	;
	v914 = int32(8714435)
	goto L306
L302:
	;
	goto L303
L303:
	;
	v970 = int32(8716721)
	goto L324
L304:
	;
	if v958-v960 == int32(0) {
		goto L300
	} else {
		goto L321
	}
L306:
	;
	goto L307
L307:
	;
	v921 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 0, 1))))
	if v921 != 0 {
		goto L309
	} else {
		goto L310
	}
L308:
	;
	v958 = F_tolower(m, v956)
	mBase = m.M
	v959 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954)), 0, 1))))
	v960 = F_tolower(m, v959)
	mBase = m.M
	goto L304
L309:
	;
	v926 = v566 + int32(1)
	v927 = v914
	v928 = int32(18)
	v929 = v921
	goto L312
L310:
	;
	v948 = v914
	goto L311
L311:
	;
	v954 = v948
	v956 = int32(0)
	goto L308
L312:
	;
	v931 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v927)), 0, 1))))
	if v931 == int32(0) {
		v954 = v927
		v956 = v929
		goto L308
	} else {
		goto L314
	}
L313:
	;
	v948 = v943
	goto L311
L314:
	;
	if v928 == int32(0) {
		v954 = v927
		v956 = v929
		goto L308
	} else {
		goto L315
	}
L315:
	;
	if v929 != v931 {
		goto L316
	} else {
		goto L317
	}
L316:
	;
	v937 = F_tolower(m, v929)
	mBase = m.M
	v938 = F_tolower(m, v931)
	mBase = m.M
	if v937 != v938 {
		v954 = v927
		v956 = v929
		goto L308
	} else {
		goto L319
	}
L317:
	;
	goto L318
L318:
	;
	v940 = int32(1)
	v943 = v927 + v940
	v944 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v926)), 0, 1))))
	if v944 != 0 {
		v926 = v926 + v940
		v927 = v943
		v928 = v928 - v940
		v929 = v944
		goto L312
	} else {
		goto L320
	}
L319:
	;
	goto L318
L320:
	;
	goto L313
L321:
	;
	goto L303
L322:
	;
	if v1014-v1016 != 0 {
		v1040 = v566
		v1041 = v565
		goto L181
	} else {
		goto L339
	}
L324:
	;
	goto L325
L325:
	;
	v977 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 0, 1))))
	if v977 != 0 {
		goto L327
	} else {
		goto L328
	}
L326:
	;
	v1014 = F_tolower(m, v1012)
	mBase = m.M
	v1015 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1010)), 0, 1))))
	v1016 = F_tolower(m, v1015)
	mBase = m.M
	goto L322
L327:
	;
	v982 = v566 + int32(1)
	v983 = v970
	v984 = int32(9)
	v985 = v977
	goto L330
L328:
	;
	v1004 = v970
	goto L329
L329:
	;
	v1010 = v1004
	v1012 = int32(0)
	goto L326
L330:
	;
	v987 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983)), 0, 1))))
	if v987 == int32(0) {
		v1010 = v983
		v1012 = v985
		goto L326
	} else {
		goto L332
	}
L331:
	;
	v1004 = v999
	goto L329
L332:
	;
	if v984 == int32(0) {
		v1010 = v983
		v1012 = v985
		goto L326
	} else {
		goto L333
	}
L333:
	;
	if v985 != v987 {
		goto L334
	} else {
		goto L335
	}
L334:
	;
	v993 = F_tolower(m, v985)
	mBase = m.M
	v994 = F_tolower(m, v987)
	mBase = m.M
	if v993 != v994 {
		v1010 = v983
		v1012 = v985
		goto L326
	} else {
		goto L337
	}
L335:
	;
	goto L336
L336:
	;
	v996 = int32(1)
	v999 = v983 + v996
	v1000 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v982)), 0, 1))))
	if v1000 != 0 {
		v982 = v982 + v996
		v983 = v999
		v984 = v984 - v996
		v985 = v1000
		goto L330
	} else {
		goto L338
	}
L337:
	;
	goto L336
L338:
	;
	goto L331
L339:
	;
	goto L300
L340:
	;
	v1035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 112, 4)))
	if v1035 != int32(7) {
		goto L179
	} else {
		goto L341
	}
L341:
	;
	v1038 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 124, 4)))
	v1039 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 116, 4)))
	v1040 = v1038
	v1041 = v1039
	goto L181
L342:
	;
	v1047 = int32(8715853)
	goto L347
L343:
	;
	goto L344
L344:
	;
	if v1043 == int32(20) {
		goto L171
	} else {
		goto L518
	}
L345:
	;
	if v1091-v1093 == int32(0) {
		v2068 = int32(120)
		goto L168
	} else {
		goto L362
	}
L347:
	;
	goto L348
L348:
	;
	v1054 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 0, 1))))
	if v1054 != 0 {
		goto L350
	} else {
		goto L351
	}
L349:
	;
	v1091 = F_tolower(m, v1089)
	mBase = m.M
	v1092 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1087)), 0, 1))))
	v1093 = F_tolower(m, v1092)
	mBase = m.M
	goto L345
L350:
	;
	v1059 = v1040 + int32(1)
	v1060 = v1047
	v1061 = int32(20)
	v1062 = v1054
	goto L353
L351:
	;
	v1081 = v1047
	goto L352
L352:
	;
	v1087 = v1081
	v1089 = int32(0)
	goto L349
L353:
	;
	v1064 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 0, 1))))
	if v1064 == int32(0) {
		v1087 = v1060
		v1089 = v1062
		goto L349
	} else {
		goto L355
	}
L354:
	;
	v1081 = v1076
	goto L352
L355:
	;
	if v1061 == int32(0) {
		v1087 = v1060
		v1089 = v1062
		goto L349
	} else {
		goto L356
	}
L356:
	;
	if v1062 != v1064 {
		goto L357
	} else {
		goto L358
	}
L357:
	;
	v1070 = F_tolower(m, v1062)
	mBase = m.M
	v1071 = F_tolower(m, v1064)
	mBase = m.M
	if v1070 != v1071 {
		v1087 = v1060
		v1089 = v1062
		goto L349
	} else {
		goto L360
	}
L358:
	;
	goto L359
L359:
	;
	v1073 = int32(1)
	v1076 = v1060 + v1073
	v1077 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1059)), 0, 1))))
	if v1077 != 0 {
		v1059 = v1059 + v1073
		v1060 = v1076
		v1061 = v1061 - v1073
		v1062 = v1077
		goto L353
	} else {
		goto L361
	}
L360:
	;
	goto L359
L361:
	;
	goto L354
L362:
	;
	v1104 = int32(8715875)
	goto L365
L363:
	;
	if v1148-v1150 == int32(0) {
		v2068 = int32(124)
		goto L168
	} else {
		goto L380
	}
L365:
	;
	goto L366
L366:
	;
	v1111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 0, 1))))
	if v1111 != 0 {
		goto L368
	} else {
		goto L369
	}
L367:
	;
	v1148 = F_tolower(m, v1146)
	mBase = m.M
	v1149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1144)), 0, 1))))
	v1150 = F_tolower(m, v1149)
	mBase = m.M
	goto L363
L368:
	;
	v1116 = v1040 + int32(1)
	v1117 = v1104
	v1118 = int32(19)
	v1119 = v1111
	goto L371
L369:
	;
	v1138 = v1104
	goto L370
L370:
	;
	v1144 = v1138
	v1146 = int32(0)
	goto L367
L371:
	;
	v1121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1117)), 0, 1))))
	if v1121 == int32(0) {
		v1144 = v1117
		v1146 = v1119
		goto L367
	} else {
		goto L373
	}
L372:
	;
	v1138 = v1133
	goto L370
L373:
	;
	if v1118 == int32(0) {
		v1144 = v1117
		v1146 = v1119
		goto L367
	} else {
		goto L374
	}
L374:
	;
	if v1119 != v1121 {
		goto L375
	} else {
		goto L376
	}
L375:
	;
	v1127 = F_tolower(m, v1119)
	mBase = m.M
	v1128 = F_tolower(m, v1121)
	mBase = m.M
	if v1127 != v1128 {
		v1144 = v1117
		v1146 = v1119
		goto L367
	} else {
		goto L378
	}
L376:
	;
	goto L377
L377:
	;
	v1130 = int32(1)
	v1133 = v1117 + v1130
	v1134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1116)), 0, 1))))
	if v1134 != 0 {
		v1116 = v1116 + v1130
		v1117 = v1133
		v1118 = v1118 - v1130
		v1119 = v1134
		goto L371
	} else {
		goto L379
	}
L378:
	;
	goto L377
L379:
	;
	goto L372
L380:
	;
	if base.Ui32(int32(25)) <= base.Ui32(v1043) {
		goto L382
	} else {
		goto L383
	}
L381:
	;
	if base.Ui32(int32(27)) <= base.Ui32(v1043) {
		goto L442
	} else {
		goto L443
	}
L382:
	;
	v1163 = int32(8715896)
	goto L387
L383:
	;
	goto L384
L384:
	;
	if v1043 != int32(24) {
		goto L170
	} else {
		goto L421
	}
L385:
	;
	if v1207-v1209 == int32(0) {
		v2068 = int32(128)
		goto L168
	} else {
		goto L402
	}
L387:
	;
	goto L388
L388:
	;
	v1170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 0, 1))))
	if v1170 != 0 {
		goto L390
	} else {
		goto L391
	}
L389:
	;
	v1207 = F_tolower(m, v1205)
	mBase = m.M
	v1208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1203)), 0, 1))))
	v1209 = F_tolower(m, v1208)
	mBase = m.M
	goto L385
L390:
	;
	v1175 = v1040 + int32(1)
	v1176 = v1163
	v1177 = int32(24)
	v1178 = v1170
	goto L393
L391:
	;
	v1197 = v1163
	goto L392
L392:
	;
	v1203 = v1197
	v1205 = int32(0)
	goto L389
L393:
	;
	v1180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1176)), 0, 1))))
	if v1180 == int32(0) {
		v1203 = v1176
		v1205 = v1178
		goto L389
	} else {
		goto L395
	}
L394:
	;
	v1197 = v1192
	goto L392
L395:
	;
	if v1177 == int32(0) {
		v1203 = v1176
		v1205 = v1178
		goto L389
	} else {
		goto L396
	}
L396:
	;
	if v1178 != v1180 {
		goto L397
	} else {
		goto L398
	}
L397:
	;
	v1186 = F_tolower(m, v1178)
	mBase = m.M
	v1187 = F_tolower(m, v1180)
	mBase = m.M
	if v1186 != v1187 {
		v1203 = v1176
		v1205 = v1178
		goto L389
	} else {
		goto L400
	}
L398:
	;
	goto L399
L399:
	;
	v1189 = int32(1)
	v1192 = v1176 + v1189
	v1193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1175)), 0, 1))))
	if v1193 != 0 {
		v1175 = v1175 + v1189
		v1176 = v1192
		v1177 = v1177 - v1189
		v1178 = v1193
		goto L393
	} else {
		goto L401
	}
L400:
	;
	goto L399
L401:
	;
	goto L394
L402:
	;
	v1219 = int32(8715922)
	goto L405
L403:
	;
	if v1263-v1265 != 0 {
		goto L381
	} else {
		goto L420
	}
L405:
	;
	goto L406
L406:
	;
	v1226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 0, 1))))
	if v1226 != 0 {
		goto L408
	} else {
		goto L409
	}
L407:
	;
	v1263 = F_tolower(m, v1261)
	mBase = m.M
	v1264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1259)), 0, 1))))
	v1265 = F_tolower(m, v1264)
	mBase = m.M
	goto L403
L408:
	;
	v1231 = v1040 + int32(1)
	v1232 = v1219
	v1233 = int32(23)
	v1234 = v1226
	goto L411
L409:
	;
	v1253 = v1219
	goto L410
L410:
	;
	v1259 = v1253
	v1261 = int32(0)
	goto L407
L411:
	;
	v1236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1232)), 0, 1))))
	if v1236 == int32(0) {
		v1259 = v1232
		v1261 = v1234
		goto L407
	} else {
		goto L413
	}
L412:
	;
	v1253 = v1248
	goto L410
L413:
	;
	if v1233 == int32(0) {
		v1259 = v1232
		v1261 = v1234
		goto L407
	} else {
		goto L414
	}
L414:
	;
	if v1234 != v1236 {
		goto L415
	} else {
		goto L416
	}
L415:
	;
	v1242 = F_tolower(m, v1234)
	mBase = m.M
	v1243 = F_tolower(m, v1236)
	mBase = m.M
	if v1242 != v1243 {
		v1259 = v1232
		v1261 = v1234
		goto L407
	} else {
		goto L418
	}
L416:
	;
	goto L417
L417:
	;
	v1245 = int32(1)
	v1248 = v1232 + v1245
	v1249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231)), 0, 1))))
	if v1249 != 0 {
		v1231 = v1231 + v1245
		v1232 = v1248
		v1233 = v1233 - v1245
		v1234 = v1249
		goto L411
	} else {
		goto L419
	}
L418:
	;
	goto L417
L419:
	;
	goto L412
L420:
	;
	v2068 = int32(132)
	goto L168
L421:
	;
	v1276 = int32(8715922)
	goto L424
L422:
	;
	if v1320-v1322 != 0 {
		goto L170
	} else {
		goto L439
	}
L424:
	;
	goto L425
L425:
	;
	v1283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 0, 1))))
	if v1283 != 0 {
		goto L427
	} else {
		goto L428
	}
L426:
	;
	v1320 = F_tolower(m, v1318)
	mBase = m.M
	v1321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1316)), 0, 1))))
	v1322 = F_tolower(m, v1321)
	mBase = m.M
	goto L422
L427:
	;
	v1288 = v1040 + int32(1)
	v1289 = v1276
	v1290 = int32(23)
	v1291 = v1283
	goto L430
L428:
	;
	v1310 = v1276
	goto L429
L429:
	;
	v1316 = v1310
	v1318 = int32(0)
	goto L426
L430:
	;
	v1293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 0, 1))))
	if v1293 == int32(0) {
		v1316 = v1289
		v1318 = v1291
		goto L426
	} else {
		goto L432
	}
L431:
	;
	v1310 = v1305
	goto L429
L432:
	;
	if v1290 == int32(0) {
		v1316 = v1289
		v1318 = v1291
		goto L426
	} else {
		goto L433
	}
L433:
	;
	if v1291 != v1293 {
		goto L434
	} else {
		goto L435
	}
L434:
	;
	v1299 = F_tolower(m, v1291)
	mBase = m.M
	v1300 = F_tolower(m, v1293)
	mBase = m.M
	if v1299 != v1300 {
		v1316 = v1289
		v1318 = v1291
		goto L426
	} else {
		goto L437
	}
L435:
	;
	goto L436
L436:
	;
	v1302 = int32(1)
	v1305 = v1289 + v1302
	v1306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1288)), 0, 1))))
	if v1306 != 0 {
		v1288 = v1288 + v1302
		v1289 = v1305
		v1290 = v1290 - v1302
		v1291 = v1306
		goto L430
	} else {
		goto L438
	}
L437:
	;
	goto L436
L438:
	;
	goto L431
L439:
	;
	v2068 = int32(132)
	goto L168
L440:
	;
	v1502 = int32(8715974)
	goto L502
L441:
	;
	v1391 = int32(8716028)
	goto L466
L442:
	;
	v1333 = int32(8716000)
	goto L447
L443:
	;
	goto L444
L444:
	;
	if v1043 == int32(25) {
		goto L440
	} else {
		goto L463
	}
L445:
	;
	if v1377-v1379 != 0 {
		goto L441
	} else {
		goto L462
	}
L447:
	;
	goto L448
L448:
	;
	v1340 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 0, 1))))
	if v1340 != 0 {
		goto L450
	} else {
		goto L451
	}
L449:
	;
	v1377 = F_tolower(m, v1375)
	mBase = m.M
	v1378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1373)), 0, 1))))
	v1379 = F_tolower(m, v1378)
	mBase = m.M
	goto L445
L450:
	;
	v1345 = v1040 + int32(1)
	v1346 = v1333
	v1347 = int32(26)
	v1348 = v1340
	goto L453
L451:
	;
	v1367 = v1333
	goto L452
L452:
	;
	v1373 = v1367
	v1375 = int32(0)
	goto L449
L453:
	;
	v1350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1346)), 0, 1))))
	if v1350 == int32(0) {
		v1373 = v1346
		v1375 = v1348
		goto L449
	} else {
		goto L455
	}
L454:
	;
	v1367 = v1362
	goto L452
L455:
	;
	if v1347 == int32(0) {
		v1373 = v1346
		v1375 = v1348
		goto L449
	} else {
		goto L456
	}
L456:
	;
	if v1348 != v1350 {
		goto L457
	} else {
		goto L458
	}
L457:
	;
	v1356 = F_tolower(m, v1348)
	mBase = m.M
	v1357 = F_tolower(m, v1350)
	mBase = m.M
	if v1356 != v1357 {
		v1373 = v1346
		v1375 = v1348
		goto L449
	} else {
		goto L460
	}
L458:
	;
	goto L459
L459:
	;
	v1359 = int32(1)
	v1362 = v1346 + v1359
	v1363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 0, 1))))
	if v1363 != 0 {
		v1345 = v1345 + v1359
		v1346 = v1362
		v1347 = v1347 - v1359
		v1348 = v1363
		goto L453
	} else {
		goto L461
	}
L460:
	;
	goto L459
L461:
	;
	goto L454
L462:
	;
	v2068 = int32(136)
	goto L168
L463:
	;
	goto L441
L464:
	;
	if v1435-v1437 == int32(0) {
		v2068 = int32(140)
		goto L168
	} else {
		goto L481
	}
L466:
	;
	goto L467
L467:
	;
	v1398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 0, 1))))
	if v1398 != 0 {
		goto L469
	} else {
		goto L470
	}
L468:
	;
	v1435 = F_tolower(m, v1433)
	mBase = m.M
	v1436 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1431)), 0, 1))))
	v1437 = F_tolower(m, v1436)
	mBase = m.M
	goto L464
L469:
	;
	v1403 = v1040 + int32(1)
	v1404 = v1391
	v1405 = int32(25)
	v1406 = v1398
	goto L472
L470:
	;
	v1425 = v1391
	goto L471
L471:
	;
	v1431 = v1425
	v1433 = int32(0)
	goto L468
L472:
	;
	v1408 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1404)), 0, 1))))
	if v1408 == int32(0) {
		v1431 = v1404
		v1433 = v1406
		goto L468
	} else {
		goto L474
	}
L473:
	;
	v1425 = v1420
	goto L471
L474:
	;
	if v1405 == int32(0) {
		v1431 = v1404
		v1433 = v1406
		goto L468
	} else {
		goto L475
	}
L475:
	;
	if v1406 != v1408 {
		goto L476
	} else {
		goto L477
	}
L476:
	;
	v1414 = F_tolower(m, v1406)
	mBase = m.M
	v1415 = F_tolower(m, v1408)
	mBase = m.M
	if v1414 != v1415 {
		v1431 = v1404
		v1433 = v1406
		goto L468
	} else {
		goto L479
	}
L477:
	;
	goto L478
L478:
	;
	v1417 = int32(1)
	v1420 = v1404 + v1417
	v1421 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1403)), 0, 1))))
	if v1421 != 0 {
		v1403 = v1403 + v1417
		v1404 = v1420
		v1405 = v1405 - v1417
		v1406 = v1421
		goto L472
	} else {
		goto L480
	}
L479:
	;
	goto L478
L480:
	;
	goto L473
L481:
	;
	v1447 = int32(8715947)
	goto L484
L482:
	;
	if v1491-v1493 != 0 {
		goto L440
	} else {
		goto L499
	}
L484:
	;
	goto L485
L485:
	;
	v1454 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 0, 1))))
	if v1454 != 0 {
		goto L487
	} else {
		goto L488
	}
L486:
	;
	v1491 = F_tolower(m, v1489)
	mBase = m.M
	v1492 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1487)), 0, 1))))
	v1493 = F_tolower(m, v1492)
	mBase = m.M
	goto L482
L487:
	;
	v1459 = v1040 + int32(1)
	v1460 = v1447
	v1461 = int32(25)
	v1462 = v1454
	goto L490
L488:
	;
	v1481 = v1447
	goto L489
L489:
	;
	v1487 = v1481
	v1489 = int32(0)
	goto L486
L490:
	;
	v1464 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1460)), 0, 1))))
	if v1464 == int32(0) {
		v1487 = v1460
		v1489 = v1462
		goto L486
	} else {
		goto L492
	}
L491:
	;
	v1481 = v1476
	goto L489
L492:
	;
	if v1461 == int32(0) {
		v1487 = v1460
		v1489 = v1462
		goto L486
	} else {
		goto L493
	}
L493:
	;
	if v1462 != v1464 {
		goto L494
	} else {
		goto L495
	}
L494:
	;
	v1470 = F_tolower(m, v1462)
	mBase = m.M
	v1471 = F_tolower(m, v1464)
	mBase = m.M
	if v1470 != v1471 {
		v1487 = v1460
		v1489 = v1462
		goto L486
	} else {
		goto L497
	}
L495:
	;
	goto L496
L496:
	;
	v1473 = int32(1)
	v1476 = v1460 + v1473
	v1477 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1459)), 0, 1))))
	if v1477 != 0 {
		v1459 = v1459 + v1473
		v1460 = v1476
		v1461 = v1461 - v1473
		v1462 = v1477
		goto L490
	} else {
		goto L498
	}
L497:
	;
	goto L496
L498:
	;
	goto L491
L499:
	;
	v2068 = int32(144)
	goto L168
L500:
	;
	if v1546-v1548 != 0 {
		goto L170
	} else {
		goto L517
	}
L502:
	;
	goto L503
L503:
	;
	v1509 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 0, 1))))
	if v1509 != 0 {
		goto L505
	} else {
		goto L506
	}
L504:
	;
	v1546 = F_tolower(m, v1544)
	mBase = m.M
	v1547 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1542)), 0, 1))))
	v1548 = F_tolower(m, v1547)
	mBase = m.M
	goto L500
L505:
	;
	v1514 = v1040 + int32(1)
	v1515 = v1502
	v1516 = int32(24)
	v1517 = v1509
	goto L508
L506:
	;
	v1536 = v1502
	goto L507
L507:
	;
	v1542 = v1536
	v1544 = int32(0)
	goto L504
L508:
	;
	v1519 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1515)), 0, 1))))
	if v1519 == int32(0) {
		v1542 = v1515
		v1544 = v1517
		goto L504
	} else {
		goto L510
	}
L509:
	;
	v1536 = v1531
	goto L507
L510:
	;
	if v1516 == int32(0) {
		v1542 = v1515
		v1544 = v1517
		goto L504
	} else {
		goto L511
	}
L511:
	;
	if v1517 != v1519 {
		goto L512
	} else {
		goto L513
	}
L512:
	;
	v1525 = F_tolower(m, v1517)
	mBase = m.M
	v1526 = F_tolower(m, v1519)
	mBase = m.M
	if v1525 != v1526 {
		v1542 = v1515
		v1544 = v1517
		goto L504
	} else {
		goto L515
	}
L513:
	;
	goto L514
L514:
	;
	v1528 = int32(1)
	v1531 = v1515 + v1528
	v1532 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1514)), 0, 1))))
	if v1532 != 0 {
		v1514 = v1514 + v1528
		v1515 = v1531
		v1516 = v1516 - v1528
		v1517 = v1532
		goto L508
	} else {
		goto L516
	}
L515:
	;
	goto L514
L516:
	;
	goto L509
L517:
	;
	v2068 = int32(148)
	goto L168
L518:
	;
	if base.Ui32(int32(16)) <= base.Ui32(v1043) {
		goto L170
	} else {
		goto L519
	}
L519:
	;
	if v1043 != int32(15) {
		goto L13
	} else {
		goto L520
	}
L520:
	;
	v1563 = int32(8715737)
	goto L523
L521:
	;
	if v1607-v1609 != 0 {
		goto L169
	} else {
		goto L538
	}
L523:
	;
	goto L524
L524:
	;
	v1570 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 0, 1))))
	if v1570 != 0 {
		goto L526
	} else {
		goto L527
	}
L525:
	;
	v1607 = F_tolower(m, v1605)
	mBase = m.M
	v1608 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1603)), 0, 1))))
	v1609 = F_tolower(m, v1608)
	mBase = m.M
	goto L521
L526:
	;
	v1575 = v1040 + int32(1)
	v1576 = v1563
	v1577 = int32(14)
	v1578 = v1570
	goto L529
L527:
	;
	v1597 = v1563
	goto L528
L528:
	;
	v1603 = v1597
	v1605 = int32(0)
	goto L525
L529:
	;
	v1580 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1576)), 0, 1))))
	if v1580 == int32(0) {
		v1603 = v1576
		v1605 = v1578
		goto L525
	} else {
		goto L531
	}
L530:
	;
	v1597 = v1592
	goto L528
L531:
	;
	if v1577 == int32(0) {
		v1603 = v1576
		v1605 = v1578
		goto L525
	} else {
		goto L532
	}
L532:
	;
	if v1578 != v1580 {
		goto L533
	} else {
		goto L534
	}
L533:
	;
	v1586 = F_tolower(m, v1578)
	mBase = m.M
	v1587 = F_tolower(m, v1580)
	mBase = m.M
	if v1586 != v1587 {
		v1603 = v1576
		v1605 = v1578
		goto L525
	} else {
		goto L536
	}
L534:
	;
	goto L535
L535:
	;
	v1589 = int32(1)
	v1592 = v1576 + v1589
	v1593 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1575)), 0, 1))))
	if v1593 != 0 {
		v1575 = v1575 + v1589
		v1576 = v1592
		v1577 = v1577 - v1589
		v1578 = v1593
		goto L529
	} else {
		goto L537
	}
L536:
	;
	goto L535
L537:
	;
	goto L530
L538:
	;
	v2068 = int32(156)
	goto L168
L539:
	;
	if v1625 == int32(0) {
		goto L13
	} else {
		goto L540
	}
L540:
	;
	goto L167
L541:
	;
	v1637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 4)))
	if v1637 != int32(400) {
		goto L545
	} else {
		goto L546
	}
L542:
	;
	v1665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 4)))
	if v1665 != 0 {
		goto L559
	} else {
		goto L560
	}
L543:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v1661
	v1663 = v1659
	goto L542
L544:
	;
	v1659 = v1657
	v1661 = int32(9102752)
	goto L543
L545:
	;
	if v1637 == int32(520) {
		goto L548
	} else {
		goto L549
	}
L546:
	;
	goto L547
L547:
	;
	v1657 = int32(18410000)
	goto L544
L548:
	;
	v1659 = int32(18424280)
	v1661 = int32(9102800)
	goto L543
L549:
	;
	goto L550
L550:
	;
	if v1637 == int32(1400) {
		goto L551
	} else {
		goto L552
	}
L551:
	;
	v1659 = int32(18185760)
	v1661 = int32(9102816)
	goto L543
L552:
	;
	goto L553
L553:
	;
	v1648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v1648 != 0 {
		goto L554
	} else {
		goto L555
	}
L554:
	;
	v1650 = v1648
	goto L556
L555:
	;
	v1650 = int32(18410000)
	goto L556
L556:
	;
	v1651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v1651 == int32(0) {
		v1657 = v1650
		goto L544
	} else {
		goto L557
	}
L557:
	;
	v1663 = v1650
	goto L542
L558:
	;
	v1674 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 104, 1))))
	if v1674 == int32(0) {
		goto L564
	} else {
		goto L565
	}
L559:
	;
	v1668 = v1665
	goto L561
L560:
	;
	v1666 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	if v1666 != 0 {
		goto L558
	} else {
		goto L562
	}
L561:
	;
	v1669 = int32(-1)
	v1672 = v1669<<(uint(v1668)%32) ^ v1669
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))) = uint8(v1672)
	goto L563
L562:
	;
	v1668 = int32(1)
	goto L561
L563:
	;
	goto L558
L564:
	;
	v1677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v1677 | int32(4194304)
	goto L566
L565:
	;
	goto L566
L566:
	;
	v1681 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 105, 1))))
	if v1681 != 0 {
		goto L567
	} else {
		goto L568
	}
L567:
	;
	v1691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if base.Ui32(int32(-54)) <= base.Ui32(v1691-int32(309)) {
		goto L573
	} else {
		goto L574
	}
L568:
	;
	v1682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v1682 | int32(8388608)
	v1686 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 106, 1))))
	if v1686 != 0 {
		goto L567
	} else {
		goto L569
	}
L569:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v1682 | int32(25165824)
	goto L567
L570:
	;
	v1774 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	if base.Ui32(int32(2)) <= base.Ui32(v1774) {
		goto L589
	} else {
		goto L590
	}
L571:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v1771
	goto L570
L572:
	;
	v1766 = int32(0)
	base.MemoryFill(m, v1715, v1766, int32(172))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v1766
	goto L12
L573:
	;
	v1700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1691<<(uint(int32(4))%32)+int32(18403148))), 0, 4)))
	v1715 = int32(base.Ui32(v1700)>>(uint(int32(8))%32))&int32(7)*int32(4472) + int32(18895616) + int32(base.Ui32(v1700)>>(uint(int32(3))%32))&int32(31)*int32(172)
	v1716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1715)), 8, 4)))
	if v1716 != 0 {
		v1771 = v1715
		goto L571
	} else {
		goto L576
	}
L574:
	;
	goto L575
L575:
	;
	if v1691&int32(-2048) == int32(2048) {
		goto L579
	} else {
		goto L580
	}
L576:
	;
	v1720 = F_my_uca_info_init(m, l1, v1715, v13+int32(72), l0, v1663, int32(7))
	mBase = m.M
	v1721 = m.ExcPending
	if v1721 != 0 {
		goto L9
	} else {
		goto L577
	}
L577:
	;
	if v1720 != 0 {
		goto L572
	} else {
		goto L578
	}
L578:
	;
	v1771 = v1715
	goto L571
L579:
	;
	v1740 = int32(base.Ui32(v1691)>>(uint(int32(8))%32))&int32(7)*int32(4472) + int32(18895616) + int32(base.Ui32(v1691)>>(uint(int32(3))%32))&int32(31)*int32(172)
	v1741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1740)), 8, 4)))
	if v1741 != 0 {
		v1771 = v1740
		goto L571
	} else {
		goto L582
	}
L580:
	;
	goto L581
L581:
	;
	v1755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
	v1756 = m.T0[v1755].(func(*base.Module, int32) int32)(m, int32(172))
	mBase = m.M
	v1757 = m.ExcPending
	if v1757 != 0 {
		goto L9
	} else {
		goto L585
	}
L582:
	;
	v1745 = F_my_uca_info_init(m, l1, v1740, v13+int32(72), l0, v1663, int32(7))
	mBase = m.M
	v1746 = m.ExcPending
	if v1746 != 0 {
		goto L9
	} else {
		goto L583
	}
L583:
	;
	if v1745 == int32(0) {
		v1771 = v1740
		goto L571
	} else {
		goto L584
	}
L584:
	;
	v1749 = int32(0)
	base.MemoryFill(m, v1740, v1749, int32(172))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v1749
	goto L12
L585:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v1756
	if v1756 == int32(0) {
		goto L12
	} else {
		goto L586
	}
L586:
	;
	v1763 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	v1764 = F_my_uca_info_init(m, l1, v1756, v13+int32(72), l0, v1663, v1763)
	mBase = m.M
	v1765 = m.ExcPending
	if v1765 != 0 {
		goto L9
	} else {
		goto L587
	}
L587:
	;
	if v1764 != 0 {
		goto L12
	} else {
		goto L588
	}
L588:
	;
	goto L570
L589:
	;
	v1779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v1779&int32(131072) != 0 {
		goto L592
	} else {
		goto L593
	}
L590:
	;
	goto L591
L591:
	;
	v1784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 92, 4)))
	v1785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
	m.T0[v1785].(func(*base.Module, int32))(m, v1784)
	mBase = m.M
	v1787 = m.ExcPending
	if v1787 != 0 {
		goto L9
	} else {
		goto L595
	}
L592:
	;
	v1782 = int32(9710892)
	goto L594
L593:
	;
	v1782 = int32(9710824)
	goto L594
L594:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v1782
	goto L591
L595:
	;
	v2292 = int32(0)
	goto L4
L596:
	;
	if v1833-v1835 != 0 {
		goto L170
	} else {
		goto L613
	}
L598:
	;
	goto L599
L599:
	;
	v1796 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 0, 1))))
	if v1796 != 0 {
		goto L601
	} else {
		goto L602
	}
L600:
	;
	v1833 = F_tolower(m, v1831)
	mBase = m.M
	v1834 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1829)), 0, 1))))
	v1835 = F_tolower(m, v1834)
	mBase = m.M
	goto L596
L601:
	;
	v1801 = v1040 + int32(1)
	v1802 = v1789
	v1803 = int32(19)
	v1804 = v1796
	goto L604
L602:
	;
	v1823 = v1789
	goto L603
L603:
	;
	v1829 = v1823
	v1831 = int32(0)
	goto L600
L604:
	;
	v1806 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1802)), 0, 1))))
	if v1806 == int32(0) {
		v1829 = v1802
		v1831 = v1804
		goto L600
	} else {
		goto L606
	}
L605:
	;
	v1823 = v1818
	goto L603
L606:
	;
	if v1803 == int32(0) {
		v1829 = v1802
		v1831 = v1804
		goto L600
	} else {
		goto L607
	}
L607:
	;
	if v1804 != v1806 {
		goto L608
	} else {
		goto L609
	}
L608:
	;
	v1812 = F_tolower(m, v1804)
	mBase = m.M
	v1813 = F_tolower(m, v1806)
	mBase = m.M
	if v1812 != v1813 {
		v1829 = v1802
		v1831 = v1804
		goto L600
	} else {
		goto L611
	}
L609:
	;
	goto L610
L610:
	;
	v1815 = int32(1)
	v1818 = v1802 + v1815
	v1819 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1801)), 0, 1))))
	if v1819 != 0 {
		v1801 = v1801 + v1815
		v1802 = v1818
		v1803 = v1803 - v1815
		v1804 = v1819
		goto L604
	} else {
		goto L612
	}
L611:
	;
	goto L610
L612:
	;
	goto L605
L613:
	;
	v2068 = int32(124)
	goto L168
L614:
	;
	if v1889-v1891 == int32(0) {
		v2068 = int32(152)
		goto L168
	} else {
		goto L631
	}
L616:
	;
	goto L617
L617:
	;
	v1852 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 0, 1))))
	if v1852 != 0 {
		goto L619
	} else {
		goto L620
	}
L618:
	;
	v1889 = F_tolower(m, v1887)
	mBase = m.M
	v1890 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1885)), 0, 1))))
	v1891 = F_tolower(m, v1890)
	mBase = m.M
	goto L614
L619:
	;
	v1857 = v1040 + int32(1)
	v1858 = v1845
	v1859 = int32(15)
	v1860 = v1852
	goto L622
L620:
	;
	v1879 = v1845
	goto L621
L621:
	;
	v1885 = v1879
	v1887 = int32(0)
	goto L618
L622:
	;
	v1862 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1858)), 0, 1))))
	if v1862 == int32(0) {
		v1885 = v1858
		v1887 = v1860
		goto L618
	} else {
		goto L624
	}
L623:
	;
	v1879 = v1874
	goto L621
L624:
	;
	if v1859 == int32(0) {
		v1885 = v1858
		v1887 = v1860
		goto L618
	} else {
		goto L625
	}
L625:
	;
	if v1860 != v1862 {
		goto L626
	} else {
		goto L627
	}
L626:
	;
	v1868 = F_tolower(m, v1860)
	mBase = m.M
	v1869 = F_tolower(m, v1862)
	mBase = m.M
	if v1868 != v1869 {
		v1885 = v1858
		v1887 = v1860
		goto L618
	} else {
		goto L629
	}
L627:
	;
	goto L628
L628:
	;
	v1871 = int32(1)
	v1874 = v1858 + v1871
	v1875 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1857)), 0, 1))))
	if v1875 != 0 {
		v1857 = v1857 + v1871
		v1858 = v1874
		v1859 = v1859 - v1871
		v1860 = v1875
		goto L622
	} else {
		goto L630
	}
L629:
	;
	goto L628
L630:
	;
	goto L623
L631:
	;
	v1902 = int32(8715737)
	goto L634
L632:
	;
	if v1946-v1948 == int32(0) {
		v2068 = int32(156)
		goto L168
	} else {
		goto L649
	}
L634:
	;
	goto L635
L635:
	;
	v1909 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 0, 1))))
	if v1909 != 0 {
		goto L637
	} else {
		goto L638
	}
L636:
	;
	v1946 = F_tolower(m, v1944)
	mBase = m.M
	v1947 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1942)), 0, 1))))
	v1948 = F_tolower(m, v1947)
	mBase = m.M
	goto L632
L637:
	;
	v1914 = v1040 + int32(1)
	v1915 = v1902
	v1916 = int32(14)
	v1917 = v1909
	goto L640
L638:
	;
	v1936 = v1902
	goto L639
L639:
	;
	v1942 = v1936
	v1944 = int32(0)
	goto L636
L640:
	;
	v1919 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1915)), 0, 1))))
	if v1919 == int32(0) {
		v1942 = v1915
		v1944 = v1917
		goto L636
	} else {
		goto L642
	}
L641:
	;
	v1936 = v1931
	goto L639
L642:
	;
	if v1916 == int32(0) {
		v1942 = v1915
		v1944 = v1917
		goto L636
	} else {
		goto L643
	}
L643:
	;
	if v1917 != v1919 {
		goto L644
	} else {
		goto L645
	}
L644:
	;
	v1925 = F_tolower(m, v1917)
	mBase = m.M
	v1926 = F_tolower(m, v1919)
	mBase = m.M
	if v1925 != v1926 {
		v1942 = v1915
		v1944 = v1917
		goto L636
	} else {
		goto L647
	}
L645:
	;
	goto L646
L646:
	;
	v1928 = int32(1)
	v1931 = v1915 + v1928
	v1932 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1914)), 0, 1))))
	if v1932 != 0 {
		v1914 = v1914 + v1928
		v1915 = v1931
		v1916 = v1916 - v1928
		v1917 = v1932
		goto L640
	} else {
		goto L648
	}
L647:
	;
	goto L646
L648:
	;
	goto L641
L649:
	;
	v1958 = int32(8716055)
	goto L652
L650:
	;
	if v2002-v2004 != 0 {
		goto L169
	} else {
		goto L667
	}
L652:
	;
	goto L653
L653:
	;
	v1965 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 0, 1))))
	if v1965 != 0 {
		goto L655
	} else {
		goto L656
	}
L654:
	;
	v2002 = F_tolower(m, v2000)
	mBase = m.M
	v2003 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998)), 0, 1))))
	v2004 = F_tolower(m, v2003)
	mBase = m.M
	goto L650
L655:
	;
	v1970 = v1040 + int32(1)
	v1971 = v1958
	v1972 = int32(15)
	v1973 = v1965
	goto L658
L656:
	;
	v1992 = v1958
	goto L657
L657:
	;
	v1998 = v1992
	v2000 = int32(0)
	goto L654
L658:
	;
	v1975 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1971)), 0, 1))))
	if v1975 == int32(0) {
		v1998 = v1971
		v2000 = v1973
		goto L654
	} else {
		goto L660
	}
L659:
	;
	v1992 = v1987
	goto L657
L660:
	;
	if v1972 == int32(0) {
		v1998 = v1971
		v2000 = v1973
		goto L654
	} else {
		goto L661
	}
L661:
	;
	if v1973 != v1975 {
		goto L662
	} else {
		goto L663
	}
L662:
	;
	v1981 = F_tolower(m, v1973)
	mBase = m.M
	v1982 = F_tolower(m, v1975)
	mBase = m.M
	if v1981 != v1982 {
		v1998 = v1971
		v2000 = v1973
		goto L654
	} else {
		goto L665
	}
L663:
	;
	goto L664
L664:
	;
	v1984 = int32(1)
	v1987 = v1971 + v1984
	v1988 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1970)), 0, 1))))
	if v1988 != 0 {
		v1970 = v1970 + v1984
		v1971 = v1987
		v1972 = v1972 - v1984
		v1973 = v1988
		goto L658
	} else {
		goto L666
	}
L665:
	;
	goto L664
L666:
	;
	goto L659
L667:
	;
	v2068 = int32(160)
	goto L168
L668:
	;
	if v2057-v2059 != 0 {
		goto L13
	} else {
		goto L685
	}
L670:
	;
	goto L671
L671:
	;
	v2020 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 0, 1))))
	if v2020 != 0 {
		goto L673
	} else {
		goto L674
	}
L672:
	;
	v2057 = F_tolower(m, v2055)
	mBase = m.M
	v2058 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2053)), 0, 1))))
	v2059 = F_tolower(m, v2058)
	mBase = m.M
	goto L668
L673:
	;
	v2025 = v1040 + int32(1)
	v2026 = v2013
	v2027 = int32(14)
	v2028 = v2020
	goto L676
L674:
	;
	v2047 = v2013
	goto L675
L675:
	;
	v2053 = v2047
	v2055 = int32(0)
	goto L672
L676:
	;
	v2030 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2026)), 0, 1))))
	if v2030 == int32(0) {
		v2053 = v2026
		v2055 = v2028
		goto L672
	} else {
		goto L678
	}
L677:
	;
	v2047 = v2042
	goto L675
L678:
	;
	if v2027 == int32(0) {
		v2053 = v2026
		v2055 = v2028
		goto L672
	} else {
		goto L679
	}
L679:
	;
	if v2028 != v2030 {
		goto L680
	} else {
		goto L681
	}
L680:
	;
	v2036 = F_tolower(m, v2028)
	mBase = m.M
	v2037 = F_tolower(m, v2030)
	mBase = m.M
	if v2036 != v2037 {
		v2053 = v2026
		v2055 = v2028
		goto L672
	} else {
		goto L683
	}
L681:
	;
	goto L682
L682:
	;
	v2039 = int32(1)
	v2042 = v2026 + v2039
	v2043 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2025)), 0, 1))))
	if v2043 != 0 {
		v2025 = v2025 + v2039
		v2026 = v2042
		v2027 = v2027 - v2039
		v2028 = v2043
		goto L676
	} else {
		goto L684
	}
L683:
	;
	goto L682
L684:
	;
	goto L677
L685:
	;
	v2068 = int32(164)
	goto L168
L686:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4))) = int32(8548668)
	v2082 = F_my_snprintf(m, v13+int32(252), int32(128), int32(8599046), v13-int32(-64))
	mBase = m.M
	v2083 = m.ExcPending
	if v2083 != 0 {
		goto L9
	} else {
		goto L689
	}
L687:
	;
	goto L688
L688:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 160, 4))) = v2071
	v2085 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 112, 8))) = v2085
	base.Simd_p_fx990(m, v68, v13)
	F_my_coll_lexem_next(m, v68)
	mBase = m.M
	v2092 = m.ExcPending
	if v2092 != 0 {
		goto L9
	} else {
		goto L690
	}
L689:
	;
	goto L13
L690:
	;
	goto L167
L691:
	;
	v2137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 8))) = v2137
	base.Simd_p_fx156(m, v68, v13)
	F_my_coll_lexem_next(m, v68)
	mBase = m.M
	v2144 = m.ExcPending
	if v2144 != 0 {
		goto L9
	} else {
		goto L700
	}
L692:
	;
	v2133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 236, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 236, 4))) = v2133 + int32(1)
	goto L691
L693:
	;
	v2100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 4)))
	switch v2100 - int32(1) {
	case 0:
		goto L696
	case 1:
		goto L697
	case 2:
		goto L698
	case 3:
		goto L692
	default:
		goto L691
	}
L694:
	;
	goto L695
L695:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = int32(8452840)
	v2131 = F_my_snprintf(m, v13+int32(252), int32(128), int32(8674284), v13+int32(48))
	mBase = m.M
	v2132 = m.ExcPending
	if v2132 != 0 {
		goto L9
	} else {
		goto L699
	}
L696:
	;
	v2116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 224, 4)))
	v2120, v2120__h = base.Simd_p_i32x4_replace_lane(0x0, 0x0, int32(0), v2116+int32(1))
	base.Simd_p_v128_store(m, v13, int32(224), v2120, v2120__h)
	goto L691
L697:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 232, 8))) = int64(0)
	v2111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 228, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 228, 4))) = v2111 + int32(1)
	goto L691
L698:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 236, 4))) = int32(0)
	v2105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 232, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 232, 4))) = v2105 + int32(1)
	goto L691
L699:
	;
	goto L13
L700:
	;
	v2147 = F_my_coll_parser_scan_shift_sequence(m, v13+int32(112))
	mBase = m.M
	v2148 = m.ExcPending
	if v2148 != 0 {
		goto L9
	} else {
		goto L701
	}
L701:
	;
	if v2147 == int32(0) {
		goto L13
	} else {
		goto L702
	}
L702:
	;
	goto L703
L703:
	;
	v2161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 112, 4)))
	if v2161 != int32(1) {
		v530 = v2161
		goto L165
	} else {
		goto L705
	}
L704:
	;
	goto L166
L705:
	;
	v2164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 4)))
	switch v2164 - int32(1) {
	case 0:
		goto L707
	case 1:
		goto L708
	case 2:
		goto L709
	case 3:
		goto L710
	default:
		goto L706
	}
L706:
	;
	v2191 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 8))) = v2191
	base.Simd_p_fx156(m, v68, v13)
	F_my_coll_lexem_next(m, v68)
	mBase = m.M
	v2198 = m.ExcPending
	if v2198 != 0 {
		goto L9
	} else {
		goto L711
	}
L707:
	;
	v2184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 224, 4)))
	v2188, v2188__h = base.Simd_p_i32x4_replace_lane(0x0, 0x0, int32(0), v2184+int32(1))
	base.Simd_p_v128_store(m, v13, int32(224), v2188, v2188__h)
	goto L706
L708:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 232, 8))) = int64(0)
	v2179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 228, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 228, 4))) = v2179 + int32(1)
	goto L706
L709:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 236, 4))) = int32(0)
	v2173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 232, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 232, 4))) = v2173 + int32(1)
	goto L706
L710:
	;
	v2167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 236, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 236, 4))) = v2167 + int32(1)
	goto L706
L711:
	;
	v2201 = F_my_coll_parser_scan_shift_sequence(m, v13+int32(112))
	mBase = m.M
	v2202 = m.ExcPending
	if v2202 != 0 {
		goto L9
	} else {
		goto L712
	}
L712:
	;
	if v2201 != 0 {
		goto L703
	} else {
		goto L713
	}
L713:
	;
	goto L704
L714:
	;
	v2222 = v2217
	goto L716
L715:
	;
	v2222 = v2219
	goto L716
L716:
	;
	if v2222 != 0 {
		goto L719
	} else {
		goto L720
	}
L717:
	;
	v2248 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213)), 126, 1))) = uint8(v2248)
	v2253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 252, 1))))
	if v2253 != 0 {
		goto L726
	} else {
		goto L727
	}
L718:
	;
	goto L717
L719:
	;
	v2224 = v2215
	v2225 = v2216
	v2226 = v2222
	goto L722
L720:
	;
	v2238 = v2215
	goto L721
L721:
	;
	v2242 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2238)), 0, 1))) = uint8(v2242)
	goto L718
L722:
	;
	v2228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2225)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2224)), 0, 1))) = uint8(v2228)
	if v2228 == int32(0) {
		goto L718
	} else {
		goto L724
	}
L723:
	;
	v2238 = v2233
	goto L721
L724:
	;
	v2232 = int32(1)
	v2233 = v2224 + v2232
	v2237 = v2226 - v2232
	if v2237 != 0 {
		v2224 = v2233
		v2225 = v2225 + v2232
		v2226 = v2237
		goto L722
	} else {
		goto L725
	}
L725:
	;
	goto L723
L726:
	;
	v2254 = v13 + int32(252)
	goto L728
L727:
	;
	v2254 = int32(8520552)
	goto L728
L728:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v2254
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v13 + int32(384)
	v2263 = F_my_snprintf(m, v2213, int32(126), int32(8905130), v13+int32(16))
	mBase = m.M
	v2264 = m.ExcPending
	if v2264 != 0 {
		goto L9
	} else {
		goto L729
	}
L729:
	;
	goto L12
L730:
	;
	v2279 = int32(1)
	v2280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v2280 == int32(0) {
		v2292 = v2279
		goto L4
	} else {
		goto L731
	}
L731:
	;
	v2283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = l1
	m.T0[v2283].(func(*base.Module, int32, int32, int32))(m, int32(0), int32(8519084), v13)
	mBase = m.M
	v2288 = m.ExcPending
	if v2288 != 0 {
		goto L9
	} else {
		goto L732
	}
L732:
	;
	v2292 = v2279
	goto L4
}
func F_my_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int64
	_ = v31
	if l0 != 0 {
		v4 = l0 - int32(16)
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(12))), 0, 4)))
		if v7&int32(2) != 0 {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521896, 0, 4)))
			m.T0[v18].(func(*base.Module, int64, int32))(m, int64(-16)-base.I64_extend_i32_u(v7&int32(-4)), v7&int32(1))
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return
			} else {
				if v4 == int32(0) {
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v24 == int32(0) {
					} else {
						v28 = F_malloc_usable_size(m, v4)
						mBase = m.M
						v31 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v28))
					}
				}
				F_dlfree(m, v4)
				mBase = m.M
				return
			}
		} else {
			if v4 == int32(0) {
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v24 == int32(0) {
				} else {
					v28 = F_malloc_usable_size(m, v4)
					mBase = m.M
					v31 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v28))
				}
			}
			F_dlfree(m, v4)
			mBase = m.M
			return
		}
	} else {
		return
	}
}
func F_my_freopen(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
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
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v138 int64
	_ = v138
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = int32(8714128)
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8714128, 0, 1))))
	v23 = F_strchr(m, v11, int32(43))
	mBase = m.M
	v28 = F_strchr(m, v11, int32(120))
	mBase = m.M
	v33 = F_strchr(m, v11, int32(101))
	mBase = m.M
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v46 < int32(0) {
		v109 = int32(0)
	} else {
		v54 = m.G1
		v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(4))), 0, 4)))
		v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 20, 4)))
		v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
		if v58 == v59&int32(-1073741825) {
			v108 = int32(0)
		} else {
			v66 = l0 + int32(72)
			v67 = int32(0)
			v69 = base.AtomicRmwCmpxchg32(m, v66, v67, v67, v58)
			if v69 == v67 {
			} else {
				v72 = int32(0)
				v74 = v58 | int32(1073741824)
				v76 = base.AtomicRmwCmpxchg32(m, v66, v72, v72, v74)
				if v76 == v72 {
				} else {
					v79 = v76
					for {
						if v79&int32(1073741824) != 0 {
							v91 = v79
							F___wait(m, v66, int32(0), v91)
							mBase = m.M
						} else {
							v87 = v79 | int32(1073741824)
							v89 = base.AtomicRmwCmpxchg32(m, v66, int32(0), v79, v87)
							if v89 != v79 {
							} else {
								v91 = v87
								F___wait(m, v66, int32(0), v91)
								mBase = m.M
							}
						}
						v95 = int32(0)
						v97 = base.AtomicRmwCmpxchg32(m, v66, v95, v95, v74)
						if v97 != 0 {
							v79 = v97
							continue
						} else {
							break
						}
						break
					}
				}
			}
			v108 = int32(1)
		}
		v109 = v108
	}
	v112 = F_fflush(m, l0)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		return int32(0)
	} else {
		v118 = F_fopen(m, int32(27399504), int32(8714128))
		mBase = m.M
		v119 = m.ExcPending
		if v119 != 0 {
			return int32(0)
		} else {
			if v118 != 0 {
				v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 56, 4)))
				v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
				if v120 != v121 {
					v123 = m.Wasi_snapshot_preview1.Fd_renumber(m, v120, v121)
					mBase = m.M
					v125 = v123 & int32(65535)
					if v125 != 0 {
						v126 = m.G1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4))) = v125
						v130 = int32(-1)
					} else {
						v130 = int32(0)
					}
					if v130 < int32(0) {
						v164 = F_fclose(m, v118)
						mBase = m.M
						v165 = m.ExcPending
						if v165 != 0 {
							return int32(0)
						} else {
							v168 = F_fclose(m, l0)
							mBase = m.M
							v169 = m.ExcPending
							if v169 != 0 {
								return int32(0)
							} else {
								v171 = int32(0)
								m.G0 = v9 + int32(32)
								return v171
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 56, 4))) = int32(-1)
						v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 28, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v136
						v138 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 32, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v138
						v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v140
						v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
						v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v142 | v143&int32(1)
						v148 = F_fclose(m, v118)
						mBase = m.M
						v149 = m.ExcPending
						if v149 != 0 {
							return int32(0)
						} else {
							if v109 == int32(0) {
								v171 = l0
							} else {
								v152 = l0 + int32(72)
								for {
									v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
									v156 = int32(0)
									v158 = base.AtomicRmwCmpxchg32(m, v152, v156, v155, v156)
									if v155 != v158 {
										continue
									} else {
										break
									}
									break
								}
								if v155&int32(1073741824) != 0 {
									F___wasilibc_futex_wake_wasix(m, v152, int32(1))
									mBase = m.M
								} else {
								}
								v171 = l0
							}
							m.G0 = v9 + int32(32)
							return v171
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 56, 4))) = int32(-1)
					v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 28, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v136
					v138 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 32, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v138
					v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v140
					v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
					v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v142 | v143&int32(1)
					v148 = F_fclose(m, v118)
					mBase = m.M
					v149 = m.ExcPending
					if v149 != 0 {
						return int32(0)
					} else {
						if v109 == int32(0) {
							v171 = l0
						} else {
							v152 = l0 + int32(72)
							for {
								v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
								v156 = int32(0)
								v158 = base.AtomicRmwCmpxchg32(m, v152, v156, v155, v156)
								if v155 != v158 {
									continue
								} else {
									break
								}
								break
							}
							if v155&int32(1073741824) != 0 {
								F___wasilibc_futex_wake_wasix(m, v152, int32(1))
								mBase = m.M
							} else {
							}
							v171 = l0
						}
						m.G0 = v9 + int32(32)
						return v171
					}
				}
			} else {
				v168 = F_fclose(m, l0)
				mBase = m.M
				v169 = m.ExcPending
				if v169 != 0 {
					return int32(0)
				} else {
					v171 = int32(0)
					m.G0 = v9 + int32(32)
					return v171
				}
			}
		}
	}
}
func F_my_lengthsp_utf16le(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	if l2 < int32(2) {
		v23 = l2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v23
L2:
	;
	v10 = l2
	goto L3
L3:
	;
	v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(2)+v10)), 0, 2))))
	if v12 != int32(32) {
		v23 = v10
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v23 = v18
	goto L1
L5:
	;
	v18 = v10 - int32(2)
	if base.B2i32(v10 < int32(4)) == int32(0) {
		v10 = v18
		goto L3
	} else {
		goto L6
	}
L6:
	;
	goto L4
}
func F_my_long10_to_str_8bit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	v6 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(80)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 65, 1))) = uint8(v6)
	if l3&l4 < v6 {
		v17 = int32(45)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v17)
		v19 = int32(1)
		v26 = l1 + v19
		v27 = l2 - v19
		v28 = int32(0) - l4
		v29 = v19
	} else {
		v26 = l1
		v27 = l2
		v28 = l4
		v29 = v6
	}
	v32 = int32(10)
	v33 = base.I32_div_u_s(v28, v32)
	v38 = v33*int32(246) + v28 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 1))) = uint8(v38)
	v41 = v11 - int32(-64)
	if base.Ui32(v32) <= base.Ui32(v28) {
		v44 = v41
		v47 = v33
		for {
			v53 = v44 - int32(1)
			v55 = base.I32_div_u_s(v47, int32(10))
			v60 = v55*int32(246) + v47 + int32(48)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))) = uint8(v60)
			if base.Ui32(int32(9)) < base.Ui32(v47) {
				v44 = v53
				v47 = v55
				continue
			} else {
				break
			}
			break
		}
		v64 = v53
	} else {
		v64 = v41
	}
	v72 = v11 + int32(65) - v64
	if base.Ui32(v27) < base.Ui32(v72) {
		v74 = v27
	} else {
		v74 = v72
	}
	if v74 != 0 {
		base.MemoryCopy(m, v26, v64, v74)
	} else {
	}
	return v74 + v29
}
func F_my_numcells_cp932(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	v4 = int32(0)
	if base.Ui32(l1) < base.Ui32(l2) {
		v7 = v4
		v8 = l1
		for {
			v11 = int32(1)
			v14 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))))
			if int32(0) <= v14 {
				v17 = v11
			} else {
				v17 = int32(2)
			}
			if base.Ui32((v14+int32(95))&int32(255)) < base.Ui32(int32(63)) {
				v24 = v11
			} else {
				v24 = v17
			}
			v25 = v7 + v24
			v26 = v8 + v24
			if base.Ui32(v26) < base.Ui32(l2) {
				v7 = v25
				v8 = v26
				continue
			} else {
				break
			}
			break
		}
		v28 = v25
	} else {
		v28 = v4
	}
	return v28
}
func F_my_service_thread_sleep(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int64
	_ = v28
	var v29 int64
	_ = v29
	var v36 int64
	_ = v36
	var v40 int64
	_ = v40
	var v41 int64
	_ = v41
	var v42 int64
	_ = v42
	var v46 int64
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v11 = F___pthread_mutex_lock(m, v10)
	mBase = m.M
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	if v12 != 0 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v14 = F___pthread_mutex_unlock(m, v13)
		mBase = m.M
		v60 = int32(1)
	} else {
		if l1 == int64(0) {
			v56 = int32(0)
		} else {
			v22 = m.G0
			v23 = int32(16)
			v24 = v22 - v23
			m.G0 = v24
			v27 = F___clock_gettime(m, int32(0), v24)
			mBase = m.M
			v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8)))
			v29 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))))
			m.G0 = v24 + v23
			v36 = base.I64_div_u_s(v29, int64(1000))
			v40 = (v28*int64(1000000)+v36)*int64(1000) + l1
			v41 = int64(1000000000)
			v42 = base.I64_div_u_s(v40, v41)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v42
			v46 = v40 - v42*v41
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = uint32(v46)
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v50 = F___pthread_cond_timedwait(m, v48, v49, v8)
			mBase = m.M
			v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
			v56 = base.B2i32(v51 != int32(0))
		}
		v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v58 = F___pthread_mutex_unlock(m, v57)
		mBase = m.M
		v60 = v56
	}
	m.G0 = v8 + int32(16)
	return v60
}
func F_my_sha1_context_size(m *base.Module) int32 {
	return int32(100)
}
func F_my_sha1_result(m *base.Module, l0 int32, l1 int32) {
	var v3 int32
	_ = v3
	v3 = F_wc_ShaFinal(m, l0, l1)
	return
}
func F_my_sha224_result(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v34 int32
	_ = v34
	var v46 int32
	_ = v46
	var v58 int32
	_ = v58
	var v70 int32
	_ = v70
	var v82 int32
	_ = v82
	var v92 int32
	_ = v92
	var v95 int64
	_ = v95
	var v97 int32
	_ = v97
	var v98, v98__h uint64
	_, _ = v98, v98__h
	var v106, v106__h uint64
	_, _ = v106, v106__h
	var v109, v109__h uint64
	_, _ = v109, v109__h
	if l0 == int32(0) {
	} else {
		if l1 == int32(0) {
		} else {
			v9 = F_Sha256Final(m, l0)
			mBase = m.M
			if v9 != 0 {
			} else {
				v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v11 = int32(16)
				v14 = int32(-16711936)
				v16 = int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(base.Ui32((v10^base.I32_rotr(v10, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v10, v16)
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(base.Ui32((v22^base.I32_rotr(v22, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v22, v16)
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(base.Ui32((v34^base.I32_rotr(v34, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v34, v16)
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(base.Ui32((v46^base.I32_rotr(v46, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v46, v16)
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(base.Ui32((v58^base.I32_rotr(v58, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v58, v16)
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(base.Ui32((v70^base.I32_rotr(v70, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v70, v16)
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v92 = int32(base.Ui32((v82^base.I32_rotr(v82, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v82, v16)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v92
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v92
				v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v95
				v97 = int32(0)
				base.Simd_p_fx0(m, l0, l1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v97
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
				v106, v106__h = 0x367cd507c1059ed8, 0xf70e59393070dd17
				base.Simd_p_v128_store(m, l0, v97, v106, v106__h)
				v109, v109__h = 0x68581511ffc00b31, 0xbefa4fa464f98fa7
				base.Simd_p_v128_store(m, l0, v11, v109, v109__h)
			}
		}
	}
	return
}
func F_my_sha384_init(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v15 int32
	_ = v15
	var v21, v21__h uint64
	_, _ = v21, v21__h
	if l0 == int32(0) {
	} else {
		v5, v5__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
		base.Simd_p_v128_store(m, l0, int32(48), v5, v5__h)
		v8, v8__h = 0x67332667ffc00b31, 0x8eb44a8768581511
		base.Simd_p_v128_store(m, l0, int32(32), v8, v8__h)
		v11, v11__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
		base.Simd_p_v128_store(m, l0, int32(16), v11, v11__h)
		v14, v14__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
		v15 = int32(0)
		base.Simd_p_v128_store(m, l0, v15, v14, v14__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v15
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = v15
		v21, v21__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(200), v21, v21__h)
	}
	return
}
func F_my_sleep(m *base.Module, l0 int32) {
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
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int64
	_ = v22
	var v25 int32
	_ = v25
	var v31 int64
	_ = v31
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	v5 = m.G0
	v6 = int32(16)
	v7 = v5 - v6
	m.G0 = v7
	v9 = int32(1000000)
	v10 = base.I32_div_u_s(l0, v9)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8))) = base.I64_extend_i32_u(v10)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = base.I64_extend_i32_u(l0 - v10*v9)
	v18 = m.G0
	v20 = v18 - v6
	m.G0 = v20
	if v7 != 0 {
		v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8)))
		if base.Ui64(int64(1000000)) <= base.Ui64(v22) {
			v25 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = int32(28)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = int32(0)
			v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8))) = v31
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = base.I32_wrap_i64(v22) * int32(1000)
			v37 = F_pselect(m, v20)
			mBase = m.M
		}
	} else {
		v39 = F_pselect(m, int32(0))
		mBase = m.M
	}
	v42 = int32(16)
	m.G0 = v20 + v42
	m.G0 = v7 + v42
	return
}
func F_my_snprintf_8bit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = l4
	v11 = F_my_vsnprintf(m, l1, l2, l3, l4)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		m.G0 = v8 + int32(16)
		return v11
	}
}
func F_my_snprintf_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v16 int32
	_ = v16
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
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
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
	var v102 int32
	_ = v102
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138, v138__h uint64
	_, _ = v138, v138__h
	var v141, v141__h uint64
	_, _ = v141, v141__h
	var v143, v143__h uint64
	_, _ = v143, v143__h
	var v147, v147__h uint64
	_, _ = v147, v147__h
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v253 int32
	_ = v253
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v295 int32
	_ = v295
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v326 int32
	_ = v326
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v384 int32
	_ = v384
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v440 int32
	_ = v440
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v454 int32
	_ = v454
	var v468 int32
	_ = v468
	var v484 int32
	_ = v484
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	v14, v14__h = 0x0, 0x0
	v16 = m.G0
	v18 = v16 - int32(32)
	m.G0 = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = l4
	v21 = l1 + l2
	v22 = l1
	v25 = l3
	v26 = l4
	goto L1
L1:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	if v37 != int32(37) {
		goto L8
	} else {
		goto L9
	}
L3:
	;
	v366 = v356 & int32(3)
	if v366 != 0 {
		goto L64
	} else {
		goto L65
	}
L4:
	;
	v350 = v22
	v353 = v92
	v356 = v102
	goto L3
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4))) = int32(0)
	m.G0 = v18 + int32(32)
	return v326 - l1
L6:
	;
	v22 = v309
	v25 = v312 + int32(1)
	v26 = v313
	goto L1
L7:
	;
	v309 = v22 + int32(4)
	v312 = v295
	v313 = v26
	goto L6
L8:
	;
	if v37 == int32(0) {
		v326 = v22
		goto L5
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v54 = v25 + int32(2)
	goto L13
L11:
	;
	if base.Ui32(v21) <= base.Ui32(v22) {
		v326 = v22
		goto L5
	} else {
		goto L12
	}
L12:
	;
	v43 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 1))) = uint8(v43)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))) = uint16(v43)
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 3, 1))) = uint8(v47)
	v295 = v25
	goto L7
L13:
	;
	v67 = v54 - int32(1)
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))))
	if base.Ui32((v68-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v54 = v54 + int32(1)
	goto L13
L16:
	;
	if base.Ui32(v68-int32(45)) < base.Ui32(int32(2)) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	if v68 == int32(108) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v85 = v82 & int32(255)
	switch v85 - int32(100) {
	case 0, 17:
		goto L23
	default:
		goto L22
	case 15:
		goto L24
	}
L19:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	v82 = v81
	v83 = v54
	goto L18
L20:
	;
	goto L21
L21:
	;
	v82 = v68
	v83 = v67
	goto L18
L22:
	;
	if v22 == v21 {
		goto L61
	} else {
		goto L62
	}
L23:
	;
	if base.Ui32(v21-v22) <= base.Ui32(int32(63)) {
		v326 = v22
		goto L5
	} else {
		goto L38
	}
L24:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v90 = v26 + int32(4)
	if v88 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v92 = v88
	goto L27
L26:
	;
	v92 = int32(8877547)
	goto L27
L27:
	;
	v93 = F_strlen(m, v92)
	mBase = m.M
	v94 = v21 - v22
	v95 = int32(2)
	if base.Ui32(v93<<(uint(v95)%32)) < base.Ui32(v94) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v102 = v93
	goto L30
L29:
	;
	v102 = int32(base.Ui32(v94)>>(uint(v95)%32)) - int32(1)
	goto L30
L30:
	;
	if v102 == int32(0) {
		v309 = v22
		v312 = v83
		v313 = v90
		goto L6
	} else {
		goto L31
	}
L31:
	;
	if base.Ui32(v102) < base.Ui32(int32(8)) {
		goto L4
	} else {
		goto L32
	}
L32:
	;
	if base.B2i32(base.Ui32(v92) < base.Ui32(v22+v102<<(uint(int32(2))%32)))&base.B2i32(base.Ui32(v22) < base.Ui32(v92+v102)) != 0 {
		goto L4
	} else {
		goto L33
	}
L33:
	;
	v117 = v102 & int32(-8)
	v121 = v22 + v117<<(uint(int32(2))%32)
	v122 = v22
	v128 = v92
	v134 = v117
	goto L34
L34:
	;
	v137 = int32(0)
	v138, v138__h = base.Simd_p_v128_load64_zero(m, v128, v137)
	base.Simd_p_fx988(m, v122, v138, v138__h, 0x0, 0x0, v14, v14__h)
	v152 = int32(8)
	v155 = v134 - v152
	if v155 != 0 {
		v122 = v122 + int32(32)
		v128 = v128 + v152
		v134 = v155
		goto L34
	} else {
		goto L36
	}
L35:
	;
	if v102 != v117 {
		v350 = v121
		v353 = v92 + v117
		v356 = v102 & int32(7)
		goto L3
	} else {
		goto L37
	}
L36:
	;
	goto L35
L37:
	;
	v22 = v121
	v25 = v83 + int32(1)
	v26 = v90
	goto L1
L38:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v164 = v18 + int32(16)
	if v85 == int32(100) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v169 = int32(-10)
	goto L41
L40:
	;
	v169 = int32(10)
	goto L41
L41:
	;
	v172 = m.G0
	v174 = v172 - int32(80)
	if v162&v169 < int32(0) {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 1))))
	if v235 != 0 {
		goto L55
	} else {
		goto L56
	}
L43:
	;
	v178 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))) = uint8(v178)
	v184 = int32(0) - v162
	v185 = v18 + int32(17)
	goto L45
L44:
	;
	v184 = v162
	v185 = v164
	goto L45
L45:
	;
	v186 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 64, 1))) = uint8(v186)
	v188 = int32(10)
	v189 = base.I32_div_u_s(v184, v188)
	v194 = v189*int32(246) + v184 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 63, 1))) = uint8(v194)
	v197 = v174 + int32(63)
	if base.Ui32(v188) <= base.Ui32(v184) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v202 = v189
	v203 = v197
	goto L49
L47:
	;
	v220 = v197
	goto L48
L48:
	;
	v226 = v185 - int32(1)
	v227 = v220
	goto L52
L49:
	;
	v206 = v203 - int32(1)
	v208 = base.I32_div_u_s(v202, int32(10))
	v213 = v208*int32(246) + v202 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 1))) = uint8(v213)
	if base.Ui32(int32(9)) < base.Ui32(v202) {
		v202 = v208
		v203 = v206
		goto L49
	} else {
		goto L51
	}
L50:
	;
	v220 = v206
	goto L48
L51:
	;
	goto L50
L52:
	;
	v229 = int32(1)
	v230 = v226 + v229
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))) = uint8(v231)
	if v231 != 0 {
		v226 = v230
		v227 = v227 + v229
		goto L52
	} else {
		goto L54
	}
L53:
	;
	goto L42
L54:
	;
	goto L53
L55:
	;
	v238 = v22
	v240 = v18 + int32(16)
	goto L58
L56:
	;
	v268 = v22
	goto L57
L57:
	;
	v22 = v268
	v25 = v83 + int32(1)
	v26 = v26 + int32(4)
	goto L1
L58:
	;
	v253 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 2))) = uint16(v253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238+int32(2))), 0, 1))) = uint8(v253)
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238+int32(3))), 0, 1))) = uint8(v261)
	v264 = v238 + int32(4)
	v266 = v240 + int32(1)
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))))
	if v267 != 0 {
		v238 = v264
		v240 = v266
		goto L58
	} else {
		goto L60
	}
L59:
	;
	v268 = v264
	goto L57
L60:
	;
	goto L59
L61:
	;
	v326 = v21
	goto L5
L62:
	;
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(620756992)
	v295 = v83
	goto L7
L64:
	;
	v369 = v366
	v371 = v350
	v374 = v353
	goto L67
L65:
	;
	v402 = v350
	v405 = v353
	v408 = v356
	goto L66
L66:
	;
	if base.Ui32(v356-int32(1)) < base.Ui32(int32(3)) {
		goto L70
	} else {
		goto L71
	}
L67:
	;
	v384 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 2))) = uint16(v384)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371+int32(2))), 0, 1))) = uint8(v384)
	v392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371+int32(3))), 0, 1))) = uint8(v392)
	v394 = int32(1)
	v395 = v374 + v394
	v397 = v371 + int32(4)
	v399 = v369 - v394
	if v399 != 0 {
		v369 = v399
		v371 = v397
		v374 = v395
		goto L67
	} else {
		goto L69
	}
L68:
	;
	v402 = v397
	v405 = v395
	v408 = v356 & int32(-4)
	goto L66
L69:
	;
	goto L68
L70:
	;
	v22 = v402
	v25 = v83 + int32(1)
	v26 = v90
	goto L1
L71:
	;
	v421 = v402
	v424 = v405
	v427 = v408
	goto L73
L73:
	;
	v434 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 2))) = uint16(v434)
	v436 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421+v436)), 0, 1))) = uint8(v434)
	v440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421+int32(6))), 0, 1))) = uint8(v434)
	v445 = int32(4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421+v445)), 0, 2))) = uint16(v434)
	v449 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421+v449)), 0, 1))) = uint8(v440)
	v454 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424+int32(1))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421+int32(10))), 0, 1))) = uint8(v434)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421+int32(8))), 0, 2))) = uint16(v434)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421+int32(7))), 0, 1))) = uint8(v454)
	v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424+v436)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421+int32(14))), 0, 1))) = uint8(v434)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421+int32(12))), 0, 2))) = uint16(v434)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421+int32(11))), 0, 1))) = uint8(v468)
	v484 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424+v449)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421+int32(15))), 0, 1))) = uint8(v484)
	v489 = v421 + int32(16)
	v491 = v427 - v445
	if v491 != 0 {
		v421 = v489
		v424 = v424 + v445
		v427 = v491
		goto L73
	} else {
		goto L75
	}
L74:
	;
	v22 = v489
	v25 = v83 + int32(1)
	v26 = v90
	goto L1
L75:
	;
	goto L74
}
func F_my_stat(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	if l1 == int32(0) {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18895560, 0, 4)))
		v17 = F_my_malloc(m, int32(144), l2)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			if v17 == int32(0) {
				v41 = int32(0)
				if l2&int32(24) == v41 {
					v57 = v41
					m.G0 = v10 + int32(16)
					return v57
				} else {
					v46 = m.G1
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(368))), 0, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v50
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = l0
					F_my_error(m, int32(13), int32(4), v10)
					mBase = m.M
					v56 = m.ExcPending
					if v56 != 0 {
						return int32(0)
					} else {
						v57 = v41
						m.G0 = v10 + int32(16)
						return v57
					}
				}
			} else {
				v23 = v17
				v25 = F_stat(m, l0, v23)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					if v25 == int32(0) {
						v57 = v23
						m.G0 = v10 + int32(16)
						return v57
					} else {
						v29 = m.G1
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
						v31 = m.G1
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(368))), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v30
						if l1 != 0 {
							v41 = int32(0)
							if l2&int32(24) == v41 {
								v57 = v41
								m.G0 = v10 + int32(16)
								return v57
							} else {
								v46 = m.G1
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(368))), 0, 4)))
								v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v50
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = l0
								F_my_error(m, int32(13), int32(4), v10)
								mBase = m.M
								v56 = m.ExcPending
								if v56 != 0 {
									return int32(0)
								} else {
									v57 = v41
									m.G0 = v10 + int32(16)
									return v57
								}
							}
						} else {
							F_my_free(m, v23)
							mBase = m.M
							v37 = m.ExcPending
							if v37 != 0 {
								return int32(0)
							} else {
								v41 = int32(0)
								if l2&int32(24) == v41 {
									v57 = v41
									m.G0 = v10 + int32(16)
									return v57
								} else {
									v46 = m.G1
									v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(368))), 0, 4)))
									v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v50
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = l0
									F_my_error(m, int32(13), int32(4), v10)
									mBase = m.M
									v56 = m.ExcPending
									if v56 != 0 {
										return int32(0)
									} else {
										v57 = v41
										m.G0 = v10 + int32(16)
										return v57
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v23 = l1
		v25 = F_stat(m, l0, v23)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			if v25 == int32(0) {
				v57 = v23
				m.G0 = v10 + int32(16)
				return v57
			} else {
				v29 = m.G1
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
				v31 = m.G1
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(368))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v30
				if l1 != 0 {
					v41 = int32(0)
					if l2&int32(24) == v41 {
						v57 = v41
						m.G0 = v10 + int32(16)
						return v57
					} else {
						v46 = m.G1
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(368))), 0, 4)))
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v50
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = l0
						F_my_error(m, int32(13), int32(4), v10)
						mBase = m.M
						v56 = m.ExcPending
						if v56 != 0 {
							return int32(0)
						} else {
							v57 = v41
							m.G0 = v10 + int32(16)
							return v57
						}
					}
				} else {
					F_my_free(m, v23)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						v41 = int32(0)
						if l2&int32(24) == v41 {
							v57 = v41
							m.G0 = v10 + int32(16)
							return v57
						} else {
							v46 = m.G1
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(368))), 0, 4)))
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v50
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = l0
							F_my_error(m, int32(13), int32(4), v10)
							mBase = m.M
							v56 = m.ExcPending
							if v56 != 0 {
								return int32(0)
							} else {
								v57 = v41
								m.G0 = v10 + int32(16)
								return v57
							}
						}
					}
				}
			}
		}
	}
}
func F_my_strerror(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v20 int32
	_ = v20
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
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	v3 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v3)
	if l1 <= v3 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return l0
L2:
	;
	if l1 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	if base.Ui32(l1-int32(120)) <= base.Ui32(int32(82)) {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	goto L39
L5:
	;
	v11 = int32(8875231)
	goto L7
L6:
	;
	v11 = int32(8875191)
	goto L7
L7:
	;
	v95 = v11
	goto L4
L8:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v90 != 0 {
		goto L1
	} else {
		goto L36
	}
L9:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1<<(uint(int32(2))%32)+int32(15919680))), 0, 4)))
	goto L14
L10:
	;
	goto L11
L11:
	;
	v49 = F_strerror(m, l1)
	mBase = m.M
	v50 = F_strlen(m, v49)
	mBase = m.M
	if base.Ui32(int32(256)) <= base.Ui32(v50) {
		goto L23
	} else {
		goto L24
	}
L12:
	;
	goto L8
L13:
	;
	goto L12
L14:
	;
	v23 = l0
	v24 = v20
	v25 = int32(255)
	goto L17
L16:
	;
	v41 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v41)
	goto L13
L17:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v27)
	if v27 == int32(0) {
		goto L13
	} else {
		goto L19
	}
L18:
	;
	goto L16
L19:
	;
	v31 = int32(1)
	v32 = v23 + v31
	v36 = v25 - v31
	if v36 != 0 {
		v23 = v32
		v24 = v24 + v31
		v25 = v36
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	v71 = F_strstr(m, l0, int32(8521739))
	mBase = m.M
	if v71 == int32(0) {
		goto L8
	} else {
		goto L33
	}
L22:
	;
	goto L21
L23:
	;
	goto L26
L24:
	;
	goto L25
L25:
	;
	v63 = v50 + int32(1)
	if v63 != 0 {
		goto L30
	} else {
		goto L31
	}
L26:
	;
	v56 = int32(255)
	goto L27
L27:
	;
	base.MemoryCopy(m, l0, v49, v56)
	goto L29
L29:
	;
	v59 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v56)), 0, 1))) = uint8(v59)
	goto L21
L30:
	;
	base.MemoryCopy(m, l0, v49, v63)
	goto L32
L31:
	;
	goto L32
L32:
	;
	goto L22
L33:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 13, 1))))
	if v74 != int32(58) {
		goto L8
	} else {
		goto L34
	}
L34:
	;
	v78 = v71 + int32(14)
	v79 = F_strlen(m, v78)
	mBase = m.M
	v81 = v79 + int32(1)
	if v81 == int32(0) {
		goto L8
	} else {
		goto L35
	}
L35:
	;
	base.MemoryCopy(m, v71+int32(13), v78, v81)
	goto L8
L36:
	;
	v95 = int32(8521725)
	goto L4
L37:
	;
	goto L1
L38:
	;
	goto L37
L39:
	;
	v98 = l0
	v99 = v95
	v100 = int32(255)
	goto L42
L41:
	;
	v116 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 1))) = uint8(v116)
	goto L38
L42:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))) = uint8(v102)
	if v102 == int32(0) {
		goto L38
	} else {
		goto L44
	}
L43:
	;
	goto L41
L44:
	;
	v106 = int32(1)
	v107 = v98 + v106
	v111 = v100 - v106
	if v111 != 0 {
		v98 = v107
		v99 = v99 + v106
		v100 = v111
		goto L42
	} else {
		goto L45
	}
L45:
	;
	goto L43
}
func F_my_strntol_mb2_or_mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v204 int32
	_ = v204
	var v223 int32
	_ = v223
	v7 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(16)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v7
	v27 = l1 + l2
	v28 = m.T0[v22].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v19+int32(12), l1, v27)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v19 + int32(16)
	return v223
L2:
	;
	if l4 != 0 {
		goto L64
	} else {
		goto L65
	}
L3:
	;
	return int32(0)
L4:
	;
	if v28 <= int32(0) {
		v186 = l1
		v187 = v28
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v35 = l1
	v36 = v28
	v44 = v7
	goto L6
L6:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	switch v50 - int32(9) {
	case 0, 23, 34:
		v55 = v44
		goto L9
	default:
		goto L8
	case 36:
		goto L10
	}
L7:
	;
	v64 = base.I32_div_u_s(int32(-1), l3)
	v67 = m.T0[v22].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v19+int32(12), v35, v27)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L3
	} else {
		goto L17
	}
L8:
	;
	goto L7
L9:
	;
	v58 = v35 + v36
	v59 = m.T0[v22].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v19+int32(12), v58, v27)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L3
	} else {
		goto L11
	}
L10:
	;
	v55 = base.B2i32(v44 == int32(0))
	goto L9
L11:
	;
	if int32(0) < v59 {
		v35 = v58
		v36 = v59
		v44 = v55
		goto L6
	} else {
		goto L12
	}
L12:
	;
	v186 = v58
	v187 = v59
	goto L2
L13:
	;
	if base.Ui32(int32(-2147483648)) < base.Ui32(v150) {
		goto L46
	} else {
		goto L47
	}
L14:
	;
	if l4 != 0 {
		goto L43
	} else {
		goto L44
	}
L15:
	;
	if l4 != 0 {
		goto L39
	} else {
		goto L40
	}
L16:
	;
	if v127 == int32(0) {
		goto L14
	} else {
		goto L38
	}
L17:
	;
	if v67 <= int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v127 = v67
	v131 = v7
	v132 = v7
	v134 = v35
	goto L16
L19:
	;
	goto L20
L20:
	;
	v76 = v67
	v80 = v7
	v81 = v7
	v83 = v35
	goto L21
L21:
	;
	v90 = v76 + v83
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	v93 = v91 - int32(48)
	if base.Ui32(v93) < base.Ui32(int32(10)) {
		v108 = v93
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v127 = v121
	v131 = v117
	v132 = v118
	v134 = v90
	goto L16
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v108
	if l3 <= v108 {
		v150 = v81
		v152 = v90
		v156 = v80
		goto L15
	} else {
		goto L29
	}
L24:
	;
	if base.Ui32(v91-int32(65)) <= base.Ui32(int32(25)) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v108 = v91 - int32(55)
	goto L23
L26:
	;
	goto L27
L27:
	;
	if base.Ui32(int32(25)) < base.Ui32(v91-int32(97)) {
		v150 = v81
		v152 = v90
		v156 = v80
		goto L15
	} else {
		goto L28
	}
L28:
	;
	v108 = v91 - int32(87)
	goto L23
L29:
	;
	v111 = int32(1)
	if base.Ui32(v64) < base.Ui32(v81) {
		v117 = v111
		v118 = v81
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v121 = m.T0[v22].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v19+int32(12), v90, v27)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L3
	} else {
		goto L36
	}
L31:
	;
	if v81 == v64 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	if base.Ui32(l3*v64^int32(-1)) < base.Ui32(v108) {
		v117 = v111
		v118 = v64
		goto L30
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v117 = v80
	v118 = v108 + l3*v81
	goto L30
L35:
	;
	goto L34
L36:
	;
	if int32(0) < v121 {
		v76 = v121
		v80 = v117
		v81 = v118
		v83 = v90
		goto L21
	} else {
		goto L37
	}
L37:
	;
	goto L22
L38:
	;
	v150 = v132
	v152 = v134
	v156 = v131
	goto L15
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v152
	goto L41
L40:
	;
	goto L41
L41:
	;
	if v35 != v152 {
		goto L13
	} else {
		goto L42
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(18)
	v223 = int32(0)
	goto L1
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v134
	goto L45
L44:
	;
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(25)
	v223 = int32(0)
	goto L1
L46:
	;
	v171 = int32(1)
	goto L48
L47:
	;
	v171 = v156
	goto L48
L48:
	;
	if v150 < int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v175 = int32(1)
	goto L51
L50:
	;
	v175 = v156
	goto L51
L51:
	;
	if v44 != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v176 = v171
	goto L54
L53:
	;
	v176 = v175
	goto L54
L54:
	;
	if v176 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(68)
	if v44 != 0 {
		goto L58
	} else {
		goto L59
	}
L56:
	;
	goto L57
L57:
	;
	if v44 != 0 {
		goto L61
	} else {
		goto L62
	}
L58:
	;
	v181 = int32(-2147483648)
	goto L60
L59:
	;
	v181 = int32(2147483647)
	goto L60
L60:
	;
	v223 = v181
	goto L1
L61:
	;
	v184 = int32(0) - v150
	goto L63
L62:
	;
	v184 = v150
	goto L63
L63:
	;
	v223 = v184
	goto L1
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v186
	goto L66
L65:
	;
	goto L66
L66:
	;
	if v187 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v204 = int32(18)
	goto L69
L68:
	;
	v204 = int32(25)
	goto L69
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v204
	v223 = int32(0)
	goto L1
}
func F_my_strxfrm_desc_and_reverse(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v53, v53__h uint64
	_, _ = v53, v53__h
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v130, v130__h uint64
	_, _ = v130, v130__h
	var v132, v132__h uint64
	_, _ = v132, v132__h
	var v133, v133__h uint64
	_, _ = v133, v133__h
	var v134, v134__h uint64
	_, _ = v134, v134__h
	var v138, v138__h uint64
	_, _ = v138, v138__h
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	v10 = l2 & int32(65536)
	if l2&int32(256) != 0 {
		if v10 != 0 {
			v14 = l1 - int32(1)
			if base.Ui32(v14) < base.Ui32(l0) {
			} else {
				v16 = l0
				v20 = v14
				for {
					v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
					v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
					v26 = int32(-1)
					v27 = v25 ^ v26
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))) = uint8(v27)
					v30 = v24 ^ v26
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v30)
					v32 = int32(1)
					v33 = v16 + v32
					v35 = v20 - v32
					if base.Ui32(v33) <= base.Ui32(v35) {
						v16 = v33
						v20 = v35
						continue
					} else {
						break
					}
					break
				}
			}
		} else {
			if base.Ui32(l1) <= base.Ui32(l0) {
			} else {
				v38 = l1 - l0
				if base.Ui32(v38) < base.Ui32(int32(16)) {
					v66 = l0
					v74 = v66
					for {
						v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
						v80 = v78 ^ int32(-1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v80)
						v83 = v74 + int32(1)
						if v83 != l1 {
							v74 = v83
							continue
						} else {
							break
						}
						break
					}
				} else {
					v42 = v38 & int32(-16)
					v44 = l0
					v46 = v42
					for {
						v52 = int32(0)
						base.Simd_p_fx3(m, v44)
						v57 = int32(16)
						v60 = v46 - v57
						if v60 != 0 {
							v44 = v44 + v57
							v46 = v60
							continue
						} else {
							break
						}
						break
					}
					if v38 == v42 {
					} else {
						v66 = l0 + v42
						v74 = v66
						for {
							v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
							v80 = v78 ^ int32(-1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v80)
							v83 = v74 + int32(1)
							if v83 != l1 {
								v74 = v83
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
	} else {
		if v10 == int32(0) {
		} else {
			v88 = l1 - int32(1)
			if base.Ui32(v88) <= base.Ui32(l0) {
			} else {
				v93 = l1 - int32(2)
				v95 = l0 + int32(1)
				if base.Ui32(v95) < base.Ui32(v93) {
					v97 = v93
				} else {
					v97 = v95
				}
				v98 = l0 ^ int32(-1) + v97
				v100 = base.B2i32(v98 != int32(0))
				v102 = int32(1)
				v104 = int32(base.Ui32(v98-v100)>>(uint(v102)%32)) + v100
				v106 = v104 + v102
				if base.Ui32(v106) < base.Ui32(int32(32)) {
					v149 = l0
					v152 = v88
					v157 = v149
					v160 = v152
					for {
						v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))))
						v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))) = uint8(v165)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))) = uint8(v164)
						v168 = int32(1)
						v169 = v157 + v168
						v171 = v160 - v168
						if base.Ui32(v169) < base.Ui32(v171) {
							v157 = v169
							v160 = v171
							continue
						} else {
							break
						}
						break
					}
				} else {
					if base.Ui32(l1) <= base.Ui32(l0) {
						v118 = v106 & int32(-16)
						v121 = l0
						v123 = l1 - int32(16)
						v124 = v118
						for {
							v129 = int32(0)
							v133, v133__h = 0x8090a0b0c0d0e0f, 0x1020304050607
							v130, v130__h, v132, v132__h, v134, v134__h, v138, v138__h = base.Simd_p_fx6(m, v123, v129, v121, v133, v133__h)
							v141 = int32(16)
							v146 = v124 - v141
							if v146 != 0 {
								v121 = v121 + v141
								v123 = v123 - v141
								v124 = v146
								continue
							} else {
								break
							}
							break
						}
						if v106 == v118 {
						} else {
							v149 = l0 + v118
							v152 = v88 - v118
							v157 = v149
							v160 = v152
							for {
								v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))))
								v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))) = uint8(v165)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))) = uint8(v164)
								v168 = int32(1)
								v169 = v157 + v168
								v171 = v160 - v168
								if base.Ui32(v169) < base.Ui32(v171) {
									v157 = v169
									v160 = v171
									continue
								} else {
									break
								}
								break
							}
						}
					} else {
						if base.Ui32(v95+v104) <= base.Ui32(l1+(v104^int32(-1))) {
							v118 = v106 & int32(-16)
							v121 = l0
							v123 = l1 - int32(16)
							v124 = v118
							for {
								v129 = int32(0)
								v133, v133__h = 0x8090a0b0c0d0e0f, 0x1020304050607
								v130, v130__h, v132, v132__h, v134, v134__h, v138, v138__h = base.Simd_p_fx6(m, v123, v129, v121, v133, v133__h)
								v141 = int32(16)
								v146 = v124 - v141
								if v146 != 0 {
									v121 = v121 + v141
									v123 = v123 - v141
									v124 = v146
									continue
								} else {
									break
								}
								break
							}
							if v106 == v118 {
							} else {
								v149 = l0 + v118
								v152 = v88 - v118
								v157 = v149
								v160 = v152
								for {
									v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))))
									v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))) = uint8(v165)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))) = uint8(v164)
									v168 = int32(1)
									v169 = v157 + v168
									v171 = v160 - v168
									if base.Ui32(v169) < base.Ui32(v171) {
										v157 = v169
										v160 = v171
										continue
									} else {
										break
									}
									break
								}
							}
						} else {
							v149 = l0
							v152 = v88
							v157 = v149
							v160 = v152
							for {
								v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))))
								v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))) = uint8(v165)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))) = uint8(v164)
								v168 = int32(1)
								v169 = v157 + v168
								v171 = v160 - v168
								if base.Ui32(v169) < base.Ui32(v171) {
									v157 = v169
									v160 = v171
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
	return
}
func F_my_timer_nanoseconds(m *base.Module) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int64
	_ = v25
	var v26 int64
	_ = v26
	var v27 int64
	_ = v27
	var v31 int64
	_ = v31
	var v40 int64
	_ = v40
	var v41 int64
	_ = v41
	v4 = m.G0
	v5 = int32(16)
	v6 = v4 - v5
	m.G0 = v6
	v12 = m.G0
	v14 = v12 - v5
	m.G0 = v14
	v19 = F___wasi_clock_time_get(m, int32(0), int64(1), v14+int32(8))
	mBase = m.M
	if v19 != 0 {
		v20 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v19
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = int32(0)
		v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8)))
		v26 = int64(1000000000)
		v27 = base.I64_div_u_s(v25, v26)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8))) = v27
		v31 = v25 - v27*v26
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = uint32(v31)
	}
	m.G0 = v14 + int32(16)
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8)))
	v41 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))))
	m.G0 = v6 + int32(16)
	return v41 + v40*int64(1000000000)
}
func F_my_uni_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	v2 = l1
	if base.Ui32(l3) < base.Ui32(l2+int32(4)) {
		return int32(-104)
	} else {
		if base.Ui32(int32(1114111)) < base.Ui32(v2) {
			return int32(0)
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v2)
			v15 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v15)
			v18 = int32(base.Ui32(v2) >> (uint(int32(8)) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v18)
			v21 = int32(base.Ui32(v2) >> (uint(int32(16)) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v21)
			return int32(4)
		}
	}
}
func F_my_virtual_mem_decommit(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521896, 0, 4)))
	m.T0[v7].(func(*base.Module, int64, int32))(m, int64(0)-base.I64_extend_i32_u(l0), int32(0))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		return
	}
}
func F_my_virtual_mem_protect(m *base.Module, l0 int32, l1 int32, l2 int32) {
	return
}

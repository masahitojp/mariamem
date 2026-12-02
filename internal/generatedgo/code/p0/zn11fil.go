package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN11fil_space_t15garbage_collectEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v95 int32
	_ = v95
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159, v159__h uint64
	_, _ = v159, v159__h
	var v162 int32
	_ = v162
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v325 int32
	_ = v325
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v360 int32
	_ = v360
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
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v393 int32
	_ = v393
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v428 int32
	_ = v428
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v461 int64
	_ = v461
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v481 int32
	_ = v481
	var v487 int32
	_ = v487
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v514 int32
	_ = v514
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v556 int64
	_ = v556
	var v558, v558__h uint64
	_, _ = v558, v558__h
	var v568 int32
	_ = v568
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v582 int32
	_ = v582
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v602 int32
	_ = v602
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v616 int32
	_ = v616
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v631 int32
	_ = v631
	var v635 int32
	_ = v635
	var v644 int32
	_ = v644
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v677 int32
	_ = v677
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v689 int32
	_ = v689
	var v695 int32
	_ = v695
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v721 int32
	_ = v721
	var v725 int32
	_ = v725
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v740 int32
	_ = v740
	var v744 int32
	_ = v744
	var v747 int32
	_ = v747
	var v751 int32
	_ = v751
	var v753 int32
	_ = v753
	var v755 int32
	_ = v755
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v768 int32
	_ = v768
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v777 int32
	_ = v777
	var v780 int32
	_ = v780
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v794 int32
	_ = v794
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v806 int32
	_ = v806
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v820 int32
	_ = v820
	var v827 int32
	_ = v827
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v832 int32
	_ = v832
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v849 int32
	_ = v849
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v864 int32
	_ = v864
	var v872 int32
	_ = v872
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v900 int32
	_ = v900
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v912 int32
	_ = v912
	var v913 int32
	_ = v913
	var v916 int32
	_ = v916
	var v920 int32
	_ = v920
	var v922 int32
	_ = v922
	var v928 int32
	_ = v928
	var v935 int32
	_ = v935
	var v936 int32
	_ = v936
	var v942 int32
	_ = v942
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v963 int32
	_ = v963
	var v966 int32
	_ = v966
	var v970 int32
	_ = v970
	var v972 int32
	_ = v972
	var v975 int32
	_ = v975
	var v977 int32
	_ = v977
	var v980 int32
	_ = v980
	var v989 int32
	_ = v989
	var v991 int32
	_ = v991
	var v993 int32
	_ = v993
	var v996 int64
	_ = v996
	var v1002 int32
	_ = v1002
	var v1003 int32
	_ = v1003
	var v1007 int32
	_ = v1007
	var v1008 int32
	_ = v1008
	var v1010 int32
	_ = v1010
	var v1014 int32
	_ = v1014
	var v1015 int32
	_ = v1015
	var v1024 int64
	_ = v1024
	var v1027 int64
	_ = v1027
	var v1030 int32
	_ = v1030
	var v1032 int32
	_ = v1032
	var v1038 int32
	_ = v1038
	var v1043 int32
	_ = v1043
	var v1046 int32
	_ = v1046
	var v1047 int32
	_ = v1047
	var v1050 int32
	_ = v1050
	var v1054 int32
	_ = v1054
	var v1066 int32
	_ = v1066
	var v1070 int64
	_ = v1070
	var v1071 int32
	_ = v1071
	var v1078 int32
	_ = v1078
	var v1079 int32
	_ = v1079
	var v1082 int32
	_ = v1082
	var v1085 int32
	_ = v1085
	var v1098 int32
	_ = v1098
	var v1103 int64
	_ = v1103
	var v1109 int32
	_ = v1109
	var v1111 int32
	_ = v1111
	var v1112 int32
	_ = v1112
	var v1114 int32
	_ = v1114
	var v1115 int32
	_ = v1115
	var v1118 int32
	_ = v1118
	var v1119 int32
	_ = v1119
	var v1123 int32
	_ = v1123
	var v1130 int32
	_ = v1130
	var v1134 int32
	_ = v1134
	var v1139 int32
	_ = v1139
	var v1147 int32
	_ = v1147
	var v1149 int32
	_ = v1149
	var v1154 int32
	_ = v1154
	var v1155 int32
	_ = v1155
	var v1156 int32
	_ = v1156
	var v1159 int32
	_ = v1159
	var v1162 int32
	_ = v1162
	var v1163 int32
	_ = v1163
	var v1165 int32
	_ = v1165
	var v1169 int32
	_ = v1169
	var v1171 int32
	_ = v1171
	var v1173 int32
	_ = v1173
	var v1177 int32
	_ = v1177
	var v1179 int32
	_ = v1179
	var v1189 int32
	_ = v1189
	var v1191 int32
	_ = v1191
	var v1200 int32
	_ = v1200
	var v1203 int32
	_ = v1203
	var v1204 int32
	_ = v1204
	var v1213 int32
	_ = v1213
	var v1214 int64
	_ = v1214
	var v1218 int32
	_ = v1218
	var v1221 int32
	_ = v1221
	var v1223 int32
	_ = v1223
	var v1225 int32
	_ = v1225
	var v1230 int32
	_ = v1230
	var v1233 int32
	_ = v1233
	var v1236 int32
	_ = v1236
	var v1239 int32
	_ = v1239
	var v1241 int32
	_ = v1241
	var v1243 int32
	_ = v1243
	var v1248 int32
	_ = v1248
	var v1251 int32
	_ = v1251
	var v1254 int32
	_ = v1254
	var v1255 int64
	_ = v1255
	var v1259 int32
	_ = v1259
	var v1265 int32
	_ = v1265
	var v1269 int32
	_ = v1269
	var v1274 int32
	_ = v1274
	var v1276 int32
	_ = v1276
	var v1283 int32
	_ = v1283
	var v1287 int32
	_ = v1287
	var v1291 int32
	_ = v1291
	var v1294 int64
	_ = v1294
	var v1304 int32
	_ = v1304
	var v1307 int32
	_ = v1307
	var v1311 int32
	_ = v1311
	var v1315 int32
	_ = v1315
	var v1318 int64
	_ = v1318
	var v1320 int32
	_ = v1320
	var v1322 int32
	_ = v1322
	var v1329 int32
	_ = v1329
	var v1333 int32
	_ = v1333
	var v1337 int32
	_ = v1337
	var v1340 int64
	_ = v1340
	var v1350 int32
	_ = v1350
	var v1353 int32
	_ = v1353
	var v1357 int32
	_ = v1357
	var v1361 int32
	_ = v1361
	var v1364 int64
	_ = v1364
	var v1367 int32
	_ = v1367
	var v1371 int32
	_ = v1371
	v9 = m.G0
	v11 = v9 - int32(816)
	m.G0 = v11
	if l1 != 0 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v11 + int32(816)
	return v1371
L2:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v104 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L3:
	;
	F__Z17sql_print_warningPKcz(m, int32(8437037), int32(0))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L25
	} else {
		goto L26
	}
L4:
	;
	v18 = int32(18654400)
	goto L7
L5:
	;
	goto L6
L6:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18637641, 0, 1))))
	if v79 != int32(1) {
		goto L2
	} else {
		goto L24
	}
L7:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4)))
	if v22 == int32(-1) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L2
L9:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 164, 4)))
	if v48 == int32(-1) {
		goto L16
	} else {
		goto L17
	}
L10:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 4)))
	if v25 == int32(0) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v29 = v25
	goto L12
L12:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	if v36 == int32(5) {
		goto L3
	} else {
		goto L14
	}
L13:
	;
	goto L9
L14:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 208, 4)))
	if v39 != 0 {
		v29 = v39
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	v75 = v18 + int32(256)
	if v75 != int32(18670784) {
		v18 = v75
		goto L7
	} else {
		goto L23
	}
L17:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 196, 4)))
	if v51 == int32(0) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v55 = v51
	goto L19
L19:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	if v62 == int32(5) {
		goto L3
	} else {
		goto L21
	}
L20:
	;
	goto L16
L21:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 208, 4)))
	if v65 != 0 {
		v55 = v65
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	goto L8
L24:
	;
	goto L3
L25:
	;
	return int32(0)
L26:
	;
	v1371 = int32(0)
	goto L1
L27:
	;
	v1274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4)))
	if v1274 != 0 {
		goto L309
	} else {
		goto L310
	}
L28:
	;
	goto L31
L29:
	;
	goto L30
L30:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8823622), int32(8703343), int32(3990))
	mBase = m.M
	v1265 = m.ExcPending
	if v1265 != 0 {
		goto L25
	} else {
		goto L308
	}
L31:
	;
	goto L34
L33:
	;
	v1254 = int32(m.ExcTag)
	v1255 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	F__ZN5mtr_tD2Ev(m, v108)
	mBase = m.M
	v1259 = m.ExcPending
	if v1259 != 0 {
		goto L25
	} else {
		goto L307
	}
L34:
	;
	v108 = v11 + int32(72)
	v109 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 688, 4))) = v109
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 160, 4))) = v109
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 12, 4))) = v109
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 20, 4))) = v11 + int32(104)
	v124 = v11 + int32(236)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 176, 4))) = v124
	v127 = v11 + int32(244)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 168, 4))) = v127
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 164, 4))) = v127
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 172, 4))) = v124
	goto L37
L35:
	;
	v131 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 688, 4))) = v131
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 160, 4))) = v131
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 2))) = uint16(v131)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v131
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 16, 4))) = v131
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 712, 4))) = v131
	v148 = v11 + int32(236)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 176, 4))) = v148
	v151 = v11 + int32(244)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 168, 4))) = v151
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 164, 4))) = v151
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 172, 4))) = v148
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 6, 1))))
	v157 = v155 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 6, 1))) = uint8(v157)
	goto L38
L37:
	;
	goto L35
L38:
	;
	v159, v159__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v11, int32(48), v159, v159__h)
	v162 = int32(1065353216)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 4))) = v162
	base.Simd_p_v128_store(m, v11, int32(24), v159, v159__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 796, 4))) = int32(0)
	goto L39
L39:
	;
	v174 = int32(0)
	v176 = F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE(m, int64(5), v11+int32(796), v174, v174)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L41
	} else {
		goto L47
	}
L41:
	;
	v1213 = int32(m.ExcTag)
	v1214 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v1218 = v11 + int32(24)
	v1221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218)), 8, 4)))
	if v1221 != 0 {
		goto L288
	} else {
		goto L289
	}
L42:
	;
	v946 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 688, 4))) = v946
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 160, 4))) = v946
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 2))) = uint16(v946)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v946
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 16, 4))) = v946
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 712, 4))) = v946
	v963 = v11 + int32(236)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 176, 4))) = v963
	v966 = v11 + int32(244)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 168, 4))) = v966
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 164, 4))) = v966
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 172, 4))) = v963
	v970 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 6, 1))))
	v972 = v970 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 6, 1))) = uint8(v972)
	goto L223
L43:
	;
	v935 = F__Z9ut_strerr7dberr_t(m, v928)
	mBase = m.M
	v936 = m.ExcPending
	if v936 != 0 {
		goto L41
	} else {
		goto L220
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v922
	v928 = v922
	goto L43
L45:
	;
	v920 = base.AtomicRmwSub32(m, v916, int32(180), int32(1))
	v922 = int32(37)
	goto L44
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v872
	if v872 != 0 {
		v928 = v872
		goto L43
	} else {
		goto L210
	}
L47:
	;
	if v176 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 796, 4)))
	v872 = v180
	goto L46
L49:
	;
	goto L50
L50:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 168, 4)))
	v182 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 54, 2))))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 50, 4)))
	if v182|v183 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 168, 4)))
	v244 = v242 + v243
	v247 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244-int32(192))), 0, 2))))
	v248 = int32(8)
	v252 = v247<<(uint(v248)%32) | int32(base.Ui32(v247)>>(uint(v248)%32))
	if base.Ui32(v252&int32(65535)) < base.Ui32(int32(38)) {
		v916 = v176
		goto L45
	} else {
		goto L59
	}
L52:
	;
	v187 = int32(8)
	v191 = v182<<(uint(v187)%32) | int32(base.Ui32(v182)>>(uint(v187)%32))
	if base.Ui32(v191&int32(65535)) < base.Ui32(int32(38)) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 796, 4))) = int32(37)
	goto L51
L54:
	;
	v201 = int32(8)
	v205 = int32(base.Ui32((v183^base.I32_rotr(v183, int32(16)))&int32(-16711936))>>(uint(v201)%32)) ^ base.I32_rotr(v183, v201)
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739424, 0, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 76, 4)))
	if base.Ui32(v208) <= base.Ui32(v205) {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if base.Ui32(v211-int32(8)) <= base.Ui32(v191&int32(65535)) {
		goto L53
	} else {
		goto L56
	}
L56:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 800, 8))) = base.I64_extend_i32_u(v191)&int64(65535) | base.I64_extend_i32_u(v205)<<(uint(int64(32))%64)
	v230 = v11 + int32(800)
	F__ZNSt3__212__hash_tableIyNS_4hashIyEENS_8equal_toIyEENS_9allocatorIyEEE25__emplace_unique_key_argsIyJyEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIyPvEEEEbEERKT_DpOT0_(m, v11+int32(808), v11+int32(48), v230, v230)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L41
	} else {
		goto L57
	}
L57:
	;
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 812, 1))))
	if v235 != 0 {
		goto L51
	} else {
		goto L58
	}
L58:
	;
	goto L53
L59:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244-int32(196))), 0, 4)))
	v265 = int32(8)
	v269 = int32(base.Ui32((v259^base.I32_rotr(v259, int32(16)))&int32(-16711936))>>(uint(v265)%32)) ^ base.I32_rotr(v259, v265)
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739424, 0, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 76, 4)))
	if base.Ui32(v272) <= base.Ui32(v269) {
		v916 = v176
		goto L45
	} else {
		goto L60
	}
L60:
	;
	if base.Ui32(v242-int32(8)) <= base.Ui32(v252&int32(65535)) {
		v916 = v176
		goto L45
	} else {
		goto L61
	}
L61:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 800, 8))) = base.I64_extend_i32_u(v252)&int64(65535) | base.I64_extend_i32_u(v269)<<(uint(int64(32))%64)
	v292 = v11 + int32(800)
	F__ZNSt3__212__hash_tableIyNS_4hashIyEENS_8equal_toIyEENS_9allocatorIyEEE25__emplace_unique_key_argsIyJyEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIyPvEEEEbEERKT_DpOT0_(m, v11+int32(808), v11+int32(48), v292, v292)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L41
	} else {
		goto L62
	}
L62:
	;
	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 812, 1))))
	if v297 != int32(1) {
		v916 = v176
		goto L45
	} else {
		goto L63
	}
L63:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 796, 4)))
	v303 = base.AtomicRmwSub32(m, v176, int32(180), int32(1))
	if v300 != 0 {
		v922 = v300
		goto L44
	} else {
		goto L64
	}
L64:
	;
	v307 = int32(0)
	v309 = F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE(m, int64(7), v11+int32(796), v307, v307)
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L41
	} else {
		goto L65
	}
L65:
	;
	if v309 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 796, 4)))
	v872 = v313
	goto L46
L67:
	;
	goto L68
L68:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 168, 4)))
	v315 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 102, 2))))
	v316 = int32(8)
	v320 = v315<<(uint(v316)%32) | int32(base.Ui32(v315)>>(uint(v316)%32))
	if base.Ui32(v320&int32(65535)) < base.Ui32(int32(38)) {
		v916 = v309
		goto L45
	} else {
		goto L69
	}
L69:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 98, 4)))
	v331 = int32(8)
	v335 = int32(base.Ui32((v325^base.I32_rotr(v325, int32(16)))&int32(-16711936))>>(uint(v331)%32)) ^ base.I32_rotr(v325, v331)
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739424, 0, 4)))
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 76, 4)))
	if base.Ui32(v338) <= base.Ui32(v335) {
		v916 = v309
		goto L45
	} else {
		goto L70
	}
L70:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if base.Ui32(v341-int32(8)) <= base.Ui32(v320&int32(65535)) {
		v916 = v309
		goto L45
	} else {
		goto L71
	}
L71:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 800, 8))) = base.I64_extend_i32_u(v320)&int64(65535) | base.I64_extend_i32_u(v335)<<(uint(int64(32))%64)
	v360 = v11 + int32(800)
	F__ZNSt3__212__hash_tableIyNS_4hashIyEENS_8equal_toIyEENS_9allocatorIyEEE25__emplace_unique_key_argsIyJyEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIyPvEEEEbEERKT_DpOT0_(m, v11+int32(808), v11+int32(48), v360, v360)
	mBase = m.M
	v364 = m.ExcPending
	if v364 != 0 {
		goto L41
	} else {
		goto L72
	}
L72:
	;
	v365 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 812, 1))))
	if v365 != int32(1) {
		v916 = v309
		goto L45
	} else {
		goto L73
	}
L73:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 796, 4)))
	v371 = base.AtomicRmwSub32(m, v309, int32(180), int32(1))
	if v368 != 0 {
		v922 = v368
		goto L44
	} else {
		goto L74
	}
L74:
	;
	v375 = int32(0)
	v377 = F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE(m, int64(3), v11+int32(796), v375, v375)
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L41
	} else {
		goto L75
	}
L75:
	;
	if v377 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 796, 4)))
	v872 = v381
	goto L46
L77:
	;
	goto L78
L78:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 168, 4)))
	v383 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 102, 2))))
	v384 = int32(8)
	v388 = v383<<(uint(v384)%32) | int32(base.Ui32(v383)>>(uint(v384)%32))
	if base.Ui32(v388&int32(65535)) < base.Ui32(int32(38)) {
		v916 = v377
		goto L45
	} else {
		goto L79
	}
L79:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 98, 4)))
	v399 = int32(8)
	v403 = int32(base.Ui32((v393^base.I32_rotr(v393, int32(16)))&int32(-16711936))>>(uint(v399)%32)) ^ base.I32_rotr(v393, v399)
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739424, 0, 4)))
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 76, 4)))
	if base.Ui32(v406) <= base.Ui32(v403) {
		v916 = v377
		goto L45
	} else {
		goto L80
	}
L80:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if base.Ui32(v409-int32(8)) <= base.Ui32(v388&int32(65535)) {
		v916 = v377
		goto L45
	} else {
		goto L81
	}
L81:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 800, 8))) = base.I64_extend_i32_u(v388)&int64(65535) | base.I64_extend_i32_u(v403)<<(uint(int64(32))%64)
	v428 = v11 + int32(800)
	F__ZNSt3__212__hash_tableIyNS_4hashIyEENS_8equal_toIyEENS_9allocatorIyEEE25__emplace_unique_key_argsIyJyEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIyPvEEEEbEERKT_DpOT0_(m, v11+int32(808), v11+int32(48), v428, v428)
	mBase = m.M
	v432 = m.ExcPending
	if v432 != 0 {
		goto L41
	} else {
		goto L82
	}
L82:
	;
	v433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 812, 1))))
	if v433 != int32(1) {
		v916 = v377
		goto L45
	} else {
		goto L83
	}
L83:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 796, 4)))
	v439 = base.AtomicRmwSub32(m, v377, int32(180), int32(1))
	if v436 != 0 {
		v922 = v436
		goto L44
	} else {
		goto L84
	}
L84:
	;
	v440 = int32(0)
	v443 = v440
	v446 = v440
	goto L86
L85:
	;
	if v545 != 0 {
		v872 = v544
		goto L46
	} else {
		goto L103
	}
L86:
	;
	v450 = int32(0)
	v452 = v446 << (uint(int32(7)) % 32)
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452+int32(18637568))), 16832, 4)))
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 32, 4)))
	if v456 == v450 {
		goto L89
	} else {
		goto L90
	}
L87:
	;
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 796, 4)))
	v544 = v543
	v545 = v543
	goto L85
L88:
	;
	goto L87
L89:
	;
	v461 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452+int32(18654400))), 36, 4))))
	v464 = int32(0)
	v466 = F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE(m, v461, v11+int32(796), v464, v464)
	mBase = m.M
	v467 = m.ExcPending
	if v467 != 0 {
		goto L41
	} else {
		goto L92
	}
L90:
	;
	v532 = v443
	v533 = v450
	goto L91
L91:
	;
	if base.Ui32(int32(126)) < base.Ui32(v446) {
		v544 = v532
		v545 = v533
		goto L85
	} else {
		goto L101
	}
L92:
	;
	if v466 == int32(0) {
		goto L88
	} else {
		goto L93
	}
L93:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 168, 4)))
	v471 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 70, 2))))
	v472 = int32(8)
	v476 = v471<<(uint(v472)%32) | int32(base.Ui32(v471)>>(uint(v472)%32))
	v478 = v476 & int32(65535)
	if base.Ui32(v478) < base.Ui32(int32(38)) {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	v531 = base.AtomicRmwSub32(m, v466, int32(180), int32(1))
	v532 = v528
	v533 = v528
	goto L91
L95:
	;
	v524 = int32(37)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 796, 4))) = v524
	v528 = v524
	goto L94
L96:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 66, 4)))
	v487 = int32(8)
	v491 = int32(base.Ui32((v481^base.I32_rotr(v481, int32(16)))&int32(-16711936))>>(uint(v487)%32)) ^ base.I32_rotr(v481, v487)
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739424, 0, 4)))
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 76, 4)))
	if base.Ui32(v494) <= base.Ui32(v491) {
		goto L95
	} else {
		goto L97
	}
L97:
	;
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if base.Ui32(v497-int32(8)) <= base.Ui32(v478) {
		goto L95
	} else {
		goto L98
	}
L98:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 800, 8))) = base.I64_extend_i32_u(v476)&int64(65535) | base.I64_extend_i32_u(v491)<<(uint(int64(32))%64)
	v514 = v11 + int32(800)
	F__ZNSt3__212__hash_tableIyNS_4hashIyEENS_8equal_toIyEENS_9allocatorIyEEE25__emplace_unique_key_argsIyJyEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIyPvEEEEbEERKT_DpOT0_(m, v11+int32(808), v11+int32(48), v514, v514)
	mBase = m.M
	v518 = m.ExcPending
	if v518 != 0 {
		goto L41
	} else {
		goto L99
	}
L99:
	;
	v519 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 812, 1))))
	if v519 != int32(1) {
		goto L95
	} else {
		goto L100
	}
L100:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 796, 4)))
	v528 = v522
	goto L94
L101:
	;
	if v533 == int32(0) {
		v443 = v532
		v446 = v446 + int32(1)
		goto L86
	} else {
		goto L102
	}
L102:
	;
	v544 = v532
	v545 = v533
	goto L85
L103:
	;
	v551 = v11 + int32(48)
	v552 = m.G0
	v554 = v552 - int32(112)
	m.G0 = v554
	v556 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 40, 8))) = v556
	v558, v558__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v554, int32(24), v558, v558__h)
	base.Simd_p_v128_store(m, v554, int32(8), v558, v558__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 56, 8))) = v556
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 48, 8))) = int64(34359738368)
	v568 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 64, 4))) = v568
	base.Simd_p_v128_store(m, v554, int32(72), v558, v558__h)
	base.Simd_p_v128_store(m, v554, int32(88), v558, v558__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 104, 4))) = v568
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 24, 4)))
	goto L104
L104:
	;
	v579 = int32(18739648)
	v582 = F___pthread_rwlock_tryrdlock(m, v579)
	mBase = m.M
	if v582 != int32(10) {
		goto L108
	} else {
		goto L109
	}
L105:
	;
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739704, 0, 4)))
	v657 = F__Z21dict_startscan_systemP10btr_pcur_tP5mtr_tP12dict_table_t(m, v554+int32(8), v108, v656)
	mBase = m.M
	v658 = m.ExcPending
	if v658 != 0 {
		goto L41
	} else {
		goto L133
	}
L107:
	;
	goto L105
L108:
	;
	goto L107
L109:
	;
	v587 = int32(-100)
	goto L110
L110:
	;
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v589 == int32(0) {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	v602 = F___pthread_rwlock_tryrdlock(m, v579)
	mBase = m.M
	if v602 != int32(10) {
		goto L108
	} else {
		goto L118
	}
L112:
	;
	goto L111
L113:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	if v592 != 0 {
		goto L112
	} else {
		goto L114
	}
L114:
	;
	v593 = base.AtomicFence(m)
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v594 == int32(0) {
		goto L112
	} else {
		goto L115
	}
L115:
	;
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	if v597 != 0 {
		goto L112
	} else {
		goto L116
	}
L116:
	;
	v598 = base.AtomicFence(m)
	v600 = v587 + int32(2)
	if v600 != 0 {
		v587 = v600
		goto L110
	} else {
		goto L117
	}
L117:
	;
	goto L112
L118:
	;
	goto L119
L119:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v609 = int32(2147483647)
	if v608&v609 != v609 {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	goto L108
L121:
	;
	v644 = F___pthread_rwlock_tryrdlock(m, v579)
	mBase = m.M
	if v644 == int32(10) {
		goto L119
	} else {
		goto L131
	}
L122:
	;
	goto L123
L123:
	;
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v620 = base.AtomicRmwCmpxchg32(m, v579, int32(4), v616, v616+int32(1))
	if v616 != v620 {
		goto L123
	} else {
		goto L125
	}
L124:
	;
	v622 = int32(-1)
	v624 = base.AtomicRmwCmpxchg32(m, v579, int32(0), v608, v622)
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 8, 4)))
	v627 = F___timedwait(m, v579, v622)
	mBase = m.M
	goto L126
L125:
	;
	goto L124
L126:
	;
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v635 = base.AtomicRmwCmpxchg32(m, v579, int32(4), v631, v631-int32(1))
	if v631 != v635 {
		goto L126
	} else {
		goto L128
	}
L127:
	;
	if v627 == int32(0) {
		goto L121
	} else {
		goto L129
	}
L128:
	;
	goto L127
L129:
	;
	if v627 != int32(27) {
		goto L108
	} else {
		goto L130
	}
L130:
	;
	goto L121
L131:
	;
	goto L120
L132:
	;
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 24, 4)))
	F__ZN5mtr_t21rollback_to_savepointEmm(m, v108, v578, v725)
	mBase = m.M
	v727 = m.ExcPending
	if v727 != 0 {
		goto L41
	} else {
		goto L150
	}
L133:
	;
	if v657 != 0 {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v660 = v657
	goto L137
L135:
	;
	goto L136
L136:
	;
	v721 = int32(0)
	goto L132
L137:
	;
	v670 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v660, int32(7), v554+int32(4))
	mBase = m.M
	v671 = m.ExcPending
	if v671 != 0 {
		goto L41
	} else {
		goto L139
	}
L138:
	;
	goto L136
L139:
	;
	v672 = int32(37)
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 4, 4)))
	if v673 != int32(4) {
		v721 = v672
		goto L132
	} else {
		goto L140
	}
L140:
	;
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660+v670)), 0, 4)))
	if v677 == int32(0) {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v683 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v660, int32(8), v554+int32(4))
	mBase = m.M
	v684 = m.ExcPending
	if v684 != 0 {
		goto L41
	} else {
		goto L144
	}
L142:
	;
	goto L143
L143:
	;
	v706 = F__Z23dict_getnext_system_lowP10btr_pcur_tP5mtr_t(m, v554+int32(8), v108)
	mBase = m.M
	v707 = m.ExcPending
	if v707 != 0 {
		goto L41
	} else {
		goto L148
	}
L144:
	;
	v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 4, 4)))
	if v685 != int32(4) {
		v721 = v672
		goto L132
	} else {
		goto L145
	}
L145:
	;
	v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660+v683)), 0, 4)))
	v695 = int32(8)
	v700 = F__ZL21fsp_table_inodes_rootP10inode_infoj(m, v551, int32(base.Ui32((v689^base.I32_rotr(v689, int32(16)))&int32(-16711936))>>(uint(v695)%32))^base.I32_rotr(v689, v695))
	mBase = m.M
	v701 = m.ExcPending
	if v701 != 0 {
		goto L41
	} else {
		goto L146
	}
L146:
	;
	if v700 != 0 {
		v721 = v700
		goto L132
	} else {
		goto L147
	}
L147:
	;
	goto L143
L148:
	;
	if v706 != 0 {
		v660 = v706
		goto L137
	} else {
		goto L149
	}
L149:
	;
	goto L138
L150:
	;
	goto L151
L151:
	;
	v728 = int32(18739648)
	goto L155
L152:
	;
	if v721 != 0 {
		v864 = v721
		goto L167
	} else {
		goto L168
	}
L154:
	;
	goto L152
L155:
	;
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v740 = int32(1)
	v744 = v739 & int32(2147483647)
	if v744 != v740 {
		goto L157
	} else {
		goto L158
	}
L156:
	;
	if v751 != 0 {
		goto L164
	} else {
		goto L165
	}
L157:
	;
	v747 = v739 - v740
	goto L159
L158:
	;
	v747 = int32(0)
	goto L159
L159:
	;
	if v744 != int32(2147483647) {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	v751 = v747
	goto L162
L161:
	;
	v751 = int32(0)
	goto L162
L162:
	;
	v753 = base.AtomicRmwCmpxchg32(m, v728, int32(0), v739, v751)
	if v753 != v739 {
		goto L155
	} else {
		goto L163
	}
L163:
	;
	goto L156
L164:
	;
	goto L154
L165:
	;
	v755 = int32(0)
	if base.B2i32(v738 == v755)&base.B2i32(v755 <= v739) != 0 {
		goto L164
	} else {
		goto L166
	}
L166:
	;
	F___wasilibc_futex_wake_wasix(m, v728, v744)
	mBase = m.M
	goto L164
L167:
	;
	m.G0 = v554 + int32(112)
	v872 = v864
	goto L46
L168:
	;
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739696, 0, 4)))
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v765)), 92, 4)))
	if v766 != 0 {
		goto L169
	} else {
		goto L170
	}
L169:
	;
	v768 = v766
	goto L172
L170:
	;
	goto L171
L171:
	;
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739704, 0, 4)))
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 92, 4)))
	if v792 != 0 {
		goto L180
	} else {
		goto L181
	}
L172:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 20, 4)))
	v776 = F__ZL21fsp_table_inodes_rootP10inode_infoj(m, v551, v775)
	mBase = m.M
	v777 = m.ExcPending
	if v777 != 0 {
		goto L41
	} else {
		goto L174
	}
L173:
	;
	if v776 != 0 {
		v864 = v776
		goto L167
	} else {
		goto L179
	}
L174:
	;
	if v776 == int32(0) {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	v780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 60, 4)))
	if v780 != 0 {
		v768 = v780
		goto L172
	} else {
		goto L178
	}
L176:
	;
	goto L177
L177:
	;
	goto L173
L178:
	;
	goto L177
L179:
	;
	goto L171
L180:
	;
	v794 = v792
	goto L183
L181:
	;
	goto L182
L182:
	;
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739700, 0, 4)))
	v818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 92, 4)))
	if v818 != 0 {
		goto L191
	} else {
		goto L192
	}
L183:
	;
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 20, 4)))
	v802 = F__ZL21fsp_table_inodes_rootP10inode_infoj(m, v551, v801)
	mBase = m.M
	v803 = m.ExcPending
	if v803 != 0 {
		goto L41
	} else {
		goto L185
	}
L184:
	;
	if v802 != 0 {
		v864 = v802
		goto L167
	} else {
		goto L190
	}
L185:
	;
	if v802 == int32(0) {
		goto L186
	} else {
		goto L187
	}
L186:
	;
	v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 60, 4)))
	if v806 != 0 {
		v794 = v806
		goto L183
	} else {
		goto L189
	}
L187:
	;
	goto L188
L188:
	;
	goto L184
L189:
	;
	goto L188
L190:
	;
	goto L182
L191:
	;
	v820 = v818
	goto L194
L192:
	;
	goto L193
L193:
	;
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739708, 0, 4)))
	v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v843)), 92, 4)))
	if v844 == int32(0) {
		goto L202
	} else {
		goto L203
	}
L194:
	;
	v827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 20, 4)))
	v828 = F__ZL21fsp_table_inodes_rootP10inode_infoj(m, v551, v827)
	mBase = m.M
	v829 = m.ExcPending
	if v829 != 0 {
		goto L41
	} else {
		goto L196
	}
L195:
	;
	if v828 != 0 {
		v864 = v828
		goto L167
	} else {
		goto L201
	}
L196:
	;
	if v828 == int32(0) {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 60, 4)))
	if v832 != 0 {
		v820 = v832
		goto L194
	} else {
		goto L200
	}
L198:
	;
	goto L199
L199:
	;
	goto L195
L200:
	;
	goto L199
L201:
	;
	goto L193
L202:
	;
	v864 = int32(0)
	goto L167
L203:
	;
	goto L204
L204:
	;
	v849 = v844
	goto L205
L205:
	;
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 20, 4)))
	v857 = F__ZL21fsp_table_inodes_rootP10inode_infoj(m, v551, v856)
	mBase = m.M
	v858 = m.ExcPending
	if v858 != 0 {
		goto L41
	} else {
		goto L207
	}
L206:
	;
	v864 = v857
	goto L167
L207:
	;
	if v857 != 0 {
		v864 = v857
		goto L167
	} else {
		goto L208
	}
L208:
	;
	v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 60, 4)))
	if v859 != 0 {
		v849 = v859
		goto L205
	} else {
		goto L209
	}
L209:
	;
	goto L206
L210:
	;
	v885 = F__ZNK10inode_info10get_unusedEtPS_(m, v11+int32(48), int32(118), v11+int32(24))
	mBase = m.M
	v886 = m.ExcPending
	if v886 != 0 {
		goto L41
	} else {
		goto L211
	}
L211:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v885
	if v885 == int32(0) {
		goto L212
	} else {
		goto L213
	}
L212:
	;
	v896 = F__ZNK10inode_info10get_unusedEtPS_(m, v11+int32(48), int32(134), v11+int32(24))
	mBase = m.M
	v897 = m.ExcPending
	if v897 != 0 {
		goto L41
	} else {
		goto L215
	}
L213:
	;
	v900 = int32(8438044)
	goto L214
L214:
	;
	F__ZN5mtr_t6commitEv(m, v108)
	mBase = m.M
	v902 = m.ExcPending
	if v902 != 0 {
		goto L41
	} else {
		goto L216
	}
L215:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v896
	v900 = int32(8438072)
	goto L214
L216:
	;
	v903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
	if v903 == int32(0) {
		goto L42
	} else {
		goto L217
	}
L217:
	;
	v906 = F__Z9ut_strerr7dberr_t(m, v903)
	mBase = m.M
	v907 = m.ExcPending
	if v907 != 0 {
		goto L41
	} else {
		goto L218
	}
L218:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v900
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v906
	F__Z15sql_print_errorPKcz(m, int32(8917635), v11)
	mBase = m.M
	v912 = m.ExcPending
	if v912 != 0 {
		goto L41
	} else {
		goto L219
	}
L219:
	;
	v913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
	v1269 = v913
	goto L27
L220:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v935
	F__Z15sql_print_errorPKcz(m, int32(8508861), v11+int32(16))
	mBase = m.M
	v942 = m.ExcPending
	if v942 != 0 {
		goto L41
	} else {
		goto L221
	}
L221:
	;
	F__ZN5mtr_t6commitEv(m, v108)
	mBase = m.M
	v944 = m.ExcPending
	if v944 != 0 {
		goto L41
	} else {
		goto L222
	}
L222:
	;
	v945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
	v1269 = v945
	goto L27
L223:
	;
	v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739424, 0, 4)))
	F__ZN5mtr_t12x_lock_spaceEP11fil_space_t(m, v108, v975)
	mBase = m.M
	v977 = m.ExcPending
	if v977 != 0 {
		goto L41
	} else {
		goto L224
	}
L224:
	;
	v980 = int32(18654400)
	goto L225
L225:
	;
	if v980 != int32(18670784) {
		goto L227
	} else {
		goto L228
	}
L226:
	;
	F__ZN5mtr_t6commitEv(m, v108)
	mBase = m.M
	v1200 = m.ExcPending
	if v1200 != 0 {
		goto L41
	} else {
		goto L285
	}
L227:
	;
	v989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v980)), 0, 4)))
	v991 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739424, 0, 4)))
	if v989 != v991 {
		goto L230
	} else {
		goto L231
	}
L228:
	;
	goto L229
L229:
	;
	goto L226
L230:
	;
	v980 = v980 + int32(128)
	goto L225
L231:
	;
	v993 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v980)), 80, 4)))
	if v993 == int32(0) {
		goto L230
	} else {
		goto L232
	}
L232:
	;
	v996 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v980)), 36, 4))))
	v1002 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v996, int32(2), int32(0), int32(10), v108, v11+int32(20))
	mBase = m.M
	v1003 = m.ExcPending
	if v1003 != 0 {
		goto L41
	} else {
		goto L233
	}
L233:
	;
	if v1002 == int32(0) {
		goto L234
	} else {
		goto L235
	}
L234:
	;
	F__ZN5mtr_t6commitEv(m, v108)
	mBase = m.M
	v1007 = m.ExcPending
	if v1007 != 0 {
		goto L41
	} else {
		goto L237
	}
L235:
	;
	goto L236
L236:
	;
	v1010 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v1014 = int32(base.Ui32(v1010)>>(uint(int32(2))%32)) & int32(1073741820)
	if v1014 != 0 {
		goto L238
	} else {
		goto L239
	}
L237:
	;
	v1008 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
	v1269 = v1008
	goto L27
L238:
	;
	v1015 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1002)), 168, 4)))
	base.MemoryFill(m, v1015+int32(72), int32(255), v1014)
	goto L240
L239:
	;
	goto L240
L240:
	;
	v1024 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1002)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v1024) {
		goto L242
	} else {
		goto L243
	}
L241:
	;
	v1098 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 6, 1))))
	if v1098&int32(1) == int32(0) {
		goto L259
	} else {
		goto L260
	}
L242:
	;
	v1027 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v1002, int32(16), 8))), uint64(v1027))
	goto L241
L243:
	;
	goto L244
L244:
	;
	v1030 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 6, 1))))
	v1032 = v1030 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 6, 1))) = uint8(v1032)
	if v1030&int32(3) == int32(1) {
		goto L245
	} else {
		goto L246
	}
L245:
	;
	goto L241
L246:
	;
	v1038 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 24, 4)))
	if v1038 == int32(0) {
		goto L245
	} else {
		goto L247
	}
L247:
	;
	v1043 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 20, 4)))
	v1046 = v1043
	v1047 = v1038 << (uint(int32(3)) % 32)
	goto L248
L248:
	;
	v1050 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1046)), 0, 4)))
	if v1050 != v1002 {
		goto L250
	} else {
		goto L251
	}
L249:
	;
	goto L245
L250:
	;
	v1082 = int32(8)
	v1085 = v1047 - v1082
	if v1085 != 0 {
		v1046 = v1046 + v1082
		v1047 = v1085
		goto L248
	} else {
		goto L258
	}
L251:
	;
	v1054 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1046+int32(4))), 0, 4)))
	if v1054&int32(6) == int32(0) {
		goto L250
	} else {
		goto L252
	}
L252:
	;
	if v1054&int32(16) != 0 {
		goto L245
	} else {
		goto L253
	}
L253:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1046+int32(4))), 0, 4))) = v1054 | int32(16)
	v1066 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 6, 1))))
	if v1066&int32(8) != 0 {
		goto L245
	} else {
		goto L254
	}
L254:
	;
	v1070 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v1002, int32(16), 8)))))
	v1071 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 6, 1))))
	if base.Ui64(v1070) < base.Ui64(int64(2)) {
		goto L255
	} else {
		goto L256
	}
L255:
	;
	v1078 = int32(8)
	goto L257
L256:
	;
	v1078 = int32(0)
	goto L257
L257:
	;
	v1079 = v1071&int32(247) | v1078
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 6, 1))) = uint8(v1079)
	goto L241
L258:
	;
	goto L249
L259:
	;
	v1103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1002)), 0, 8)))
	if base.Ui32(v1010) < base.Ui32(int32(66048)) {
		goto L262
	} else {
		goto L263
	}
L260:
	;
	goto L261
L261:
	;
	v1189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v980)), 36, 4)))
	F__ZN10trx_rseg_t6reinitEj(m, v980, v1189)
	mBase = m.M
	v1191 = m.ExcPending
	if v1191 != 0 {
		goto L41
	} else {
		goto L284
	}
L262:
	;
	v1109 = int32(3)
	goto L264
L263:
	;
	v1109 = int32(4)
	goto L264
L264:
	;
	v1111 = base.B2i32(base.Ui32(v1010) < base.Ui32(int32(512)))
	if base.Ui32(v1010) < base.Ui32(int32(512)) {
		goto L265
	} else {
		goto L266
	}
L265:
	;
	v1112 = int32(2)
	goto L267
L266:
	;
	v1112 = v1109
	goto L267
L267:
	;
	v1114 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, v108, v1103, v1002, v1112, int32(72))
	mBase = m.M
	v1115 = m.ExcPending
	if v1115 != 0 {
		goto L41
	} else {
		goto L268
	}
L268:
	;
	if base.Ui32(v1010) < base.Ui32(int32(512)) {
		goto L270
	} else {
		goto L271
	}
L269:
	;
	v1173 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1169)), 1, 1))) = uint8(v1173)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1169)), 0, 1))) = uint8(v1171)
	v1177 = v1014 + int32(72)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 2))) = uint16(v1177)
	v1179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1179)), 516, 4))) = v1169 - v1179 - int32(6)
	goto L261
L270:
	;
	v1169 = v1114
	v1171 = v1014
	goto L269
L271:
	;
	goto L272
L272:
	;
	if base.Ui32(v1010) <= base.Ui32(int32(66047)) {
		goto L273
	} else {
		goto L274
	}
L273:
	;
	v1118 = int32(128)
	v1119 = v1014 - v1118
	v1123 = int32(base.Ui32(v1119)>>(uint(int32(8))%32)) | v1118
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 0, 1))) = uint8(v1123)
	v1169 = v1114 + int32(1)
	v1171 = v1119
	goto L269
L274:
	;
	goto L275
L275:
	;
	if base.Ui32(v1010) <= base.Ui32(int32(8454655)) {
		goto L277
	} else {
		goto L278
	}
L276:
	;
	v1165 = int32(base.Ui32(v1162) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1163)), 1, 1))) = uint8(v1165)
	v1169 = v1163 + int32(2)
	v1171 = v1162
	goto L269
L277:
	;
	v1130 = v1014 - int32(16512)
	v1134 = int32(base.Ui32(v1130)>>(uint(int32(16))%32)) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 0, 1))) = uint8(v1134)
	v1162 = v1130
	v1163 = v1114
	goto L276
L278:
	;
	goto L279
L279:
	;
	if base.Ui32(v1010) <= base.Ui32(int32(1082196479)) {
		goto L281
	} else {
		goto L282
	}
L280:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 0, 1))) = uint8(v1154)
	v1159 = int32(base.Ui32(v1155) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1156)), 0, 1))) = uint8(v1159)
	v1162 = v1155
	v1163 = v1156
	goto L276
L281:
	;
	v1139 = v1014 - int32(2113664)
	v1154 = int32(base.Ui32(v1139)>>(uint(int32(24))%32)) | int32(-32)
	v1155 = v1139
	v1156 = v1114 + int32(1)
	goto L280
L282:
	;
	goto L283
L283:
	;
	v1147 = v1014 - int32(270549120)
	v1149 = int32(base.Ui32(v1147) >> (uint(int32(24)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 1, 1))) = uint8(v1149)
	v1154 = int32(240)
	v1155 = v1147
	v1156 = v1114 + int32(2)
	goto L280
L284:
	;
	goto L230
L285:
	;
	v1203 = F__ZN10inode_info9free_segsEv(m, v11+int32(24))
	mBase = m.M
	v1204 = m.ExcPending
	if v1204 != 0 {
		goto L41
	} else {
		goto L286
	}
L286:
	;
	v1269 = v1203
	goto L27
L287:
	;
	v1236 = v11 + int32(48)
	v1239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1236)), 8, 4)))
	if v1239 != 0 {
		goto L298
	} else {
		goto L299
	}
L288:
	;
	v1223 = v1221
	goto L291
L289:
	;
	goto L290
L290:
	;
	v1230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218)), 0, 4))) = int32(0)
	if v1230 != 0 {
		goto L294
	} else {
		goto L295
	}
L291:
	;
	v1225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223)), 0, 4)))
	F___wrap_free(m, v1223)
	mBase = m.M
	if v1225 != 0 {
		v1223 = v1225
		goto L291
	} else {
		goto L293
	}
L292:
	;
	goto L290
L293:
	;
	goto L292
L294:
	;
	v1233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218)), 4, 4)))
	F___wrap_free(m, v1230)
	mBase = m.M
	goto L296
L295:
	;
	goto L296
L296:
	;
	goto L287
L297:
	;
	{
		m.ExcTag = uint32(v1213)
		m.ExcVals[0] = uint64(v1214)
		m.ExcPending = 1
	}
	goto L33
L298:
	;
	v1241 = v1239
	goto L301
L299:
	;
	goto L300
L300:
	;
	v1248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1236)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1236)), 0, 4))) = int32(0)
	if v1248 != 0 {
		goto L304
	} else {
		goto L305
	}
L301:
	;
	v1243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1241)), 0, 4)))
	F___wrap_free(m, v1241)
	mBase = m.M
	if v1243 != 0 {
		v1241 = v1243
		goto L301
	} else {
		goto L303
	}
L302:
	;
	goto L300
L303:
	;
	goto L302
L304:
	;
	v1251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1236)), 4, 4)))
	F___wrap_free(m, v1248)
	mBase = m.M
	goto L306
L305:
	;
	goto L306
L306:
	;
	goto L297
L307:
	;
	{
		m.ExcTag = uint32(v1254)
		m.ExcVals[0] = uint64(v1255)
		m.ExcPending = 1
	}
	goto L25
L308:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L309:
	;
	v1276 = v1274
	goto L312
L310:
	;
	goto L311
L311:
	;
	v1304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = int32(0)
	if v1304 != 0 {
		goto L319
	} else {
		goto L320
	}
L312:
	;
	v1283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1276)), 0, 4)))
	if v1276 == int32(0) {
		goto L315
	} else {
		goto L316
	}
L313:
	;
	goto L311
L314:
	;
	if v1283 != 0 {
		v1276 = v1283
		goto L312
	} else {
		goto L318
	}
L315:
	;
	F_dlfree(m, v1276)
	mBase = m.M
	goto L314
L316:
	;
	v1287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1287 == int32(0) {
		goto L315
	} else {
		goto L317
	}
L317:
	;
	v1291 = F_malloc_usable_size(m, v1276)
	mBase = m.M
	v1294 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1291))
	goto L315
L318:
	;
	goto L313
L319:
	;
	v1307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
	if v1304 == int32(0) {
		goto L323
	} else {
		goto L324
	}
L320:
	;
	goto L321
L321:
	;
	v1320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4)))
	if v1320 != 0 {
		goto L326
	} else {
		goto L327
	}
L322:
	;
	goto L321
L323:
	;
	F_dlfree(m, v1304)
	mBase = m.M
	goto L322
L324:
	;
	v1311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1311 == int32(0) {
		goto L323
	} else {
		goto L325
	}
L325:
	;
	v1315 = F_malloc_usable_size(m, v1304)
	mBase = m.M
	v1318 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1315))
	goto L323
L326:
	;
	v1322 = v1320
	goto L329
L327:
	;
	goto L328
L328:
	;
	v1350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4))) = int32(0)
	if v1350 != 0 {
		goto L336
	} else {
		goto L337
	}
L329:
	;
	v1329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322)), 0, 4)))
	if v1322 == int32(0) {
		goto L332
	} else {
		goto L333
	}
L330:
	;
	goto L328
L331:
	;
	if v1329 != 0 {
		v1322 = v1329
		goto L329
	} else {
		goto L335
	}
L332:
	;
	F_dlfree(m, v1322)
	mBase = m.M
	goto L331
L333:
	;
	v1333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1333 == int32(0) {
		goto L332
	} else {
		goto L334
	}
L334:
	;
	v1337 = F_malloc_usable_size(m, v1322)
	mBase = m.M
	v1340 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1337))
	goto L332
L335:
	;
	goto L330
L336:
	;
	v1353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4)))
	if v1350 == int32(0) {
		goto L340
	} else {
		goto L341
	}
L337:
	;
	goto L338
L338:
	;
	F__ZN5mtr_tD2Ev(m, v108)
	mBase = m.M
	v1367 = m.ExcPending
	if v1367 != 0 {
		goto L25
	} else {
		goto L343
	}
L339:
	;
	goto L338
L340:
	;
	F_dlfree(m, v1350)
	mBase = m.M
	goto L339
L341:
	;
	v1357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1357 == int32(0) {
		goto L340
	} else {
		goto L342
	}
L342:
	;
	v1361 = F_malloc_usable_size(m, v1350)
	mBase = m.M
	v1364 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1361))
	goto L340
L343:
	;
	v1371 = v1269
	goto L1
}
func F__ZN11fil_space_t9free_pageILb0EEEvj(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v86 int32
	_ = v86
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v106 int32
	_ = v106
	var v120 int32
	_ = v120
	var v130 int32
	_ = v130
	v9 = m.G0
	v11 = l0 + int32(140)
	F__ZNSt3__25mutex4lockEv(m, v11)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		m.ExcPending = 0
		m.G0 = v9
		F__ZSt9terminatev(m)
		mBase = m.M
		v120 = m.ExcPending
		if v120 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
		if v14 == int32(0) {
			F__ZNSt3__25mutex6unlockEv(m, v11)
			mBase = m.M
			v130 = m.ExcPending
			if v130 != 0 {
				return
			} else {
				return
			}
		} else {
			v18 = l0 + int32(164)
			v20 = l0 + int32(168)
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
			if v21 == int32(0) {
				v78 = v20
				v86 = v78
				for {
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4)))
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
					if v86 == v95 {
						v86 = v94
						continue
					} else {
						break
					}
					break
				}
				v97 = v94
			} else {
				v24 = v20
				v26 = v21
				for {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4)))
					v33 = base.B2i32(base.Ui32(v32) < base.Ui32(l1))
					if base.Ui32(v32) < base.Ui32(l1) {
						v34 = v24
					} else {
						v34 = v26
					}
					if base.Ui32(v32) < base.Ui32(l1) {
						v37 = int32(4)
					} else {
						v37 = int32(0)
					}
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v37)), 0, 4)))
					if v39 != 0 {
						v24 = v34
						v26 = v39
						continue
					} else {
						break
					}
					break
				}
				if v34 == v20 {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
					if v41 == int32(0) {
						v78 = v34
						v86 = v78
						for {
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4)))
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
							if v86 == v95 {
								v86 = v94
								continue
							} else {
								break
							}
							break
						}
						v97 = v94
					} else {
						v46 = v41
						for {
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
							if v52 != 0 {
								v46 = v52
								continue
							} else {
								break
							}
							break
						}
						v97 = v46
					}
				} else {
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
					if base.Ui32(v53) <= base.Ui32(l1) {
						v97 = v34
					} else {
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
						if v34 == v55 {
							v97 = v34
						} else {
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
							if v57 != 0 {
								v60 = v57
								for {
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
									if v66 != 0 {
										v60 = v66
										continue
									} else {
										break
									}
									break
								}
								v97 = v60
							} else {
								v67 = v34
								for {
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4)))
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
									if v67 == v76 {
										v67 = v75
										continue
									} else {
										break
									}
									break
								}
								v97 = v75
							}
						}
					}
				}
			}
			F__ZN9range_set19remove_within_rangeENSt3__221__tree_const_iteratorI7range_tPNS0_11__tree_nodeIS2_PvEElEEj(m, v18, v97, l1)
			mBase = m.M
			v106 = m.ExcPending
			if v106 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v120 = m.ExcPending
				if v120 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				F__ZNSt3__25mutex6unlockEv(m, v11)
				mBase = m.M
				v130 = m.ExcPending
				if v130 != 0 {
					return
				} else {
					return
				}
			}
		}
	}
}

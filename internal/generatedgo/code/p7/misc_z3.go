package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z30fts_tokenize_document_internalP23st_mysql_ftparser_paramPKci(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	v4 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(384)
	m.G0 = v11
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16857560, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v14
	base.Simd_p_fx971(m, v11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 372, 4))) = v11 + int32(32)
	if l2 == v4 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(384)
	return int32(0)
L2:
	;
	v31 = v4
	goto L3
L3:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v39 = F__Z28innobase_mysql_fts_get_tokenPK15charset_info_stPKhS3_P12fts_string_t(m, v35, l1+v31, l1+l2, v11+int32(372))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L1
L5:
	;
	return int32(0)
L6:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 376, 4)))
	if v43 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 372, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v48 = m.T0[v47].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v44, v43, v11+int32(8))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v52 = v31 + v39
	if base.Ui32(v52) < base.Ui32(l2) {
		v31 = v52
		goto L3
	} else {
		goto L13
	}
L10:
	;
	if v48 != 0 {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v50 = v31 + v39
	if base.Ui32(v50) < base.Ui32(l2) {
		v31 = v50
		goto L3
	} else {
		goto L12
	}
L12:
	;
	goto L1
L13:
	;
	goto L4
}
func F__Z30innobase_get_int_col_max_valuePK5Field(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v23 int32
	_ = v23
	var v26 int64
	_ = v26
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 216, 4)))
	v4 = m.T0[v3].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int64(0)
	} else {
		v9 = v4 - int32(2)
		if base.B2i32(base.Ui32(v9) <= base.Ui32(int32(12)))&(int32(base.Ui32(int32(8159))>>(uint(v9)%32))&int32(1)) == int32(0) {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8706011), int32(5674))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int64(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9<<(uint(int32(3))%32))), 16879736, 8)))
			return v26
		}
	}
}
func F__Z31btr_store_big_rec_extern_fieldsP10btr_pcur_tPtPK9big_rec_tP5mtr_t7blob_op(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v100 int32
	_ = v100
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v127 int32
	_ = v127
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v165 int32
	_ = v165
	var v179 int32
	_ = v179
	var v189 int32
	_ = v189
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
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
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v477 int32
	_ = v477
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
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
	var v508 int32
	_ = v508
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v520 int32
	_ = v520
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v555 int32
	_ = v555
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v611 int32
	_ = v611
	var v615 int32
	_ = v615
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v634 int64
	_ = v634
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v657 int32
	_ = v657
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v682 int32
	_ = v682
	var v685 int32
	_ = v685
	var v690 int64
	_ = v690
	var v693 int64
	_ = v693
	var v696 int32
	_ = v696
	var v698 int32
	_ = v698
	var v704 int32
	_ = v704
	var v709 int32
	_ = v709
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v716 int32
	_ = v716
	var v720 int32
	_ = v720
	var v732 int32
	_ = v732
	var v736 int64
	_ = v736
	var v737 int32
	_ = v737
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v748 int32
	_ = v748
	var v751 int32
	_ = v751
	var v764 int32
	_ = v764
	var v767 int64
	_ = v767
	var v768 int32
	_ = v768
	var v770 int32
	_ = v770
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v778 int32
	_ = v778
	var v780 int32
	_ = v780
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v793 int32
	_ = v793
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v818 int32
	_ = v818
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v826 int64
	_ = v826
	var v829 int64
	_ = v829
	var v832 int32
	_ = v832
	var v834 int32
	_ = v834
	var v840 int32
	_ = v840
	var v845 int32
	_ = v845
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v852 int32
	_ = v852
	var v856 int32
	_ = v856
	var v868 int32
	_ = v868
	var v872 int64
	_ = v872
	var v873 int32
	_ = v873
	var v880 int32
	_ = v880
	var v881 int32
	_ = v881
	var v884 int32
	_ = v884
	var v887 int32
	_ = v887
	var v900 int32
	_ = v900
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v907 int64
	_ = v907
	var v910 int32
	_ = v910
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v921 int32
	_ = v921
	var v922 int32
	_ = v922
	var v924 int32
	_ = v924
	var v932 int32
	_ = v932
	var v933 int32
	_ = v933
	var v934 int32
	_ = v934
	var v940 int32
	_ = v940
	var v945 int32
	_ = v945
	var v952 int32
	_ = v952
	var v953 int32
	_ = v953
	var v956 int32
	_ = v956
	var v958 int32
	_ = v958
	var v961 int32
	_ = v961
	var v964 int32
	_ = v964
	var v971 int32
	_ = v971
	var v977 int32
	_ = v977
	var v990 int32
	_ = v990
	var v993 int32
	_ = v993
	var v995 int32
	_ = v995
	var v1012 int32
	_ = v1012
	var v1013 int32
	_ = v1013
	var v1015 int32
	_ = v1015
	var v1019 int32
	_ = v1019
	var v1021 int32
	_ = v1021
	var v1023 int32
	_ = v1023
	var v1026 int32
	_ = v1026
	var v1028 int32
	_ = v1028
	var v1029 int32
	_ = v1029
	var v1031 int32
	_ = v1031
	var v1036 int32
	_ = v1036
	var v1037 int32
	_ = v1037
	var v1040 int32
	_ = v1040
	var v1042 int32
	_ = v1042
	var v1043 int32
	_ = v1043
	var v1048 int32
	_ = v1048
	var v1051 int32
	_ = v1051
	var v1053 int32
	_ = v1053
	var v1058 int64
	_ = v1058
	var v1061 int64
	_ = v1061
	var v1064 int32
	_ = v1064
	var v1066 int32
	_ = v1066
	var v1072 int32
	_ = v1072
	var v1077 int32
	_ = v1077
	var v1080 int32
	_ = v1080
	var v1081 int32
	_ = v1081
	var v1084 int32
	_ = v1084
	var v1088 int32
	_ = v1088
	var v1100 int32
	_ = v1100
	var v1104 int64
	_ = v1104
	var v1105 int32
	_ = v1105
	var v1112 int32
	_ = v1112
	var v1113 int32
	_ = v1113
	var v1116 int32
	_ = v1116
	var v1119 int32
	_ = v1119
	var v1132 int32
	_ = v1132
	var v1135 int64
	_ = v1135
	var v1136 int32
	_ = v1136
	var v1138 int32
	_ = v1138
	var v1141 int32
	_ = v1141
	var v1142 int32
	_ = v1142
	var v1143 int32
	_ = v1143
	var v1146 int32
	_ = v1146
	var v1148 int32
	_ = v1148
	var v1156 int32
	_ = v1156
	var v1159 int32
	_ = v1159
	var v1160 int32
	_ = v1160
	var v1161 int32
	_ = v1161
	var v1162 int32
	_ = v1162
	var v1166 int32
	_ = v1166
	var v1168 int32
	_ = v1168
	var v1169 int32
	_ = v1169
	var v1172 int32
	_ = v1172
	var v1173 int32
	_ = v1173
	var v1174 int32
	_ = v1174
	var v1181 int64
	_ = v1181
	var v1184 int64
	_ = v1184
	var v1187 int32
	_ = v1187
	var v1189 int32
	_ = v1189
	var v1195 int32
	_ = v1195
	var v1200 int32
	_ = v1200
	var v1203 int32
	_ = v1203
	var v1204 int32
	_ = v1204
	var v1207 int32
	_ = v1207
	var v1211 int32
	_ = v1211
	var v1223 int32
	_ = v1223
	var v1227 int64
	_ = v1227
	var v1228 int32
	_ = v1228
	var v1235 int32
	_ = v1235
	var v1236 int32
	_ = v1236
	var v1239 int32
	_ = v1239
	var v1242 int32
	_ = v1242
	var v1255 int32
	_ = v1255
	var v1260 int64
	_ = v1260
	var v1263 int32
	_ = v1263
	var v1264 int32
	_ = v1264
	var v1265 int32
	_ = v1265
	var v1267 int32
	_ = v1267
	var v1269 int32
	_ = v1269
	var v1276 int32
	_ = v1276
	var v1279 int32
	_ = v1279
	var v1281 int32
	_ = v1281
	var v1282 int32
	_ = v1282
	var v1284 int32
	_ = v1284
	var v1285 int32
	_ = v1285
	var v1288 int32
	_ = v1288
	var v1289 int32
	_ = v1289
	var v1290 int32
	_ = v1290
	var v1291 int32
	_ = v1291
	var v1294 int32
	_ = v1294
	var v1295 int32
	_ = v1295
	var v1296 int32
	_ = v1296
	var v1300 int32
	_ = v1300
	var v1301 int32
	_ = v1301
	var v1303 int32
	_ = v1303
	var v1310 int32
	_ = v1310
	var v1324 int32
	_ = v1324
	var v1328 int32
	_ = v1328
	var v1329 int32
	_ = v1329
	var v1333 int32
	_ = v1333
	var v1342 int32
	_ = v1342
	var v1354 int32
	_ = v1354
	var v1378 int32
	_ = v1378
	var v1379 int32
	_ = v1379
	var v1382 int32
	_ = v1382
	var v1385 int32
	_ = v1385
	var v1418 int32
	_ = v1418
	var v1420 int32
	_ = v1420
	var v1454 int32
	_ = v1454
	var v1488 int32
	_ = v1488
	var v1490 int32
	_ = v1490
	var v1499 int32
	_ = v1499
	var v1533 int32
	_ = v1533
	var v1534 int64
	_ = v1534
	var v1540 int32
	_ = v1540
	v6 = int32(0)
	v34 = m.G0
	v36 = v34 - int32(816)
	m.G0 = v36
	v39 = v36 + int32(96)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 688, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 160, 4))) = v6
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))) = v40
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4))) = v36 + int32(128)
	v55 = v36 + int32(260)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 176, 4))) = v55
	v58 = v36 + int32(268)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 168, 4))) = v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 164, 4))) = v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 172, 4))) = v55
	goto L1
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 36, 4))) = int32(0)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 4))) = v65
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 28, 4))) = v67
	goto L3
L2:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L3:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 24, 1))))
	if v69&int32(64) == int32(0) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L2
L5:
	;
	v1533 = int32(m.ExcTag)
	v1534 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v36
	F__ZN5mtr_tD2Ev(m, v39)
	mBase = m.M
	v1540 = m.ExcPending
	if v1540 != 0 {
		goto L309
	} else {
		goto L310
	}
L6:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8864889), int32(8703003), int32(5813))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L5
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v80 = base.B2i32(l4 == int32(3))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 168, 4)))
	v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 24, 2))))
	v83 = int32(8)
	v89 = (v82<<(uint(v83)%32) | int32(base.Ui32(v82)>>(uint(v83)%32))) & int32(65535)
	if base.Ui32(v89-int32(17854)) < base.Ui32(int32(2)) {
		v100 = v80
		goto L12
	} else {
		goto L13
	}
L9:
	;
	goto L2
L10:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8763267), int32(8703003), int32(5838))
	mBase = m.M
	v1499 = m.ExcPending
	if v1499 != 0 {
		goto L5
	} else {
		goto L308
	}
L11:
	;
	F__ZN5mtr_tD2Ev(m, v39)
	mBase = m.M
	v1490 = m.ExcPending
	if v1490 != 0 {
		goto L5
	} else {
		goto L307
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 24, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 20, 4))) = v36 + int32(28)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4))) = v36 + int32(32)
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 172, 4)))
	if v112 != 0 {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	if v89 == int32(18) {
		v100 = v80
		goto L12
	} else {
		goto L14
	}
L14:
	;
	if l4 != int32(3) {
		v1488 = int32(106)
		goto L11
	} else {
		goto L15
	}
L15:
	;
	v100 = int32(1)
	goto L12
L16:
	;
	v113 = int32(0)
	v116 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v113, int32(250000), v113)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L5
	} else {
		goto L19
	}
L17:
	;
	v145 = v6
	v146 = v6
	v147 = v65
	goto L18
L18:
	;
	v149 = base.AtomicLoad32_16u(m, v147, int32(178))
	v151 = v149 & int32(7)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v151 != 0 {
		goto L26
	} else {
		goto L27
	}
L19:
	;
	if v116 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 8, 4))) = v116
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4, 4))) = v116
	goto L22
L21:
	;
	goto L22
L22:
	;
	v127 = v36 + int32(40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 40, 4))) = v116
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 36, 4))) = int32(12525)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 32, 4))) = int32(12526)
	goto L23
L23:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617100, 0, 4)))
	v140 = F_deflateInit2_(m, v36+int32(40), v136, int32(15), int32(7), int32(0))
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L5
	} else {
		goto L24
	}
L24:
	;
	if v140 != 0 {
		goto L10
	} else {
		goto L25
	}
L25:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 4)))
	v145 = v65 + int32(172)
	v146 = v116
	v147 = v144
	goto L18
L26:
	;
	v155 = int32(512) << (uint(v151) % 32)
	goto L28
L27:
	;
	v155 = v154
	goto L28
L28:
	;
	v157 = v155 - int32(54)
	v165 = l1 + int32(4)
	v179 = v145
	v189 = v6
	goto L30
L29:
	;
	if v1354 != 0 {
		goto L296
	} else {
		goto L297
	}
L30:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if base.Ui32(v201) <= base.Ui32(v189) {
		v1354 = v179
		goto L29
	} else {
		goto L32
	}
L31:
	;
	F__ZN5mtr_t6commitEv(m, v39)
	mBase = m.M
	v1342 = m.ExcPending
	if v1342 != 0 {
		goto L5
	} else {
		goto L295
	}
L32:
	;
	v204 = v189 * int32(12)
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v206 = v204 + v205
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4)))
	if v207 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v211 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v207<<(uint(int32(1))%32))), 0, 2))))
	v215 = v211 & int32(16383)
	goto L35
L34:
	;
	v215 = int32(0)
	goto L35
L35:
	;
	v218 = v207 << (uint(int32(1)) % 32)
	v219 = l1 + int32(6) + v218
	v220 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 2))))
	v222 = v220 & int32(49152)
	if v222 == int32(32768) {
		v231 = int32(-1)
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 4, 4)))
	if v232 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	if v222 == int32(49152) {
		v231 = int32(-2)
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v231 = v220&int32(16383) - v215
	goto L36
L39:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822655), int32(8703003), int32(5881))
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L5
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 28, 4)))
	if v179 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L2
L43:
	;
	v243 = F_deflateReset(m, v36+int32(40))
	mBase = m.M
	if v243 != 0 {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L45
L45:
	;
	v269 = int32(-1)
	v272 = v215 + v240 + v231 - int32(20)
	v273 = v179
	v274 = int32(0)
	v277 = v232
	goto L51
L46:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8763267), int32(8703003), int32(5887))
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L5
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249+v204)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 44, 4))) = v232
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 40, 4))) = v251
	goto L45
L49:
	;
	goto L2
L50:
	;
	goto L31
L51:
	;
	if v274&int32(3) != 0 {
		v517 = v272
		v518 = v273
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v1324 = int32(1)
	v1328 = l1 + v207<<(uint(v1324)%32) + int32(6)
	v1329 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 0, 2))))
	v1333 = v1329&int32(16383) | int32(16384)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 0, 2))) = uint16(v1333)
	v179 = v518
	v189 = v189 + v1324
	goto L30
L53:
	;
	v520 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 688, 4))) = v520
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 160, 4))) = v520
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 2))) = uint16(v520)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = v520
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4))) = v520
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 712, 4))) = v520
	v537 = v36 + int32(260)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 176, 4))) = v537
	v540 = v36 + int32(268)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 168, 4))) = v540
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 164, 4))) = v540
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 172, 4))) = v537
	v544 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))))
	v546 = v544 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))) = uint8(v546)
	goto L103
L54:
	;
	v297 = m.G0
	v299 = v297 - int32(16)
	m.G0 = v299
	v302 = v36 + int32(4)
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 20, 4)))
	if v305 == int32(3) {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 4, 4)))
	F__ZN5mtr_t6commitEv(m, v328)
	mBase = m.M
	v330 = m.ExcPending
	if v330 != 0 {
		goto L5
	} else {
		goto L60
	}
L56:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 12, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 16, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 168, 4)))
	v316 = base.AtomicRmwAdd32(m, v309, int32(180), int32(1))
	v323 = v310
	v327 = v312 - v313
	goto L55
L57:
	;
	goto L58
L58:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 4, 4)))
	F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t(m, v303)
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L5
	} else {
		goto L59
	}
L59:
	;
	v323 = int32(-1)
	v327 = int32(0)
	goto L55
L60:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 4, 4)))
	v332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 6, 1))))
	v333 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 688, 4))) = v333
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 160, 4))) = v333
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 4, 2))) = uint16(v333)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4))) = v333
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 16, 4))) = v333
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 712, 4))) = v333
	v350 = v331 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 176, 4))) = v350
	v353 = v331 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 168, 4))) = v353
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 164, 4))) = v353
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 172, 4))) = v350
	v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 6, 1))))
	v359 = v357 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 6, 1))) = uint8(v359)
	goto L61
L61:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 4, 4)))
	v362 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 6, 1))))
	v367 = v362&int32(252) | v332&int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 6, 1))) = uint8(v367)
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 16, 4)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 28, 4)))
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 32, 4)))
	if v371 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 16, 4))) = v370
	goto L64
L63:
	;
	goto L64
L64:
	;
	F__Z14log_free_checkv(m)
	mBase = m.M
	v375 = m.ExcPending
	if v375 != 0 {
		goto L5
	} else {
		goto L65
	}
L65:
	;
	if v323 != int32(-1) {
		goto L70
	} else {
		goto L71
	}
L66:
	;
	if v207 != 0 {
		goto L96
	} else {
		goto L97
	}
L67:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8761042), int32(8703003), int32(5746))
	mBase = m.M
	v482 = m.ExcPending
	if v482 != 0 {
		goto L5
	} else {
		goto L95
	}
L68:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8873409), int32(8703003), int32(5731))
	mBase = m.M
	v477 = m.ExcPending
	if v477 != 0 {
		goto L5
	} else {
		goto L94
	}
L69:
	;
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 12, 4)))
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4)))
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 4))) = v464
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 16, 4)))
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4)))
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 0, 4))) = v468
	m.G0 = v299 + int32(16)
	goto L66
L70:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 20, 4)))
	if v323 != v378 {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	goto L72
L72:
	;
	v407 = v304 + int32(160)
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 4, 4)))
	v409 = m.G1
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+int32(4))), 0, 4)))
	goto L80
L73:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 4, 4)))
	v384 = F__Z18btr_root_block_getP12dict_index_t14rw_lock_type_tP5mtr_tP7dberr_t(m, v304, int32(4), v381, v299+int32(12))
	mBase = m.M
	v385 = m.ExcPending
	if v385 != 0 {
		goto L5
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 4, 4)))
	v390 = int32(0)
	v392 = F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m, v304, v323, int32(2), v389, v390, v390)
	mBase = m.M
	v393 = m.ExcPending
	if v393 != 0 {
		goto L5
	} else {
		goto L78
	}
L76:
	;
	if v384 == int32(0) {
		goto L68
	} else {
		goto L77
	}
L77:
	;
	goto L75
L78:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 12, 4))) = v392
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 12, 4)))
	v400 = base.AtomicRmwSub32(m, v397, int32(180), int32(1))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4)))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 12, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 4, 4))) = v403 + v327
	goto L69
L79:
	;
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 24, 4)))
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 28, 4)))
	if base.Ui32(v431) <= base.Ui32(v430) {
		goto L88
	} else {
		goto L89
	}
L80:
	;
	v414 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v304, int32(292), 4)))))
	if v412 == v414 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 288, 4))) = v416 + int32(65536)
	goto L79
L82:
	;
	goto L83
L83:
	;
	v420 = int32(0)
	v423 = base.AtomicRmwCmpxchg32(m, v407, v420, v420, int32(3))
	if v423 != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v407)
	mBase = m.M
	v425 = m.ExcPending
	if v425 != 0 {
		goto L5
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 288, 4))) = int32(65536)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v304, int32(292), 4))), uint32(v412))
	goto L79
L87:
	;
	goto L86
L88:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, v408+int32(20), v408+int32(32), int32(8))
	mBase = m.M
	v439 = m.ExcPending
	if v439 != 0 {
		goto L5
	} else {
		goto L91
	}
L89:
	;
	v441 = v430
	goto L90
L90:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 20, 4)))
	v445 = v442 + v441<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 4, 4))) = int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 4))) = v407
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 24, 4))) = v449 + int32(1)
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4)))
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 4, 4)))
	v456 = F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t(m, v453, int32(20), v455)
	mBase = m.M
	v457 = m.ExcPending
	if v457 != 0 {
		goto L5
	} else {
		goto L92
	}
L91:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 24, 4)))
	v441 = v440
	goto L90
L92:
	;
	if v456 != 0 {
		goto L67
	} else {
		goto L93
	}
L93:
	;
	goto L69
L94:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L95:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L96:
	;
	v483 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+v165)), 0, 2))))
	v487 = v483 & int32(16383)
	goto L98
L97:
	;
	v487 = int32(0)
	goto L98
L98:
	;
	v489 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 2))))
	v491 = v489 & int32(49152)
	if v491 == int32(32768) {
		v500 = int32(-1)
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 28, 4)))
	v505 = v500 + (v501 + v487) - int32(20)
	v506 = int32(0)
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 4)))
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 172, 4)))
	if v508 == v506 {
		v517 = v505
		v518 = v506
		goto L53
	} else {
		goto L102
	}
L100:
	;
	if v491 == int32(49152) {
		v500 = int32(-2)
		goto L99
	} else {
		goto L101
	}
L101:
	;
	v500 = v489&int32(16383) - v487
	goto L99
L102:
	;
	v517 = v505
	v518 = v507 + int32(172)
	goto L53
L103:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 4)))
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 4)))
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 32, 4)))
	if v550 != 0 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4))) = v549
	goto L106
L105:
	;
	goto L106
L106:
	;
	v552 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	v553 = int32(1)
	v555 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))))
	v560 = v552&v553 | v555&int32(252) | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))) = uint8(v560)
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 4)))
	v565 = base.AtomicRmwAdd32(m, v562, int32(180), v553)
	v566 = m.G1
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566+int32(4))), 0, 4)))
	goto L108
L107:
	;
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4)))
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 28, 4)))
	if base.Ui32(v599) <= base.Ui32(v598) {
		goto L120
	} else {
		goto L121
	}
L108:
	;
	v571 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v562, int32(164), 4)))))
	if v569 == v571 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 160, 4))) = v573 + int32(1)
	v595 = v562
	goto L107
L110:
	;
	goto L111
L111:
	;
	v578 = v562 + int32(32)
	v579 = int32(0)
	v582 = base.AtomicRmwCmpxchg32(m, v578, v579, v579, int32(3))
	if v582 != 0 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v578)
	mBase = m.M
	v584 = m.ExcPending
	if v584 != 0 {
		goto L5
	} else {
		goto L115
	}
L113:
	;
	goto L114
L114:
	;
	v587 = base.AtomicRmwOr32(m, v562, int32(156), int32(-2147483648))
	if v587 != 0 {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	goto L114
L116:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v578, v587)
	mBase = m.M
	v589 = m.ExcPending
	if v589 != 0 {
		goto L5
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 160, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v562, int32(164), 4))), uint32(v569))
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 4)))
	v595 = v594
	goto L107
L119:
	;
	goto L118
L120:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, v36+int32(116), v36+int32(128), int32(8))
	mBase = m.M
	v605 = m.ExcPending
	if v605 != 0 {
		goto L5
	} else {
		goto L123
	}
L121:
	;
	v607 = v598
	goto L122
L122:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
	v611 = v608 + v607<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v611)), 4, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v611)), 0, 4))) = v595
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4))) = v615 + int32(1)
	v620 = base.B2i32(v269 != int32(-1))
	if v269 != int32(-1) {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4)))
	v607 = v606
	goto L122
L124:
	;
	v623 = v269
	goto L126
L125:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 4)))
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 0, 4)))
	v623 = v622
	goto L126
L126:
	;
	v630 = F__Z14btr_page_allocP12dict_index_tjhmP5mtr_tS2_P7dberr_t(m, v64, v623+int32(1), int32(113), int32(0), v39, v39, v36+int32(36))
	mBase = m.M
	v631 = m.ExcPending
	if v631 != 0 {
		goto L5
	} else {
		goto L127
	}
L127:
	;
	if v630 == int32(0) {
		goto L50
	} else {
		goto L128
	}
L128:
	;
	v634 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 0, 8)))
	v637 = base.I32_wrap_i64(int64(base.Ui64(v634) >> (uint(int64(32)) % 64)))
	v638 = base.I32_wrap_i64(v634)
	if v269 != int32(-1) {
		goto L134
	} else {
		goto L135
	}
L129:
	;
	goto L52
L130:
	;
	v269 = v638
	v272 = v517
	v273 = v518
	v274 = v274 + int32(1)
	v277 = v1310
	goto L51
L131:
	;
	v1040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 168, 4)))
	v1042 = v1040 + int32(25)
	v1043 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))))
	if v1043&int32(1) == int32(0) {
		goto L235
	} else {
		goto L236
	}
L132:
	;
	v1036 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, v39, v653, v657+int32(42), v638)
	mBase = m.M
	v1037 = m.ExcPending
	if v1037 != 0 {
		goto L5
	} else {
		goto L233
	}
L133:
	;
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 168, 4)))
	v676 = v674 + int32(25)
	v677 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))))
	if v677&int32(1) == int32(0) {
		goto L143
	} else {
		goto L144
	}
L134:
	;
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 4)))
	v643 = base.AtomicLoad32_16u(m, v641, int32(178))
	v653 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(v269)|v634&int64(-4294967296), int32(2), int32(0), int32(10), v39, v36+int32(36))
	mBase = m.M
	v654 = m.ExcPending
	if v654 != 0 {
		goto L5
	} else {
		goto L137
	}
L135:
	;
	goto L136
L136:
	;
	if v518 == int32(0) {
		goto L131
	} else {
		goto L141
	}
L137:
	;
	if v653 == int32(0) {
		goto L50
	} else {
		goto L138
	}
L138:
	;
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 168, 4)))
	if v518 == int32(0) {
		goto L132
	} else {
		goto L139
	}
L139:
	;
	v662 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, v39, v653, v657+int32(12), v638)
	mBase = m.M
	v663 = m.ExcPending
	if v663 != 0 {
		goto L5
	} else {
		goto L140
	}
L140:
	;
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 172, 4)))
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 168, 4)))
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 12, 4))) = v666
	v672 = int32(12)
	goto L133
L141:
	;
	v672 = int32(11)
	goto L133
L142:
	;
	v788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 172, 4)))
	v789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 168, 4)))
	v790 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789)), 25, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v788)), 25, 1))) = uint8(v790)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 56, 4))) = v155 - int32(38)
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 52, 4))) = v793 + int32(38)
	v800 = F_deflate(m, v36+int32(40), int32(4))
	mBase = m.M
	v801 = m.ExcPending
	if v801 != 0 {
		goto L5
	} else {
		goto L167
	}
L143:
	;
	v682 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 0, 1))))
	if v682 == v672 {
		goto L142
	} else {
		goto L146
	}
L144:
	;
	goto L145
L145:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 0, 1))) = uint8(v672)
	v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 168, 4)))
	v690 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v690) {
		goto L148
	} else {
		goto L149
	}
L146:
	;
	goto L145
L147:
	;
	v764 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))))
	if v764&int32(1) != 0 {
		goto L142
	} else {
		goto L165
	}
L148:
	;
	v693 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v630, int32(16), 8))), uint64(v693))
	goto L147
L149:
	;
	goto L150
L150:
	;
	v696 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))))
	v698 = v696 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))) = uint8(v698)
	if v696&int32(3) == int32(1) {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	goto L147
L152:
	;
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4)))
	if v704 == int32(0) {
		goto L151
	} else {
		goto L153
	}
L153:
	;
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
	v712 = v709
	v713 = v704 << (uint(int32(3)) % 32)
	goto L154
L154:
	;
	v716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 0, 4)))
	if v716 != v630 {
		goto L156
	} else {
		goto L157
	}
L155:
	;
	goto L151
L156:
	;
	v748 = int32(8)
	v751 = v713 - v748
	if v751 != 0 {
		v712 = v712 + v748
		v713 = v751
		goto L154
	} else {
		goto L164
	}
L157:
	;
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712+int32(4))), 0, 4)))
	if v720&int32(6) == int32(0) {
		goto L156
	} else {
		goto L158
	}
L158:
	;
	if v720&int32(16) != 0 {
		goto L151
	} else {
		goto L159
	}
L159:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712+int32(4))), 0, 4))) = v720 | int32(16)
	v732 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))))
	if v732&int32(8) != 0 {
		goto L151
	} else {
		goto L160
	}
L160:
	;
	v736 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v630, int32(16), 8)))))
	v737 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))))
	if base.Ui64(v736) < base.Ui64(int64(2)) {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	v744 = int32(8)
	goto L163
L162:
	;
	v744 = int32(0)
	goto L163
L163:
	;
	v745 = v737&int32(247) | v744
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))) = uint8(v745)
	goto L147
L164:
	;
	goto L155
L165:
	;
	v767 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 0, 8)))
	v768 = int32(1)
	v770 = v676 - v685
	v773 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, v39, v767, v630, v768, v768, v770&int32(65535))
	mBase = m.M
	v774 = m.ExcPending
	if v774 != 0 {
		goto L5
	} else {
		goto L166
	}
L166:
	;
	v775 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 0, 1))) = uint8(v775)
	v778 = v770 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 2))) = uint16(v778)
	v780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 516, 4))) = v773 - v780 - int32(7)
	goto L142
L167:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v800) {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8785894), int32(8703003), int32(5998))
	mBase = m.M
	v808 = m.ExcPending
	if v808 != 0 {
		goto L5
	} else {
		goto L171
	}
L169:
	;
	goto L170
L170:
	;
	v809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 56, 4)))
	if v800 == int32(1) {
		goto L172
	} else {
		goto L173
	}
L171:
	;
	goto L2
L172:
	;
	v820 = base.AtomicLoad32_16u(m, v518, int32(6))
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 168, 4)))
	v826 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v826) {
		goto L177
	} else {
		goto L178
	}
L173:
	;
	if v809 == int32(0) {
		goto L172
	} else {
		goto L174
	}
L174:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8823153), int32(8703003), int32(6000))
	mBase = m.M
	v818 = m.ExcPending
	if v818 != 0 {
		goto L5
	} else {
		goto L175
	}
L175:
	;
	goto L2
L176:
	;
	v900 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))))
	if v900&int32(1) == int32(0) {
		goto L194
	} else {
		goto L195
	}
L177:
	;
	v829 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v630, int32(16), 8))), uint64(v829))
	goto L176
L178:
	;
	goto L179
L179:
	;
	v832 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))))
	v834 = v832 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))) = uint8(v834)
	if v832&int32(3) == int32(1) {
		goto L180
	} else {
		goto L181
	}
L180:
	;
	goto L176
L181:
	;
	v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4)))
	if v840 == int32(0) {
		goto L180
	} else {
		goto L182
	}
L182:
	;
	v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
	v848 = v845
	v849 = v840 << (uint(int32(3)) % 32)
	goto L183
L183:
	;
	v852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 0, 4)))
	if v852 != v630 {
		goto L185
	} else {
		goto L186
	}
L184:
	;
	goto L180
L185:
	;
	v884 = int32(8)
	v887 = v849 - v884
	if v887 != 0 {
		v848 = v848 + v884
		v849 = v887
		goto L183
	} else {
		goto L193
	}
L186:
	;
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848+int32(4))), 0, 4)))
	if v856&int32(6) == int32(0) {
		goto L185
	} else {
		goto L187
	}
L187:
	;
	if v856&int32(16) != 0 {
		goto L180
	} else {
		goto L188
	}
L188:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848+int32(4))), 0, 4))) = v856 | int32(16)
	v868 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))))
	if v868&int32(8) != 0 {
		goto L180
	} else {
		goto L189
	}
L189:
	;
	v872 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v630, int32(16), 8)))))
	v873 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))))
	if base.Ui64(v872) < base.Ui64(int64(2)) {
		goto L190
	} else {
		goto L191
	}
L190:
	;
	v880 = int32(8)
	goto L192
L191:
	;
	v880 = int32(0)
	goto L192
L192:
	;
	v881 = v873&int32(247) | v880
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))) = uint8(v881)
	goto L176
L193:
	;
	goto L184
L194:
	;
	v905 = int32(38)
	v906 = v821 + v905
	v907 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 0, 8)))
	v910 = v820 & int32(7)
	if v910 != 0 {
		goto L198
	} else {
		goto L199
	}
L195:
	;
	goto L196
L196:
	;
	v952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 168, 4)))
	v953 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 172, 4)))
	v956 = base.AtomicLoad32_16u(m, v518, int32(6))
	v958 = v956 & int32(7)
	if v958 != 0 {
		goto L210
	} else {
		goto L211
	}
L197:
	;
	v945 = v916 + int32(38)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 2))) = uint16(v945)
	goto L196
L198:
	;
	v915 = int32(512)<<(uint(v910)%32) - v905
	goto L200
L199:
	;
	v915 = int32(-38)
	goto L200
L200:
	;
	v916 = v915 - v809
	if base.Ui32(v916) <= base.Ui32(int32(490)) {
		goto L201
	} else {
		goto L202
	}
L201:
	;
	v921 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, v39, v907, v630, v916, int32(1), int32(38))
	mBase = m.M
	v922 = m.ExcPending
	if v922 != 0 {
		goto L5
	} else {
		goto L204
	}
L202:
	;
	goto L203
L203:
	;
	v932 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, v39, v907, v630, v916, int32(0), int32(38))
	mBase = m.M
	v933 = m.ExcPending
	if v933 != 0 {
		goto L5
	} else {
		goto L208
	}
L204:
	;
	if v916 != 0 {
		goto L205
	} else {
		goto L206
	}
L205:
	;
	base.MemoryCopy(m, v921, v906, v916)
	goto L207
L206:
	;
	goto L207
L207:
	;
	v924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 516, 4))) = v916 + v921 - v924 - int32(8)
	goto L197
L208:
	;
	v934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v934)), 516, 4))) = v932 - v934 - int32(8)
	F__ZN9mtr_buf_t4pushEPKhj(m, v36+int32(256), v906, v916)
	mBase = m.M
	v940 = m.ExcPending
	if v940 != 0 {
		goto L5
	} else {
		goto L209
	}
L209:
	;
	goto L197
L210:
	;
	v961 = int32(512) << (uint(v958) % 32)
	goto L212
L211:
	;
	v961 = int32(0)
	goto L212
L212:
	;
	if v961 != 0 {
		goto L213
	} else {
		goto L214
	}
L213:
	;
	base.MemoryCopy(m, v953, v952, v961)
	goto L215
L214:
	;
	goto L215
L215:
	;
	if v269 != int32(-1) {
		goto L217
	} else {
		goto L218
	}
L216:
	;
	v1019 = base.AtomicRmwAdd32(m, v630, int32(180), int32(1))
	F__ZN5mtr_t6commitEv(m, v39)
	mBase = m.M
	v1021 = m.ExcPending
	if v1021 != 0 {
		goto L5
	} else {
		goto L230
	}
L217:
	;
	v964 = v800
	goto L219
L218:
	;
	v964 = int32(1)
	goto L219
L219:
	;
	if v964 == int32(0) {
		goto L216
	} else {
		goto L220
	}
L220:
	;
	if v800 == int32(1) {
		goto L222
	} else {
		goto L223
	}
L221:
	;
	if v620 == int32(0) {
		goto L225
	} else {
		goto L226
	}
L222:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 12, 4))) = int32(0)
	v971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 48, 4)))
	v977 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 16, 4))) = int32(base.Ui32((v971^base.I32_rotr(v971, int32(16)))&int32(-16711936))>>(uint(v977)%32)) ^ base.I32_rotr(v971, v977)
	goto L221
L223:
	;
	goto L224
L224:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 12, 8))) = int64(0)
	goto L221
L225:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 8, 4))) = int32(201326592)
	v990 = int32(16)
	v993 = int32(-16711936)
	v995 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 4, 4))) = int32(base.Ui32((v638^base.I32_rotr(v638, v990))&v993)>>(uint(v995)%32)) ^ base.I32_rotr(v638, v995)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 4))) = int32(base.Ui32((v637^base.I32_rotr(v637, v990))&v993)>>(uint(v995)%32)) ^ base.I32_rotr(v637, v995)
	goto L227
L226:
	;
	goto L227
L227:
	;
	if v100 != 0 {
		goto L216
	} else {
		goto L228
	}
L228:
	;
	v1012 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 4)))
	v1013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 28, 4)))
	F__Z23page_zip_write_blob_ptrP11buf_block_tPKhP12dict_index_tPKtmP5mtr_t(m, v1012, v1013, v64, l1, v207, v39)
	mBase = m.M
	v1015 = m.ExcPending
	if v1015 != 0 {
		goto L5
	} else {
		goto L229
	}
L229:
	;
	goto L216
L230:
	;
	v1023 = F___pthread_mutex_lock(m, int32(18740096))
	mBase = m.M
	v1026 = base.AtomicRmwSub32(m, v630, int32(180), int32(1))
	v1028 = F__Z17buf_LRU_free_pageP10buf_page_tb(m, v630, int32(0))
	mBase = m.M
	v1029 = m.ExcPending
	if v1029 != 0 {
		goto L5
	} else {
		goto L231
	}
L231:
	;
	v1031 = F___pthread_mutex_unlock(m, int32(18740096))
	mBase = m.M
	if v800 != int32(1) {
		v1310 = v277
		goto L130
	} else {
		goto L232
	}
L232:
	;
	goto L129
L233:
	;
	goto L131
L234:
	;
	v1156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 168, 4)))
	v1159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v1160 = v1159 + v204
	v1161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 8, 4)))
	v1162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 4, 4)))
	if base.Ui32(v277) < base.Ui32(v157) {
		goto L259
	} else {
		goto L260
	}
L235:
	;
	v1048 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1042)), 0, 1))))
	if v1048 == int32(10) {
		goto L234
	} else {
		goto L238
	}
L236:
	;
	goto L237
L237:
	;
	v1051 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1042)), 0, 1))) = uint8(v1051)
	v1053 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 168, 4)))
	v1058 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v1058) {
		goto L240
	} else {
		goto L241
	}
L238:
	;
	goto L237
L239:
	;
	v1132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))))
	if v1132&int32(1) != 0 {
		goto L234
	} else {
		goto L257
	}
L240:
	;
	v1061 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v630, int32(16), 8))), uint64(v1061))
	goto L239
L241:
	;
	goto L242
L242:
	;
	v1064 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))))
	v1066 = v1064 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))) = uint8(v1066)
	if v1064&int32(3) == int32(1) {
		goto L243
	} else {
		goto L244
	}
L243:
	;
	goto L239
L244:
	;
	v1072 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4)))
	if v1072 == int32(0) {
		goto L243
	} else {
		goto L245
	}
L245:
	;
	v1077 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
	v1080 = v1077
	v1081 = v1072 << (uint(int32(3)) % 32)
	goto L246
L246:
	;
	v1084 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1080)), 0, 4)))
	if v1084 != v630 {
		goto L248
	} else {
		goto L249
	}
L247:
	;
	goto L243
L248:
	;
	v1116 = int32(8)
	v1119 = v1081 - v1116
	if v1119 != 0 {
		v1080 = v1080 + v1116
		v1081 = v1119
		goto L246
	} else {
		goto L256
	}
L249:
	;
	v1088 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1080+int32(4))), 0, 4)))
	if v1088&int32(6) == int32(0) {
		goto L248
	} else {
		goto L250
	}
L250:
	;
	if v1088&int32(16) != 0 {
		goto L243
	} else {
		goto L251
	}
L251:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1080+int32(4))), 0, 4))) = v1088 | int32(16)
	v1100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))))
	if v1100&int32(8) != 0 {
		goto L243
	} else {
		goto L252
	}
L252:
	;
	v1104 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v630, int32(16), 8)))))
	v1105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))))
	if base.Ui64(v1104) < base.Ui64(int64(2)) {
		goto L253
	} else {
		goto L254
	}
L253:
	;
	v1112 = int32(8)
	goto L255
L254:
	;
	v1112 = int32(0)
	goto L255
L255:
	;
	v1113 = v1105&int32(247) | v1112
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))) = uint8(v1113)
	goto L239
L256:
	;
	goto L247
L257:
	;
	v1135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 0, 8)))
	v1136 = int32(1)
	v1138 = v1042 - v1053
	v1141 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, v39, v1135, v630, v1136, v1136, v1138&int32(65535))
	mBase = m.M
	v1142 = m.ExcPending
	if v1142 != 0 {
		goto L5
	} else {
		goto L258
	}
L258:
	;
	v1143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1042)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1141)), 0, 1))) = uint8(v1143)
	v1146 = v1138 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 2))) = uint16(v1146)
	v1148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1148)), 516, 4))) = v1141 - v1148 - int32(7)
	goto L234
L259:
	;
	v1166 = v277
	goto L261
L260:
	;
	v1166 = v157
	goto L261
L261:
	;
	F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm(m, v39, v630, v1156+int32(46), v1161+v1162-v277, v1166)
	mBase = m.M
	v1168 = m.ExcPending
	if v1168 != 0 {
		goto L5
	} else {
		goto L262
	}
L262:
	;
	v1169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 168, 4)))
	v1172 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, v39, v630, v1169+int32(38), v1166)
	mBase = m.M
	v1173 = m.ExcPending
	if v1173 != 0 {
		goto L5
	} else {
		goto L263
	}
L263:
	;
	v1174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 42, 4))) = int32(-1)
	v1181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v1181) {
		goto L265
	} else {
		goto L266
	}
L264:
	;
	v1255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))))
	if v1255&int32(1) == int32(0) {
		goto L282
	} else {
		goto L283
	}
L265:
	;
	v1184 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v630, int32(16), 8))), uint64(v1184))
	goto L264
L266:
	;
	goto L267
L267:
	;
	v1187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))))
	v1189 = v1187 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))) = uint8(v1189)
	if v1187&int32(3) == int32(1) {
		goto L268
	} else {
		goto L269
	}
L268:
	;
	goto L264
L269:
	;
	v1195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4)))
	if v1195 == int32(0) {
		goto L268
	} else {
		goto L270
	}
L270:
	;
	v1200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
	v1203 = v1200
	v1204 = v1195 << (uint(int32(3)) % 32)
	goto L271
L271:
	;
	v1207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1203)), 0, 4)))
	if v1207 != v630 {
		goto L273
	} else {
		goto L274
	}
L272:
	;
	goto L268
L273:
	;
	v1239 = int32(8)
	v1242 = v1204 - v1239
	if v1242 != 0 {
		v1203 = v1203 + v1239
		v1204 = v1242
		goto L271
	} else {
		goto L281
	}
L274:
	;
	v1211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1203+int32(4))), 0, 4)))
	if v1211&int32(6) == int32(0) {
		goto L273
	} else {
		goto L275
	}
L275:
	;
	if v1211&int32(16) != 0 {
		goto L268
	} else {
		goto L276
	}
L276:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1203+int32(4))), 0, 4))) = v1211 | int32(16)
	v1223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))))
	if v1223&int32(8) != 0 {
		goto L268
	} else {
		goto L277
	}
L277:
	;
	v1227 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v630, int32(16), 8)))))
	v1228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))))
	if base.Ui64(v1227) < base.Ui64(int64(2)) {
		goto L278
	} else {
		goto L279
	}
L278:
	;
	v1235 = int32(8)
	goto L280
L279:
	;
	v1235 = int32(0)
	goto L280
L280:
	;
	v1236 = v1228&int32(247) | v1235
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))) = uint8(v1236)
	goto L264
L281:
	;
	goto L272
L282:
	;
	v1260 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 0, 8)))
	v1263 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, v39, v1260, v630, int32(2), int32(42))
	mBase = m.M
	v1264 = m.ExcPending
	if v1264 != 0 {
		goto L5
	} else {
		goto L285
	}
L283:
	;
	goto L284
L284:
	;
	v1276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 4)))
	v1279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v1281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1279+v204)), 4, 4)))
	v1282 = v277 - v1166
	v1284 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, v39, v1276, v517+int32(16), v1281-v1282)
	mBase = m.M
	v1285 = m.ExcPending
	if v1285 != 0 {
		goto L5
	} else {
		goto L286
	}
L285:
	;
	v1265 = int32(65284)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1263)), 0, 2))) = uint16(v1265)
	v1267 = int32(46)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 2))) = uint16(v1267)
	v1269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1269)), 516, 4))) = v1263 - v1269 - int32(6)
	goto L284
L286:
	;
	if v620 == int32(0) {
		goto L287
	} else {
		goto L288
	}
L287:
	;
	v1288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 4)))
	v1289 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, v39, v1288, v517, v637)
	mBase = m.M
	v1290 = m.ExcPending
	if v1290 != 0 {
		goto L5
	} else {
		goto L290
	}
L288:
	;
	goto L289
L289:
	;
	F__ZN5mtr_t6commitEv(m, v39)
	mBase = m.M
	v1303 = m.ExcPending
	if v1303 != 0 {
		goto L5
	} else {
		goto L293
	}
L290:
	;
	v1291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 4)))
	v1294 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, v39, v1291, v517+int32(4), v638)
	mBase = m.M
	v1295 = m.ExcPending
	if v1295 != 0 {
		goto L5
	} else {
		goto L291
	}
L291:
	;
	v1296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 4)))
	v1300 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, v39, v1296, v517+int32(8), int32(38))
	mBase = m.M
	v1301 = m.ExcPending
	if v1301 != 0 {
		goto L5
	} else {
		goto L292
	}
L292:
	;
	goto L289
L293:
	;
	if v1282 == int32(0) {
		goto L129
	} else {
		goto L294
	}
L294:
	;
	v1310 = v1282
	goto L130
L295:
	;
	v1354 = v518
	goto L29
L296:
	;
	v1378 = F_deflateEnd(m, v36+int32(40))
	mBase = m.M
	v1379 = m.ExcPending
	if v1379 != 0 {
		goto L5
	} else {
		goto L299
	}
L297:
	;
	goto L298
L298:
	;
	if v146 == int32(0) {
		goto L300
	} else {
		goto L301
	}
L299:
	;
	goto L298
L300:
	;
	v1454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 36, 4)))
	v1488 = v1454
	goto L11
L301:
	;
	v1382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 8, 4)))
	if v1382 == int32(0) {
		goto L300
	} else {
		goto L302
	}
L302:
	;
	v1385 = v1382
	goto L303
L303:
	;
	v1418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1385)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v146, v1385)
	mBase = m.M
	v1420 = m.ExcPending
	if v1420 != 0 {
		goto L5
	} else {
		goto L305
	}
L304:
	;
	goto L300
L305:
	;
	if v1418 != 0 {
		v1385 = v1418
		goto L303
	} else {
		goto L306
	}
L306:
	;
	goto L304
L307:
	;
	m.G0 = v36 + int32(816)
	return v1488
L308:
	;
	goto L4
L309:
	;
	return int32(0)
L310:
	;
	{
		m.ExcTag = uint32(v1533)
		m.ExcVals[0] = uint64(v1534)
		m.ExcPending = 1
	}
	goto L309
}
func F__Z31fil_space_verify_crypt_checksumPKhm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 26, 4)))
	if v6 == int32(0) {
		return int32(0)
	} else {
		v11 = int32(1)
		v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 2))))
		if v12 == int32(6546) {
			v163 = v11
			return v163
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 30, 4)))
			v21 = int32(8)
			v25 = int32(base.Ui32((v15^base.I32_rotr(v15, int32(16)))&int32(-16711936))>>(uint(v21)%32)) ^ base.I32_rotr(v15, v21)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619124, 0, 4)))
			switch v27 - int32(1) {
			case 0, 2:
				if l1 != 0 {
					v39 = int32(0)
					v41 = F_my_crc32c(m, v39, l0+int32(4), int32(12))
					mBase = m.M
					v44 = F_my_crc32c(m, v39, l0+int32(24), int32(2))
					mBase = m.M
					v47 = int32(34)
					v51 = F_my_crc32c(m, v39, l0+v47, l1-v47)
					mBase = m.M
					return base.B2i32(v41^v44^v51 == v25)
				} else {
					v66 = F__Z19buf_calc_page_crc32PKh(m, l0)
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						return int32(0)
					} else {
						return base.B2i32(v66 == v25)
					}
				}
			default:
				if v15 == int32(-272716322) {
					v163 = v11
					return v163
				} else {
					if l1 != 0 {
						v83 = int32(0)
						v85 = F_my_crc32c(m, v83, l0+int32(4), int32(12))
						mBase = m.M
						v88 = F_my_crc32c(m, v83, l0+int32(24), int32(2))
						mBase = m.M
						v91 = int32(34)
						v95 = F_my_crc32c(m, v83, l0+v91, l1-v91)
						mBase = m.M
						if v85^v88^v95 == v25 {
							v163 = v11
							return v163
						} else {
							v134 = F_adler32(m, int32(0), l0+int32(4), int32(12))
							mBase = m.M
							v136 = F_adler32(m, v134, l0+int32(24), int32(2))
							mBase = m.M
							v137 = int32(34)
							v141 = F_adler32(m, v136, l0+v137, l1-v137)
							mBase = m.M
							return base.B2i32(v141 == v25)
						}
					} else {
						v145 = F__Z19buf_calc_page_crc32PKh(m, l0)
						mBase = m.M
						v146 = m.ExcPending
						if v146 != 0 {
							return int32(0)
						} else {
							if v145 == v25 {
								v163 = v11
							} else {
								v151 = F__Z14ut_fold_binaryPKhm(m, l0+int32(4), int32(22))
								mBase = m.M
								v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
								v158 = F__Z14ut_fold_binaryPKhm(m, l0+int32(38), v155-int32(46))
								mBase = m.M
								v163 = base.B2i32(v151+v158 == v25)
							}
							return v163
						}
					}
				}
			}
		}
	}
}
func F__Z31trx_start_if_not_started_xa_lowP5trx_tb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v15 int64
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v91 int32
	_ = v91
	var v94 int64
	_ = v94
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	v8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(112), 4)))))
	if base.Ui32(int32(2)) <= base.Ui32(v8) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	if v8 == int32(2) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	F__ZL13trx_start_lowP5trx_tb(m, l0, l1)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L12
	} else {
		goto L34
	}
L5:
	;
	if l1 == int32(0) {
		goto L1
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8701352), int32(2428))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L12
	} else {
		goto L33
	}
L8:
	;
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
	if v15 != int64(0) {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1592, 1))))
	if v18 != 0 {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619058, 0, 1))))
	if v20&int32(1) != 0 {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	F__ZN9trx_sys_t11register_rwEP5trx_t(m, l0)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return
L13:
	;
	v28 = base.AtomicRmwAdd32(m, int32(0), int32(27744420), int32(1))
	v34 = v28 & int32(127)
	goto L14
L14:
	;
	v40 = (v34 + int32(1)) & int32(127)
	v42 = v34 << (uint(int32(7)) % 32)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(18637568))), 16832, 4)))
	if v45 == int32(0) {
		v34 = v40
		goto L14
	} else {
		goto L16
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1528, 4))) = v49
	v91 = base.AtomicLoad32_8u(m, l0, int32(1384))
	if v91 != int32(1) {
		goto L1
	} else {
		goto L32
	}
L16:
	;
	v49 = v42 + int32(18654400)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739424, 0, 4)))
	if v51 != v45 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v70 = int32(0)
	goto L25
L18:
	;
	v54 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v49, int32(56), 4)))))
	if v54&int32(1) != 0 {
		v34 = v40
		goto L14
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40<<(uint(int32(7))%32)+int32(18637568))), 16832, 4)))
	if v61 == int32(0) {
		goto L17
	} else {
		goto L22
	}
L21:
	;
	goto L17
L22:
	;
	if v45 == v61 {
		goto L17
	} else {
		goto L23
	}
L23:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619032, 0, 4)))
	if v66 != 0 {
		v34 = v40
		goto L14
	} else {
		goto L24
	}
L24:
	;
	goto L17
L25:
	;
	v78 = base.AtomicRmwCmpxchg32(m, v49, int32(56), v70, v70+int32(2))
	v79 = base.B2i32(v78 == v70)
	if v79 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	if v79 == int32(0) {
		v34 = v40
		goto L14
	} else {
		goto L31
	}
L27:
	;
	if v78&int32(1) == int32(0) {
		v70 = v78
		goto L25
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	goto L26
L30:
	;
	goto L29
L31:
	;
	goto L15
L32:
	;
	v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 8))) = v94
	return
L33:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L34:
	;
	goto L1
}
func F__Z32btr_search_update_hash_on_insertP9btr_cur_tb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int64
	_ = v30
	var v31 int64
	_ = v31
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int64
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v197 int64
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v206 int32
	_ = v206
	var v210 int64
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v249 int32
	_ = v249
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v283 int32
	_ = v283
	var v285 int64
	_ = v285
	var v287 int64
	_ = v287
	var v290 int64
	_ = v290
	var v300 int32
	_ = v300
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v338 int32
	_ = v338
	var v340 int64
	_ = v340
	var v342 int64
	_ = v342
	var v345 int64
	_ = v345
	var v347 int32
	_ = v347
	var v350 int64
	_ = v350
	var v353 int32
	_ = v353
	var v363 int32
	_ = v363
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v388 int32
	_ = v388
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v426 int32
	_ = v426
	var v428 int64
	_ = v428
	var v430 int64
	_ = v430
	var v433 int64
	_ = v433
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v453 int32
	_ = v453
	var v455 int64
	_ = v455
	var v457 int64
	_ = v457
	var v460 int64
	_ = v460
	var v470 int32
	_ = v470
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v503 int32
	_ = v503
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v517 int32
	_ = v517
	var v525 int32
	_ = v525
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v539 int32
	_ = v539
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v550 int32
	_ = v550
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v561 int32
	_ = v561
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v605 int32
	_ = v605
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v614 int32
	_ = v614
	var v619 int32
	_ = v619
	var v621 int64
	_ = v621
	var v623 int64
	_ = v623
	var v626 int64
	_ = v626
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v661 int32
	_ = v661
	var v664 int32
	_ = v664
	var v668 int32
	_ = v668
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v694 int32
	_ = v694
	v3 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(512)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v23 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v21, int32(216), 4)))))
	if v23 == v3 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v19 + int32(512)
	return
L2:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v23 != v26 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	F__ZL31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_tPj(m, v21, int32(0), v19)
	mBase = m.M
	v694 = m.ExcPending
	if v694 != 0 {
		goto L31
	} else {
		goto L216
	}
L4:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v30 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18671496, 0, 4))))
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8)))
	v33 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v21, int32(208), 4)))))
	v34 = base.I64_rem_u_s(v31, v30)
	v39 = base.I32_wrap_i64(v34)<<(uint(int32(7))%32) + int32(18671552)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 168, 4)))
	if l1 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L200
L6:
	;
	if v66 != 0 {
		goto L172
	} else {
		goto L173
	}
L7:
	;
	v71 = v33 & int32(2147483647)
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28-int32(2))), 0, 2))))
	v75 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 42, 1))))
	if v75 < int32(0) {
		goto L22
	} else {
		goto L23
	}
L8:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v41 != int32(1) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v33 != v44 {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L11
L11:
	;
	goto L17
L14:
	;
	goto L6
L15:
	;
	v66 = v64
	goto L14
L16:
	;
	v64 = int32(10)
	goto L15
L17:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	switch v52&int32(2147483647) - int32(2147483646) {
	case 0:
		v64 = int32(6)
		goto L15
	case 1:
		goto L16
	default:
		goto L19
	}
L18:
	;
	v66 = int32(0)
	goto L14
L19:
	;
	v60 = base.AtomicRmwCmpxchg32(m, v39, int32(0), v52, v52+int32(1))
	if v60 != v52 {
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	v221 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v39, int32(80), 4)))))
	if v221 != 0 {
		goto L52
	} else {
		goto L53
	}
L22:
	;
	if v74&int32(65535) == int32(0) {
		goto L3
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v150 = int32(8)
	v158 = (v74<<(uint(v150)%32) | int32(base.Ui32(v74&int32(65280))>>(uint(v150)%32))) & int32(65535)
	if base.Ui32(v158) < base.Ui32(int32(116)) {
		goto L3
	} else {
		goto L40
	}
L25:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v85 = v83 - int32(1)
	v86 = int32(8)
	v96 = v85 & (v28 + (v74<<(uint(v86)%32)|int32(base.Ui32(v74&int32(65280))>>(uint(v86)%32)))&int32(65535))
	if base.Ui32(v96) < base.Ui32(int32(112)) {
		goto L3
	} else {
		goto L26
	}
L26:
	;
	v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+int32(40))), 0, 2))))
	v102 = int32(8)
	v108 = (v101<<(uint(v102)%32) | int32(base.Ui32(v101)>>(uint(v102)%32))) & int32(65535)
	if base.Ui32(v108) < base.Ui32(v96) {
		goto L3
	} else {
		goto L27
	}
L27:
	;
	v110 = v96 + v40
	v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(2))), 0, 2))))
	if v113 == int32(0) {
		goto L3
	} else {
		goto L28
	}
L28:
	;
	v116 = int32(8)
	v124 = v85 & (v110 + (v113<<(uint(v116)%32)|int32(base.Ui32(v113)>>(uint(v116)%32)))&int32(65535))
	if base.Ui32(v124) < base.Ui32(int32(112)) {
		goto L3
	} else {
		goto L29
	}
L29:
	;
	if base.Ui32(v108) < base.Ui32(v124) {
		goto L3
	} else {
		goto L30
	}
L30:
	;
	v128 = v40 + v124
	v129 = int32(0)
	v130 = F__ZL8rec_foldILb1EEjPKhRK12dict_index_tj(m, v110, v23, v71)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	return
L32:
	;
	v133 = base.B2i32(v124 == int32(112))
	if v133 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v136 = F__ZL8rec_foldILb1EEjPKhRK12dict_index_tj(m, v128, v23, v71)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L31
	} else {
		goto L36
	}
L34:
	;
	v138 = v3
	goto L35
L35:
	;
	if v40+int32(99) == v28 {
		v213 = v110
		v214 = v40
		v215 = v130
		v216 = v133
		v217 = v129
		v218 = v138
		v219 = v128
		goto L21
	} else {
		goto L37
	}
L36:
	;
	v138 = v136
	goto L35
L37:
	;
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28-int32(5))), 0, 1))))
	if v144&int32(16) != 0 {
		v213 = v110
		v214 = v40
		v215 = v130
		v216 = v133
		v217 = v129
		v218 = v138
		v219 = v128
		goto L21
	} else {
		goto L38
	}
L38:
	;
	v148 = F__ZL8rec_foldILb1EEjPKhRK12dict_index_tj(m, v28, v23, v71)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L31
	} else {
		goto L39
	}
L39:
	;
	v213 = v110
	v214 = v148
	v215 = v130
	v216 = v133
	v217 = int32(1)
	v218 = v138
	v219 = v128
	goto L21
L40:
	;
	v163 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+int32(40))), 0, 2))))
	v164 = int32(8)
	v168 = v163<<(uint(v164)%32) | int32(base.Ui32(v163)>>(uint(v164)%32))
	if base.Ui32(v168&int32(65535)) < base.Ui32(v158) {
		goto L3
	} else {
		goto L41
	}
L41:
	;
	v172 = v158 + v40
	v175 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172-int32(2))), 0, 2))))
	v176 = int32(8)
	v182 = (v175<<(uint(v176)%32) | int32(base.Ui32(v175)>>(uint(v176)%32))) & int32(65535)
	if base.Ui32(v182) < base.Ui32(int32(116)) {
		goto L3
	} else {
		goto L42
	}
L42:
	;
	if base.Ui32(v168&int32(65535)) < base.Ui32(v182) {
		goto L3
	} else {
		goto L43
	}
L43:
	;
	v188 = v40 + v182
	v189 = int32(0)
	v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8)))
	v191 = F__ZL8rec_foldILb0EEjPKhRK12dict_index_tj(m, v172, v190, v71)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L31
	} else {
		goto L44
	}
L44:
	;
	v194 = base.B2i32(v175 == int32(29696))
	if v194 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v197 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8)))
	v198 = F__ZL8rec_foldILb0EEjPKhRK12dict_index_tj(m, v188, v197, v71)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L31
	} else {
		goto L48
	}
L46:
	;
	v200 = v3
	goto L47
L47:
	;
	if v40+int32(101) == v28 {
		v213 = v172
		v214 = v40
		v215 = v191
		v216 = v194
		v217 = v189
		v218 = v200
		v219 = v188
		goto L21
	} else {
		goto L49
	}
L48:
	;
	v200 = v198
	goto L47
L49:
	;
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28-int32(6))), 0, 1))))
	if v206&int32(16) != 0 {
		v213 = v172
		v214 = v40
		v215 = v191
		v216 = v194
		v217 = v189
		v218 = v200
		v219 = v188
		goto L21
	} else {
		goto L50
	}
L50:
	;
	v210 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8)))
	v211 = F__ZL8rec_foldILb0EEjPKhRK12dict_index_tj(m, v28, v210, v71)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L31
	} else {
		goto L51
	}
L51:
	;
	v213 = v172
	v214 = v211
	v215 = v191
	v216 = v194
	v217 = int32(1)
	v218 = v200
	v219 = v188
	goto L21
L52:
	;
	if v217 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L53:
	;
	goto L54
L54:
	;
	v223 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(0))
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v232 = base.AtomicRmwXchg32(m, v39, int32(80), v223)
	if v232 == int32(0) {
		goto L52
	} else {
		goto L59
	}
L56:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L31
	} else {
		goto L58
	}
L57:
	;
	goto L55
L58:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L59:
	;
	F__ZN10buf_pool_t10free_blockEP11buf_block_t(m, v232)
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L31
	} else {
		goto L60
	}
L60:
	;
	goto L52
L61:
	;
	v470 = base.AtomicLoad32_8u(m, int32(18671488), int32(0))
	if v470 != 0 {
		goto L5
	} else {
		goto L170
	}
L62:
	;
	if v216 != 0 {
		goto L120
	} else {
		goto L121
	}
L63:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564432, 0, 8))) = v350
	v353 = v347
	goto L62
L64:
	;
	if int32(0) <= v33 {
		goto L67
	} else {
		goto L68
	}
L65:
	;
	goto L66
L66:
	;
	if v214 == v215 {
		goto L88
	} else {
		goto L89
	}
L67:
	;
	v353 = int32(0)
	goto L62
L68:
	;
	goto L69
L69:
	;
	goto L70
L70:
	;
	goto L76
L71:
	;
	if v263 != 0 {
		goto L80
	} else {
		goto L81
	}
L73:
	;
	goto L71
L74:
	;
	v263 = v261
	goto L73
L75:
	;
	v261 = int32(10)
	goto L74
L76:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	switch v249&int32(2147483647) - int32(2147483646) {
	case 0:
		v261 = int32(6)
		goto L74
	case 1:
		goto L75
	default:
		goto L78
	}
L77:
	;
	v263 = int32(0)
	goto L73
L78:
	;
	v257 = base.AtomicRmwCmpxchg32(m, v39, int32(0), v249, v249+int32(1))
	if v257 != v249 {
		goto L76
	} else {
		goto L79
	}
L79:
	;
	goto L77
L80:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, v39)
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L31
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	v270 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v21, int32(216), 4)))))
	if v270 == int32(0) {
		goto L61
	} else {
		goto L84
	}
L83:
	;
	goto L82
L84:
	;
	F__ZN7btr_sea9partition6insertEjPKh(m, v39, v215, v213)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L31
	} else {
		goto L85
	}
L85:
	;
	v275 = int32(1)
	v277 = int32(0)
	v278 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567300), int32(0), 4)))))
	if v278&int32(64) == v277 {
		v353 = v275
		goto L62
	} else {
		goto L86
	}
L86:
	;
	v283 = int32(27564424)
	v285 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564424, 0, 8)))
	v287 = v285 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564424, 0, 8))) = v287
	v290 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564432, 0, 8)))
	if v290 <= v285 {
		v347 = v275
		v350 = v287
		goto L63
	} else {
		goto L87
	}
L87:
	;
	v353 = v275
	goto L62
L88:
	;
	v353 = int32(0)
	goto L62
L89:
	;
	goto L90
L90:
	;
	goto L91
L91:
	;
	goto L97
L92:
	;
	if v314 != 0 {
		goto L101
	} else {
		goto L102
	}
L94:
	;
	goto L92
L95:
	;
	v314 = v312
	goto L94
L96:
	;
	v312 = int32(10)
	goto L95
L97:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	switch v300&int32(2147483647) - int32(2147483646) {
	case 0:
		v312 = int32(6)
		goto L95
	case 1:
		goto L96
	default:
		goto L99
	}
L98:
	;
	v314 = int32(0)
	goto L94
L99:
	;
	v308 = base.AtomicRmwCmpxchg32(m, v39, int32(0), v300, v300+int32(1))
	if v308 != v300 {
		goto L97
	} else {
		goto L100
	}
L100:
	;
	goto L98
L101:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, v39)
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L31
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	v321 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v21, int32(216), 4)))))
	if v321 == int32(0) {
		goto L61
	} else {
		goto L105
	}
L104:
	;
	goto L103
L105:
	;
	v325 = base.B2i32(int32(0) <= v33)
	if int32(0) <= v33 {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v326 = v214
	goto L108
L107:
	;
	v326 = v215
	goto L108
L108:
	;
	if int32(0) <= v33 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v327 = v28
	goto L111
L110:
	;
	v327 = v213
	goto L111
L111:
	;
	F__ZN7btr_sea9partition6insertEjPKh(m, v39, v326, v327)
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L31
	} else {
		goto L112
	}
L112:
	;
	v330 = int32(1)
	v332 = int32(0)
	v333 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567300), int32(0), 4)))))
	if v333&int32(64) == v332 {
		v353 = v330
		goto L62
	} else {
		goto L113
	}
L113:
	;
	v338 = int32(27564424)
	v340 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564424, 0, 8)))
	v342 = v340 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564424, 0, 8))) = v342
	v345 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564432, 0, 8)))
	if v340 < v345 {
		v353 = v330
		goto L62
	} else {
		goto L114
	}
L114:
	;
	v347 = v330
	v350 = v342
	goto L63
L115:
	;
	F__ZN7btr_sea9partition6insertEjPKh(m, v39, v215, v213)
	mBase = m.M
	v445 = m.ExcPending
	if v445 != 0 {
		goto L31
	} else {
		goto L167
	}
L116:
	;
	if v377 != 0 {
		goto L162
	} else {
		goto L163
	}
L117:
	;
	if v71 != 0 {
		goto L153
	} else {
		goto L154
	}
L118:
	;
	if v402 != 0 {
		goto L148
	} else {
		goto L149
	}
L119:
	;
	if v353 == int32(0) {
		goto L1
	} else {
		goto L147
	}
L120:
	;
	if v71 != 0 {
		goto L119
	} else {
		goto L123
	}
L121:
	;
	goto L122
L122:
	;
	if v215 == v218 {
		goto L119
	} else {
		goto L135
	}
L123:
	;
	if v353 != 0 {
		goto L115
	} else {
		goto L124
	}
L124:
	;
	goto L125
L125:
	;
	goto L131
L128:
	;
	goto L116
L129:
	;
	v377 = v375
	goto L128
L130:
	;
	v375 = int32(10)
	goto L129
L131:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	switch v363&int32(2147483647) - int32(2147483646) {
	case 0:
		v375 = int32(6)
		goto L129
	case 1:
		goto L130
	default:
		goto L133
	}
L132:
	;
	v377 = int32(0)
	goto L128
L133:
	;
	v371 = base.AtomicRmwCmpxchg32(m, v39, int32(0), v363, v363+int32(1))
	if v371 != v363 {
		goto L131
	} else {
		goto L134
	}
L134:
	;
	goto L132
L135:
	;
	if v353 != 0 {
		goto L117
	} else {
		goto L136
	}
L136:
	;
	goto L137
L137:
	;
	goto L143
L140:
	;
	goto L118
L141:
	;
	v402 = v400
	goto L140
L142:
	;
	v400 = int32(10)
	goto L141
L143:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	switch v388&int32(2147483647) - int32(2147483646) {
	case 0:
		v400 = int32(6)
		goto L141
	case 1:
		goto L142
	default:
		goto L145
	}
L144:
	;
	v402 = int32(0)
	goto L140
L145:
	;
	v396 = base.AtomicRmwCmpxchg32(m, v39, int32(0), v388, v388+int32(1))
	if v396 != v388 {
		goto L143
	} else {
		goto L146
	}
L146:
	;
	goto L144
L147:
	;
	goto L5
L148:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, v39)
	mBase = m.M
	v409 = m.ExcPending
	if v409 != 0 {
		goto L31
	} else {
		goto L151
	}
L149:
	;
	goto L150
L150:
	;
	v411 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v21, int32(216), 4)))))
	if v411 == int32(0) {
		goto L61
	} else {
		goto L152
	}
L151:
	;
	goto L150
L152:
	;
	goto L117
L153:
	;
	v415 = v218
	goto L155
L154:
	;
	v415 = v215
	goto L155
L155:
	;
	if v71 != 0 {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	v416 = v219
	goto L158
L157:
	;
	v416 = v213
	goto L158
L158:
	;
	F__ZN7btr_sea9partition6insertEjPKh(m, v39, v415, v416)
	mBase = m.M
	v418 = m.ExcPending
	if v418 != 0 {
		goto L31
	} else {
		goto L159
	}
L159:
	;
	v420 = int32(0)
	v421 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567300), int32(0), 4)))))
	if v421&int32(64) == v420 {
		goto L5
	} else {
		goto L160
	}
L160:
	;
	v426 = int32(27564424)
	v428 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564424, 0, 8)))
	v430 = v428 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564424, 0, 8))) = v430
	v433 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564432, 0, 8)))
	if v428 < v433 {
		goto L5
	} else {
		goto L161
	}
L161:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564432, 0, 8))) = v430
	goto L5
L162:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, v39)
	mBase = m.M
	v438 = m.ExcPending
	if v438 != 0 {
		goto L31
	} else {
		goto L165
	}
L163:
	;
	goto L164
L164:
	;
	v440 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v21, int32(216), 4)))))
	if v440 == int32(0) {
		goto L61
	} else {
		goto L166
	}
L165:
	;
	goto L164
L166:
	;
	goto L115
L167:
	;
	v447 = int32(0)
	v448 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567300), int32(0), 4)))))
	if v448&int32(64) == v447 {
		goto L5
	} else {
		goto L168
	}
L168:
	;
	v453 = int32(27564424)
	v455 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564424, 0, 8)))
	v457 = v455 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564424, 0, 8))) = v457
	v460 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564432, 0, 8)))
	if v455 < v460 {
		goto L5
	} else {
		goto L169
	}
L169:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564432, 0, 8))) = v457
	goto L5
L170:
	;
	F__ZN7btr_sea9partition15rollback_insertEv(m, v39)
	mBase = m.M
	v472 = m.ExcPending
	if v472 != 0 {
		goto L31
	} else {
		goto L171
	}
L171:
	;
	goto L5
L172:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, v39)
	mBase = m.M
	v474 = m.ExcPending
	if v474 != 0 {
		goto L31
	} else {
		goto L175
	}
L173:
	;
	goto L174
L174:
	;
	v476 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v21, int32(216), 4)))))
	if v476 == int32(0) {
		goto L5
	} else {
		goto L176
	}
L175:
	;
	goto L174
L176:
	;
	v481 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28-int32(2))), 0, 2))))
	v482 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 42, 1))))
	if v482 < int32(0) {
		goto L178
	} else {
		goto L179
	}
L177:
	;
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 36, 4)))
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v544 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v39, int32(32), 4)))))
	v545 = base.I32_rem_u_s(v542, v544)
	v546 = int32(2)
	v550 = base.I32_div_u_s(v545, int32(15))
	v555 = v541 + v545<<(uint(v546)%32) + v550<<(uint(v546)%32) + int32(4)
	v557 = v555 & int32(-64)
	v558 = int32(0)
	v561 = base.AtomicRmwCmpxchg32(m, v557, v558, v558, int32(-2147483648))
	if v561 != 0 {
		goto L186
	} else {
		goto L187
	}
L178:
	;
	if v481&int32(65535) == int32(0) {
		goto L5
	} else {
		goto L181
	}
L179:
	;
	goto L180
L180:
	;
	v517 = int32(8)
	v525 = (v481<<(uint(v517)%32) | int32(base.Ui32(v481&int32(65280))>>(uint(v517)%32))) & int32(65535)
	if base.Ui32(v525) < base.Ui32(int32(116)) {
		goto L5
	} else {
		goto L184
	}
L181:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v493 = int32(8)
	v503 = (v490 - int32(1)) & (v28 + (v481<<(uint(v493)%32)|int32(base.Ui32(v481&int32(65280))>>(uint(v493)%32)))&int32(65535))
	if base.Ui32(v503) < base.Ui32(int32(112)) {
		goto L5
	} else {
		goto L182
	}
L182:
	;
	v508 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+int32(40))), 0, 2))))
	v509 = int32(8)
	if base.Ui32((v508<<(uint(v509)%32)|int32(base.Ui32(v508)>>(uint(v509)%32)))&int32(65535)) < base.Ui32(v503) {
		goto L5
	} else {
		goto L183
	}
L183:
	;
	v539 = v503
	goto L177
L184:
	;
	v530 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+int32(40))), 0, 2))))
	v531 = int32(8)
	if base.Ui32((v530<<(uint(v531)%32)|int32(base.Ui32(v530)>>(uint(v531)%32)))&int32(65535)) < base.Ui32(v525) {
		goto L5
	} else {
		goto L185
	}
L185:
	;
	v539 = v525
	goto L177
L186:
	;
	F__ZN15page_hash_latch15write_lock_waitEv(m, v557)
	mBase = m.M
	v563 = m.ExcPending
	if v563 != 0 {
		goto L31
	} else {
		goto L189
	}
L187:
	;
	goto L188
L188:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 0, 4)))
	if v564 != 0 {
		goto L191
	} else {
		goto L192
	}
L189:
	;
	goto L188
L190:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566+int32(8))), 0, 4))) = v40 + v539
	v610 = int32(0)
	v611 = base.AtomicRmwSub32(m, v557, v610, int32(-2147483648))
	v614 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567300), int32(0), 4)))))
	if v614&int32(512) == v610 {
		goto L5
	} else {
		goto L198
	}
L191:
	;
	v566 = v564
	goto L194
L192:
	;
	goto L193
L193:
	;
	v605 = base.AtomicRmwSub32(m, v557, int32(0), int32(-2147483648))
	goto L5
L194:
	;
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566+int32(8))), 0, 4)))
	if v584 == v28 {
		goto L190
	} else {
		goto L196
	}
L195:
	;
	goto L193
L196:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 4, 4)))
	if v586 != 0 {
		v566 = v586
		goto L194
	} else {
		goto L197
	}
L197:
	;
	goto L195
L198:
	;
	v619 = int32(27564712)
	v621 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564712, 0, 8)))
	v623 = v621 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564712, 0, 8))) = v623
	v626 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564720, 0, 8)))
	if v621 < v626 {
		goto L5
	} else {
		goto L199
	}
L199:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564720, 0, 8))) = v623
	goto L5
L200:
	;
	goto L204
L203:
	;
	goto L1
L204:
	;
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v657 = int32(1)
	v661 = v656 & int32(2147483647)
	if v661 != v657 {
		goto L206
	} else {
		goto L207
	}
L205:
	;
	if v668 != 0 {
		goto L213
	} else {
		goto L214
	}
L206:
	;
	v664 = v656 - v657
	goto L208
L207:
	;
	v664 = int32(0)
	goto L208
L208:
	;
	if v661 != int32(2147483647) {
		goto L209
	} else {
		goto L210
	}
L209:
	;
	v668 = v664
	goto L211
L210:
	;
	v668 = int32(0)
	goto L211
L211:
	;
	v670 = base.AtomicRmwCmpxchg32(m, v39, int32(0), v656, v668)
	if v670 != v656 {
		goto L204
	} else {
		goto L212
	}
L212:
	;
	goto L205
L213:
	;
	goto L203
L214:
	;
	v672 = int32(0)
	if base.B2i32(v655 == v672)&base.B2i32(v672 <= v656) != 0 {
		goto L213
	} else {
		goto L215
	}
L215:
	;
	F___wasilibc_futex_wake_wasix(m, v39, v661)
	mBase = m.M
	goto L213
L216:
	;
	goto L1
}
func F__Z32mysqld_show_create_db_get_fieldsP3THDP4ListI4ItemE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v14 = F_alloc_root(m, v12, int32(84))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		m.ExcPending = 0
		m.G0 = v10
		F__ZSt9terminatev(m)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v14 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8627145)
			v24 = int32(8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v24
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483000, 0, 4)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(0)
			v34 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v14, l0, v10, v10+v24, int32(18482912), int32(6))
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4))) = v27 << (uint(int32(6)) % 32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = int32(16282788)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = int32(16281908)
				v46 = F_alloc_root(m, v12, int32(8))
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v46 == int32(0) {
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4))) = v14
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = int32(18584248)
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = v46
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v65
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v67 + int32(1)
					}
					v72 = F_alloc_root(m, v12, int32(84))
					mBase = m.M
					v73 = m.ExcPending
					if v73 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v79 = m.ExcPending
						if v79 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v72 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = int32(15)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8627138)
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483000, 0, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(0)
							v92 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v72, l0, v10, v10+int32(8), int32(18482912), int32(6))
							mBase = m.M
							v93 = m.ExcPending
							if v93 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4))) = v85 << (uint(int32(10)) % 32)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 80, 4))) = int32(16282788)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = int32(16281908)
								v104 = F_alloc_root(m, v12, int32(8))
								mBase = m.M
								v105 = m.ExcPending
								if v105 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v111 = m.ExcPending
									if v111 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v104 == int32(0) {
										v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4))) = int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4))) = v72
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4))) = int32(18584248)
										v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = v104
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v123
										v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v125 + int32(1)
									}
									m.G0 = v10 + int32(16)
									return
								}
							}
						} else {
							v104 = F_alloc_root(m, v12, int32(8))
							mBase = m.M
							v105 = m.ExcPending
							if v105 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v111 = m.ExcPending
								if v111 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v104 == int32(0) {
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4))) = int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4))) = v72
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4))) = int32(18584248)
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = v104
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v123
									v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v125 + int32(1)
								}
								m.G0 = v10 + int32(16)
								return
							}
						}
					}
				}
			}
		} else {
			v46 = F_alloc_root(m, v12, int32(8))
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v53 = m.ExcPending
				if v53 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v46 == int32(0) {
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4))) = v14
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = int32(18584248)
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = v46
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v65
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v67 + int32(1)
				}
				v72 = F_alloc_root(m, v12, int32(84))
				mBase = m.M
				v73 = m.ExcPending
				if v73 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v79 = m.ExcPending
					if v79 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v72 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = int32(15)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8627138)
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483000, 0, 4)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(0)
						v92 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v72, l0, v10, v10+int32(8), int32(18482912), int32(6))
						mBase = m.M
						v93 = m.ExcPending
						if v93 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4))) = v85 << (uint(int32(10)) % 32)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 80, 4))) = int32(16282788)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = int32(16281908)
							v104 = F_alloc_root(m, v12, int32(8))
							mBase = m.M
							v105 = m.ExcPending
							if v105 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v111 = m.ExcPending
								if v111 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v104 == int32(0) {
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4))) = int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4))) = v72
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4))) = int32(18584248)
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = v104
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v123
									v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v125 + int32(1)
								}
								m.G0 = v10 + int32(16)
								return
							}
						}
					} else {
						v104 = F_alloc_root(m, v12, int32(8))
						mBase = m.M
						v105 = m.ExcPending
						if v105 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v111 = m.ExcPending
							if v111 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v104 == int32(0) {
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4))) = int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4))) = v72
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4))) = int32(18584248)
								v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = v104
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v123
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v125 + int32(1)
							}
							m.G0 = v10 + int32(16)
							return
						}
					}
				}
			}
		}
	}
}
func F__Z32trx_undo_update_rec_get_sys_colsPKhPyS1_Ph(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v6)
	v8 = int32(1)
	v10 = l0 + v8
	v11 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if int32(0) <= v11 {
		v70 = v8
		v71 = v11 & int32(255)
	} else {
		if base.Ui32(v11) <= base.Ui32(int32(-65)) {
			v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))))
			v20 = int32(8)
			v70 = int32(2)
			v71 = (v19<<(uint(v20)%32) | int32(base.Ui32(v19)>>(uint(v20)%32))) & int32(16383)
		} else {
			if base.Ui32(v11) <= base.Ui32(int32(-33)) {
				v29 = int32(3)
				v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v29)), 0, 1))))
				v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 2))))
				v70 = v29
				v71 = v32 | (v33<<(uint(int32(16))%32)|v33)&int32(2096896)
			} else {
				if base.Ui32(v11) <= base.Ui32(int32(-17)) {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
					v45 = v43 & int32(-241)
					v51 = int32(8)
					v70 = int32(4)
					v71 = int32(base.Ui32((v43^base.I32_rotr(v45, int32(16)))&int32(-16711936))>>(uint(v51)%32)) ^ base.I32_rotr(v45, v51)
				} else {
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 4)))
					v63 = int32(8)
					v70 = int32(5)
					v71 = int32(base.Ui32((v57^base.I32_rotr(v57, int32(16)))&int32(-16711936))>>(uint(v63)%32)) ^ base.I32_rotr(v57, v63)
				}
			}
		}
	}
	v75 = v70 + v10
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v82 = int32(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = base.I64_extend_i32_u(v71)<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v76^base.I32_rotr(v76, int32(16)))&int32(-16711936))>>(uint(v82)%32))^base.I32_rotr(v76, v82))
	v91 = v75 + int32(4)
	v92 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 1))))
	if int32(0) <= v92 {
		v150 = v92 & int32(255)
		v152 = int32(1)
	} else {
		if base.Ui32(v92) <= base.Ui32(int32(-65)) {
			v100 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 2))))
			v101 = int32(8)
			v150 = (v100<<(uint(v101)%32) | int32(base.Ui32(v100)>>(uint(v101)%32))) & int32(16383)
			v152 = int32(2)
		} else {
			if base.Ui32(v92) <= base.Ui32(int32(-33)) {
				v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+int32(6))), 0, 1))))
				v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 2))))
				v150 = v113 | (v114<<(uint(int32(16))%32)|v114)&int32(2096896)
				v152 = int32(3)
			} else {
				if base.Ui32(v92) <= base.Ui32(int32(-17)) {
					v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
					v126 = v124 & int32(-241)
					v132 = int32(8)
					v150 = int32(base.Ui32((v124^base.I32_rotr(v126, int32(16)))&int32(-16711936))>>(uint(v132)%32)) ^ base.I32_rotr(v126, v132)
					v152 = int32(4)
				} else {
					v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 5, 4)))
					v144 = int32(8)
					v150 = int32(base.Ui32((v138^base.I32_rotr(v138, int32(16)))&int32(-16711936))>>(uint(v144)%32)) ^ base.I32_rotr(v138, v144)
					v152 = int32(5)
				}
			}
		}
	}
	v156 = v91 + v152
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	v163 = int32(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = base.I64_extend_i32_u(v150)<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v157^base.I32_rotr(v157, int32(16)))&int32(-16711936))>>(uint(v163)%32))^base.I32_rotr(v157, v163))
	return v156 + int32(4)
}
func F__Z33generate_partition_syntax_for_frmP3THDP14partition_infoPjP14HA_CREATE_INFOP10Alter_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int64
	_ = v23
	var v26 int64
	_ = v26
	var v38 int64
	_ = v38
	v9 = m.G0
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v10<<(uint(int64(26))%64)&int64(34359738368) | v10&int64(-4296016399)
	v20 = F__Z25generate_partition_syntaxP3THDP14partition_infoPjbP14HA_CREATE_INFOP10Alter_info(m, l0, l1, l2, int32(1), l3, l4)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		v22 = int32(m.ExcTag)
		v23 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v9
		v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
		if v26&int64(34359738880) != int64(0) {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v26 & int64(-34359738881)
		} else {
		}
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v10
		{
			m.ExcTag = uint32(v22)
			m.ExcVals[0] = uint64(v23)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
		if v38&int64(34359738880) != int64(0) {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v38 & int64(-34359738881)
		} else {
		}
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v10
		return v20
	}
}
func F__Z34lock_rec_restore_from_page_infimumRK11buf_block_tPKh9page_id_t(m *base.Module, l0 int32, l1 int32, l2 int64) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int64
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int64
	_ = v45
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v16 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(42))), 0, 1))))
	if v4 <= v16 {
		v19 = int32(-5)
	} else {
		v19 = int32(-4)
	}
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v19)), 0, 2))))
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v26 = F__ZN14LockMultiGuardC2ERN10lock_sys_t10hash_tableE9page_id_tS3_(m, v9+int32(8), int32(27585512), v25, l2)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		v43 = v4
		v44 = int32(m.ExcTag)
		v45 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v9
		F__ZN14LockMultiGuardD2Ev(m, v43)
		mBase = m.M
		v49 = m.ExcPending
		if v49 != 0 {
		} else {
			{
				m.ExcTag = uint32(v44)
				m.ExcVals[0] = uint64(v45)
				m.ExcPending = 1
			}
		}
		return
	} else {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
		v31 = int32(8)
		F__ZL13lock_rec_moveR11hash_cell_tRK11buf_block_t9page_id_tRKS_S4_mm(m, v28, l0, v25, v30, l2, int32(base.Ui32((v21<<(uint(v31)%32)|int32(base.Ui32(v21)>>(uint(v31)%32)))&int32(65528))>>(uint(int32(3))%32)), int32(0))
		mBase = m.M
		v42 = m.ExcPending
		if v42 != 0 {
			v43 = v26
			v44 = int32(m.ExcTag)
			v45 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v9
			F__ZN14LockMultiGuardD2Ev(m, v43)
			mBase = m.M
			v49 = m.ExcPending
			if v49 != 0 {
			} else {
				{
					m.ExcTag = uint32(v44)
					m.ExcVals[0] = uint64(v45)
					m.ExcPending = 1
				}
			}
			return
		} else {
			F__ZN14LockMultiGuardD2Ev(m, v26)
			mBase = m.M
			v52 = m.ExcPending
			if v52 != 0 {
				return
			} else {
				m.G0 = v9 + int32(16)
				return
			}
		}
	}
}
func F__Z34lock_sec_rec_modify_check_and_lockmP11buf_block_tPKhP12dict_index_tP9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int64
	_ = v48
	var v49 int64
	_ = v49
	var v51 int64
	_ = v51
	var v53 int64
	_ = v53
	var v56 int64
	_ = v56
	var v58 int64
	_ = v58
	var v60 int64
	_ = v60
	var v62 int64
	_ = v62
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	if l0&int32(2) != 0 {
		v96 = int32(0)
		return v96
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(168))), 0, 4)))
		v20 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(42))), 0, 1))))
		if int32(0) <= v20 {
			v23 = int32(-5)
		} else {
			v23 = int32(-4)
		}
		v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v23)), 0, 2))))
		v26 = int32(8)
		v35 = F__ZL13lock_rec_lockbjPK11buf_block_tmP12dict_index_tP9que_thr_t(m, int32(1), int32(1027), l1, int32(base.Ui32((v25<<(uint(v26)%32)|int32(base.Ui32(v25)>>(uint(v26)%32)))&int32(65528))>>(uint(int32(3))%32)), l3, l4)
		mBase = m.M
		v38 = m.ExcPending
		if v38 != 0 {
			return int32(0)
		} else {
			switch v35 {
			case 0, 9:
				v39 = int32(0)
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
				if v43 != 0 {
					v44 = l1 + int32(172)
				} else {
					v44 = v39
				}
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(168))), 0, 4)))
				v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 56, 8)))
				v49 = int64(56)
				v51 = int64(65280)
				v53 = int64(40)
				v56 = int64(16711680)
				v58 = int64(24)
				v60 = int64(4278190080)
				v62 = int64(8)
				v84 = int32(40)
				v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v84)), 0, 4)))
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v84)), 0, 4)))
				v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 72, 8)))
				if base.Ui64(v90) <= base.Ui64(v48<<(uint(v49)%64)|v48&v51<<(uint(v53)%64)|(v48&v56<<(uint(v58)%64)|v48&v60<<(uint(v62)%64))|(int64(base.Ui64(v48)>>(uint(v62)%64))&v60|int64(base.Ui64(v48)>>(uint(v58)%64))&v56|(int64(base.Ui64(v48)>>(uint(v53)%64))&v51|int64(base.Ui64(v48)>>(uint(v49)%64))))) {
					v96 = v39
					return v96
				} else {
					F__Z19page_set_max_trx_idP11buf_block_tP14page_zip_des_tyP5mtr_t(m, l1, v44, v90, l5)
					mBase = m.M
					v93 = m.ExcPending
					if v93 != 0 {
						return int32(0)
					} else {
						v96 = v39
						return v96
					}
				}
			default:
				v96 = v35
				return v96
			}
		}
	}
}
func F__Z34os_aio_wait_until_no_pending_readsb(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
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
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v78 int32
	_ = v78
	v2 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616680, 0, 4)))
	goto L2
L1:
	;
	m.G0 = v7 + int32(16)
	return
L2:
	;
	if l0 == int32(0) {
		v21 = v10
		v22 = v2
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L1
L4:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L23
	} else {
		goto L24
	}
L5:
	;
	v23 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 1))) = uint8(v23)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v21
	F__ZNSt3__25mutex4lockEv(m, v21)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L4
	} else {
		goto L9
	}
L6:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 4)))
	if v13 == int32(0) {
		v21 = v10
		v22 = v2
		goto L5
	} else {
		goto L7
	}
L7:
	;
	F_tpool_wait_begin(m)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616680, 0, 4)))
	v21 = v19
	v22 = int32(1)
	goto L5
L9:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4))) = v28 + int32(1)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 100, 4)))
	if v32 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	if v22 == int32(0) {
		goto L1
	} else {
		goto L21
	}
L11:
	;
	F__ZNSt3__25mutex6unlockEv(m, v56)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L4
	} else {
		goto L20
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4))) = v28
	v56 = v21
	goto L11
L13:
	;
	goto L14
L14:
	;
	goto L15
L15:
	;
	F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE(m, v21+int32(24), v7+int32(8))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L4
	} else {
		goto L17
	}
L16:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4)))
	v48 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4))) = v47 - v48
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 1))))
	if v51 != v48 {
		goto L10
	} else {
		goto L19
	}
L17:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 100, 4)))
	if v46 != 0 {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	v56 = v54
	goto L11
L20:
	;
	goto L10
L21:
	;
	F_tpool_wait_end(m)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L4
	} else {
		goto L22
	}
L22:
	;
	goto L3
L23:
	;
	return
L24:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z34page_zip_write_trx_id_and_roll_ptrP11buf_block_tPhPKtmyyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int64
	_ = v65
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v150 int32
	_ = v150
	var v159 int32
	_ = v159
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
	var v180 int32
	_ = v180
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v203 int32
	_ = v203
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v273 int64
	_ = v273
	var v276 int64
	_ = v276
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v315 int32
	_ = v315
	var v319 int64
	_ = v319
	var v320 int32
	_ = v320
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v353 int64
	_ = v353
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v369 int64
	_ = v369
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v383 int32
	_ = v383
	var v388 int32
	_ = v388
	var v396 int64
	_ = v396
	var v398 int64
	_ = v398
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v406 int32
	_ = v406
	v8 = int32(0)
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(4))), 0, 2))))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(42))), 0, 2))))
	v28 = base.AtomicLoad32_16u(m, l0, int32(178))
	v30 = v28 & int32(7)
	if v30 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v33 = int32(512) << (uint(v30) % 32)
	goto L3
L2:
	;
	v33 = v8
	goto L3
L3:
	;
	v43 = int32(8)
	v47 = v21<<(uint(v43)%32) | int32(base.Ui32(v21)>>(uint(v43)%32))
	v54 = v22 + (v33 - (v25<<(uint(int32(9))%32)|int32(base.Ui32(v25)>>(uint(int32(7))%32)))&int32(65534)) + int32(base.Ui32(v47&int32(65528))>>(uint(int32(3))%32))*int32(-13)
	if l3 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v58 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+l3<<(uint(int32(1))%32))), 4, 2))))
	v61 = v58 & int32(16383)
	goto L6
L5:
	;
	v61 = v8
	goto L6
L6:
	;
	v63 = v54 + int32(17)
	v64 = l1 + v61
	v65 = int64(32)
	v67 = base.I32_wrap_i64(int64(base.Ui64(l5) >> (uint(v65) % 64)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 1))) = uint8(v67)
	v71 = base.I32_wrap_i64(int64(base.Ui64(l5) >> (uint(int64(40)) % 64)))
	v72 = int32(8)
	v74 = int32(65280)
	v78 = v71<<(uint(v72)%32) | int32(base.Ui32(v71&v74)>>(uint(v72)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 6, 2))) = uint16(v78)
	v82 = base.I32_wrap_i64(int64(base.Ui64(l4) >> (uint(v65) % 64)))
	v89 = v82<<(uint(v72)%32) | int32(base.Ui32(v82&v74)>>(uint(v72)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))) = uint16(v89)
	v91 = base.I32_wrap_i64(l5)
	v92 = int32(16)
	v95 = int32(-16711936)
	v100 = base.I32_rotr(v91, v72)
	v101 = int32(base.Ui32((v91^base.I32_rotr(v91, v92))&v95)>>(uint(v72)%32)) ^ v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 9, 4))) = v101
	v103 = base.I32_wrap_i64(l4)
	v112 = base.I32_rotr(v103, v72)
	v113 = int32(base.Ui32((v103^base.I32_rotr(v103, v92))&v95)>>(uint(v72)%32)) ^ v112
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 2, 4))) = v113
	v115 = int32(13)
	if base.Ui32(v47&int32(65535)) < base.Ui32(int32(24)) {
		v229 = v63
		v231 = v64
		v232 = v115
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v396 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 5, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 5, 8))) = v396
	v398 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 8))) = v398
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v401 = v63 - v400
	v402 = int32(13)
	F__ZN5mtr_t7memmoveERK11buf_block_tmmm(m, l6, l0, v401, v401+v402, v402)
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L27
	} else {
		goto L68
	}
L8:
	;
	v237 = int32(0)
	goto L30
L9:
	;
	v123 = v54 + int32(30)
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))))
	if v124 != v89&int32(255) {
		v229 = v63
		v231 = v64
		v232 = v115
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(31))), 0, 1))))
	if v130 != v82&int32(255) {
		v229 = v63
		v231 = v64
		v232 = v115
		goto L8
	} else {
		goto L11
	}
L11:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(32))), 0, 1))))
	if v136 != v113&int32(255) {
		v229 = v63
		v231 = v64
		v232 = v115
		goto L8
	} else {
		goto L12
	}
L12:
	;
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(33))), 0, 1))))
	if v142 != int32(base.Ui32(v113)>>(uint(int32(8))%32))&int32(255) {
		v229 = v63
		v231 = v64
		v232 = v115
		goto L8
	} else {
		goto L13
	}
L13:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(34))), 0, 1))))
	if v150 != int32(base.Ui32(v113)>>(uint(int32(16))%32))&int32(255) {
		v229 = v63
		v231 = v64
		v232 = v115
		goto L8
	} else {
		goto L14
	}
L14:
	;
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(35))), 0, 1))))
	if v159 != int32(base.Ui32(v112)>>(uint(int32(24))%32)) {
		v216 = int32(5)
		goto L15
	} else {
		goto L16
	}
L15:
	;
	if v216 != 0 {
		goto L24
	} else {
		goto L25
	}
L16:
	;
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(36))), 0, 1))))
	if v166 != v78&int32(255) {
		v216 = int32(6)
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(37))), 0, 1))))
	if v173 != v71&int32(255) {
		v216 = int32(7)
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(38))), 0, 1))))
	if v180 != v67&int32(255) {
		v216 = int32(8)
		goto L15
	} else {
		goto L19
	}
L19:
	;
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(39))), 0, 1))))
	if v187 != v101&int32(255) {
		v216 = int32(9)
		goto L15
	} else {
		goto L20
	}
L20:
	;
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(40))), 0, 1))))
	if v194 != int32(base.Ui32(v101)>>(uint(int32(8))%32))&int32(255) {
		v216 = int32(10)
		goto L15
	} else {
		goto L21
	}
L21:
	;
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(41))), 0, 1))))
	if v203 != int32(base.Ui32(v101)>>(uint(int32(16))%32))&int32(255) {
		v216 = int32(11)
		goto L15
	} else {
		goto L22
	}
L22:
	;
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(42))), 0, 1))))
	if v211 == int32(base.Ui32(v100)>>(uint(int32(24))%32)) {
		goto L7
	} else {
		goto L23
	}
L23:
	;
	v216 = int32(12)
	goto L15
L24:
	;
	base.MemoryCopy(m, v63, v123, v216)
	goto L26
L25:
	;
	goto L26
L26:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v219 = v63 - v218
	F__ZN5mtr_t7memmoveERK11buf_block_tmmm(m, l6, l0, v219, v219+int32(13), v216)
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	return
L28:
	;
	v229 = v216 + v63
	v231 = v216 + v64
	v232 = int32(13) - v216
	goto L8
L29:
	;
	return
L30:
	;
	v254 = v237 + v229
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 1))))
	v256 = v237 + v231
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
	if v255 == v257 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v262 = v232 - v237
	v263 = int32(0)
	v264 = base.B2i32(v262 == v263)
	if v264 == v263 {
		goto L36
	} else {
		goto L37
	}
L32:
	;
	v260 = v237 + int32(1)
	if v232 != v260 {
		v237 = v260
		goto L30
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	goto L31
L35:
	;
	goto L29
L36:
	;
	base.MemoryCopy(m, v254, v256, v262)
	goto L38
L37:
	;
	goto L38
L38:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v273 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v273) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v347 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 6, 1))))
	if v347&int32(1) != 0 {
		goto L57
	} else {
		goto L58
	}
L40:
	;
	v276 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v276))
	goto L39
L41:
	;
	goto L42
L42:
	;
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 6, 1))))
	v281 = v279 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 6, 1))) = uint8(v281)
	if v279&int32(3) == int32(1) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	goto L39
L44:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 24, 4)))
	if v287 == int32(0) {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 20, 4)))
	v295 = v292
	v296 = v287 << (uint(int32(3)) % 32)
	goto L46
L46:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 4)))
	if v299 != l0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	goto L43
L48:
	;
	v331 = int32(8)
	v334 = v296 - v331
	if v334 != 0 {
		v295 = v295 + v331
		v296 = v334
		goto L46
	} else {
		goto L56
	}
L49:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295+int32(4))), 0, 4)))
	if v303&int32(6) == int32(0) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	if v303&int32(16) != 0 {
		goto L43
	} else {
		goto L51
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295+int32(4))), 0, 4))) = v303 | int32(16)
	v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 6, 1))))
	if v315&int32(8) != 0 {
		goto L43
	} else {
		goto L52
	}
L52:
	;
	v319 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 6, 1))))
	if base.Ui64(v319) < base.Ui64(int64(2)) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v327 = int32(8)
	goto L55
L54:
	;
	v327 = int32(0)
	goto L55
L55:
	;
	v328 = v320&int32(247) | v327
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 6, 1))) = uint8(v328)
	goto L39
L56:
	;
	goto L47
L57:
	;
	v388 = v229 + v232 - v268
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 2))) = uint16(v388)
	goto L29
L58:
	;
	v350 = v254 - v268
	if base.Ui32(v262) <= base.Ui32(int32(490)) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v357 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l6, v353, l0, v262, int32(1), v350&int32(65535))
	mBase = m.M
	v358 = m.ExcPending
	if v358 != 0 {
		goto L27
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v369 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v373 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l6, v369, l0, v262, int32(0), v350&int32(65535))
	mBase = m.M
	v374 = m.ExcPending
	if v374 != 0 {
		goto L27
	} else {
		goto L66
	}
L62:
	;
	if v264 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	base.MemoryCopy(m, v357, v254, v262)
	goto L65
L64:
	;
	goto L65
L65:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 516, 4))) = v232 + (v357 - v362) - v237 - int32(8)
	goto L57
L66:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 516, 4))) = v373 - v375 - int32(8)
	F__ZN9mtr_buf_t4pushEPKhj(m, l6+int32(160), v254, v262)
	mBase = m.M
	v383 = m.ExcPending
	if v383 != 0 {
		goto L27
	} else {
		goto L67
	}
L67:
	;
	goto L57
L68:
	;
	return
}
func F__Z34row_vers_build_for_consistent_readPKhP5mtr_tP12dict_index_tPPtP8ReadViewPP16mem_block_info_tSA_PPhPP8dtuple_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v85 int32
	_ = v85
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v169 int32
	_ = v169
	var v181 int64
	_ = v181
	var v182 int64
	_ = v182
	var v184 int64
	_ = v184
	var v186 int64
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v221 int64
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v229 int64
	_ = v229
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v367 int32
	_ = v367
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v409, v409__h uint64
	_, _ = v409, v409__h
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v419, v419__h uint64
	_, _ = v419, v419__h
	var v425 int32
	_ = v425
	var v440 int32
	_ = v440
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v458, v458__h uint64
	_, _ = v458, v458__h
	var v483 int32
	_ = v483
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v522, v522__h uint64
	_, _ = v522, v522__h
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v532, v532__h uint64
	_, _ = v532, v532__h
	var v538 int32
	_ = v538
	var v553 int32
	_ = v553
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v571, v571__h uint64
	_, _ = v571, v571__h
	var v595 int32
	_ = v595
	var v598 int32
	_ = v598
	var v604 int32
	_ = v604
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v624 int32
	_ = v624
	var v627 int32
	_ = v627
	var v631 int32
	_ = v631
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v651 int32
	_ = v651
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v663 int32
	_ = v663
	var v669 int32
	_ = v669
	var v672 int32
	_ = v672
	var v676 int32
	_ = v676
	var v681 int32
	_ = v681
	var v687 int64
	_ = v687
	var v707 int32
	_ = v707
	var v710 int32
	_ = v710
	var v720 int32
	_ = v720
	var v731 int32
	_ = v731
	var v733 int32
	_ = v733
	v21 = m.G0
	v23 = v21 - int32(16)
	m.G0 = v23
	v27 = l0
	v39 = int32(0)
	goto L2
L1:
	;
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
	if v710 != 0 {
		goto L101
	} else {
		goto L102
	}
L2:
	;
	v47 = int32(0)
	v50 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v47, int32(1024), v47)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v707 = int32(37)
	goto L1
L4:
	;
	return int32(0)
L5:
	;
	if v50 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4))) = v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4))) = v50
	goto L8
L7:
	;
	goto L8
L8:
	;
	if l8 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = int32(0)
	goto L11
L10:
	;
	goto L11
L11:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v67 = int32(0)
	v69 = F__Z27trx_undo_prev_version_buildPKhP12dict_index_tPtP16mem_block_info_tPPhP5mtr_tmS5_PP8dtuple_t(m, v27, l2, v64, v50, v23+int32(12), l1, v67, v67, l8)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L4
	} else {
		goto L12
	}
L12:
	;
	if v39 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	if v119 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L14:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
	if v73 == int32(0) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v85 = v73
	goto L16
L16:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v39, v85)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L4
	} else {
		goto L18
	}
L17:
	;
	goto L13
L18:
	;
	if v96 != 0 {
		v85 = v96
		goto L16
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = int32(0)
	v707 = v69
	goto L1
L21:
	;
	goto L22
L22:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v131 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v119, l2, v124, int32(base.Ui32(v125)>>(uint(int32(20))%32))&int32(1023), int32(-1), l5)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L4
	} else {
		goto L23
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v131
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v138 = int32(base.Ui32(v134)>>(uint(int32(14))%32)) & int32(4095)
	if v138 != 0 {
		v153 = v138
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	v155 = v154 + v153
	v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 2))))
	v157 = int32(8)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+int32(2))), 0, 4)))
	v181 = base.I64_extend_i32_u(v156<<(uint(v157)%32)|int32(base.Ui32(v156)>>(uint(v157)%32)))&int64(65535)<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v169^base.I32_rotr(v169, int32(16)))&int32(-16711936))>>(uint(v157)%32))^base.I32_rotr(v169, v157))
	v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 72, 8)))
	if v181 == v182 {
		goto L30
	} else {
		goto L31
	}
L25:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(28))), 0, 4)))
	v143 = int32(base.Ui32(v139)>>(uint(int32(10))%32)) & int32(1023)
	if v143 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v153 = int32(0)
	goto L24
L27:
	;
	goto L28
L28:
	;
	v150 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v143<<(uint(int32(1))%32))), 4, 2))))
	v153 = v150 & int32(16383)
	goto L24
L29:
	;
	v687 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(18637568), int32(0), 8)))))
	if base.Ui64(v181) < base.Ui64(v687) {
		v27 = v154
		v39 = v50
		goto L2
	} else {
		goto L100
	}
L30:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251+int32(24))), 0, 4)))
	v255 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 4, 2))))
	v260 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 2, 2))))
	v264 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+int32(4)+v260<<(uint(int32(1))%32))), 0, 2))))
	v267 = v255&int32(8191) + v264&int32(16383)
	v271 = (v267 + int32(7)) & int32(65528)
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251+int32(36))), 0, 4)))
	v275 = v271 + v274
	if base.Ui32(v254) < base.Ui32(v275) {
		goto L47
	} else {
		goto L48
	}
L31:
	;
	v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	if base.Ui64(v184) <= base.Ui64(v181) {
		goto L29
	} else {
		goto L32
	}
L32:
	;
	v186 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 8)))
	if base.Ui64(v181) < base.Ui64(v186) {
		goto L30
	} else {
		goto L33
	}
L33:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	if v188 == v189 {
		goto L30
	} else {
		goto L34
	}
L34:
	;
	v203 = v188
	v204 = (v189 - v188) >> (uint(int32(3)) % 32)
	goto L35
L35:
	;
	v215 = int32(base.Ui32(v204) >> (uint(int32(1)) % 32))
	v218 = v203 + v215<<(uint(int32(3))%32)
	v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 8)))
	v222 = base.B2i32(base.Ui64(v221) < base.Ui64(v181))
	if base.Ui64(v221) < base.Ui64(v181) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	if v223 == v189 {
		goto L30
	} else {
		goto L44
	}
L37:
	;
	v223 = v218 + int32(8)
	goto L39
L38:
	;
	v223 = v203
	goto L39
L39:
	;
	if base.Ui64(v221) < base.Ui64(v181) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v227 = v204 + (v215 ^ int32(-1))
	goto L42
L41:
	;
	v227 = v215
	goto L42
L42:
	;
	if v227 != 0 {
		v203 = v223
		v204 = v227
		goto L35
	} else {
		goto L43
	}
L43:
	;
	goto L36
L44:
	;
	v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 8)))
	if base.Ui64(v229) <= base.Ui64(v181) {
		v27 = v154
		v39 = v50
		goto L2
	} else {
		goto L45
	}
L45:
	;
	goto L30
L46:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v299 = v297 + int32(4)
	v300 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 2, 2))))
	v304 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+v300<<(uint(int32(1))%32))), 0, 2))))
	v307 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 2))))
	v309 = v307 & int32(8191)
	v310 = v304&int32(16383) + v309
	if v310 != 0 {
		goto L52
	} else {
		goto L53
	}
L47:
	;
	v278 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l6, v267)
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L4
	} else {
		goto L50
	}
L48:
	;
	v286 = v251
	v287 = v274
	v288 = v275
	goto L49
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286+int32(36))), 0, 4))) = v288
	v296 = v286 + v287
	goto L46
L50:
	;
	if v278 == int32(0) {
		v296 = int32(0)
		goto L46
	} else {
		goto L51
	}
L51:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278+int32(36))), 0, 4)))
	v286 = v278
	v287 = v284
	v288 = v284 + v271
	goto L49
L52:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	base.MemoryCopy(m, v296, v311-v309, v310)
	goto L54
L53:
	;
	goto L54
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v296 + v309
	if l8 == int32(0) {
		v707 = v69
		goto L1
	} else {
		goto L55
	}
L55:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4)))
	if v318 == int32(0) {
		v707 = v69
		goto L1
	} else {
		goto L56
	}
L56:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+int32(24))), 0, 4)))
	v325 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 6, 2))))
	v326 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 2, 2))))
	v328 = int32(20)
	v329 = (v325 + v326) * v328
	v333 = (v329 + v328) & int32(8388600)
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+int32(36))), 0, 4)))
	v337 = v333 + v336
	if base.Ui32(v324) < base.Ui32(v337) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v341 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l6, v329+int32(16))
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L4
	} else {
		goto L60
	}
L58:
	;
	v347 = v337
	v348 = v321
	v349 = v336
	goto L59
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348+int32(36))), 0, 4))) = v347
	v353 = v348 + v349
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 6, 2))) = uint16(v325)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 2, 2))) = uint16(v326)
	v356 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 1))) = uint8(v356)
	v360 = v353 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 8, 4))) = v360
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 4, 2))) = uint16(v326)
	if v325 != 0 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341+int32(36))), 0, 4)))
	v347 = v345 + v333
	v348 = v341
	v349 = v345
	goto L59
L61:
	;
	v367 = v360 + v326*int32(20)
	goto L63
L62:
	;
	v367 = v356
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 12, 4))) = v367
	if v326 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	if v325 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L65:
	;
	if v326 != int32(1) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v388 = int32(20)
	v389 = v356
	goto L69
L67:
	;
	v440 = v356
	goto L68
L68:
	;
	v450 = v440 * int32(20)
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 8, 4)))
	v452 = v450 + v451
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
	v454 = v453 + v450
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 16, 4))) = v455
	v457 = int32(0)
	base.Simd_p_fx0(m, v454, v452)
	goto L64
L69:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 8, 4)))
	v400 = int32(20)
	v401 = v398 + v388 - v400
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
	v405 = v402 + v388 - v400
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 16, 4))) = v406
	v408 = int32(0)
	base.Simd_p_fx0(m, v405, v401)
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 8, 4)))
	v413 = v412 + v388
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
	v415 = v414 + v388
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 16, 4))) = v416
	base.Simd_p_fx0(m, v415, v413)
	v425 = v389 + int32(2)
	if v326&int32(65534) != v425 {
		v388 = v388 + int32(40)
		v389 = v425
		goto L69
	} else {
		goto L71
	}
L70:
	;
	if v326&int32(1) == int32(0) {
		goto L64
	} else {
		goto L72
	}
L71:
	;
	goto L70
L72:
	;
	v440 = v425
	goto L68
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = v353
	v595 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 6, 2))))
	if v595 == int32(0) {
		v707 = v69
		goto L1
	} else {
		goto L82
	}
L74:
	;
	v483 = int32(0)
	if v325 != int32(1) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v501 = int32(20)
	v502 = v483
	goto L78
L76:
	;
	v553 = v483
	goto L77
L77:
	;
	v563 = v553 * int32(20)
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 12, 4)))
	v565 = v563 + v564
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 12, 4)))
	v567 = v566 + v563
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 16, 4))) = v568
	v570 = int32(0)
	base.Simd_p_fx0(m, v567, v565)
	goto L73
L78:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 12, 4)))
	v513 = int32(20)
	v514 = v511 + v501 - v513
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 12, 4)))
	v518 = v515 + v501 - v513
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 16, 4))) = v519
	v521 = int32(0)
	base.Simd_p_fx0(m, v518, v514)
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 12, 4)))
	v526 = v525 + v501
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 12, 4)))
	v528 = v527 + v501
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 16, 4))) = v529
	base.Simd_p_fx0(m, v528, v526)
	v538 = v502 + int32(2)
	if v325&int32(65534) != v538 {
		v501 = v501 + int32(40)
		v502 = v538
		goto L78
	} else {
		goto L80
	}
L79:
	;
	if v325&int32(1) == int32(0) {
		goto L73
	} else {
		goto L81
	}
L80:
	;
	goto L79
L81:
	;
	v553 = v538
	goto L77
L82:
	;
	v598 = int32(0)
	v604 = v598
	v610 = v598
	v611 = v595
	goto L83
L83:
	;
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 12, 4)))
	v621 = v620 + v610
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621+int32(8))), 0, 4)))
	if v624 != int32(-1) {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	v707 = v69
	goto L1
L85:
	;
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 0, 4)))
	if v627 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L86:
	;
	v676 = v611
	goto L87
L87:
	;
	v681 = v604 + int32(1)
	if base.Ui32(v681) < base.Ui32(v676&int32(65535)) {
		v604 = v681
		v610 = v610 + int32(20)
		v611 = v676
		goto L83
	} else {
		goto L99
	}
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 0, 4))) = v669
	v672 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 6, 2))))
	v676 = v672
	goto L87
L89:
	;
	v669 = int32(0)
	goto L88
L90:
	;
	goto L91
L91:
	;
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4)))
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631+int32(24))), 0, 4)))
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631+int32(36))), 0, 4)))
	v641 = (v624 + int32(7)) & int32(-8)
	v642 = v637 + v641
	if base.Ui32(v634) < base.Ui32(v642) {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	if v624 == int32(0) {
		v669 = v663
		goto L88
	} else {
		goto L98
	}
L93:
	;
	v645 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l6, v624)
	mBase = m.M
	v646 = m.ExcPending
	if v646 != 0 {
		goto L4
	} else {
		goto L96
	}
L94:
	;
	v653 = v637
	v654 = v642
	v655 = v631
	goto L95
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655+int32(36))), 0, 4))) = v654
	v663 = v653 + v655
	goto L92
L96:
	;
	if v645 == int32(0) {
		v663 = int32(0)
		goto L92
	} else {
		goto L97
	}
L97:
	;
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645+int32(36))), 0, 4)))
	v653 = v651
	v654 = v651 + v641
	v655 = v645
	goto L95
L98:
	;
	base.MemoryCopy(m, v663, v627, v624)
	v669 = v663
	goto L88
L99:
	;
	goto L84
L100:
	;
	goto L3
L101:
	;
	v720 = v710
	goto L104
L102:
	;
	goto L103
L103:
	;
	m.G0 = v23 + int32(16)
	return v707
L104:
	;
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v720)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v50, v720)
	mBase = m.M
	v733 = m.ExcPending
	if v733 != 0 {
		goto L4
	} else {
		goto L106
	}
L105:
	;
	goto L103
L106:
	;
	if v731 != 0 {
		v720 = v731
		goto L104
	} else {
		goto L107
	}
L107:
	;
	goto L105
}
func F__Z34set_field_to_null_with_conversionsP5Fieldb(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 508, 1))))
	if v11&int32(1) != 0 {
		v15 = v11 | int32(2)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 508, 1))) = uint8(v15)
		v66 = int32(-1)
		m.G0 = v8 + int32(16)
		return v66
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v17 != 0 {
			v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
			v20 = v18 | v19
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))) = uint8(v20)
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 192, 4)))
			v24 = m.T0[v23].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				v66 = int32(0)
				m.G0 = v8 + int32(16)
				return v66
			}
		} else {
			if l1 != 0 {
				v66 = int32(-1)
				m.G0 = v8 + int32(16)
				return v66
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 240, 4)))
				v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					if v31 == int32(7) {
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 468, 4)))
						v37 = m.T0[v36].(func(*base.Module, int32) int32)(m, l0)
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							return int32(0)
						} else {
							v66 = int32(0)
							m.G0 = v8 + int32(16)
							return v66
						}
					} else {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 44, 4)))
						m.T0[v40].(func(*base.Module, int32))(m, l0)
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return int32(0)
						} else {
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 128, 4)))
							if v44 == l0 {
								v46 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 524, 1))) = uint8(v46)
								v66 = v46
								m.G0 = v8 + int32(16)
								return v66
							} else {
								v49 = int32(0)
								v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 32, 4)))
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 10364, 4)))
								switch v51 {
								case 0, 1:
									v66 = v49
									m.G0 = v8 + int32(16)
									return v66
								case 2:
									F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim(m, l0, int32(1048), int32(0))
									mBase = m.M
									v55 = m.ExcPending
									if v55 != 0 {
										return int32(0)
									} else {
										v66 = v49
										m.G0 = v8 + int32(16)
										return v66
									}
								case 3:
									v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 10447, 1))))
									if v56 != 0 {
										v66 = int32(-1)
										m.G0 = v8 + int32(16)
										return v66
									} else {
										v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v57
										F_my_error(m, int32(1048), int32(0), v8)
										mBase = m.M
										v62 = m.ExcPending
										if v62 != 0 {
											return int32(0)
										} else {
											v66 = int32(-1)
											m.G0 = v8 + int32(16)
											return v66
										}
									}
								default:
									v66 = int32(-1)
									m.G0 = v8 + int32(16)
									return v66
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__Z38row_mysql_store_col_in_innobase_formatP8dfield_tPhmPKhmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42, v42__h uint64
	_, _ = v42, v42__h
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v136 int32
	_ = v136
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v229 int32
	_ = v229
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v333 int32
	_ = v333
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v361 int32
	_ = v361
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v387 int32
	_ = v387
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v401 int32
	_ = v401
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v492 int32
	_ = v492
	var v508 int32
	_ = v508
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v520 int32
	_ = v520
	var v523 int32
	_ = v523
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v14 = v12 & int32(255)
	if v14 == int32(6) {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v520
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v523
	v530 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	v532 = v530 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v532)
	return v518
L2:
	;
	v508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
	if v508&int32(2) == int32(0) {
		goto L123
	} else {
		goto L124
	}
L3:
	;
	v401 = (v396 - l1) & int32(7)
	if v401 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L4:
	;
	v394 = l3
	v396 = v17
	goto L3
L5:
	;
	v17 = l1 + l4
	if base.Ui32(l4) < base.Ui32(int32(16)) {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	if base.B2i32(v14 != int32(1))&base.B2i32(v12&int32(247) != int32(4)) == int32(0) {
		goto L17
	} else {
		goto L18
	}
L8:
	;
	if base.B2i32(base.Ui32(l3) < base.Ui32(v17))&base.B2i32(base.Ui32(l1) < base.Ui32(l3+l4)) != 0 {
		goto L4
	} else {
		goto L9
	}
L9:
	;
	v27 = l4 & int32(-16)
	v32 = v27
	v33 = l3
	v37 = v17 - int32(16)
	goto L10
L10:
	;
	v41 = int32(0)
	base.Simd_p_fx196(m, v33, v37, 0x0, 0x0)
	v47 = int32(16)
	v52 = v32 - v47
	if v52 != 0 {
		v32 = v52
		v33 = v33 + v47
		v37 = v37 - v47
		goto L10
	} else {
		goto L12
	}
L11:
	;
	if l4 == v27 {
		goto L2
	} else {
		goto L13
	}
L12:
	;
	goto L11
L13:
	;
	v394 = l3 + v27
	v396 = v17 - v27
	goto L3
L14:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8703928), int32(429))
	mBase = m.M
	v387 = m.ExcPending
	if v387 != 0 {
		goto L83
	} else {
		goto L111
	}
L15:
	;
	v349 = int32(0)
	v351 = l4 & int32(-4)
	if v351 == v349 {
		v518 = l1
		v520 = l3
		v523 = v349
		goto L1
	} else {
		goto L95
	}
L16:
	;
	v321 = int32(0)
	v323 = l4 & int32(-2)
	if v323 == v321 {
		v518 = l1
		v520 = l3
		v523 = v321
		goto L1
	} else {
		goto L85
	}
L17:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v63&int32(255) == int32(15) {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	goto L19
L19:
	;
	if l5 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L20:
	;
	if v63&int32(4096) != 0 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	goto L22
L22:
	;
	switch int32(base.Ui32(v12)>>(uint(int32(24))%32))&int32(7) - int32(1) {
	case 0:
		goto L29
	case 1:
		goto L16
	default:
		goto L14
	case 3:
		goto L15
	}
L23:
	;
	v71 = int32(0)
	goto L25
L24:
	;
	v71 = l2
	goto L25
L25:
	;
	if v71 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	v518 = l1
	v520 = l3 + int32(2)
	v523 = v74
	goto L1
L27:
	;
	goto L28
L28:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	v518 = l1
	v520 = l3 + int32(1)
	v523 = v77
	goto L1
L29:
	;
	v86 = int32(0)
	if l4 == v86 {
		v518 = l1
		v520 = l3
		v523 = v86
		goto L1
	} else {
		goto L30
	}
L30:
	;
	v93 = l4
	goto L31
L31:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v93-int32(1))), 0, 1))))
	if v103 != int32(32) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v518 = l1
	v520 = l3
	v523 = v86
	goto L1
L33:
	;
	v518 = l1
	v520 = l3
	v523 = v93
	goto L1
L34:
	;
	goto L35
L35:
	;
	v107 = v93 - int32(1)
	if v107 != 0 {
		v93 = v107
		goto L31
	} else {
		goto L36
	}
L36:
	;
	goto L32
L37:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8891025), int32(8703928), int32(489))
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L83
	} else {
		goto L84
	}
L38:
	;
	if l2 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L39:
	;
	if v12&int32(117440767) != int32(16777229) {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v117 = int32(base.Ui32(v12)>>(uint(int32(27))%32)) & int32(7)
	if base.Ui32(v117) < base.Ui32(int32(2)) {
		goto L38
	} else {
		goto L41
	}
L41:
	;
	v121 = int32(base.Ui32(v12) >> (uint(int32(8)) % 32))
	v122 = int32(65535)
	v126 = base.I32_div_u_s(v121&v122, v117&v122)
	if (v121-v126*v117)&v122 != 0 {
		goto L37
	} else {
		goto L42
	}
L42:
	;
	if base.Ui32(l4) <= base.Ui32(v126) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v518 = l1
	v520 = l3
	v523 = l4
	goto L1
L44:
	;
	goto L45
L45:
	;
	v136 = l4
	goto L46
L46:
	;
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v136-int32(1))), 0, 1))))
	if v146 != int32(32) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v518 = l1
	v520 = l3
	v523 = v150
	goto L1
L48:
	;
	v518 = l1
	v520 = l3
	v523 = v136
	goto L1
L49:
	;
	goto L50
L50:
	;
	v150 = v136 - int32(1)
	if base.Ui32(v126) < base.Ui32(v150) {
		v136 = v150
		goto L46
	} else {
		goto L51
	}
L51:
	;
	goto L47
L52:
	;
	v518 = l1
	v520 = l3
	v523 = l4
	goto L1
L53:
	;
	goto L54
L54:
	;
	switch v12&int32(255) - int32(5) {
	case 0:
		goto L56
	default:
		goto L57
	case 9:
		goto L55
	}
L55:
	;
	v238 = int32(3)
	v239 = l4 & v238
	v243 = l3 + l4 - int32(8)
	if base.Ui32(v238) <= base.Ui32(l4-int32(9)) {
		goto L73
	} else {
		goto L74
	}
L56:
	;
	v159 = int32(3)
	v160 = l4 & v159
	v164 = l3 + l4 - int32(8)
	if base.Ui32(v159) <= base.Ui32(l4-int32(9)) {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	v518 = l1
	v520 = l3
	v523 = l4
	goto L1
L58:
	;
	if v229 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L59:
	;
	v179 = l4&int32(-4) - int32(8)
	v180 = v164
	goto L62
L60:
	;
	v197 = int32(0)
	v198 = v164
	goto L61
L61:
	;
	v206 = v160
	v210 = v197
	v211 = v198 - int32(1)
	goto L66
L62:
	;
	v184 = int32(4)
	v185 = v180 - v184
	v187 = v179 - v184
	if v187 != 0 {
		v179 = v187
		v180 = v185
		goto L62
	} else {
		goto L64
	}
L63:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4)))
	if v160 == int32(0) {
		v229 = v188
		goto L58
	} else {
		goto L65
	}
L64:
	;
	goto L63
L65:
	;
	v197 = v188
	v198 = v185
	goto L61
L66:
	;
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 1))))
	v218 = v215 | v210<<(uint(int32(8))%32)
	v219 = int32(1)
	v222 = v206 - v219
	if v222 != 0 {
		v206 = v222
		v210 = v218
		v211 = v211 - v219
		goto L66
	} else {
		goto L68
	}
L67:
	;
	v229 = v218
	goto L58
L68:
	;
	goto L67
L69:
	;
	v518 = l1
	v520 = l3
	v523 = int32(0)
	goto L1
L70:
	;
	goto L71
L71:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	v518 = l1
	v520 = v237
	v523 = v229
	goto L1
L72:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
	v518 = l1
	v520 = v313
	v523 = v308
	goto L1
L73:
	;
	v255 = v243
	v258 = l4&int32(-4) - int32(8)
	goto L76
L74:
	;
	v273 = v243
	v276 = int32(0)
	goto L75
L75:
	;
	v286 = v273 - int32(1)
	v289 = v276
	v290 = v239
	goto L80
L76:
	;
	v263 = int32(4)
	v264 = v255 - v263
	v266 = v258 - v263
	if v266 != 0 {
		v255 = v264
		v258 = v266
		goto L76
	} else {
		goto L78
	}
L77:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4)))
	if v239 == int32(0) {
		v308 = v267
		goto L72
	} else {
		goto L79
	}
L78:
	;
	goto L77
L79:
	;
	v273 = v264
	v276 = v267
	goto L75
L80:
	;
	v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 1))))
	v297 = v294 | v289<<(uint(int32(8))%32)
	v298 = int32(1)
	v301 = v290 - v298
	if v301 != 0 {
		v286 = v286 - v298
		v289 = v297
		v290 = v301
		goto L80
	} else {
		goto L82
	}
L81:
	;
	v308 = v297
	goto L72
L82:
	;
	goto L81
L83:
	;
	return int32(0)
L84:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L85:
	;
	v333 = v323
	goto L86
L86:
	;
	v338 = v333 - int32(2)
	v340 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+l3)), 0, 1))))
	if v340 != 0 {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	v518 = l1
	v520 = l3
	v523 = v333
	goto L1
L88:
	;
	v518 = l1
	v520 = l3
	v523 = v333
	goto L1
L89:
	;
	goto L90
L90:
	;
	v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v333-int32(1))), 0, 1))))
	if v344 == int32(32) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	if v338 == int32(0) {
		v518 = l1
		v520 = l3
		v523 = v321
		goto L1
	} else {
		goto L94
	}
L92:
	;
	goto L93
L93:
	;
	goto L87
L94:
	;
	v333 = v338
	goto L86
L95:
	;
	v361 = v351
	goto L96
L96:
	;
	v366 = v361 - int32(4)
	v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366+l3)), 0, 1))))
	if v368 != 0 {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	v518 = l1
	v520 = l3
	v523 = v361
	goto L1
L98:
	;
	v518 = l1
	v520 = l3
	v523 = v361
	goto L1
L99:
	;
	goto L100
L100:
	;
	v369 = l3 + v361
	v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369-int32(3))), 0, 1))))
	if v372 != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v518 = l1
	v520 = l3
	v523 = v361
	goto L1
L102:
	;
	goto L103
L103:
	;
	v375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369-int32(2))), 0, 1))))
	if v375 != 0 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v518 = l1
	v520 = l3
	v523 = v361
	goto L1
L105:
	;
	goto L106
L106:
	;
	v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369-int32(1))), 0, 1))))
	if v378 == int32(32) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	if v366 == int32(0) {
		v518 = l1
		v520 = l3
		v523 = v349
		goto L1
	} else {
		goto L110
	}
L108:
	;
	goto L109
L109:
	;
	goto L97
L110:
	;
	v361 = v366
	goto L96
L111:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L112:
	;
	if base.Ui32(int32(-8)) < base.Ui32(l1-v396) {
		goto L2
	} else {
		goto L119
	}
L113:
	;
	v426 = v396
	v429 = v394
	goto L112
L114:
	;
	goto L115
L115:
	;
	v407 = v396
	v410 = v394
	v411 = v401
	goto L116
L116:
	;
	v415 = int32(1)
	v416 = v407 - v415
	v417 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 1))) = uint8(v417)
	v420 = v410 + v415
	v422 = v411 - v415
	if v422 != 0 {
		v407 = v416
		v410 = v420
		v411 = v422
		goto L116
	} else {
		goto L118
	}
L117:
	;
	v426 = v416
	v429 = v420
	goto L112
L118:
	;
	goto L117
L119:
	;
	v440 = v426
	v443 = v429
	goto L120
L120:
	;
	v448 = int32(1)
	v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440-v448)), 0, 1))) = uint8(v450)
	v452 = int32(2)
	v456 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+v448)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440-v452)), 0, 1))) = uint8(v456)
	v458 = int32(3)
	v462 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+v452)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440-v458)), 0, 1))) = uint8(v462)
	v464 = int32(4)
	v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+v458)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440-v464)), 0, 1))) = uint8(v468)
	v470 = int32(5)
	v474 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+v464)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440-v470)), 0, 1))) = uint8(v474)
	v476 = int32(6)
	v480 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+v470)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440-v476)), 0, 1))) = uint8(v480)
	v482 = int32(7)
	v486 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+v476)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440-v482)), 0, 1))) = uint8(v486)
	v488 = int32(8)
	v489 = v440 - v488
	v492 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+v482)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 0, 1))) = uint8(v492)
	if l1 != v489 {
		v440 = v489
		v443 = v443 + v488
		goto L120
	} else {
		goto L122
	}
L121:
	;
	goto L2
L122:
	;
	goto L121
L123:
	;
	v513 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v515 = v513 ^ int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v515)
	goto L125
L124:
	;
	goto L125
L125:
	;
	v518 = v17
	v520 = l1
	v523 = l4
	goto L1
}
func F__Z38row_upd_changes_field_size_or_externalP12dict_index_tPKtPK5upd_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v126 int32
	_ = v126
	var v141 int32
	_ = v141
	var v156 int32
	_ = v156
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(12))), 0, 4)))
	if v13 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8574677), int32(222))
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L38
	} else {
		goto L39
	}
L2:
	;
	return v141
L3:
	;
	v15 = l1 + int32(6)
	v17 = l1 + int32(4)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v23 = v18
	v28 = v13
	goto L6
L4:
	;
	goto L5
L5:
	;
	v141 = int32(0)
	goto L2
L6:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(21))), 0, 1))))
	if v33&int32(32) != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L5
L8:
	;
	v126 = v28 - int32(1)
	if v126 != 0 {
		v23 = v23 + int32(32)
		v28 = v126
		goto L6
	} else {
		goto L37
	}
L9:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 25, 1))))
	if v36&int32(32) == int32(0) {
		goto L8
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v41 = int32(1)
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(12))), 0, 1))))
	if v44&v41 != 0 {
		v141 = v41
		goto L2
	} else {
		goto L13
	}
L12:
	;
	goto L11
L13:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(16))), 0, 4)))
	if v49 != int32(-1) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v86 = int32(1)
	v88 = v83 & int32(65535)
	v92 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v88<<(uint(v86)%32))), 0, 2))))
	if base.Ui32(int32(-16385)) < base.Ui32(v92) {
		v141 = v86
		goto L2
	} else {
		goto L26
	}
L15:
	;
	v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 2))))
	v83 = v52
	v85 = v49
	goto L14
L16:
	;
	goto L17
L17:
	;
	v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 2))))
	v54 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	if v54 < int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v83 = v53
	v85 = int32(-1)
	goto L14
L19:
	;
	goto L20
L20:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(40))), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v53*int32(12))), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+int32(4))), 0, 4)))
	v67 = v65 & int32(255)
	if base.Ui32(int32(14)) < base.Ui32(v67) {
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v71 = int32(1) << (uint(v67) % 32)
	if v71&int32(10060) != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v83 = v53
	v85 = int32(base.Ui32(v65)>>(uint(int32(8))%32)) & int32(65535)
	goto L14
L23:
	;
	goto L24
L24:
	;
	if v71&int32(22578) == int32(0) {
		goto L1
	} else {
		goto L25
	}
L25:
	;
	v83 = v53
	v85 = int32(0)
	goto L14
L26:
	;
	if v92 <= int32(-16385) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	if int32(16383) < v92 {
		v141 = v86
		goto L2
	} else {
		goto L35
	}
L28:
	;
	v98 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	if v98 < int32(0) {
		v115 = int32(-1)
		goto L27
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	if v88 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L30
L32:
	;
	v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))))
	v115 = v103 & int32(16383)
	goto L27
L33:
	;
	goto L34
L34:
	;
	v106 = int32(16383)
	v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v88<<(uint(int32(1))%32))), 0, 2))))
	v115 = v92&v106 - v111&v106
	goto L27
L35:
	;
	if v85 != v115 {
		v141 = v86
		goto L2
	} else {
		goto L36
	}
L36:
	;
	goto L8
L37:
	;
	goto L7
L38:
	;
	return int32(0)
L39:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z38trx_i_s_possibly_fetch_data_into_cachev(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v76 int32
	_ = v76
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int64
	_ = v94
	var v95 int64
	_ = v95
	var v104 int64
	_ = v104
	var v109 int32
	_ = v109
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v269 int32
	_ = v269
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v294 int32
	_ = v294
	var v306 int32
	_ = v306
	var v313 int32
	_ = v313
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v385 int32
	_ = v385
	var v397 int32
	_ = v397
	var v403 int32
	_ = v403
	var v410 int32
	_ = v410
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	var v433 int32
	_ = v433
	var v437 int32
	_ = v437
	var v443 int32
	_ = v443
	var v450 int32
	_ = v450
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v478 int32
	_ = v478
	var v482 int32
	_ = v482
	var v488 int32
	_ = v488
	var v495 int32
	_ = v495
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v522 int32
	_ = v522
	var v523 int64
	_ = v523
	var v525 int32
	_ = v525
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v549 int32
	_ = v549
	var v555 int32
	_ = v555
	var v559 int32
	_ = v559
	var v566 int64
	_ = v566
	var v568 int32
	_ = v568
	var v578 int32
	_ = v578
	var v588 int32
	_ = v588
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v597 int32
	_ = v597
	var v599 int32
	_ = v599
	var v600 int64
	_ = v600
	var v603 int32
	_ = v603
	var v609 int32
	_ = v609
	var v610 int64
	_ = v610
	var v619 int32
	_ = v619
	var v621 int32
	_ = v621
	var v630 int32
	_ = v630
	var v635 int32
	_ = v635
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v672 int32
	_ = v672
	var v673 int64
	_ = v673
	var v675 int32
	_ = v675
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v699 int32
	_ = v699
	var v705 int32
	_ = v705
	var v709 int32
	_ = v709
	var v716 int64
	_ = v716
	var v718 int32
	_ = v718
	var v728 int32
	_ = v728
	var v738 int32
	_ = v738
	var v742 int32
	_ = v742
	var v744 int32
	_ = v744
	var v747 int32
	_ = v747
	var v749 int32
	_ = v749
	var v750 int64
	_ = v750
	var v753 int32
	_ = v753
	var v759 int32
	_ = v759
	var v760 int64
	_ = v760
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v780 int32
	_ = v780
	var v786 int32
	_ = v786
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v796 int32
	_ = v796
	var v797 int64
	_ = v797
	var v799 int64
	_ = v799
	var v801 int32
	_ = v801
	var v807 int32
	_ = v807
	var v818 int64
	_ = v818
	var v820 int64
	_ = v820
	var v822 int64
	_ = v822
	var v824 int64
	_ = v824
	var v825 int64
	_ = v825
	var v828 int32
	_ = v828
	var v833 int64
	_ = v833
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v840 int32
	_ = v840
	var v847 int32
	_ = v847
	var v853 int32
	_ = v853
	var v855 int32
	_ = v855
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v861 int32
	_ = v861
	var v862 int32
	_ = v862
	var v865 int32
	_ = v865
	var v866 int32
	_ = v866
	var v872 int32
	_ = v872
	var v884 int32
	_ = v884
	var v891 int32
	_ = v891
	var v903 int32
	_ = v903
	var v908 int32
	_ = v908
	var v914 int32
	_ = v914
	var v916 int32
	_ = v916
	var v921 int32
	_ = v921
	var v925 int32
	_ = v925
	var v929 int32
	_ = v929
	var v935 int32
	_ = v935
	var v938 int32
	_ = v938
	var v947 int32
	_ = v947
	var v948 int32
	_ = v948
	var v951 int32
	_ = v951
	var v954 int32
	_ = v954
	var v957 int32
	_ = v957
	var v963 int32
	_ = v963
	var v975 int32
	_ = v975
	var v981 int32
	_ = v981
	var v988 int32
	_ = v988
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v995 int32
	_ = v995
	var v1000 int32
	_ = v1000
	var v1002 int32
	_ = v1002
	var v1003 int32
	_ = v1003
	var v1005 int32
	_ = v1005
	var v1010 int32
	_ = v1010
	var v1017 int32
	_ = v1017
	var v1019 int32
	_ = v1019
	var v1020 int32
	_ = v1020
	var v1022 int32
	_ = v1022
	var v1023 int32
	_ = v1023
	var v1037 int32
	_ = v1037
	var v1039 int32
	_ = v1039
	var v1041 int32
	_ = v1041
	var v1045 int32
	_ = v1045
	var v1050 int32
	_ = v1050
	var v1051 int32
	_ = v1051
	var v1056 int32
	_ = v1056
	var v1061 int32
	_ = v1061
	var v1062 int32
	_ = v1062
	var v1071 int32
	_ = v1071
	var v1073 int32
	_ = v1073
	var v1075 int32
	_ = v1075
	var v1078 int32
	_ = v1078
	var v1080 int32
	_ = v1080
	var v1082 int64
	_ = v1082
	var v1084 int32
	_ = v1084
	var v1085 int32
	_ = v1085
	var v1088 int32
	_ = v1088
	var v1091 int32
	_ = v1091
	var v1092 int32
	_ = v1092
	var v1094 int32
	_ = v1094
	var v1098 int32
	_ = v1098
	var v1100 int32
	_ = v1100
	var v1103 int32
	_ = v1103
	var v1106 int32
	_ = v1106
	var v1109 int32
	_ = v1109
	var v1126 int32
	_ = v1126
	var v1130 int32
	_ = v1130
	var v1131 int32
	_ = v1131
	var v1133 int32
	_ = v1133
	var v1137 int32
	_ = v1137
	var v1144 int32
	_ = v1144
	var v1148 int32
	_ = v1148
	var v1149 int32
	_ = v1149
	var v1151 int32
	_ = v1151
	var v1155 int32
	_ = v1155
	var v1162 int32
	_ = v1162
	var v1166 int32
	_ = v1166
	var v1167 int32
	_ = v1167
	var v1169 int32
	_ = v1169
	var v1173 int32
	_ = v1173
	var v1180 int32
	_ = v1180
	var v1184 int32
	_ = v1184
	var v1193 int32
	_ = v1193
	var v1194 int32
	_ = v1194
	var v1195 int32
	_ = v1195
	var v1196 int32
	_ = v1196
	var v1200 int32
	_ = v1200
	var v1207 int32
	_ = v1207
	var v1208 int32
	_ = v1208
	var v1209 int32
	_ = v1209
	var v1214 int32
	_ = v1214
	var v1217 int32
	_ = v1217
	var v1222 int32
	_ = v1222
	var v1223 int32
	_ = v1223
	var v1225 int32
	_ = v1225
	var v1227 int32
	_ = v1227
	var v1232 int32
	_ = v1232
	var v1233 int32
	_ = v1233
	var v1234 int32
	_ = v1234
	var v1242 int32
	_ = v1242
	var v1243 int32
	_ = v1243
	var v1244 int32
	_ = v1244
	var v1250 int32
	_ = v1250
	var v1251 int32
	_ = v1251
	var v1252 int32
	_ = v1252
	var v1256 int32
	_ = v1256
	var v1260 int32
	_ = v1260
	var v1261 int32
	_ = v1261
	var v1265 int32
	_ = v1265
	var v1269 int32
	_ = v1269
	var v1276 int32
	_ = v1276
	var v1278 int32
	_ = v1278
	var v1285 int32
	_ = v1285
	var v1288 int32
	_ = v1288
	var v1292 int32
	_ = v1292
	var v1294 int32
	_ = v1294
	var v1295 int32
	_ = v1295
	var v1297 int32
	_ = v1297
	var v1302 int32
	_ = v1302
	var v1304 int32
	_ = v1304
	var v1305 int32
	_ = v1305
	var v1307 int32
	_ = v1307
	var v1317 int32
	_ = v1317
	var v1319 int32
	_ = v1319
	var v1332 int32
	_ = v1332
	var v1338 int32
	_ = v1338
	var v1340 int32
	_ = v1340
	var v1341 int32
	_ = v1341
	var v1344 int32
	_ = v1344
	var v1354 int32
	_ = v1354
	var v1366 int32
	_ = v1366
	var v1378 int32
	_ = v1378
	var v1387 int32
	_ = v1387
	var v1388 int64
	_ = v1388
	var v1391 int32
	_ = v1391
	var v1401 int32
	_ = v1401
	var v1402 int32
	_ = v1402
	var v1403 int32
	_ = v1403
	var v1407 int32
	_ = v1407
	var v1410 int32
	_ = v1410
	var v1414 int32
	_ = v1414
	var v1416 int32
	_ = v1416
	var v1418 int32
	_ = v1418
	var v1428 int32
	_ = v1428
	var v1438 int32
	_ = v1438
	var v1439 int32
	_ = v1439
	var v1440 int32
	_ = v1440
	var v1444 int32
	_ = v1444
	var v1447 int32
	_ = v1447
	var v1451 int32
	_ = v1451
	var v1453 int32
	_ = v1453
	var v1455 int32
	_ = v1455
	var v1468 int32
	_ = v1468
	var v1469 int32
	_ = v1469
	var v1470 int32
	_ = v1470
	var v1473 int32
	_ = v1473
	var v1474 int64
	_ = v1474
	var v1475 int64
	_ = v1475
	var v1481 int64
	_ = v1481
	var v1485 int32
	_ = v1485
	var v1486 int32
	_ = v1486
	var v1494 int32
	_ = v1494
	var v1504 int32
	_ = v1504
	var v1505 int32
	_ = v1505
	var v1506 int32
	_ = v1506
	var v1510 int32
	_ = v1510
	var v1513 int32
	_ = v1513
	var v1517 int32
	_ = v1517
	var v1519 int32
	_ = v1519
	var v1521 int32
	_ = v1521
	v9 = m.G0
	v11 = v9 - int32(1312)
	m.G0 = v11
	goto L1
L1:
	;
	v13 = int32(27617464)
	v16 = F___pthread_rwlock_trywrlock(m, v13)
	mBase = m.M
	if v16 != int32(10) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v88 = m.G0
	v89 = int32(16)
	v90 = v88 - v89
	m.G0 = v90
	v93 = F___clock_gettime(m, int32(1), v90)
	mBase = m.M
	v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8)))
	v95 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4))))
	m.G0 = v90 + v89
	goto L29
L4:
	;
	goto L2
L5:
	;
	goto L4
L6:
	;
	v21 = int32(-100)
	goto L7
L7:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617464, 0, 4)))
	if v23 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v36 = F___pthread_rwlock_trywrlock(m, v13)
	mBase = m.M
	if v36 != int32(10) {
		goto L5
	} else {
		goto L15
	}
L9:
	;
	goto L8
L10:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617464, 4, 4)))
	if v26 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v27 = base.AtomicFence(m)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617464, 0, 4)))
	if v28 == int32(0) {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617464, 4, 4)))
	if v31 != 0 {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v32 = base.AtomicFence(m)
	v34 = v21 + int32(2)
	if v34 != 0 {
		v21 = v34
		goto L7
	} else {
		goto L14
	}
L14:
	;
	goto L9
L15:
	;
	goto L16
L16:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617464, 0, 4)))
	if v42 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L5
L18:
	;
	v76 = F___pthread_rwlock_trywrlock(m, v13)
	mBase = m.M
	if v76 == int32(10) {
		goto L16
	} else {
		goto L28
	}
L19:
	;
	goto L20
L20:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617464, 4, 4)))
	v52 = base.AtomicRmwCmpxchg32(m, v13, int32(4), v48, v48+int32(1))
	if v48 != v52 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	v55 = v42 | int32(-2147483648)
	v57 = base.AtomicRmwCmpxchg32(m, v13, int32(0), v42, v55)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617464, 8, 4)))
	v59 = F___timedwait(m, v13, v55)
	mBase = m.M
	goto L23
L22:
	;
	goto L21
L23:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617464, 4, 4)))
	v67 = base.AtomicRmwCmpxchg32(m, v13, int32(4), v63, v63-int32(1))
	if v63 != v67 {
		goto L23
	} else {
		goto L25
	}
L24:
	;
	if v59 == int32(0) {
		goto L18
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	if v59 != int32(27) {
		goto L5
	} else {
		goto L27
	}
L27:
	;
	goto L18
L28:
	;
	goto L17
L29:
	;
	v104 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27617496), int32(0), 8)))))
	if base.Ui64(int64(100000001)) <= base.Ui64(v95+v94*int64(1000000000)-v104) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v109 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618464, 0, 4))) = v109
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617984, 0, 4))) = v109
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617504, 0, 4))) = v109
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618944, 0, 4)))
	v120 = v118 << (uint(int32(2)) % 32)
	if v120 != 0 {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	v1486 = int32(0)
	goto L32
L32:
	;
	goto L442
L33:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618948, 0, 4)))
	base.MemoryFill(m, v122, int32(0), v120)
	goto L35
L34:
	;
	goto L35
L35:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618952, 0, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 4)))
	v131 = v129 << (uint(int32(2)) % 32)
	if v131 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	base.MemoryFill(m, v128, int32(0), v131)
	goto L38
L37:
	;
	goto L38
L38:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(40))), 0, 4)))
	v137 = v127 + v136
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 8, 4)))
	if v138 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	if v173 == v127 {
		goto L51
	} else {
		goto L52
	}
L40:
	;
	v139 = v138
	goto L43
L41:
	;
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 36, 0, 4))) = v137
	v173 = int32(0)
	v177 = v137
	goto L39
L43:
	;
	if base.Ui32(v137) < base.Ui32(v139) {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	goto L42
L45:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v127, v139)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(36))), 0, 4)))
	if base.Ui32(v139+v150) < base.Ui32(v137) {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v155 = v137 - v139
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(36))), 0, 4))) = v155
	v173 = v139
	v177 = v155
	goto L39
L48:
	;
	return int32(0)
L49:
	;
	if v157 != 0 {
		v139 = v157
		goto L43
	} else {
		goto L50
	}
L50:
	;
	goto L44
L51:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 8, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188+int32(24))), 0, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188+int32(36))), 0, 4)))
	v196 = v194 + int32(16)
	if base.Ui32(v191) < base.Ui32(v196) {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173+int32(40))), 0, 4)))
	if v177 != v184 {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v127, v173)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L48
	} else {
		goto L54
	}
L54:
	;
	goto L51
L55:
	;
	v199 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v127, int32(12))
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L48
	} else {
		goto L58
	}
L56:
	;
	v206 = v188
	v207 = v194
	v208 = v196
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206+int32(36))), 0, 4))) = v208
	v212 = int32(27618952)
	v213 = v206 + v207
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618952, 0, 4))) = v213
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4))) = v127
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618952, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 4))) = v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 4, 4))) = v129
	v221 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27618960, 0, 1))) = uint8(v221)
	goto L59
L58:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199+int32(36))), 0, 4)))
	v206 = v199
	v207 = v203
	v208 = v203 + int32(16)
	goto L57
L59:
	;
	v225 = int32(0)
	v229 = base.AtomicRmwCmpxchg32(m, int32(27585408), v225, v225, int32(2147483647))
	goto L63
L60:
	;
	if v229 != 0 {
		goto L66
	} else {
		goto L67
	}
L62:
	;
	goto L60
L63:
	;
	goto L65
L65:
	;
	goto L62
L66:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, int32(27585408))
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L48
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	goto L70
L69:
	;
	goto L68
L70:
	;
	v238 = F___pthread_mutex_lock(m, int32(18637888))
	mBase = m.M
	v239 = int32(18637952)
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637952, 0, 4)))
	if v240 != v239 {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	goto L425
L72:
	;
	v1387 = int32(m.ExcTag)
	v1388 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	goto L409
L73:
	;
	v243 = v240
	goto L76
L74:
	;
	goto L75
L75:
	;
	v1378 = F___pthread_mutex_unlock(m, int32(18637888))
	mBase = m.M
	goto L71
L76:
	;
	v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27618960, 0, 1))))
	if v252 != 0 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	goto L75
L78:
	;
	v1366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
	if v1366 != int32(18637952) {
		v243 = v1366
		goto L76
	} else {
		goto L408
	}
L79:
	;
	v254 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v243, int32(112), 4)))))
	if v254 == int32(0) {
		goto L78
	} else {
		goto L80
	}
L80:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585052, 0, 4)))
	if v258 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 40, 4)))
	if v243 == v259 {
		goto L78
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	goto L85
L84:
	;
	goto L83
L85:
	;
	v262 = v243 + int32(88)
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 1))))
	if v269&int32(15) == int32(0) {
		goto L89
	} else {
		goto L90
	}
L86:
	;
	if v410 != 0 {
		goto L135
	} else {
		goto L136
	}
L88:
	;
	goto L86
L89:
	;
	v275 = int32(10)
	v277 = base.AtomicRmwCmpxchg32(m, v262, int32(4), int32(0), v275)
	v410 = v277 & v275
	goto L88
L90:
	;
	goto L91
L91:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 4, 4)))
	v283 = v281 & int32(1073741823)
	v284 = m.G1
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284+int32(4))), 0, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 20, 4)))
	if v283 != v288 {
		goto L96
	} else {
		goto L97
	}
L92:
	;
	v410 = v403
	goto L88
L93:
	;
	v403 = v397
	goto L92
L94:
	;
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 16, 4))) = v373
	v376 = v287 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 12, 4))) = v376
	v379 = v243 + int32(104)
	if v373 != v376 {
		goto L131
	} else {
		goto L132
	}
L95:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 8, 4)))
	if v360 == int32(0) {
		v370 = v357
		goto L94
	} else {
		goto L127
	}
L96:
	;
	v313 = int32(56)
	if v283 == int32(1073741822) {
		v397 = v313
		goto L93
	} else {
		goto L103
	}
L97:
	;
	if v280&int32(8) == int32(0) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	if v280&int32(3) != int32(1) {
		goto L96
	} else {
		goto L101
	}
L99:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 20, 4)))
	if int32(0) <= v294 {
		goto L98
	} else {
		goto L100
	}
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 20, 4))) = int32(0)
	v357 = v281 & int32(1073741824)
	goto L95
L101:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v306) {
		v397 = int32(6)
		goto L93
	} else {
		goto L102
	}
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 20, 4))) = v306 + int32(1)
	v403 = int32(0)
	goto L92
L103:
	;
	if v283 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	if v280&int32(128) != 0 {
		goto L110
	} else {
		goto L111
	}
L105:
	;
	if v281 == int32(0) {
		goto L104
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	v403 = int32(10)
	goto L92
L108:
	;
	if v280&int32(4) != 0 {
		goto L104
	} else {
		goto L109
	}
L109:
	;
	goto L107
L110:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 76, 4)))
	if v325 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L111:
	;
	v338 = v288
	goto L112
L112:
	;
	v343 = base.AtomicRmwCmpxchg32(m, v262, int32(4), v281, v338|v281&int32(1073741824))
	if v281 != v343 {
		goto L119
	} else {
		goto L120
	}
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 76, 4))) = int32(-12)
	goto L115
L114:
	;
	goto L115
L115:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 80, 4))) = v243 + int32(104)
	if v330 != 0 {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v336 = v288 | int32(-2147483648)
	goto L118
L117:
	;
	v336 = v288
	goto L118
L118:
	;
	v338 = v336
	goto L112
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 80, 4))) = int32(0)
	v347 = int32(12)
	if v280&v347 == v347 {
		goto L122
	} else {
		goto L123
	}
L120:
	;
	goto L121
L121:
	;
	if v280&int32(8) == int32(0) {
		v370 = v281
		goto L94
	} else {
		goto L126
	}
L122:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 8, 4)))
	if v351 != 0 {
		v397 = v313
		goto L93
	} else {
		goto L125
	}
L123:
	;
	goto L124
L124:
	;
	v403 = int32(10)
	goto L92
L125:
	;
	goto L124
L126:
	;
	v357 = v281
	goto L95
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 80, 4))) = int32(0)
	if v280&int32(4) != 0 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v369 = int32(56)
	goto L130
L129:
	;
	v369 = int32(10)
	goto L130
L130:
	;
	v403 = v369
	goto L92
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373-int32(4))), 0, 4))) = v379
	goto L133
L132:
	;
	goto L133
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 72, 4))) = v379
	v385 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 80, 4))) = v385
	if v370 == v385 {
		v397 = v385
		goto L93
	} else {
		goto L134
	}
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 20, 4))) = int32(0)
	v397 = int32(62)
	goto L93
L135:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v262)
	mBase = m.M
	v415 = m.ExcPending
	if v415 != 0 {
		goto L72
	} else {
		goto L138
	}
L136:
	;
	goto L137
L137:
	;
	v417 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v243, int32(112), 4)))))
	if v417 < int32(2) {
		goto L139
	} else {
		goto L140
	}
L138:
	;
	goto L137
L139:
	;
	goto L405
L140:
	;
	v421 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v243, int32(128), 4)))))
	if v421 == int32(0) {
		goto L145
	} else {
		goto L146
	}
L141:
	;
	v1338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 1592, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 108, 1))) = uint8(v1338)
	v1340 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 1593, 1))))
	v1341 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 1594, 1))))
	v1344 = v1340 & (v1341 ^ int32(1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 109, 1))) = uint8(v1344)
	goto L139
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 104, 4))) = int32(0)
	goto L141
L143:
	;
	v1332 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27618960, 0, 1))) = uint8(v1332)
	goto L139
L144:
	;
	v791 = F__ZL28table_cache_create_empty_rowP17i_s_table_cache_tP15trx_i_s_cache_t(m, int32(27617504))
	mBase = m.M
	v792 = m.ExcPending
	if v792 != 0 {
		goto L72
	} else {
		goto L262
	}
L145:
	;
	v786 = int32(0)
	goto L144
L146:
	;
	goto L147
L147:
	;
	v425 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 56, 1))))
	if v425&int32(8) != 0 {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v460 = int32(65535)
	goto L150
L149:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421+int32(48))), 0, 4)))
	if v433 != 0 {
		goto L152
	} else {
		goto L153
	}
L150:
	;
	v462 = v460 & int32(65535)
	v463 = F__ZN15trx_i_s_cache_t3addERK9ib_lock_tt(m, v421, v462)
	mBase = m.M
	v464 = m.ExcPending
	if v464 != 0 {
		goto L72
	} else {
		goto L161
	}
L151:
	;
	v460 = v459
	goto L150
L152:
	;
	v437 = int32(0)
	goto L155
L153:
	;
	goto L154
L154:
	;
	v459 = int32(-1)
	goto L151
L155:
	;
	v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421-int32(-64)+int32(base.Ui32(v437)>>(uint(int32(3))%32)))), 0, 1))))
	if int32(base.Ui32(v443)>>(uint(v437&int32(7))%32))&int32(1) != 0 {
		goto L157
	} else {
		goto L158
	}
L156:
	;
	goto L154
L157:
	;
	v459 = v437
	goto L151
L158:
	;
	goto L159
L159:
	;
	v450 = v437 + int32(1)
	if v433 != v450 {
		v437 = v450
		goto L155
	} else {
		goto L160
	}
L160:
	;
	goto L156
L161:
	;
	if v463 == int32(0) {
		goto L143
	} else {
		goto L162
	}
L162:
	;
	v468 = v11 + int32(272)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 4))) = v421
	v470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 56, 1))))
	if v470&int32(8) != 0 {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	v505 = int32(-1)
	goto L165
L164:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421+int32(48))), 0, 4)))
	if v478 != 0 {
		goto L167
	} else {
		goto L168
	}
L165:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 4, 4))) = v505
	v508 = v11 + int32(272)
	v509 = int32(0)
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 0, 4)))
	v517 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 56, 1))))
	if v517&int32(8) == v509 {
		goto L178
	} else {
		goto L179
	}
L166:
	;
	v505 = v504
	goto L165
L167:
	;
	v482 = int32(0)
	goto L170
L168:
	;
	goto L169
L169:
	;
	v504 = int32(-1)
	goto L166
L170:
	;
	v488 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421-int32(-64)+int32(base.Ui32(v482)>>(uint(int32(3))%32)))), 0, 1))))
	if int32(base.Ui32(v488)>>(uint(v482&int32(7))%32))&int32(1) != 0 {
		goto L172
	} else {
		goto L173
	}
L171:
	;
	goto L169
L172:
	;
	v504 = v482
	goto L166
L173:
	;
	goto L174
L174:
	;
	v495 = v482 + int32(1)
	if v478 != v495 {
		v482 = v495
		goto L170
	} else {
		goto L175
	}
L175:
	;
	goto L171
L176:
	;
	if v630 == int32(0) {
		v786 = v463
		goto L144
	} else {
		goto L213
	}
L177:
	;
	if v630 != 0 {
		goto L210
	} else {
		goto L211
	}
L178:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 4, 4)))
	v523 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 40, 8)))
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 56, 4)))
	if v525&int32(24576) != 0 {
		goto L182
	} else {
		goto L183
	}
L179:
	;
	goto L180
L180:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 44, 4)))
	v630 = v621
	goto L177
L181:
	;
	if v578 != v516 {
		goto L193
	} else {
		goto L194
	}
L182:
	;
	if v525&int32(8192) != 0 {
		goto L185
	} else {
		goto L186
	}
L183:
	;
	v533 = int32(168)
	goto L184
L184:
	;
	v534 = int32(0)
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 27585348, 4)))
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 27585344, 4)))
	v544 = base.I32_rem_u_s(base.I32_wrap_i64(v523)+base.I32_wrap_i64(int64(base.Ui64(v523)>>(uint(int64(32))%64)))*int32(1048577), v543)
	v545 = int32(2)
	v549 = base.I32_div_u_s(v544, int32(15))
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535+v544<<(uint(v545)%32)+v549<<(uint(v545)%32)+int32(4))), 0, 4)))
	if v555 == v534 {
		v578 = v534
		goto L181
	} else {
		goto L188
	}
L185:
	;
	v532 = int32(176)
	goto L187
L186:
	;
	v532 = int32(184)
	goto L187
L187:
	;
	v533 = v532
	goto L184
L188:
	;
	v559 = v555
	goto L189
L189:
	;
	v566 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 40, 8)))
	if v523 == v566 {
		v578 = v559
		goto L181
	} else {
		goto L191
	}
L190:
	;
	v578 = int32(0)
	goto L181
L191:
	;
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 16, 4)))
	if v568 != 0 {
		v559 = v568
		goto L189
	} else {
		goto L192
	}
L192:
	;
	goto L190
L193:
	;
	v588 = v578
	v592 = v509
	goto L196
L194:
	;
	v619 = v509
	goto L195
L195:
	;
	v630 = v619
	goto L177
L196:
	;
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 48, 4)))
	if base.Ui32(v522) < base.Ui32(v594) {
		goto L199
	} else {
		goto L200
	}
L197:
	;
	v619 = v599
	goto L195
L198:
	;
	v600 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 40, 8)))
	v603 = v588
	goto L203
L199:
	;
	v597 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v522)>>(uint(int32(3))%32))+v588)), 64, 1))))
	if int32(1)<<(uint(v522&int32(7))%32)&v597 != 0 {
		v599 = v588
		goto L198
	} else {
		goto L202
	}
L200:
	;
	goto L201
L201:
	;
	v599 = v592
	goto L198
L202:
	;
	goto L201
L203:
	;
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 16, 4)))
	if v609 != 0 {
		goto L205
	} else {
		goto L206
	}
L204:
	;
	if v609 != v516 {
		v588 = v609
		v592 = v599
		goto L196
	} else {
		goto L209
	}
L205:
	;
	v610 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 40, 8)))
	if v610 != v600 {
		v603 = v609
		goto L203
	} else {
		goto L208
	}
L206:
	;
	goto L207
L207:
	;
	goto L204
L208:
	;
	goto L207
L209:
	;
	goto L197
L210:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 0, 4))) = v630
	goto L212
L211:
	;
	goto L212
L212:
	;
	goto L176
L213:
	;
	v635 = v630
	goto L214
L214:
	;
	v642 = F__Z16lock_has_to_waitPK9ib_lock_tS1_(m, v421, v635)
	mBase = m.M
	v643 = m.ExcPending
	if v643 != 0 {
		goto L72
	} else {
		goto L216
	}
L215:
	;
	v786 = v463
	goto L144
L216:
	;
	if v642 != 0 {
		goto L217
	} else {
		goto L218
	}
L217:
	;
	v644 = F__ZN15trx_i_s_cache_t3addERK9ib_lock_tt(m, v635, v462)
	mBase = m.M
	v645 = m.ExcPending
	if v645 != 0 {
		goto L72
	} else {
		goto L220
	}
L218:
	;
	goto L219
L219:
	;
	v658 = v11 + int32(272)
	v659 = int32(0)
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 0, 4)))
	v667 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 56, 1))))
	if v667&int32(8) == v659 {
		goto L226
	} else {
		goto L227
	}
L220:
	;
	if v644 == int32(0) {
		goto L143
	} else {
		goto L221
	}
L221:
	;
	v649 = F__ZL28table_cache_create_empty_rowP17i_s_table_cache_tP15trx_i_s_cache_t(m, int32(27618464))
	mBase = m.M
	v650 = m.ExcPending
	if v650 != 0 {
		goto L72
	} else {
		goto L222
	}
L222:
	;
	if v649 == int32(0) {
		goto L143
	} else {
		goto L223
	}
L223:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 4, 4))) = v644
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 0, 4))) = v463
	goto L219
L224:
	;
	if v780 != 0 {
		v635 = v780
		goto L214
	} else {
		goto L261
	}
L225:
	;
	if v780 != 0 {
		goto L258
	} else {
		goto L259
	}
L226:
	;
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 4, 4)))
	v673 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 40, 8)))
	v675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 56, 4)))
	if v675&int32(24576) != 0 {
		goto L230
	} else {
		goto L231
	}
L227:
	;
	goto L228
L228:
	;
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 44, 4)))
	v780 = v771
	goto L225
L229:
	;
	if v728 != v666 {
		goto L241
	} else {
		goto L242
	}
L230:
	;
	if v675&int32(8192) != 0 {
		goto L233
	} else {
		goto L234
	}
L231:
	;
	v683 = int32(168)
	goto L232
L232:
	;
	v684 = int32(0)
	v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 27585348, 4)))
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 27585344, 4)))
	v694 = base.I32_rem_u_s(base.I32_wrap_i64(v673)+base.I32_wrap_i64(int64(base.Ui64(v673)>>(uint(int64(32))%64)))*int32(1048577), v693)
	v695 = int32(2)
	v699 = base.I32_div_u_s(v694, int32(15))
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685+v694<<(uint(v695)%32)+v699<<(uint(v695)%32)+int32(4))), 0, 4)))
	if v705 == v684 {
		v728 = v684
		goto L229
	} else {
		goto L236
	}
L233:
	;
	v682 = int32(176)
	goto L235
L234:
	;
	v682 = int32(184)
	goto L235
L235:
	;
	v683 = v682
	goto L232
L236:
	;
	v709 = v705
	goto L237
L237:
	;
	v716 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 40, 8)))
	if v673 == v716 {
		v728 = v709
		goto L229
	} else {
		goto L239
	}
L238:
	;
	v728 = int32(0)
	goto L229
L239:
	;
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 16, 4)))
	if v718 != 0 {
		v709 = v718
		goto L237
	} else {
		goto L240
	}
L240:
	;
	goto L238
L241:
	;
	v738 = v728
	v742 = v659
	goto L244
L242:
	;
	v769 = v659
	goto L243
L243:
	;
	v780 = v769
	goto L225
L244:
	;
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 48, 4)))
	if base.Ui32(v672) < base.Ui32(v744) {
		goto L247
	} else {
		goto L248
	}
L245:
	;
	v769 = v749
	goto L243
L246:
	;
	v750 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 40, 8)))
	v753 = v738
	goto L251
L247:
	;
	v747 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v672)>>(uint(int32(3))%32))+v738)), 64, 1))))
	if int32(1)<<(uint(v672&int32(7))%32)&v747 != 0 {
		v749 = v738
		goto L246
	} else {
		goto L250
	}
L248:
	;
	goto L249
L249:
	;
	v749 = v742
	goto L246
L250:
	;
	goto L249
L251:
	;
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v753)), 16, 4)))
	if v759 != 0 {
		goto L253
	} else {
		goto L254
	}
L252:
	;
	if v759 != v666 {
		v738 = v759
		v742 = v749
		goto L244
	} else {
		goto L257
	}
L253:
	;
	v760 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 40, 8)))
	if v760 != v750 {
		v753 = v759
		goto L251
	} else {
		goto L256
	}
L254:
	;
	goto L255
L255:
	;
	goto L252
L256:
	;
	goto L255
L257:
	;
	goto L245
L258:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 0, 4))) = v780
	goto L260
L259:
	;
	goto L260
L260:
	;
	goto L224
L261:
	;
	goto L215
L262:
	;
	if v791 == int32(0) {
		goto L143
	} else {
		goto L263
	}
L263:
	;
	v796 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v243, int32(128), 4)))))
	v797 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 0, 8))) = v797
	v799 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 1440, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 16, 8))) = v799
	v801 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 1552, 1))))
	if v801 == int32(1) {
		goto L265
	} else {
		goto L266
	}
L264:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 24, 4))) = v786
	v818 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v243, int32(184), 8)))))
	v820 = base.I64_div_u_s(v818, int64(1000000))
	if v796 != 0 {
		goto L274
	} else {
		goto L275
	}
L265:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 8, 4))) = int32(8764275)
	goto L264
L266:
	;
	goto L267
L267:
	;
	v807 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v243, int32(112), 4)))))
	if v807 == int32(5) {
		goto L268
	} else {
		goto L269
	}
L268:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 8, 4))) = int32(8767049)
	goto L264
L269:
	;
	goto L270
L270:
	;
	if v796 != 0 {
		goto L271
	} else {
		goto L272
	}
L271:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 8, 4))) = int32(8728830)
	goto L264
L272:
	;
	goto L273
L273:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 8, 4))) = int32(8767973)
	goto L264
L274:
	;
	v822 = v820
	goto L276
L275:
	;
	v822 = int64(0)
	goto L276
L276:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 32, 8))) = v822
	v824 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 1512, 8)))
	v825 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 1284, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 40, 8))) = v824 + v825
	v828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 1464, 4)))
	if v828 == int32(0) {
		goto L280
	} else {
		goto L281
	}
L277:
	;
	v1317 = int32(27617504)
	v1319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617504, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617504, 0, 4))) = v1319 - int32(1)
	goto L143
L278:
	;
	v1037 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 1428, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 64, 4))) = v1037
	v1039 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 1488, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 68, 4))) = v1039
	v1041 = int32(0)
	v1045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243+int32(128))), 1160, 4)))
	if v1045 == v1041 {
		v1071 = v1041
		goto L342
	} else {
		goto L343
	}
L279:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 56, 4))) = int32(0)
	goto L278
L280:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 48, 8))) = int64(0)
	goto L279
L281:
	;
	goto L282
L282:
	;
	v833 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v828)), 10312, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 48, 8))) = v833
	v836 = v11 + int32(272)
	v837 = int32(0)
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 1464, 4)))
	v840 = v838 + int32(5216)
	v847 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 0, 1))))
	if v847&int32(15) == v837 {
		goto L284
	} else {
		goto L285
	}
L283:
	;
	if v988 == int32(0) {
		goto L330
	} else {
		goto L331
	}
L284:
	;
	v853 = int32(10)
	v855 = base.AtomicRmwCmpxchg32(m, v840, int32(4), int32(0), v853)
	v988 = v855 & v853
	goto L283
L285:
	;
	goto L286
L286:
	;
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 0, 4)))
	v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 4, 4)))
	v861 = v859 & int32(1073741823)
	v862 = m.G1
	v865 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v862+int32(4))), 0, 4)))
	v866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 20, 4)))
	if v861 != v866 {
		goto L291
	} else {
		goto L292
	}
L287:
	;
	v988 = v981
	goto L283
L288:
	;
	v981 = v975
	goto L287
L289:
	;
	v951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 16, 4))) = v951
	v954 = v865 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 12, 4))) = v954
	v957 = v838 + int32(5232)
	if v951 != v954 {
		goto L326
	} else {
		goto L327
	}
L290:
	;
	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 8, 4)))
	if v938 == int32(0) {
		v948 = v935
		goto L289
	} else {
		goto L322
	}
L291:
	;
	v891 = int32(56)
	if v861 == int32(1073741822) {
		v975 = v891
		goto L288
	} else {
		goto L298
	}
L292:
	;
	if v858&int32(8) == int32(0) {
		goto L293
	} else {
		goto L294
	}
L293:
	;
	if v858&int32(3) != int32(1) {
		goto L291
	} else {
		goto L296
	}
L294:
	;
	v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 20, 4)))
	if int32(0) <= v872 {
		goto L293
	} else {
		goto L295
	}
L295:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 20, 4))) = int32(0)
	v935 = v859 & int32(1073741824)
	goto L290
L296:
	;
	v884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v884) {
		v975 = int32(6)
		goto L288
	} else {
		goto L297
	}
L297:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 20, 4))) = v884 + int32(1)
	v981 = int32(0)
	goto L287
L298:
	;
	if v861 == int32(0) {
		goto L300
	} else {
		goto L301
	}
L299:
	;
	if v858&int32(128) != 0 {
		goto L305
	} else {
		goto L306
	}
L300:
	;
	if v859 == int32(0) {
		goto L299
	} else {
		goto L303
	}
L301:
	;
	goto L302
L302:
	;
	v981 = int32(10)
	goto L287
L303:
	;
	if v858&int32(4) != 0 {
		goto L299
	} else {
		goto L304
	}
L304:
	;
	goto L302
L305:
	;
	v903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 76, 4)))
	if v903 == int32(0) {
		goto L308
	} else {
		goto L309
	}
L306:
	;
	v916 = v866
	goto L307
L307:
	;
	v921 = base.AtomicRmwCmpxchg32(m, v840, int32(4), v859, v916|v859&int32(1073741824))
	if v859 != v921 {
		goto L314
	} else {
		goto L315
	}
L308:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 76, 4))) = int32(-12)
	goto L310
L309:
	;
	goto L310
L310:
	;
	v908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 80, 4))) = v838 + int32(5232)
	if v908 != 0 {
		goto L311
	} else {
		goto L312
	}
L311:
	;
	v914 = v866 | int32(-2147483648)
	goto L313
L312:
	;
	v914 = v866
	goto L313
L313:
	;
	v916 = v914
	goto L307
L314:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 80, 4))) = int32(0)
	v925 = int32(12)
	if v858&v925 == v925 {
		goto L317
	} else {
		goto L318
	}
L315:
	;
	goto L316
L316:
	;
	if v858&int32(8) == int32(0) {
		v948 = v859
		goto L289
	} else {
		goto L321
	}
L317:
	;
	v929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 8, 4)))
	if v929 != 0 {
		v975 = v891
		goto L288
	} else {
		goto L320
	}
L318:
	;
	goto L319
L319:
	;
	v981 = int32(10)
	goto L287
L320:
	;
	goto L319
L321:
	;
	v935 = v859
	goto L290
L322:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 80, 4))) = int32(0)
	if v858&int32(4) != 0 {
		goto L323
	} else {
		goto L324
	}
L323:
	;
	v947 = int32(56)
	goto L325
L324:
	;
	v947 = int32(10)
	goto L325
L325:
	;
	v981 = v947
	goto L287
L326:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951-int32(4))), 0, 4))) = v957
	goto L328
L327:
	;
	goto L328
L328:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 72, 4))) = v957
	v963 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 80, 4))) = v963
	if v948 == v963 {
		v975 = v963
		goto L288
	} else {
		goto L329
	}
L329:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 20, 4))) = int32(0)
	v975 = int32(62)
	goto L288
L330:
	;
	v991 = int32(1024)
	v992 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838)), 68, 4)))
	if base.Ui32(v991) < base.Ui32(v992) {
		goto L334
	} else {
		goto L335
	}
L331:
	;
	v1003 = v837
	goto L332
L332:
	;
	v1005 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v836+v1003)), 0, 1))) = uint8(v1005)
	if v1003 == v1005 {
		goto L279
	} else {
		goto L339
	}
L333:
	;
	v1002 = F___pthread_mutex_unlock(m, v840)
	mBase = m.M
	v1003 = v995
	goto L332
L334:
	;
	v995 = v991
	goto L336
L335:
	;
	v995 = v992
	goto L336
L336:
	;
	if v995 == int32(0) {
		goto L333
	} else {
		goto L337
	}
L337:
	;
	if v995 == int32(0) {
		goto L333
	} else {
		goto L338
	}
L338:
	;
	v1000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838)), 64, 4)))
	base.MemoryCopy(m, v836, v1000, v995)
	goto L333
L339:
	;
	v1010 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618952, 0, 4)))
	v1017 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618956, 0, 4)))
	v1019 = F__Z21ha_storage_put_memlimP12ha_storage_tPKvmm(m, v1010, v11+int32(272), v1003+int32(1), int32(16777216)-v1017)
	mBase = m.M
	v1020 = m.ExcPending
	if v1020 != 0 {
		goto L72
	} else {
		goto L340
	}
L340:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 56, 4))) = v1019
	v1022 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 1464, 4)))
	v1023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1022)), 2484, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 60, 4))) = v1023
	if v1019 == int32(0) {
		goto L277
	} else {
		goto L341
	}
L341:
	;
	goto L278
L342:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 72, 4))) = v1071
	v1073 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 1284, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 76, 4))) = v1073
	v1075 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 1280, 4)))
	v1078 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075+int32(28))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 80, 4))) = v1078
	v1080 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 1328, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 84, 4))) = v1080
	v1082 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 1512, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 88, 8))) = v1082
	v1084 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 1432, 1))))
	v1085 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 96, 4))) = v1084 & v1085
	v1088 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 1432, 1))))
	v1091 = int32(1)
	v1092 = int32(base.Ui32(v1088)>>(uint(int32(4))%32)) & v1091
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 100, 1))) = uint8(v1092)
	v1094 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 1432, 1))))
	v1098 = int32(base.Ui32(v1094)>>(uint(v1085)%32)) & v1091
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 101, 1))) = uint8(v1098)
	v1100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 1764, 4)))
	if v1100 == int32(0) {
		goto L142
	} else {
		goto L347
	}
L343:
	;
	v1050 = v1041
	v1051 = v1045
	goto L344
L344:
	;
	v1056 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1051)), 56, 4)))
	v1061 = int32(base.Ui32(v1056)>>(uint(int32(3))%32))&int32(1) + v1050
	v1062 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1051)), 8, 4)))
	if v1062 != 0 {
		v1050 = v1061
		v1051 = v1062
		goto L344
	} else {
		goto L346
	}
L345:
	;
	v1071 = v1061
	goto L342
L346:
	;
	goto L345
L347:
	;
	v1103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1100)), 0, 1))))
	if v1103 == int32(0) {
		goto L142
	} else {
		goto L348
	}
L348:
	;
	v1106 = F_strlen(m, v1100)
	mBase = m.M
	if base.Ui32(int32(257)) <= base.Ui32(v1106) {
		goto L350
	} else {
		goto L351
	}
L349:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 104, 4))) = v1307
	if v1307 != 0 {
		goto L141
	} else {
		goto L404
	}
L350:
	;
	v1109 = int32(256)
	if (v11^v1100)&int32(3) != 0 {
		goto L358
	} else {
		goto L359
	}
L351:
	;
	goto L352
L352:
	;
	v1297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618952, 0, 4)))
	v1302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618956, 0, 4)))
	v1304 = F__Z21ha_storage_put_memlimP12ha_storage_tPKvmm(m, v1297, v1100, v1106+int32(1), int32(16777216)-v1302)
	mBase = m.M
	v1305 = m.ExcPending
	if v1305 != 0 {
		goto L72
	} else {
		goto L403
	}
L353:
	;
	v1285 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 256, 1))) = uint8(v1285)
	v1288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618952, 0, 4)))
	v1292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618956, 0, 4)))
	v1294 = F__Z21ha_storage_put_memlimP12ha_storage_tPKvmm(m, v1288, v11, int32(257), int32(16777216)-v1292)
	mBase = m.M
	v1295 = m.ExcPending
	if v1295 != 0 {
		goto L72
	} else {
		goto L402
	}
L354:
	;
	if v1276 != 0 {
		goto L399
	} else {
		goto L400
	}
L355:
	;
	v1276 = int32(0)
	v1278 = v1269
	goto L354
L356:
	;
	v1250 = v1242
	v1251 = v1243
	v1252 = v1244
	goto L393
L357:
	;
	if v1232 == int32(0) {
		v1269 = v1233
		goto L355
	} else {
		goto L392
	}
L358:
	;
	v1232 = v1109
	v1233 = v11
	v1234 = v1100
	goto L357
L359:
	;
	goto L360
L360:
	;
	if v1100&int32(3) == int32(0) {
		goto L362
	} else {
		goto L363
	}
L361:
	;
	if v1196 == int32(0) {
		v1269 = v1194
		goto L355
	} else {
		goto L383
	}
L362:
	;
	v1193 = v1109
	v1194 = v11
	v1195 = v1100
	v1196 = int32(1)
	goto L361
L363:
	;
	goto L364
L364:
	;
	goto L366
L366:
	;
	goto L367
L367:
	;
	v1126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1100)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))) = uint8(v1126)
	if v1126 == int32(0) {
		goto L368
	} else {
		goto L369
	}
L368:
	;
	v1276 = v1109
	v1278 = v11
	goto L354
L369:
	;
	goto L370
L370:
	;
	v1130 = int32(1)
	v1131 = v11 + v1130
	v1133 = int32(255)
	v1137 = v1100 + v1130
	if v1137&int32(3) == int32(0) {
		goto L371
	} else {
		goto L372
	}
L371:
	;
	v1193 = v1133
	v1194 = v1131
	v1195 = v1137
	v1196 = int32(1)
	goto L361
L372:
	;
	goto L373
L373:
	;
	v1144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1137)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1131)), 0, 1))) = uint8(v1144)
	if v1144 == int32(0) {
		v1276 = v1133
		v1278 = v1131
		goto L354
	} else {
		goto L374
	}
L374:
	;
	v1148 = int32(2)
	v1149 = v11 + v1148
	v1151 = int32(254)
	v1155 = v1100 + v1148
	if v1155&int32(3) == int32(0) {
		goto L375
	} else {
		goto L376
	}
L375:
	;
	v1193 = v1151
	v1194 = v1149
	v1195 = v1155
	v1196 = int32(1)
	goto L361
L376:
	;
	goto L377
L377:
	;
	v1162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1155)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1149)), 0, 1))) = uint8(v1162)
	if v1162 == int32(0) {
		v1276 = v1151
		v1278 = v1149
		goto L354
	} else {
		goto L378
	}
L378:
	;
	v1166 = int32(3)
	v1167 = v11 + v1166
	v1169 = int32(253)
	v1173 = v1100 + v1166
	if v1173&v1166 == int32(0) {
		goto L379
	} else {
		goto L380
	}
L379:
	;
	v1193 = v1169
	v1194 = v1167
	v1195 = v1173
	v1196 = int32(1)
	goto L361
L380:
	;
	goto L381
L381:
	;
	v1180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1173)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167)), 0, 1))) = uint8(v1180)
	if v1180 == int32(0) {
		v1276 = v1169
		v1278 = v1167
		goto L354
	} else {
		goto L382
	}
L382:
	;
	v1184 = int32(4)
	v1193 = int32(252)
	v1194 = v11 + v1184
	v1195 = v1100 + v1184
	v1196 = int32(1)
	goto L361
L383:
	;
	v1200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1195)), 0, 1))))
	if v1200 == int32(0) {
		goto L384
	} else {
		goto L385
	}
L384:
	;
	v1276 = v1193
	v1278 = v1194
	goto L354
L385:
	;
	goto L386
L386:
	;
	if base.Ui32(v1193) < base.Ui32(int32(4)) {
		v1232 = v1193
		v1233 = v1194
		v1234 = v1195
		goto L357
	} else {
		goto L387
	}
L387:
	;
	v1207 = v1193
	v1208 = v1194
	v1209 = v1195
	goto L388
L388:
	;
	v1214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1209)), 0, 4)))
	v1217 = int32(-2139062144)
	if (int32(16843008)-v1214|v1214)&v1217 != v1217 {
		v1242 = v1207
		v1243 = v1208
		v1244 = v1209
		goto L356
	} else {
		goto L390
	}
L389:
	;
	v1232 = v1227
	v1233 = v1223
	v1234 = v1225
	goto L357
L390:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1208)), 0, 4))) = v1214
	v1222 = int32(4)
	v1223 = v1208 + v1222
	v1225 = v1209 + v1222
	v1227 = v1207 - v1222
	if base.Ui32(int32(3)) < base.Ui32(v1227) {
		v1207 = v1227
		v1208 = v1223
		v1209 = v1225
		goto L388
	} else {
		goto L391
	}
L391:
	;
	goto L389
L392:
	;
	v1242 = v1232
	v1243 = v1233
	v1244 = v1234
	goto L356
L393:
	;
	v1256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1252)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1251)), 0, 1))) = uint8(v1256)
	if v1256 == int32(0) {
		goto L395
	} else {
		goto L396
	}
L394:
	;
	v1269 = v1261
	goto L355
L395:
	;
	v1276 = v1250
	v1278 = v1251
	goto L354
L396:
	;
	goto L397
L397:
	;
	v1260 = int32(1)
	v1261 = v1251 + v1260
	v1265 = v1250 - v1260
	if v1265 != 0 {
		v1250 = v1265
		v1251 = v1261
		v1252 = v1252 + v1260
		goto L393
	} else {
		goto L398
	}
L398:
	;
	goto L394
L399:
	;
	base.MemoryFill(m, v1278, int32(0), v1276)
	goto L401
L400:
	;
	goto L401
L401:
	;
	goto L353
L402:
	;
	v1307 = v1294
	goto L349
L403:
	;
	v1307 = v1304
	goto L349
L404:
	;
	goto L277
L405:
	;
	v1354 = F___pthread_mutex_unlock(m, v262)
	mBase = m.M
	goto L406
L406:
	;
	goto L78
L408:
	;
	goto L77
L409:
	;
	v1391 = int32(27585408)
	goto L413
L410:
	;
	{
		m.ExcTag = uint32(v1387)
		m.ExcVals[0] = uint64(v1388)
		m.ExcPending = 1
	}
	goto L48
L412:
	;
	goto L410
L413:
	;
	v1401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 4, 4)))
	v1402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 0, 4)))
	v1403 = int32(1)
	v1407 = v1402 & int32(2147483647)
	if v1407 != v1403 {
		goto L415
	} else {
		goto L416
	}
L414:
	;
	if v1414 != 0 {
		goto L422
	} else {
		goto L423
	}
L415:
	;
	v1410 = v1402 - v1403
	goto L417
L416:
	;
	v1410 = int32(0)
	goto L417
L417:
	;
	if v1407 != int32(2147483647) {
		goto L418
	} else {
		goto L419
	}
L418:
	;
	v1414 = v1410
	goto L420
L419:
	;
	v1414 = int32(0)
	goto L420
L420:
	;
	v1416 = base.AtomicRmwCmpxchg32(m, v1391, int32(0), v1402, v1414)
	if v1416 != v1402 {
		goto L413
	} else {
		goto L421
	}
L421:
	;
	goto L414
L422:
	;
	goto L412
L423:
	;
	v1418 = int32(0)
	if base.B2i32(v1401 == v1418)&base.B2i32(v1418 <= v1402) != 0 {
		goto L422
	} else {
		goto L424
	}
L424:
	;
	F___wasilibc_futex_wake_wasix(m, v1391, v1407)
	mBase = m.M
	goto L422
L425:
	;
	v1428 = int32(27585408)
	goto L429
L426:
	;
	v1468 = m.G0
	v1469 = int32(16)
	v1470 = v1468 - v1469
	m.G0 = v1470
	v1473 = F___clock_gettime(m, int32(1), v1470)
	mBase = m.M
	v1474 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1470)), 0, 8)))
	v1475 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1470)), 8, 4))))
	m.G0 = v1470 + v1469
	v1481 = v1475 + v1474*int64(1000000000)
	goto L441
L428:
	;
	goto L426
L429:
	;
	v1438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 4, 4)))
	v1439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 0, 4)))
	v1440 = int32(1)
	v1444 = v1439 & int32(2147483647)
	if v1444 != v1440 {
		goto L431
	} else {
		goto L432
	}
L430:
	;
	if v1451 != 0 {
		goto L438
	} else {
		goto L439
	}
L431:
	;
	v1447 = v1439 - v1440
	goto L433
L432:
	;
	v1447 = int32(0)
	goto L433
L433:
	;
	if v1444 != int32(2147483647) {
		goto L434
	} else {
		goto L435
	}
L434:
	;
	v1451 = v1447
	goto L436
L435:
	;
	v1451 = int32(0)
	goto L436
L436:
	;
	v1453 = base.AtomicRmwCmpxchg32(m, v1428, int32(0), v1439, v1451)
	if v1453 != v1439 {
		goto L429
	} else {
		goto L437
	}
L437:
	;
	goto L430
L438:
	;
	goto L428
L439:
	;
	v1455 = int32(0)
	if base.B2i32(v1438 == v1455)&base.B2i32(v1455 <= v1439) != 0 {
		goto L438
	} else {
		goto L440
	}
L440:
	;
	F___wasilibc_futex_wake_wasix(m, v1428, v1444)
	mBase = m.M
	goto L438
L441:
	;
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27617496), int32(0), 8))), uint64(v1481))
	v1485 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27618960, 0, 1))))
	v1486 = v1485
	goto L32
L442:
	;
	v1494 = int32(27617464)
	goto L446
L443:
	;
	m.G0 = v11 + int32(1312)
	return v1486 & int32(1)
L445:
	;
	goto L443
L446:
	;
	v1504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617464, 4, 4)))
	v1505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617464, 0, 4)))
	v1506 = int32(1)
	v1510 = v1505 & int32(2147483647)
	if v1510 != v1506 {
		goto L448
	} else {
		goto L449
	}
L447:
	;
	if v1517 != 0 {
		goto L455
	} else {
		goto L456
	}
L448:
	;
	v1513 = v1505 - v1506
	goto L450
L449:
	;
	v1513 = int32(0)
	goto L450
L450:
	;
	if v1510 != int32(2147483647) {
		goto L451
	} else {
		goto L452
	}
L451:
	;
	v1517 = v1513
	goto L453
L452:
	;
	v1517 = int32(0)
	goto L453
L453:
	;
	v1519 = base.AtomicRmwCmpxchg32(m, v1494, int32(0), v1505, v1517)
	if v1519 != v1505 {
		goto L446
	} else {
		goto L454
	}
L454:
	;
	goto L447
L455:
	;
	goto L445
L456:
	;
	v1521 = int32(0)
	if base.B2i32(v1504 == v1521)&base.B2i32(v1521 <= v1505) != 0 {
		goto L455
	} else {
		goto L457
	}
L457:
	;
	F___wasilibc_futex_wake_wasix(m, v1494, v1510)
	mBase = m.M
	goto L455
}

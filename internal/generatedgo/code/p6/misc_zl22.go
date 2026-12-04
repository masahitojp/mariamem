package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL22bka_range_seq_key_infoPvPjS0_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 568, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v5
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 564, 4)))
	if v7 == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
		return
	} else {
		v13 = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = (base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v7-v13))%64))^int32(-1))<<(uint(v13)%32) | v13
		return
	}
}
func F__ZL22fts_config_fetch_valuePvS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v37 int32
	_ = v37
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(28))), 0, 1))))
	if v8 == int32(1) {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 20, 4)))
		if v11 != int32(-1) {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v16 = v14 - int32(1)
			if base.Ui32(v11) < base.Ui32(v16) {
				v18 = v11
			} else {
				v18 = v16
			}
			if v18 != 0 {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4)))
				base.MemoryCopy(m, v19, v20, v18)
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v18
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v18)), 0, 1))) = uint8(v25)
		} else {
		}
		return int32(1)
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8745345), int32(8704747), int32(51))
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZL22get_best_ror_intersectPK5PARAMP8SEL_TREEdPbb(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int64
	_ = v71
	var v72 int64
	_ = v72
	var v80 int32
	_ = v80
	var v83 int64
	_ = v83
	var v84 int64
	_ = v84
	var v91 int32
	_ = v91
	var v92 int64
	_ = v92
	var v93 int64
	_ = v93
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int64
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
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
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v174 int32
	_ = v174
	var v176 int64
	_ = v176
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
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
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v230 int64
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v293 int64
	_ = v293
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v300 int64
	_ = v300
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int64
	_ = v306
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v340 int32
	_ = v340
	var v342 int64
	_ = v342
	var v346 int32
	_ = v346
	var v347 float64
	_ = v347
	var v349 float64
	_ = v349
	var v350 float64
	_ = v350
	var v352 float64
	_ = v352
	var v353 float64
	_ = v353
	var v355 float64
	_ = v355
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v381 int32
	_ = v381
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v434, v434__h uint64
	_, _ = v434, v434__h
	var v437 int32
	_ = v437
	var v438 int64
	_ = v438
	var v443 int32
	_ = v443
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v476, v476__h uint64
	_, _ = v476, v476__h
	var v479 int32
	_ = v479
	var v480 int64
	_ = v480
	var v485 int32
	_ = v485
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v525 float64
	_ = v525
	var v527 int32
	_ = v527
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v549 int32
	_ = v549
	var v553 int32
	_ = v553
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v600 int32
	_ = v600
	var v603 int32
	_ = v603
	var v606 int32
	_ = v606
	var v609 int32
	_ = v609
	var v613 int32
	_ = v613
	var v616 int32
	_ = v616
	var v620 int64
	_ = v620
	var v623 int32
	_ = v623
	var v629 int32
	_ = v629
	var v632 int32
	_ = v632
	var v640 int32
	_ = v640
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v665 int32
	_ = v665
	var v671 int32
	_ = v671
	var v674 int32
	_ = v674
	var v681 int32
	_ = v681
	var v690 int32
	_ = v690
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v699 int32
	_ = v699
	var v702 int32
	_ = v702
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v711 int32
	_ = v711
	var v713 int32
	_ = v713
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v740 int32
	_ = v740
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v769 float64
	_ = v769
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v780 int32
	_ = v780
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	var v789 float64
	_ = v789
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v799 int32
	_ = v799
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v807 int32
	_ = v807
	var v811 int32
	_ = v811
	var v814 int32
	_ = v814
	var v815 float64
	_ = v815
	var v817 int32
	_ = v817
	var v822 int32
	_ = v822
	var v827 int32
	_ = v827
	var v828 int32
	_ = v828
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v852 int32
	_ = v852
	var v853 int32
	_ = v853
	var v854 int32
	_ = v854
	var v858 int32
	_ = v858
	var v860 int32
	_ = v860
	var v862 int32
	_ = v862
	var v869 int32
	_ = v869
	var v871 int32
	_ = v871
	var v873 int32
	_ = v873
	var v874 int32
	_ = v874
	var v880 int32
	_ = v880
	var v883 int32
	_ = v883
	var v885 int32
	_ = v885
	var v887 int32
	_ = v887
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v899 int32
	_ = v899
	var v903 int32
	_ = v903
	var v904, v904__h uint64
	_, _ = v904, v904__h
	var v907 int32
	_ = v907
	var v912 int32
	_ = v912
	var v916 int32
	_ = v916
	var v919 int32
	_ = v919
	var v929 int32
	_ = v929
	var v932 int32
	_ = v932
	var v940 int64
	_ = v940
	var v942 int32
	_ = v942
	var v943 int32
	_ = v943
	var v945 int32
	_ = v945
	var v949 int32
	_ = v949
	var v952 int32
	_ = v952
	var v961 int64
	_ = v961
	var v962 int64
	_ = v962
	var v963 int64
	_ = v963
	var v969 int32
	_ = v969
	var v970 int64
	_ = v970
	var v971 int64
	_ = v971
	var v976 float64
	_ = v976
	var v978 int32
	_ = v978
	var v980 int64
	_ = v980
	var v982 float64
	_ = v982
	var v984 float64
	_ = v984
	var v986 int32
	_ = v986
	var v988 int32
	_ = v988
	var v992 int32
	_ = v992
	var v993 int32
	_ = v993
	var v994 int32
	_ = v994
	var v997 int32
	_ = v997
	var v1000 int32
	_ = v1000
	var v1003 int32
	_ = v1003
	var v1007 int32
	_ = v1007
	var v1009 int32
	_ = v1009
	var v1010 int32
	_ = v1010
	var v1011 int32
	_ = v1011
	var v1013 int32
	_ = v1013
	var v1014 int32
	_ = v1014
	var v1022 int32
	_ = v1022
	var v1023 int32
	_ = v1023
	var v1026 int32
	_ = v1026
	var v1027 int32
	_ = v1027
	var v1028 int32
	_ = v1028
	var v1029 int32
	_ = v1029
	var v1031 int32
	_ = v1031
	var v1033 int32
	_ = v1033
	var v1034 int32
	_ = v1034
	var v1036 int32
	_ = v1036
	var v1048 int32
	_ = v1048
	var v1049 int32
	_ = v1049
	var v1050 int32
	_ = v1050
	var v1051 int32
	_ = v1051
	var v1053 int32
	_ = v1053
	var v1054 int32
	_ = v1054
	var v1055 int32
	_ = v1055
	var v1059 int32
	_ = v1059
	var v1061 int32
	_ = v1061
	var v1063 int32
	_ = v1063
	var v1070 int32
	_ = v1070
	var v1072 int32
	_ = v1072
	var v1074 int32
	_ = v1074
	var v1075 int32
	_ = v1075
	var v1081 int32
	_ = v1081
	var v1084 int32
	_ = v1084
	var v1086 int32
	_ = v1086
	var v1088 int32
	_ = v1088
	var v1089 int32
	_ = v1089
	var v1090 int32
	_ = v1090
	var v1094 int32
	_ = v1094
	var v1095 int32
	_ = v1095
	var v1100 int32
	_ = v1100
	var v1104 int32
	_ = v1104
	var v1105, v1105__h uint64
	_, _ = v1105, v1105__h
	var v1108 int32
	_ = v1108
	var v1113 int32
	_ = v1113
	var v1117 int32
	_ = v1117
	var v1120 int32
	_ = v1120
	var v1130 int32
	_ = v1130
	var v1133 int32
	_ = v1133
	var v1141 int64
	_ = v1141
	var v1143 int32
	_ = v1143
	var v1144 int32
	_ = v1144
	var v1146 int32
	_ = v1146
	var v1150 int32
	_ = v1150
	var v1153 int32
	_ = v1153
	var v1162 int64
	_ = v1162
	var v1163 int64
	_ = v1163
	var v1164 int64
	_ = v1164
	var v1170 int32
	_ = v1170
	var v1171 int64
	_ = v1171
	var v1172 int64
	_ = v1172
	var v1177 float64
	_ = v1177
	var v1179 int32
	_ = v1179
	var v1181 int64
	_ = v1181
	var v1183 float64
	_ = v1183
	var v1185 float64
	_ = v1185
	var v1187 int32
	_ = v1187
	var v1192 int32
	_ = v1192
	var v1193 int32
	_ = v1193
	var v1196 int32
	_ = v1196
	var v1197 int32
	_ = v1197
	var v1198 int32
	_ = v1198
	var v1203 int32
	_ = v1203
	var v1206 int32
	_ = v1206
	var v1209 int32
	_ = v1209
	var v1212 int32
	_ = v1212
	var v1216 int32
	_ = v1216
	var v1219 int32
	_ = v1219
	var v1223 int64
	_ = v1223
	var v1226 int32
	_ = v1226
	var v1232 int32
	_ = v1232
	var v1235 int32
	_ = v1235
	var v1239 int32
	_ = v1239
	var v1246 int32
	_ = v1246
	var v1249 int32
	_ = v1249
	var v1252 int32
	_ = v1252
	var v1255 int32
	_ = v1255
	var v1258 int32
	_ = v1258
	var v1261 int32
	_ = v1261
	var v1264 int32
	_ = v1264
	var v1270 int32
	_ = v1270
	var v1279 int32
	_ = v1279
	var v1280 int32
	_ = v1280
	var v1282 int32
	_ = v1282
	var v1283 int32
	_ = v1283
	var v1286 float64
	_ = v1286
	var v1288 int32
	_ = v1288
	var v1291 int32
	_ = v1291
	var v1299 int32
	_ = v1299
	var v1304 int32
	_ = v1304
	var v1305 int32
	_ = v1305
	var v1307 float64
	_ = v1307
	var v1308 int32
	_ = v1308
	var v1309 int32
	_ = v1309
	var v1311 int32
	_ = v1311
	var v1315 int32
	_ = v1315
	var v1318 int32
	_ = v1318
	var v1319 int32
	_ = v1319
	var v1322 int32
	_ = v1322
	var v1323 int32
	_ = v1323
	var v1331 int32
	_ = v1331
	var v1332 int32
	_ = v1332
	var v1336 int32
	_ = v1336
	var v1337 int32
	_ = v1337
	var v1338 int32
	_ = v1338
	var v1342 int32
	_ = v1342
	var v1344 float64
	_ = v1344
	var v1347 int32
	_ = v1347
	var v1348 int32
	_ = v1348
	var v1350 int32
	_ = v1350
	var v1351 int32
	_ = v1351
	var v1353 float64
	_ = v1353
	var v1354 float64
	_ = v1354
	var v1356 float64
	_ = v1356
	var v1360 int32
	_ = v1360
	var v1370 int32
	_ = v1370
	var v1372 int32
	_ = v1372
	var v1373 int32
	_ = v1373
	var v1376 int32
	_ = v1376
	var v1379 int32
	_ = v1379
	var v1380 int32
	_ = v1380
	var v1381 int32
	_ = v1381
	var v1382 int32
	_ = v1382
	var v1386 float64
	_ = v1386
	var v1389 float64
	_ = v1389
	var v1391 int32
	_ = v1391
	var v1393 int32
	_ = v1393
	var v1396 int32
	_ = v1396
	var v1399 int64
	_ = v1399
	var v1400 int32
	_ = v1400
	var v1401 int64
	_ = v1401
	var v1405 float64
	_ = v1405
	var v1408 int32
	_ = v1408
	var v1414 int32
	_ = v1414
	var v1415 int32
	_ = v1415
	var v1417 float64
	_ = v1417
	var v1418 int32
	_ = v1418
	var v1419 int32
	_ = v1419
	var v1421 int32
	_ = v1421
	var v1422 int32
	_ = v1422
	var v1423 int32
	_ = v1423
	var v1426 int32
	_ = v1426
	var v1427 int32
	_ = v1427
	var v1428 int32
	_ = v1428
	var v1433 int32
	_ = v1433
	var v1434 int32
	_ = v1434
	var v1439 int32
	_ = v1439
	var v1440 int32
	_ = v1440
	var v1441 int32
	_ = v1441
	var v1454 int32
	_ = v1454
	var v1455 int64
	_ = v1455
	var v1458 int32
	_ = v1458
	var v1459 int32
	_ = v1459
	var v1463 int32
	_ = v1463
	var v1468 int32
	_ = v1468
	var v1469 int32
	_ = v1469
	var v1474 int32
	_ = v1474
	var v1483 int32
	_ = v1483
	var v1484 int32
	_ = v1484
	var v1489 int32
	_ = v1489
	var v1490 int32
	_ = v1490
	var v1493 int32
	_ = v1493
	var v1494 int32
	_ = v1494
	var v1509 int32
	_ = v1509
	var v1510 int64
	_ = v1510
	var v1515 int32
	_ = v1515
	var v1516 int32
	_ = v1516
	var v1532 int32
	_ = v1532
	var v1533 int64
	_ = v1533
	var v1536 int32
	_ = v1536
	var v1537 int32
	_ = v1537
	var v1541 int32
	_ = v1541
	var v1542 float64
	_ = v1542
	var v1544 int32
	_ = v1544
	var v1547 int32
	_ = v1547
	var v1550 int32
	_ = v1550
	var v1554 int32
	_ = v1554
	var v1575 int32
	_ = v1575
	var v1591 int32
	_ = v1591
	var v1595 int32
	_ = v1595
	var v1596 int32
	_ = v1596
	var v1597 int32
	_ = v1597
	var v1600 int32
	_ = v1600
	var v1625 int32
	_ = v1625
	var v1626 int64
	_ = v1626
	var v1631 int32
	_ = v1631
	var v1632 int32
	_ = v1632
	var v1641 int32
	_ = v1641
	var v1660 int32
	_ = v1660
	var v1663 int32
	_ = v1663
	var v1667 int32
	_ = v1667
	var v1673 int32
	_ = v1673
	v6 = int32(0)
	v25 = m.G0
	v27 = v25 + int32(-64)
	m.G0 = v27
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 10300, 4)))
	if v30 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	goto L12
L2:
	;
	v40 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 44, 1))) = uint8(v40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 32, 4))) = int32(16259480)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 4))) = v44
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 36, 4))) = v44
	if v44 == v40 {
		goto L1
	} else {
		goto L7
	}
L3:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 36, 4)))
	if v31 == int32(0) {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v34 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 44, 1))) = uint8(v34)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 36, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 32, 4))) = int32(16259480)
	goto L1
L6:
	;
	goto L5
L7:
	;
	v50 = F__ZN11Json_writer10add_memberEPKc(m, v44, int32(8455698))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	F__ZN11Json_writer12start_objectEv(m, v44)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	goto L1
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 32, 4))) = int32(16259480)
	v1660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 36, 4)))
	if v1660 == int32(0) {
		goto L409
	} else {
		goto L410
	}
L12:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 144, 4)))
	v59 = int32(21)
	v60 = int32(0)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 1188, 4)))
	if v64 == v60 {
		v97 = v60
		goto L16
	} else {
		goto L17
	}
L13:
	;
	v1641 = v6
	goto L11
L14:
	;
	v1625 = int32(m.ExcTag)
	v1626 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v27
	v1631 = F__ZN18Json_writer_objectD2Ev(m, v25+int32(-32))
	mBase = m.M
	v1632 = m.ExcPending
	if v1632 != 0 {
		goto L8
	} else {
		goto L408
	}
L15:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 31, 1))) = uint8(v101)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v103) {
		goto L26
	} else {
		goto L27
	}
L16:
	;
	v101 = v97 & int32(1)
	goto L15
L17:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 252, 27752361, 1))))
	if v69 != 0 {
		v97 = v60
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 1184, 4)))
	if v70 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 16, 8)))
	v97 = base.I32_wrap_i64(int64(base.Ui64(v93) >> (uint(v92) % 64)))
	goto L16
L20:
	;
	v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 24, 8)))
	v72 = base.I64_extend_i32_u(v59)
	if base.I32_wrap_i64(int64(base.Ui64(v71)>>(uint(v72)%64)))&int32(1) != 0 {
		v91 = v70
		v92 = v72
		goto L19
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27752604, 8, 1))))
	if v80 != int32(1) {
		v97 = v60
		goto L16
	} else {
		goto L24
	}
L23:
	;
	goto L22
L24:
	;
	v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 24, 8)))
	v84 = base.I64_extend_i32_u(v59)
	if base.I32_wrap_i64(int64(base.Ui64(v83)>>(uint(v84)%64)))&int32(1) == int32(0) {
		v97 = v60
		goto L16
	} else {
		goto L25
	}
L25:
	;
	v91 = v64
	v92 = v84
	goto L19
L26:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 392, 8)))
	if v107 == int64(0) {
		v1641 = v6
		goto L11
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v1591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 36, 4)))
	if v1591 == int32(0) {
		v1641 = v6
		goto L11
	} else {
		goto L405
	}
L29:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 1864, 1))))
	if v101|int32(base.Ui32(v111&int32(8))>>(uint(int32(3))%32)) == int32(0) {
		v1641 = v6
		goto L11
	} else {
		goto L30
	}
L30:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v123 = F_alloc_root(m, v119, v120<<(uint(int32(2))%32))
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L14
	} else {
		goto L31
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4))) = v123
	if v123 == int32(0) {
		v1641 = v6
		goto L11
	} else {
		goto L32
	}
L32:
	;
	v128 = int32(64)
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 684, 4)))
	if v131 != v128 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 112, 4)))
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v131*int32(120))), 9, 1))))
	if v141&int32(2) != 0 {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	v145 = v128
	goto L35
L35:
	;
	v158 = v6
	v162 = v123
	v167 = v6
	goto L40
L36:
	;
	v144 = v131
	goto L38
L37:
	;
	v144 = int32(64)
	goto L38
L38:
	;
	v145 = v144
	goto L35
L39:
	;
	v1641 = int32(0)
	goto L11
L40:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if base.Ui32(v158) < base.Ui32(v174) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4))) = v162
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	F_my_qsort(m, v396, v397, int32(4), int32(9626))
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L14
	} else {
		goto L72
	}
L42:
	;
	v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v176)>>(uint(base.I64_extend_i32_u(v158))%64))&int64(1)) != 0 {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	goto L44
L44:
	;
	goto L41
L45:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 4, 4)))
	v185 = v158 << (uint(int32(2)) % 32)
	v186 = l0 - int32(-64) + v185
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4)))
	if v187 == v145 {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	v381 = v162
	goto L47
L47:
	;
	v158 = v158 + int32(1)
	v162 = v381
	goto L40
L48:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+v185)), 0, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v210 = F_alloc_root(m, v208, int32(120))
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L14
	} else {
		goto L51
	}
L49:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 8, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 112, 4)))
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190+v187*int32(120))), 9, 1))))
	if v194&int32(2) == int32(0) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v200 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4))) = v199 - v200
	v158 = v158 + v200
	goto L40
L51:
	;
	if v210 == int32(0) {
		goto L39
	} else {
		goto L52
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4))) = v158
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 4, 4))) = v215
	v218 = v215 * int32(120)
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 112, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+v220)), 12, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 396, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 24, 4))) = v207
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 100, 4))) = v222 + v223
	v230 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(592)+v215<<(uint(int32(3))%32))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 16, 8))) = v230
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1132, 4)))
	v234 = F_alloc_root(m, v232, v233)
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L14
	} else {
		goto L53
	}
L53:
	;
	if v234 == int32(0) {
		goto L39
	} else {
		goto L54
	}
L54:
	;
	v239 = v210 + int32(72)
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 588, 4)))
	v243 = F_my_bitmap_init(m, v239, v234, v242)
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L14
	} else {
		goto L55
	}
L55:
	;
	if v243 != 0 {
		goto L39
	} else {
		goto L56
	}
L56:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 88, 4)))
	v251 = int32(base.Ui32(v245+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v251 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 72, 4)))
	base.MemoryFill(m, v252, int32(0), v251)
	goto L59
L58:
	;
	goto L59
L59:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 112, 4)))
	v257 = v256 + v218
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 16, 4)))
	if v258 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 72, 4)))
	v270 = v261 + int32(22)
	v271 = v258 * int32(28)
	goto L63
L61:
	;
	goto L62
L62:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 4, 4)))
	v342 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 16, 8)))
	F__ZN7handler15ha_keyread_timeEjmyy(m, v25+int32(-16), v183, v340, int32(1), v342, int64(0))
	mBase = m.M
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 120, 4)))
	v347 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 24, 8)))
	v349 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 56, 8)))
	v350 = base.F64_add(base.F64_mul(base.F64_convert_i64_u(v342), v347), v349)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 56, 8))) = v350
	v352 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 48, 8)))
	v353 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 8)))
	v355 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 48, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 104, 8))) = base.F64_add(v350, base.F64_mul(base.F64_mul(v352, v353), v355))
	if v187 == v145 {
		goto L69
	} else {
		goto L70
	}
L63:
	;
	v289 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 2))))
	v291 = v289 - int32(1)
	v293 = int64(1) << (uint(base.I64_extend_i32_u(v291)) % 64)
	v297 = int32(base.Ui32(v291)>>(uint(int32(6))%32)) << (uint(int32(3)) % 32)
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1136, 4)))
	v300 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+v298)), 0, 8)))
	if v293&v300 != int64(0) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	goto L62
L65:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
	v305 = v304 + v297
	v306 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 8))) = v306 | v293
	goto L67
L66:
	;
	goto L67
L67:
	;
	v310 = int32(28)
	v313 = v271 - v310
	if v313 != 0 {
		v270 = v270 + v310
		v271 = v313
		goto L63
	} else {
		goto L68
	}
L68:
	;
	goto L64
L69:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v361 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4))) = v360 - v361
	v158 = v158 + v361
	v167 = v210
	goto L40
L70:
	;
	goto L71
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))) = v210
	v381 = v162 + int32(4)
	goto L47
L72:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v406 = F_alloc_root(m, v402, v403<<(uint(int32(2))%32))
	mBase = m.M
	v407 = m.ExcPending
	if v407 != 0 {
		goto L14
	} else {
		goto L73
	}
L73:
	;
	v408 = int32(0)
	if v406 == v408 {
		v1641 = v408
		goto L11
	} else {
		goto L74
	}
L74:
	;
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v414 = F_alloc_root(m, v412, int32(80))
	mBase = m.M
	v415 = m.ExcPending
	if v415 != 0 {
		goto L14
	} else {
		goto L75
	}
L75:
	;
	if v414 == int32(0) {
		v1641 = v408
		goto L11
	} else {
		goto L76
	}
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 4))) = l0
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1132, 4)))
	v421 = F_alloc_root(m, v419, v420)
	mBase = m.M
	v422 = m.ExcPending
	if v422 != 0 {
		goto L14
	} else {
		goto L77
	}
L77:
	;
	if v421 == int32(0) {
		v1641 = v408
		goto L11
	} else {
		goto L78
	}
L78:
	;
	v426 = v414 + int32(8)
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 0, 4)))
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 588, 4)))
	v430 = F_my_bitmap_init(m, v426, v421, v429)
	mBase = m.M
	v431 = m.ExcPending
	if v431 != 0 {
		goto L14
	} else {
		goto L79
	}
L79:
	;
	if v430 != 0 {
		v1641 = v408
		goto L11
	} else {
		goto L80
	}
L80:
	;
	v432 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 40, 1))) = uint8(v432)
	v434, v434__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v414, int32(48), v434, v434__h)
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v438 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 392, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 72, 4))) = v432
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 32, 8))) = base.F64_convert_i64_u(v438)
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 24, 4)))
	v449 = int32(base.Ui32(v443+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v449 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 8, 4)))
	base.MemoryFill(m, v450, int32(0), v449)
	goto L83
L82:
	;
	goto L83
L83:
	;
	v453 = int32(0)
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v456 = F_alloc_root(m, v454, int32(80))
	mBase = m.M
	v457 = m.ExcPending
	if v457 != 0 {
		goto L14
	} else {
		goto L85
	}
L84:
	;
	if v495 == int32(0) {
		goto L39
	} else {
		goto L94
	}
L85:
	;
	if v456 == int32(0) {
		v495 = v453
		goto L84
	} else {
		goto L86
	}
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 4))) = l0
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1132, 4)))
	v463 = F_alloc_root(m, v461, v462)
	mBase = m.M
	v464 = m.ExcPending
	if v464 != 0 {
		goto L14
	} else {
		goto L87
	}
L87:
	;
	if v463 == int32(0) {
		v495 = v453
		goto L84
	} else {
		goto L88
	}
L88:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 4)))
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 588, 4)))
	v472 = F_my_bitmap_init(m, v456+int32(8), v463, v471)
	mBase = m.M
	v473 = m.ExcPending
	if v473 != 0 {
		goto L14
	} else {
		goto L89
	}
L89:
	;
	if v472 != 0 {
		v495 = v453
		goto L84
	} else {
		goto L90
	}
L90:
	;
	v474 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 40, 1))) = uint8(v474)
	v476, v476__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v456, int32(48), v476, v476__h)
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v480 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 392, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 72, 4))) = v474
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 32, 8))) = base.F64_convert_i64_u(v480)
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 24, 4)))
	v491 = int32(base.Ui32(v485+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v491 != 0 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 8, 4)))
	base.MemoryFill(m, v492, int32(0), v491)
	goto L93
L92:
	;
	goto L93
L93:
	;
	v495 = v456
	goto L84
L94:
	;
	v503 = F__ZN17Json_writer_arrayC2EP3THDPKc(m, v25+int32(-16), v29, int32(8482197))
	mBase = m.M
	v504 = m.ExcPending
	if v504 != 0 {
		goto L14
	} else {
		goto L95
	}
L95:
	;
	v505 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 30, 1))) = uint8(v505)
	v508 = v495 + int32(8)
	v510 = v25 + int32(-48)
	v522 = v411
	v524 = v406
	v525 = float64(1.7976931348623157e+308)
	v527 = v406
	goto L96
L96:
	;
	goto L99
L98:
	;
	v522 = v522 + int32(4)
	v524 = v1541
	v525 = v1542
	v527 = v1544
	goto L96
L99:
	;
	goto L103
L100:
	;
	goto L98
L101:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v1575 = m.ExcPending
	if v1575 != 0 {
		goto L14
	} else {
		goto L404
	}
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = int32(16259480)
	v1547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4)))
	if v1547 == int32(0) {
		goto L98
	} else {
		goto L401
	}
L103:
	;
	goto L106
L105:
	;
	v1532 = int32(m.ExcTag)
	v1533 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v27
	v1536 = F__ZN17Json_writer_arrayD2Ev(m, v503)
	mBase = m.M
	v1537 = m.ExcPending
	if v1537 != 0 {
		goto L101
	} else {
		goto L397
	}
L106:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	if v522 == v536 {
		goto L110
	} else {
		goto L111
	}
L108:
	;
	v1509 = int32(m.ExcTag)
	v1510 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v27
	v1515 = F__ZN18Json_writer_objectD2Ev(m, v25+int32(-52))
	mBase = m.M
	v1516 = m.ExcPending
	if v1516 != 0 {
		goto L105
	} else {
		goto L396
	}
L109:
	;
	v1489 = F__ZN18Json_writer_object3addEPKcb(m, v25+int32(-52), int32(8567998), int32(0))
	mBase = m.M
	v1490 = m.ExcPending
	if v1490 != 0 {
		goto L108
	} else {
		goto L394
	}
L110:
	;
	v1011 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 4, 4)))
	if v1011 != 0 {
		goto L248
	} else {
		goto L249
	}
L111:
	;
	v538 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 40, 1))))
	if v538 != 0 {
		goto L110
	} else {
		goto L112
	}
L112:
	;
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 10300, 4)))
	if v539 != 0 {
		goto L116
	} else {
		goto L117
	}
L113:
	;
	v589 = v25 + int32(-33)
	v592 = int32(0)
	if v587 == int32(64) {
		goto L137
	} else {
		goto L138
	}
L114:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 0, 4)))
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 4, 4)))
	v585 = v581
	v587 = v583
	goto L113
L115:
	;
	v549 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 1))) = uint8(v549)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = int32(16259480)
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4))) = v553
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4))) = v553
	if v553 == v549 {
		goto L114
	} else {
		goto L120
	}
L116:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 36, 4)))
	if v540 == int32(0) {
		goto L115
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	v543 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 8, 1))) = uint8(v543)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = int32(16259480)
	goto L114
L119:
	;
	goto L118
L120:
	;
	goto L121
L121:
	;
	F__ZN11Json_writer12start_objectEv(m, v553)
	mBase = m.M
	v559 = m.ExcPending
	if v559 != 0 {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 0, 4)))
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 4, 4)))
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4)))
	if v563 == int32(0) {
		v585 = v560
		v587 = v562
		goto L113
	} else {
		goto L125
	}
L123:
	;
	goto L105
L124:
	;
	goto L122
L125:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 112, 4)))
	v568 = F__ZN11Json_writer10add_memberEPKc(m, v563, int32(8421124))
	mBase = m.M
	v569 = m.ExcPending
	if v569 != 0 {
		goto L108
	} else {
		goto L126
	}
L126:
	;
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
	v573 = v566 + v562*int32(120)
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 56, 4)))
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 60, 4)))
	F__ZN11Json_writer7add_strEPKcm(m, v570, v574, v575)
	mBase = m.M
	v577 = m.ExcPending
	if v577 != 0 {
		goto L108
	} else {
		goto L127
	}
L127:
	;
	goto L114
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = int32(16259480)
	v1000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4)))
	if v1000 == int32(0) {
		goto L240
	} else {
		goto L241
	}
L129:
	;
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4)))
	if v766 == int32(0) {
		goto L187
	} else {
		goto L188
	}
L130:
	;
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4)))
	if v746 == int32(0) {
		v1541 = v524
		v1542 = v525
		v1544 = v527
		goto L102
	} else {
		goto L181
	}
L131:
	;
	v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 0, 4)))
	v717 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 31, 1))))
	v718 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 30, 1))))
	v724 = F__ZL17ror_intersect_addP18ROR_INTERSECT_INFOP16st_ror_scan_infoP18Json_writer_objectbb(m, v414, v713, v25+int32(-52), int32(0), v717&(v718^int32(-1))&int32(1))
	mBase = m.M
	v725 = m.ExcPending
	if v725 != 0 {
		goto L108
	} else {
		goto L173
	}
L132:
	;
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4)))
	if v702 == int32(0) {
		goto L131
	} else {
		goto L170
	}
L133:
	;
	switch v699 - int32(1) {
	case 0:
		goto L132
	case 1:
		goto L130
	case 2:
		goto L128
	default:
		goto L131
	}
L134:
	;
	v674 = int32(1)
	if (v658^int32(-1)|v656)&v674 != 0 {
		goto L158
	} else {
		goto L159
	}
L135:
	;
	v665 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 18, 1))))
	if v665&int32(32) == int32(0) {
		goto L155
	} else {
		goto L156
	}
L136:
	;
	if v658 == int32(0) {
		goto L134
	} else {
		goto L153
	}
L137:
	;
	v656 = v592
	v657 = v592
	v658 = v592
	goto L136
L138:
	;
	goto L139
L139:
	;
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585+int32(144))), 0, 4)))
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600+int32(1184))), 0, 4)))
	if v603 == int32(0) {
		v656 = v592
		v657 = v592
		v658 = v592
		goto L136
	} else {
		goto L140
	}
L140:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 72, 4)))
	if v606 == int32(0) {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v620 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 56, 8)))
	if v620 == int64(0) {
		goto L146
	} else {
		goto L147
	}
L142:
	;
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 68, 4)))
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609+v587<<(uint(int32(2))%32))), 0, 4)))
	if v613 == int32(0) {
		goto L141
	} else {
		goto L143
	}
L143:
	;
	v616 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 26, 1))))
	if v616&int32(32) != 0 {
		goto L135
	} else {
		goto L144
	}
L144:
	;
	goto L141
L145:
	;
	v650 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v647)), 18, 1))))
	v656 = int32(base.Ui32(v650&int32(32)) >> (uint(int32(5)) % 32))
	v657 = v649
	v658 = v648
	goto L136
L146:
	;
	v640 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 26, 1))))
	if v640&int32(32) == int32(0) {
		goto L150
	} else {
		goto L151
	}
L147:
	;
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 68, 4)))
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623+base.I32_wrap_i64(base.I64_ctz(v620))<<(uint(int32(2))%32))), 0, 4)))
	if v629 == int32(0) {
		goto L146
	} else {
		goto L148
	}
L148:
	;
	v632 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 26, 1))))
	if v632&int32(32) == int32(0) {
		goto L146
	} else {
		goto L149
	}
L149:
	;
	v647 = v629
	v648 = int32(1)
	v649 = int32(0)
	goto L145
L150:
	;
	v656 = int32(0)
	v657 = v592
	v658 = v592
	goto L136
L151:
	;
	goto L152
L152:
	;
	v647 = v603
	v648 = v592
	v649 = int32(1)
	goto L145
L153:
	;
	if v656 == int32(0) {
		goto L134
	} else {
		goto L154
	}
L154:
	;
	v699 = int32(2)
	goto L133
L155:
	;
	v699 = int32(2)
	goto L133
L156:
	;
	goto L157
L157:
	;
	v671 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 1))) = uint8(v671)
	v699 = v671
	goto L133
L158:
	;
	if v656&v657 != 0 {
		goto L161
	} else {
		goto L162
	}
L159:
	;
	v693 = v674
	goto L160
L160:
	;
	v699 = v693
	goto L133
L161:
	;
	v681 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 1))) = uint8(v681)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(-34))), 0, 1))) = uint8(v681)
	v699 = int32(4)
	goto L133
L162:
	;
	goto L163
L163:
	;
	if v656&int32(1) != 0 {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v690 = int32(0)
	goto L166
L165:
	;
	v690 = int32(3)
	goto L166
L166:
	;
	if v657 != 0 {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	v692 = v690
	goto L169
L168:
	;
	v692 = int32(0)
	goto L169
L169:
	;
	v693 = v692
	goto L160
L170:
	;
	v706 = F__ZN11Json_writer10add_memberEPKc(m, v702, int32(8624848))
	mBase = m.M
	v707 = m.ExcPending
	if v707 != 0 {
		goto L108
	} else {
		goto L171
	}
L171:
	;
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
	F__ZN11Json_writer7add_strEPKc(m, v708, int32(8445208))
	mBase = m.M
	v711 = m.ExcPending
	if v711 != 0 {
		goto L108
	} else {
		goto L172
	}
L172:
	;
	goto L131
L173:
	;
	if v724 != 0 {
		goto L129
	} else {
		goto L174
	}
L174:
	;
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4)))
	if v726 == int32(0) {
		v1541 = v524
		v1542 = v525
		v1544 = v527
		goto L102
	} else {
		goto L175
	}
L175:
	;
	v730 = F__ZN11Json_writer10add_memberEPKc(m, v726, int32(8647327))
	mBase = m.M
	v731 = m.ExcPending
	if v731 != 0 {
		goto L108
	} else {
		goto L176
	}
L176:
	;
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
	F__ZN11Json_writer8add_boolEb(m, v732, int32(0))
	mBase = m.M
	v735 = m.ExcPending
	if v735 != 0 {
		goto L108
	} else {
		goto L177
	}
L177:
	;
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4)))
	if v736 == int32(0) {
		v1541 = v524
		v1542 = v525
		v1544 = v527
		goto L102
	} else {
		goto L178
	}
L178:
	;
	v740 = F__ZN11Json_writer10add_memberEPKc(m, v736, int32(8624848))
	mBase = m.M
	v741 = m.ExcPending
	if v741 != 0 {
		goto L108
	} else {
		goto L179
	}
L179:
	;
	v742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
	F__ZN11Json_writer7add_strEPKc(m, v742, int32(8455807))
	mBase = m.M
	v745 = m.ExcPending
	if v745 != 0 {
		goto L108
	} else {
		goto L180
	}
L180:
	;
	v1541 = v524
	v1542 = v525
	v1544 = v527
	goto L102
L181:
	;
	v750 = F__ZN11Json_writer10add_memberEPKc(m, v746, int32(8647327))
	mBase = m.M
	v751 = m.ExcPending
	if v751 != 0 {
		goto L108
	} else {
		goto L182
	}
L182:
	;
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
	F__ZN11Json_writer8add_boolEb(m, v752, int32(0))
	mBase = m.M
	v755 = m.ExcPending
	if v755 != 0 {
		goto L108
	} else {
		goto L183
	}
L183:
	;
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4)))
	if v756 == int32(0) {
		v1541 = v524
		v1542 = v525
		v1544 = v527
		goto L102
	} else {
		goto L184
	}
L184:
	;
	v760 = F__ZN11Json_writer10add_memberEPKc(m, v756, int32(8624848))
	mBase = m.M
	v761 = m.ExcPending
	if v761 != 0 {
		goto L108
	} else {
		goto L185
	}
L185:
	;
	v762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
	F__ZN11Json_writer7add_strEPKc(m, v762, int32(8445208))
	mBase = m.M
	v765 = m.ExcPending
	if v765 != 0 {
		goto L108
	} else {
		goto L186
	}
L186:
	;
	v1541 = v524
	v1542 = v525
	v1544 = v527
	goto L102
L187:
	;
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4))) = v811
	v814 = v527 + int32(4)
	v815 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 64, 8)))
	if base.F64_lt(v815, v525) != 0 {
		goto L200
	} else {
		goto L201
	}
L188:
	;
	v769 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 64, 8)))
	v771 = F__ZN11Json_writer10add_memberEPKc(m, v766, int32(8435837))
	mBase = m.M
	v772 = m.ExcPending
	if v772 != 0 {
		goto L108
	} else {
		goto L189
	}
L189:
	;
	v773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
	F__ZN11Json_writer10add_doubleEd(m, v773, v769)
	mBase = m.M
	v775 = m.ExcPending
	if v775 != 0 {
		goto L108
	} else {
		goto L190
	}
L190:
	;
	v776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4)))
	if v776 == int32(0) {
		goto L187
	} else {
		goto L191
	}
L191:
	;
	v780 = F__ZN11Json_writer10add_memberEPKc(m, v776, int32(8647327))
	mBase = m.M
	v781 = m.ExcPending
	if v781 != 0 {
		goto L108
	} else {
		goto L192
	}
L192:
	;
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
	F__ZN11Json_writer8add_boolEb(m, v782, int32(1))
	mBase = m.M
	v785 = m.ExcPending
	if v785 != 0 {
		goto L108
	} else {
		goto L193
	}
L193:
	;
	v786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4)))
	if v786 == int32(0) {
		goto L187
	} else {
		goto L194
	}
L194:
	;
	v789 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 32, 8)))
	v791 = F__ZN11Json_writer10add_memberEPKc(m, v786, int32(8422372))
	mBase = m.M
	v792 = m.ExcPending
	if v792 != 0 {
		goto L108
	} else {
		goto L195
	}
L195:
	;
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
	F__ZN11Json_writer10add_doubleEd(m, v793, v789)
	mBase = m.M
	v795 = m.ExcPending
	if v795 != 0 {
		goto L108
	} else {
		goto L196
	}
L196:
	;
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4)))
	if v796 == int32(0) {
		goto L187
	} else {
		goto L197
	}
L197:
	;
	v799 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 40, 1))))
	v801 = F__ZN11Json_writer10add_memberEPKc(m, v796, int32(8419436))
	mBase = m.M
	v802 = m.ExcPending
	if v802 != 0 {
		goto L108
	} else {
		goto L198
	}
L198:
	;
	v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
	F__ZN11Json_writer8add_boolEb(m, v803, v799&int32(1))
	mBase = m.M
	v807 = m.ExcPending
	if v807 != 0 {
		goto L108
	} else {
		goto L199
	}
L199:
	;
	goto L187
L200:
	;
	v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 4))) = v834
	v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 0, 4)))
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 4)))
	v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 16, 4)))
	v850 = int32(63)
	v852 = int32(6)
	v853 = int32(base.Ui32(v849+v850) >> (uint(v852) % 32))
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 16, 4)))
	v858 = int32(base.Ui32(v854+v850) >> (uint(v852) % 32))
	v860 = v858 - int32(1)
	if base.Ui32(v853) < base.Ui32(v860) {
		goto L212
	} else {
		goto L213
	}
L201:
	;
	v817 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 31, 1))))
	if v817 != int32(1) {
		goto L109
	} else {
		goto L202
	}
L202:
	;
	if l4 == int32(0) {
		goto L203
	} else {
		goto L204
	}
L203:
	;
	v833 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 30, 1))))
	if v833 != 0 {
		goto L109
	} else {
		goto L209
	}
L204:
	;
	v822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 72, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v822) {
		goto L203
	} else {
		goto L205
	}
L205:
	;
	if v167 == int32(0) {
		goto L200
	} else {
		goto L206
	}
L206:
	;
	v827 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 40, 1))))
	if v827 != 0 {
		goto L200
	} else {
		goto L207
	}
L207:
	;
	v828 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 30, 1))))
	if v828&int32(1) == int32(0) {
		goto L200
	} else {
		goto L208
	}
L208:
	;
	goto L109
L209:
	;
	goto L200
L210:
	;
	v976 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 32, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 32, 8))) = v976
	v978 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 40, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 40, 1))) = uint8(v978)
	v980 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 48, 8))) = v980
	v982 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 56, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 56, 8))) = v982
	v984 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 64, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 64, 8))) = v984
	v986 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 72, 4))) = v986
	v988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4)))
	if v988 == int32(0) {
		goto L235
	} else {
		goto L236
	}
L211:
	;
	if base.Ui32(v858) <= base.Ui32(v853) {
		goto L232
	} else {
		goto L233
	}
L212:
	;
	v862 = v853
	goto L214
L213:
	;
	v862 = v860
	goto L214
L214:
	;
	if v862 == int32(0) {
		goto L215
	} else {
		goto L216
	}
L215:
	;
	v949 = v847
	v952 = v848
	goto L211
L216:
	;
	goto L217
L217:
	;
	v869 = v847 + v862<<(uint(int32(3))%32)
	v871 = v847 + int32(8)
	if base.Ui32(v871) < base.Ui32(v869) {
		goto L220
	} else {
		goto L221
	}
L218:
	;
	v929 = v916
	v932 = v919
	goto L229
L219:
	;
	v916 = v847
	v919 = v848
	goto L218
L220:
	;
	v873 = v869
	goto L222
L221:
	;
	v873 = v871
	goto L222
L222:
	;
	v874 = v847 ^ int32(-1) + v873
	if base.Ui32(v874) < base.Ui32(int32(40)) {
		goto L219
	} else {
		goto L223
	}
L223:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v848-v847) {
		goto L219
	} else {
		goto L224
	}
L224:
	;
	v880 = int32(3)
	v883 = int32(base.Ui32(v874)>>(uint(v880)%32)) + int32(1)
	v885 = v883 & int32(1073741822)
	v887 = v885 << (uint(v880) % 32)
	v888 = v848 + v887
	v889 = v887 + v847
	v893 = v847
	v894 = v848
	v899 = v885
	goto L225
L225:
	;
	v903 = int32(0)
	base.Simd_p_fx0(m, v894, v893)
	v907 = int32(16)
	v912 = v899 - int32(2)
	if v912 != 0 {
		v893 = v893 + v907
		v894 = v894 + v907
		v899 = v912
		goto L225
	} else {
		goto L227
	}
L226:
	;
	if v885 == v883 {
		v949 = v889
		v952 = v888
		goto L211
	} else {
		goto L228
	}
L227:
	;
	goto L226
L228:
	;
	v916 = v889
	v919 = v888
	goto L218
L229:
	;
	v940 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v932)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v929)), 0, 8))) = v940
	v942 = int32(8)
	v943 = v932 + v942
	v945 = v929 + v942
	if base.Ui32(v945) < base.Ui32(v869) {
		v929 = v945
		v932 = v943
		goto L229
	} else {
		goto L231
	}
L230:
	;
	v949 = v945
	v952 = v943
	goto L211
L231:
	;
	goto L230
L232:
	;
	v961 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 8, 8)))
	v962 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v952)), 0, 8)))
	v963 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v949)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v949)), 0, 8))) = v961&(v962^v963) ^ v962
	goto L234
L233:
	;
	goto L234
L234:
	;
	v969 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 4, 4)))
	v970 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 0, 8)))
	v971 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 0, 8))) = v970 & (v971 ^ int64(-1))
	goto L210
L235:
	;
	v1541 = v814
	v1542 = v815
	v1544 = v814
	goto L102
L236:
	;
	goto L237
L237:
	;
	v992 = F__ZN11Json_writer10add_memberEPKc(m, v988, int32(8567998))
	mBase = m.M
	v993 = m.ExcPending
	if v993 != 0 {
		goto L108
	} else {
		goto L238
	}
L238:
	;
	v994 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
	F__ZN11Json_writer8add_boolEb(m, v994, int32(1))
	mBase = m.M
	v997 = m.ExcPending
	if v997 != 0 {
		goto L108
	} else {
		goto L239
	}
L239:
	;
	v1541 = v814
	v1542 = v815
	v1544 = v814
	goto L102
L240:
	;
	v1009 = F__ZN17Json_writer_arrayD2Ev(m, v503)
	mBase = m.M
	v1010 = m.ExcPending
	if v1010 != 0 {
		goto L108
	} else {
		goto L247
	}
L241:
	;
	v1003 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 1))))
	if v1003&int32(1) != 0 {
		goto L240
	} else {
		goto L242
	}
L242:
	;
	goto L243
L243:
	;
	F__ZN11Json_writer10end_objectEv(m, v1000)
	mBase = m.M
	v1007 = m.ExcPending
	if v1007 != 0 {
		goto L245
	} else {
		goto L246
	}
L244:
	;
	goto L240
L245:
	;
	goto L101
L246:
	;
	goto L244
L247:
	;
	v1641 = int32(0)
	goto L11
L248:
	;
	goto L251
L249:
	;
	goto L250
L250:
	;
	v1014 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 12, 1))) = uint8(v1014)
	if v406 == v524 {
		goto L256
	} else {
		goto L257
	}
L251:
	;
	F__ZN11Json_writer9end_arrayEv(m, v1011)
	mBase = m.M
	v1013 = m.ExcPending
	if v1013 != 0 {
		goto L253
	} else {
		goto L254
	}
L252:
	;
	goto L250
L253:
	;
	goto L105
L254:
	;
	goto L252
L255:
	;
	v1483 = F__ZN17Json_writer_arrayD2Ev(m, v503)
	mBase = m.M
	v1484 = m.ExcPending
	if v1484 != 0 {
		goto L108
	} else {
		goto L393
	}
L256:
	;
	goto L259
L257:
	;
	goto L258
L258:
	;
	v1028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 72, 4)))
	v1029 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 40, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v1029)
	goto L267
L259:
	;
	v1022 = F__ZN18Json_writer_object3addEPKcb(m, v25+int32(-32), int32(8567998), int32(0))
	mBase = m.M
	v1023 = m.ExcPending
	if v1023 != 0 {
		goto L261
	} else {
		goto L262
	}
L260:
	;
	goto L263
L261:
	;
	goto L105
L262:
	;
	goto L260
L263:
	;
	v1026 = F__ZN18Json_writer_object3addEPKcS1_(m, v1022, int32(8624848), int32(8408179))
	mBase = m.M
	v1027 = m.ExcPending
	if v1027 != 0 {
		goto L265
	} else {
		goto L266
	}
L264:
	;
	v1474 = int32(0)
	goto L255
L265:
	;
	goto L105
L266:
	;
	goto L264
L267:
	;
	v1031 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 4))) = v1031
	v1033 = int32(8)
	v1034 = v414 + v1033
	v1036 = v495 + v1033
	v1048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1034)), 0, 4)))
	v1049 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 0, 4)))
	v1050 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1034)), 16, 4)))
	v1051 = int32(63)
	v1053 = int32(6)
	v1054 = int32(base.Ui32(v1050+v1051) >> (uint(v1053) % 32))
	v1055 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 16, 4)))
	v1059 = int32(base.Ui32(v1055+v1051) >> (uint(v1053) % 32))
	v1061 = v1059 - int32(1)
	if base.Ui32(v1054) < base.Ui32(v1061) {
		goto L272
	} else {
		goto L273
	}
L268:
	;
	goto L295
L270:
	;
	v1177 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 32, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 32, 8))) = v1177
	v1179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 40, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 40, 1))) = uint8(v1179)
	v1181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 48, 8))) = v1181
	v1183 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 56, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 56, 8))) = v1183
	v1185 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 64, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 64, 8))) = v1185
	v1187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 72, 4))) = v1187
	goto L268
L271:
	;
	if base.Ui32(v1059) <= base.Ui32(v1054) {
		goto L292
	} else {
		goto L293
	}
L272:
	;
	v1063 = v1054
	goto L274
L273:
	;
	v1063 = v1061
	goto L274
L274:
	;
	if v1063 == int32(0) {
		goto L275
	} else {
		goto L276
	}
L275:
	;
	v1150 = v1048
	v1153 = v1049
	goto L271
L276:
	;
	goto L277
L277:
	;
	v1070 = v1048 + v1063<<(uint(int32(3))%32)
	v1072 = v1048 + int32(8)
	if base.Ui32(v1072) < base.Ui32(v1070) {
		goto L280
	} else {
		goto L281
	}
L278:
	;
	v1130 = v1117
	v1133 = v1120
	goto L289
L279:
	;
	v1117 = v1048
	v1120 = v1049
	goto L278
L280:
	;
	v1074 = v1070
	goto L282
L281:
	;
	v1074 = v1072
	goto L282
L282:
	;
	v1075 = v1048 ^ int32(-1) + v1074
	if base.Ui32(v1075) < base.Ui32(int32(40)) {
		goto L279
	} else {
		goto L283
	}
L283:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v1049-v1048) {
		goto L279
	} else {
		goto L284
	}
L284:
	;
	v1081 = int32(3)
	v1084 = int32(base.Ui32(v1075)>>(uint(v1081)%32)) + int32(1)
	v1086 = v1084 & int32(1073741822)
	v1088 = v1086 << (uint(v1081) % 32)
	v1089 = v1049 + v1088
	v1090 = v1088 + v1048
	v1094 = v1048
	v1095 = v1049
	v1100 = v1086
	goto L285
L285:
	;
	v1104 = int32(0)
	base.Simd_p_fx0(m, v1095, v1094)
	v1108 = int32(16)
	v1113 = v1100 - int32(2)
	if v1113 != 0 {
		v1094 = v1094 + v1108
		v1095 = v1095 + v1108
		v1100 = v1113
		goto L285
	} else {
		goto L287
	}
L286:
	;
	if v1086 == v1084 {
		v1150 = v1090
		v1153 = v1089
		goto L271
	} else {
		goto L288
	}
L287:
	;
	goto L286
L288:
	;
	v1117 = v1090
	v1120 = v1089
	goto L278
L289:
	;
	v1141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1133)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1130)), 0, 8))) = v1141
	v1143 = int32(8)
	v1144 = v1133 + v1143
	v1146 = v1130 + v1143
	if base.Ui32(v1146) < base.Ui32(v1070) {
		v1130 = v1146
		v1133 = v1144
		goto L289
	} else {
		goto L291
	}
L290:
	;
	v1150 = v1146
	v1153 = v1144
	goto L271
L291:
	;
	goto L290
L292:
	;
	v1162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 8, 8)))
	v1163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1153)), 0, 8)))
	v1164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1150)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1150)), 0, 8))) = v1162&(v1163^v1164) ^ v1163
	goto L294
L293:
	;
	goto L294
L294:
	;
	v1170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1034)), 4, 4)))
	v1171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1170)), 0, 8)))
	v1172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1034)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1170)), 0, 8))) = v1171 & (v1172 ^ int64(-1))
	goto L270
L295:
	;
	v1192 = F__ZN18Json_writer_objectC2EP3THDPKc(m, v25+int32(-52), v29, int32(8579684))
	mBase = m.M
	v1193 = m.ExcPending
	if v1193 != 0 {
		goto L297
	} else {
		goto L298
	}
L296:
	;
	goto L300
L297:
	;
	goto L105
L298:
	;
	goto L296
L299:
	;
	v1468 = F__ZN18Json_writer_objectD2Ev(m, v1192)
	mBase = m.M
	v1469 = m.ExcPending
	if v1469 != 0 {
		goto L108
	} else {
		goto L392
	}
L300:
	;
	if v167 == int32(0) {
		goto L304
	} else {
		goto L305
	}
L301:
	;
	v1463 = v1428
	goto L299
L302:
	;
	v1454 = int32(m.ExcTag)
	v1455 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v27
	v1458 = F__ZN18Json_writer_objectD2Ev(m, v1192)
	mBase = m.M
	v1459 = m.ExcPending
	if v1459 != 0 {
		goto L108
	} else {
		goto L388
	}
L303:
	;
	v1348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1192)), 4, 4)))
	if v1348 != 0 {
		goto L354
	} else {
		goto L355
	}
L304:
	;
	v1331 = F__ZN18Json_writer_object3addEPKcb(m, v1192, int32(8455764), int32(0))
	mBase = m.M
	v1332 = m.ExcPending
	if v1332 != 0 {
		goto L302
	} else {
		goto L349
	}
L305:
	;
	v1196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1197 = int32(0)
	v1198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 4, 4)))
	if v1198 == int32(64) {
		v1264 = v1197
		goto L307
	} else {
		goto L308
	}
L306:
	;
	if base.Ui32(int32(4)) < base.Ui32(v1270) {
		goto L304
	} else {
		goto L330
	}
L307:
	;
	v1270 = v1264
	goto L306
L308:
	;
	v1203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1196+int32(144))), 0, 4)))
	v1206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1203+int32(1184))), 0, 4)))
	if v1206 == int32(0) {
		v1264 = v1197
		goto L307
	} else {
		goto L309
	}
L309:
	;
	v1209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1206)), 72, 4)))
	if v1209 == int32(0) {
		goto L312
	} else {
		goto L313
	}
L310:
	;
	v1258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1232)), 18, 1))))
	if v1258&int32(32) != 0 {
		goto L327
	} else {
		goto L328
	}
L311:
	;
	v1252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 18, 1))))
	if v1252&int32(32) != 0 {
		goto L324
	} else {
		goto L325
	}
L312:
	;
	v1223 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1206)), 56, 8)))
	if v1223 == int64(0) {
		goto L316
	} else {
		goto L317
	}
L313:
	;
	v1212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1206)), 68, 4)))
	v1216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212+v1198<<(uint(int32(2))%32))), 0, 4)))
	if v1216 == int32(0) {
		goto L312
	} else {
		goto L314
	}
L314:
	;
	v1219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 26, 1))))
	if v1219&int32(32) != 0 {
		goto L311
	} else {
		goto L315
	}
L315:
	;
	goto L312
L316:
	;
	v1239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1206)), 26, 1))))
	if v1239&int32(32) == int32(0) {
		v1264 = v1197
		goto L307
	} else {
		goto L320
	}
L317:
	;
	v1226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1206)), 68, 4)))
	v1232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1226+base.I32_wrap_i64(base.I64_ctz(v1223))<<(uint(int32(2))%32))), 0, 4)))
	if v1232 == int32(0) {
		goto L316
	} else {
		goto L318
	}
L318:
	;
	v1235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1232)), 26, 1))))
	if v1235&int32(32) != 0 {
		goto L310
	} else {
		goto L319
	}
L319:
	;
	goto L316
L320:
	;
	v1246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1206)), 18, 1))))
	if v1246&int32(32) != 0 {
		goto L321
	} else {
		goto L322
	}
L321:
	;
	v1249 = int32(4)
	goto L323
L322:
	;
	v1249 = int32(3)
	goto L323
L323:
	;
	v1270 = v1249
	goto L306
L324:
	;
	v1255 = int32(1)
	goto L326
L325:
	;
	v1255 = int32(2)
	goto L326
L326:
	;
	v1270 = v1255
	goto L306
L327:
	;
	v1261 = int32(2)
	goto L329
L328:
	;
	v1261 = int32(1)
	goto L329
L329:
	;
	v1264 = v1261
	goto L307
L330:
	;
	if int32(1)<<(uint(v1270)%32)&int32(19) == int32(0) {
		goto L304
	} else {
		goto L331
	}
L331:
	;
	v1279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 40, 1))))
	if v1279 != 0 {
		goto L304
	} else {
		goto L332
	}
L332:
	;
	v1280 = int32(1)
	v1282 = F__ZL17ror_intersect_addP18ROR_INTERSECT_INFOP16st_ror_scan_infoP18Json_writer_objectbb(m, v414, v167, v1192, v1280, v1280)
	mBase = m.M
	v1283 = m.ExcPending
	if v1283 != 0 {
		goto L302
	} else {
		goto L334
	}
L333:
	;
	v1311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1192)), 4, 4)))
	if v1311 == int32(0) {
		goto L344
	} else {
		goto L345
	}
L334:
	;
	if v1282 == int32(0) {
		goto L333
	} else {
		goto L335
	}
L335:
	;
	v1286 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 64, 8)))
	if base.F64_lt(v1286, v525) != 0 {
		goto L336
	} else {
		goto L337
	}
L336:
	;
	v1299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1192)), 4, 4)))
	if v1299 == int32(0) {
		v1342 = v414
		v1344 = v1286
		v1347 = v167
		goto L303
	} else {
		goto L341
	}
L337:
	;
	v1288 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 31, 1))))
	if v1288 != int32(1) {
		goto L333
	} else {
		goto L338
	}
L338:
	;
	v1291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 30, 1))))
	if v1291 != int32(1) {
		goto L336
	} else {
		goto L339
	}
L339:
	;
	if l4&base.B2i32(v1028 == int32(1)) == int32(0) {
		goto L333
	} else {
		goto L340
	}
L340:
	;
	goto L336
L341:
	;
	v1304 = F__ZN18Json_writer_object3addEPKcb(m, v1192, int32(8455727), int32(1))
	mBase = m.M
	v1305 = m.ExcPending
	if v1305 != 0 {
		goto L302
	} else {
		goto L342
	}
L342:
	;
	v1307 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 64, 8)))
	v1308 = F__ZN18Json_writer_object3addEPKcd(m, v1304, int32(8436147), v1307)
	mBase = m.M
	v1309 = m.ExcPending
	if v1309 != 0 {
		goto L302
	} else {
		goto L343
	}
L343:
	;
	v1342 = v414
	v1344 = v1286
	v1347 = v167
	goto L303
L344:
	;
	v1342 = v495
	v1344 = v525
	v1347 = int32(0)
	goto L303
L345:
	;
	goto L346
L346:
	;
	v1315 = int32(0)
	v1318 = F__ZN18Json_writer_object3addEPKcb(m, v1192, int32(8455764), v1315)
	mBase = m.M
	v1319 = m.ExcPending
	if v1319 != 0 {
		goto L302
	} else {
		goto L347
	}
L347:
	;
	v1322 = F__ZN18Json_writer_object3addEPKcS1_(m, v1318, int32(8624848), int32(8436255))
	mBase = m.M
	v1323 = m.ExcPending
	if v1323 != 0 {
		goto L302
	} else {
		goto L348
	}
L348:
	;
	v1342 = v495
	v1344 = v525
	v1347 = v1315
	goto L303
L349:
	;
	if v167 != 0 {
		goto L350
	} else {
		goto L351
	}
L350:
	;
	v1336 = int32(8602973)
	goto L352
L351:
	;
	v1336 = int32(8420094)
	goto L352
L352:
	;
	v1337 = F__ZN18Json_writer_object3addEPKcS1_(m, v1331, int32(8624848), v1336)
	mBase = m.M
	v1338 = m.ExcPending
	if v1338 != 0 {
		goto L302
	} else {
		goto L353
	}
L353:
	;
	v1342 = v495
	v1344 = v525
	v1347 = int32(0)
	goto L303
L354:
	;
	F__ZN11Json_writer10end_objectEv(m, v1348)
	mBase = m.M
	v1350 = m.ExcPending
	if v1350 != 0 {
		goto L302
	} else {
		goto L357
	}
L355:
	;
	goto L356
L356:
	;
	v1351 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1192)), 12, 1))) = uint8(v1351)
	v1353 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1342)), 32, 8)))
	v1354 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 2040, 8)))
	v1356 = base.F64_add(v1344, base.F64_mul(v1353, v1354))
	if base.F64_lt(v1356, l2) == int32(0) {
		goto L359
	} else {
		goto L360
	}
L357:
	;
	goto L356
L358:
	;
	v1428 = int32(0)
	v1433 = F__ZN18Json_writer_object3addEPKcb(m, v25+int32(-32), int32(8567998), v1428)
	mBase = m.M
	v1434 = m.ExcPending
	if v1434 != 0 {
		goto L302
	} else {
		goto L383
	}
L359:
	;
	v1360 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 31, 1))))
	if v1360&int32(1) == int32(0) {
		goto L358
	} else {
		goto L362
	}
L360:
	;
	goto L361
L361:
	;
	if base.B2i32(v1347 == int32(0))&base.B2i32(base.Ui32(v1028) < base.Ui32(int32(2))) != 0 {
		goto L358
	} else {
		goto L363
	}
L362:
	;
	goto L361
L363:
	;
	v1370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v1372 = F_alloc_root(m, v1370, int32(64))
	mBase = m.M
	v1373 = m.ExcPending
	if v1373 != 0 {
		goto L302
	} else {
		goto L364
	}
L364:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1372)), 0, 4))) = int32(16764612)
	v1376 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1372)), 4, 1))) = uint8(v1376)
	v1379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v1380 = v524 - v406
	v1381 = F_alloc_root(m, v1379, v1380)
	mBase = m.M
	v1382 = m.ExcPending
	if v1382 != 0 {
		goto L302
	} else {
		goto L365
	}
L365:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1372)), 28, 4))) = v1381
	if v1381 == int32(0) {
		v1463 = v1376
		goto L299
	} else {
		goto L366
	}
L366:
	;
	v1386 = float64(1)
	if base.F64_lt(v1353, v1386) != 0 {
		goto L367
	} else {
		goto L368
	}
L367:
	;
	v1389 = v1386
	goto L369
L368:
	;
	v1389 = v1353
	goto L369
L369:
	;
	if v1380 != 0 {
		goto L370
	} else {
		goto L371
	}
L370:
	;
	base.MemoryCopy(m, v1381, v406, v1380)
	goto L372
L371:
	;
	goto L372
L372:
	;
	v1391 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 31, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1372)), 4, 1))) = uint8(v1391)
	v1393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1372)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1372)), 32, 4))) = v1393 + v1380
	v1396 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1342)), 40, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1372)), 40, 1))) = uint8(v1396)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1372)), 8, 8))) = v1356
	v1399 = base.I64_trunc_sat_f64_u(v1389)
	v1400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1401 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1400)), 416, 8)))
	if base.Ui64(v1399) < base.Ui64(v1401) {
		goto L373
	} else {
		goto L374
	}
L373:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1400)), 416, 8))) = v1399
	goto L375
L374:
	;
	goto L375
L375:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1372)), 16, 8))) = v1399
	v1405 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1342)), 56, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1372)), 36, 4))) = v1347
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1372)), 48, 8))) = v1405
	v1408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 36, 4)))
	if v1408 == int32(0) {
		goto L376
	} else {
		goto L377
	}
L376:
	;
	v1463 = v1372
	goto L299
L377:
	;
	goto L378
L378:
	;
	v1414 = F__ZN18Json_writer_object3addEPKcy(m, v25+int32(-32), int32(8458825), v1399)
	mBase = m.M
	v1415 = m.ExcPending
	if v1415 != 0 {
		goto L302
	} else {
		goto L379
	}
L379:
	;
	v1417 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1372)), 8, 8)))
	v1418 = F__ZN18Json_writer_object3addEPKcd(m, v1414, int32(8436255), v1417)
	mBase = m.M
	v1419 = m.ExcPending
	if v1419 != 0 {
		goto L302
	} else {
		goto L380
	}
L380:
	;
	v1421 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1372)), 40, 1))))
	v1422 = F__ZN18Json_writer_object3addEPKcb(m, v1418, int32(8602985), v1421)
	mBase = m.M
	v1423 = m.ExcPending
	if v1423 != 0 {
		goto L302
	} else {
		goto L381
	}
L381:
	;
	v1426 = F__ZN18Json_writer_object3addEPKcb(m, v1422, int32(8567998), int32(1))
	mBase = m.M
	v1427 = m.ExcPending
	if v1427 != 0 {
		goto L302
	} else {
		goto L382
	}
L382:
	;
	v1463 = v1372
	goto L299
L383:
	;
	if base.F64_le(l2, v1356) != 0 {
		goto L384
	} else {
		goto L385
	}
L384:
	;
	v1439 = int32(8436255)
	goto L386
L385:
	;
	v1439 = int32(8651929)
	goto L386
L386:
	;
	v1440 = F__ZN18Json_writer_object3addEPKcS1_(m, v1433, int32(8624848), v1439)
	mBase = m.M
	v1441 = m.ExcPending
	if v1441 != 0 {
		goto L302
	} else {
		goto L387
	}
L387:
	;
	goto L301
L388:
	;
	goto L389
L389:
	;
	{
		m.ExcTag = uint32(v1454)
		m.ExcVals[0] = uint64(v1455)
		m.ExcPending = 1
	}
	goto L391
L391:
	;
	goto L105
L392:
	;
	v1474 = v1463
	goto L255
L393:
	;
	v1641 = v1474
	goto L11
L394:
	;
	v1493 = F__ZN18Json_writer_object3addEPKcS1_(m, v1489, int32(8624848), int32(8436239))
	mBase = m.M
	v1494 = m.ExcPending
	if v1494 != 0 {
		goto L108
	} else {
		goto L395
	}
L395:
	;
	v1541 = v524
	v1542 = v525
	v1544 = v814
	goto L102
L396:
	;
	{
		m.ExcTag = uint32(v1509)
		m.ExcVals[0] = uint64(v1510)
		m.ExcPending = 1
	}
	goto L105
L397:
	;
	goto L398
L398:
	;
	{
		m.ExcTag = uint32(v1532)
		m.ExcVals[0] = uint64(v1533)
		m.ExcPending = 1
	}
	goto L400
L400:
	;
	goto L14
L401:
	;
	v1550 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 1))))
	if v1550&int32(1) != 0 {
		goto L98
	} else {
		goto L402
	}
L402:
	;
	F__ZN11Json_writer10end_objectEv(m, v1547)
	mBase = m.M
	v1554 = m.ExcPending
	if v1554 != 0 {
		goto L101
	} else {
		goto L403
	}
L403:
	;
	goto L100
L404:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L405:
	;
	v1595 = F__ZN11Json_writer10add_memberEPKc(m, v1591, int32(8624848))
	mBase = m.M
	v1596 = m.ExcPending
	if v1596 != 0 {
		goto L14
	} else {
		goto L406
	}
L406:
	;
	v1597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 4)))
	F__ZN11Json_writer7add_strEPKc(m, v1597, int32(8477753))
	mBase = m.M
	v1600 = m.ExcPending
	if v1600 != 0 {
		goto L14
	} else {
		goto L407
	}
L407:
	;
	goto L13
L408:
	;
	{
		m.ExcTag = uint32(v1625)
		m.ExcVals[0] = uint64(v1626)
		m.ExcPending = 1
	}
	goto L8
L409:
	;
	m.G0 = v27 - int32(-64)
	return v1641
L410:
	;
	v1663 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 44, 1))))
	if v1663&int32(1) != 0 {
		goto L409
	} else {
		goto L411
	}
L411:
	;
	goto L412
L412:
	;
	F__ZN11Json_writer10end_objectEv(m, v1660)
	mBase = m.M
	v1667 = m.ExcPending
	if v1667 != 0 {
		goto L414
	} else {
		goto L415
	}
L413:
	;
	goto L409
L414:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v1673 = m.ExcPending
	if v1673 != 0 {
		goto L8
	} else {
		goto L416
	}
L415:
	;
	goto L413
L416:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL22get_partition_id_rangeP14partition_infoPjPx(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int64
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int64
	_ = v81
	var v82 int64
	_ = v82
	var v86 int64
	_ = v86
	var v88 int32
	_ = v88
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v106 int32
	_ = v106
	var v110 int64
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v133 int64
	_ = v133
	var v135 int32
	_ = v135
	var v151 int32
	_ = v151
	v12 = m.G0
	v14 = v12 + int32(-64)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 92, 4)))
	v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, v18)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return int32(0)
	} else {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 56, 4)))
		v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, v21)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			switch v27 - int32(2) {
			case 0:
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 132, 4)))
				v56 = m.T0[v55].(func(*base.Module, int32) int64)(m, v18)
				mBase = m.M
				v57 = m.ExcPending
				if v57 != 0 {
					return int32(0)
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = v56
					v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 74, 1))))
					if v60 == int32(1) {
						v64 = m.G1
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(372))), 0, 4)))
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16248, 4)))
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 556, 4)))
						if v69 == int32(5) {
							v151 = int32(160)
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = int64(-9223372036854775807 - 1)
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
							v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 74, 1))))
							if v75 == int32(1) {
								v78 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v78
								v151 = v78
							} else {
								v81 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 10, 1))))
								v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v82
								v86 = v82 ^ v81<<(uint(int64(63))%64)
								v88 = v17 - int32(1)
								if v88 == int32(0) {
									v120 = int32(0)
								} else {
									v96 = v88
									v98 = int32(0)
									for {
										v106 = int32(base.Ui32(v96+v98) >> (uint(int32(1)) % 32))
										v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v106<<(uint(int32(3))%32))), 0, 8)))
										v111 = base.B2i32(v86 < v110)
										if v86 < v110 {
											v112 = v106
										} else {
											v112 = v96
										}
										if v86 < v110 {
											v115 = v98
										} else {
											v115 = v106 + int32(1)
										}
										if base.Ui32(v115) < base.Ui32(v112) {
											v96 = v112
											v98 = v115
											continue
										} else {
											break
										}
										break
									}
									v120 = v112
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v120
								if v120 != v88 {
									v151 = int32(0)
								} else {
									v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v88<<(uint(int32(3))%32))), 0, 8)))
									if v86 < v133 {
										v151 = int32(0)
									} else {
										v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 377, 1))))
										if v135 == int32(1) {
											v151 = int32(0)
										} else {
											v151 = int32(160)
										}
									}
								}
							}
						}
					} else {
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
						v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 74, 1))))
						if v75 == int32(1) {
							v78 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v78
							v151 = v78
						} else {
							v81 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 10, 1))))
							v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v82
							v86 = v82 ^ v81<<(uint(int64(63))%64)
							v88 = v17 - int32(1)
							if v88 == int32(0) {
								v120 = int32(0)
							} else {
								v96 = v88
								v98 = int32(0)
								for {
									v106 = int32(base.Ui32(v96+v98) >> (uint(int32(1)) % 32))
									v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v106<<(uint(int32(3))%32))), 0, 8)))
									v111 = base.B2i32(v86 < v110)
									if v86 < v110 {
										v112 = v106
									} else {
										v112 = v96
									}
									if v86 < v110 {
										v115 = v98
									} else {
										v115 = v106 + int32(1)
									}
									if base.Ui32(v115) < base.Ui32(v112) {
										v96 = v112
										v98 = v115
										continue
									} else {
										break
									}
									break
								}
								v120 = v112
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v120
							if v120 != v88 {
								v151 = int32(0)
							} else {
								v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v88<<(uint(int32(3))%32))), 0, 8)))
								if v86 < v133 {
									v151 = int32(0)
								} else {
									v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 377, 1))))
									if v135 == int32(1) {
										v151 = int32(0)
									} else {
										v151 = int32(160)
									}
								}
							}
						}
					}
					m.G0 = v14 - int32(-64)
					return v151
				}
			default:
				v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 74, 1))))
				if v60 == int32(1) {
					v64 = m.G1
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(372))), 0, 4)))
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16248, 4)))
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 556, 4)))
					if v69 == int32(5) {
						v151 = int32(160)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = int64(-9223372036854775807 - 1)
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
						v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 74, 1))))
						if v75 == int32(1) {
							v78 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v78
							v151 = v78
						} else {
							v81 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 10, 1))))
							v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v82
							v86 = v82 ^ v81<<(uint(int64(63))%64)
							v88 = v17 - int32(1)
							if v88 == int32(0) {
								v120 = int32(0)
							} else {
								v96 = v88
								v98 = int32(0)
								for {
									v106 = int32(base.Ui32(v96+v98) >> (uint(int32(1)) % 32))
									v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v106<<(uint(int32(3))%32))), 0, 8)))
									v111 = base.B2i32(v86 < v110)
									if v86 < v110 {
										v112 = v106
									} else {
										v112 = v96
									}
									if v86 < v110 {
										v115 = v98
									} else {
										v115 = v106 + int32(1)
									}
									if base.Ui32(v115) < base.Ui32(v112) {
										v96 = v112
										v98 = v115
										continue
									} else {
										break
									}
									break
								}
								v120 = v112
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v120
							if v120 != v88 {
								v151 = int32(0)
							} else {
								v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v88<<(uint(int32(3))%32))), 0, 8)))
								if v86 < v133 {
									v151 = int32(0)
								} else {
									v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 377, 1))))
									if v135 == int32(1) {
										v151 = int32(0)
									} else {
										v151 = int32(160)
									}
								}
							}
						}
					}
				} else {
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
					v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 74, 1))))
					if v75 == int32(1) {
						v78 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v78
						v151 = v78
					} else {
						v81 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 10, 1))))
						v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v82
						v86 = v82 ^ v81<<(uint(int64(63))%64)
						v88 = v17 - int32(1)
						if v88 == int32(0) {
							v120 = int32(0)
						} else {
							v96 = v88
							v98 = int32(0)
							for {
								v106 = int32(base.Ui32(v96+v98) >> (uint(int32(1)) % 32))
								v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v106<<(uint(int32(3))%32))), 0, 8)))
								v111 = base.B2i32(v86 < v110)
								if v86 < v110 {
									v112 = v106
								} else {
									v112 = v96
								}
								if v86 < v110 {
									v115 = v98
								} else {
									v115 = v106 + int32(1)
								}
								if base.Ui32(v115) < base.Ui32(v112) {
									v96 = v112
									v98 = v115
									continue
								} else {
									break
								}
								break
							}
							v120 = v112
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v120
						if v120 != v88 {
							v151 = int32(0)
						} else {
							v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v88<<(uint(int32(3))%32))), 0, 8)))
							if v86 < v133 {
								v151 = int32(0)
							} else {
								v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 377, 1))))
								if v135 == int32(1) {
									v151 = int32(0)
								} else {
									v151 = int32(160)
								}
							}
						}
					}
				}
				m.G0 = v14 - int32(-64)
				return v151
			case 2:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = int32(9)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v12 + int32(-36)
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 168, 4)))
				v40 = m.T0[v39].(func(*base.Module, int32, int32) int32)(m, v18, v12+int32(-56))
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return int32(0)
				} else {
					if v40 == int32(0) {
						v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 74, 1))))
						if v60 == int32(1) {
							v64 = m.G1
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(372))), 0, 4)))
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16248, 4)))
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 556, 4)))
							if v69 == int32(5) {
								v151 = int32(160)
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = int64(-9223372036854775807 - 1)
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
								v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 74, 1))))
								if v75 == int32(1) {
									v78 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v78
									v151 = v78
								} else {
									v81 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 10, 1))))
									v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v82
									v86 = v82 ^ v81<<(uint(int64(63))%64)
									v88 = v17 - int32(1)
									if v88 == int32(0) {
										v120 = int32(0)
									} else {
										v96 = v88
										v98 = int32(0)
										for {
											v106 = int32(base.Ui32(v96+v98) >> (uint(int32(1)) % 32))
											v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v106<<(uint(int32(3))%32))), 0, 8)))
											v111 = base.B2i32(v86 < v110)
											if v86 < v110 {
												v112 = v106
											} else {
												v112 = v96
											}
											if v86 < v110 {
												v115 = v98
											} else {
												v115 = v106 + int32(1)
											}
											if base.Ui32(v115) < base.Ui32(v112) {
												v96 = v112
												v98 = v115
												continue
											} else {
												break
											}
											break
										}
										v120 = v112
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v120
									if v120 != v88 {
										v151 = int32(0)
									} else {
										v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v88<<(uint(int32(3))%32))), 0, 8)))
										if v86 < v133 {
											v151 = int32(0)
										} else {
											v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 377, 1))))
											if v135 == int32(1) {
												v151 = int32(0)
											} else {
												v151 = int32(160)
											}
										}
									}
								}
							}
						} else {
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
							v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 74, 1))))
							if v75 == int32(1) {
								v78 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v78
								v151 = v78
							} else {
								v81 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 10, 1))))
								v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v82
								v86 = v82 ^ v81<<(uint(int64(63))%64)
								v88 = v17 - int32(1)
								if v88 == int32(0) {
									v120 = int32(0)
								} else {
									v96 = v88
									v98 = int32(0)
									for {
										v106 = int32(base.Ui32(v96+v98) >> (uint(int32(1)) % 32))
										v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v106<<(uint(int32(3))%32))), 0, 8)))
										v111 = base.B2i32(v86 < v110)
										if v86 < v110 {
											v112 = v106
										} else {
											v112 = v96
										}
										if v86 < v110 {
											v115 = v98
										} else {
											v115 = v106 + int32(1)
										}
										if base.Ui32(v115) < base.Ui32(v112) {
											v96 = v112
											v98 = v115
											continue
										} else {
											break
										}
										break
									}
									v120 = v112
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v120
								if v120 != v88 {
									v151 = int32(0)
								} else {
									v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v88<<(uint(int32(3))%32))), 0, 8)))
									if v86 < v133 {
										v151 = int32(0)
									} else {
										v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 377, 1))))
										if v135 == int32(1) {
											v151 = int32(0)
										} else {
											v151 = int32(160)
										}
									}
								}
							}
						}
						m.G0 = v14 - int32(-64)
						return v151
					} else {
						v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 10, 1))))
						v47 = F__Z14my_decimal2intjPK12st_decimal_tbPx18decimal_round_mode(m, int32(30), v40, v45, v14, int32(4))
						mBase = m.M
						v48 = m.ExcPending
						if v48 != 0 {
							return int32(0)
						} else {
							if v47&int32(30) == int32(0) {
								v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 74, 1))))
								if v60 == int32(1) {
									v64 = m.G1
									v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(372))), 0, 4)))
									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16248, 4)))
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 556, 4)))
									if v69 == int32(5) {
										v151 = int32(160)
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = int64(-9223372036854775807 - 1)
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
										v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 74, 1))))
										if v75 == int32(1) {
											v78 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v78
											v151 = v78
										} else {
											v81 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 10, 1))))
											v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v82
											v86 = v82 ^ v81<<(uint(int64(63))%64)
											v88 = v17 - int32(1)
											if v88 == int32(0) {
												v120 = int32(0)
											} else {
												v96 = v88
												v98 = int32(0)
												for {
													v106 = int32(base.Ui32(v96+v98) >> (uint(int32(1)) % 32))
													v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v106<<(uint(int32(3))%32))), 0, 8)))
													v111 = base.B2i32(v86 < v110)
													if v86 < v110 {
														v112 = v106
													} else {
														v112 = v96
													}
													if v86 < v110 {
														v115 = v98
													} else {
														v115 = v106 + int32(1)
													}
													if base.Ui32(v115) < base.Ui32(v112) {
														v96 = v112
														v98 = v115
														continue
													} else {
														break
													}
													break
												}
												v120 = v112
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v120
											if v120 != v88 {
												v151 = int32(0)
											} else {
												v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v88<<(uint(int32(3))%32))), 0, 8)))
												if v86 < v133 {
													v151 = int32(0)
												} else {
													v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 377, 1))))
													if v135 == int32(1) {
														v151 = int32(0)
													} else {
														v151 = int32(160)
													}
												}
											}
										}
									}
								} else {
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
									v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 74, 1))))
									if v75 == int32(1) {
										v78 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v78
										v151 = v78
									} else {
										v81 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 10, 1))))
										v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v82
										v86 = v82 ^ v81<<(uint(int64(63))%64)
										v88 = v17 - int32(1)
										if v88 == int32(0) {
											v120 = int32(0)
										} else {
											v96 = v88
											v98 = int32(0)
											for {
												v106 = int32(base.Ui32(v96+v98) >> (uint(int32(1)) % 32))
												v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v106<<(uint(int32(3))%32))), 0, 8)))
												v111 = base.B2i32(v86 < v110)
												if v86 < v110 {
													v112 = v106
												} else {
													v112 = v96
												}
												if v86 < v110 {
													v115 = v98
												} else {
													v115 = v106 + int32(1)
												}
												if base.Ui32(v115) < base.Ui32(v112) {
													v96 = v112
													v98 = v115
													continue
												} else {
													break
												}
												break
											}
											v120 = v112
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v120
										if v120 != v88 {
											v151 = int32(0)
										} else {
											v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v88<<(uint(int32(3))%32))), 0, 8)))
											if v86 < v133 {
												v151 = int32(0)
											} else {
												v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 377, 1))))
												if v135 == int32(1) {
													v151 = int32(0)
												} else {
													v151 = int32(160)
												}
											}
										}
									}
								}
							} else {
								v151 = int32(160)
							}
							m.G0 = v14 - int32(-64)
							return v151
						}
					}
				}
			}
		}
	}
}
func F__ZL22i_s_cmp_per_index_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(12589)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18745616)
	return int32(0)
}
func F__ZL22i_s_metrics_fill_tableP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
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
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int64
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int64
	_ = v164
	var v165 int64
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int64
	_ = v174
	var v179 int32
	_ = v179
	var v182 int64
	_ = v182
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v214 int64
	_ = v214
	var v221 int32
	_ = v221
	var v222 int64
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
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
	var v251 int64
	_ = v251
	var v253 int32
	_ = v253
	var v254 int64
	_ = v254
	var v259 int64
	_ = v259
	var v260 int64
	_ = v260
	var v266 int64
	_ = v266
	var v270 int32
	_ = v270
	var v271 int64
	_ = v271
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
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
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v305 int64
	_ = v305
	var v307 int32
	_ = v307
	var v308 int64
	_ = v308
	var v313 int64
	_ = v313
	var v314 int64
	_ = v314
	var v320 int64
	_ = v320
	var v324 int32
	_ = v324
	var v327 int64
	_ = v327
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v340 int64
	_ = v340
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v362 int32
	_ = v362
	var v363 int64
	_ = v363
	var v370 int32
	_ = v370
	var v372 int64
	_ = v372
	var v381 int32
	_ = v381
	var v385 int64
	_ = v385
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v441 int32
	_ = v441
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v455 int64
	_ = v455
	var v458 int32
	_ = v458
	var v459 int64
	_ = v459
	var v461 int64
	_ = v461
	var v468 int64
	_ = v468
	var v469 int64
	_ = v469
	var v470 int64
	_ = v470
	var v472 float64
	_ = v472
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v493 float64
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v504 float64
	_ = v504
	var v505 int32
	_ = v505
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v517 int32
	_ = v517
	var v518 int64
	_ = v518
	var v519 int64
	_ = v519
	var v520 int64
	_ = v520
	var v523 int64
	_ = v523
	var v524 int64
	_ = v524
	var v526 int64
	_ = v526
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v557 int64
	_ = v557
	var v560 int64
	_ = v560
	var v561 int64
	_ = v561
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
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v589 int32
	_ = v589
	var v592 int64
	_ = v592
	var v593 int64
	_ = v593
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v609 int32
	_ = v609
	var v611 int32
	_ = v611
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v621 int32
	_ = v621
	var v622 int64
	_ = v622
	var v630 int32
	_ = v630
	var v637 int32
	_ = v637
	var v639 int32
	_ = v639
	var v644 int64
	_ = v644
	var v647 int32
	_ = v647
	var v648 int64
	_ = v648
	var v650 int64
	_ = v650
	var v657 int64
	_ = v657
	var v658 int64
	_ = v658
	var v659 int64
	_ = v659
	var v661 float64
	_ = v661
	var v664 int32
	_ = v664
	var v665 int64
	_ = v665
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v715 int32
	_ = v715
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v725 int32
	_ = v725
	var v728 int64
	_ = v728
	var v735 int32
	_ = v735
	var v737 int64
	_ = v737
	var v746 int32
	_ = v746
	var v750 int64
	_ = v750
	var v752 int32
	_ = v752
	var v755 int32
	_ = v755
	var v759 int32
	_ = v759
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v766 int32
	_ = v766
	var v770 int32
	_ = v770
	var v772 int32
	_ = v772
	var v776 int32
	_ = v776
	var v778 int32
	_ = v778
	var v780 int32
	_ = v780
	var v782 int32
	_ = v782
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v801 int32
	_ = v801
	var v803 int32
	_ = v803
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v812 int32
	_ = v812
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v821 int32
	_ = v821
	var v824 int64
	_ = v824
	var v831 int32
	_ = v831
	var v833 int64
	_ = v833
	var v842 int32
	_ = v842
	var v846 int64
	_ = v846
	var v848 int32
	_ = v848
	var v851 int32
	_ = v851
	var v855 int32
	_ = v855
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v862 int32
	_ = v862
	var v866 int32
	_ = v866
	var v868 int32
	_ = v868
	var v872 int32
	_ = v872
	var v874 int32
	_ = v874
	var v876 int32
	_ = v876
	var v878 int32
	_ = v878
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v887 int32
	_ = v887
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v897 int32
	_ = v897
	var v899 int32
	_ = v899
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v904 int32
	_ = v904
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v914 int32
	_ = v914
	var v917 int32
	_ = v917
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v925 int32
	_ = v925
	var v938 int64
	_ = v938
	var v939 int64
	_ = v939
	var v940 int32
	_ = v940
	var v942 int32
	_ = v942
	var v943 int32
	_ = v943
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v970 int32
	_ = v970
	var v997 int32
	_ = v997
	v20 = m.G0
	v22 = v20 - int32(96)
	m.G0 = v22
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 116, 4)))
	v27 = F__Z16srv_mon_get_info12monitor_id_t(m, int32(0))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v22 + int32(96)
	return int32(0)
L2:
	;
	return int32(0)
L3:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
	if v31 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v45 = int32(27550640)
	v46 = v27
	v48 = int32(1)
	goto L7
L5:
	;
	goto L6
L6:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8666967), int32(8703020), int32(1744))
	mBase = m.M
	v997 = m.ExcPending
	if v997 != 0 {
		goto L2
	} else {
		goto L248
	}
L7:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4)))
	if v55&int32(257) == int32(0) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L6
L9:
	;
	v968 = F__Z16srv_mon_get_info12monitor_id_t(m, v48)
	mBase = m.M
	v969 = m.ExcPending
	if v969 != 0 {
		goto L2
	} else {
		goto L246
	}
L10:
	;
	v61 = v48 - int32(1)
	if v55&int32(2) == int32(0) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	if v48 == int32(196) {
		goto L1
	} else {
		goto L245
	}
L13:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	if v82 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L14:
	;
	v71 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(base.Ui32(v61)>>(uint(int32(3))%32))&int32(536870908), int32(27569456), 4)))))
	if int32(base.Ui32(v71)>>(uint(v61)%32))&int32(1) == int32(0) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	F__Z32srv_mon_process_existing_counter12monitor_id_t12mon_option_t(m, v61, int32(5))
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L2
	} else {
		goto L16
	}
L16:
	;
	goto L13
L17:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 8, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	if v106 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L18:
	;
	if v81 == int32(0) {
		goto L17
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	if v81 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))))
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 102, 1))))
	v89 = v87 | v88
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))) = uint8(v89)
	goto L17
L22:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))))
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 102, 1))))
	v95 = v91 & (v92 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))) = uint8(v95)
	goto L24
L23:
	;
	goto L24
L24:
	;
	v97 = F_strlen(m, v82)
	mBase = m.M
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 48, 4)))
	v102 = m.T0[v101].(func(*base.Module, int32, int32, int32, int32) int32)(m, v80, v82, v97, v99)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L2
	} else {
		goto L25
	}
L25:
	;
	if v102 != 0 {
		goto L1
	} else {
		goto L26
	}
L26:
	;
	goto L17
L27:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 64, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 8, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
	if v130 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L28:
	;
	if v105 == int32(0) {
		goto L27
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	if v105 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 102, 1))))
	v113 = v111 | v112
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v113)
	goto L27
L32:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 102, 1))))
	v119 = v115 & (v116 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v119)
	goto L34
L33:
	;
	goto L34
L34:
	;
	v121 = F_strlen(m, v106)
	mBase = m.M
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 48, 4)))
	v126 = m.T0[v125].(func(*base.Module, int32, int32, int32, int32) int32)(m, v104, v106, v121, v123)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L2
	} else {
		goto L35
	}
L35:
	;
	if v126 != 0 {
		goto L1
	} else {
		goto L36
	}
L36:
	;
	goto L27
L37:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 4)))
	v154 = v45 + int32(24)
	v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 8)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 72, 4)))
	v159 = m.T0[v158].(func(*base.Module, int32, int64, int32) int32)(m, v152, v155, int32(0))
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L2
	} else {
		goto L47
	}
L38:
	;
	if v129 == int32(0) {
		goto L37
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	if v129 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))))
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 102, 1))))
	v137 = v135 | v136
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v137)
	goto L37
L42:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))))
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 102, 1))))
	v143 = v139 & (v140 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v143)
	goto L44
L43:
	;
	goto L44
L44:
	;
	v145 = F_strlen(m, v130)
	mBase = m.M
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 48, 4)))
	v150 = m.T0[v149].(func(*base.Module, int32, int32, int32, int32) int32)(m, v128, v130, v145, v147)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L2
	} else {
		goto L45
	}
L45:
	;
	if v150 != 0 {
		goto L1
	} else {
		goto L46
	}
L46:
	;
	goto L37
L47:
	;
	if v159 != 0 {
		goto L1
	} else {
		goto L48
	}
L48:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
	v163 = v45 + int32(48)
	v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 8)))
	v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 8)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 72, 4)))
	v170 = m.T0[v169].(func(*base.Module, int32, int64, int32) int32)(m, v161, v164+v165, int32(0))
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L2
	} else {
		goto L49
	}
L49:
	;
	if v170 != 0 {
		goto L1
	} else {
		goto L50
	}
L50:
	;
	v173 = v45 + int32(32)
	v174 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 8)))
	if v174 != int64(-9223372036854775807-1) {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	v213 = v45 + int32(40)
	v214 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 8)))
	if v214 != int64(9223372036854775807) {
		goto L64
	} else {
		goto L65
	}
L52:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 28, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 72, 4)))
	v198 = m.T0[v197].(func(*base.Module, int32, int64, int32) int32)(m, v194, v174, int32(0))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L2
	} else {
		goto L59
	}
L53:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(88))), 0, 4)))
	if v179 != 0 {
		goto L52
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 28, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 8, 4)))
	if v187 == int32(0) {
		goto L51
	} else {
		goto L58
	}
L56:
	;
	v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(40))), 0, 8)))
	if v182|v174 != int64(0) {
		goto L52
	} else {
		goto L57
	}
L57:
	;
	goto L55
L58:
	;
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 1))))
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 102, 1))))
	v192 = v190 | v191
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 1))) = uint8(v192)
	goto L51
L59:
	;
	if v198 != 0 {
		goto L1
	} else {
		goto L60
	}
L60:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 28, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 8, 4)))
	if v201 == int32(0) {
		goto L51
	} else {
		goto L61
	}
L61:
	;
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 1))))
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 102, 1))))
	v208 = v204 & (v205 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 1))) = uint8(v208)
	goto L51
L62:
	;
	v251 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 8)))
	v253 = v45 + int32(56)
	v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 8)))
	if v254 != int64(-9223372036854775807-1) {
		goto L78
	} else {
		goto L79
	}
L63:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 72, 4)))
	v237 = m.T0[v236].(func(*base.Module, int32, int64, int32) int32)(m, v233, v214, int32(0))
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L2
	} else {
		goto L71
	}
L64:
	;
	if v214 != int64(0) {
		goto L63
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 8, 4)))
	if v226 == int32(0) {
		goto L62
	} else {
		goto L70
	}
L67:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(88))), 0, 4)))
	if v221 != 0 {
		goto L63
	} else {
		goto L68
	}
L68:
	;
	v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 8)))
	if v222 != int64(0) {
		goto L63
	} else {
		goto L69
	}
L69:
	;
	goto L66
L70:
	;
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 1))))
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 102, 1))))
	v231 = v229 | v230
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 1))) = uint8(v231)
	goto L62
L71:
	;
	if v237 != 0 {
		goto L1
	} else {
		goto L72
	}
L72:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 8, 4)))
	if v240 == int32(0) {
		goto L62
	} else {
		goto L73
	}
L73:
	;
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 1))))
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 102, 1))))
	v247 = v243 & (v244 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 1))) = uint8(v247)
	goto L62
L74:
	;
	v305 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 8)))
	v307 = v45 - int32(-64)
	v308 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 8)))
	if v308 != int64(9223372036854775807) {
		goto L94
	} else {
		goto L95
	}
L75:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 72, 4)))
	v289 = m.T0[v288].(func(*base.Module, int32, int64, int32) int32)(m, v285, v266, int32(0))
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L2
	} else {
		goto L87
	}
L76:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 8, 4)))
	if v278 == int32(0) {
		goto L74
	} else {
		goto L86
	}
L77:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(88))), 0, 4)))
	if v270 != 0 {
		goto L75
	} else {
		goto L84
	}
L78:
	;
	if v251 == int64(-9223372036854775807-1) {
		v266 = v254
		goto L77
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 8))) = v251
	if v251 == int64(-9223372036854775807-1) {
		goto L76
	} else {
		goto L83
	}
L81:
	;
	v259 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 8)))
	v260 = v259 + v251
	if v260 <= v254 {
		v266 = v254
		goto L77
	} else {
		goto L82
	}
L82:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 8))) = v260
	v266 = v260
	goto L77
L83:
	;
	v266 = v251
	goto L77
L84:
	;
	v271 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 8)))
	if v271|v251 != int64(0) {
		goto L75
	} else {
		goto L85
	}
L85:
	;
	goto L76
L86:
	;
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 1))))
	v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 102, 1))))
	v283 = v281 | v282
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 1))) = uint8(v283)
	goto L74
L87:
	;
	if v289 != 0 {
		goto L1
	} else {
		goto L88
	}
L88:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 8, 4)))
	if v292 == int32(0) {
		goto L74
	} else {
		goto L89
	}
L89:
	;
	v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 1))))
	v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 102, 1))))
	v299 = v295 & (v296 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 1))) = uint8(v299)
	goto L74
L90:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 40, 4)))
	v363 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 8)))
	if v363 != int64(0) {
		goto L108
	} else {
		goto L109
	}
L91:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4)))
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 4)))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 72, 4)))
	v346 = m.T0[v345].(func(*base.Module, int32, int64, int32) int32)(m, v342, v340, int32(0))
	mBase = m.M
	v347 = m.ExcPending
	if v347 != 0 {
		goto L2
	} else {
		goto L104
	}
L92:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 8, 4)))
	if v333 == int32(0) {
		goto L90
	} else {
		goto L103
	}
L93:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(88))), 0, 4)))
	if v324 != 0 {
		v340 = v320
		goto L91
	} else {
		goto L100
	}
L94:
	;
	if v305 == int64(9223372036854775807) {
		v340 = v308
		goto L91
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 8))) = v305
	if v305 == int64(9223372036854775807) {
		goto L92
	} else {
		goto L99
	}
L97:
	;
	v313 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 8)))
	v314 = v313 + v305
	if v308 <= v314 {
		v320 = v308
		goto L93
	} else {
		goto L98
	}
L98:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 8))) = v314
	v320 = v314
	goto L93
L99:
	;
	v320 = v305
	goto L93
L100:
	;
	if v305 != int64(0) {
		v340 = v320
		goto L91
	} else {
		goto L101
	}
L101:
	;
	v327 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 8)))
	if v327 != int64(0) {
		v340 = v320
		goto L91
	} else {
		goto L102
	}
L102:
	;
	goto L92
L103:
	;
	v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 1))))
	v337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 102, 1))))
	v338 = v336 | v337
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 1))) = uint8(v338)
	goto L90
L104:
	;
	if v346 != 0 {
		goto L1
	} else {
		goto L105
	}
L105:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 8, 4)))
	if v349 == int32(0) {
		goto L90
	} else {
		goto L106
	}
L106:
	;
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 1))))
	v353 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 102, 1))))
	v356 = v352 & (v353 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 1))) = uint8(v356)
	goto L90
L107:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4)))
	if v505&int32(68) != int32(64) {
		goto L140
	} else {
		goto L141
	}
L108:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 88, 8))) = v363
	v370 = v22 + int32(4)
	v372 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(88))), 0, 8)))
	if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v372-int64(67908586878892801)) {
		goto L113
	} else {
		goto L114
	}
L109:
	;
	goto L110
L110:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 8, 4)))
	if v488 != 0 {
		goto L135
	} else {
		goto L136
	}
L111:
	;
	v394 = v22 + int32(52)
	v396 = v22 + int32(4)
	v397 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 24, 4))) = v397
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 28, 1))) = uint8(v397)
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 20, 4)))
	v405 = base.I32_rem_s(v401+int32(1900), int32(10000))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4))) = v405
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 4, 4))) = v407 + int32(1)
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 8, 4))) = v411
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 12, 4))) = v413
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 16, 4))) = v415
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 20, 4))) = v417
	goto L117
L112:
	;
	goto L111
L113:
	;
	v381 = int32(0)
	F___secs_to_zone(m, v22+int32(36), v22+int32(40), v381, v22+int32(44))
	mBase = m.M
	v385 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 36, 4))))
	v387 = F___secs_to_tm(m, v372+v385, v370)
	mBase = m.M
	if v381 <= v387 {
		goto L112
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	v390 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 4))) = int32(61)
	goto L112
L116:
	;
	goto L115
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 84, 4))) = int32(1)
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4)))
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 80, 4)))
	v426 = m.T0[v425].(func(*base.Module, int32, int32, int32) int32)(m, v362, v22+int32(52), int32(6))
	mBase = m.M
	v427 = m.ExcPending
	if v427 != 0 {
		goto L2
	} else {
		goto L118
	}
L118:
	;
	if v426 != 0 {
		goto L1
	} else {
		goto L119
	}
L119:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 40, 4)))
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 8, 4)))
	if v429 != 0 {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v430 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 1))))
	v431 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 102, 1))))
	v434 = v430 & (v431 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 1))) = uint8(v434)
	goto L122
L121:
	;
	goto L122
L122:
	;
	v441 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(base.Ui32(v61)>>(uint(int32(3))%32))&int32(536870908), int32(27569456), 4)))))
	if int32(base.Ui32(v441)>>(uint(v61)%32))&int32(1) != 0 {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	v470 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 8)))
	v472 = base.F64_convert_i64_s(v469 - v470)
	goto L131
L124:
	;
	v448 = m.G0
	v450 = v448 - int32(16)
	m.G0 = v450
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 8, 8))) = int64(0)
	v455 = int64(1000000000)
	v458 = F___wasi_clock_time_get(m, int32(0), v455, v450+int32(8))
	mBase = m.M
	v459 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 8, 8)))
	v461 = base.I64_div_u_s(v459, v455)
	goto L129
L125:
	;
	goto L126
L126:
	;
	v468 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(8))), 0, 8)))
	v469 = v468
	goto L123
L127:
	;
	v469 = v461
	goto L123
L129:
	;
	goto L130
L130:
	;
	m.G0 = v450 + int32(16)
	goto L127
L131:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 48, 4)))
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 0, 4)))
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 68, 4)))
	v476 = m.T0[v475].(func(*base.Module, int32, float64) int32)(m, v473, v472)
	mBase = m.M
	v477 = m.ExcPending
	if v477 != 0 {
		goto L2
	} else {
		goto L132
	}
L132:
	;
	if v476 != 0 {
		goto L1
	} else {
		goto L133
	}
L133:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 48, 4)))
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 8, 4)))
	if v479 == int32(0) {
		v504 = v472
		goto L107
	} else {
		goto L134
	}
L134:
	;
	v482 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 1))))
	v483 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 102, 1))))
	v486 = v482 & (v483 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 1))) = uint8(v486)
	v504 = v472
	goto L107
L135:
	;
	v489 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 1))))
	v490 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 102, 1))))
	v491 = v489 | v490
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 1))) = uint8(v491)
	goto L137
L136:
	;
	goto L137
L137:
	;
	v493 = float64(0)
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 48, 4)))
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 8, 4)))
	if v495 == int32(0) {
		v504 = v493
		goto L107
	} else {
		goto L138
	}
L138:
	;
	v498 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 1))))
	v499 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 102, 1))))
	v500 = v498 | v499
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 1))) = uint8(v500)
	v504 = v493
	goto L107
L139:
	;
	v715 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(base.Ui32(v61)>>(uint(int32(3))%32))&int32(536870908), int32(27569456), 4)))))
	if int32(base.Ui32(v715)>>(uint(v61)%32))&int32(1) != 0 {
		goto L190
	} else {
		goto L191
	}
L140:
	;
	if v505&int32(12) == int32(0) {
		goto L158
	} else {
		goto L159
	}
L141:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 4)))
	if v510 == int32(0) {
		goto L140
	} else {
		goto L142
	}
L142:
	;
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4)))
	v517 = v510*int32(96) + int32(27550640)
	v518 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 48, 8)))
	v519 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 24, 8)))
	v520 = v518 + v519
	if v520 != int64(0) {
		goto L144
	} else {
		goto L145
	}
L143:
	;
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 36, 4)))
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 4)))
	v557 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552*int32(96)+int32(27550640))), 24, 8)))
	if v557 != int64(0) {
		goto L151
	} else {
		goto L152
	}
L144:
	;
	v523 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 8)))
	v524 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 8)))
	v526 = base.I64_div_s(v523+v524, v520)
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 4)))
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 72, 4)))
	v530 = m.T0[v529].(func(*base.Module, int32, int64, int32) int32)(m, v513, v526, int32(0))
	mBase = m.M
	v531 = m.ExcPending
	if v531 != 0 {
		goto L2
	} else {
		goto L147
	}
L145:
	;
	goto L146
L146:
	;
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 8, 4)))
	if v542 == int32(0) {
		goto L143
	} else {
		goto L150
	}
L147:
	;
	if v530 != 0 {
		goto L1
	} else {
		goto L148
	}
L148:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4)))
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 8, 4)))
	if v533 == int32(0) {
		goto L143
	} else {
		goto L149
	}
L149:
	;
	v536 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 0, 1))))
	v537 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 102, 1))))
	v540 = v536 & (v537 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 0, 1))) = uint8(v540)
	goto L143
L150:
	;
	v545 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 0, 1))))
	v546 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 102, 1))))
	v547 = v545 | v546
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 0, 1))) = uint8(v547)
	goto L143
L151:
	;
	v560 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 8)))
	v561 = base.I64_div_s(v560, v557)
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 0, 4)))
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 72, 4)))
	v565 = m.T0[v564].(func(*base.Module, int32, int64, int32) int32)(m, v551, v561, int32(0))
	mBase = m.M
	v566 = m.ExcPending
	if v566 != 0 {
		goto L2
	} else {
		goto L154
	}
L152:
	;
	goto L153
L153:
	;
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 8, 4)))
	if v577 == int32(0) {
		goto L139
	} else {
		goto L157
	}
L154:
	;
	if v565 != 0 {
		goto L1
	} else {
		goto L155
	}
L155:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 36, 4)))
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 8, 4)))
	if v568 == int32(0) {
		goto L139
	} else {
		goto L156
	}
L156:
	;
	v571 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 0, 1))))
	v572 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 102, 1))))
	v575 = v571 & (v572 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 0, 1))) = uint8(v575)
	goto L139
L157:
	;
	v580 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 0, 1))))
	v581 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 102, 1))))
	v582 = v580 | v581
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 0, 1))) = uint8(v582)
	goto L139
L158:
	;
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4)))
	if base.F64_ne(v504, float64(0)) != 0 {
		goto L162
	} else {
		goto L163
	}
L159:
	;
	goto L160
L160:
	;
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4)))
	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 8, 4)))
	if v692 != 0 {
		goto L185
	} else {
		goto L186
	}
L161:
	;
	v621 = v45 + int32(16)
	v622 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 0, 8)))
	if v622 == int64(0) {
		goto L169
	} else {
		goto L170
	}
L162:
	;
	v592 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 8)))
	v593 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 8)))
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 4)))
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 68, 4)))
	v599 = m.T0[v598].(func(*base.Module, int32, float64) int32)(m, v589, base.F64_div(base.F64_convert_i64_s(v592+v593), v504))
	mBase = m.M
	v600 = m.ExcPending
	if v600 != 0 {
		goto L2
	} else {
		goto L165
	}
L163:
	;
	goto L164
L164:
	;
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 8, 4)))
	if v611 == int32(0) {
		goto L161
	} else {
		goto L168
	}
L165:
	;
	if v599 != 0 {
		goto L1
	} else {
		goto L166
	}
L166:
	;
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4)))
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 8, 4)))
	if v602 == int32(0) {
		goto L161
	} else {
		goto L167
	}
L167:
	;
	v605 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 0, 1))))
	v606 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 102, 1))))
	v609 = v605 & (v606 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 0, 1))) = uint8(v609)
	goto L161
L168:
	;
	v614 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v611)), 0, 1))))
	v615 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 102, 1))))
	v616 = v614 | v615
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v611)), 0, 1))) = uint8(v616)
	goto L161
L169:
	;
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 36, 4)))
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 8, 4)))
	if v684 == int32(0) {
		goto L139
	} else {
		goto L184
	}
L170:
	;
	v630 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(base.Ui32(v61)>>(uint(int32(3))%32))&int32(536870908), int32(27569456), 4)))))
	if int32(base.Ui32(v630)>>(uint(v61)%32))&int32(1) != 0 {
		goto L172
	} else {
		goto L173
	}
L171:
	;
	v659 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 0, 8)))
	v661 = base.F64_convert_i64_s(v658 - v659)
	goto L179
L172:
	;
	v637 = m.G0
	v639 = v637 - int32(16)
	m.G0 = v639
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 8, 8))) = int64(0)
	v644 = int64(1000000000)
	v647 = F___wasi_clock_time_get(m, int32(0), v644, v639+int32(8))
	mBase = m.M
	v648 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 8, 8)))
	v650 = base.I64_div_u_s(v648, v644)
	goto L177
L173:
	;
	goto L174
L174:
	;
	v657 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(8))), 0, 8)))
	v658 = v657
	goto L171
L175:
	;
	v658 = v650
	goto L171
L177:
	;
	goto L178
L178:
	;
	m.G0 = v639 + int32(16)
	goto L175
L179:
	;
	if base.F64_eq(v661, float64(0)) != 0 {
		goto L169
	} else {
		goto L180
	}
L180:
	;
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 36, 4)))
	v665 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 8)))
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 0, 4)))
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 68, 4)))
	v670 = m.T0[v669].(func(*base.Module, int32, float64) int32)(m, v664, base.F64_div(base.F64_convert_i64_s(v665), v661))
	mBase = m.M
	v671 = m.ExcPending
	if v671 != 0 {
		goto L2
	} else {
		goto L181
	}
L181:
	;
	if v670 != 0 {
		goto L1
	} else {
		goto L182
	}
L182:
	;
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 36, 4)))
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 8, 4)))
	if v673 == int32(0) {
		goto L139
	} else {
		goto L183
	}
L183:
	;
	v676 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 0, 1))))
	v677 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 102, 1))))
	v680 = v676 & (v677 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 0, 1))) = uint8(v680)
	goto L139
L184:
	;
	v687 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684)), 0, 1))))
	v688 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 102, 1))))
	v689 = v687 | v688
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684)), 0, 1))) = uint8(v689)
	goto L139
L185:
	;
	v693 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 0, 1))))
	v694 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 102, 1))))
	v695 = v693 | v694
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 0, 1))) = uint8(v695)
	goto L187
L186:
	;
	goto L187
L187:
	;
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 36, 4)))
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 8, 4)))
	if v698 == int32(0) {
		goto L139
	} else {
		goto L188
	}
L188:
	;
	v701 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 0, 1))))
	v702 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 102, 1))))
	v703 = v701 | v702
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 0, 1))) = uint8(v703)
	goto L139
L189:
	;
	v925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4)))
	if v925&int32(8) != 0 {
		v939 = int64(1)
		goto L233
	} else {
		goto L234
	}
L190:
	;
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 44, 4)))
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 8, 4)))
	if v720 != 0 {
		goto L193
	} else {
		goto L194
	}
L191:
	;
	goto L192
L192:
	;
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 44, 4)))
	v824 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(8))), 0, 8)))
	if v824 != int64(0) {
		goto L214
	} else {
		goto L215
	}
L193:
	;
	v721 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v720)), 0, 1))))
	v722 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 102, 1))))
	v723 = v721 | v722
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v720)), 0, 1))) = uint8(v723)
	goto L195
L194:
	;
	goto L195
L195:
	;
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 52, 4)))
	v728 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(16))), 0, 8)))
	if v728 != int64(0) {
		goto L197
	} else {
		goto L198
	}
L196:
	;
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 56, 4)))
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 0, 4)))
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 72, 4)))
	v817 = m.T0[v816].(func(*base.Module, int32, int64, int32) int32)(m, v812, int64(1), int32(1))
	mBase = m.M
	v818 = m.ExcPending
	if v818 != 0 {
		goto L2
	} else {
		goto L211
	}
L197:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 88, 8))) = v728
	v735 = v22 + int32(4)
	v737 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(88))), 0, 8)))
	if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v737-int64(67908586878892801)) {
		goto L202
	} else {
		goto L203
	}
L198:
	;
	goto L199
L199:
	;
	v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 8, 4)))
	if v803 == int32(0) {
		goto L196
	} else {
		goto L210
	}
L200:
	;
	v759 = v22 + int32(52)
	v761 = v22 + int32(4)
	v762 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 24, 4))) = v762
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 28, 1))) = uint8(v762)
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 20, 4)))
	v770 = base.I32_rem_s(v766+int32(1900), int32(10000))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 0, 4))) = v770
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 4, 4))) = v772 + int32(1)
	v776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 8, 4))) = v776
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 12, 4))) = v778
	v780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 16, 4))) = v780
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 20, 4))) = v782
	goto L206
L201:
	;
	goto L200
L202:
	;
	v746 = int32(0)
	F___secs_to_zone(m, v22+int32(36), v22+int32(40), v746, v22+int32(44))
	mBase = m.M
	v750 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v735)), 36, 4))))
	v752 = F___secs_to_tm(m, v737+v750, v735)
	mBase = m.M
	if v746 <= v752 {
		goto L201
	} else {
		goto L205
	}
L203:
	;
	goto L204
L204:
	;
	v755 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755)), 0, 4))) = int32(61)
	goto L201
L205:
	;
	goto L204
L206:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 84, 4))) = int32(1)
	v789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 0, 4)))
	v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789)), 80, 4)))
	v791 = m.T0[v790].(func(*base.Module, int32, int32, int32) int32)(m, v725, v22+int32(52), int32(6))
	mBase = m.M
	v792 = m.ExcPending
	if v792 != 0 {
		goto L2
	} else {
		goto L207
	}
L207:
	;
	if v791 != 0 {
		goto L1
	} else {
		goto L208
	}
L208:
	;
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 52, 4)))
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 8, 4)))
	if v794 == int32(0) {
		goto L196
	} else {
		goto L209
	}
L209:
	;
	v797 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 0, 1))))
	v798 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 102, 1))))
	v801 = v797 & (v798 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 0, 1))) = uint8(v801)
	goto L196
L210:
	;
	v806 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 0, 1))))
	v807 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 102, 1))))
	v808 = v806 | v807
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 0, 1))) = uint8(v808)
	goto L196
L211:
	;
	if v817 == int32(0) {
		goto L189
	} else {
		goto L212
	}
L212:
	;
	goto L1
L213:
	;
	v908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 52, 4)))
	v909 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v908)), 8, 4)))
	if v909 != 0 {
		goto L228
	} else {
		goto L229
	}
L214:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 88, 8))) = v824
	v831 = v22 + int32(4)
	v833 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(88))), 0, 8)))
	if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v833-int64(67908586878892801)) {
		goto L219
	} else {
		goto L220
	}
L215:
	;
	goto L216
L216:
	;
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v821)), 8, 4)))
	if v899 == int32(0) {
		goto L213
	} else {
		goto L227
	}
L217:
	;
	v855 = v22 + int32(52)
	v857 = v22 + int32(4)
	v858 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 24, 4))) = v858
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 28, 1))) = uint8(v858)
	v862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 20, 4)))
	v866 = base.I32_rem_s(v862+int32(1900), int32(10000))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 0, 4))) = v866
	v868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 4, 4))) = v868 + int32(1)
	v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 8, 4))) = v872
	v874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 12, 4))) = v874
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 16, 4))) = v876
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 20, 4))) = v878
	goto L223
L218:
	;
	goto L217
L219:
	;
	v842 = int32(0)
	F___secs_to_zone(m, v22+int32(36), v22+int32(40), v842, v22+int32(44))
	mBase = m.M
	v846 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 36, 4))))
	v848 = F___secs_to_tm(m, v833+v846, v831)
	mBase = m.M
	if v842 <= v848 {
		goto L218
	} else {
		goto L222
	}
L220:
	;
	goto L221
L221:
	;
	v851 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851)), 0, 4))) = int32(61)
	goto L218
L222:
	;
	goto L221
L223:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 84, 4))) = int32(1)
	v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v821)), 0, 4)))
	v886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 80, 4)))
	v887 = m.T0[v886].(func(*base.Module, int32, int32, int32) int32)(m, v821, v22+int32(52), int32(6))
	mBase = m.M
	v888 = m.ExcPending
	if v888 != 0 {
		goto L2
	} else {
		goto L224
	}
L224:
	;
	if v887 != 0 {
		goto L1
	} else {
		goto L225
	}
L225:
	;
	v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 44, 4)))
	v890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 8, 4)))
	if v890 == int32(0) {
		goto L213
	} else {
		goto L226
	}
L226:
	;
	v893 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 0, 1))))
	v894 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 102, 1))))
	v897 = v893 & (v894 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 0, 1))) = uint8(v897)
	goto L213
L227:
	;
	v902 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v899)), 0, 1))))
	v903 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v821)), 102, 1))))
	v904 = v902 | v903
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v899)), 0, 1))) = uint8(v904)
	goto L213
L228:
	;
	v910 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 0, 1))))
	v911 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v908)), 102, 1))))
	v912 = v910 | v911
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 0, 1))) = uint8(v912)
	goto L230
L229:
	;
	goto L230
L230:
	;
	v914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 56, 4)))
	v917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v914)), 0, 4)))
	v918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v917)), 72, 4)))
	v919 = m.T0[v918].(func(*base.Module, int32, int64, int32) int32)(m, v914, int64(0), int32(1))
	mBase = m.M
	v920 = m.ExcPending
	if v920 != 0 {
		goto L2
	} else {
		goto L231
	}
L231:
	;
	if v919 != 0 {
		goto L1
	} else {
		goto L232
	}
L232:
	;
	goto L189
L233:
	;
	v940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 60, 4)))
	v942 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v940)), 0, 4)))
	v943 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v942)), 72, 4)))
	v944 = m.T0[v943].(func(*base.Module, int32, int64, int32) int32)(m, v940, v939, int32(1))
	mBase = m.M
	v945 = m.ExcPending
	if v945 != 0 {
		goto L2
	} else {
		goto L240
	}
L234:
	;
	if v925&int32(2) != 0 {
		v939 = int64(2)
		goto L233
	} else {
		goto L235
	}
L235:
	;
	if v925&int32(64) != 0 {
		v939 = int64(3)
		goto L233
	} else {
		goto L236
	}
L236:
	;
	if v925&int32(128) != 0 {
		goto L237
	} else {
		goto L238
	}
L237:
	;
	v938 = int64(4)
	goto L239
L238:
	;
	v938 = int64(5)
	goto L239
L239:
	;
	v939 = v938
	goto L233
L240:
	;
	if v944 != 0 {
		goto L1
	} else {
		goto L241
	}
L241:
	;
	v946 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v24)
	mBase = m.M
	v947 = m.ExcPending
	if v947 != 0 {
		goto L2
	} else {
		goto L242
	}
L242:
	;
	if v946 != 0 {
		goto L1
	} else {
		goto L243
	}
L243:
	;
	if v48 == int32(196) {
		goto L1
	} else {
		goto L244
	}
L244:
	;
	goto L9
L245:
	;
	goto L9
L246:
	;
	v970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v968)), 20, 4)))
	if v48 == v970 {
		v45 = v45 + int32(96)
		v46 = v968
		v48 = v48 + int32(1)
		goto L7
	} else {
		goto L247
	}
L247:
	;
	goto L8
L248:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL22innodb_lock_waits_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(12586)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18744976)
	return int32(0)
}
func F__ZL22innodb_tmpdir_validateP3THDP16st_mysql_sys_varPvP14st_mysql_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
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
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v145 int32
	_ = v145
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	var v224 int32
	_ = v224
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	v9 = m.G0
	v11 = v9 - int32(4688)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 684, 4))) = int32(4000)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32, int32, int32) int32)(m, l3, v11+int32(688), v11+int32(684))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v11 + int32(4688)
	return v264
L2:
	;
	return int32(0)
L3:
	;
	if v20 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v26 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v26
	v264 = v26
	goto L1
L5:
	;
	goto L6
L6:
	;
	v29 = F_strlen(m, v20)
	mBase = m.M
	if base.Ui32(int32(513)) <= base.Ui32(v29) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(512)
	v34 = int32(1)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, v34, int32(1210), int32(8484739), v11)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L2
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v44 = F_my_realpath(m, v11+int32(160), v20)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L2
	} else {
		goto L11
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	v264 = v34
	goto L1
L11:
	;
	v47 = v11 + int32(160)
	v48 = F_strlen(m, v47)
	mBase = m.M
	v52 = F_access(m, v47, int32(0))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L2
	} else {
		goto L12
	}
L12:
	;
	if v52 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v54 = int32(1)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, v54, int32(1210), int32(8831751), int32(0))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L2
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v66 = F_access(m, v11+int32(160), int32(6))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L2
	} else {
		goto L17
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	v264 = v54
	goto L1
L17:
	;
	if v66 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v68 = int32(1)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, v68, int32(1210), int32(8842312), int32(0))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L2
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v82 = F_my_stat(m, v11+int32(160), v11+int32(16), int32(0))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L2
	} else {
		goto L24
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	v264 = v68
	goto L1
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v259
	v264 = v258
	goto L1
L23:
	;
	v97 = m.G0
	v99 = v97 - int32(1040)
	m.G0 = v99
	v102 = v99 + int32(16)
	v104 = v11 + int32(160)
	v108 = F_strmake(m, v102, v104, v11+int32(670)-v104)
	mBase = m.M
	if v108 == v102 {
		goto L29
	} else {
		goto L30
	}
L24:
	;
	if v82 == int32(0) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 41, 1))))
	if v86&int32(64) != 0 {
		goto L23
	} else {
		goto L26
	}
L26:
	;
	v89 = int32(0)
	v90 = int32(1)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, v90, int32(1210), int32(8929973), v89)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L2
	} else {
		goto L27
	}
L27:
	;
	v258 = v90
	v259 = v89
	goto L22
L28:
	;
	v124 = v99 + int32(528)
	v129 = F_strmake(m, v124, int32(27402128), int32(510))
	mBase = m.M
	if v129 == v124 {
		goto L34
	} else {
		goto L35
	}
L29:
	;
	goto L28
L30:
	;
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108-int32(1))), 0, 1))))
	if v112 == int32(0) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	if v112 == int32(47) {
		goto L29
	} else {
		goto L32
	}
L32:
	;
	v117 = int32(47)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 2))) = uint16(v117)
	goto L29
L33:
	;
	v145 = v99 + int32(528)
	v152 = v145
	v153 = v145 - int32(1)
	goto L39
L34:
	;
	goto L33
L35:
	;
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129-int32(1))), 0, 1))))
	if v133 == int32(0) {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	if v133 == int32(47) {
		goto L34
	} else {
		goto L37
	}
L37:
	;
	v138 = int32(47)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 2))) = uint16(v138)
	goto L34
L38:
	;
	v164 = int32(1)
	v166 = v99 + int32(16)
	v173 = v166
	v174 = v166 - v164
	goto L48
L39:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 1))))
	if v155 != int32(47) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v152 = v152 + int32(1)
	v153 = v161
	goto L39
L42:
	;
	if v155 != 0 {
		v161 = v153
		goto L41
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v161 = v152
	goto L41
L45:
	;
	v160 = v153 - v145 + int32(1)
	goto L38
L46:
	;
	m.G0 = v99 + int32(1040)
	if v237 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L47:
	;
	if base.Ui32(v181) < base.Ui32(v160) {
		v237 = v164
		goto L46
	} else {
		goto L55
	}
L48:
	;
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 1))))
	if v176 != int32(47) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v173 = v173 + int32(1)
	v174 = v182
	goto L48
L51:
	;
	if v176 != 0 {
		v182 = v174
		goto L50
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v182 = v173
	goto L50
L54:
	;
	v181 = v174 - v166 + int32(1)
	goto L47
L55:
	;
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397924, 0, 1))))
	if v187 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v194 = int32(0)
	if v160 == v194 {
		v218 = v194
		goto L60
	} else {
		goto L61
	}
L57:
	;
	goto L58
L58:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406124, 0, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 108, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 4, 4)))
	v233 = m.T0[v232].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v224, v99+int32(16), v181, v99+int32(528), v160, v99+int32(15))
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L2
	} else {
		goto L68
	}
L59:
	;
	v237 = base.B2i32(v218 != int32(0))
	goto L46
L60:
	;
	goto L59
L61:
	;
	v199 = v99 + int32(528)
	v200 = v99 + int32(16)
	v201 = v160
	goto L62
L62:
	;
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))))
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))))
	if v205 == v206 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v218 = v205 - v206
	goto L60
L64:
	;
	v208 = int32(1)
	v213 = v201 - v208
	if v213 != 0 {
		v199 = v199 + v208
		v200 = v200 + v208
		v201 = v213
		goto L62
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	goto L63
L67:
	;
	v218 = v194
	goto L60
L68:
	;
	v237 = base.B2i32(v233 != int32(0))
	goto L46
L69:
	;
	v243 = int32(0)
	v244 = int32(1)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, v244, int32(1210), int32(8842237), v243)
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L2
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	v256 = F_thd_memdup(m, l0, v11+int32(160), v48+int32(1))
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L2
	} else {
		goto L73
	}
L72:
	;
	v258 = v244
	v259 = v243
	goto L22
L73:
	;
	v258 = int32(0)
	v259 = v256
	goto L22
}

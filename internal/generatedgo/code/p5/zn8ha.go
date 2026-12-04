package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN8ha_maria10index_lastEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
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
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 852, 4)))
	m.T0[v5].(func(*base.Module, int32, int32))(m, l0, v3)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
		v12 = F_maria_rlast(m, v10, l1, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			return v12
		}
	}
}
func F__ZN8ha_maria10index_nextEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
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
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 852, 4)))
	m.T0[v5].(func(*base.Module, int32, int32))(m, l0, v3)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
		v12 = F_maria_rnext(m, v10, l1, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			return v12
		}
	}
}
func F__ZN8ha_maria10index_prevEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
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
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 852, 4)))
	m.T0[v5].(func(*base.Module, int32, int32))(m, l0, v3)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
		v12 = F_maria_rprev(m, v10, l1, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			return v12
		}
	}
}
func F__ZN8ha_maria10update_rowEPKhS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int64
	_ = v13
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int64
	_ = v77
	var v78 int64
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v87 int64
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v108 int32
	_ = v108
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v218 int64
	_ = v218
	var v219 int64
	_ = v219
	var v226 int64
	_ = v226
	var v228 int64
	_ = v228
	var v229 int64
	_ = v229
	var v230 int64
	_ = v230
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v270 int32
	_ = v270
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v352 int32
	_ = v352
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v476 int32
	_ = v476
	var v494 int64
	_ = v494
	var v496 int32
	_ = v496
	var v497 int64
	_ = v497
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
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v530 int32
	_ = v530
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v559 int32
	_ = v559
	var v563 int32
	_ = v563
	var v565 int32
	_ = v565
	var v570 int32
	_ = v570
	var v575 int32
	_ = v575
	var v593 int32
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
	var v605 float64
	_ = v605
	var v606 float64
	_ = v606
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v618 float64
	_ = v618
	var v620 int32
	_ = v620
	var v626 int32
	_ = v626
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v651 int32
	_ = v651
	var v658 float64
	_ = v658
	var v660 int32
	_ = v660
	var v666 int32
	_ = v666
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v676 int32
	_ = v676
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v700 int32
	_ = v700
	var v728 int32
	_ = v728
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v745 int32
	_ = v745
	var v767 int32
	_ = v767
	var v775 int32
	_ = v775
	var v776 int64
	_ = v776
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v786 int64
	_ = v786
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v792 int32
	_ = v792
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v815 int32
	_ = v815
	var v820 int32
	_ = v820
	var v825 int32
	_ = v825
	var v830 int64
	_ = v830
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v840 int32
	_ = v840
	var v841 int64
	_ = v841
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v853 int32
	_ = v853
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v857 int64
	_ = v857
	var v859 int32
	_ = v859
	var v874 int32
	_ = v874
	var v876 int32
	_ = v876
	var v881 int64
	_ = v881
	var v892 int32
	_ = v892
	var v895 int64
	_ = v895
	var v906 int32
	_ = v906
	var v917 int32
	_ = v917
	var v922 int64
	_ = v922
	var v930 int32
	_ = v930
	var v931 int32
	_ = v931
	var v932 int32
	_ = v932
	var v933 int32
	_ = v933
	var v935 int32
	_ = v935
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
	var v947 int32
	_ = v947
	var v948 int32
	_ = v948
	var v949 int32
	_ = v949
	var v950 int32
	_ = v950
	var v951 int32
	_ = v951
	var v957 int64
	_ = v957
	var v958 int32
	_ = v958
	var v959 int32
	_ = v959
	var v965 int32
	_ = v965
	var v966 int32
	_ = v966
	var v967 int32
	_ = v967
	var v968 int32
	_ = v968
	var v974 int64
	_ = v974
	var v975 int64
	_ = v975
	var v976 int64
	_ = v976
	var v977 int64
	_ = v977
	var v978 int64
	_ = v978
	var v981 int32
	_ = v981
	var v984 int32
	_ = v984
	var v985 int32
	_ = v985
	var v991 int64
	_ = v991
	var v994 int64
	_ = v994
	var v998 float32
	_ = v998
	var v999 float32
	_ = v999
	var v1002 float32
	_ = v1002
	var v1004 float64
	_ = v1004
	var v1005 float64
	_ = v1005
	var v1008 float64
	_ = v1008
	var v1010 int64
	_ = v1010
	var v1011 int64
	_ = v1011
	var v1012 int64
	_ = v1012
	var v1013 int64
	_ = v1013
	var v1014 int64
	_ = v1014
	var v1017 int64
	_ = v1017
	var v1018 int64
	_ = v1018
	var v1022 int64
	_ = v1022
	var v1024 int32
	_ = v1024
	var v1030 int64
	_ = v1030
	var v1031 int64
	_ = v1031
	var v1032 int64
	_ = v1032
	var v1033 int64
	_ = v1033
	var v1034 int64
	_ = v1034
	var v1037 int32
	_ = v1037
	var v1040 int32
	_ = v1040
	var v1041 int32
	_ = v1041
	var v1047 int64
	_ = v1047
	var v1050 int64
	_ = v1050
	var v1054 float32
	_ = v1054
	var v1055 float32
	_ = v1055
	var v1058 float32
	_ = v1058
	var v1060 float64
	_ = v1060
	var v1061 float64
	_ = v1061
	var v1064 float64
	_ = v1064
	var v1066 int64
	_ = v1066
	var v1067 int64
	_ = v1067
	var v1068 int64
	_ = v1068
	var v1069 int64
	_ = v1069
	var v1070 int64
	_ = v1070
	var v1073 int64
	_ = v1073
	var v1074 int64
	_ = v1074
	var v1078 int64
	_ = v1078
	var v1085 int64
	_ = v1085
	var v1089 int32
	_ = v1089
	var v1093 int32
	_ = v1093
	var v1094 int32
	_ = v1094
	var v1095 int32
	_ = v1095
	var v1096 int32
	_ = v1096
	var v1099 int32
	_ = v1099
	var v1100 int32
	_ = v1100
	var v1101 int32
	_ = v1101
	var v1104 int32
	_ = v1104
	var v1106 int32
	_ = v1106
	var v1109 int32
	_ = v1109
	var v1112 int32
	_ = v1112
	var v1113 int32
	_ = v1113
	var v1119 int32
	_ = v1119
	var v1130 int32
	_ = v1130
	var v1135 int64
	_ = v1135
	var v1143 int32
	_ = v1143
	var v1146 int32
	_ = v1146
	var v1147 int32
	_ = v1147
	var v1149 int32
	_ = v1149
	var v1150 int32
	_ = v1150
	var v1153 int32
	_ = v1153
	var v1154 int32
	_ = v1154
	var v1157 int32
	_ = v1157
	var v1160 int32
	_ = v1160
	var v1161 int32
	_ = v1161
	var v1164 int32
	_ = v1164
	var v1167 int32
	_ = v1167
	var v1168 int32
	_ = v1168
	var v1171 int32
	_ = v1171
	var v1174 int32
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1185 int32
	_ = v1185
	var v1190 int32
	_ = v1190
	var v1199 int32
	_ = v1199
	var v1203 int64
	_ = v1203
	var v1218 int32
	_ = v1218
	var v1219 int32
	_ = v1219
	var v1222 int32
	_ = v1222
	var v1225 int32
	_ = v1225
	var v1226 int32
	_ = v1226
	var v1229 int32
	_ = v1229
	var v1230 int32
	_ = v1230
	var v1233 int32
	_ = v1233
	var v1236 int32
	_ = v1236
	var v1237 int32
	_ = v1237
	var v1239 int32
	_ = v1239
	var v1242 int32
	_ = v1242
	var v1243 int64
	_ = v1243
	var v1244 int32
	_ = v1244
	var v1245 int32
	_ = v1245
	var v1246 int32
	_ = v1246
	var v1251 int64
	_ = v1251
	var v1252 int32
	_ = v1252
	var v1254 int32
	_ = v1254
	var v1255 int32
	_ = v1255
	var v1256 int32
	_ = v1256
	var v1259 int32
	_ = v1259
	var v1260 int32
	_ = v1260
	var v1263 int32
	_ = v1263
	var v1264 int32
	_ = v1264
	var v1267 int32
	_ = v1267
	var v1274 int64
	_ = v1274
	var v1278 int32
	_ = v1278
	var v1279 int32
	_ = v1279
	var v1282 int32
	_ = v1282
	var v1283 int32
	_ = v1283
	var v1285 int32
	_ = v1285
	var v1322 int32
	_ = v1322
	var v1348 int32
	_ = v1348
	var v1349 int32
	_ = v1349
	var v1354 int32
	_ = v1354
	var v1355 int32
	_ = v1355
	var v1358 int32
	_ = v1358
	var v1364 int32
	_ = v1364
	var v1383 int32
	_ = v1383
	var v1415 int32
	_ = v1415
	var v1421 int32
	_ = v1421
	v4 = int32(0)
	v13 = int64(0)
	v30 = m.G0
	v32 = v30 - int32(16)
	m.G0 = v32
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1156, 4)))
	if v35 != int32(8) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v1415 + int32(16)
	return v1421
L2:
	;
	v50 = m.G0
	v52 = v50 - int32(2576)
	m.G0 = v52
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1032, 1))))
	if v54&int32(2) == int32(0) {
		goto L8
	} else {
		goto L9
	}
L3:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 752, 4)))
	if v40 != 0 {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(8726284)
	F_my_error(m, int32(1178), int32(0), v32)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	v1415 = v32
	v1421 = int32(1)
	goto L1
L7:
	;
	m.G0 = v52 + int32(2576)
	v1415 = v1383
	v1421 = v1364
	goto L1
L8:
	;
	v60 = m.G1
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+int32(368))), 0, 4)))
	goto L11
L9:
	;
	goto L10
L10:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 1358, 1))))
	if v67&int32(1) != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = int32(120)
	v1364 = int32(120)
	v1383 = v32
	goto L7
L12:
	;
	v71 = m.G1
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(368))), 0, 4)))
	goto L15
L13:
	;
	goto L14
L14:
	;
	v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 8)))
	v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 808, 8)))
	if base.Ui64(v78) <= base.Ui64(v77) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = int32(2)
	v1364 = int32(2)
	v1383 = v32
	goto L7
L16:
	;
	v81 = m.G1
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+int32(368))), 0, 4)))
	goto L19
L17:
	;
	goto L18
L18:
	;
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 112, 8)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 1284, 4)))
	v89 = m.T0[v88].(func(*base.Module, int32, int32) int32)(m, v34, l1)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L5
	} else {
		goto L22
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))) = int32(136)
	v1364 = int32(136)
	v1383 = v32
	goto L7
L20:
	;
	v1348 = F__ma_writeinfo(m, v34, int32(1))
	mBase = m.M
	v1349 = m.ExcPending
	if v1349 != 0 {
		goto L5
	} else {
		goto L322
	}
L21:
	;
	v1143 = m.G1
	v1146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1143+int32(368))), 0, 4)))
	goto L274
L22:
	;
	if v89 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 19, 1))))
	if v93 != 0 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L25
L25:
	;
	v1109 = m.G1
	v1112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1109+int32(368))), 0, 4)))
	goto L273
L26:
	;
	v98 = v4
	v108 = v4
	goto L29
L27:
	;
	goto L28
L28:
	;
	v176 = F__ma_mark_file_changed(m, v66)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L5
	} else {
		goto L39
	}
L29:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 1124, 4)))
	v124 = v123 + v98
	v126 = F_mi_unique_comp(m, v124, l2, l1, int32(1))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L5
	} else {
		goto L32
	}
L30:
	;
	goto L28
L31:
	;
	v144 = v108 + int32(1)
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 19, 1))))
	if base.Ui32(v144) < base.Ui32(v145) {
		v98 = v98 + int32(12)
		v108 = v144
		goto L29
	} else {
		goto L38
	}
L32:
	;
	if v126 == int32(0) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v130 = F__ma_unique_hash(m, v124, l2)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L5
	} else {
		goto L34
	}
L34:
	;
	v132 = F__ma_check_unique(m, v34, v124, l2, v130, v87)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L5
	} else {
		goto L35
	}
L35:
	;
	if v132 == int32(0) {
		goto L31
	} else {
		goto L36
	}
L36:
	;
	v136 = m.G1
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+int32(368))), 0, 4)))
	goto L37
L37:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
	v1322 = v140
	goto L20
L38:
	;
	goto L30
L39:
	;
	if v176 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v178 = m.G1
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178+int32(368))), 0, 4)))
	goto L43
L41:
	;
	goto L42
L42:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 664, 8))) = int64(-1)
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 608, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 892, 4)))
	if v186 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4)))
	v1322 = v182
	goto L20
L44:
	;
	v931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 1288, 4)))
	if v931 != 0 {
		goto L212
	} else {
		goto L213
	}
L45:
	;
	v906 = int32(0)
	v917 = v4
	v922 = v13
	v930 = int32(1)
	goto L44
L46:
	;
	goto L47
L47:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 1120, 4)))
	v194 = int32(0)
	v201 = v191 + int32(112)
	v202 = v194
	v211 = v194
	v213 = v4
	v218 = v13
	v219 = int64(1)
	goto L48
L48:
	;
	v226 = int64(1)
	v228 = v219 - v226
	v229 = v226 << (uint(v228) % 64)
	v230 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 288, 8)))
	if v229&v230 == int64(0) {
		v874 = v211
		v876 = v213
		v881 = v218
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v906 = v892
	v917 = v876
	v922 = v881
	v930 = base.B2i32(v874&int32(255) == int32(0))
	goto L44
L50:
	;
	v892 = v202 + int32(1)
	v895 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 892, 4))))
	if base.Ui64(v219) < base.Ui64(v895) {
		v201 = v201 + int32(116)
		v202 = v892
		v211 = v874
		v213 = v876
		v218 = v881
		v219 = v219 + int64(1)
		goto L48
	} else {
		goto L211
	}
L51:
	;
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201-int32(68))), 0, 1))))
	if v236 == int32(4) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v239 = int32(0)
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 1120, 4)))
	v247 = v244 + v202*int32(116)
	v248 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 40, 2))))
	if v248 != 0 {
		goto L56
	} else {
		goto L57
	}
L53:
	;
	goto L54
L54:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	v776 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 56, 8)))
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
	v778 = m.T0[v777].(func(*base.Module, int32, int32, int32, int32, int32, int64, int64) int32)(m, v34, v52+int32(28), v202, v185, l2, v87, v776)
	mBase = m.M
	v779 = m.ExcPending
	if v779 != 0 {
		goto L5
	} else {
		goto L184
	}
L55:
	;
	if v476 == int32(0) {
		v874 = v211
		v876 = v213
		v881 = v218
		goto L50
	} else {
		goto L114
	}
L56:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 72, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	v251 = v249
	v252 = v249
	v257 = v239
	v258 = v239
	v260 = v239
	v262 = v239
	v270 = v248
	goto L59
L57:
	;
	goto L58
L58:
	;
	v476 = int32(0)
	goto L55
L59:
	;
	if v252 != 0 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	goto L58
L61:
	;
	v284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252-int32(3))), 0, 1))))
	if v284 != 0 {
		goto L65
	} else {
		goto L66
	}
L62:
	;
	v343 = v258
	v344 = v260
	v347 = int32(0)
	goto L63
L63:
	;
	if v251 != 0 {
		goto L84
	} else {
		goto L85
	}
L64:
	;
	v343 = v339
	v344 = v340
	v347 = v252 - int32(24)
	goto L63
L65:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252-int32(16))), 0, 4)))
	v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v288)), 0, 1))))
	if v290&v284 != 0 {
		v339 = v258
		v340 = int32(0)
		goto L64
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252-int32(20))), 0, 4)))
	v296 = l1 + v295
	v299 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252-int32(10))), 0, 2))))
	if v299&int32(8) != 0 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	goto L67
L69:
	;
	v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252-int32(2))), 0, 1))))
	if v304 == int32(1) {
		goto L72
	} else {
		goto L73
	}
L70:
	;
	goto L71
L71:
	;
	if v299&int32(32) != 0 {
		goto L75
	} else {
		goto L76
	}
L72:
	;
	v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 1))))
	v339 = v307
	v340 = v304 + v296
	goto L64
L73:
	;
	goto L74
L74:
	;
	v309 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 2))))
	v339 = v309
	v340 = v304 + v296
	goto L64
L75:
	;
	v314 = v252 - int32(2)
	v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 1))))
	switch v315 - int32(1) {
	case 0:
		goto L83
	case 1:
		goto L82
	case 2:
		goto L81
	case 3:
		goto L80
	default:
		v329 = int32(0)
		goto L79
	}
L76:
	;
	goto L77
L77:
	;
	v337 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252-int32(8))), 0, 2))))
	v339 = v337
	v340 = v296
	goto L64
L78:
	;
	v332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 1))))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296+v332)), 0, 4)))
	v339 = v331
	v340 = v334
	goto L64
L79:
	;
	v331 = v329
	goto L78
L80:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4)))
	v329 = v328
	goto L79
L81:
	;
	v321 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 2))))
	v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296+int32(2))), 0, 1))))
	v331 = v321 | v324<<(uint(int32(16))%32)
	goto L78
L82:
	;
	v320 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 2))))
	v331 = v320
	goto L78
L83:
	;
	v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 1))))
	v331 = v319
	goto L78
L84:
	;
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251-int32(3))), 0, 1))))
	if v352 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L85:
	;
	v414 = v257
	v415 = v262
	v417 = int32(0)
	goto L86
L86:
	;
	if v414 != v344 {
		goto L106
	} else {
		goto L107
	}
L87:
	;
	v414 = v410
	v415 = v411
	v417 = v251 - int32(24)
	goto L86
L88:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251-int32(20))), 0, 4)))
	v367 = l2 + v366
	v370 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251-int32(10))), 0, 2))))
	if v370&int32(8) != 0 {
		goto L91
	} else {
		goto L92
	}
L89:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251-int32(16))), 0, 4)))
	v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v357)), 0, 1))))
	if v359&v352 == int32(0) {
		goto L88
	} else {
		goto L90
	}
L90:
	;
	v410 = int32(0)
	v411 = v262
	goto L87
L91:
	;
	v375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251-int32(2))), 0, 1))))
	if v375 == int32(1) {
		goto L94
	} else {
		goto L95
	}
L92:
	;
	goto L93
L93:
	;
	if v370&int32(32) != 0 {
		goto L97
	} else {
		goto L98
	}
L94:
	;
	v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 1))))
	v410 = v375 + v367
	v411 = v378
	goto L87
L95:
	;
	goto L96
L96:
	;
	v380 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 2))))
	v410 = v375 + v367
	v411 = v380
	goto L87
L97:
	;
	v385 = v251 - int32(2)
	v386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 1))))
	switch v386 - int32(1) {
	case 0:
		goto L105
	case 1:
		goto L104
	case 2:
		goto L103
	case 3:
		goto L102
	default:
		v400 = int32(0)
		goto L101
	}
L98:
	;
	goto L99
L99:
	;
	v408 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251-int32(8))), 0, 2))))
	v410 = v367
	v411 = v408
	goto L87
L100:
	;
	v403 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 1))))
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367+v403)), 0, 4)))
	v410 = v405
	v411 = v402
	goto L87
L101:
	;
	v402 = v400
	goto L100
L102:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 4)))
	v400 = v399
	goto L101
L103:
	;
	v392 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 2))))
	v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367+int32(2))), 0, 1))))
	v402 = v392 | v395<<(uint(int32(16))%32)
	goto L100
L104:
	;
	v391 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 2))))
	v402 = v391
	goto L100
L105:
	;
	v390 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 1))))
	v402 = v390
	goto L100
L106:
	;
	v419 = int32(1)
	if v344 == int32(0) {
		v476 = v419
		goto L55
	} else {
		goto L109
	}
L107:
	;
	goto L108
L108:
	;
	v430 = v270 - int32(1)
	if v430 != 0 {
		v251 = v417
		v252 = v347
		v257 = v414
		v258 = v343
		v260 = v344
		v262 = v415
		v270 = v430
		goto L59
	} else {
		goto L113
	}
L109:
	;
	if v414 == int32(0) {
		v476 = v419
		goto L55
	} else {
		goto L110
	}
L110:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 108, 4)))
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 8, 4)))
	v426 = m.T0[v425].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v250, v344, v343, v414, v415)
	mBase = m.M
	v427 = m.ExcPending
	if v427 != 0 {
		goto L5
	} else {
		goto L111
	}
L111:
	;
	if v426 != 0 {
		v476 = v419
		goto L55
	} else {
		goto L112
	}
L112:
	;
	goto L108
L113:
	;
	goto L60
L114:
	;
	v494 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1040, 4))))
	if v228 == v494 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v496 = v213 | int32(4)
	goto L117
L116:
	;
	v496 = v213
	goto L117
L117:
	;
	v497 = v218 | v229
	v499 = v52 + int32(48)
	v500 = m.G0
	v502 = v500 - int32(384)
	m.G0 = v502
	v505 = v34 + int32(552)
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 1120, 4)))
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507+v202*int32(116))), 72, 4)))
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 4)))
	v514 = F_maria_ftparser_call_initializer(m, v34, v202, int32(0))
	mBase = m.M
	v515 = m.ExcPending
	if v515 != 0 {
		goto L5
	} else {
		goto L120
	}
L118:
	;
	F_free_root(m, v505, int32(2))
	mBase = m.M
	v767 = m.ExcPending
	if v767 != 0 {
		goto L5
	} else {
		goto L182
	}
L119:
	;
	v530 = int32(-1)
	v533 = F_maria_ft_linearize(m, v502+int32(32), v505)
	mBase = m.M
	v534 = m.ExcPending
	if v534 != 0 {
		goto L5
	} else {
		goto L126
	}
L120:
	;
	if v514 != 0 {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v517 = v502 + int32(32)
	v518 = int32(0)
	base.MemoryFill(m, v517, v518, int32(340))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 28, 4))) = v518
	v525 = F__ma_ft_parse(m, v517, v34, v202, l1, v514, v505)
	mBase = m.M
	v526 = m.ExcPending
	if v526 != 0 {
		goto L5
	} else {
		goto L124
	}
L122:
	;
	goto L123
L123:
	;
	v745 = int32(-1)
	goto L118
L124:
	;
	if v525 == int32(0) {
		goto L119
	} else {
		goto L125
	}
L125:
	;
	goto L123
L126:
	;
	if v533 == int32(0) {
		v745 = v530
		goto L118
	} else {
		goto L127
	}
L127:
	;
	v538 = F_maria_ftparser_call_initializer(m, v34, v202, int32(0))
	mBase = m.M
	v539 = m.ExcPending
	if v539 != 0 {
		goto L5
	} else {
		goto L128
	}
L128:
	;
	if v538 == int32(0) {
		v745 = v530
		goto L118
	} else {
		goto L129
	}
L129:
	;
	v543 = v502 + int32(32)
	v544 = int32(0)
	base.MemoryFill(m, v543, v544, int32(340))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 28, 4))) = v544
	v551 = F__ma_ft_parse(m, v543, v34, v202, l2, v538, v505)
	mBase = m.M
	v552 = m.ExcPending
	if v552 != 0 {
		goto L5
	} else {
		goto L130
	}
L130:
	;
	if v551 != 0 {
		v745 = v530
		goto L118
	} else {
		goto L131
	}
L131:
	;
	v555 = F_maria_ft_linearize(m, v502+int32(32), v505)
	mBase = m.M
	v556 = m.ExcPending
	if v556 != 0 {
		goto L5
	} else {
		goto L132
	}
L132:
	;
	if v555 == int32(0) {
		v745 = v530
		goto L118
	} else {
		goto L133
	}
L133:
	;
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 0, 4)))
	if v559 != 0 {
		goto L136
	} else {
		goto L137
	}
L134:
	;
	v734 = F__ma_ft_erase(m, v34, v202, v499, v570, v87)
	mBase = m.M
	v735 = m.ExcPending
	if v735 != 0 {
		goto L5
	} else {
		goto L181
	}
L135:
	;
	v745 = v687
	goto L118
L136:
	;
	v563 = v502 + int32(32) | int32(6)
	v565 = v555
	v570 = v533
	v575 = v559
	goto L139
L137:
	;
	v700 = v555
	goto L138
L138:
	;
	v728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 0, 4)))
	if v728 == int32(0) {
		goto L177
	} else {
		goto L178
	}
L139:
	;
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 0, 4)))
	if v593 == int32(0) {
		goto L134
	} else {
		goto L141
	}
L140:
	;
	v700 = v693
	goto L138
L141:
	;
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 4, 4)))
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 4, 4)))
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 108, 4)))
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 8, 4)))
	v601 = m.T0[v600].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v512, v575, v597, v593, v598)
	mBase = m.M
	v602 = m.ExcPending
	if v602 != 0 {
		goto L5
	} else {
		goto L142
	}
L142:
	;
	if v601 == int32(0) {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v605 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 8, 8)))
	v606 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 8, 8)))
	v611 = base.F64_gt(base.F64_abs(base.F64_sub(v605, v606)), float64(1e-05))
	goto L145
L144:
	;
	v611 = int32(0)
	goto L145
L145:
	;
	v613 = base.B2i32(v601 < int32(0))
	if v613|v611 != 0 {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	if v87 == int64(-1) {
		goto L149
	} else {
		goto L150
	}
L147:
	;
	goto L148
L148:
	;
	v651 = base.B2i32(int32(0) < v601)
	if (v651|v611)&int32(1) != 0 {
		goto L158
	} else {
		goto L159
	}
L149:
	;
	v632 = int32(0)
	goto L151
L150:
	;
	v618 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 8, 8)))
	v620 = base.I32_reinterpret_f32(base.F32_demote_f64(v618))
	v626 = int32(8)
	v632 = int32(base.Ui32((v620^base.I32_rotr(v620, int32(16)))&int32(-16711936))>>(uint(v626)%32)) ^ base.I32_rotr(v620, v626)
	goto L151
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 32, 4))) = v632
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 4, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 36, 2))) = uint16(v634)
	if v634 != 0 {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 0, 4)))
	base.MemoryCopy(m, v563, v636, v634)
	goto L154
L153:
	;
	goto L154
L154:
	;
	v643 = F__ma_make_key(m, v34, v502+int32(12), v202, v499, v502+int32(32), v87, int64(0))
	mBase = m.M
	v644 = m.ExcPending
	if v644 != 0 {
		goto L5
	} else {
		goto L155
	}
L155:
	;
	v647 = F__ma_ck_delete(m, v34, v502+int32(12))
	mBase = m.M
	v648 = m.ExcPending
	if v648 != 0 {
		goto L5
	} else {
		goto L156
	}
L156:
	;
	if v647 != 0 {
		v745 = v530
		goto L118
	} else {
		goto L157
	}
L157:
	;
	goto L148
L158:
	;
	if v87 == int64(-1) {
		goto L161
	} else {
		goto L162
	}
L159:
	;
	goto L160
L160:
	;
	if v601 < int32(0) {
		goto L170
	} else {
		goto L171
	}
L161:
	;
	v672 = int32(0)
	goto L163
L162:
	;
	v658 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 8, 8)))
	v660 = base.I32_reinterpret_f32(base.F32_demote_f64(v658))
	v666 = int32(8)
	v672 = int32(base.Ui32((v660^base.I32_rotr(v660, int32(16)))&int32(-16711936))>>(uint(v666)%32)) ^ base.I32_rotr(v660, v666)
	goto L163
L163:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 32, 4))) = v672
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 4, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 36, 2))) = uint16(v674)
	if v674 != 0 {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 0, 4)))
	base.MemoryCopy(m, v563, v676, v674)
	goto L166
L165:
	;
	goto L166
L166:
	;
	v683 = F__ma_make_key(m, v34, v502+int32(12), v202, v499, v502+int32(32), v87, int64(0))
	mBase = m.M
	v684 = m.ExcPending
	if v684 != 0 {
		goto L5
	} else {
		goto L167
	}
L167:
	;
	v687 = F__ma_ck_write(m, v34, v502+int32(12))
	mBase = m.M
	v688 = m.ExcPending
	if v688 != 0 {
		goto L5
	} else {
		goto L168
	}
L168:
	;
	if v687 != 0 {
		goto L135
	} else {
		goto L169
	}
L169:
	;
	goto L160
L170:
	;
	v692 = int32(0)
	goto L172
L171:
	;
	v692 = int32(16)
	goto L172
L172:
	;
	v693 = v565 + v692
	if int32(0) < v601 {
		goto L173
	} else {
		goto L174
	}
L173:
	;
	v696 = int32(0)
	goto L175
L174:
	;
	v696 = int32(16)
	goto L175
L175:
	;
	v697 = v570 + v696
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 0, 4)))
	if v698 != 0 {
		v565 = v693
		v570 = v697
		v575 = v698
		goto L139
	} else {
		goto L176
	}
L176:
	;
	goto L140
L177:
	;
	v745 = int32(0)
	goto L118
L178:
	;
	goto L179
L179:
	;
	v732 = F__ma_ft_store(m, v34, v202, v499, v700, v87)
	mBase = m.M
	v733 = m.ExcPending
	if v733 != 0 {
		goto L5
	} else {
		goto L180
	}
L180:
	;
	v745 = v732
	goto L118
L181:
	;
	v745 = v734
	goto L118
L182:
	;
	m.G0 = v502 + int32(384)
	if v745 == int32(0) {
		v874 = v211
		v876 = v496
		v881 = v497
		goto L50
	} else {
		goto L183
	}
L183:
	;
	v1119 = v202
	v1130 = v496
	v1135 = v497
	goto L21
L184:
	;
	if v778 == int32(0) {
		v1119 = v202
		v1130 = v213
		v1135 = v218
		goto L21
	} else {
		goto L185
	}
L185:
	;
	v786 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 144, 8)))
	v787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
	v788 = m.T0[v787].(func(*base.Module, int32, int32, int32, int32, int32, int64, int64) int32)(m, v34, v52+int32(8), v202, v52+int32(48), l1, v87, v786)
	mBase = m.M
	v789 = m.ExcPending
	if v789 != 0 {
		goto L5
	} else {
		goto L186
	}
L186:
	;
	if v788 == int32(0) {
		v1119 = v202
		v1130 = v213
		v1135 = v218
		goto L21
	} else {
		goto L187
	}
L187:
	;
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1032, 4))) = v792 & int32(-4097)
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 36, 4)))
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 4)))
	if v796 == v797 {
		goto L188
	} else {
		goto L189
	}
L188:
	;
	v799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
	v800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 28, 4)))
	v801 = int32(0)
	if v796 == v801 {
		v825 = v801
		goto L192
	} else {
		goto L193
	}
L189:
	;
	goto L190
L190:
	;
	v830 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1040, 4))))
	v832 = v201 - int32(48)
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 0, 4))) = v833 + int32(1)
	if v228 == v830 {
		goto L201
	} else {
		goto L202
	}
L191:
	;
	if v825 == int32(0) {
		v874 = v211
		v876 = v213
		v881 = v218
		goto L50
	} else {
		goto L200
	}
L192:
	;
	goto L191
L193:
	;
	v806 = v799
	v807 = v800
	v808 = v796
	goto L194
L194:
	;
	v812 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 0, 1))))
	v813 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 0, 1))))
	if v812 == v813 {
		goto L196
	} else {
		goto L197
	}
L195:
	;
	v825 = v812 - v813
	goto L192
L196:
	;
	v815 = int32(1)
	v820 = v808 - v815
	if v820 != 0 {
		v806 = v806 + v815
		v807 = v807 + v815
		v808 = v820
		goto L194
	} else {
		goto L199
	}
L197:
	;
	goto L198
L198:
	;
	goto L195
L199:
	;
	v825 = v801
	goto L192
L200:
	;
	goto L190
L201:
	;
	v840 = v213 | int32(4)
	goto L203
L202:
	;
	v840 = v213
	goto L203
L203:
	;
	v841 = v218 | v229
	v846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201-int32(4))), 0, 4)))
	v847 = m.T0[v846].(func(*base.Module, int32, int32) int32)(m, v34, v52+int32(8))
	mBase = m.M
	v848 = m.ExcPending
	if v848 != 0 {
		goto L5
	} else {
		goto L204
	}
L204:
	;
	if v847 != 0 {
		v1119 = v202
		v1130 = v840
		v1135 = v841
		goto L21
	} else {
		goto L205
	}
L205:
	;
	v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201-int32(8))), 0, 4)))
	v854 = m.T0[v853].(func(*base.Module, int32, int32) int32)(m, v34, v52+int32(28))
	mBase = m.M
	v855 = m.ExcPending
	if v855 != 0 {
		goto L5
	} else {
		goto L206
	}
L206:
	;
	if v854 != 0 {
		v1119 = v202
		v1130 = v840
		v1135 = v841
		goto L21
	} else {
		goto L207
	}
L207:
	;
	v857 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 896, 4))))
	if v219 == v857 {
		goto L208
	} else {
		goto L209
	}
L208:
	;
	v859 = int32(1)
	goto L210
L209:
	;
	v859 = v211
	goto L210
L210:
	;
	v874 = v859
	v876 = v840
	v881 = v841
	goto L50
L211:
	;
	goto L49
L212:
	;
	v932 = m.T0[v931].(func(*base.Module, int32, int32) int32)(m, v34, l2)
	mBase = m.M
	v933 = m.ExcPending
	if v933 != 0 {
		goto L5
	} else {
		goto L215
	}
L213:
	;
	goto L214
L214:
	;
	v947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 1276, 4)))
	v948 = m.T0[v947].(func(*base.Module, int32, int64, int32, int32) int32)(m, v34, v87, l1, l2)
	mBase = m.M
	v949 = m.ExcPending
	if v949 != 0 {
		goto L5
	} else {
		goto L217
	}
L215:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 132, 4))) = v932
	v935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 1288, 4)))
	v936 = m.T0[v935].(func(*base.Module, int32, int32) int32)(m, v34, l1)
	mBase = m.M
	v937 = m.ExcPending
	if v937 != 0 {
		goto L5
	} else {
		goto L216
	}
L216:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 260, 4))) = v936
	v939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
	v940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 48, 4)))
	v941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 48, 4))) = v940 + (v941 - v936)
	goto L214
L217:
	;
	if v948 != 0 {
		v1119 = v906
		v1130 = v917
		v1135 = v922
		goto L21
	} else {
		goto L218
	}
L218:
	;
	v950 = int32(0)
	v951 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 1543, 1))))
	if (base.B2i32(v951 != v950)|v930)&int32(1) != 0 {
		goto L219
	} else {
		goto L220
	}
L219:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1032, 4))) = v917 | int32(1025)
	v1085 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 672, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 672, 8))) = v1085 + int64(1)
	v1089 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 336, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 336, 4))) = v1089 | int32(384)
	v1093 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
	v1094 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1093)), 52, 1))))
	v1095 = int32(1)
	v1096 = v1094 | v1095
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1093)), 52, 1))) = uint8(v1096)
	v1099 = F__ma_writeinfo(m, v34, v1095)
	mBase = m.M
	v1100 = m.ExcPending
	if v1100 != 0 {
		goto L5
	} else {
		goto L270
	}
L220:
	;
	v957 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 216, 8)))
	v958 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 1120, 4)))
	v959 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 896, 4)))
	v965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958+v959*int32(116)-int32(44))), 0, 4)))
	v966 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v965)), 4, 4)))
	v967 = l2 + v966
	v968 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v965)), 20, 1))))
	switch v968 - int32(2) {
	case 0:
		goto L235
	case 1:
		goto L234
	case 2:
		goto L232
	case 3:
		goto L228
	case 4:
		goto L227
	default:
		v1018 = int64(0)
		goto L222
	case 6:
		goto L233
	case 7:
		goto L231
	case 8:
		goto L226
	case 9:
		goto L225
	case 10:
		goto L230
	case 11:
		goto L229
	case 12:
		goto L224
	}
L221:
	;
	if base.Ui64(v1022) <= base.Ui64(v957) {
		goto L219
	} else {
		goto L245
	}
L222:
	;
	v1022 = v1018
	goto L221
L223:
	;
	v1014 = int64(0)
	if v1014 < v1013 {
		goto L242
	} else {
		goto L243
	}
L224:
	;
	v1012 = int64(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 1))))
	v1013 = v1012
	goto L223
L225:
	;
	v1011 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 8)))
	v1022 = v1011
	goto L221
L226:
	;
	v1010 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 8)))
	v1013 = v1010
	goto L223
L227:
	;
	v1004 = float64(0)
	v1005 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 8)))
	if base.F64_le(v1005, v1004) != 0 {
		goto L239
	} else {
		goto L240
	}
L228:
	;
	v998 = float32(0)
	v999 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 4)))
	if base.F32_le(v999, v998) != 0 {
		goto L236
	} else {
		goto L237
	}
L229:
	;
	v991 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 2))))
	v994 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967+int32(2))), 0, 1))))
	v1022 = v991 | v994<<(uint(int64(16))%64)
	goto L221
L230:
	;
	v981 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967+int32(2))), 0, 1))))
	v984 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 2))))
	v985 = int32(8)
	v1013 = base.I64_extend_i32_s((v981<<(uint(int32(24))%32) | v984<<(uint(v985)%32)) >> (uint(v985) % 32))
	goto L223
L231:
	;
	v978 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 4))))
	v1022 = v978
	goto L221
L232:
	;
	v977 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 4))))
	v1013 = v977
	goto L223
L233:
	;
	v976 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 2))))
	v1022 = v976
	goto L221
L234:
	;
	v975 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 2))))
	v1013 = v975
	goto L223
L235:
	;
	v974 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 1))))
	v1022 = v974
	goto L221
L236:
	;
	v1002 = v998
	goto L238
L237:
	;
	v1002 = v999
	goto L238
L238:
	;
	v1022 = base.I64_trunc_sat_f32_u(v1002)
	goto L221
L239:
	;
	v1008 = v1004
	goto L241
L240:
	;
	v1008 = v1005
	goto L241
L241:
	;
	v1022 = base.I64_trunc_sat_f64_u(v1008)
	goto L221
L242:
	;
	v1017 = v1013
	goto L244
L243:
	;
	v1017 = v1014
	goto L244
L244:
	;
	v1018 = v1017
	goto L222
L245:
	;
	v1024 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v965)), 20, 1))))
	switch v1024 - int32(2) {
	case 0:
		goto L260
	case 1:
		goto L259
	case 2:
		goto L257
	case 3:
		goto L253
	case 4:
		goto L252
	default:
		v1074 = int64(0)
		goto L247
	case 6:
		goto L258
	case 7:
		goto L256
	case 8:
		goto L251
	case 9:
		goto L250
	case 10:
		goto L255
	case 11:
		goto L254
	case 12:
		goto L249
	}
L246:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 216, 8))) = v1078
	goto L219
L247:
	;
	v1078 = v1074
	goto L246
L248:
	;
	v1070 = int64(0)
	if v1070 < v1069 {
		goto L267
	} else {
		goto L268
	}
L249:
	;
	v1068 = int64(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 1))))
	v1069 = v1068
	goto L248
L250:
	;
	v1067 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 8)))
	v1078 = v1067
	goto L246
L251:
	;
	v1066 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 8)))
	v1069 = v1066
	goto L248
L252:
	;
	v1060 = float64(0)
	v1061 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 8)))
	if base.F64_le(v1061, v1060) != 0 {
		goto L264
	} else {
		goto L265
	}
L253:
	;
	v1054 = float32(0)
	v1055 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 4)))
	if base.F32_le(v1055, v1054) != 0 {
		goto L261
	} else {
		goto L262
	}
L254:
	;
	v1047 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 2))))
	v1050 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967+int32(2))), 0, 1))))
	v1078 = v1047 | v1050<<(uint(int64(16))%64)
	goto L246
L255:
	;
	v1037 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967+int32(2))), 0, 1))))
	v1040 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 2))))
	v1041 = int32(8)
	v1069 = base.I64_extend_i32_s((v1037<<(uint(int32(24))%32) | v1040<<(uint(v1041)%32)) >> (uint(v1041) % 32))
	goto L248
L256:
	;
	v1034 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 4))))
	v1078 = v1034
	goto L246
L257:
	;
	v1033 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 4))))
	v1069 = v1033
	goto L248
L258:
	;
	v1032 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 2))))
	v1078 = v1032
	goto L246
L259:
	;
	v1031 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 2))))
	v1069 = v1031
	goto L248
L260:
	;
	v1030 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 1))))
	v1078 = v1030
	goto L246
L261:
	;
	v1058 = v1054
	goto L263
L262:
	;
	v1058 = v1055
	goto L263
L263:
	;
	v1078 = base.I64_trunc_sat_f32_u(v1058)
	goto L246
L264:
	;
	v1064 = v1060
	goto L266
L265:
	;
	v1064 = v1061
	goto L266
L266:
	;
	v1078 = base.I64_trunc_sat_f64_u(v1064)
	goto L246
L267:
	;
	v1073 = v1069
	goto L269
L268:
	;
	v1073 = v1070
	goto L269
L269:
	;
	v1074 = v1073
	goto L247
L270:
	;
	v1101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 656, 4)))
	if v1101 == int32(0) {
		v1364 = v950
		v1383 = v32
		goto L7
	} else {
		goto L271
	}
L271:
	;
	v1104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 1180, 4)))
	m.T0[v1101].(func(*base.Module, int32))(m, v1104)
	mBase = m.M
	v1106 = m.ExcPending
	if v1106 != 0 {
		goto L5
	} else {
		goto L272
	}
L272:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 656, 4))) = int32(0)
	v1364 = v950
	v1383 = v32
	goto L7
L273:
	;
	v1113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1112)), 0, 4)))
	v1322 = v1113
	goto L20
L274:
	;
	v1147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1146)), 0, 4)))
	if v1147 != 0 {
		goto L275
	} else {
		goto L276
	}
L275:
	;
	v1149 = v1147
	goto L277
L276:
	;
	v1149 = int32(122)
	goto L277
L277:
	;
	v1150 = m.G1
	v1153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1150+int32(368))), 0, 4)))
	goto L282
L278:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1032, 4))) = v1130 | int32(1027)
	v1322 = v1149
	goto L20
L279:
	;
	v1279 = m.G1
	v1282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1279+int32(368))), 0, 4)))
	goto L320
L280:
	;
	F__ma_set_fatal_error(m, v34, v1149)
	mBase = m.M
	v1278 = m.ExcPending
	if v1278 != 0 {
		goto L5
	} else {
		goto L319
	}
L281:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1080, 4))) = v1119
	v1185 = int32(0)
	v1190 = v1119
	v1199 = v1119*int32(116) + int32(112)
	v1203 = base.I64_extend_i32_u(v1119)
	goto L290
L282:
	;
	v1154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1153)), 0, 4)))
	if v1154 == int32(121) {
		goto L281
	} else {
		goto L283
	}
L283:
	;
	v1157 = m.G1
	v1160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1157+int32(368))), 0, 4)))
	goto L284
L284:
	;
	v1161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 0, 4)))
	if v1161 == int32(128) {
		goto L281
	} else {
		goto L285
	}
L285:
	;
	v1164 = m.G1
	v1167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1164+int32(368))), 0, 4)))
	goto L286
L286:
	;
	v1168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167)), 0, 4)))
	if v1168 == int32(135) {
		goto L281
	} else {
		goto L287
	}
L287:
	;
	v1171 = m.G1
	v1174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1171+int32(368))), 0, 4)))
	goto L288
L288:
	;
	v1175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 0, 4)))
	if v1175 != int32(158) {
		goto L280
	} else {
		goto L289
	}
L289:
	;
	goto L281
L290:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v1135)>>(uint(v1203)%64))&int64(1)) != 0 {
		goto L292
	} else {
		goto L293
	}
L291:
	;
	goto L278
L292:
	;
	v1218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 1120, 4)))
	v1219 = v1218 + v1199
	v1222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1219-int32(68))), 0, 1))))
	if v1222 == int32(4) {
		goto L296
	} else {
		goto L297
	}
L293:
	;
	v1267 = v1185
	goto L294
L294:
	;
	v1274 = v1203 - int64(1)
	if v1274 != int64(-1) {
		v1185 = v1267
		v1190 = v1190 - int32(1)
		v1199 = v1199 - int32(116)
		v1203 = v1274
		goto L290
	} else {
		goto L318
	}
L295:
	;
	v1267 = v1185 + int32(1)
	goto L294
L296:
	;
	if v1185 != 0 {
		goto L300
	} else {
		goto L301
	}
L297:
	;
	goto L298
L298:
	;
	v1242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	v1243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1242)), 56, 8)))
	v1244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1219)), 0, 4)))
	v1245 = m.T0[v1244].(func(*base.Module, int32, int32, int32, int32, int32, int64, int64) int32)(m, v34, v52+int32(28), v1190, v185, l2, v87, v1243)
	mBase = m.M
	v1246 = m.ExcPending
	if v1246 != 0 {
		goto L5
	} else {
		goto L309
	}
L299:
	;
	v1233 = m.G1
	v1236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233+int32(368))), 0, 4)))
	goto L307
L300:
	;
	v1225 = F__ma_ft_del(m, v34, v1190, v185, l2, v87)
	mBase = m.M
	v1226 = m.ExcPending
	if v1226 != 0 {
		goto L5
	} else {
		goto L303
	}
L301:
	;
	goto L302
L302:
	;
	v1229 = F__ma_ft_add(m, v34, v1190, v52+int32(48), l1, v87)
	mBase = m.M
	v1230 = m.ExcPending
	if v1230 != 0 {
		goto L5
	} else {
		goto L305
	}
L303:
	;
	if v1225 != 0 {
		goto L299
	} else {
		goto L304
	}
L304:
	;
	goto L302
L305:
	;
	if v1229 == int32(0) {
		goto L295
	} else {
		goto L306
	}
L306:
	;
	goto L299
L307:
	;
	v1237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1236)), 0, 4)))
	F__ma_set_fatal_error(m, v34, v1237)
	mBase = m.M
	v1239 = m.ExcPending
	if v1239 != 0 {
		goto L5
	} else {
		goto L308
	}
L308:
	;
	goto L278
L309:
	;
	v1251 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 144, 8)))
	v1252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 1120, 4)))
	v1254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1252+v1199)), 0, 4)))
	v1255 = m.T0[v1254].(func(*base.Module, int32, int32, int32, int32, int32, int64, int64) int32)(m, v34, v52+int32(8), v1190, v52+int32(48), l1, v87, v1251)
	mBase = m.M
	v1256 = m.ExcPending
	if v1256 != 0 {
		goto L5
	} else {
		goto L310
	}
L310:
	;
	if v1185 != 0 {
		goto L311
	} else {
		goto L312
	}
L311:
	;
	v1259 = F__ma_ck_delete(m, v34, v52+int32(28))
	mBase = m.M
	v1260 = m.ExcPending
	if v1260 != 0 {
		goto L5
	} else {
		goto L314
	}
L312:
	;
	goto L313
L313:
	;
	v1263 = F__ma_ck_write(m, v34, v52+int32(8))
	mBase = m.M
	v1264 = m.ExcPending
	if v1264 != 0 {
		goto L5
	} else {
		goto L316
	}
L314:
	;
	if v1259 != 0 {
		goto L279
	} else {
		goto L315
	}
L315:
	;
	goto L313
L316:
	;
	if v1263 != 0 {
		goto L279
	} else {
		goto L317
	}
L317:
	;
	goto L295
L318:
	;
	goto L291
L319:
	;
	goto L278
L320:
	;
	v1283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1282)), 0, 4)))
	F__ma_set_fatal_error(m, v34, v1283)
	mBase = m.M
	v1285 = m.ExcPending
	if v1285 != 0 {
		goto L5
	} else {
		goto L321
	}
L321:
	;
	goto L278
L322:
	;
	if v1322 == int32(120) {
		goto L323
	} else {
		goto L324
	}
L323:
	;
	F__ma_set_fatal_error(m, v34, int32(126))
	mBase = m.M
	v1354 = m.ExcPending
	if v1354 != 0 {
		goto L5
	} else {
		goto L326
	}
L324:
	;
	goto L325
L325:
	;
	v1355 = m.G1
	v1358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1355+int32(368))), 0, 4)))
	goto L327
L326:
	;
	goto L325
L327:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1358)), 0, 4))) = v1322
	v1364 = v1322
	v1383 = v32
	goto L7
}
func F__ZN8ha_maria11ft_init_extEjjP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v73 int64
	_ = v73
	var v77 int64
	_ = v77
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v228 int64
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int64
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v389 int32
	_ = v389
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v422 int32
	_ = v422
	var v426 int32
	_ = v426
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v449 int32
	_ = v449
	var v473 int32
	_ = v473
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4)))
	if l1&int32(1) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v473
L2:
	;
	v21 = int32(0)
	v22 = m.G0
	v23 = int32(16)
	v24 = v22 - v23
	m.G0 = v24
	v28 = F_my_malloc(m, int32(464), v23)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	goto L4
L4:
	;
	v224 = m.G0
	v226 = v224 - int32(736)
	m.G0 = v226
	v228 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 112, 8)))
	v229 = F__ma_check_index(m, v13, l2)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L6
	} else {
		goto L43
	}
L5:
	;
	m.G0 = v24 + int32(16)
	v473 = v209
	goto L1
L6:
	;
	return int32(0)
L7:
	;
	if v28 == int32(0) {
		v209 = v21
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v34 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 456, 4))) = v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = int32(16005996)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 448, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4))) = v13
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 452, 1))) = uint8(v34)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v16
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 440, 8))) = int64(-1)
	base.MemoryFill(m, v28+int32(96), v34, int32(340))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4))) = v34
	v54 = v28 + int32(24)
	v55 = int32(1024)
	F_init_alloc_root(m, v34, v54, v55, v55, v34)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4))) = int32(0)
	v63 = F_alloc_root(m, v54, int32(64))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L6
	} else {
		goto L11
	}
L10:
	;
	F_free_root(m, v54, int32(0))
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L6
	} else {
		goto L41
	}
L11:
	;
	if v63 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 52, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 32, 4))) = int32(1065353216)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 8))) = int64(8589934592)
	v73 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 56, 8))) = v73
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 24, 8))) = v73
	v77 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 8))) = v77
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 8))) = v77
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 40, 8))) = v73
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4))) = v63
	if l2 == int32(-1) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v93 = int32(18544272)
	goto L15
L14:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 1120, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+l2*int32(116))), 80, 4)))
	v93 = v92
	goto L15
L15:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 456, 4)))
	if v94 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 448, 4)))
	v100 = F_maria_ftparser_call_initializer(m, v97, v98, int32(0))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L6
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4)))
	v130 = F_alloc_root(m, v54, v125<<(uint(int32(2))%32)+int32(4))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L6
	} else {
		goto L23
	}
L19:
	;
	if v100 == int32(0) {
		goto L10
	} else {
		goto L20
	}
L20:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v28
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v107
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4))) = int32(1408)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = int32(1409)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4))) = v24
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 28, 8))) = int64(8589934592)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 24, 4))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4))) = v114
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	v121 = m.T0[v120].(func(*base.Module, int32) int32)(m, v100)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L6
	} else {
		goto L21
	}
L21:
	;
	if v121 != 0 {
		goto L10
	} else {
		goto L22
	}
L22:
	;
	goto L18
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 60, 4))) = v130
	if v130 == int32(0) {
		goto L10
	} else {
		goto L24
	}
L24:
	;
	v136 = v28 + int32(60)
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4)))
	v138 = int32(0)
	v141 = F_reinit_queue(m, v136, v137, v138, int32(1410), v138)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L6
	} else {
		goto L25
	}
L25:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4)))
	if v143 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v147 = v143
	goto L29
L27:
	;
	goto L28
L28:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 68, 4)))
	v174 = F_alloc_root(m, v54, v171<<(uint(int32(2))%32))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L6
	} else {
		goto L33
	}
L29:
	;
	F_queue_insert(m, v136, v147)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L6
	} else {
		goto L31
	}
L30:
	;
	goto L28
L31:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 40, 4)))
	if v158 != 0 {
		v147 = v158
		goto L29
	} else {
		goto L32
	}
L32:
	;
	goto L30
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4))) = v174
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 68, 4)))
	v179 = v177 << (uint(int32(2)) % 32)
	if v179 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 60, 4)))
	base.MemoryCopy(m, v174, v180+int32(4), v179)
	goto L36
L35:
	;
	goto L36
L36:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 68, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	F_my_qsort2(m, v184, v185, int32(4), int32(1411), v188)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L6
	} else {
		goto L37
	}
L37:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 68, 4)))
	if base.Ui32(v191) <= base.Ui32(int32(1)) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 452, 1))))
	v196 = v194 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 452, 1))) = uint8(v196)
	goto L40
L39:
	;
	goto L40
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 456, 4))) = int32(1)
	v209 = v28
	goto L5
L41:
	;
	F_my_free(m, v28)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L6
	} else {
		goto L42
	}
L42:
	;
	v209 = v21
	goto L5
L43:
	;
	if int32(0) <= v229 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 44, 4))) = v229
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 40, 4))) = v13
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 1120, 4)))
	v239 = v236 + v229*int32(116)
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 72, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 48, 4))) = v241
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 608, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 52, 4))) = v243
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 80, 4)))
	v246 = int32(0)
	v248 = F_maria_ftparser_call_initializer(m, v13, v229, v246)
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L6
	} else {
		goto L48
	}
L45:
	;
	v449 = int32(0)
	goto L46
L46:
	;
	m.G0 = v226 + int32(736)
	v473 = v449
	goto L1
L47:
	;
	v438 = F_delete_tree(m, v226+int32(56), int32(0))
	mBase = m.M
	v439 = m.ExcPending
	if v439 != 0 {
		goto L6
	} else {
		goto L85
	}
L48:
	;
	if v248 == int32(0) {
		v426 = v246
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v254 = int32(0)
	base.MemoryFill(m, v226+int32(396), v254, int32(340))
	v258 = v226 + int32(56)
	F_init_tree(m, v258, v254, v254, int32(32), int32(1417), v254, v254, v254)
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L6
	} else {
		goto L50
	}
L50:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 48, 4)))
	F_maria_ft_parse_init(m, v226+int32(396), v270)
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L6
	} else {
		goto L51
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 28, 4))) = int32(0)
	v278 = v226 + int32(684)
	v279 = F_maria_ft_parse(m, v226+int32(396), v14, v15, v245, v248, v278)
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L6
	} else {
		goto L52
	}
L52:
	;
	if v279 != 0 {
		v426 = v246
		goto L47
	} else {
		goto L53
	}
L53:
	;
	v286 = F_tree_walk(m, v226+int32(396), int32(1418), v226+int32(40))
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L6
	} else {
		goto L54
	}
L54:
	;
	if v286 != 0 {
		v426 = v246
		goto L47
	} else {
		goto L55
	}
L55:
	;
	if l1&int32(4) == int32(0) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 320, 4)))
	v395 = F_my_malloc(m, v389<<(uint(int32(4))%32)+int32(16), int32(0))
	mBase = m.M
	v396 = m.ExcPending
	if v396 != 0 {
		goto L6
	} else {
		goto L78
	}
L57:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542080, 0, 4)))
	if v293 == int32(0) {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v298 = int32(0)
	v304 = F_init_queue(m, v226+int32(4), v293, v298, v298, int32(1419), v298, v298, v298)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L6
	} else {
		goto L59
	}
L59:
	;
	v309 = F_tree_walk(m, v258, int32(1420), v226+int32(4))
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L6
	} else {
		goto L60
	}
L60:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 12, 4)))
	if v311 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	goto L64
L62:
	;
	goto L63
L63:
	;
	F_delete_queue(m, v226+int32(4))
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L6
	} else {
		goto L74
	}
L64:
	;
	v327 = F_queue_remove(m, v226+int32(4), int32(1))
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L6
	} else {
		goto L67
	}
L65:
	;
	goto L63
L66:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 12, 4)))
	if v349 != 0 {
		goto L64
	} else {
		goto L73
	}
L67:
	;
	v329 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 8)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 652, 4)))
	v331 = m.T0[v330].(func(*base.Module, int32, int32, int64) int32)(m, v13, v18, v329)
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		goto L6
	} else {
		goto L68
	}
L68:
	;
	if v331 != 0 {
		goto L66
	} else {
		goto L69
	}
L69:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1032, 4))) = v333 | int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 28, 4))) = int32(1)
	v341 = F__ma_ft_parse(m, v226+int32(396), v13, v229, v18, v248, v278)
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L6
	} else {
		goto L70
	}
L70:
	;
	if v341 == int32(0) {
		goto L66
	} else {
		goto L71
	}
L71:
	;
	F_delete_queue(m, v226+int32(4))
	mBase = m.M
	v348 = m.ExcPending
	if v348 != 0 {
		goto L6
	} else {
		goto L72
	}
L72:
	;
	v426 = v246
	goto L47
L73:
	;
	goto L65
L74:
	;
	F_reset_tree(m, v258)
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L6
	} else {
		goto L75
	}
L75:
	;
	v373 = F_tree_walk(m, v226+int32(396), int32(1418), v226+int32(40))
	mBase = m.M
	v374 = m.ExcPending
	if v374 != 0 {
		goto L6
	} else {
		goto L76
	}
L76:
	;
	if v373 == int32(0) {
		goto L56
	} else {
		goto L77
	}
L77:
	;
	v426 = v246
	goto L47
L78:
	;
	if v395 == int32(0) {
		v426 = v246
		goto L47
	} else {
		goto L79
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4))) = int32(16005976)
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 12, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 8, 4))) = v401
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 4, 4))) = v405
	v408 = v395 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = v408
	v413 = F_tree_walk(m, v258, int32(1421), v226+int32(4))
	mBase = m.M
	v414 = m.ExcPending
	if v414 != 0 {
		goto L6
	} else {
		goto L80
	}
L80:
	;
	if l1&int32(2) != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 8, 4)))
	F_my_qsort2(m, v408, v417, int32(16), int32(1419), int32(0))
	mBase = m.M
	v422 = m.ExcPending
	if v422 != 0 {
		goto L6
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v426 = v395
	goto L47
L84:
	;
	goto L83
L85:
	;
	v443 = F_delete_tree(m, v226+int32(396), int32(0))
	mBase = m.M
	v444 = m.ExcPending
	if v444 != 0 {
		goto L6
	} else {
		goto L86
	}
L86:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 112, 8))) = v228
	v449 = v426
	goto L46
}
func F__ZN8ha_maria17start_bulk_insertEyj(m *base.Module, l0 int32, l1 int64, l2 int32) {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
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
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v41 int32
	_ = v41
	var v42 int64
	_ = v42
	var v43 int64
	_ = v43
	var v44 int64
	_ = v44
	var v46 int64
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v71 int64
	_ = v71
	var v72 int64
	_ = v72
	var v73 int32
	_ = v73
	var v76 int64
	_ = v76
	var v83 int64
	_ = v83
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int64
	_ = v92
	var v95 int64
	_ = v95
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int64
	_ = v144
	var v147 int32
	_ = v147
	var v158 int32
	_ = v158
	var v161 int64
	_ = v161
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v173 int64
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v185 int32
	_ = v185
	var v192 int64
	_ = v192
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v205 int64
	_ = v205
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v226 int64
	_ = v226
	var v227 int64
	_ = v227
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int64
	_ = v236
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v250 int64
	_ = v250
	var v251 int32
	_ = v251
	var v254 int64
	_ = v254
	var v264 int32
	_ = v264
	var v267 int64
	_ = v267
	var v272 int64
	_ = v272
	var v273 int64
	_ = v273
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int64
	_ = v286
	var v291 int64
	_ = v291
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v336 int64
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	var v379 int64
	_ = v379
	var v380 int64
	_ = v380
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v423 int64
	_ = v423
	var v426 int32
	_ = v426
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v440 int64
	_ = v440
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v452 int64
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v464 int32
	_ = v464
	var v471 int64
	_ = v471
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v487 int64
	_ = v487
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v508 int64
	_ = v508
	var v509 int64
	_ = v509
	var v519 int32
	_ = v519
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v540 int32
	_ = v540
	var v541 int64
	_ = v541
	var v544 int64
	_ = v544
	var v547 int64
	_ = v547
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v566 int64
	_ = v566
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v578 int32
	_ = v578
	var v587 int32
	_ = v587
	var v597 int32
	_ = v597
	v18 = m.G0
	v20 = v18 - int32(176)
	m.G0 = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4)))
	if base.Ui64(int64(-11)) < base.Ui64(l1-int64(11)) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 288, 8)))
	v72 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 892, 4))))
	v73 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1277, 1))) = uint8(v73)
	v76 = int64(-1)
	if base.Ui64(int64(64)) <= base.Ui64(v72) {
		goto L19
	} else {
		goto L20
	}
L2:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 733, 1))))
	if v31 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 2252, 4)))
	if l1 == int64(0) {
		v56 = v32
		v59 = v22
		goto L4
	} else {
		goto L5
	}
L4:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8))) = base.I64_extend_i32_u(v56)
	v64 = F_maria_extra(m, v59, int32(14), v20)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L9
	} else {
		goto L18
	}
L5:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 8)))
	if v36 != int64(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	F_maria_status(m, v22, v20, int32(18))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 416, 4)))
	if v49 == int32(0) {
		v56 = v32
		v59 = v22
		goto L4
	} else {
		goto L14
	}
L9:
	;
	return
L10:
	;
	v42 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 132, 4))))
	v43 = l1 * v42
	v44 = base.I64_extend_i32_u(v32)
	if base.Ui64(v43) < base.Ui64(v44) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v46 = v43
	goto L13
L12:
	;
	v46 = v44
	goto L13
L13:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v56 = base.I32_wrap_i64(v46)
	v59 = v48
	goto L4
L14:
	;
	v53 = v49 * base.I32_wrap_i64(l1)
	if base.Ui32(v32) < base.Ui32(v53) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v55 = v32
	goto L17
L16:
	;
	v55 = v53
	goto L17
L17:
	;
	v56 = v55
	v59 = v22
	goto L4
L18:
	;
	goto L1
L19:
	;
	v83 = v76
	goto L21
L20:
	;
	v83 = v76<<(uint(v72)%64) ^ v76
	goto L21
L21:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1276, 1))) = uint8(base.B2i32(v71 == v83))
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27398201, 0, 1))))
	if v87&int32(8) != 0 {
		v587 = v73
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v597 = v587 & int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1276, 1))) = uint8(v597)
	m.G0 = v20 + int32(176)
	return
L23:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 16, 4)))
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 8)))
	if v92 != int64(0) {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	v528 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1543, 1))))
	if v528 == int32(0) {
		v587 = v519
		goto L22
	} else {
		goto L102
	}
L25:
	;
	v420 = int32(64)
	v421 = v132
	v423 = int64(0)
	v426 = v73
	goto L86
L26:
	;
	if base.Ui64(int64(-100)) < base.Ui64(l1-int64(100)) {
		v587 = v73
		goto L22
	} else {
		goto L56
	}
L27:
	;
	v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 8)))
	if v95 != int64(0) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	if base.Ui64(int64(-100)) < base.Ui64(l1-int64(100)) {
		goto L26
	} else {
		goto L29
	}
L29:
	;
	if v83 != v71 {
		goto L26
	} else {
		goto L30
	}
L30:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1156, 4)))
	switch v103 {
	case 0, 13:
		goto L31
	default:
		goto L26
	}
L31:
	;
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1544, 1))))
	if v104 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1029, 1))))
	if v114&int32(2) != 0 {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1543, 1))))
	if v107 == int32(0) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 84, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 120, 4)))
	if v111 != int32(1) {
		goto L26
	} else {
		goto L35
	}
L35:
	;
	goto L32
L36:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1032, 4))) = v117 | int32(1)
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 892, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 288, 8))) = int64(0)
	v519 = base.B2i32(v121 != int32(0))
	goto L24
L37:
	;
	goto L38
L38:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 892, 4)))
	if v129 == int32(0) {
		v519 = v73
		goto L24
	} else {
		goto L39
	}
L39:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 1120, 4)))
	if l2&int32(1) == int32(0) {
		goto L25
	} else {
		goto L40
	}
L40:
	;
	v141 = int32(64)
	v142 = v132
	v144 = int64(0)
	v147 = v73
	goto L41
L41:
	;
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+int32(42))), 0, 1))))
	if v158&int32(16) != 0 {
		v220 = v147
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v519 = v220
	goto L24
L43:
	;
	v226 = v144 + int64(1)
	v227 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 892, 4))))
	if base.Ui64(v226) < base.Ui64(v227) {
		v141 = v141 + int32(120)
		v142 = v142 + int32(116)
		v144 = v226
		v147 = v220
		goto L41
	} else {
		goto L55
	}
L44:
	;
	v161 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 896, 4))))
	if v161 == v144+int64(1) {
		v220 = v147
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 54, 2))))
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 44, 1))))
	switch v169 - int32(2) {
	case 0:
		v196 = int32(1)
		goto L47
	default:
		goto L48
	case 2:
		goto L49
	}
L46:
	;
	if v198 != 0 {
		v220 = v147
		goto L43
	} else {
		goto L53
	}
L47:
	;
	v198 = v196
	goto L46
L48:
	;
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 42, 1))))
	if v185&int32(40) == int32(0) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v173 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18545264, 0, 8)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 72, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 88, 4)))
	v198 = base.B2i32(base.Ui64(v173) < base.Ui64(l1*base.I64_extend_i32_u(v167+v176*int32(31)-int32(254))))
	goto L46
L50:
	;
	v198 = int32(0)
	goto L46
L51:
	;
	goto L52
L52:
	;
	v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18545264, 0, 8)))
	v196 = base.B2i32(base.Ui64(v192) < base.Ui64(l1*base.I64_extend_i32_u(v167)))
	goto L47
L53:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 112, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+v141)), 0, 4)))
	switch v202 - int32(2) {
	case 0, 3:
		v220 = v147
		goto L43
	default:
		goto L54
	}
L54:
	;
	v205 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 288, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 288, 8))) = v205 & base.I64_rotl(int64(-2), v144)
	v210 = int32(1)
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 1032, 4))) = v212 | v210
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 1184, 1))) = uint8(v210)
	v220 = v210
	goto L43
L55:
	;
	goto L42
L56:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 540, 4)))
	if v233 != 0 {
		v587 = v73
		goto L22
	} else {
		goto L57
	}
L57:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1960, 4)))
	v235 = int32(0)
	v236 = int64(0)
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 892, 4)))
	if v240 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 1120, 4)))
	v247 = v235
	v249 = v241 + int32(54)
	v250 = v236
	v251 = v235
	v254 = v236
	goto L62
L59:
	;
	goto L60
L60:
	;
	v587 = v73
	goto L22
L61:
	;
	goto L60
L62:
	;
	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249-int32(12))), 0, 1))))
	if v264&int32(1) != 0 {
		v284 = v247
		v285 = v251
		v286 = v254
		goto L64
	} else {
		goto L65
	}
L63:
	;
	if v284 == int32(0) {
		goto L61
	} else {
		goto L69
	}
L64:
	;
	v291 = v250 + int64(1)
	if base.I64_extend_i32_u(v240) != v291 {
		v247 = v284
		v249 = v249 + int32(116)
		v250 = v291
		v251 = v285
		v254 = v286
		goto L62
	} else {
		goto L68
	}
L65:
	;
	v267 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 896, 4))))
	if v267 == v250+int64(1) {
		v284 = v247
		v285 = v251
		v286 = v254
		goto L64
	} else {
		goto L66
	}
L66:
	;
	v272 = int64(1) << (uint(v250) % 64)
	v273 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 288, 8)))
	if v272&v273 == int64(0) {
		v284 = v247
		v285 = v251
		v286 = v254
		goto L64
	} else {
		goto L67
	}
L67:
	;
	v280 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 2))))
	v284 = v247 + int32(1)
	v285 = v251 + v280 + int32(16)
	v286 = v254 | v272
	goto L64
L68:
	;
	goto L63
L69:
	;
	if base.Ui32(v234) < base.Ui32(v284<<(uint(int32(14))%32)) {
		goto L61
	} else {
		goto L70
	}
L70:
	;
	if l1 == int64(0) {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	v315 = F_my_malloc(m, v240*int32(340)+v284<<(uint(int32(3))%32), int32(0))
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L9
	} else {
		goto L75
	}
L72:
	;
	v307 = base.I32_div_u_s(v234, v285<<(uint(int32(4))%32))
	v308 = v307
	goto L71
L73:
	;
	if base.Ui64(base.I64_extend_i32_u(v234)) <= base.Ui64(l1*base.I64_extend_i32_u(v285)) {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v308 = base.I32_wrap_i64(l1)
	goto L71
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 540, 4))) = v315
	if v315 == int32(0) {
		goto L61
	} else {
		goto L76
	}
L76:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 892, 4)))
	if v320 == int32(0) {
		goto L61
	} else {
		goto L77
	}
L77:
	;
	v329 = int32(0)
	v333 = v329
	v335 = v315 + v320*int32(340)
	v336 = int64(0)
	v337 = v241 + int32(54)
	v338 = v329
	goto L78
L78:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v286)>>(uint(v336)%64))&int64(1)) != 0 {
		goto L81
	} else {
		goto L82
	}
L79:
	;
	goto L61
L80:
	;
	v379 = v336 + int64(1)
	v380 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 892, 4))))
	if base.Ui64(v379) < base.Ui64(v380) {
		v333 = v333 + int32(340)
		v335 = v370
		v336 = v379
		v337 = v337 + int32(116)
		v338 = v338 + int32(1)
		goto L78
	} else {
		goto L85
	}
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 4, 4))) = v338
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4))) = v90
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 540, 4)))
	v356 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 2))))
	v357 = v308 * v356
	v358 = int32(0)
	F_init_tree(m, v354+v333, v357, v357, v358, int32(1221), int32(1222), v335, v358)
	mBase = m.M
	v363 = m.ExcPending
	if v363 != 0 {
		goto L9
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 540, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366+v333)), 0, 4))) = int32(0)
	v370 = v335
	goto L80
L84:
	;
	v370 = v335 + int32(8)
	goto L80
L85:
	;
	goto L79
L86:
	;
	v436 = v421 + int32(42)
	v437 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 1))))
	if v437&int32(16) != 0 {
		v502 = v426
		goto L88
	} else {
		goto L89
	}
L87:
	;
	v519 = v502
	goto L24
L88:
	;
	v508 = v423 + int64(1)
	v509 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 892, 4))))
	if base.Ui64(v508) < base.Ui64(v509) {
		v420 = v420 + int32(120)
		v421 = v421 + int32(116)
		v423 = v508
		v426 = v502
		goto L86
	} else {
		goto L101
	}
L89:
	;
	v440 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 896, 4))))
	if v440 == v423+int64(1) {
		v502 = v426
		goto L88
	} else {
		goto L90
	}
L90:
	;
	v446 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 54, 2))))
	v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 44, 1))))
	switch v448 - int32(2) {
	case 0:
		v475 = int32(1)
		goto L92
	default:
		goto L93
	case 2:
		goto L94
	}
L91:
	;
	if v477 != 0 {
		v502 = v426
		goto L88
	} else {
		goto L98
	}
L92:
	;
	v477 = v475
	goto L91
L93:
	;
	v464 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 42, 1))))
	if v464&int32(40) == int32(0) {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	v452 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18545264, 0, 8)))
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 72, 4)))
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 4)))
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 88, 4)))
	v477 = base.B2i32(base.Ui64(v452) < base.Ui64(l1*base.I64_extend_i32_u(v446+v455*int32(31)-int32(254))))
	goto L91
L95:
	;
	v477 = int32(0)
	goto L91
L96:
	;
	goto L97
L97:
	;
	v471 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18545264, 0, 8)))
	v475 = base.B2i32(base.Ui64(v471) < base.Ui64(l1*base.I64_extend_i32_u(v446)))
	goto L92
L98:
	;
	v478 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 1))))
	if v478&int32(1) != 0 {
		v502 = v426
		goto L88
	} else {
		goto L99
	}
L99:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 112, 4)))
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482+v420)), 0, 4)))
	switch v484 - int32(2) {
	case 0, 3:
		v502 = v426
		goto L88
	default:
		goto L100
	}
L100:
	;
	v487 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 288, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 288, 8))) = v487 & base.I64_rotl(int64(-2), v423)
	v492 = int32(1)
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 1032, 4))) = v494 | v492
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v499 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 1184, 1))) = uint8(v499)
	v502 = v492
	goto L88
L101:
	;
	goto L87
L102:
	;
	v531 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1277, 1))) = uint8(v531)
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v534 = m.G0
	v536 = v534 + int32(-64)
	m.G0 = v536
	v538 = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 52, 4))) = v538
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 4, 4)))
	v541 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 88, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 25, 4))) = uint32(v541)
	v544 = int64(base.Ui64(v541) >> (uint(int64(48)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 24, 1))) = uint8(v544)
	v547 = int64(base.Ui64(v541) >> (uint(int64(32)) % 64))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 22, 2))) = uint16(v547)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 48, 4))) = v534 + int32(-42)
	v562 = F_translog_write_record(m, v534+int32(-56), int32(39), v540, v533, v538, int32(3), v534+int32(-32), v534+int32(-35), int32(0))
	mBase = m.M
	v563 = m.ExcPending
	if v563 != 0 {
		goto L9
	} else {
		goto L103
	}
L103:
	;
	if v562 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v566 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 8, 8)))
	v567 = F_translog_flush(m, v566)
	mBase = m.M
	v568 = m.ExcPending
	if v568 != 0 {
		goto L9
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	m.G0 = v536 - int32(-64)
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v573 = F_maria_delete_all_rows(m, v572)
	mBase = m.M
	v574 = m.ExcPending
	if v574 != 0 {
		goto L9
	} else {
		goto L108
	}
L107:
	;
	goto L106
L108:
	;
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	F__ma_tmp_disable_logging_for_table(m, v575, int32(1))
	mBase = m.M
	v578 = m.ExcPending
	if v578 != 0 {
		goto L9
	} else {
		goto L109
	}
L109:
	;
	v587 = v519
	goto L22
}
func F__ZN8ha_maria18index_read_idx_mapEPhjPKhj16ha_rkey_function(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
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
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 852, 4)))
	m.T0[v9].(func(*base.Module, int32, int32))(m, l0, v7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = int32(0)
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1072, 4)))
		if v16 == l2 {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1192, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1188, 4))) = int32(929)
			v22 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1121, 1))) = uint8(v22)
		} else {
		}
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1076, 4)))
		if v24 == int32(0) {
		} else {
			v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1080, 1))))
			if v27 == int32(0) {
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
				v31 = int32(930)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1200, 4))) = l0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1196, 4))) = v31
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1188, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1121, 1))) = uint8(base.B2i32(v31|v34 != int32(0)))
			}
		}
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		v40 = F_maria_rkey(m, v39, l1, l2, l3, l4, l5)
		mBase = m.M
		v41 = m.ExcPending
		if v41 != 0 {
			return int32(0)
		} else {
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
			v43 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1196, 4))) = v43
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1188, 4))) = v43
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1121, 1))) = uint8(v43)
			return v40
		}
	}
}
func F__ZN8ha_maria4infoEj(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h, __sv25, __sv25__h, __sv26, __sv26__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h, __sv25, __sv25__h, __sv26, __sv26__h
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v30, v30__h uint64
	_, _ = v30, v30__h
	var v33 int64
	_ = v33
	var v35 int64
	_ = v35
	var v37 int64
	_ = v37
	var v39 int64
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v55 int64
	_ = v55
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int64
	_ = v81
	var v91 int64
	_ = v91
	var v97 int64
	_ = v97
	var v98 int64
	_ = v98
	var v99 int32
	_ = v99
	var v101 int64
	_ = v101
	var v102 int64
	_ = v102
	var v104 int64
	_ = v104
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v190 int32
	_ = v190
	var v191, v191__h uint64
	_, _ = v191, v191__h
	var v193, v193__h uint64
	_, _ = v193, v193__h
	var v198 int32
	_ = v198
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v243 float64
	_ = v243
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v269 int32
	_ = v269
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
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
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int64
	_ = v397
	var v419 int32
	_ = v419
	var v434 int32
	_ = v434
	var v438 int64
	_ = v438
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v447 int32
	_ = v447
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v477 int32
	_ = v477
	var v496 int32
	_ = v496
	var v504 int32
	_ = v504
	var v517 int32
	_ = v517
	var v520 int32
	_ = v520
	var v534 int32
	_ = v534
	var v538 int64
	_ = v538
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v556 int32
	_ = v556
	var v562 int64
	_ = v562
	var v566 int64
	_ = v566
	v16 = m.G0
	v18 = v16 - int32(688)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	F_maria_status(m, v20, v18+int32(512), l1)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if l1&int32(16) != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	base.Simd_p_fx745(m, v18, l0)
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 552, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8))) = v33
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 568, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 8))) = v35
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 584, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8))) = v37
	v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 616, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = v39
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 644, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = v41
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4))) = v45
	goto L5
L4:
	;
	goto L5
L5:
	;
	if l1&int32(8) == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	if l1&int32(32) != 0 {
		goto L67
	} else {
		goto L68
	}
L7:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 560, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8))) = v53
	v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 576, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 8))) = v55
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 608, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 8))) = v57
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 668, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = v59
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 664, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 672, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v59 + int32(8)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4))) = v67
	v70 = v52 + int32(376)
	v71 = int32(64)
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 644, 4)))
	if base.Ui32(v71) <= base.Ui32(v72) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 632, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 676, 4))) = v99
	v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 600, 8)))
	v102 = v98 & v101
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 376, 8))) = v102
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 392, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 392, 8))) = v104 & v102
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 652, 4)))
	if v107 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L9:
	;
	v91 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+v77<<(uint(int32(3))%32))), 0, 8))) = v91<<(uint(base.I64_extend_i32_u(v75))%64) ^ v91
	v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 8)))
	v98 = v97
	goto L8
L10:
	;
	v75 = v71
	goto L12
L11:
	;
	v75 = v72
	goto L12
L12:
	;
	v77 = int32(base.Ui32(v75) >> (uint(int32(6)) % 32))
	if v77 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	if v72 != 0 {
		goto L9
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v81 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 8))) = v81
	if v75&int32(63) == int32(0) {
		v98 = v81
		goto L8
	} else {
		goto L17
	}
L16:
	;
	v98 = int64(0)
	goto L8
L17:
	;
	goto L9
L18:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1264, 8))) = int64(0)
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 1180, 4)))
	v294 = F_fn_format(m, v18, v290, int32(8953159), int32(8794928), int32(260))
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L1
	} else {
		goto L44
	}
L19:
	;
	if v72 == int32(0) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 112, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 636, 4)))
	v121 = v117
	v126 = v113
	goto L21
L21:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 80, 4)))
	if v133 == int32(0) {
		v256 = v121
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L18
L23:
	;
	v269 = v126 + int32(120)
	if base.Ui32(v269) < base.Ui32(v113+v72*int32(120)) {
		v121 = v256
		v126 = v269
		goto L21
	} else {
		goto L43
	}
L24:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 16, 4)))
	if v136 == int32(0) {
		v256 = v121
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v143 = v133 + v136<<(uint(int32(2))%32)
	v145 = v133 + int32(4)
	if base.Ui32(v145) < base.Ui32(v143) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v231 = v216
	v232 = v217
	goto L40
L27:
	;
	v147 = v143
	goto L29
L28:
	;
	v147 = v145
	goto L29
L29:
	;
	v148 = v133 ^ int32(-1) + v147
	if base.Ui32(v148) < base.Ui32(int32(28)) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v216 = v121
	v217 = v133
	goto L26
L31:
	;
	goto L32
L32:
	;
	if base.Ui32(v121+v148<<(uint(int32(1))%32)&int32(-8)+int32(8)) <= base.Ui32(v133) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v163 = int32(2)
	v166 = int32(base.Ui32(v148)>>(uint(v163)%32)) + int32(1)
	v168 = v166 & int32(2147483646)
	v174 = v121 + v168<<(uint(int32(3))%32)
	v178 = v121
	v180 = v133
	v181 = v168
	goto L36
L34:
	;
	if base.Ui32(v145+v148&int32(-4)) <= base.Ui32(v121) {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v216 = v121
	v217 = v133
	goto L26
L36:
	;
	v190 = int32(0)
	v193, v193__h = base.Simd_p_fx653(m, v178, 0x3fe0000000000000, 0x3fe0000000000000)
	v198 = int32(1)
	__sv2, __sv2__h = base.Simd_p_i32x4_splat(base.I32_trunc_sat_f64_u(base.Simd_p_f64x2_extract_lane(v193, v193__h, v190)))
	__sv1, __sv1__h = base.Simd_p_i32x4_replace_lane(__sv2, __sv2__h, v198, base.I32_trunc_sat_f64_u(base.Simd_p_f64x2_extract_lane(v193, v193__h, v198)))
	base.Simd_p_v128_store64_lane(m, v180, v190, v190, __sv1, __sv1__h)
	v211 = v181 - int32(2)
	if v211 != 0 {
		v178 = v178 + int32(16)
		v180 = v180 + int32(8)
		v181 = v211
		goto L36
	} else {
		goto L38
	}
L37:
	;
	if v168 == v166 {
		v256 = v174
		goto L23
	} else {
		goto L39
	}
L38:
	;
	goto L37
L39:
	;
	v216 = v174
	v217 = v133 + v168<<(uint(v163)%32)
	goto L26
L40:
	;
	v243 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4))) = base.I32_trunc_sat_f64_u(base.F64_add(v243, float64(0.5)))
	v249 = v231 + int32(8)
	v251 = v232 + int32(4)
	if base.Ui32(v251) < base.Ui32(v143) {
		v231 = v249
		v232 = v251
		goto L40
	} else {
		goto L42
	}
L41:
	;
	v256 = v249
	goto L23
L42:
	;
	goto L41
L43:
	;
	goto L22
L44:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 648, 4)))
	v299 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 1))))
	v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	if v300 == int32(0) {
		v323 = v299
		v324 = v300
		goto L47
	} else {
		goto L48
	}
L45:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 4)))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 1180, 4)))
	v338 = F_fn_format(m, v18, v334, int32(8953159), int32(8764775), int32(260))
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L1
	} else {
		goto L56
	}
L46:
	;
	if v324-v323 == int32(0) {
		goto L45
	} else {
		goto L54
	}
L47:
	;
	goto L46
L48:
	;
	if v299 != v300 {
		v323 = v299
		v324 = v300
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v304 = int32(1)
	v308 = v18 + v304
	v309 = v296 + v304
	goto L50
L50:
	;
	v312 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 1))))
	v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 1))))
	if v313 == int32(0) {
		v323 = v312
		v324 = v313
		goto L47
	} else {
		goto L52
	}
L51:
	;
	v323 = v312
	v324 = v313
	goto L47
L52:
	;
	v316 = int32(1)
	if v312 == v313 {
		v308 = v308 + v316
		v309 = v309 + v316
		goto L50
	} else {
		goto L53
	}
L53:
	;
	goto L51
L54:
	;
	v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 1))))
	if v328 == int32(0) {
		goto L45
	} else {
		goto L55
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1264, 4))) = v296
	goto L45
L56:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 652, 4)))
	v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))))
	v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	if v344 == int32(0) {
		v367 = v343
		v368 = v344
		goto L58
	} else {
		goto L59
	}
L57:
	;
	if v368-v367 == int32(0) {
		goto L6
	} else {
		goto L65
	}
L58:
	;
	goto L57
L59:
	;
	if v343 != v344 {
		v367 = v343
		v368 = v344
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v348 = int32(1)
	v352 = v18 + v348
	v353 = v340 + v348
	goto L61
L61:
	;
	v356 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 1))))
	v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 1))))
	if v357 == int32(0) {
		v367 = v356
		v368 = v357
		goto L58
	} else {
		goto L63
	}
L62:
	;
	v367 = v356
	v368 = v357
	goto L58
L63:
	;
	v360 = int32(1)
	if v356 == v357 {
		v352 = v352 + v360
		v353 = v353 + v360
		goto L61
	} else {
		goto L64
	}
L64:
	;
	goto L62
L65:
	;
	v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))))
	if v372 == int32(0) {
		goto L6
	} else {
		goto L66
	}
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1268, 4))) = v340
	goto L6
L67:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 672, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 4))) = v393
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	v397 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 544, 8)))
	switch v396 - int32(1) {
	case 0:
		goto L72
	case 1:
		goto L73
	case 2:
		goto L74
	case 3:
		goto L75
	case 4:
		goto L76
	case 5:
		goto L77
	case 6:
		goto L78
	case 7:
		goto L79
	default:
		goto L71
	}
L68:
	;
	goto L69
L69:
	;
	if l1&int32(4) != 0 {
		goto L80
	} else {
		goto L81
	}
L70:
	;
	goto L69
L71:
	;
	goto L70
L72:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 1))) = uint8(v397)
	goto L71
L73:
	;
	v549 = base.I32_wrap_i64(v397)
	v550 = int32(8)
	v556 = v549<<(uint(v550)%32) | int32(base.Ui32(v549&int32(65280))>>(uint(v550)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 2))) = uint16(v556)
	goto L70
L74:
	;
	v538 = int64(base.Ui64(v397) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 1))) = uint8(v538)
	v540 = base.I32_wrap_i64(v397)
	v541 = int32(8)
	v547 = v540<<(uint(v541)%32) | int32(base.Ui32(v540&int32(65280))>>(uint(v541)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 1, 2))) = uint16(v547)
	goto L70
L75:
	;
	v520 = base.I32_wrap_i64(v397)
	v534 = int32(0)
	__sv6, __sv6__h = base.Simd_p_i8x16_splat(int32(base.Ui32(v520) >> (uint(int32(24)) % 32)))
	__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(1), int32(base.Ui32(v520)>>(uint(int32(16))%32)))
	__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, int32(2), int32(base.Ui32(v520)>>(uint(int32(8))%32)))
	__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(3), v520)
	base.Simd_p_v128_store32_lane(m, v395, v534, v534, __sv3, __sv3__h)
	goto L70
L76:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 4, 1))) = uint8(v397)
	v504 = base.I32_wrap_i64(v397)
	v517 = int32(0)
	__sv10, __sv10__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v397) >> (uint(int64(32)) % 64))))
	__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(1), int32(base.Ui32(v504)>>(uint(int32(24))%32)))
	__sv8, __sv8__h = base.Simd_p_i8x16_replace_lane(__sv9, __sv9__h, int32(2), int32(base.Ui32(v504)>>(uint(int32(16))%32)))
	__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(3), int32(base.Ui32(v504)>>(uint(int32(8))%32)))
	base.Simd_p_v128_store32_lane(m, v395, v517, v517, __sv7, __sv7__h)
	goto L70
L77:
	;
	v470 = base.I32_wrap_i64(v397)
	v471 = int32(8)
	v477 = v470<<(uint(v471)%32) | int32(base.Ui32(v470&int32(65280))>>(uint(v471)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 4, 2))) = uint16(v477)
	v496 = int32(0)
	__sv14, __sv14__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v397) >> (uint(int64(40)) % 64))))
	__sv13, __sv13__h = base.Simd_p_i8x16_replace_lane(__sv14, __sv14__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v397)>>(uint(int64(32))%64))))
	__sv12, __sv12__h = base.Simd_p_i8x16_replace_lane(__sv13, __sv13__h, int32(2), int32(base.Ui32(v470)>>(uint(int32(24))%32)))
	__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, int32(3), int32(base.Ui32(v470)>>(uint(int32(16))%32)))
	base.Simd_p_v128_store32_lane(m, v395, v496, v496, __sv11, __sv11__h)
	goto L70
L78:
	;
	v438 = int64(base.Ui64(v397) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 4, 1))) = uint8(v438)
	v440 = base.I32_wrap_i64(v397)
	v441 = int32(8)
	v447 = v440<<(uint(v441)%32) | int32(base.Ui32(v440&int32(65280))>>(uint(v441)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 5, 2))) = uint16(v447)
	v467 = int32(0)
	__sv18, __sv18__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v397) >> (uint(int64(48)) % 64))))
	__sv17, __sv17__h = base.Simd_p_i8x16_replace_lane(__sv18, __sv18__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v397)>>(uint(int64(40))%64))))
	__sv16, __sv16__h = base.Simd_p_i8x16_replace_lane(__sv17, __sv17__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v397)>>(uint(int64(32))%64))))
	__sv15, __sv15__h = base.Simd_p_i8x16_replace_lane(__sv16, __sv16__h, int32(3), int32(base.Ui32(v440)>>(uint(int32(24))%32)))
	base.Simd_p_v128_store32_lane(m, v395, v467, v467, __sv15, __sv15__h)
	goto L70
L79:
	;
	v419 = base.I32_wrap_i64(v397)
	v434 = int32(0)
	__sv26, __sv26__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v397) >> (uint(int64(56)) % 64))))
	__sv25, __sv25__h = base.Simd_p_i8x16_replace_lane(__sv26, __sv26__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v397)>>(uint(int64(48))%64))))
	__sv24, __sv24__h = base.Simd_p_i8x16_replace_lane(__sv25, __sv25__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v397)>>(uint(int64(40))%64))))
	__sv23, __sv23__h = base.Simd_p_i8x16_replace_lane(__sv24, __sv24__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v397)>>(uint(int64(32))%64))))
	__sv22, __sv22__h = base.Simd_p_i8x16_replace_lane(__sv23, __sv23__h, int32(4), int32(base.Ui32(v419)>>(uint(int32(24))%32)))
	__sv21, __sv21__h = base.Simd_p_i8x16_replace_lane(__sv22, __sv22__h, int32(5), int32(base.Ui32(v419)>>(uint(int32(16))%32)))
	__sv20, __sv20__h = base.Simd_p_i8x16_replace_lane(__sv21, __sv21__h, int32(6), int32(base.Ui32(v419)>>(uint(int32(8))%32)))
	__sv19, __sv19__h = base.Simd_p_i8x16_replace_lane(__sv20, __sv20__h, int32(7), v419)
	base.Simd_p_v128_store64_lane(m, v395, v434, v434, __sv19, __sv19__h)
	goto L70
L80:
	;
	v562 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 624, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 8))) = v562
	goto L82
L81:
	;
	goto L82
L82:
	;
	if l1&int32(64) != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v566 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 592, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8))) = v566
	goto L85
L84:
	;
	goto L85
L85:
	;
	m.G0 = v18 + int32(688)
	return int32(0)
}
func F__ZN8ha_maria9extra_optE17ha_extra_functionm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l2
	if l1 == int32(14) {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398200, 0, 4)))
		if v14&int32(2048) != 0 {
			v24 = int32(0)
			m.G0 = v7 + int32(16)
			return v24
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
			v20 = F_maria_extra(m, v17, l1, v7+int32(12))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				v24 = v20
				m.G0 = v7 + int32(16)
				return v24
			}
		}
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		v20 = F_maria_extra(m, v17, l1, v7+int32(12))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			v24 = v20
			m.G0 = v7 + int32(16)
			return v24
		}
	}
}

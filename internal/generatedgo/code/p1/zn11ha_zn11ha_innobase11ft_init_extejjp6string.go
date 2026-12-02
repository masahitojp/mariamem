package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN11ha_innobase11ft_init_extEjjP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v34 int32
	_ = v34
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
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
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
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
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v205 int64
	_ = v205
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int64
	_ = v212
	var v214 int32
	_ = v214
	var v215 int64
	_ = v215
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v251 int64
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v435, v435__h uint64
	_, _ = v435, v435__h
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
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
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v540 int32
	_ = v540
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v559 int32
	_ = v559
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v567 int32
	_ = v567
	var v571 int32
	_ = v571
	var v572, v572__h uint64
	_, _ = v572, v572__h
	var v578 int32
	_ = v578
	var v581 int32
	_ = v581
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v628 int32
	_ = v628
	var v636 int32
	_ = v636
	var v639 int32
	_ = v639
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v655 int32
	_ = v655
	var v659 int32
	_ = v659
	var v661 int32
	_ = v661
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v670 int32
	_ = v670
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v686 int32
	_ = v686
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v705 int32
	_ = v705
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v713 int32
	_ = v713
	var v717 int32
	_ = v717
	var v718, v718__h uint64
	_, _ = v718, v718__h
	var v724 int32
	_ = v724
	var v727 int32
	_ = v727
	var v731 int32
	_ = v731
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v774 int32
	_ = v774
	var v782 int32
	_ = v782
	var v785 int32
	_ = v785
	var v797 int32
	_ = v797
	var v800 int32
	_ = v800
	var v802 int32
	_ = v802
	var v804 int32
	_ = v804
	var v810 int32
	_ = v810
	var v812 int32
	_ = v812
	var v816 int32
	_ = v816
	var v818 int32
	_ = v818
	var v820 int32
	_ = v820
	var v822 int32
	_ = v822
	var v827 int32
	_ = v827
	var v832 int32
	_ = v832
	var v835 int32
	_ = v835
	var v842 int32
	_ = v842
	var v848 int32
	_ = v848
	var v851 int32
	_ = v851
	var v854 int32
	_ = v854
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v864 int32
	_ = v864
	var v867 int32
	_ = v867
	var v869 int32
	_ = v869
	var v873 int32
	_ = v873
	var v875 int32
	_ = v875
	var v883 int32
	_ = v883
	var v887 int32
	_ = v887
	var v890 int64
	_ = v890
	var v903 int32
	_ = v903
	var v904 int32
	_ = v904
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v916 int64
	_ = v916
	var v923 int32
	_ = v923
	var v928 int32
	_ = v928
	var v929 int32
	_ = v929
	var v930 int32
	_ = v930
	var v931 int32
	_ = v931
	var v932 int32
	_ = v932
	var v934 int32
	_ = v934
	var v937 int32
	_ = v937
	var v942 int32
	_ = v942
	var v943 int32
	_ = v943
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v948 int32
	_ = v948
	var v952 int32
	_ = v952
	var v957 int32
	_ = v957
	var v958 int32
	_ = v958
	var v959 int32
	_ = v959
	var v963 int32
	_ = v963
	var v971 int32
	_ = v971
	var v972 int32
	_ = v972
	var v974 int32
	_ = v974
	var v977 int32
	_ = v977
	var v980 int32
	_ = v980
	var v985 int32
	_ = v985
	var v988 int32
	_ = v988
	var v992 int32
	_ = v992
	var v993 int32
	_ = v993
	var v995 int32
	_ = v995
	var v997 int32
	_ = v997
	var v1000 int32
	_ = v1000
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1007 int32
	_ = v1007
	var v1009 int32
	_ = v1009
	var v1012 int32
	_ = v1012
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1020 int32
	_ = v1020
	var v1021 int32
	_ = v1021
	var v1022 int32
	_ = v1022
	var v1023 int32
	_ = v1023
	var v1026 int32
	_ = v1026
	var v1029 int32
	_ = v1029
	var v1030 int32
	_ = v1030
	var v1032 int32
	_ = v1032
	var v1033 int32
	_ = v1033
	var v1035 int32
	_ = v1035
	var v1039 int32
	_ = v1039
	var v1041 int32
	_ = v1041
	var v1045 int32
	_ = v1045
	var v1046 int32
	_ = v1046
	var v1047 int32
	_ = v1047
	var v1048 int32
	_ = v1048
	var v1050 int32
	_ = v1050
	var v1051 int32
	_ = v1051
	var v1052 int32
	_ = v1052
	var v1058 int32
	_ = v1058
	var v1059 int32
	_ = v1059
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
	var v1068 int32
	_ = v1068
	var v1072 int32
	_ = v1072
	var v1073 int32
	_ = v1073
	var v1074 int32
	_ = v1074
	var v1075 int32
	_ = v1075
	var v1077 int32
	_ = v1077
	var v1081 int32
	_ = v1081
	var v1082 int32
	_ = v1082
	var v1083 int32
	_ = v1083
	var v1085 int32
	_ = v1085
	var v1086 int32
	_ = v1086
	var v1088 int32
	_ = v1088
	var v1089 int32
	_ = v1089
	var v1090 int32
	_ = v1090
	var v1091 int32
	_ = v1091
	var v1092 int32
	_ = v1092
	var v1094 int32
	_ = v1094
	var v1095 int32
	_ = v1095
	var v1096 int32
	_ = v1096
	var v1102 int32
	_ = v1102
	var v1103 int32
	_ = v1103
	var v1104 int32
	_ = v1104
	var v1105 int32
	_ = v1105
	var v1107 int32
	_ = v1107
	var v1111 int32
	_ = v1111
	var v1112 int32
	_ = v1112
	var v1115 int32
	_ = v1115
	var v1116 int32
	_ = v1116
	var v1119 int32
	_ = v1119
	var v1120 int32
	_ = v1120
	var v1123 int32
	_ = v1123
	var v1124 int32
	_ = v1124
	var v1127 int32
	_ = v1127
	var v1128 int32
	_ = v1128
	var v1129 int32
	_ = v1129
	var v1130 int32
	_ = v1130
	var v1131 int32
	_ = v1131
	var v1132 int32
	_ = v1132
	var v1133 int32
	_ = v1133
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
	var v1145 int32
	_ = v1145
	var v1148 int32
	_ = v1148
	var v1149 int32
	_ = v1149
	var v1154 int32
	_ = v1154
	var v1155 int32
	_ = v1155
	var v1158 int32
	_ = v1158
	var v1160 int32
	_ = v1160
	var v1161 int32
	_ = v1161
	var v1164 int32
	_ = v1164
	var v1165 int32
	_ = v1165
	var v1167 int32
	_ = v1167
	var v1177 int32
	_ = v1177
	var v1179 int32
	_ = v1179
	var v1180 int32
	_ = v1180
	var v1187 int32
	_ = v1187
	var v1195 int32
	_ = v1195
	var v1196 int32
	_ = v1196
	var v1197 int32
	_ = v1197
	var v1201 int32
	_ = v1201
	var v1202 int32
	_ = v1202
	var v1203 int32
	_ = v1203
	var v1206 int32
	_ = v1206
	var v1210 int32
	_ = v1210
	var v1213 int32
	_ = v1213
	var v1216 int32
	_ = v1216
	var v1217 int32
	_ = v1217
	var v1218 int32
	_ = v1218
	var v1221 int32
	_ = v1221
	var v1222 int32
	_ = v1222
	var v1225 int32
	_ = v1225
	var v1227 int32
	_ = v1227
	var v1230 int32
	_ = v1230
	var v1233 int32
	_ = v1233
	var v1235 int32
	_ = v1235
	var v1238 int32
	_ = v1238
	var v1240 int32
	_ = v1240
	var v1247 int32
	_ = v1247
	var v1253 int32
	_ = v1253
	var v1254 int32
	_ = v1254
	var v1255 int32
	_ = v1255
	var v1256 int32
	_ = v1256
	var v1257 int32
	_ = v1257
	var v1258 int32
	_ = v1258
	var v1270 int32
	_ = v1270
	var v1275 int32
	_ = v1275
	var v1283 int32
	_ = v1283
	var v1295 int32
	_ = v1295
	var v1298 int32
	_ = v1298
	var v1300 int32
	_ = v1300
	var v1305 int32
	_ = v1305
	var v1306 int32
	_ = v1306
	var v1312 int32
	_ = v1312
	var v1315 int32
	_ = v1315
	var v1327 int32
	_ = v1327
	var v1330 int32
	_ = v1330
	var v1331 int32
	_ = v1331
	var v1333 int32
	_ = v1333
	var v1343 int32
	_ = v1343
	var v1344 int32
	_ = v1344
	var v1346 int32
	_ = v1346
	var v1355 int32
	_ = v1355
	var v1359 int32
	_ = v1359
	var v1362 int64
	_ = v1362
	var v1366 int32
	_ = v1366
	var v1368 int32
	_ = v1368
	var v1380 int32
	_ = v1380
	var v1384 int32
	_ = v1384
	var v1387 int64
	_ = v1387
	var v1392 int32
	_ = v1392
	var v1393 int32
	_ = v1393
	var v1394 int32
	_ = v1394
	var v1397 int32
	_ = v1397
	var v1400 int32
	_ = v1400
	var v1403 int32
	_ = v1403
	var v1406 int32
	_ = v1406
	var v1407 int32
	_ = v1407
	var v1411 int32
	_ = v1411
	var v1413 int32
	_ = v1413
	var v1416 int32
	_ = v1416
	var v1417 int32
	_ = v1417
	var v1420 int32
	_ = v1420
	var v1421 int32
	_ = v1421
	var v1422 int32
	_ = v1422
	var v1428 int32
	_ = v1428
	var v1431 int32
	_ = v1431
	var v1434 int32
	_ = v1434
	var v1435 int32
	_ = v1435
	var v1438 int32
	_ = v1438
	var v1439 int32
	_ = v1439
	var v1442 int32
	_ = v1442
	var v1443 int32
	_ = v1443
	var v1444 int32
	_ = v1444
	var v1451 int32
	_ = v1451
	var v1453 int32
	_ = v1453
	var v1455 int32
	_ = v1455
	var v1456 int32
	_ = v1456
	var v1461 int32
	_ = v1461
	var v1462 int32
	_ = v1462
	var v1463 int32
	_ = v1463
	var v1465 int32
	_ = v1465
	var v1466 int32
	_ = v1466
	var v1469 int32
	_ = v1469
	var v1470 int32
	_ = v1470
	var v1472 int32
	_ = v1472
	var v1479 int32
	_ = v1479
	var v1481 int32
	_ = v1481
	var v1484 int32
	_ = v1484
	var v1485 int32
	_ = v1485
	var v1488 int32
	_ = v1488
	var v1493 int32
	_ = v1493
	var v1499 int32
	_ = v1499
	var v1503 int32
	_ = v1503
	var v1506 int64
	_ = v1506
	var v1508 int32
	_ = v1508
	var v1511 int32
	_ = v1511
	var v1514 int32
	_ = v1514
	var v1517 int32
	_ = v1517
	var v1518 int32
	_ = v1518
	var v1522 int32
	_ = v1522
	var v1524 int32
	_ = v1524
	var v1527 int32
	_ = v1527
	var v1528 int32
	_ = v1528
	var v1531 int32
	_ = v1531
	var v1532 int32
	_ = v1532
	var v1533 int32
	_ = v1533
	var v1539 int32
	_ = v1539
	var v1542 int32
	_ = v1542
	var v1545 int32
	_ = v1545
	var v1546 int32
	_ = v1546
	var v1549 int32
	_ = v1549
	var v1550 int32
	_ = v1550
	var v1553 int32
	_ = v1553
	var v1554 int32
	_ = v1554
	var v1555 int32
	_ = v1555
	var v1562 int32
	_ = v1562
	var v1564 int32
	_ = v1564
	var v1566 int32
	_ = v1566
	var v1567 int32
	_ = v1567
	var v1572 int32
	_ = v1572
	var v1573 int32
	_ = v1573
	var v1574 int32
	_ = v1574
	var v1576 int32
	_ = v1576
	var v1577 int32
	_ = v1577
	var v1580 int32
	_ = v1580
	var v1581 int32
	_ = v1581
	var v1583 int32
	_ = v1583
	var v1590 int32
	_ = v1590
	var v1592 int32
	_ = v1592
	var v1595 int32
	_ = v1595
	var v1596 int32
	_ = v1596
	var v1599 int32
	_ = v1599
	var v1604 int32
	_ = v1604
	var v1610 int32
	_ = v1610
	var v1614 int32
	_ = v1614
	var v1617 int64
	_ = v1617
	var v1625 int32
	_ = v1625
	var v1648 int32
	_ = v1648
	var v1649 int32
	_ = v1649
	var v1652 int32
	_ = v1652
	var v1676 int32
	_ = v1676
	var v1677 int32
	_ = v1677
	var v1680 int32
	_ = v1680
	var v1681 int32
	_ = v1681
	var v1684 int32
	_ = v1684
	var v1685 int32
	_ = v1685
	var v1689 int32
	_ = v1689
	var v1693 int32
	_ = v1693
	var v1696 int64
	_ = v1696
	var v1701 int32
	_ = v1701
	var v1705 int32
	_ = v1705
	var v1708 int64
	_ = v1708
	var v1714 int32
	_ = v1714
	var v1718 int32
	_ = v1718
	var v1721 int64
	_ = v1721
	var v1753 int32
	_ = v1753
	var v1754 int32
	_ = v1754
	var v1760 int32
	_ = v1760
	var v1782 int32
	_ = v1782
	var v1784 int32
	_ = v1784
	var v1785 int32
	_ = v1785
	var v1788 int32
	_ = v1788
	var v1791 int32
	_ = v1791
	var v1801 int32
	_ = v1801
	var v1802 int32
	_ = v1802
	var v1805 int32
	_ = v1805
	var v1807 int32
	_ = v1807
	var v1810 int32
	_ = v1810
	var v1811 int32
	_ = v1811
	var v1812 int32
	_ = v1812
	var v1814 int32
	_ = v1814
	var v1815 int32
	_ = v1815
	var v1818 int32
	_ = v1818
	var v1819 int32
	_ = v1819
	var v1828 int32
	_ = v1828
	var v1830, v1830__h uint64
	_, _ = v1830, v1830__h
	var v1831 int32
	_ = v1831
	var v1836 int32
	_ = v1836
	var v1839 int32
	_ = v1839
	var v1842 int32
	_ = v1842
	var v1844 int32
	_ = v1844
	var v1848 int32
	_ = v1848
	var v1849 int32
	_ = v1849
	var v1854 int32
	_ = v1854
	var v1857 int32
	_ = v1857
	var v1858 int32
	_ = v1858
	var v1859 int32
	_ = v1859
	var v1867 int32
	_ = v1867
	var v1876 int32
	_ = v1876
	var v1877 int32
	_ = v1877
	var v1878 int32
	_ = v1878
	var v1879 int32
	_ = v1879
	var v1880 int32
	_ = v1880
	var v1881 int32
	_ = v1881
	var v1882 int32
	_ = v1882
	var v1883 int32
	_ = v1883
	var v1886 int32
	_ = v1886
	var v1889 int32
	_ = v1889
	var v1892 int32
	_ = v1892
	var v1893 int32
	_ = v1893
	var v1894 int32
	_ = v1894
	var v1897 int32
	_ = v1897
	var v1899 int32
	_ = v1899
	var v1903 int32
	_ = v1903
	var v1906 int32
	_ = v1906
	var v1909 int32
	_ = v1909
	var v1910 int32
	_ = v1910
	var v1911 int32
	_ = v1911
	var v1912 int32
	_ = v1912
	var v1914 int32
	_ = v1914
	var v1915 int32
	_ = v1915
	var v1916 int32
	_ = v1916
	var v1918 int32
	_ = v1918
	var v1920 int32
	_ = v1920
	var v1921 int32
	_ = v1921
	var v1922 int32
	_ = v1922
	var v1927 int32
	_ = v1927
	var v1931 int32
	_ = v1931
	var v1932 int32
	_ = v1932
	var v1934 int32
	_ = v1934
	var v1935 int32
	_ = v1935
	var v1938 int32
	_ = v1938
	var v1942 int32
	_ = v1942
	var v1966 int32
	_ = v1966
	var v1967 int32
	_ = v1967
	var v1969 int64
	_ = v1969
	var v1974 int32
	_ = v1974
	var v1975 int32
	_ = v1975
	var v1976 int32
	_ = v1976
	var v1977 int32
	_ = v1977
	var v1978 int32
	_ = v1978
	var v1982 int32
	_ = v1982
	var v1985 int32
	_ = v1985
	var v1988 int32
	_ = v1988
	var v1994 int32
	_ = v1994
	var v1995 int32
	_ = v1995
	var v1997 int32
	_ = v1997
	var v1999 int32
	_ = v1999
	var v2002 int32
	_ = v2002
	var v2005 int32
	_ = v2005
	var v2009 int32
	_ = v2009
	var v2011 int32
	_ = v2011
	var v2013 int32
	_ = v2013
	var v2021 int32
	_ = v2021
	var v2048 int32
	_ = v2048
	var v2049 int32
	_ = v2049
	var v2050 int32
	_ = v2050
	var v2055 int32
	_ = v2055
	var v2056 int32
	_ = v2056
	var v2058 int32
	_ = v2058
	var v2081 int32
	_ = v2081
	var v2085 int32
	_ = v2085
	var v2086 int32
	_ = v2086
	var v2088 int64
	_ = v2088
	var v2090 int32
	_ = v2090
	var v2097 int32
	_ = v2097
	var v2098 int32
	_ = v2098
	var v2099 int32
	_ = v2099
	var v2106 int32
	_ = v2106
	var v2107 int32
	_ = v2107
	var v2134 int32
	_ = v2134
	var v2135 int32
	_ = v2135
	var v2136 int32
	_ = v2136
	var v2137 int32
	_ = v2137
	var v2141 int32
	_ = v2141
	var v2145 int32
	_ = v2145
	var v2148 int64
	_ = v2148
	var v2150 int32
	_ = v2150
	var v2157 int32
	_ = v2157
	var v2158 int32
	_ = v2158
	var v2162 int32
	_ = v2162
	var v2163 int32
	_ = v2163
	var v2164 int32
	_ = v2164
	var v2165 int32
	_ = v2165
	var v2166 int32
	_ = v2166
	var v2174 int32
	_ = v2174
	var v2195 int32
	_ = v2195
	var v2196 int32
	_ = v2196
	var v2197 int32
	_ = v2197
	var v2198 int32
	_ = v2198
	var v2199 int32
	_ = v2199
	var v2200 int32
	_ = v2200
	var v2201 int32
	_ = v2201
	var v2202 int32
	_ = v2202
	var v2203 int32
	_ = v2203
	var v2208 int32
	_ = v2208
	var v2211 int32
	_ = v2211
	var v2215 int32
	_ = v2215
	var v2219 int32
	_ = v2219
	var v2222 int64
	_ = v2222
	var v2224 int32
	_ = v2224
	var v2226 int32
	_ = v2226
	var v2227 int32
	_ = v2227
	var v2282 int32
	_ = v2282
	var v2283 int32
	_ = v2283
	var v2284 int32
	_ = v2284
	var v2285 int32
	_ = v2285
	var v2288 int32
	_ = v2288
	var v2294 int32
	_ = v2294
	var v2296 int32
	_ = v2296
	var v2323 int32
	_ = v2323
	var v2327 int32
	_ = v2327
	var v2328 int32
	_ = v2328
	var v2330 int32
	_ = v2330
	var v2331 int32
	_ = v2331
	var v2334 int32
	_ = v2334
	var v2338 int32
	_ = v2338
	var v2362 int32
	_ = v2362
	var v2363 int32
	_ = v2363
	var v2367 int32
	_ = v2367
	var v2371 int32
	_ = v2371
	var v2373 int32
	_ = v2373
	var v2374 int32
	_ = v2374
	var v2375 int32
	_ = v2375
	var v2377 int32
	_ = v2377
	var v2383 int32
	_ = v2383
	var v2384 int32
	_ = v2384
	var v2386 int32
	_ = v2386
	var v2388 int32
	_ = v2388
	var v2391 int32
	_ = v2391
	var v2394 int32
	_ = v2394
	var v2398 int32
	_ = v2398
	var v2400 int32
	_ = v2400
	var v2402 int32
	_ = v2402
	var v2410 int32
	_ = v2410
	var v2443 int32
	_ = v2443
	var v2465 int32
	_ = v2465
	var v2466 int32
	_ = v2466
	var v2467 int32
	_ = v2467
	var v2468 int32
	_ = v2468
	var v2469 int32
	_ = v2469
	var v2470 int32
	_ = v2470
	var v2472 int32
	_ = v2472
	var v2475 int32
	_ = v2475
	var v2479 int32
	_ = v2479
	var v2502 int32
	_ = v2502
	var v2504 int32
	_ = v2504
	var v2536 int32
	_ = v2536
	var v2590 int32
	_ = v2590
	var v2593 int32
	_ = v2593
	var v2596 int64
	_ = v2596
	var v2597 int32
	_ = v2597
	var v2601 int32
	_ = v2601
	var v2602 int32
	_ = v2602
	var v2604 int32
	_ = v2604
	var v2605 int32
	_ = v2605
	var v2608 int32
	_ = v2608
	var v2616 int32
	_ = v2616
	var v2639 int64
	_ = v2639
	var v2644 float64
	_ = v2644
	var v2655 int64
	_ = v2655
	var v2670 int32
	_ = v2670
	var v2672 int64
	_ = v2672
	var v2682 int64
	_ = v2682
	var v2686 int64
	_ = v2686
	var v2687 int32
	_ = v2687
	var v2689 int32
	_ = v2689
	var v2691 int32
	_ = v2691
	var v2695 float64
	_ = v2695
	var v2697 float64
	_ = v2697
	var v2710 float64
	_ = v2710
	var v2713 float64
	_ = v2713
	var v2718 float64
	_ = v2718
	var v2719 float64
	_ = v2719
	var v2720 float64
	_ = v2720
	var v2721 float64
	_ = v2721
	var v2726 float64
	_ = v2726
	var v2727 float64
	_ = v2727
	var v2728 float64
	_ = v2728
	var v2753 float64
	_ = v2753
	var v2765 float64
	_ = v2765
	var v2787 float64
	_ = v2787
	var v2789 float64
	_ = v2789
	var v2791 int32
	_ = v2791
	var v2797 int32
	_ = v2797
	var v2798 int32
	_ = v2798
	var v2800 int32
	_ = v2800
	var v2802 int32
	_ = v2802
	var v2805 int32
	_ = v2805
	var v2808 int32
	_ = v2808
	var v2812 int32
	_ = v2812
	var v2814 int32
	_ = v2814
	var v2816 int32
	_ = v2816
	var v2824 int32
	_ = v2824
	var v2851 int32
	_ = v2851
	var v2852 int32
	_ = v2852
	var v2853 int32
	_ = v2853
	var v2856 int32
	_ = v2856
	var v2860 int32
	_ = v2860
	var v2863 int32
	_ = v2863
	var v2864 int32
	_ = v2864
	var v2867 int32
	_ = v2867
	var v2868 int32
	_ = v2868
	var v2870 int32
	_ = v2870
	var v2874 int32
	_ = v2874
	var v2875 int32
	_ = v2875
	var v2876 int32
	_ = v2876
	var v2879 int32
	_ = v2879
	var v2880 int32
	_ = v2880
	var v2883 int32
	_ = v2883
	var v2884 int32
	_ = v2884
	var v2885 int32
	_ = v2885
	var v2889 int32
	_ = v2889
	var v2890 int32
	_ = v2890
	var v2892 int32
	_ = v2892
	var v2893 int32
	_ = v2893
	var v2896 int32
	_ = v2896
	var v2898 int32
	_ = v2898
	var v2902 int32
	_ = v2902
	var v2903 int32
	_ = v2903
	var v2905 int32
	_ = v2905
	var v2906 int32
	_ = v2906
	var v2909 int32
	_ = v2909
	var v2914 int32
	_ = v2914
	var v2937 int64
	_ = v2937
	var v2938 int32
	_ = v2938
	var v2943 int32
	_ = v2943
	var v2951 int32
	_ = v2951
	var v2952 int32
	_ = v2952
	var v2958 int32
	_ = v2958
	var v2962 int64
	_ = v2962
	var v2969 int32
	_ = v2969
	var v2970 int32
	_ = v2970
	var v2975 int32
	_ = v2975
	var v2976 int32
	_ = v2976
	var v2985 int64
	_ = v2985
	var v2992 int32
	_ = v2992
	var v2999 int32
	_ = v2999
	var v3009 int32
	_ = v3009
	var v3012 int64
	_ = v3012
	var v3018 int64
	_ = v3018
	var v3020 int32
	_ = v3020
	var v3023 int32
	_ = v3023
	var v3028 int32
	_ = v3028
	var v3029 int32
	_ = v3029
	var v3032 int32
	_ = v3032
	var v3033 float32
	_ = v3033
	var v3034 float32
	_ = v3034
	var v3037 int32
	_ = v3037
	var v3040 int32
	_ = v3040
	var v3045 int32
	_ = v3045
	var v3050 int32
	_ = v3050
	var v3051 int32
	_ = v3051
	var v3052 int32
	_ = v3052
	var v3054 int32
	_ = v3054
	var v3056 int32
	_ = v3056
	var v3058 int32
	_ = v3058
	var v3062 int32
	_ = v3062
	var v3063 int32
	_ = v3063
	var v3064 int32
	_ = v3064
	var v3066 int32
	_ = v3066
	var v3071 int32
	_ = v3071
	var v3074 int32
	_ = v3074
	var v3075 int32
	_ = v3075
	var v3077 int32
	_ = v3077
	var v3081 int32
	_ = v3081
	var v3087 int32
	_ = v3087
	var v3088 int32
	_ = v3088
	var v3090 int32
	_ = v3090
	var v3092 int32
	_ = v3092
	var v3095 int32
	_ = v3095
	var v3098 int32
	_ = v3098
	var v3102 int32
	_ = v3102
	var v3104 int32
	_ = v3104
	var v3106 int32
	_ = v3106
	var v3114 int32
	_ = v3114
	var v3141 int64
	_ = v3141
	var v3142 int32
	_ = v3142
	var v3146 int32
	_ = v3146
	var v3147 int32
	_ = v3147
	var v3149 int32
	_ = v3149
	var v3150 int32
	_ = v3150
	var v3153 int32
	_ = v3153
	var v3159 int32
	_ = v3159
	var v3182 int64
	_ = v3182
	var v3187 float64
	_ = v3187
	var v3198 int64
	_ = v3198
	var v3213 int32
	_ = v3213
	var v3215 int64
	_ = v3215
	var v3225 int64
	_ = v3225
	var v3229 int64
	_ = v3229
	var v3230 int32
	_ = v3230
	var v3232 int32
	_ = v3232
	var v3234 int32
	_ = v3234
	var v3238 float64
	_ = v3238
	var v3240 float64
	_ = v3240
	var v3253 float64
	_ = v3253
	var v3256 float64
	_ = v3256
	var v3261 float64
	_ = v3261
	var v3262 float64
	_ = v3262
	var v3263 float64
	_ = v3263
	var v3264 float64
	_ = v3264
	var v3269 float64
	_ = v3269
	var v3270 float64
	_ = v3270
	var v3271 float64
	_ = v3271
	var v3296 float64
	_ = v3296
	var v3308 float64
	_ = v3308
	var v3330 float64
	_ = v3330
	var v3332 float64
	_ = v3332
	var v3334 int32
	_ = v3334
	var v3340 int32
	_ = v3340
	var v3341 int32
	_ = v3341
	var v3343 int32
	_ = v3343
	var v3345 int32
	_ = v3345
	var v3348 int32
	_ = v3348
	var v3351 int32
	_ = v3351
	var v3355 int32
	_ = v3355
	var v3357 int32
	_ = v3357
	var v3359 int32
	_ = v3359
	var v3367 int32
	_ = v3367
	var v3394 int32
	_ = v3394
	var v3398 int32
	_ = v3398
	var v3399 int32
	_ = v3399
	var v3401 int32
	_ = v3401
	var v3402 int32
	_ = v3402
	var v3405 int32
	_ = v3405
	var v3407 int32
	_ = v3407
	var v3411 int32
	_ = v3411
	var v3412 int32
	_ = v3412
	var v3414 int32
	_ = v3414
	var v3415 int32
	_ = v3415
	var v3418 int32
	_ = v3418
	var v3425 int32
	_ = v3425
	var v3448 float64
	_ = v3448
	var v3449 float32
	_ = v3449
	var v3455 int32
	_ = v3455
	var v3461 int32
	_ = v3461
	var v3462 int32
	_ = v3462
	var v3464 int32
	_ = v3464
	var v3466 int32
	_ = v3466
	var v3469 int32
	_ = v3469
	var v3472 int32
	_ = v3472
	var v3476 int32
	_ = v3476
	var v3478 int32
	_ = v3478
	var v3480 int32
	_ = v3480
	var v3488 int32
	_ = v3488
	var v3491 int32
	_ = v3491
	var v3492 int32
	_ = v3492
	var v3497 int32
	_ = v3497
	var v3498 int32
	_ = v3498
	var v3499 int32
	_ = v3499
	var v3500 int32
	_ = v3500
	var v3504 int32
	_ = v3504
	var v3505 int32
	_ = v3505
	var v3507 int32
	_ = v3507
	var v3508 int32
	_ = v3508
	var v3511 int32
	_ = v3511
	var v3519 int32
	_ = v3519
	var v3540 int32
	_ = v3540
	var v3541 int32
	_ = v3541
	var v3543 int32
	_ = v3543
	var v3548 int32
	_ = v3548
	var v3550 int32
	_ = v3550
	var v3575 int32
	_ = v3575
	var v3579 int32
	_ = v3579
	var v3580 int32
	_ = v3580
	var v3605 int32
	_ = v3605
	var v3616 int32
	_ = v3616
	var v3618 int32
	_ = v3618
	var v3619 int32
	_ = v3619
	var v3620 int32
	_ = v3620
	var v3623 int32
	_ = v3623
	var v3625 int32
	_ = v3625
	var v3626 int32
	_ = v3626
	var v3628 int64
	_ = v3628
	var v3630 int32
	_ = v3630
	var v3635 int32
	_ = v3635
	var v3636 int32
	_ = v3636
	var v3637 int32
	_ = v3637
	var v3638 int32
	_ = v3638
	var v3641 int32
	_ = v3641
	var v3642 int32
	_ = v3642
	var v3643 float32
	_ = v3643
	var v3644 float64
	_ = v3644
	var v3645 int32
	_ = v3645
	var v3646 int32
	_ = v3646
	var v3654 int32
	_ = v3654
	var v3655 int32
	_ = v3655
	var v3657 int32
	_ = v3657
	var v3685 int32
	_ = v3685
	var v3689 int32
	_ = v3689
	var v3692 int32
	_ = v3692
	var v3693 int32
	_ = v3693
	var v3696 int32
	_ = v3696
	var v3697 float32
	_ = v3697
	var v3698 float32
	_ = v3698
	var v3701 int32
	_ = v3701
	var v3704 int32
	_ = v3704
	var v3709 int32
	_ = v3709
	var v3712 int32
	_ = v3712
	var v3713 int32
	_ = v3713
	var v3714 int32
	_ = v3714
	var v3716 int32
	_ = v3716
	var v3718 int32
	_ = v3718
	var v3720 int32
	_ = v3720
	var v3724 int32
	_ = v3724
	var v3725 int32
	_ = v3725
	var v3726 int32
	_ = v3726
	var v3728 int32
	_ = v3728
	var v3733 int32
	_ = v3733
	var v3736 int32
	_ = v3736
	var v3737 int32
	_ = v3737
	var v3739 int32
	_ = v3739
	var v3743 int32
	_ = v3743
	var v3749 int32
	_ = v3749
	var v3750 int32
	_ = v3750
	var v3752 int32
	_ = v3752
	var v3754 int32
	_ = v3754
	var v3757 int32
	_ = v3757
	var v3760 int32
	_ = v3760
	var v3764 int32
	_ = v3764
	var v3766 int32
	_ = v3766
	var v3768 int32
	_ = v3768
	var v3776 int32
	_ = v3776
	var v3803 int32
	_ = v3803
	var v3804 int32
	_ = v3804
	var v3805 int32
	_ = v3805
	var v3807 int32
	_ = v3807
	var v3810 int32
	_ = v3810
	var v3818 int32
	_ = v3818
	var v3820 int32
	_ = v3820
	var v3825 int32
	_ = v3825
	var v3830 int32
	_ = v3830
	var v3860 int32
	_ = v3860
	var v3864 int32
	_ = v3864
	var v3867 int64
	_ = v3867
	var v3875 int32
	_ = v3875
	var v3897 int32
	_ = v3897
	var v3898 int32
	_ = v3898
	var v3899 int32
	_ = v3899
	var v3905 int32
	_ = v3905
	var v3913 int32
	_ = v3913
	var v3921 int32
	_ = v3921
	var v3924 int32
	_ = v3924
	var v3925 int32
	_ = v3925
	var v3929 int32
	_ = v3929
	var v3933 int32
	_ = v3933
	var v3936 int64
	_ = v3936
	var v3940 int32
	_ = v3940
	var v3943 int32
	_ = v3943
	var v3944 int32
	_ = v3944
	var v3945 int32
	_ = v3945
	var v3947 int32
	_ = v3947
	var v3952 int32
	_ = v3952
	var v3955 int32
	_ = v3955
	var v3956 int32
	_ = v3956
	var v3958 int32
	_ = v3958
	var v3961 int32
	_ = v3961
	var v3968 int32
	_ = v3968
	var v3972 int32
	_ = v3972
	var v3976 int32
	_ = v3976
	var v3984 int32
	_ = v3984
	var v3990 int32
	_ = v3990
	var v3994 int32
	_ = v3994
	var v3997 int64
	_ = v3997
	var v3999 int32
	_ = v3999
	var v4006 int32
	_ = v4006
	var v4014 int32
	_ = v4014
	var v4022 int32
	_ = v4022
	var v4026 int32
	_ = v4026
	var v4027 int32
	_ = v4027
	var v4033 int32
	_ = v4033
	var v4041 int32
	_ = v4041
	var v4049 int32
	_ = v4049
	var v4052 int32
	_ = v4052
	var v4054 int32
	_ = v4054
	var v4055 int32
	_ = v4055
	var v4056 int32
	_ = v4056
	var v4062 int32
	_ = v4062
	var v4085 int32
	_ = v4085
	var v4086 int32
	_ = v4086
	var v4087 int32
	_ = v4087
	var v4090 int32
	_ = v4090
	var v4094 int32
	_ = v4094
	var v4098 int32
	_ = v4098
	var v4101 int64
	_ = v4101
	var v4106 int32
	_ = v4106
	var v4110 int32
	_ = v4110
	var v4113 int64
	_ = v4113
	var v4115 int32
	_ = v4115
	var v4118 int32
	_ = v4118
	var v4122 int32
	_ = v4122
	var v4126 int32
	_ = v4126
	var v4129 int64
	_ = v4129
	var v4134 int32
	_ = v4134
	var v4138 int32
	_ = v4138
	var v4141 int64
	_ = v4141
	var v4143 int32
	_ = v4143
	var v4146 int32
	_ = v4146
	var v4148 int32
	_ = v4148
	var v4150 int32
	_ = v4150
	var v4154 int32
	_ = v4154
	var v4158 int32
	_ = v4158
	var v4161 int64
	_ = v4161
	var v4167 int32
	_ = v4167
	var v4194 int32
	_ = v4194
	var v4197 int32
	_ = v4197
	var v4198 int32
	_ = v4198
	var v4199 int32
	_ = v4199
	var v4205 int32
	_ = v4205
	var v4228 int32
	_ = v4228
	var v4230 int32
	_ = v4230
	var v4257 int32
	_ = v4257
	var v4261 int32
	_ = v4261
	var v4262 int32
	_ = v4262
	var v4264 int32
	_ = v4264
	var v4265 int32
	_ = v4265
	var v4268 int32
	_ = v4268
	var v4273 int32
	_ = v4273
	var v4296 int32
	_ = v4296
	var v4299 int32
	_ = v4299
	var v4300 int32
	_ = v4300
	var v4304 int32
	_ = v4304
	var v4308 int32
	_ = v4308
	var v4311 int64
	_ = v4311
	var v4313 int32
	_ = v4313
	var v4320 int32
	_ = v4320
	var v4321 int32
	_ = v4321
	var v4323 int32
	_ = v4323
	var v4324 int32
	_ = v4324
	var v4327 int32
	_ = v4327
	var v4355 int32
	_ = v4355
	var v4356 int32
	_ = v4356
	var v4358 int32
	_ = v4358
	var v4361 int32
	_ = v4361
	var v4391 int32
	_ = v4391
	var v4395 int32
	_ = v4395
	var v4396 int32
	_ = v4396
	var v4398 int32
	_ = v4398
	var v4399 int32
	_ = v4399
	var v4402 int32
	_ = v4402
	var v4407 int32
	_ = v4407
	var v4430 int32
	_ = v4430
	var v4433 int32
	_ = v4433
	var v4434 int32
	_ = v4434
	var v4438 int32
	_ = v4438
	var v4442 int32
	_ = v4442
	var v4445 int64
	_ = v4445
	var v4447 int32
	_ = v4447
	var v4454 int32
	_ = v4454
	var v4455 int32
	_ = v4455
	var v4457 int32
	_ = v4457
	var v4458 int32
	_ = v4458
	var v4461 int32
	_ = v4461
	var v4489 int32
	_ = v4489
	var v4490 int32
	_ = v4490
	var v4492 int32
	_ = v4492
	var v4495 int32
	_ = v4495
	var v4525 int32
	_ = v4525
	var v4529 int32
	_ = v4529
	var v4530 int32
	_ = v4530
	var v4532 int32
	_ = v4532
	var v4533 int32
	_ = v4533
	var v4536 int32
	_ = v4536
	var v4541 int32
	_ = v4541
	var v4564 int32
	_ = v4564
	var v4565 int32
	_ = v4565
	var v4566 int32
	_ = v4566
	var v4568 int32
	_ = v4568
	var v4571 int32
	_ = v4571
	var v4577 int32
	_ = v4577
	var v4578 int32
	_ = v4578
	var v4580 int32
	_ = v4580
	var v4582 int32
	_ = v4582
	var v4585 int32
	_ = v4585
	var v4588 int32
	_ = v4588
	var v4592 int32
	_ = v4592
	var v4594 int32
	_ = v4594
	var v4596 int32
	_ = v4596
	var v4604 int32
	_ = v4604
	var v4631 int32
	_ = v4631
	var v4632 int32
	_ = v4632
	var v4633 int32
	_ = v4633
	var v4635 int32
	_ = v4635
	var v4664 int32
	_ = v4664
	var v4665 int32
	_ = v4665
	var v4666 int32
	_ = v4666
	var v4668 int32
	_ = v4668
	var v4671 int32
	_ = v4671
	var v4674 int32
	_ = v4674
	var v4675 int32
	_ = v4675
	var v4676 int32
	_ = v4676
	var v4678 int32
	_ = v4678
	var v4681 int32
	_ = v4681
	var v4682 int32
	_ = v4682
	var v4687 int32
	_ = v4687
	var v4691 int32
	_ = v4691
	var v4694 int64
	_ = v4694
	var v4699 int32
	_ = v4699
	var v4703 int32
	_ = v4703
	var v4706 int64
	_ = v4706
	var v4709 int32
	_ = v4709
	var v4712 int32
	_ = v4712
	var v4718 int32
	_ = v4718
	var v4741 int32
	_ = v4741
	var v4743 int32
	_ = v4743
	var v4776 int32
	_ = v4776
	var v4784 int32
	_ = v4784
	var v4785 int32
	_ = v4785
	var v4788 int32
	_ = v4788
	var v4789 int32
	_ = v4789
	var v4790 int32
	_ = v4790
	var v4793 int32
	_ = v4793
	var v4796 int32
	_ = v4796
	var v4797 int32
	_ = v4797
	var v4802 int32
	_ = v4802
	var v4804 int32
	_ = v4804
	var v4806 int32
	_ = v4806
	var v4807 int32
	_ = v4807
	var v4812 int32
	_ = v4812
	var v4824 int32
	_ = v4824
	v27 = m.G0
	v29 = v27 - int32(8240)
	m.G0 = v29
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 84, 4)))
	if v34 != int32(1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v43 = F_my_convert(m, v29+int32(32), int32(8191), int32(18482912), v31, v32, v33, v29+int32(28))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v54 = v31
	v55 = v32
	goto L3
L3:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4)))
	v59 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v57, int32(112), 4)))))
	switch v59 {
	case 0:
		goto L8
	default:
		goto L9
	case 2:
		goto L7
	}
L4:
	;
	return int32(0)
L5:
	;
	v48 = v29 + int32(32)
	v50 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v48)), 0, 1))) = uint8(v50)
	v54 = v48
	v55 = v43
	goto L3
L6:
	;
	m.G0 = v4824 + int32(8240)
	return v4812
L7:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 340, 4)))
	if v71 != 0 {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	v67 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 1594, 1))) = uint8(v67)
	goto L7
L9:
	;
	v60 = int32(0)
	F_my_printf_error(m, int32(200), int32(8621284), int32(64), v60)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L4
	} else {
		goto L10
	}
L10:
	;
	v4812 = v60
	v4824 = v29
	goto L6
L11:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 28, 4)))
	if v83 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L12:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(8))), 0, 4)))
	if v75 != 0 {
		goto L11
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v77 = int32(0)
	F_my_error(m, int32(1764), v77, v77)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L4
	} else {
		goto L16
	}
L15:
	;
	goto L14
L16:
	;
	v4812 = v77
	v4824 = v29
	goto L6
L17:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v86
	v88 = int32(0)
	F_my_error(m, int32(1812), v88, v29)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L4
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	if l2 != int32(-1) {
		goto L24
	} else {
		goto L25
	}
L20:
	;
	v4812 = v88
	v4824 = v29
	goto L6
L21:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 340, 4)))
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 1))))
	if v159&int32(1) == int32(0) {
		goto L47
	} else {
		goto L48
	}
L22:
	;
	v152 = int32(0)
	F_my_error(m, int32(1764), v152, v152)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L4
	} else {
		goto L46
	}
L23:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 24, 4)))
	if v144&int32(16320) == int32(2048) {
		goto L21
	} else {
		goto L45
	}
L24:
	;
	if l2 == int32(64) {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	goto L26
L26:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	if v139 == int32(0) {
		goto L22
	} else {
		goto L44
	}
L27:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4))) = v129
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 20, 4))) = v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4))) = l2
	F__Z15sql_print_errorPKcz(m, int32(8511037), v29+int32(16))
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L4
	} else {
		goto L43
	}
L28:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 92, 4)))
	if v124 != 0 {
		v142 = v124
		goto L23
	} else {
		goto L42
	}
L29:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 644, 4)))
	if v99 == int32(0) {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 112, 4)))
	v105 = v102 + l2*int32(120)
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 56, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 92, 4)))
	if v107 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	if v121 != 0 {
		v142 = v121
		goto L23
	} else {
		goto L41
	}
L32:
	;
	v108 = v107
	goto L35
L33:
	;
	goto L34
L34:
	;
	v121 = int32(0)
	goto L31
L35:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 37, 1))))
	if v110&int32(16) != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	goto L34
L37:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 60, 4)))
	if v115 != 0 {
		v108 = v115
		goto L35
	} else {
		goto L40
	}
L38:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 12, 4)))
	v114 = F_strcmp(m, v113, v106)
	mBase = m.M
	if v114 != 0 {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v121 = v108
	goto L31
L40:
	;
	goto L36
L41:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 56, 4)))
	v128 = v122
	goto L27
L42:
	;
	v128 = int32(8760815)
	goto L27
L43:
	;
	goto L22
L44:
	;
	v142 = v139
	goto L23
L45:
	;
	goto L22
L46:
	;
	v4812 = v152
	v4824 = v29
	goto L6
L47:
	;
	F__Z14fts_init_indexP12dict_table_tb(m, v70, int32(0))
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L4
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v173 = m.G0
	v175 = v173 - int32(272)
	m.G0 = v175
	v178 = v29 + int32(8236)
	v179 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = v179
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 15, 1))) = uint8(v179)
	base.MemoryFill(m, v175+int32(16), v179, int32(216))
	v188 = F__Z10trx_createv(m)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L4
	} else {
		goto L52
	}
L50:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 340, 4)))
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))))
	v170 = v168 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))) = uint8(v170)
	goto L49
L51:
	;
	if v4027 != 0 {
		goto L1120
	} else {
		goto L1121
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 1428, 4))) = int32(8411987)
	v193 = l1 & int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 184, 1))) = uint8(v193)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 24, 4))) = v142
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 20, 4))) = v188
	v197 = F__Z18fts_doc_ids_createv(m)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L4
	} else {
		goto L53
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 124, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 116, 4))) = v197
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 32, 4))) = int32(1)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 16, 4)))
	v205 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 60, 4))) = v204
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v205
	v208 = F__Z21fts_index_get_charsetP12dict_index_t(m, v142)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L4
	} else {
		goto L54
	}
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 72, 4))) = int32(0)
	v212 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 88, 8))) = v212
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 16, 4)))
	v215 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 80, 8))) = v215
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 100, 4))) = v214
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 104, 4))) = v208
	v220 = F__Z18rbt_create_arg_cmpmPFiPKvS0_S0_EPv(m, int32(12), v208)
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L4
	} else {
		goto L55
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 128, 4))) = v220
	v225 = F__ZnwmRKSt9nothrow_t(m, int32(12), int32(16486836))
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L4
	} else {
		goto L56
	}
L56:
	;
	if v225 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 8))) = int64(0)
	goto L59
L58:
	;
	goto L59
L59:
	;
	v231 = int32(32)
	v232 = v175 + v231
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 212, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 132, 4))) = v225
	v237 = F__Z18rbt_create_arg_cmpmPFiPKvS0_S0_EPv(m, v231, v208)
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L4
	} else {
		goto L60
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 216, 4))) = v237
	v241 = l1 & int32(4)
	if v241 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v243 = F__Z18rbt_create_arg_cmpmPFiPKvS0_S0_EPv(m, int32(12), v208)
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L4
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 112, 4))) = int32(68)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 56, 4))) = int32(8789907)
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 16, 4)))
	v251 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 232, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 200, 8))) = v251
	v254 = F__Z23fts_table_fetch_doc_idsP5trx_tP11fts_table_tP13fts_doc_ids_t(m, int32(0), v232, v197)
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L4
	} else {
		goto L66
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 220, 4))) = v243
	goto L63
L65:
	;
	v4052 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4033)), 144, 4)))
	if v4052 != 0 {
		goto L955
	} else {
		goto L956
	}
L66:
	;
	if v254 != 0 {
		v4026 = l0
		v4027 = v254
		v4033 = v175
		v4041 = v29
		v4049 = v188
		goto L65
	} else {
		goto L67
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 56, 4))) = int32(8782372)
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 116, 4)))
	v260 = F__Z23fts_table_fetch_doc_idsP5trx_tP11fts_table_tP13fts_doc_ids_t(m, int32(0), v232, v259)
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L4
	} else {
		goto L68
	}
L68:
	;
	if v260 != 0 {
		v4026 = l0
		v4027 = v260
		v4033 = v175
		v4041 = v29
		v4049 = v188
		goto L65
	} else {
		goto L69
	}
L69:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 16, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 340, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 8, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 116, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 4)))
	v267 = m.G0
	v269 = v267 - int32(16)
	m.G0 = v269
	v272 = v264 + int32(56)
	v273 = F___pthread_mutex_lock(m, v272)
	mBase = m.M
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 112, 4)))
	if v274 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v364 = F___pthread_mutex_unlock(m, v272)
	mBase = m.M
	v365 = int32(16)
	m.G0 = v269 + v365
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 116, 4)))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 4)))
	v372 = m.G0
	v374 = v372 - v365
	m.G0 = v374
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 4, 4)))
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 8, 4)))
	F__ZNSt3__26__sortIRNS_6__lessIyyEEPyEEvT0_S5_T_(m, v376, v376+v377<<(uint(int32(3))%32), v374+int32(15))
	mBase = m.M
	m.G0 = v374 + v365
	goto L83
L71:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+int32(8))), 0, 4)))
	if v279 == int32(0) {
		goto L70
	} else {
		goto L72
	}
L72:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 8, 4)))
	v289 = v282
	v293 = int32(0)
	v294 = v274
	goto L73
L73:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 4, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 12, 4))) = v309 + v310*v293
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 12, 4)))
	if base.Ui32(v314) <= base.Ui32(v289) {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	goto L70
L75:
	;
	F__Z16ib_vector_resizeP11ib_vector_t(m, v266)
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L4
	} else {
		goto L78
	}
L76:
	;
	v319 = v289
	goto L77
L77:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 16, 4)))
	if v320 != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 8, 4)))
	v319 = v318
	goto L77
L79:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 4, 4)))
	base.MemoryCopy(m, v321+v319*v320, v269+int32(12), v320)
	goto L81
L80:
	;
	goto L81
L81:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 8, 4)))
	v328 = int32(1)
	v329 = v327 + v328
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 8, 4))) = v329
	v332 = v293 + v328
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 112, 4)))
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333+int32(8))), 0, 4)))
	if base.Ui32(v332) < base.Ui32(v336) {
		v289 = v329
		v293 = v332
		v294 = v333
		goto L73
	} else {
		goto L82
	}
L82:
	;
	goto L74
L83:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 104, 4)))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 112, 4)))
	v389 = m.T0[v388].(func(*base.Module, int32) int32)(m, v208)
	mBase = m.M
	v390 = m.ExcPending
	if v390 != 0 {
		goto L4
	} else {
		goto L84
	}
L84:
	;
	v391 = v389 * v55
	v394 = F___wrap_malloc(m, v391+int32(1))
	mBase = m.M
	v395 = m.ExcPending
	if v395 != 0 {
		goto L4
	} else {
		goto L85
	}
L85:
	;
	v396 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 12, 1))))
	if v396&int32(16) != 0 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	v408 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406+v394)), 0, 1))) = uint8(v408)
	v413 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v408, int32(128), v408)
	mBase = m.M
	v414 = m.ExcPending
	if v414 != 0 {
		goto L4
	} else {
		goto L92
	}
L87:
	;
	if v55 == int32(0) {
		v406 = v55
		goto L86
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 104, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 36, 4)))
	v404 = m.T0[v403].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v208, v54, v55, v394, v391)
	mBase = m.M
	v405 = m.ExcPending
	if v405 != 0 {
		goto L4
	} else {
		goto L91
	}
L90:
	;
	base.MemoryCopy(m, v394, v54, v55)
	v406 = v55
	goto L86
L91:
	;
	v406 = v404
	goto L86
L92:
	;
	if v413 != 0 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 8, 4))) = v413
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 4, 4))) = v413
	goto L95
L94:
	;
	goto L95
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 16, 4))) = v413
	v426 = F__Z10rbt_createmPFiPKvS0_E(m, int32(24), int32(12409))
	mBase = m.M
	v427 = m.ExcPending
	if v427 != 0 {
		goto L4
	} else {
		goto L96
	}
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 136, 4))) = v426
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 228, 4))) = v429
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 112, 4))) = v431 + int32(68)
	v435, v435__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v175, int32(248), v435, v435__h)
	base.Simd_p_v128_store(m, v175, int32(232), v435, v435__h)
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 252, 4))) = v441
	v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 184, 1))))
	if v429 != 0 {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	if v1625 != 0 {
		goto L445
	} else {
		goto L446
	}
L98:
	;
	v447 = F__Z24fts_ast_create_node_listPvP14fts_ast_node_t(m, v175+int32(232), int32(0))
	mBase = m.M
	v448 = m.ExcPending
	if v448 != 0 {
		goto L4
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	v494 = F___wrap_malloc(m, int32(8))
	mBase = m.M
	v495 = m.ExcPending
	if v495 != 0 {
		goto L4
	} else {
		goto L115
	}
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 236, 4))) = v447
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 256, 4))) = v447
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 228, 4)))
	v452 = m.G0
	v454 = v452 - int32(48)
	m.G0 = v454
	v457 = v175 + int32(232)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 24, 4))) = v457
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 16, 4))) = int32(12570)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 12, 4))) = int32(12571)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 36, 4))) = v406
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 32, 4))) = v394
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 28, 4))) = v465
	v467 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 40, 4))) = v467
	if v443 != 0 {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v471 = int32(2)
	goto L104
L103:
	;
	v471 = v467
	goto L104
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 44, 4))) = v471
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 8, 4)))
	if v473 != 0 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v476 = m.T0[v473].(func(*base.Module, int32) int32)(m, v454+int32(12))
	mBase = m.M
	v477 = m.ExcPending
	if v477 != 0 {
		goto L4
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 4, 4)))
	v481 = m.T0[v480].(func(*base.Module, int32) int32)(m, v454+int32(12))
	mBase = m.M
	v482 = m.ExcPending
	if v482 != 0 {
		goto L4
	} else {
		goto L109
	}
L108:
	;
	goto L107
L109:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 12, 4)))
	if v483 != 0 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v486 = m.T0[v483].(func(*base.Module, int32) int32)(m, v454+int32(12))
	mBase = m.M
	v487 = m.ExcPending
	if v487 != 0 {
		goto L4
	} else {
		goto L113
	}
L111:
	;
	goto L112
L112:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 28, 4)))
	m.G0 = v454 + int32(48)
	v1625 = v481 | v488
	goto L97
L113:
	;
	goto L112
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 248, 4))) = v494
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 252, 4))) = v797
	v800 = v175 + int32(232)
	v802 = m.G0
	v804 = v802 - int32(1408)
	m.G0 = v804
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804)), 60, 4))) = int32(128)
	v810 = v804 + int32(992)
	v812 = v804 + int32(192)
	v816 = v810
	v818 = v812
	v820 = v812
	v822 = int32(0)
	v827 = v810
	v832 = int32(-2)
	v835 = int32(200)
	goto L202
L115:
	;
	v497 = v494 + int32(4)
	if v443 != 0 {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	F__Z13fts0blex_initPPv(m, v497)
	mBase = m.M
	v499 = m.ExcPending
	if v499 != 0 {
		goto L4
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	F__Z13fts0blex_initPPv(m, v497)
	mBase = m.M
	v645 = m.ExcPending
	if v645 != 0 {
		goto L4
	} else {
		goto L158
	}
L119:
	;
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 4)))
	v503 = F___wrap_malloc(m, v406+int32(2))
	mBase = m.M
	v504 = m.ExcPending
	if v504 != 0 {
		goto L4
	} else {
		goto L124
	}
L120:
	;
	v528 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 20, 4))) = v528
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 8, 4))) = v503
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 4, 4))) = v503
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 12, 4))) = v406
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 40, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 24, 8))) = int64(4294967296)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 16, 4))) = v406
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4))) = v528
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 20, 4)))
	if v540 == v528 {
		goto L142
	} else {
		goto L143
	}
L121:
	;
	F__ZL14yy_fatal_errorPKcPv_1(m, int32(8892733))
	mBase = m.M
	v527 = m.ExcPending
	if v527 != 0 {
		goto L4
	} else {
		goto L137
	}
L122:
	;
	v520 = F___wrap_malloc(m, int32(48))
	mBase = m.M
	v521 = m.ExcPending
	if v521 != 0 {
		goto L4
	} else {
		goto L134
	}
L123:
	;
	v515 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406+v503)), 0, 2))) = uint16(v515)
	if base.Ui32(int32(-3)) < base.Ui32(v406) {
		goto L121
	} else {
		goto L133
	}
L124:
	;
	if v503 != 0 {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	if v406 <= int32(0) {
		goto L123
	} else {
		goto L128
	}
L126:
	;
	goto L127
L127:
	;
	F__ZL14yy_fatal_errorPKcPv_1(m, int32(8892692))
	mBase = m.M
	v513 = m.ExcPending
	if v513 != 0 {
		goto L4
	} else {
		goto L132
	}
L128:
	;
	if v406 != 0 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	base.MemoryCopy(m, v503, v394, v406)
	goto L131
L130:
	;
	goto L131
L131:
	;
	v509 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406+v503)), 0, 2))) = uint16(v509)
	goto L122
L132:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L133:
	;
	goto L122
L134:
	;
	if v520 != 0 {
		goto L120
	} else {
		goto L135
	}
L135:
	;
	F__ZL14yy_fatal_errorPKcPv_1(m, int32(8892908))
	mBase = m.M
	v524 = m.ExcPending
	if v524 != 0 {
		goto L4
	} else {
		goto L136
	}
L136:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L137:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L138:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 20, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 0, 4))) = int32(12572)
	goto L114
L139:
	;
	F__ZL14yy_fatal_errorPKcPv_1(m, int32(8893176))
	mBase = m.M
	v639 = m.ExcPending
	if v639 != 0 {
		goto L4
	} else {
		goto L157
	}
L140:
	;
	F__ZL14yy_fatal_errorPKcPv_1(m, int32(8893176))
	mBase = m.M
	v636 = m.ExcPending
	if v636 != 0 {
		goto L4
	} else {
		goto L156
	}
L141:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 12, 4)))
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578+v581<<(uint(int32(2))%32))), 0, 4)))
	if v520 != v585 {
		goto L150
	} else {
		goto L151
	}
L142:
	;
	v544 = F___wrap_malloc(m, int32(4))
	mBase = m.M
	v545 = m.ExcPending
	if v545 != 0 {
		goto L4
	} else {
		goto L145
	}
L143:
	;
	goto L144
L144:
	;
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 12, 4)))
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 16, 4)))
	if base.Ui32(v553) < base.Ui32(v554-int32(1)) {
		v578 = v540
		goto L141
	} else {
		goto L147
	}
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 20, 4))) = v544
	if v544 == int32(0) {
		goto L140
	} else {
		goto L146
	}
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 0, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 12, 8))) = int64(4294967296)
	v578 = v544
	goto L141
L147:
	;
	v559 = v554 + int32(8)
	v562 = F___wrap_realloc(m, v540, v559<<(uint(int32(2))%32))
	mBase = m.M
	v563 = m.ExcPending
	if v563 != 0 {
		goto L4
	} else {
		goto L148
	}
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 20, 4))) = v562
	if v562 == int32(0) {
		goto L139
	} else {
		goto L149
	}
L149:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 16, 4))) = v559
	v571 = v562 + v567<<(uint(int32(2))%32)
	v572, v572__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v571, int32(0), v572, v572__h)
	base.Simd_p_v128_store(m, v571, int32(16), v572, v572__h)
	v578 = v562
	goto L141
L150:
	;
	if v585 != 0 {
		goto L153
	} else {
		goto L154
	}
L151:
	;
	goto L152
L152:
	;
	goto L138
L153:
	;
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 36, 4)))
	v588 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 24, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 0, 1))) = uint8(v588)
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 20, 4)))
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 12, 4)))
	v592 = int32(2)
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590+v591<<(uint(v592)%32))), 0, 4)))
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 8, 4))) = v596
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 20, 4)))
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 12, 4)))
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598+v599<<(uint(v592)%32))), 0, 4)))
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 16, 4))) = v604
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 20, 4)))
	v607 = v606
	goto L155
L154:
	;
	v607 = v578
	goto L155
L155:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 12, 4)))
	v609 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607+v608<<(uint(v609)%32))), 0, 4))) = v520
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 20, 4)))
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 12, 4)))
	v617 = v613 + v614<<(uint(v609)%32)
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 0, 4)))
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 28, 4))) = v619
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 0, 4)))
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 36, 4))) = v622
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 80, 4))) = v622
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 0, 4)))
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 4, 4))) = v626
	v628 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 24, 1))) = uint8(v628)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 48, 4))) = int32(1)
	goto L152
L156:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L157:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L158:
	;
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 4)))
	v649 = F___wrap_malloc(m, v406+int32(2))
	mBase = m.M
	v650 = m.ExcPending
	if v650 != 0 {
		goto L4
	} else {
		goto L163
	}
L159:
	;
	v674 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 20, 4))) = v674
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 8, 4))) = v649
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 4, 4))) = v649
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 12, 4))) = v406
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 40, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 24, 8))) = int64(4294967296)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 16, 4))) = v406
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 0, 4))) = v674
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 20, 4)))
	if v686 == v674 {
		goto L181
	} else {
		goto L182
	}
L160:
	;
	F__ZL14yy_fatal_errorPKcPv_2(m, int32(8892733))
	mBase = m.M
	v673 = m.ExcPending
	if v673 != 0 {
		goto L4
	} else {
		goto L176
	}
L161:
	;
	v666 = F___wrap_malloc(m, int32(48))
	mBase = m.M
	v667 = m.ExcPending
	if v667 != 0 {
		goto L4
	} else {
		goto L173
	}
L162:
	;
	v661 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406+v649)), 0, 2))) = uint16(v661)
	if base.Ui32(int32(-3)) < base.Ui32(v406) {
		goto L160
	} else {
		goto L172
	}
L163:
	;
	if v649 != 0 {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	if v406 <= int32(0) {
		goto L162
	} else {
		goto L167
	}
L165:
	;
	goto L166
L166:
	;
	F__ZL14yy_fatal_errorPKcPv_2(m, int32(8892692))
	mBase = m.M
	v659 = m.ExcPending
	if v659 != 0 {
		goto L4
	} else {
		goto L171
	}
L167:
	;
	if v406 != 0 {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	base.MemoryCopy(m, v649, v394, v406)
	goto L170
L169:
	;
	goto L170
L170:
	;
	v655 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406+v649)), 0, 2))) = uint16(v655)
	goto L161
L171:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L172:
	;
	goto L161
L173:
	;
	if v666 != 0 {
		goto L159
	} else {
		goto L174
	}
L174:
	;
	F__ZL14yy_fatal_errorPKcPv_2(m, int32(8892908))
	mBase = m.M
	v670 = m.ExcPending
	if v670 != 0 {
		goto L4
	} else {
		goto L175
	}
L175:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L176:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L177:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 20, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 0, 4))) = int32(12573)
	goto L114
L178:
	;
	F__ZL14yy_fatal_errorPKcPv_2(m, int32(8893176))
	mBase = m.M
	v785 = m.ExcPending
	if v785 != 0 {
		goto L4
	} else {
		goto L196
	}
L179:
	;
	F__ZL14yy_fatal_errorPKcPv_2(m, int32(8893176))
	mBase = m.M
	v782 = m.ExcPending
	if v782 != 0 {
		goto L4
	} else {
		goto L195
	}
L180:
	;
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 12, 4)))
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724+v727<<(uint(int32(2))%32))), 0, 4)))
	if v666 != v731 {
		goto L189
	} else {
		goto L190
	}
L181:
	;
	v690 = F___wrap_malloc(m, int32(4))
	mBase = m.M
	v691 = m.ExcPending
	if v691 != 0 {
		goto L4
	} else {
		goto L184
	}
L182:
	;
	goto L183
L183:
	;
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 12, 4)))
	v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 16, 4)))
	if base.Ui32(v699) < base.Ui32(v700-int32(1)) {
		v724 = v686
		goto L180
	} else {
		goto L186
	}
L184:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 20, 4))) = v690
	if v690 == int32(0) {
		goto L179
	} else {
		goto L185
	}
L185:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 0, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 12, 8))) = int64(4294967296)
	v724 = v690
	goto L180
L186:
	;
	v705 = v700 + int32(8)
	v708 = F___wrap_realloc(m, v686, v705<<(uint(int32(2))%32))
	mBase = m.M
	v709 = m.ExcPending
	if v709 != 0 {
		goto L4
	} else {
		goto L187
	}
L187:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 20, 4))) = v708
	if v708 == int32(0) {
		goto L178
	} else {
		goto L188
	}
L188:
	;
	v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 16, 4))) = v705
	v717 = v708 + v713<<(uint(int32(2))%32)
	v718, v718__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v717, int32(0), v718, v718__h)
	base.Simd_p_v128_store(m, v717, int32(16), v718, v718__h)
	v724 = v708
	goto L180
L189:
	;
	if v731 != 0 {
		goto L192
	} else {
		goto L193
	}
L190:
	;
	goto L191
L191:
	;
	goto L177
L192:
	;
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 36, 4)))
	v734 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 24, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v733)), 0, 1))) = uint8(v734)
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 20, 4)))
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 12, 4)))
	v738 = int32(2)
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736+v737<<(uint(v738)%32))), 0, 4)))
	v742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741)), 8, 4))) = v742
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 20, 4)))
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 12, 4)))
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744+v745<<(uint(v738)%32))), 0, 4)))
	v750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v749)), 16, 4))) = v750
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 20, 4)))
	v753 = v752
	goto L194
L193:
	;
	v753 = v724
	goto L194
L194:
	;
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 12, 4)))
	v755 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v753+v754<<(uint(v755)%32))), 0, 4))) = v666
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 20, 4)))
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 12, 4)))
	v763 = v759 + v760<<(uint(v755)%32)
	v764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v763)), 0, 4)))
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 28, 4))) = v765
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v763)), 0, 4)))
	v768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 36, 4))) = v768
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 80, 4))) = v768
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v763)), 0, 4)))
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 4, 4))) = v772
	v774 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 24, 1))) = uint8(v774)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 48, 4))) = int32(1)
	goto L191
L195:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L196:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L197:
	;
	if v804-int32(-64) != v1368 {
		goto L377
	} else {
		goto L378
	}
L198:
	;
	if v1343 == int32(0) {
		goto L374
	} else {
		goto L375
	}
L199:
	;
	if v1330 == v804+int32(992) {
		v1366 = v1331
		v1368 = v1333
		goto L197
	} else {
		goto L372
	}
L200:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804)), 0, 4))) = int32(8670073)
	F_my_printf_error(m, int32(1064), int32(8519065), int32(0), v804)
	mBase = m.M
	v1327 = m.ExcPending
	if v1327 != 0 {
		goto L4
	} else {
		goto L371
	}
L201:
	;
	v1343 = v859
	v1344 = int32(1)
	v1346 = v804 - int32(-64)
	goto L198
L202:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 0, 2))) = uint16(v822)
	v842 = v835 << (uint(int32(1)) % 32)
	if base.Ui32(v816+v842-int32(2)) <= base.Ui32(v827) {
		goto L204
	} else {
		goto L205
	}
L203:
	;
	v1247 = int32(-2)
	if v963 == v1247 {
		v1254 = v1247
		goto L357
	} else {
		goto L358
	}
L204:
	;
	v848 = v804 - int32(-64)
	if base.Ui32(int32(9999)) < base.Ui32(v835) {
		v1312 = v816
		v1315 = v848
		goto L200
	} else {
		goto L207
	}
L205:
	;
	v903 = v816
	v904 = v818
	v906 = v820
	v907 = v827
	v908 = v835
	goto L206
L206:
	;
	if v822 == int32(3) {
		goto L227
	} else {
		goto L228
	}
L207:
	;
	v851 = int32(10000)
	if base.Ui32(v851) <= base.Ui32(v842) {
		goto L208
	} else {
		goto L209
	}
L208:
	;
	v854 = v851
	goto L210
L209:
	;
	v854 = v842
	goto L210
L210:
	;
	v859 = F___wrap_malloc(m, v854*int32(6)|int32(3))
	mBase = m.M
	v860 = m.ExcPending
	if v860 != 0 {
		goto L4
	} else {
		goto L211
	}
L211:
	;
	if v859 == int32(0) {
		v1312 = v816
		v1315 = v848
		goto L200
	} else {
		goto L212
	}
L212:
	;
	v864 = int32(1)
	v867 = (v827-v816)>>(uint(v864)%32) + v864
	v869 = v867 << (uint(v864) % 32)
	if v869 != 0 {
		goto L213
	} else {
		goto L214
	}
L213:
	;
	base.MemoryCopy(m, v859, v816, v869)
	goto L215
L214:
	;
	goto L215
L215:
	;
	v873 = v859 + v854<<(uint(int32(1))%32)
	v875 = v867 << (uint(int32(2)) % 32)
	if v875 != 0 {
		goto L216
	} else {
		goto L217
	}
L216:
	;
	base.MemoryCopy(m, v873, v818, v875)
	goto L218
L217:
	;
	goto L218
L218:
	;
	if v804+int32(992) != v816 {
		goto L219
	} else {
		goto L220
	}
L219:
	;
	if v816 == int32(0) {
		goto L223
	} else {
		goto L224
	}
L220:
	;
	goto L221
L221:
	;
	if base.Ui32(v854) <= base.Ui32(v867) {
		goto L201
	} else {
		goto L226
	}
L222:
	;
	goto L221
L223:
	;
	F_dlfree(m, v816)
	mBase = m.M
	goto L222
L224:
	;
	v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v883 == int32(0) {
		goto L223
	} else {
		goto L225
	}
L225:
	;
	v887 = F_malloc_usable_size(m, v816)
	mBase = m.M
	v890 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v887))
	goto L223
L226:
	;
	v903 = v859
	v904 = v873
	v906 = v873 + v875 - int32(4)
	v907 = v859 + v867<<(uint(int32(1))%32) - int32(2)
	v908 = v854
	goto L206
L227:
	;
	v1330 = v903
	v1331 = int32(0)
	v1333 = v804 - int32(-64)
	goto L199
L228:
	;
	goto L229
L229:
	;
	v916 = int64(1) << (uint(base.I64_extend_i32_u(v822)) % 64)
	if v916&int64(7871717369) != int64(0) {
		v963 = v832
		goto L233
	} else {
		goto L234
	}
L230:
	;
	goto L203
L231:
	;
	v816 = v903
	v818 = v904
	v820 = v1233
	v822 = v1240
	v827 = v1235 + int32(2)
	v832 = v1238
	v835 = v908
	goto L202
L232:
	;
	v1210 = v906 - v1201<<(uint(int32(2))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1210)), 4, 4))) = v1202
	v1213 = v1210 + int32(4)
	v1216 = v907 - v1201<<(uint(int32(1))%32)
	v1217 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 0, 2))))
	v1218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1203)), 16876768, 1))))
	v1221 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218+int32(16876777))), 0, 1))))
	v1222 = v1217 + v1221
	if base.Ui32(int32(52)) < base.Ui32(v1222) {
		goto L349
	} else {
		goto L350
	}
L233:
	;
	if v916&int64(705241090) != int64(0) {
		goto L230
	} else {
		goto L249
	}
L234:
	;
	v923 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v822+int32(16876240))), 0, 1))))
	if v832 == int32(-2) {
		goto L236
	} else {
		goto L237
	}
L235:
	;
	v945 = v923 + v944
	if base.Ui32(int32(52)) < base.Ui32(v945) {
		v963 = v943
		goto L233
	} else {
		goto L244
	}
L236:
	;
	v928 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 16, 4)))
	v929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 4, 4)))
	v930 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 0, 4)))
	v931 = m.T0[v930].(func(*base.Module, int32, int32) int32)(m, v804+int32(1404), v929)
	mBase = m.M
	v932 = m.ExcPending
	if v932 != 0 {
		goto L4
	} else {
		goto L239
	}
L237:
	;
	v934 = v832
	goto L238
L238:
	;
	if v934 <= int32(0) {
		goto L240
	} else {
		goto L241
	}
L239:
	;
	v934 = v931
	goto L238
L240:
	;
	v937 = int32(0)
	v943 = v937
	v944 = v937
	goto L235
L241:
	;
	goto L242
L242:
	;
	if base.Ui32(int32(261)) < base.Ui32(v934) {
		v943 = v934
		v944 = int32(2)
		goto L235
	} else {
		goto L243
	}
L243:
	;
	v942 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v934)), 16876288, 1))))
	v943 = v934
	v944 = v942
	goto L235
L244:
	;
	v948 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945)), 16876560, 1))))
	if v944 != v948 {
		v963 = v943
		goto L233
	} else {
		goto L245
	}
L245:
	;
	if v945 != int32(51) {
		goto L246
	} else {
		goto L247
	}
L246:
	;
	v952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804)), 1404, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 4, 4))) = v952
	v957 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945)), 16876624, 1))))
	v1233 = v906 + int32(4)
	v1235 = v907
	v1238 = int32(-2)
	v1240 = v957
	goto L231
L247:
	;
	goto L248
L248:
	;
	v958 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 4, 4)))
	v959 = int32(0)
	v1201 = v959
	v1202 = v958
	v1203 = v959
	v1206 = v943
	goto L232
L249:
	;
	v971 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v822+int32(16876688))), 0, 1))))
	v972 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v971)), 16876736, 1))))
	v974 = int32(2)
	v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906+(int32(1)-v972)<<(uint(v974)%32))), 0, 4)))
	switch v971 - v974 {
	case 0:
		goto L272
	case 1:
		goto L271
	case 2:
		goto L270
	case 3:
		goto L269
	case 4:
		goto L268
	case 5:
		goto L267
	case 6:
		goto L266
	case 7:
		goto L265
	case 8:
		goto L264
	case 9:
		goto L263
	case 10:
		goto L262
	case 11:
		goto L261
	case 12:
		goto L260
	case 13:
		goto L259
	case 14:
		goto L258
	case 15:
		goto L257
	case 16:
		goto L256
	case 17:
		goto L255
	case 18:
		goto L254
	case 19:
		goto L253
	case 20:
		goto L252
	case 21:
		goto L251
	case 22:
		goto L250
	default:
		v1201 = v972
		v1202 = v977
		v1203 = v971
		v1206 = v963
		goto L232
	}
L250:
	;
	v1148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 0, 4)))
	v1149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1148)), 4, 4)))
	if v1149 != int32(2) {
		goto L330
	} else {
		goto L331
	}
L251:
	;
	v1145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 0, 4)))
	v1201 = v972
	v1202 = v1145
	v1203 = int32(23)
	v1206 = v963
	goto L232
L252:
	;
	v1137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 0, 4)))
	v1138 = F__Z24fts_ast_create_node_termPvPK16fts_ast_string_t(m, v800, v1137)
	mBase = m.M
	v1139 = m.ExcPending
	if v1139 != 0 {
		goto L4
	} else {
		goto L323
	}
L253:
	;
	v1129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 0, 4)))
	v1130 = F__Z24fts_ast_create_node_termPvPK16fts_ast_string_t(m, v800, v1129)
	mBase = m.M
	v1131 = m.ExcPending
	if v1131 != 0 {
		goto L4
	} else {
		goto L318
	}
L254:
	;
	v1127 = F__Z24fts_ast_create_node_operPv14fts_ast_oper_t(m, v800, int32(4))
	mBase = m.M
	v1128 = m.ExcPending
	if v1128 != 0 {
		goto L4
	} else {
		goto L317
	}
L255:
	;
	v1123 = F__Z24fts_ast_create_node_operPv14fts_ast_oper_t(m, v800, int32(5))
	mBase = m.M
	v1124 = m.ExcPending
	if v1124 != 0 {
		goto L4
	} else {
		goto L316
	}
L256:
	;
	v1119 = F__Z24fts_ast_create_node_operPv14fts_ast_oper_t(m, v800, int32(3))
	mBase = m.M
	v1120 = m.ExcPending
	if v1120 != 0 {
		goto L4
	} else {
		goto L315
	}
L257:
	;
	v1115 = F__Z24fts_ast_create_node_operPv14fts_ast_oper_t(m, v800, int32(2))
	mBase = m.M
	v1116 = m.ExcPending
	if v1116 != 0 {
		goto L4
	} else {
		goto L314
	}
L258:
	;
	v1111 = F__Z24fts_ast_create_node_operPv14fts_ast_oper_t(m, v800, int32(1))
	mBase = m.M
	v1112 = m.ExcPending
	if v1112 != 0 {
		goto L4
	} else {
		goto L313
	}
L259:
	;
	v1102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906-int32(4))), 0, 4)))
	v1103 = F__Z24fts_ast_create_node_listPvP14fts_ast_node_t(m, v800, v1102)
	mBase = m.M
	v1104 = m.ExcPending
	if v1104 != 0 {
		goto L4
	} else {
		goto L311
	}
L260:
	;
	v1081 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906-int32(12))), 0, 4)))
	v1082 = F__Z24fts_ast_create_node_listPvP14fts_ast_node_t(m, v800, v1081)
	mBase = m.M
	v1083 = m.ExcPending
	if v1083 != 0 {
		goto L4
	} else {
		goto L303
	}
L261:
	;
	v1072 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906-int32(4))), 0, 4)))
	v1073 = F__Z24fts_ast_create_node_listPvP14fts_ast_node_t(m, v800, v1072)
	mBase = m.M
	v1074 = m.ExcPending
	if v1074 != 0 {
		goto L4
	} else {
		goto L301
	}
L262:
	;
	v1058 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906-int32(8))), 0, 4)))
	v1059 = F__Z24fts_ast_create_node_listPvP14fts_ast_node_t(m, v800, v1058)
	mBase = m.M
	v1060 = m.ExcPending
	if v1060 != 0 {
		goto L4
	} else {
		goto L298
	}
L263:
	;
	v1045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906-int32(8))), 0, 4)))
	v1046 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 0, 4)))
	v1047 = F__Z20fts_ast_string_to_ulPK16fts_ast_string_ti(m, v1046)
	mBase = m.M
	v1048 = m.ExcPending
	if v1048 != 0 {
		goto L4
	} else {
		goto L292
	}
L264:
	;
	v1039 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906-int32(4))), 0, 4)))
	F__Z25fts_ast_term_set_wildcardP14fts_ast_node_t(m, v1039)
	mBase = m.M
	v1041 = m.ExcPending
	if v1041 != 0 {
		goto L4
	} else {
		goto L291
	}
L265:
	;
	v1035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 0, 4)))
	v1201 = v972
	v1202 = v1035
	v1203 = int32(9)
	v1206 = v963
	goto L232
L266:
	;
	v1033 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 0, 4)))
	v1201 = v972
	v1202 = v1033
	v1203 = int32(8)
	v1206 = v963
	goto L232
L267:
	;
	v1020 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906-int32(12))), 0, 4)))
	v1021 = F__Z24fts_ast_create_node_listPvP14fts_ast_node_t(m, v800, v1020)
	mBase = m.M
	v1022 = m.ExcPending
	if v1022 != 0 {
		goto L4
	} else {
		goto L287
	}
L268:
	;
	v1009 = int32(6)
	v1012 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906-int32(4))), 0, 4)))
	if v1012 == int32(0) {
		goto L283
	} else {
		goto L284
	}
L269:
	;
	v997 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 0, 4)))
	v1000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906-int32(4))), 0, 4)))
	if v1000 == int32(0) {
		goto L278
	} else {
		goto L279
	}
L270:
	;
	v985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 0, 4)))
	v988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906-int32(4))), 0, 4)))
	if v988 == int32(0) {
		goto L273
	} else {
		goto L274
	}
L271:
	;
	v1201 = v972
	v1202 = int32(0)
	v1203 = int32(3)
	v1206 = v963
	goto L232
L272:
	;
	v980 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 4, 4))) = v980
	v1201 = v972
	v1202 = v980
	v1203 = int32(2)
	v1206 = v963
	goto L232
L273:
	;
	v992 = F__Z24fts_ast_create_node_listPvP14fts_ast_node_t(m, v800, v985)
	mBase = m.M
	v993 = m.ExcPending
	if v993 != 0 {
		goto L4
	} else {
		goto L276
	}
L274:
	;
	goto L275
L275:
	;
	F__Z16fts_ast_add_nodeP14fts_ast_node_tS0_(m, v988, v985)
	mBase = m.M
	v995 = m.ExcPending
	if v995 != 0 {
		goto L4
	} else {
		goto L277
	}
L276:
	;
	v1201 = v972
	v1202 = v992
	v1203 = int32(4)
	v1206 = v963
	goto L232
L277:
	;
	v1201 = v972
	v1202 = v988
	v1203 = int32(4)
	v1206 = v963
	goto L232
L278:
	;
	v1004 = F__Z24fts_ast_create_node_listPvP14fts_ast_node_t(m, v800, v997)
	mBase = m.M
	v1005 = m.ExcPending
	if v1005 != 0 {
		goto L4
	} else {
		goto L281
	}
L279:
	;
	goto L280
L280:
	;
	F__Z16fts_ast_add_nodeP14fts_ast_node_tS0_(m, v1000, v997)
	mBase = m.M
	v1007 = m.ExcPending
	if v1007 != 0 {
		goto L4
	} else {
		goto L282
	}
L281:
	;
	v1201 = v972
	v1202 = v1004
	v1203 = int32(5)
	v1206 = v963
	goto L232
L282:
	;
	v1201 = v972
	v1202 = v1000
	v1203 = int32(5)
	v1206 = v963
	goto L232
L283:
	;
	v1201 = v972
	v1202 = int32(0)
	v1203 = v1009
	v1206 = v963
	goto L232
L284:
	;
	goto L285
L285:
	;
	v1016 = F__Z31fts_ast_create_node_subexp_listPvP14fts_ast_node_t(m, v800, v1012)
	mBase = m.M
	v1017 = m.ExcPending
	if v1017 != 0 {
		goto L4
	} else {
		goto L286
	}
L286:
	;
	v1201 = v972
	v1202 = v1016
	v1203 = v1009
	v1206 = v963
	goto L232
L287:
	;
	v1023 = int32(7)
	v1026 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906-int32(4))), 0, 4)))
	if v1026 == int32(0) {
		v1201 = v972
		v1202 = v1021
		v1203 = v1023
		v1206 = v963
		goto L232
	} else {
		goto L288
	}
L288:
	;
	v1029 = F__Z31fts_ast_create_node_subexp_listPvP14fts_ast_node_t(m, v800, v1026)
	mBase = m.M
	v1030 = m.ExcPending
	if v1030 != 0 {
		goto L4
	} else {
		goto L289
	}
L289:
	;
	F__Z16fts_ast_add_nodeP14fts_ast_node_tS0_(m, v1021, v1029)
	mBase = m.M
	v1032 = m.ExcPending
	if v1032 != 0 {
		goto L4
	} else {
		goto L290
	}
L290:
	;
	v1201 = v972
	v1202 = v1021
	v1203 = v1023
	v1206 = v963
	goto L232
L291:
	;
	v1201 = v972
	v1202 = v977
	v1203 = int32(10)
	v1206 = v963
	goto L232
L292:
	;
	F__Z25fts_ast_text_set_distanceP14fts_ast_node_tm(m, v1045, v1047)
	mBase = m.M
	v1050 = m.ExcPending
	if v1050 != 0 {
		goto L4
	} else {
		goto L293
	}
L293:
	;
	v1051 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 0, 4)))
	if v1051 != 0 {
		goto L295
	} else {
		goto L296
	}
L294:
	;
	v1201 = v972
	v1202 = v977
	v1203 = int32(11)
	v1206 = v963
	goto L232
L295:
	;
	v1052 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1051)), 0, 4)))
	F___wrap_free(m, v1052)
	mBase = m.M
	F___wrap_free(m, v1051)
	mBase = m.M
	goto L297
L296:
	;
	goto L297
L297:
	;
	goto L294
L298:
	;
	v1062 = v906 - int32(4)
	v1063 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 0, 4)))
	F__Z16fts_ast_add_nodeP14fts_ast_node_tS0_(m, v1059, v1063)
	mBase = m.M
	v1065 = m.ExcPending
	if v1065 != 0 {
		goto L4
	} else {
		goto L299
	}
L299:
	;
	v1066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 0, 4)))
	F__Z25fts_ast_term_set_wildcardP14fts_ast_node_t(m, v1066)
	mBase = m.M
	v1068 = m.ExcPending
	if v1068 != 0 {
		goto L4
	} else {
		goto L300
	}
L300:
	;
	v1201 = v972
	v1202 = v1059
	v1203 = int32(12)
	v1206 = v963
	goto L232
L301:
	;
	v1075 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 0, 4)))
	F__Z16fts_ast_add_nodeP14fts_ast_node_tS0_(m, v1073, v1075)
	mBase = m.M
	v1077 = m.ExcPending
	if v1077 != 0 {
		goto L4
	} else {
		goto L302
	}
L302:
	;
	v1201 = v972
	v1202 = v1073
	v1203 = int32(13)
	v1206 = v963
	goto L232
L303:
	;
	v1085 = v906 - int32(8)
	v1086 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1085)), 0, 4)))
	F__Z16fts_ast_add_nodeP14fts_ast_node_tS0_(m, v1082, v1086)
	mBase = m.M
	v1088 = m.ExcPending
	if v1088 != 0 {
		goto L4
	} else {
		goto L304
	}
L304:
	;
	v1089 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1085)), 0, 4)))
	v1090 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 0, 4)))
	v1091 = F__Z20fts_ast_string_to_ulPK16fts_ast_string_ti(m, v1090)
	mBase = m.M
	v1092 = m.ExcPending
	if v1092 != 0 {
		goto L4
	} else {
		goto L305
	}
L305:
	;
	F__Z25fts_ast_text_set_distanceP14fts_ast_node_tm(m, v1089, v1091)
	mBase = m.M
	v1094 = m.ExcPending
	if v1094 != 0 {
		goto L4
	} else {
		goto L306
	}
L306:
	;
	v1095 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 0, 4)))
	if v1095 != 0 {
		goto L308
	} else {
		goto L309
	}
L307:
	;
	v1201 = v972
	v1202 = v1082
	v1203 = int32(14)
	v1206 = v963
	goto L232
L308:
	;
	v1096 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1095)), 0, 4)))
	F___wrap_free(m, v1096)
	mBase = m.M
	F___wrap_free(m, v1095)
	mBase = m.M
	goto L310
L309:
	;
	goto L310
L310:
	;
	goto L307
L311:
	;
	v1105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 0, 4)))
	F__Z16fts_ast_add_nodeP14fts_ast_node_tS0_(m, v1103, v1105)
	mBase = m.M
	v1107 = m.ExcPending
	if v1107 != 0 {
		goto L4
	} else {
		goto L312
	}
L312:
	;
	v1201 = v972
	v1202 = v1103
	v1203 = int32(15)
	v1206 = v963
	goto L232
L313:
	;
	v1201 = v972
	v1202 = v1111
	v1203 = int32(16)
	v1206 = v963
	goto L232
L314:
	;
	v1201 = v972
	v1202 = v1115
	v1203 = int32(17)
	v1206 = v963
	goto L232
L315:
	;
	v1201 = v972
	v1202 = v1119
	v1203 = int32(18)
	v1206 = v963
	goto L232
L316:
	;
	v1201 = v972
	v1202 = v1123
	v1203 = int32(19)
	v1206 = v963
	goto L232
L317:
	;
	v1201 = v972
	v1202 = v1127
	v1203 = int32(20)
	v1206 = v963
	goto L232
L318:
	;
	v1132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 0, 4)))
	if v1132 != 0 {
		goto L320
	} else {
		goto L321
	}
L319:
	;
	v1201 = v972
	v1202 = v1130
	v1203 = int32(21)
	v1206 = v963
	goto L232
L320:
	;
	v1133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1132)), 0, 4)))
	F___wrap_free(m, v1133)
	mBase = m.M
	F___wrap_free(m, v1132)
	mBase = m.M
	goto L322
L321:
	;
	goto L322
L322:
	;
	goto L319
L323:
	;
	v1140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 0, 4)))
	if v1140 != 0 {
		goto L325
	} else {
		goto L326
	}
L324:
	;
	v1201 = v972
	v1202 = v1138
	v1203 = int32(22)
	v1206 = v963
	goto L232
L325:
	;
	v1141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 0, 4)))
	F___wrap_free(m, v1141)
	mBase = m.M
	F___wrap_free(m, v1140)
	mBase = m.M
	goto L327
L326:
	;
	goto L327
L327:
	;
	goto L324
L328:
	;
	v1196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 0, 4)))
	if v1196 != 0 {
		goto L346
	} else {
		goto L347
	}
L329:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8576574), int32(8701920), int32(67))
	mBase = m.M
	v1195 = m.ExcPending
	if v1195 != 0 {
		goto L4
	} else {
		goto L344
	}
L330:
	;
	v1154 = F___wrap_calloc(m, int32(1), int32(56))
	mBase = m.M
	v1155 = m.ExcPending
	if v1155 != 0 {
		goto L4
	} else {
		goto L333
	}
L331:
	;
	v1187 = int32(0)
	goto L332
L332:
	;
	goto L328
L333:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154)), 0, 4))) = int32(3)
	v1158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1148)), 0, 4)))
	v1160 = F___wrap_malloc(m, int32(8))
	mBase = m.M
	v1161 = m.ExcPending
	if v1161 != 0 {
		goto L4
	} else {
		goto L334
	}
L334:
	;
	v1164 = F___wrap_malloc(m, v1149-int32(1))
	mBase = m.M
	v1165 = m.ExcPending
	if v1165 != 0 {
		goto L4
	} else {
		goto L335
	}
L335:
	;
	v1167 = v1149 - int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 4, 4))) = v1167
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 0, 4))) = v1164
	if v1167 != 0 {
		goto L336
	} else {
		goto L337
	}
L336:
	;
	base.MemoryCopy(m, v1164, v1158+int32(1), v1167)
	goto L338
L337:
	;
	goto L338
L338:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154)), 8, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154)), 4, 4))) = v1160
	v1177 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167+v1164)), 0, 1))) = uint8(v1177)
	v1179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 12, 4)))
	v1180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 8, 4)))
	if v1180 == v1177 {
		goto L340
	} else {
		goto L341
	}
L339:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 12, 4))) = v1154
	v1187 = v1154
	goto L332
L340:
	;
	if v1179 != 0 {
		goto L329
	} else {
		goto L343
	}
L341:
	;
	goto L342
L342:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1179)), 36, 4))) = v1154
	goto L339
L343:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 8, 4))) = v1154
	goto L339
L344:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L345:
	;
	v1201 = v972
	v1202 = v1187
	v1203 = int32(24)
	v1206 = v963
	goto L232
L346:
	;
	v1197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1196)), 0, 4)))
	F___wrap_free(m, v1197)
	mBase = m.M
	F___wrap_free(m, v1196)
	mBase = m.M
	goto L348
L347:
	;
	goto L348
L348:
	;
	goto L345
L349:
	;
	v1230 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218+int32(16876785))), 0, 1))))
	v1233 = v1213
	v1235 = v1216
	v1238 = v1206
	v1240 = v1230
	goto L231
L350:
	;
	v1225 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1222)), 16876560, 1))))
	if v1217 != v1225 {
		goto L349
	} else {
		goto L351
	}
L351:
	;
	v1227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1222)), 16876624, 1))))
	v1233 = v1213
	v1235 = v1216
	v1238 = v1206
	v1240 = v1227
	goto L231
L352:
	;
	v1300 = int32(1)
	if base.Ui32(int32(2)) < base.Ui32(v963-int32(259)) {
		v1330 = v903
		v1331 = v1300
		v1333 = v1298
		goto L199
	} else {
		goto L366
	}
L353:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804)), 32, 4))) = v804 - int32(-64)
	F_my_printf_error(m, int32(1064), int32(8519065), int32(0), v804+int32(32))
	mBase = m.M
	v1295 = m.ExcPending
	if v1295 != 0 {
		goto L4
	} else {
		goto L365
	}
L354:
	;
	v1275 = F__ZL14yysyntax_errorPmPPcPsi(m, v804+int32(60), v1257, v907, v1254)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804)), 48, 4))) = v1257
	F_my_printf_error(m, int32(1064), int32(8519065), int32(0), v804+int32(48))
	mBase = m.M
	v1283 = m.ExcPending
	if v1283 != 0 {
		goto L4
	} else {
		goto L363
	}
L355:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804)), 16, 4))) = int32(8520520)
	F_my_printf_error(m, int32(1064), int32(8519065), int32(0), v804+int32(16))
	mBase = m.M
	v1270 = m.ExcPending
	if v1270 != 0 {
		goto L4
	} else {
		goto L362
	}
L356:
	;
	v1256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804)), 60, 4)))
	v1257 = F___wrap_malloc(m, v1256)
	mBase = m.M
	v1258 = m.ExcPending
	if v1258 != 0 {
		goto L4
	} else {
		goto L360
	}
L357:
	;
	v1255 = F__ZL14yysyntax_errorPmPPcPsi(m, v804+int32(60), v804-int32(-64), v907, v1254)
	mBase = m.M
	switch v1255 {
	case 0:
		goto L353
	case 1:
		goto L356
	default:
		goto L355
	}
L358:
	;
	if base.Ui32(int32(261)) < base.Ui32(v963) {
		v1254 = int32(2)
		goto L357
	} else {
		goto L359
	}
L359:
	;
	v1253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963)), 16876288, 1))))
	v1254 = v1253
	goto L357
L360:
	;
	if v1257 != 0 {
		goto L354
	} else {
		goto L361
	}
L361:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804)), 60, 4))) = int32(128)
	goto L355
L362:
	;
	v1312 = v903
	v1315 = v804 - int32(-64)
	goto L200
L363:
	;
	if v1275 == int32(2) {
		v1312 = v903
		v1315 = v1257
		goto L200
	} else {
		goto L364
	}
L364:
	;
	v1298 = v1257
	goto L352
L365:
	;
	v1298 = v804 - int32(-64)
	goto L352
L366:
	;
	v1305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804)), 1404, 4)))
	if v1305 != 0 {
		goto L368
	} else {
		goto L369
	}
L367:
	;
	v1330 = v903
	v1331 = v1300
	v1333 = v1298
	goto L199
L368:
	;
	v1306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1305)), 0, 4)))
	F___wrap_free(m, v1306)
	mBase = m.M
	F___wrap_free(m, v1305)
	mBase = m.M
	goto L370
L369:
	;
	goto L370
L370:
	;
	goto L367
L371:
	;
	v1330 = v1312
	v1331 = int32(2)
	v1333 = v1315
	goto L199
L372:
	;
	v1343 = v1330
	v1344 = v1331
	v1346 = v1333
	goto L198
L373:
	;
	v1366 = v1344
	v1368 = v1346
	goto L197
L374:
	;
	F_dlfree(m, v1343)
	mBase = m.M
	goto L373
L375:
	;
	v1355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1355 == int32(0) {
		goto L374
	} else {
		goto L376
	}
L376:
	;
	v1359 = F_malloc_usable_size(m, v1343)
	mBase = m.M
	v1362 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1359))
	goto L374
L377:
	;
	if v1368 == int32(0) {
		goto L381
	} else {
		goto L382
	}
L378:
	;
	goto L379
L379:
	;
	m.G0 = v804 + int32(1408)
	v1392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 248, 4)))
	v1393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1392)), 4, 4)))
	v1394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1392)), 0, 4)))
	if v1394 == int32(12572) {
		goto L385
	} else {
		goto L386
	}
L380:
	;
	goto L379
L381:
	;
	F_dlfree(m, v1368)
	mBase = m.M
	goto L380
L382:
	;
	v1380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1380 == int32(0) {
		goto L381
	} else {
		goto L383
	}
L383:
	;
	v1384 = F_malloc_usable_size(m, v1368)
	mBase = m.M
	v1387 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1384))
	goto L381
L384:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 248, 4))) = int32(0)
	v1625 = v1366
	goto L97
L385:
	;
	v1397 = int32(0)
	v1400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 20, 4)))
	if v1400 == v1397 {
		v1488 = v1397
		goto L389
	} else {
		goto L390
	}
L386:
	;
	goto L387
L387:
	;
	v1508 = int32(0)
	v1511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 20, 4)))
	if v1511 == v1508 {
		v1599 = v1508
		goto L417
	} else {
		goto L418
	}
L388:
	;
	if v1392 == int32(0) {
		goto L413
	} else {
		goto L414
	}
L389:
	;
	F___wrap_free(m, v1488)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 20, 4))) = int32(0)
	v1493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 60, 4)))
	F___wrap_free(m, v1493)
	mBase = m.M
	F___wrap_free(m, v1393)
	mBase = m.M
	goto L388
L390:
	;
	v1403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 12, 4)))
	v1406 = v1400 + v1403<<(uint(int32(2))%32)
	v1407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1406)), 0, 4)))
	if v1407 == int32(0) {
		v1488 = v1400
		goto L389
	} else {
		goto L391
	}
L391:
	;
	v1411 = v1407
	v1413 = v1406
	goto L392
L392:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1413)), 0, 4))) = int32(0)
	v1416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1411)), 20, 4)))
	if v1416 != 0 {
		goto L394
	} else {
		goto L395
	}
L393:
	;
	v1488 = v1479
	goto L389
L394:
	;
	v1417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1411)), 4, 4)))
	F___wrap_free(m, v1417)
	mBase = m.M
	goto L396
L395:
	;
	goto L396
L396:
	;
	F___wrap_free(m, v1411)
	mBase = m.M
	v1420 = int32(0)
	v1421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 20, 4)))
	v1422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1421+v1422<<(uint(int32(2))%32))), 0, 4))) = v1420
	v1428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 20, 4)))
	if v1428 == v1420 {
		v1488 = v1420
		goto L389
	} else {
		goto L397
	}
L397:
	;
	v1431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 12, 4)))
	v1434 = v1428 + v1431<<(uint(int32(2))%32)
	v1435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1434)), 0, 4)))
	if v1435 != 0 {
		goto L398
	} else {
		goto L399
	}
L398:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1434)), 0, 4))) = int32(0)
	v1438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1435)), 20, 4)))
	if v1438 != 0 {
		goto L401
	} else {
		goto L402
	}
L399:
	;
	v1479 = v1428
	goto L400
L400:
	;
	v1481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 12, 4)))
	v1484 = v1479 + v1481<<(uint(int32(2))%32)
	v1485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1484)), 0, 4)))
	if v1485 != 0 {
		v1411 = v1485
		v1413 = v1484
		goto L392
	} else {
		goto L411
	}
L401:
	;
	v1439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1435)), 4, 4)))
	F___wrap_free(m, v1439)
	mBase = m.M
	goto L403
L402:
	;
	goto L403
L403:
	;
	F___wrap_free(m, v1435)
	mBase = m.M
	v1442 = int32(0)
	v1443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 20, 4)))
	v1444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1443+v1444<<(uint(int32(2))%32))), 0, 4))) = v1442
	v1451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 12, 4)))
	if v1451 != 0 {
		goto L404
	} else {
		goto L405
	}
L404:
	;
	v1453 = v1451 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 12, 4))) = v1453
	v1455 = v1453
	goto L406
L405:
	;
	v1455 = v1442
	goto L406
L406:
	;
	v1456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 20, 4)))
	if v1456 == int32(0) {
		v1488 = v1442
		goto L389
	} else {
		goto L407
	}
L407:
	;
	v1461 = v1456 + v1455<<(uint(int32(2))%32)
	v1462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1461)), 0, 4)))
	if v1462 != 0 {
		goto L408
	} else {
		goto L409
	}
L408:
	;
	v1463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1462)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 28, 4))) = v1463
	v1465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1461)), 0, 4)))
	v1466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1465)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 80, 4))) = v1466
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 36, 4))) = v1466
	v1469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1461)), 0, 4)))
	v1470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1469)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 4, 4))) = v1470
	v1472 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 48, 4))) = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 24, 1))) = uint8(v1472)
	goto L410
L409:
	;
	goto L410
L410:
	;
	v1479 = v1456
	goto L400
L411:
	;
	goto L393
L412:
	;
	goto L384
L413:
	;
	F_dlfree(m, v1392)
	mBase = m.M
	goto L412
L414:
	;
	v1499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1499 == int32(0) {
		goto L413
	} else {
		goto L415
	}
L415:
	;
	v1503 = F_malloc_usable_size(m, v1392)
	mBase = m.M
	v1506 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1503))
	goto L413
L416:
	;
	if v1392 == int32(0) {
		goto L441
	} else {
		goto L442
	}
L417:
	;
	F___wrap_free(m, v1599)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 20, 4))) = int32(0)
	v1604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 60, 4)))
	F___wrap_free(m, v1604)
	mBase = m.M
	F___wrap_free(m, v1393)
	mBase = m.M
	goto L416
L418:
	;
	v1514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 12, 4)))
	v1517 = v1511 + v1514<<(uint(int32(2))%32)
	v1518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1517)), 0, 4)))
	if v1518 == int32(0) {
		v1599 = v1511
		goto L417
	} else {
		goto L419
	}
L419:
	;
	v1522 = v1518
	v1524 = v1517
	goto L420
L420:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1524)), 0, 4))) = int32(0)
	v1527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1522)), 20, 4)))
	if v1527 != 0 {
		goto L422
	} else {
		goto L423
	}
L421:
	;
	v1599 = v1590
	goto L417
L422:
	;
	v1528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1522)), 4, 4)))
	F___wrap_free(m, v1528)
	mBase = m.M
	goto L424
L423:
	;
	goto L424
L424:
	;
	F___wrap_free(m, v1522)
	mBase = m.M
	v1531 = int32(0)
	v1532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 20, 4)))
	v1533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1532+v1533<<(uint(int32(2))%32))), 0, 4))) = v1531
	v1539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 20, 4)))
	if v1539 == v1531 {
		v1599 = v1531
		goto L417
	} else {
		goto L425
	}
L425:
	;
	v1542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 12, 4)))
	v1545 = v1539 + v1542<<(uint(int32(2))%32)
	v1546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1545)), 0, 4)))
	if v1546 != 0 {
		goto L426
	} else {
		goto L427
	}
L426:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1545)), 0, 4))) = int32(0)
	v1549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1546)), 20, 4)))
	if v1549 != 0 {
		goto L429
	} else {
		goto L430
	}
L427:
	;
	v1590 = v1539
	goto L428
L428:
	;
	v1592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 12, 4)))
	v1595 = v1590 + v1592<<(uint(int32(2))%32)
	v1596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1595)), 0, 4)))
	if v1596 != 0 {
		v1522 = v1596
		v1524 = v1595
		goto L420
	} else {
		goto L439
	}
L429:
	;
	v1550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1546)), 4, 4)))
	F___wrap_free(m, v1550)
	mBase = m.M
	goto L431
L430:
	;
	goto L431
L431:
	;
	F___wrap_free(m, v1546)
	mBase = m.M
	v1553 = int32(0)
	v1554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 20, 4)))
	v1555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1554+v1555<<(uint(int32(2))%32))), 0, 4))) = v1553
	v1562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 12, 4)))
	if v1562 != 0 {
		goto L432
	} else {
		goto L433
	}
L432:
	;
	v1564 = v1562 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 12, 4))) = v1564
	v1566 = v1564
	goto L434
L433:
	;
	v1566 = v1553
	goto L434
L434:
	;
	v1567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 20, 4)))
	if v1567 == int32(0) {
		v1599 = v1553
		goto L417
	} else {
		goto L435
	}
L435:
	;
	v1572 = v1567 + v1566<<(uint(int32(2))%32)
	v1573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1572)), 0, 4)))
	if v1573 != 0 {
		goto L436
	} else {
		goto L437
	}
L436:
	;
	v1574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 28, 4))) = v1574
	v1576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1572)), 0, 4)))
	v1577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1576)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 80, 4))) = v1577
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 36, 4))) = v1577
	v1580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1572)), 0, 4)))
	v1581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1580)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 4, 4))) = v1581
	v1583 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1577)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 48, 4))) = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 24, 1))) = uint8(v1583)
	goto L438
L437:
	;
	goto L438
L438:
	;
	v1590 = v1567
	goto L428
L439:
	;
	goto L421
L440:
	;
	goto L384
L441:
	;
	F_dlfree(m, v1392)
	mBase = m.M
	goto L440
L442:
	;
	v1610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1610 == int32(0) {
		goto L441
	} else {
		goto L443
	}
L443:
	;
	v1614 = F_malloc_usable_size(m, v1392)
	mBase = m.M
	v1617 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1614))
	goto L441
L444:
	;
	if v1760 != 0 {
		goto L479
	} else {
		goto L480
	}
L445:
	;
	v1648 = v175 + int32(232)
	v1649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1648)), 8, 4)))
	if v1649 != 0 {
		goto L448
	} else {
		goto L449
	}
L446:
	;
	goto L447
L447:
	;
	v1754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 236, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 120, 4))) = v1754
	v1760 = v1754
	goto L444
L448:
	;
	v1652 = v1649
	goto L451
L449:
	;
	goto L450
L450:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1648)), 12, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1648)), 4, 8))) = int64(0)
	v1753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 236, 4)))
	v1760 = v1753
	goto L444
L451:
	;
	v1676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1652)), 36, 4)))
	v1677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1652)), 0, 4)))
	switch v1677 - int32(2) {
	case 0:
		goto L455
	case 1:
		goto L456
	default:
		goto L453
	}
L452:
	;
	goto L450
L453:
	;
	if v1652 == int32(0) {
		goto L468
	} else {
		goto L469
	}
L454:
	;
	v1685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1684)), 0, 4)))
	if v1685 == int32(0) {
		goto L460
	} else {
		goto L461
	}
L455:
	;
	v1681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1652)), 12, 4)))
	if v1681 == int32(0) {
		goto L453
	} else {
		goto L458
	}
L456:
	;
	v1680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1652)), 4, 4)))
	if v1680 != 0 {
		v1684 = v1680
		goto L454
	} else {
		goto L457
	}
L457:
	;
	goto L453
L458:
	;
	v1684 = v1681
	goto L454
L459:
	;
	if v1684 == int32(0) {
		goto L464
	} else {
		goto L465
	}
L460:
	;
	F_dlfree(m, v1685)
	mBase = m.M
	goto L459
L461:
	;
	v1689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1689 == int32(0) {
		goto L460
	} else {
		goto L462
	}
L462:
	;
	v1693 = F_malloc_usable_size(m, v1685)
	mBase = m.M
	v1696 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1693))
	goto L460
L463:
	;
	goto L453
L464:
	;
	F_dlfree(m, v1684)
	mBase = m.M
	goto L463
L465:
	;
	v1701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1701 == int32(0) {
		goto L464
	} else {
		goto L466
	}
L466:
	;
	v1705 = F_malloc_usable_size(m, v1684)
	mBase = m.M
	v1708 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1705))
	goto L464
L467:
	;
	if v1676 != 0 {
		v1652 = v1676
		goto L451
	} else {
		goto L471
	}
L468:
	;
	F_dlfree(m, v1652)
	mBase = m.M
	goto L467
L469:
	;
	v1714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1714 == int32(0) {
		goto L468
	} else {
		goto L470
	}
L470:
	;
	v1718 = F_malloc_usable_size(m, v1652)
	mBase = m.M
	v1721 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1718))
	goto L468
L471:
	;
	goto L452
L472:
	;
	v4026 = v3999
	v4027 = int32(12)
	v4033 = v4006
	v4041 = v4014
	v4049 = v4022
	goto L65
L473:
	;
	if v3972 == int32(0) {
		goto L952
	} else {
		goto L953
	}
L474:
	;
	v3924 = F__Z18trx_is_interruptedPK5trx_t(m, v57)
	mBase = m.M
	v3925 = m.ExcPending
	if v3925 != 0 {
		goto L4
	} else {
		goto L938
	}
L475:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = v3875
	v3897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 212, 4)))
	v3898 = l0
	v3899 = v3897
	v3905 = v175
	v3913 = v29
	v3921 = v188
	goto L474
L476:
	;
	if v2875 == int32(0) {
		goto L935
	} else {
		goto L936
	}
L477:
	;
	v3499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 136, 4)))
	v3500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3499)), 8, 4)))
	if v3500 != 0 {
		goto L863
	} else {
		goto L864
	}
L478:
	;
	v3497 = F___wrap_calloc(m, int32(1), int32(12))
	mBase = m.M
	v3498 = m.ExcPending
	if v3498 != 0 {
		goto L4
	} else {
		goto L859
	}
L479:
	;
	v1782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 120, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1782)), 44, 4))) = v57
	if v241 != 0 {
		goto L482
	} else {
		goto L483
	}
L480:
	;
	goto L481
L481:
	;
	v3491 = F___wrap_calloc(m, int32(1), int32(12))
	mBase = m.M
	v3492 = m.ExcPending
	if v3492 != 0 {
		goto L4
	} else {
		goto L858
	}
L482:
	;
	v1801 = F__Z13fts_ast_visit14fts_ast_oper_tP14fts_ast_node_tPF7dberr_tS_S1_PvES3_Pb(m, int32(0), v1782, int32(12574), v175+int32(16), v175+int32(15))
	mBase = m.M
	v1802 = m.ExcPending
	if v1802 != 0 {
		goto L4
	} else {
		goto L487
	}
L483:
	;
	v1784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 120, 4)))
	v1785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1784)), 24, 4)))
	if v1785 == int32(0) {
		goto L482
	} else {
		goto L484
	}
L484:
	;
	v1788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1785)), 0, 4)))
	if v1788 != int32(2) {
		goto L482
	} else {
		goto L485
	}
L485:
	;
	v1791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1785)), 32, 4)))
	if v1791 != 0 {
		goto L482
	} else {
		goto L486
	}
L486:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 156, 4))) = int32(64)
	goto L482
L487:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 212, 4))) = v1801
	switch v1801 {
	case 0:
		goto L488
	default:
		v3898 = l0
		v3899 = v1801
		v3905 = v175
		v3913 = v29
		v3921 = v188
		goto L474
	case 12:
		v3961 = l0
		v3968 = v175
		v3972 = v394
		v3976 = v29
		v3984 = v188
		goto L473
	}
L488:
	;
	if v241 != 0 {
		goto L490
	} else {
		goto L491
	}
L489:
	;
	v2851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 212, 4)))
	if v2851 != 0 {
		v3898 = l0
		v3899 = v2851
		v3905 = v175
		v3913 = v29
		v3921 = v188
		goto L474
	} else {
		goto L693
	}
L490:
	;
	v1805 = m.G0
	v1807 = v1805 + int32(-64)
	m.G0 = v1807
	v1810 = v175 + int32(16)
	v1811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 120, 4)))
	v1812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1811)), 8, 4)))
	if v1812 != 0 {
		goto L493
	} else {
		goto L494
	}
L491:
	;
	v2590 = int32(1)
	goto L492
L492:
	;
	if v2590 == int32(0) {
		goto L489
	} else {
		goto L644
	}
L493:
	;
	v1814 = v1805 + int32(-36)
	v1815 = int32(0)
	v1818 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v1815, int32(32), v1815)
	mBase = m.M
	v1819 = m.ExcPending
	if v1819 != 0 {
		goto L4
	} else {
		goto L496
	}
L494:
	;
	v2536 = int32(0)
	goto L495
L495:
	;
	m.G0 = v1807 - int32(-64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 212, 4))) = v2536
	v2590 = base.B2i32(v2536 == int32(0))
	goto L492
L496:
	;
	if v1818 != 0 {
		goto L497
	} else {
		goto L498
	}
L497:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1818)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1818)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1818)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1818)), 8, 4))) = v1818
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1818)), 4, 4))) = v1818
	goto L499
L498:
	;
	goto L499
L499:
	;
	v1828 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1814)), 32, 4))) = v1828
	v1830, v1830__h = 0x0, 0x0
	v1831 = int32(16)
	base.Simd_p_v128_store(m, v1814, v1831, v1830, v1830__h)
	base.Simd_p_v128_store(m, v1814, v1828, v1830, v1830__h)
	v1836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1818)), 8, 4)))
	v1839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1836+int32(24))), 0, 4)))
	v1842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1836+int32(36))), 0, 4)))
	v1844 = v1842 + v1831
	if base.Ui32(v1839) < base.Ui32(v1844) {
		goto L501
	} else {
		goto L502
	}
L500:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1867)), 4, 4))) = int32(12399)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1867)), 12, 4))) = v1818
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1867)), 8, 4))) = int32(12400)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1867)), 0, 4))) = int32(12401)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1814)), 20, 4))) = v1867
	v1876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 16, 4)))
	v1877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1876)), 340, 4)))
	v1878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1877)), 8, 4)))
	v1879 = F___pthread_mutex_lock(m, v1878)
	mBase = m.M
	v1880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 16, 4)))
	v1881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1880)), 340, 4)))
	v1882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1881)), 8, 4)))
	v1883 = int32(0)
	v1886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1882)), 116, 4)))
	v1889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1886+int32(8))), 0, 4)))
	if v1889 == v1883 {
		v1906 = v1883
		goto L507
	} else {
		goto L508
	}
L501:
	;
	v1848 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v1818, int32(16))
	mBase = m.M
	v1849 = m.ExcPending
	if v1849 != 0 {
		goto L4
	} else {
		goto L504
	}
L502:
	;
	v1857 = v1836
	v1858 = v1844
	v1859 = v1842
	goto L503
L503:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1857+int32(36))), 0, 4))) = v1858
	v1867 = v1857 + v1859
	goto L500
L504:
	;
	if v1848 == int32(0) {
		v1867 = int32(0)
		goto L500
	} else {
		goto L505
	}
L505:
	;
	v1854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1848+int32(36))), 0, 4)))
	v1857 = v1848
	v1858 = v1854 + int32(16)
	v1859 = v1854
	goto L503
L506:
	;
	v1909 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 16, 4)))
	v1910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1909)), 340, 4)))
	v1911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1910)), 8, 4)))
	v1912 = F___pthread_mutex_unlock(m, v1911)
	mBase = m.M
	if v1906 != 0 {
		goto L518
	} else {
		goto L519
	}
L507:
	;
	goto L506
L508:
	;
	v1892 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1886)), 16, 4)))
	v1893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1886)), 4, 4)))
	v1894 = v1893
	v1897 = v1889
	goto L509
L509:
	;
	v1899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1894)), 0, 4)))
	if v142 != v1899 {
		goto L511
	} else {
		goto L512
	}
L510:
	;
	v1906 = v1894
	goto L507
L511:
	;
	v1903 = v1897 - int32(1)
	if v1903 != 0 {
		v1894 = v1894 + v1892
		v1897 = v1903
		goto L509
	} else {
		goto L514
	}
L512:
	;
	goto L513
L513:
	;
	goto L510
L514:
	;
	v1906 = v1883
	goto L507
L515:
	;
	v2465 = v1805 + int32(-36)
	v2466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2465)), 20, 4)))
	v2467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2466)), 12, 4)))
	v2468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2465)), 16, 4)))
	if v2468 != 0 {
		goto L633
	} else {
		goto L634
	}
L516:
	;
	v2323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1807)), 44, 4)))
	v2327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2323)), 0, 4)))
	v2328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2323)), 4, 4)))
	v2330 = int32(0)
	v2331 = v2328
	goto L601
L517:
	;
	F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE20__throw_out_of_rangeB8ne200100Ev(m)
	mBase = m.M
	v2296 = m.ExcPending
	if v2296 != 0 {
		goto L4
	} else {
		goto L599
	}
L518:
	;
	v1914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1906)), 20, 4)))
	v1915 = F__Z18rbt_create_arg_cmpmPFiPKvS0_S0_EPv(m, int32(16), v1914)
	mBase = m.M
	v1916 = m.ExcPending
	if v1916 != 0 {
		goto L4
	} else {
		goto L521
	}
L519:
	;
	goto L520
L520:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8649623), int32(8704731), int32(4184))
	mBase = m.M
	v2294 = m.ExcPending
	if v2294 != 0 {
		goto L4
	} else {
		goto L598
	}
L521:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1807)), 44, 4))) = v1915
	v1918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1906)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1807)), 52, 4))) = v1918
	v1920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1906)), 0, 4)))
	v1921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1920)), 44, 4)))
	v1922 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 96, 4))) = v1922 + int32(68)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1807)), 56, 4))) = v1921
	v1927 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 120, 4)))
	v1931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 0, 4)))
	v1932 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 4, 4)))
	v1934 = int32(0)
	v1935 = v1932
	goto L523
L522:
	;
	if v1934 != 0 {
		goto L526
	} else {
		goto L527
	}
L523:
	;
	v1938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1935)), 4, 4)))
	if v1938 != v1931 {
		v1934 = v1938
		v1935 = v1938
		goto L523
	} else {
		goto L525
	}
L524:
	;
	goto L522
L525:
	;
	goto L524
L526:
	;
	v1942 = v1934
	goto L529
L527:
	;
	goto L528
L528:
	;
	v2048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 116, 4)))
	v2049 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2048)), 4, 4)))
	v2050 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2048)), 0, 4)))
	if v2049 == v2050 {
		goto L516
	} else {
		goto L553
	}
L529:
	;
	v1966 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1807)), 44, 4)))
	v1967 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1966)), 8, 4)))
	v1969 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1942)), 16, 8)))
	v1974 = F__Z23fts_doc_fetch_by_doc_idP13fts_get_doc_tyP12dict_index_tmPFmPvS3_ES3_(m, int32(0), v1969, v142, int32(1), int32(12580), v1805+int32(-36))
	mBase = m.M
	v1975 = m.ExcPending
	if v1975 != 0 {
		goto L4
	} else {
		goto L531
	}
L530:
	;
	goto L528
L531:
	;
	v1976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 96, 4)))
	v1977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1807)), 44, 4)))
	v1978 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1977)), 8, 4)))
	v1982 = v1976 + (v1978-v1967)*int32(184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 96, 4))) = v1982
	v1985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27568148, 0, 4)))
	if base.Ui32(v1985) < base.Ui32(v1982) {
		goto L532
	} else {
		goto L533
	}
L532:
	;
	v2443 = int32(58)
	goto L515
L533:
	;
	goto L534
L534:
	;
	v1988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 120, 4)))
	if v1942 == int32(0) {
		goto L536
	} else {
		goto L537
	}
L535:
	;
	if v2021 != 0 {
		v1942 = v2021
		goto L529
	} else {
		goto L552
	}
L536:
	;
	v2021 = int32(0)
	goto L535
L537:
	;
	goto L538
L538:
	;
	v1994 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1942)), 8, 4)))
	v1995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1988)), 0, 4)))
	if v1994 == v1995 {
		goto L540
	} else {
		goto L541
	}
L539:
	;
	v2021 = v2013
	goto L535
L540:
	;
	v1997 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1988)), 4, 4)))
	v1999 = v1942
	goto L543
L541:
	;
	goto L542
L542:
	;
	v2009 = v1994
	goto L549
L543:
	;
	v2002 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999)), 12, 4)))
	if v1997 == v2002 {
		goto L545
	} else {
		goto L546
	}
L544:
	;
	v2013 = v2002
	goto L539
L545:
	;
	v2021 = int32(0)
	goto L535
L546:
	;
	goto L547
L547:
	;
	v2005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2002)), 8, 4)))
	if v1999 == v2005 {
		v1999 = v2002
		goto L543
	} else {
		goto L548
	}
L548:
	;
	goto L544
L549:
	;
	v2011 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2009)), 4, 4)))
	if v2011 != v1995 {
		v2009 = v2011
		goto L549
	} else {
		goto L551
	}
L550:
	;
	v2013 = v2009
	goto L539
L551:
	;
	goto L550
L552:
	;
	goto L530
L553:
	;
	v2055 = int32(0)
	v2056 = v2049
	v2058 = v2050
	goto L554
L554:
	;
	v2081 = base.I32_div_s(v2056-v2058, int32(12))
	if base.Ui32(v2081) <= base.Ui32(v2055) {
		goto L517
	} else {
		goto L556
	}
L555:
	;
	goto L516
L556:
	;
	v2085 = v2058 + v2055*int32(12)
	v2086 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2085)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1807)), 24, 4))) = v2086
	v2088 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2085)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1807)), 16, 8))) = v2088
	v2090 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 204, 4)))
	if v2090 == int32(0) {
		goto L558
	} else {
		goto L559
	}
L557:
	;
	v2282 = v2055 + int32(1)
	v2283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 116, 4)))
	v2284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2283)), 4, 4)))
	v2285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2283)), 0, 4)))
	v2288 = base.I32_div_s(v2284-v2285, int32(12))
	if base.Ui32(v2282) < base.Ui32(v2288) {
		v2055 = v2282
		v2056 = v2284
		v2058 = v2285
		goto L554
	} else {
		goto L597
	}
L558:
	;
	v2162 = v1805 + int32(-48)
	v2163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1807)), 44, 4)))
	v2164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2163)), 4, 4)))
	v2165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2164)), 4, 4)))
	v2166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2163)), 0, 4)))
	if v2165 == v2166 {
		goto L573
	} else {
		goto L574
	}
L559:
	;
	v2097 = F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m, v2090, v1805+int32(-56), v1805+int32(-48))
	mBase = m.M
	v2098 = m.ExcPending
	if v2098 != 0 {
		goto L4
	} else {
		goto L560
	}
L560:
	;
	if v2097 != 0 {
		goto L558
	} else {
		goto L561
	}
L561:
	;
	v2099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1807)), 44, 4)))
	v2106 = F__Z14rbt_search_cmpPK8ib_rbt_tP14ib_rbt_bound_tPKvPFiS5_S5_EPFiS5_S5_S5_E(m, v2099, v1805+int32(-56), v1805+int32(-48), int32(0), int32(12581))
	mBase = m.M
	v2107 = m.ExcPending
	if v2107 != 0 {
		goto L4
	} else {
		goto L562
	}
L562:
	;
	if v2106 != 0 {
		goto L557
	} else {
		goto L563
	}
L563:
	;
	goto L564
L564:
	;
	v2134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1807)), 44, 4)))
	v2135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1807)), 8, 4)))
	v2136 = F__Z15rbt_remove_nodeP8ib_rbt_tPK13ib_rbt_node_t(m, v2134, v2135)
	mBase = m.M
	v2137 = m.ExcPending
	if v2137 != 0 {
		goto L4
	} else {
		goto L566
	}
L565:
	;
	goto L557
L566:
	;
	if v2136 == int32(0) {
		goto L568
	} else {
		goto L569
	}
L567:
	;
	v2150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1807)), 44, 4)))
	v2157 = F__Z14rbt_search_cmpPK8ib_rbt_tP14ib_rbt_bound_tPKvPFiS5_S5_EPFiS5_S5_S5_E(m, v2150, v1805+int32(-56), v1805+int32(-48), int32(0), int32(12581))
	mBase = m.M
	v2158 = m.ExcPending
	if v2158 != 0 {
		goto L4
	} else {
		goto L571
	}
L568:
	;
	F_dlfree(m, v2136)
	mBase = m.M
	goto L567
L569:
	;
	v2141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v2141 == int32(0) {
		goto L568
	} else {
		goto L570
	}
L570:
	;
	v2145 = F_malloc_usable_size(m, v2136)
	mBase = m.M
	v2148 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v2145))
	goto L568
L571:
	;
	if v2157 == int32(0) {
		goto L564
	} else {
		goto L572
	}
L572:
	;
	goto L565
L573:
	;
	goto L557
L574:
	;
	v2174 = v2165
	goto L575
L575:
	;
	v2195 = v2174 + int32(16)
	v2196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2163)), 24, 4)))
	if v2196 != 0 {
		goto L579
	} else {
		goto L580
	}
L576:
	;
	goto L573
L577:
	;
	v2226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2224+v2174)), 0, 4)))
	v2227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2163)), 0, 4)))
	if v2226 != v2227 {
		v2174 = v2226
		goto L575
	} else {
		goto L596
	}
L578:
	;
	if v2203 < int32(0) {
		goto L584
	} else {
		goto L585
	}
L579:
	;
	v2197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2163)), 16, 4)))
	v2198 = m.T0[v2197].(func(*base.Module, int32, int32, int32) int32)(m, v2196, v2162, v2195)
	mBase = m.M
	v2199 = m.ExcPending
	if v2199 != 0 {
		goto L4
	} else {
		goto L582
	}
L580:
	;
	goto L581
L581:
	;
	v2200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2163)), 12, 4)))
	v2201 = m.T0[v2200].(func(*base.Module, int32, int32) int32)(m, v2162, v2195)
	mBase = m.M
	v2202 = m.ExcPending
	if v2202 != 0 {
		goto L4
	} else {
		goto L583
	}
L582:
	;
	v2203 = v2198
	goto L578
L583:
	;
	v2203 = v2201
	goto L578
L584:
	;
	v2224 = int32(4)
	goto L577
L585:
	;
	goto L586
L586:
	;
	if v2203 != 0 {
		goto L587
	} else {
		goto L588
	}
L587:
	;
	v2224 = int32(8)
	goto L577
L588:
	;
	goto L589
L589:
	;
	v2208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2163)), 0, 4)))
	if v2208 == v2174 {
		goto L573
	} else {
		goto L590
	}
L590:
	;
	F__ZL29rbt_remove_node_and_rebalanceP8ib_rbt_tP13ib_rbt_node_t(m, v2163, v2174)
	mBase = m.M
	v2211 = m.ExcPending
	if v2211 != 0 {
		goto L4
	} else {
		goto L591
	}
L591:
	;
	if v2174 == int32(0) {
		goto L593
	} else {
		goto L594
	}
L592:
	;
	goto L573
L593:
	;
	F_dlfree(m, v2174)
	mBase = m.M
	goto L592
L594:
	;
	v2215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v2215 == int32(0) {
		goto L593
	} else {
		goto L595
	}
L595:
	;
	v2219 = F_malloc_usable_size(m, v2174)
	mBase = m.M
	v2222 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v2219))
	goto L593
L596:
	;
	goto L576
L597:
	;
	goto L555
L598:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L599:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L600:
	;
	if v2330 != 0 {
		goto L604
	} else {
		goto L605
	}
L601:
	;
	v2334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2331)), 4, 4)))
	if v2334 != v2327 {
		v2330 = v2334
		v2331 = v2334
		goto L601
	} else {
		goto L603
	}
L602:
	;
	goto L600
L603:
	;
	goto L602
L604:
	;
	v2338 = v2330
	goto L607
L605:
	;
	goto L606
L606:
	;
	v2443 = int32(0)
	goto L515
L607:
	;
	v2362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2338)), 16, 4)))
	v2363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2338)), 20, 4)))
	v2367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2362+v2363-int32(1))), 0, 1))))
	if v2367 != int32(37) {
		goto L609
	} else {
		goto L610
	}
L608:
	;
	goto L606
L609:
	;
	v2371 = v2338 + int32(16)
	F__ZL23fts_query_add_word_freqP11fts_query_tPK12fts_string_t(m, v1810, v2371)
	mBase = m.M
	v2373 = m.ExcPending
	if v2373 != 0 {
		goto L4
	} else {
		goto L612
	}
L610:
	;
	goto L611
L611:
	;
	v2377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1807)), 44, 4)))
	if v2338 == int32(0) {
		goto L616
	} else {
		goto L617
	}
L612:
	;
	v2374 = F__ZL15fts_query_unionP11fts_query_tP12fts_string_t(m, v1810, v2371)
	mBase = m.M
	v2375 = m.ExcPending
	if v2375 != 0 {
		goto L4
	} else {
		goto L613
	}
L613:
	;
	if v2374 != 0 {
		v2443 = v2374
		goto L515
	} else {
		goto L614
	}
L614:
	;
	goto L611
L615:
	;
	if v2410 != 0 {
		v2338 = v2410
		goto L607
	} else {
		goto L632
	}
L616:
	;
	v2410 = int32(0)
	goto L615
L617:
	;
	goto L618
L618:
	;
	v2383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2338)), 8, 4)))
	v2384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2377)), 0, 4)))
	if v2383 == v2384 {
		goto L620
	} else {
		goto L621
	}
L619:
	;
	v2410 = v2402
	goto L615
L620:
	;
	v2386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2377)), 4, 4)))
	v2388 = v2338
	goto L623
L621:
	;
	goto L622
L622:
	;
	v2398 = v2383
	goto L629
L623:
	;
	v2391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2388)), 12, 4)))
	if v2386 == v2391 {
		goto L625
	} else {
		goto L626
	}
L624:
	;
	v2402 = v2391
	goto L619
L625:
	;
	v2410 = int32(0)
	goto L615
L626:
	;
	goto L627
L627:
	;
	v2394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2391)), 8, 4)))
	if v2388 == v2394 {
		v2388 = v2391
		goto L623
	} else {
		goto L628
	}
L628:
	;
	goto L624
L629:
	;
	v2400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2398)), 4, 4)))
	if v2400 != v2384 {
		v2398 = v2400
		goto L629
	} else {
		goto L631
	}
L630:
	;
	v2402 = v2398
	goto L619
L631:
	;
	goto L630
L632:
	;
	goto L608
L633:
	;
	v2469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2468)), 4, 4)))
	v2470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2468)), 0, 4)))
	F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v2469, v2470)
	mBase = m.M
	v2472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2468)), 0, 4)))
	F___wrap_free(m, v2472)
	mBase = m.M
	F___wrap_free(m, v2468)
	mBase = m.M
	goto L636
L634:
	;
	goto L635
L635:
	;
	v2475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2467)), 8, 4)))
	if v2475 != 0 {
		goto L637
	} else {
		goto L638
	}
L636:
	;
	goto L635
L637:
	;
	v2479 = v2475
	goto L640
L638:
	;
	goto L639
L639:
	;
	v2536 = v2443
	goto L495
L640:
	;
	v2502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2479)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v2467, v2479)
	mBase = m.M
	v2504 = m.ExcPending
	if v2504 != 0 {
		goto L4
	} else {
		goto L642
	}
L641:
	;
	goto L639
L642:
	;
	if v2502 != 0 {
		v2479 = v2502
		goto L640
	} else {
		goto L643
	}
L643:
	;
	goto L641
L644:
	;
	v2593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 156, 4)))
	if v2593 == int32(64) {
		goto L489
	} else {
		goto L645
	}
L645:
	;
	v2596 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 200, 8)))
	v2597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 216, 4)))
	v2601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2597)), 0, 4)))
	v2602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2597)), 4, 4)))
	v2604 = int32(0)
	v2605 = v2602
	goto L647
L646:
	;
	if v2604 == int32(0) {
		goto L489
	} else {
		goto L650
	}
L647:
	;
	v2608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2605)), 4, 4)))
	if v2608 != v2601 {
		v2604 = v2608
		v2605 = v2608
		goto L647
	} else {
		goto L649
	}
L648:
	;
	goto L646
L649:
	;
	goto L648
L650:
	;
	v2616 = v2604
	goto L651
L651:
	;
	v2639 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2616)), 32, 8)))
	if v2639 != int64(0) {
		goto L653
	} else {
		goto L654
	}
L652:
	;
	goto L489
L653:
	;
	if v2639 != v2596 {
		goto L656
	} else {
		goto L657
	}
L654:
	;
	goto L655
L655:
	;
	v2791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 216, 4)))
	if v2616 == int32(0) {
		goto L676
	} else {
		goto L677
	}
L656:
	;
	v2644 = base.F64_div(base.F64_convert_i64_u(v2596), base.F64_convert_i64_u(v2639))
	v2655 = base.I64_reinterpret_f64(v2644)
	if v2655 <= int64(4503599627370495) {
		goto L663
	} else {
		goto L664
	}
L657:
	;
	v2789 = float64(4.342727686266485e-05)
	goto L658
L658:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2616)), 40, 8))) = v2789
	goto L655
L659:
	;
	v2789 = v2787
	goto L658
L660:
	;
	v2787 = v2765
	goto L659
L661:
	;
	v2691 = v2689 + int32(614242)
	v2695 = base.F64_convert_i32_s(int32(base.Ui32(v2691)>>(uint(int32(20))%32)) + v2687)
	v2697 = base.F64_mul(v2695, float64(0.30102999566361177))
	v2710 = base.F64_add(base.F64_reinterpret_i64(v2686&int64(4294967295)|base.I64_extend_i32_u(v2691&int32(1048575)+int32(1072079006))<<(uint(int64(32))%64)), float64(-1))
	v2713 = base.F64_mul(v2710, base.F64_mul(v2710, float64(0.5)))
	v2718 = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(v2710, v2713)) & int64(-4294967296))
	v2719 = float64(0.4342944818781689)
	v2720 = base.F64_mul(v2718, v2719)
	v2721 = base.F64_add(v2697, v2720)
	v2726 = base.F64_div(v2710, base.F64_add(v2710, float64(2)))
	v2727 = base.F64_mul(v2726, v2726)
	v2728 = base.F64_mul(v2727, v2727)
	v2753 = base.F64_add(base.F64_mul(v2726, base.F64_add(v2713, base.F64_add(base.F64_mul(v2728, base.F64_add(base.F64_mul(v2728, base.F64_add(base.F64_mul(v2728, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(v2727, base.F64_add(base.F64_mul(v2728, base.F64_add(base.F64_mul(v2728, base.F64_add(base.F64_mul(v2728, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(v2710, v2718), v2713))
	v2765 = base.F64_add(v2721, base.F64_add(base.F64_add(v2720, base.F64_sub(v2697, v2721)), base.F64_add(base.F64_mul(v2753, v2719), base.F64_add(base.F64_mul(v2695, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(v2753, v2718), float64(2.5082946711645275e-11))))))
	goto L660
L662:
	;
	v2682 = base.I64_reinterpret_f64(base.F64_mul(v2644, float64(1.8014398509481984e+16)))
	v2686 = v2682
	v2687 = int32(-1077)
	v2689 = base.I32_wrap_i64(int64(base.Ui64(v2682) >> (uint(int64(32)) % 64)))
	goto L661
L663:
	;
	if base.F64_eq(v2644, float64(0)) != 0 {
		goto L666
	} else {
		goto L667
	}
L664:
	;
	goto L665
L665:
	;
	if base.Ui64(int64(9218868437227405311)) < base.Ui64(v2655) {
		v2765 = v2644
		goto L660
	} else {
		goto L670
	}
L666:
	;
	v2787 = base.F64_div(float64(-1), base.F64_mul(v2644, v2644))
	goto L659
L667:
	;
	goto L668
L668:
	;
	if int64(0) <= v2655 {
		goto L662
	} else {
		goto L669
	}
L669:
	;
	v2787 = base.F64_div(base.F64_sub(v2644, v2644), float64(0))
	goto L659
L670:
	;
	v2670 = int32(-1023)
	v2672 = int64(base.Ui64(v2655) >> (uint(int64(32)) % 64))
	if v2672 != int64(1072693248) {
		goto L671
	} else {
		goto L672
	}
L671:
	;
	v2686 = v2655
	v2687 = v2670
	v2689 = base.I32_wrap_i64(v2672)
	goto L661
L672:
	;
	goto L673
L673:
	;
	if base.I32_wrap_i64(v2655) != 0 {
		v2686 = v2655
		v2687 = v2670
		v2689 = int32(1072693248)
		goto L661
	} else {
		goto L674
	}
L674:
	;
	v2787 = float64(0)
	goto L659
L675:
	;
	if v2824 != 0 {
		v2616 = v2824
		goto L651
	} else {
		goto L692
	}
L676:
	;
	v2824 = int32(0)
	goto L675
L677:
	;
	goto L678
L678:
	;
	v2797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2616)), 8, 4)))
	v2798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2791)), 0, 4)))
	if v2797 == v2798 {
		goto L680
	} else {
		goto L681
	}
L679:
	;
	v2824 = v2816
	goto L675
L680:
	;
	v2800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2791)), 4, 4)))
	v2802 = v2616
	goto L683
L681:
	;
	goto L682
L682:
	;
	v2812 = v2797
	goto L689
L683:
	;
	v2805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2802)), 12, 4)))
	if v2800 == v2805 {
		goto L685
	} else {
		goto L686
	}
L684:
	;
	v2816 = v2805
	goto L679
L685:
	;
	v2824 = int32(0)
	goto L675
L686:
	;
	goto L687
L687:
	;
	v2808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2805)), 8, 4)))
	if v2802 == v2808 {
		v2802 = v2805
		goto L683
	} else {
		goto L688
	}
L688:
	;
	goto L684
L689:
	;
	v2814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2812)), 4, 4)))
	if v2814 != v2798 {
		v2812 = v2814
		goto L689
	} else {
		goto L691
	}
L690:
	;
	v2816 = v2812
	goto L679
L691:
	;
	goto L690
L692:
	;
	goto L652
L693:
	;
	v2852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 136, 4)))
	v2853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2852)), 8, 4)))
	v2856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 156, 4)))
	if base.B2i32(v2853 == int32(0))&base.B2i32(v2856 != int32(64)) != 0 {
		goto L478
	} else {
		goto L694
	}
L694:
	;
	v2860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	if v2860 != 0 {
		goto L695
	} else {
		goto L696
	}
L695:
	;
	v2875 = v2860
	v2876 = v2856
	goto L697
L696:
	;
	v2863 = F___wrap_calloc(m, int32(1), int32(12))
	mBase = m.M
	v2864 = m.ExcPending
	if v2864 != 0 {
		goto L4
	} else {
		goto L698
	}
L697:
	;
	if v2876 != int32(64) {
		goto L477
	} else {
		goto L700
	}
L698:
	;
	v2867 = F__Z10rbt_createmPFiPKvS0_E(m, int32(24), int32(12409))
	mBase = m.M
	v2868 = m.ExcPending
	if v2868 != 0 {
		goto L4
	} else {
		goto L699
	}
L699:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2863)), 4, 4))) = v2867
	v2870 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 112, 4))) = v2870 + int32(80)
	v2874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 156, 4)))
	v2875 = v2863
	v2876 = v2874
	goto L697
L700:
	;
	v2879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 116, 4)))
	v2880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2879)), 0, 4)))
	v2883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2880+int32(8))), 0, 4)))
	v2884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2880)), 4, 4)))
	v2885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 216, 4)))
	v2889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2885)), 0, 4)))
	v2890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2885)), 4, 4)))
	v2892 = int32(0)
	v2893 = v2890
	goto L702
L701:
	;
	v2898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2892)), 28, 4)))
	v2902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2898)), 0, 4)))
	v2903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2898)), 4, 4)))
	v2905 = int32(0)
	v2906 = v2903
	goto L706
L702:
	;
	v2896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2893)), 4, 4)))
	if v2896 != v2889 {
		v2892 = v2896
		v2893 = v2896
		goto L702
	} else {
		goto L704
	}
L703:
	;
	goto L701
L704:
	;
	goto L703
L705:
	;
	if v2905 != 0 {
		goto L709
	} else {
		goto L710
	}
L706:
	;
	v2909 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2906)), 4, 4)))
	if v2909 != v2902 {
		v2905 = v2909
		v2906 = v2909
		goto L706
	} else {
		goto L708
	}
L707:
	;
	goto L705
L708:
	;
	goto L707
L709:
	;
	v2914 = v2905
	goto L712
L710:
	;
	goto L711
L711:
	;
	v3141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 200, 8)))
	v3142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 216, 4)))
	v3146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3142)), 0, 4)))
	v3147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3142)), 4, 4)))
	v3149 = int32(0)
	v3150 = v3147
	goto L781
L712:
	;
	v2937 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2914)), 16, 8)))
	v2938 = int32(0)
	v2943 = int32(-1)
	if v2883 == v2938 {
		v2999 = v2943
		goto L716
	} else {
		goto L717
	}
L713:
	;
	goto L711
L714:
	;
	v3081 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2892)), 28, 4)))
	if v2914 == int32(0) {
		goto L763
	} else {
		goto L764
	}
L715:
	;
	if int32(0) <= v3009 {
		goto L742
	} else {
		goto L743
	}
L716:
	;
	v3009 = v2999
	goto L715
L717:
	;
	if v2883 <= int32(0) {
		goto L719
	} else {
		goto L720
	}
L718:
	;
	if v2975 != v2976 {
		goto L732
	} else {
		goto L733
	}
L719:
	;
	v2975 = v2883
	v2976 = v2938
	goto L718
L720:
	;
	goto L721
L721:
	;
	v2951 = v2883
	v2952 = v2938
	goto L722
L722:
	;
	v2958 = (v2951 + v2952) >> (uint(int32(1)) % 32)
	v2962 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2884+v2958<<(uint(int32(3))%32))), 0, 8)))
	if base.Ui64(v2962) < base.Ui64(v2937) {
		goto L725
	} else {
		goto L726
	}
L723:
	;
	v2975 = v2969
	v2976 = v2970
	goto L718
L724:
	;
	if v2970 < v2969 {
		v2951 = v2969
		v2952 = v2970
		goto L722
	} else {
		goto L731
	}
L725:
	;
	v2969 = v2951
	v2970 = v2958 + int32(1)
	goto L724
L726:
	;
	goto L727
L727:
	;
	if base.Ui64(v2962) <= base.Ui64(v2937) {
		goto L728
	} else {
		goto L729
	}
L728:
	;
	v3009 = v2958
	goto L715
L729:
	;
	goto L730
L730:
	;
	v2969 = v2958 - int32(1)
	v2970 = v2952
	goto L724
L731:
	;
	goto L723
L732:
	;
	if v2976 != 0 {
		goto L739
	} else {
		goto L740
	}
L733:
	;
	if v2883 <= v2976 {
		goto L732
	} else {
		goto L734
	}
L734:
	;
	v2985 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2884+v2975<<(uint(int32(3))%32))), 0, 8)))
	if v2985 == v2937 {
		goto L735
	} else {
		goto L736
	}
L735:
	;
	v3009 = v2975
	goto L715
L736:
	;
	goto L737
L737:
	;
	if v2975 == int32(0) {
		v2999 = v2943
		goto L716
	} else {
		goto L738
	}
L738:
	;
	goto L732
L739:
	;
	v2992 = int32(0) - v2976
	goto L741
L740:
	;
	v2992 = int32(-1)
	goto L741
L741:
	;
	v2999 = v2992
	goto L716
L742:
	;
	v3012 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2892)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2892)), 32, 8))) = v3012 - int64(1)
	goto L714
L743:
	;
	goto L744
L744:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 244, 4))) = int32(0)
	v3018 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2914)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 232, 8))) = v3018
	v3020 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2914)), 24, 4)))
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 240, 4))) = base.F32_convert_i32_u(v3020)
	v3023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2875)), 4, 4)))
	v3028 = F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m, v3023, v175+int32(264), v175+int32(232))
	mBase = m.M
	v3029 = m.ExcPending
	if v3029 != 0 {
		goto L4
	} else {
		goto L746
	}
L745:
	;
	v3058 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27568148, 0, 4)))
	if base.Ui32(v3056) <= base.Ui32(v3058) {
		goto L714
	} else {
		goto L755
	}
L746:
	;
	if v3028 == int32(0) {
		goto L747
	} else {
		goto L748
	}
L747:
	;
	v3032 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 264, 4)))
	v3033 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 240, 4)))
	v3034 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3032)), 24, 4)))
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3032)), 24, 4))) = base.F32_add(v3033, v3034)
	v3037 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3032)), 28, 4)))
	if v3037 == int32(0) {
		goto L750
	} else {
		goto L751
	}
L748:
	;
	goto L749
L749:
	;
	v3050 = F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv(m, v3023, v175+int32(264), v175+int32(232))
	mBase = m.M
	v3051 = m.ExcPending
	if v3051 != 0 {
		goto L4
	} else {
		goto L754
	}
L750:
	;
	v3040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 112, 4)))
	v3056 = v3040
	goto L745
L751:
	;
	goto L752
L752:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8759767), int32(8704731), int32(3562))
	mBase = m.M
	v3045 = m.ExcPending
	if v3045 != 0 {
		goto L4
	} else {
		goto L753
	}
L753:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L754:
	;
	v3052 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 112, 4)))
	v3054 = v3052 + int32(44)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 112, 4))) = v3054
	v3056 = v3054
	goto L745
L755:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 212, 4))) = int32(58)
	v3062 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2875)), 4, 4)))
	if v3062 != 0 {
		goto L756
	} else {
		goto L757
	}
L756:
	;
	v3063 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3062)), 4, 4)))
	v3064 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3062)), 0, 4)))
	F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v3063, v3064)
	mBase = m.M
	v3066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3062)), 0, 4)))
	F___wrap_free(m, v3066)
	mBase = m.M
	F___wrap_free(m, v3062)
	mBase = m.M
	goto L759
L757:
	;
	goto L758
L758:
	;
	v3071 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2875)), 8, 4)))
	if v3071 == int32(0) {
		goto L476
	} else {
		goto L760
	}
L759:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2875)), 4, 4))) = int32(0)
	goto L758
L760:
	;
	v3074 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3071)), 4, 4)))
	v3075 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3071)), 0, 4)))
	F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v3074, v3075)
	mBase = m.M
	v3077 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3071)), 0, 4)))
	F___wrap_free(m, v3077)
	mBase = m.M
	F___wrap_free(m, v3071)
	mBase = m.M
	goto L761
L761:
	;
	goto L476
L762:
	;
	if v3114 != 0 {
		v2914 = v3114
		goto L712
	} else {
		goto L779
	}
L763:
	;
	v3114 = int32(0)
	goto L762
L764:
	;
	goto L765
L765:
	;
	v3087 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2914)), 8, 4)))
	v3088 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3081)), 0, 4)))
	if v3087 == v3088 {
		goto L767
	} else {
		goto L768
	}
L766:
	;
	v3114 = v3106
	goto L762
L767:
	;
	v3090 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3081)), 4, 4)))
	v3092 = v2914
	goto L770
L768:
	;
	goto L769
L769:
	;
	v3102 = v3087
	goto L776
L770:
	;
	v3095 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3092)), 12, 4)))
	if v3090 == v3095 {
		goto L772
	} else {
		goto L773
	}
L771:
	;
	v3106 = v3095
	goto L766
L772:
	;
	v3114 = int32(0)
	goto L762
L773:
	;
	goto L774
L774:
	;
	v3098 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3095)), 8, 4)))
	if v3092 == v3098 {
		v3092 = v3095
		goto L770
	} else {
		goto L775
	}
L775:
	;
	goto L771
L776:
	;
	v3104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3102)), 4, 4)))
	if v3104 != v3088 {
		v3102 = v3104
		goto L776
	} else {
		goto L778
	}
L777:
	;
	v3106 = v3102
	goto L766
L778:
	;
	goto L777
L779:
	;
	goto L713
L780:
	;
	if v3149 != 0 {
		goto L784
	} else {
		goto L785
	}
L781:
	;
	v3153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3150)), 4, 4)))
	if v3153 != v3146 {
		v3149 = v3153
		v3150 = v3153
		goto L781
	} else {
		goto L783
	}
L782:
	;
	goto L780
L783:
	;
	goto L782
L784:
	;
	v3159 = v3149
	goto L787
L785:
	;
	goto L786
L786:
	;
	v3394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 216, 4)))
	v3398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3394)), 0, 4)))
	v3399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3394)), 4, 4)))
	v3401 = int32(0)
	v3402 = v3399
	goto L830
L787:
	;
	v3182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3159)), 32, 8)))
	if v3182 != int64(0) {
		goto L789
	} else {
		goto L790
	}
L788:
	;
	goto L786
L789:
	;
	if v3182 != v3141 {
		goto L792
	} else {
		goto L793
	}
L790:
	;
	goto L791
L791:
	;
	v3334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 216, 4)))
	if v3159 == int32(0) {
		goto L812
	} else {
		goto L813
	}
L792:
	;
	v3187 = base.F64_div(base.F64_convert_i64_u(v3141), base.F64_convert_i64_u(v3182))
	v3198 = base.I64_reinterpret_f64(v3187)
	if v3198 <= int64(4503599627370495) {
		goto L799
	} else {
		goto L800
	}
L793:
	;
	v3332 = float64(4.342727686266485e-05)
	goto L794
L794:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3159)), 40, 8))) = v3332
	goto L791
L795:
	;
	v3332 = v3330
	goto L794
L796:
	;
	v3330 = v3308
	goto L795
L797:
	;
	v3234 = v3232 + int32(614242)
	v3238 = base.F64_convert_i32_s(int32(base.Ui32(v3234)>>(uint(int32(20))%32)) + v3230)
	v3240 = base.F64_mul(v3238, float64(0.30102999566361177))
	v3253 = base.F64_add(base.F64_reinterpret_i64(v3229&int64(4294967295)|base.I64_extend_i32_u(v3234&int32(1048575)+int32(1072079006))<<(uint(int64(32))%64)), float64(-1))
	v3256 = base.F64_mul(v3253, base.F64_mul(v3253, float64(0.5)))
	v3261 = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(v3253, v3256)) & int64(-4294967296))
	v3262 = float64(0.4342944818781689)
	v3263 = base.F64_mul(v3261, v3262)
	v3264 = base.F64_add(v3240, v3263)
	v3269 = base.F64_div(v3253, base.F64_add(v3253, float64(2)))
	v3270 = base.F64_mul(v3269, v3269)
	v3271 = base.F64_mul(v3270, v3270)
	v3296 = base.F64_add(base.F64_mul(v3269, base.F64_add(v3256, base.F64_add(base.F64_mul(v3271, base.F64_add(base.F64_mul(v3271, base.F64_add(base.F64_mul(v3271, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(v3270, base.F64_add(base.F64_mul(v3271, base.F64_add(base.F64_mul(v3271, base.F64_add(base.F64_mul(v3271, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(v3253, v3261), v3256))
	v3308 = base.F64_add(v3264, base.F64_add(base.F64_add(v3263, base.F64_sub(v3240, v3264)), base.F64_add(base.F64_mul(v3296, v3262), base.F64_add(base.F64_mul(v3238, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(v3296, v3261), float64(2.5082946711645275e-11))))))
	goto L796
L798:
	;
	v3225 = base.I64_reinterpret_f64(base.F64_mul(v3187, float64(1.8014398509481984e+16)))
	v3229 = v3225
	v3230 = int32(-1077)
	v3232 = base.I32_wrap_i64(int64(base.Ui64(v3225) >> (uint(int64(32)) % 64)))
	goto L797
L799:
	;
	if base.F64_eq(v3187, float64(0)) != 0 {
		goto L802
	} else {
		goto L803
	}
L800:
	;
	goto L801
L801:
	;
	if base.Ui64(int64(9218868437227405311)) < base.Ui64(v3198) {
		v3308 = v3187
		goto L796
	} else {
		goto L806
	}
L802:
	;
	v3330 = base.F64_div(float64(-1), base.F64_mul(v3187, v3187))
	goto L795
L803:
	;
	goto L804
L804:
	;
	if int64(0) <= v3198 {
		goto L798
	} else {
		goto L805
	}
L805:
	;
	v3330 = base.F64_div(base.F64_sub(v3187, v3187), float64(0))
	goto L795
L806:
	;
	v3213 = int32(-1023)
	v3215 = int64(base.Ui64(v3198) >> (uint(int64(32)) % 64))
	if v3215 != int64(1072693248) {
		goto L807
	} else {
		goto L808
	}
L807:
	;
	v3229 = v3198
	v3230 = v3213
	v3232 = base.I32_wrap_i64(v3215)
	goto L797
L808:
	;
	goto L809
L809:
	;
	if base.I32_wrap_i64(v3198) != 0 {
		v3229 = v3198
		v3230 = v3213
		v3232 = int32(1072693248)
		goto L797
	} else {
		goto L810
	}
L810:
	;
	v3330 = float64(0)
	goto L795
L811:
	;
	if v3367 != 0 {
		v3159 = v3367
		goto L787
	} else {
		goto L828
	}
L812:
	;
	v3367 = int32(0)
	goto L811
L813:
	;
	goto L814
L814:
	;
	v3340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3159)), 8, 4)))
	v3341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3334)), 0, 4)))
	if v3340 == v3341 {
		goto L816
	} else {
		goto L817
	}
L815:
	;
	v3367 = v3359
	goto L811
L816:
	;
	v3343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3334)), 4, 4)))
	v3345 = v3159
	goto L819
L817:
	;
	goto L818
L818:
	;
	v3355 = v3340
	goto L825
L819:
	;
	v3348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3345)), 12, 4)))
	if v3343 == v3348 {
		goto L821
	} else {
		goto L822
	}
L820:
	;
	v3359 = v3348
	goto L815
L821:
	;
	v3367 = int32(0)
	goto L811
L822:
	;
	goto L823
L823:
	;
	v3351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3348)), 8, 4)))
	if v3345 == v3351 {
		v3345 = v3348
		goto L819
	} else {
		goto L824
	}
L824:
	;
	goto L820
L825:
	;
	v3357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3355)), 4, 4)))
	if v3357 != v3341 {
		v3355 = v3357
		goto L825
	} else {
		goto L827
	}
L826:
	;
	v3359 = v3355
	goto L815
L827:
	;
	goto L826
L828:
	;
	goto L788
L829:
	;
	v3407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2875)), 4, 4)))
	v3411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3407)), 0, 4)))
	v3412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3407)), 4, 4)))
	v3414 = int32(0)
	v3415 = v3412
	goto L834
L830:
	;
	v3405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3402)), 4, 4)))
	if v3405 != v3398 {
		v3401 = v3405
		v3402 = v3405
		goto L830
	} else {
		goto L832
	}
L831:
	;
	goto L829
L832:
	;
	goto L831
L833:
	;
	if v3414 == int32(0) {
		v3875 = v2875
		goto L475
	} else {
		goto L837
	}
L834:
	;
	v3418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3415)), 4, 4)))
	if v3418 != v3411 {
		v3414 = v3418
		v3415 = v3418
		goto L834
	} else {
		goto L836
	}
L835:
	;
	goto L833
L836:
	;
	goto L835
L837:
	;
	v3425 = v3414
	goto L838
L838:
	;
	v3448 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3401)), 40, 8)))
	v3449 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3425)), 24, 4)))
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3425)), 24, 4))) = base.F32_demote_f64(base.F64_mul(v3448, base.F64_mul(v3448, base.F64_promote_f32(v3449))))
	v3455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2875)), 4, 4)))
	if v3425 == int32(0) {
		goto L841
	} else {
		goto L842
	}
L839:
	;
	v3875 = v2875
	goto L475
L840:
	;
	if v3488 != 0 {
		v3425 = v3488
		goto L838
	} else {
		goto L857
	}
L841:
	;
	v3488 = int32(0)
	goto L840
L842:
	;
	goto L843
L843:
	;
	v3461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3425)), 8, 4)))
	v3462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3455)), 0, 4)))
	if v3461 == v3462 {
		goto L845
	} else {
		goto L846
	}
L844:
	;
	v3488 = v3480
	goto L840
L845:
	;
	v3464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3455)), 4, 4)))
	v3466 = v3425
	goto L848
L846:
	;
	goto L847
L847:
	;
	v3476 = v3461
	goto L854
L848:
	;
	v3469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3466)), 12, 4)))
	if v3464 == v3469 {
		goto L850
	} else {
		goto L851
	}
L849:
	;
	v3480 = v3469
	goto L844
L850:
	;
	v3488 = int32(0)
	goto L840
L851:
	;
	goto L852
L852:
	;
	v3472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3469)), 8, 4)))
	if v3466 == v3472 {
		v3466 = v3469
		goto L848
	} else {
		goto L853
	}
L853:
	;
	goto L849
L854:
	;
	v3478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3476)), 4, 4)))
	if v3478 != v3462 {
		v3476 = v3478
		goto L854
	} else {
		goto L856
	}
L855:
	;
	v3480 = v3476
	goto L844
L856:
	;
	goto L855
L857:
	;
	goto L839
L858:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = v3491
	v3898 = l0
	v3899 = int32(0)
	v3905 = v175
	v3913 = v29
	v3921 = v188
	goto L474
L859:
	;
	v3875 = v3497
	goto L475
L860:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8823254), int32(8704731), int32(3532))
	mBase = m.M
	v3830 = m.ExcPending
	if v3830 != 0 {
		goto L4
	} else {
		goto L933
	}
L861:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8823254), int32(8704731), int32(3524))
	mBase = m.M
	v3825 = m.ExcPending
	if v3825 != 0 {
		goto L4
	} else {
		goto L932
	}
L862:
	;
	F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE20__throw_out_of_rangeB8ne200100Ev(m)
	mBase = m.M
	v3820 = m.ExcPending
	if v3820 != 0 {
		goto L4
	} else {
		goto L931
	}
L863:
	;
	v3504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3499)), 0, 4)))
	v3505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3499)), 4, 4)))
	v3507 = int32(0)
	v3508 = v3505
	goto L867
L864:
	;
	goto L865
L865:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8823017), int32(8704731), int32(3694))
	mBase = m.M
	v3818 = m.ExcPending
	if v3818 != 0 {
		goto L4
	} else {
		goto L930
	}
L866:
	;
	if v3507 != 0 {
		goto L870
	} else {
		goto L871
	}
L867:
	;
	v3511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3508)), 4, 4)))
	if v3511 != v3504 {
		v3507 = v3511
		v3508 = v3511
		goto L867
	} else {
		goto L869
	}
L868:
	;
	goto L866
L869:
	;
	goto L868
L870:
	;
	v3519 = v3507
	goto L873
L871:
	;
	goto L872
L872:
	;
	if v2860 != 0 {
		v3875 = v2875
		goto L475
	} else {
		goto L928
	}
L873:
	;
	v3540 = v3519 + int32(16)
	v3541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3519)), 32, 4)))
	v3543 = v3541 << (uint(int32(3)) % 32)
	if v3543 == int32(0) {
		goto L875
	} else {
		goto L876
	}
L874:
	;
	goto L872
L875:
	;
	v3685 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3519)), 28, 4))) = v3685
	if v2860 == v3685 {
		goto L891
	} else {
		goto L892
	}
L876:
	;
	v3548 = v3543
	v3550 = int32(0)
	goto L877
L877:
	;
	v3575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3519)), 28, 4)))
	v3579 = v3550
	v3580 = v3550 * int32(12)
	goto L879
L878:
	;
	goto L875
L879:
	;
	v3605 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3575+int32(base.Ui32(v3579)>>(uint(int32(3))%32)))), 0, 1))))
	if int32(base.Ui32(v3605)>>(uint(v3579&int32(7))%32))&int32(1) == int32(0) {
		goto L881
	} else {
		goto L882
	}
L880:
	;
	v3618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 132, 4)))
	v3619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3618)), 4, 4)))
	v3620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3618)), 0, 4)))
	v3623 = base.I32_div_s(v3619-v3620, int32(12))
	if base.Ui32(v3623) <= base.Ui32(v3579) {
		goto L862
	} else {
		goto L885
	}
L881:
	;
	v3616 = v3579 + int32(1)
	if v3548 != v3616 {
		v3579 = v3616
		v3580 = v3580 + int32(12)
		goto L879
	} else {
		goto L884
	}
L882:
	;
	goto L883
L883:
	;
	goto L880
L884:
	;
	goto L875
L885:
	;
	v3625 = v3580 + v3620
	v3626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3625)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 240, 4))) = v3626
	v3628 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3625)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 232, 8))) = v3628
	v3630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 216, 4)))
	v3635 = F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m, v3630, v175+int32(264), v175+int32(232))
	mBase = m.M
	v3636 = m.ExcPending
	if v3636 != 0 {
		goto L4
	} else {
		goto L886
	}
L886:
	;
	if v3635 != 0 {
		goto L861
	} else {
		goto L887
	}
L887:
	;
	v3637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 264, 4)))
	v3638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3637)), 28, 4)))
	v3641 = F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m, v3638, v175+int32(264), v3540)
	mBase = m.M
	v3642 = m.ExcPending
	if v3642 != 0 {
		goto L4
	} else {
		goto L888
	}
L888:
	;
	if v3641 != 0 {
		goto L860
	} else {
		goto L889
	}
L889:
	;
	v3643 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3519)), 24, 4)))
	v3644 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3637)), 40, 8)))
	v3645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 264, 4)))
	v3646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3645)), 24, 4)))
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3519)), 24, 4))) = base.F32_add(v3643, base.F32_demote_f64(base.F64_mul(v3644, base.F64_mul(v3644, base.F64_convert_i32_u(v3646)))))
	v3654 = v3579 + int32(1)
	v3655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3519)), 32, 4)))
	v3657 = v3655 << (uint(int32(3)) % 32)
	if base.Ui32(v3654) < base.Ui32(v3657) {
		v3548 = v3657
		v3550 = v3654
		goto L877
	} else {
		goto L890
	}
L890:
	;
	goto L878
L891:
	;
	v3743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 136, 4)))
	if v3519 == int32(0) {
		goto L911
	} else {
		goto L912
	}
L892:
	;
	v3689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2875)), 4, 4)))
	v3692 = F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m, v3689, v175+int32(232), v3540)
	mBase = m.M
	v3693 = m.ExcPending
	if v3693 != 0 {
		goto L4
	} else {
		goto L894
	}
L893:
	;
	v3720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27568148, 0, 4)))
	if base.Ui32(v3718) <= base.Ui32(v3720) {
		goto L891
	} else {
		goto L903
	}
L894:
	;
	if v3692 == int32(0) {
		goto L895
	} else {
		goto L896
	}
L895:
	;
	v3696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 232, 4)))
	v3697 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3519)), 24, 4)))
	v3698 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3696)), 24, 4)))
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3696)), 24, 4))) = base.F32_add(v3697, v3698)
	v3701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3696)), 28, 4)))
	if v3701 == int32(0) {
		goto L898
	} else {
		goto L899
	}
L896:
	;
	goto L897
L897:
	;
	v3712 = F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv(m, v3689, v175+int32(232), v3540)
	mBase = m.M
	v3713 = m.ExcPending
	if v3713 != 0 {
		goto L4
	} else {
		goto L902
	}
L898:
	;
	v3704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 112, 4)))
	v3718 = v3704
	goto L893
L899:
	;
	goto L900
L900:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8759767), int32(8704731), int32(3562))
	mBase = m.M
	v3709 = m.ExcPending
	if v3709 != 0 {
		goto L4
	} else {
		goto L901
	}
L901:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L902:
	;
	v3714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 112, 4)))
	v3716 = v3714 + int32(44)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 112, 4))) = v3716
	v3718 = v3716
	goto L893
L903:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 212, 4))) = int32(58)
	v3724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2875)), 4, 4)))
	if v3724 != 0 {
		goto L904
	} else {
		goto L905
	}
L904:
	;
	v3725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3724)), 4, 4)))
	v3726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3724)), 0, 4)))
	F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v3725, v3726)
	mBase = m.M
	v3728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3724)), 0, 4)))
	F___wrap_free(m, v3728)
	mBase = m.M
	F___wrap_free(m, v3724)
	mBase = m.M
	goto L907
L905:
	;
	goto L906
L906:
	;
	v3733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2875)), 8, 4)))
	if v3733 == int32(0) {
		goto L476
	} else {
		goto L908
	}
L907:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2875)), 4, 4))) = int32(0)
	goto L906
L908:
	;
	v3736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3733)), 4, 4)))
	v3737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3733)), 0, 4)))
	F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v3736, v3737)
	mBase = m.M
	v3739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3733)), 0, 4)))
	F___wrap_free(m, v3739)
	mBase = m.M
	F___wrap_free(m, v3733)
	mBase = m.M
	goto L909
L909:
	;
	goto L476
L910:
	;
	if v3776 != 0 {
		v3519 = v3776
		goto L873
	} else {
		goto L927
	}
L911:
	;
	v3776 = int32(0)
	goto L910
L912:
	;
	goto L913
L913:
	;
	v3749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3519)), 8, 4)))
	v3750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3743)), 0, 4)))
	if v3749 == v3750 {
		goto L915
	} else {
		goto L916
	}
L914:
	;
	v3776 = v3768
	goto L910
L915:
	;
	v3752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3743)), 4, 4)))
	v3754 = v3519
	goto L918
L916:
	;
	goto L917
L917:
	;
	v3764 = v3749
	goto L924
L918:
	;
	v3757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3754)), 12, 4)))
	if v3752 == v3757 {
		goto L920
	} else {
		goto L921
	}
L919:
	;
	v3768 = v3757
	goto L914
L920:
	;
	v3776 = int32(0)
	goto L910
L921:
	;
	goto L922
L922:
	;
	v3760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3757)), 8, 4)))
	if v3754 == v3760 {
		v3754 = v3757
		goto L918
	} else {
		goto L923
	}
L923:
	;
	goto L919
L924:
	;
	v3766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3764)), 4, 4)))
	if v3766 != v3750 {
		v3764 = v3766
		goto L924
	} else {
		goto L926
	}
L925:
	;
	v3768 = v3764
	goto L914
L926:
	;
	goto L925
L927:
	;
	goto L874
L928:
	;
	v3803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2875)), 4, 4)))
	v3804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3803)), 4, 4)))
	v3805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3803)), 0, 4)))
	F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v3804, v3805)
	mBase = m.M
	v3807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3803)), 0, 4)))
	F___wrap_free(m, v3807)
	mBase = m.M
	F___wrap_free(m, v3803)
	mBase = m.M
	goto L929
L929:
	;
	v3810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2875)), 4, 4))) = v3810
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 136, 4))) = int32(0)
	v3875 = v2875
	goto L475
L930:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L931:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L932:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L933:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L934:
	;
	v3875 = int32(0)
	goto L475
L935:
	;
	F_dlfree(m, v2875)
	mBase = m.M
	goto L934
L936:
	;
	v3860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v3860 == int32(0) {
		goto L935
	} else {
		goto L937
	}
L937:
	;
	v3864 = F_malloc_usable_size(m, v2875)
	mBase = m.M
	v3867 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v3864))
	goto L935
L938:
	;
	if v394 == int32(0) {
		goto L940
	} else {
		goto L941
	}
L939:
	;
	if v3924 == int32(0) {
		v4026 = v3898
		v4027 = v3899
		v4033 = v3905
		v4041 = v3913
		v4049 = v3921
		goto L65
	} else {
		goto L943
	}
L940:
	;
	F_dlfree(m, v394)
	mBase = m.M
	goto L939
L941:
	;
	v3929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v3929 == int32(0) {
		goto L940
	} else {
		goto L942
	}
L942:
	;
	v3933 = F_malloc_usable_size(m, v394)
	mBase = m.M
	v3936 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v3933))
	goto L940
L943:
	;
	v3940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	if v3940 == int32(0) {
		v3999 = v3898
		v4006 = v3905
		v4014 = v3913
		v4022 = v3921
		goto L472
	} else {
		goto L944
	}
L944:
	;
	v3943 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3940)), 4, 4)))
	if v3943 != 0 {
		goto L945
	} else {
		goto L946
	}
L945:
	;
	v3944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3943)), 4, 4)))
	v3945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3943)), 0, 4)))
	F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v3944, v3945)
	mBase = m.M
	v3947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3943)), 0, 4)))
	F___wrap_free(m, v3947)
	mBase = m.M
	F___wrap_free(m, v3943)
	mBase = m.M
	goto L948
L946:
	;
	goto L947
L947:
	;
	v3952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3940)), 8, 4)))
	if v3952 == int32(0) {
		v3961 = v3898
		v3968 = v3905
		v3972 = v3940
		v3976 = v3913
		v3984 = v3921
		goto L473
	} else {
		goto L949
	}
L948:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3940)), 4, 4))) = int32(0)
	goto L947
L949:
	;
	v3955 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3952)), 4, 4)))
	v3956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3952)), 0, 4)))
	F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v3955, v3956)
	mBase = m.M
	v3958 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3952)), 0, 4)))
	F___wrap_free(m, v3958)
	mBase = m.M
	F___wrap_free(m, v3952)
	mBase = m.M
	goto L950
L950:
	;
	v3961 = v3898
	v3968 = v3905
	v3972 = v3940
	v3976 = v3913
	v3984 = v3921
	goto L473
L951:
	;
	v3999 = v3961
	v4006 = v3968
	v4014 = v3976
	v4022 = v3984
	goto L472
L952:
	;
	F_dlfree(m, v3972)
	mBase = m.M
	goto L951
L953:
	;
	v3990 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v3990 == int32(0) {
		goto L952
	} else {
		goto L954
	}
L954:
	;
	v3994 = F_malloc_usable_size(m, v3972)
	mBase = m.M
	v3997 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v3994))
	goto L952
L955:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v4052)
	mBase = m.M
	v4054 = m.ExcPending
	if v4054 != 0 {
		goto L4
	} else {
		goto L958
	}
L956:
	;
	goto L957
L957:
	;
	v4055 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4033)), 120, 4)))
	if v4055 != 0 {
		goto L959
	} else {
		goto L960
	}
L958:
	;
	goto L957
L959:
	;
	v4056 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4055)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4055)), 32, 4))) = int32(0)
	v4062 = v4055
	goto L964
L960:
	;
	goto L961
L961:
	;
	v4194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4033)), 116, 4)))
	if v4194 == int32(0) {
		goto L995
	} else {
		goto L996
	}
L962:
	;
	goto L961
L963:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8701920), int32(356))
	mBase = m.M
	v4167 = m.ExcPending
	if v4167 != 0 {
		goto L4
	} else {
		goto L994
	}
L964:
	;
	v4085 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4062)), 32, 4)))
	v4086 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4062)), 0, 4)))
	switch v4086 {
	case 0:
		v4150 = v4085
		goto L966
	default:
		goto L963
	case 2:
		goto L968
	case 3:
		goto L969
	case 4, 5, 6:
		goto L967
	}
L965:
	;
	goto L962
L966:
	;
	if v4062 == int32(0) {
		goto L990
	} else {
		goto L991
	}
L967:
	;
	v4143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4062)), 24, 4)))
	if v4143 == int32(0) {
		v4150 = v4085
		goto L966
	} else {
		goto L988
	}
L968:
	;
	v4115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4062)), 12, 4)))
	if v4115 == int32(0) {
		v4150 = v4085
		goto L966
	} else {
		goto L979
	}
L969:
	;
	v4087 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4062)), 4, 4)))
	if v4087 == int32(0) {
		v4150 = v4085
		goto L966
	} else {
		goto L970
	}
L970:
	;
	v4090 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4087)), 0, 4)))
	if v4090 == int32(0) {
		goto L972
	} else {
		goto L973
	}
L971:
	;
	if v4087 == int32(0) {
		goto L976
	} else {
		goto L977
	}
L972:
	;
	F_dlfree(m, v4090)
	mBase = m.M
	goto L971
L973:
	;
	v4094 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v4094 == int32(0) {
		goto L972
	} else {
		goto L974
	}
L974:
	;
	v4098 = F_malloc_usable_size(m, v4090)
	mBase = m.M
	v4101 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v4098))
	goto L972
L975:
	;
	v4150 = v4085
	goto L966
L976:
	;
	F_dlfree(m, v4087)
	mBase = m.M
	goto L975
L977:
	;
	v4106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v4106 == int32(0) {
		goto L976
	} else {
		goto L978
	}
L978:
	;
	v4110 = F_malloc_usable_size(m, v4087)
	mBase = m.M
	v4113 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v4110))
	goto L976
L979:
	;
	v4118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4115)), 0, 4)))
	if v4118 == int32(0) {
		goto L981
	} else {
		goto L982
	}
L980:
	;
	if v4115 == int32(0) {
		goto L985
	} else {
		goto L986
	}
L981:
	;
	F_dlfree(m, v4118)
	mBase = m.M
	goto L980
L982:
	;
	v4122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v4122 == int32(0) {
		goto L981
	} else {
		goto L983
	}
L983:
	;
	v4126 = F_malloc_usable_size(m, v4118)
	mBase = m.M
	v4129 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v4126))
	goto L981
L984:
	;
	v4150 = v4085
	goto L966
L985:
	;
	F_dlfree(m, v4115)
	mBase = m.M
	goto L984
L986:
	;
	v4134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v4134 == int32(0) {
		goto L985
	} else {
		goto L987
	}
L987:
	;
	v4138 = F_malloc_usable_size(m, v4115)
	mBase = m.M
	v4141 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v4138))
	goto L985
L988:
	;
	v4146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4062)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4146)), 32, 4))) = v4085
	v4148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4062)), 24, 4)))
	v4150 = v4148
	goto L966
L989:
	;
	if v4150 != 0 {
		v4062 = v4150
		goto L964
	} else {
		goto L993
	}
L990:
	;
	F_dlfree(m, v4062)
	mBase = m.M
	goto L989
L991:
	;
	v4154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v4154 == int32(0) {
		goto L990
	} else {
		goto L992
	}
L992:
	;
	v4158 = F_malloc_usable_size(m, v4062)
	mBase = m.M
	v4161 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v4158))
	goto L990
L993:
	;
	goto L965
L994:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L995:
	;
	v4257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4033)), 140, 4)))
	if v4257 != 0 {
		goto L1002
	} else {
		goto L1003
	}
L996:
	;
	v4197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4194)), 4, 4)))
	v4198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4197)), 12, 4)))
	v4199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4198)), 8, 4)))
	if v4199 == int32(0) {
		goto L995
	} else {
		goto L997
	}
L997:
	;
	v4205 = v4199
	goto L998
L998:
	;
	v4228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4205)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v4198, v4205)
	mBase = m.M
	v4230 = m.ExcPending
	if v4230 != 0 {
		goto L4
	} else {
		goto L1000
	}
L999:
	;
	goto L995
L1000:
	;
	if v4228 != 0 {
		v4205 = v4228
		goto L998
	} else {
		goto L1001
	}
L1001:
	;
	goto L999
L1002:
	;
	v4261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4257)), 0, 4)))
	v4262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4257)), 4, 4)))
	v4264 = int32(0)
	v4265 = v4262
	goto L1006
L1003:
	;
	goto L1004
L1004:
	;
	v4391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4033)), 136, 4)))
	if v4391 != 0 {
		goto L1028
	} else {
		goto L1029
	}
L1005:
	;
	if v4264 != 0 {
		goto L1009
	} else {
		goto L1010
	}
L1006:
	;
	v4268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4265)), 4, 4)))
	if v4268 != v4261 {
		v4264 = v4268
		v4265 = v4268
		goto L1006
	} else {
		goto L1008
	}
L1007:
	;
	goto L1005
L1008:
	;
	goto L1007
L1009:
	;
	v4273 = v4264
	goto L1012
L1010:
	;
	goto L1011
L1011:
	;
	v4355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4257)), 4, 4)))
	v4356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4257)), 0, 4)))
	F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v4355, v4356)
	mBase = m.M
	v4358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4257)), 0, 4)))
	F___wrap_free(m, v4358)
	mBase = m.M
	F___wrap_free(m, v4257)
	mBase = m.M
	goto L1027
L1012:
	;
	v4296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4273)), 28, 4)))
	if v4296 != 0 {
		goto L1014
	} else {
		goto L1015
	}
L1013:
	;
	goto L1011
L1014:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4273)), 28, 4))) = int32(0)
	goto L1016
L1015:
	;
	goto L1016
L1016:
	;
	v4299 = F__Z15rbt_remove_nodeP8ib_rbt_tPK13ib_rbt_node_t(m, v4257, v4273)
	mBase = m.M
	v4300 = m.ExcPending
	if v4300 != 0 {
		goto L4
	} else {
		goto L1017
	}
L1017:
	;
	if v4299 == int32(0) {
		goto L1019
	} else {
		goto L1020
	}
L1018:
	;
	v4313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4033)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4033)), 112, 4))) = v4313 - int32(44)
	v4320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4257)), 0, 4)))
	v4321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4257)), 4, 4)))
	v4323 = int32(0)
	v4324 = v4321
	goto L1023
L1019:
	;
	F_dlfree(m, v4299)
	mBase = m.M
	goto L1018
L1020:
	;
	v4304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v4304 == int32(0) {
		goto L1019
	} else {
		goto L1021
	}
L1021:
	;
	v4308 = F_malloc_usable_size(m, v4299)
	mBase = m.M
	v4311 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v4308))
	goto L1019
L1022:
	;
	if v4323 != 0 {
		v4273 = v4323
		goto L1012
	} else {
		goto L1026
	}
L1023:
	;
	v4327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4324)), 4, 4)))
	if v4327 != v4320 {
		v4323 = v4327
		v4324 = v4327
		goto L1023
	} else {
		goto L1025
	}
L1024:
	;
	goto L1022
L1025:
	;
	goto L1024
L1026:
	;
	goto L1013
L1027:
	;
	v4361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4033)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4033)), 112, 4))) = v4361 - int32(68)
	goto L1004
L1028:
	;
	v4395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4391)), 0, 4)))
	v4396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4391)), 4, 4)))
	v4398 = int32(0)
	v4399 = v4396
	goto L1032
L1029:
	;
	goto L1030
L1030:
	;
	v4525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4033)), 216, 4)))
	if v4525 != 0 {
		goto L1054
	} else {
		goto L1055
	}
L1031:
	;
	if v4398 != 0 {
		goto L1035
	} else {
		goto L1036
	}
L1032:
	;
	v4402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4399)), 4, 4)))
	if v4402 != v4395 {
		v4398 = v4402
		v4399 = v4402
		goto L1032
	} else {
		goto L1034
	}
L1033:
	;
	goto L1031
L1034:
	;
	goto L1033
L1035:
	;
	v4407 = v4398
	goto L1038
L1036:
	;
	goto L1037
L1037:
	;
	v4489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4391)), 4, 4)))
	v4490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4391)), 0, 4)))
	F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v4489, v4490)
	mBase = m.M
	v4492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4391)), 0, 4)))
	F___wrap_free(m, v4492)
	mBase = m.M
	F___wrap_free(m, v4391)
	mBase = m.M
	goto L1053
L1038:
	;
	v4430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4407)), 28, 4)))
	if v4430 != 0 {
		goto L1040
	} else {
		goto L1041
	}
L1039:
	;
	goto L1037
L1040:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4407)), 28, 4))) = int32(0)
	goto L1042
L1041:
	;
	goto L1042
L1042:
	;
	v4433 = F__Z15rbt_remove_nodeP8ib_rbt_tPK13ib_rbt_node_t(m, v4391, v4407)
	mBase = m.M
	v4434 = m.ExcPending
	if v4434 != 0 {
		goto L4
	} else {
		goto L1043
	}
L1043:
	;
	if v4433 == int32(0) {
		goto L1045
	} else {
		goto L1046
	}
L1044:
	;
	v4447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4033)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4033)), 112, 4))) = v4447 - int32(44)
	v4454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4391)), 0, 4)))
	v4455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4391)), 4, 4)))
	v4457 = int32(0)
	v4458 = v4455
	goto L1049
L1045:
	;
	F_dlfree(m, v4433)
	mBase = m.M
	goto L1044
L1046:
	;
	v4438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v4438 == int32(0) {
		goto L1045
	} else {
		goto L1047
	}
L1047:
	;
	v4442 = F_malloc_usable_size(m, v4433)
	mBase = m.M
	v4445 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v4442))
	goto L1045
L1048:
	;
	if v4457 != 0 {
		v4407 = v4457
		goto L1038
	} else {
		goto L1052
	}
L1049:
	;
	v4461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4458)), 4, 4)))
	if v4461 != v4454 {
		v4457 = v4461
		v4458 = v4461
		goto L1049
	} else {
		goto L1051
	}
L1050:
	;
	goto L1048
L1051:
	;
	goto L1050
L1052:
	;
	goto L1039
L1053:
	;
	v4495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4033)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4033)), 112, 4))) = v4495 - int32(68)
	goto L1030
L1054:
	;
	v4529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4525)), 0, 4)))
	v4530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4525)), 4, 4)))
	v4532 = int32(0)
	v4533 = v4530
	goto L1058
L1055:
	;
	goto L1056
L1056:
	;
	v4664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4033)), 220, 4)))
	if v4664 != 0 {
		goto L1086
	} else {
		goto L1087
	}
L1057:
	;
	if v4532 != 0 {
		goto L1061
	} else {
		goto L1062
	}
L1058:
	;
	v4536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4533)), 4, 4)))
	if v4536 != v4529 {
		v4532 = v4536
		v4533 = v4536
		goto L1058
	} else {
		goto L1060
	}
L1059:
	;
	goto L1057
L1060:
	;
	goto L1059
L1061:
	;
	v4541 = v4532
	goto L1064
L1062:
	;
	goto L1063
L1063:
	;
	v4631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4033)), 216, 4)))
	v4632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4631)), 4, 4)))
	v4633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4631)), 0, 4)))
	F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v4632, v4633)
	mBase = m.M
	v4635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4631)), 0, 4)))
	F___wrap_free(m, v4635)
	mBase = m.M
	F___wrap_free(m, v4631)
	mBase = m.M
	goto L1085
L1064:
	;
	v4564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4541)), 28, 4)))
	v4565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4564)), 4, 4)))
	v4566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4564)), 0, 4)))
	F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v4565, v4566)
	mBase = m.M
	v4568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4564)), 0, 4)))
	F___wrap_free(m, v4568)
	mBase = m.M
	F___wrap_free(m, v4564)
	mBase = m.M
	goto L1066
L1065:
	;
	goto L1063
L1066:
	;
	v4571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4033)), 216, 4)))
	if v4541 == int32(0) {
		goto L1068
	} else {
		goto L1069
	}
L1067:
	;
	if v4604 != 0 {
		v4541 = v4604
		goto L1064
	} else {
		goto L1084
	}
L1068:
	;
	v4604 = int32(0)
	goto L1067
L1069:
	;
	goto L1070
L1070:
	;
	v4577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4541)), 8, 4)))
	v4578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4571)), 0, 4)))
	if v4577 == v4578 {
		goto L1072
	} else {
		goto L1073
	}
L1071:
	;
	v4604 = v4596
	goto L1067
L1072:
	;
	v4580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4571)), 4, 4)))
	v4582 = v4541
	goto L1075
L1073:
	;
	goto L1074
L1074:
	;
	v4592 = v4577
	goto L1081
L1075:
	;
	v4585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4582)), 12, 4)))
	if v4580 == v4585 {
		goto L1077
	} else {
		goto L1078
	}
L1076:
	;
	v4596 = v4585
	goto L1071
L1077:
	;
	v4604 = int32(0)
	goto L1067
L1078:
	;
	goto L1079
L1079:
	;
	v4588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4585)), 8, 4)))
	if v4582 == v4588 {
		v4582 = v4585
		goto L1075
	} else {
		goto L1080
	}
L1080:
	;
	goto L1076
L1081:
	;
	v4594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4592)), 4, 4)))
	if v4594 != v4578 {
		v4592 = v4594
		goto L1081
	} else {
		goto L1083
	}
L1082:
	;
	v4596 = v4592
	goto L1071
L1083:
	;
	goto L1082
L1084:
	;
	goto L1065
L1085:
	;
	goto L1056
L1086:
	;
	v4665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4664)), 4, 4)))
	v4666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4664)), 0, 4)))
	F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v4665, v4666)
	mBase = m.M
	v4668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4664)), 0, 4)))
	F___wrap_free(m, v4668)
	mBase = m.M
	F___wrap_free(m, v4664)
	mBase = m.M
	goto L1089
L1087:
	;
	goto L1088
L1088:
	;
	v4671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4033)), 140, 4)))
	if v4671 == int32(0) {
		goto L1090
	} else {
		goto L1091
	}
L1089:
	;
	goto L1088
L1090:
	;
	v4674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4033)), 128, 4)))
	if v4674 != 0 {
		goto L1093
	} else {
		goto L1094
	}
L1091:
	;
	goto L1092
L1092:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8551155), int32(8704731), int32(3809))
	mBase = m.M
	v4784 = m.ExcPending
	if v4784 != 0 {
		goto L4
	} else {
		goto L1119
	}
L1093:
	;
	v4675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4674)), 4, 4)))
	v4676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4674)), 0, 4)))
	F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v4675, v4676)
	mBase = m.M
	v4678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4674)), 0, 4)))
	F___wrap_free(m, v4678)
	mBase = m.M
	F___wrap_free(m, v4674)
	mBase = m.M
	goto L1096
L1094:
	;
	goto L1095
L1095:
	;
	v4681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4033)), 132, 4)))
	if v4681 != 0 {
		goto L1097
	} else {
		goto L1098
	}
L1096:
	;
	goto L1095
L1097:
	;
	v4682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4681)), 0, 4)))
	if v4682 != 0 {
		goto L1100
	} else {
		goto L1101
	}
L1098:
	;
	goto L1099
L1099:
	;
	v4709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4033)), 16, 4)))
	if v4709 == int32(0) {
		goto L1111
	} else {
		goto L1112
	}
L1100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4681)), 4, 4))) = v4682
	if v4682 == int32(0) {
		goto L1104
	} else {
		goto L1105
	}
L1101:
	;
	goto L1102
L1102:
	;
	if v4681 == int32(0) {
		goto L1108
	} else {
		goto L1109
	}
L1103:
	;
	goto L1102
L1104:
	;
	F_dlfree(m, v4682)
	mBase = m.M
	goto L1103
L1105:
	;
	v4687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v4687 == int32(0) {
		goto L1104
	} else {
		goto L1106
	}
L1106:
	;
	v4691 = F_malloc_usable_size(m, v4682)
	mBase = m.M
	v4694 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v4691))
	goto L1104
L1107:
	;
	goto L1099
L1108:
	;
	F_dlfree(m, v4681)
	mBase = m.M
	goto L1107
L1109:
	;
	v4699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v4699 == int32(0) {
		goto L1108
	} else {
		goto L1110
	}
L1110:
	;
	v4703 = F_malloc_usable_size(m, v4681)
	mBase = m.M
	v4706 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v4703))
	goto L1108
L1111:
	;
	base.MemoryFill(m, v4033+int32(16), int32(0), int32(216))
	F__ZN5trx_t4freeEv(m, v4049)
	mBase = m.M
	v4776 = m.ExcPending
	if v4776 != 0 {
		goto L4
	} else {
		goto L1118
	}
L1112:
	;
	v4712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4709)), 8, 4)))
	if v4712 == int32(0) {
		goto L1111
	} else {
		goto L1113
	}
L1113:
	;
	v4718 = v4712
	goto L1114
L1114:
	;
	v4741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4718)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v4709, v4718)
	mBase = m.M
	v4743 = m.ExcPending
	if v4743 != 0 {
		goto L4
	} else {
		goto L1116
	}
L1115:
	;
	goto L1111
L1116:
	;
	if v4741 != 0 {
		v4718 = v4741
		goto L1114
	} else {
		goto L1117
	}
L1117:
	;
	goto L1115
L1118:
	;
	m.G0 = v4033 + int32(272)
	goto L51
L1119:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L1120:
	;
	v4785 = int32(0)
	v4788 = F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m, v4027, v4785, v4785)
	mBase = m.M
	v4789 = m.ExcPending
	if v4789 != 0 {
		goto L4
	} else {
		goto L1123
	}
L1121:
	;
	goto L1122
L1122:
	;
	v4796 = F_my_malloc(m, int32(16), int32(0))
	mBase = m.M
	v4797 = m.ExcPending
	if v4797 != 0 {
		goto L4
	} else {
		goto L1125
	}
L1123:
	;
	v4790 = int32(0)
	F_my_error(m, v4788, v4790, v4790)
	mBase = m.M
	v4793 = m.ExcPending
	if v4793 != 0 {
		goto L4
	} else {
		goto L1124
	}
L1124:
	;
	v4812 = v4785
	v4824 = v4041
	goto L6
L1125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4796)), 4, 4))) = int32(16878068)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4796)), 0, 4))) = int32(16877192)
	v4802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4026)), 1580, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4796)), 8, 4))) = v4802
	v4804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4041)), 8236, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4796)), 12, 4))) = v4804
	v4806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4026)), 1580, 4)))
	v4807 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4806)), 188, 1))) = uint8(v4807)
	v4812 = v4796
	v4824 = v4041
	goto L6
}

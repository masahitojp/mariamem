package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN14Sql_cmd_delete13execute_innerEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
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
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int64
	_ = v149
	var v150 int32
	_ = v150
	var v151 int64
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int64
	_ = v156
	var v160 int32
	_ = v160
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int64
	_ = v230
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int64
	_ = v286
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v329 int64
	_ = v329
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v380 int32
	_ = v380
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v406 int32
	_ = v406
	var v411 int64
	_ = v411
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int64
	_ = v423
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int64
	_ = v444
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v454 int64
	_ = v454
	var v455 int32
	_ = v455
	var v463 int32
	_ = v463
	var v465 int64
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v473 int32
	_ = v473
	var v475 int64
	_ = v475
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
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
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v519 int32
	_ = v519
	var v520 int64
	_ = v520
	var v525 int64
	_ = v525
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v558 int32
	_ = v558
	var v563 int32
	_ = v563
	var v566 int32
	_ = v566
	var v567 int64
	_ = v567
	var v568 int64
	_ = v568
	var v569 int64
	_ = v569
	var v572 int64
	_ = v572
	var v574 int64
	_ = v574
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v578 int64
	_ = v578
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v588 int32
	_ = v588
	var v597 int32
	_ = v597
	var v600 int32
	_ = v600
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v607 int32
	_ = v607
	var v611 int32
	_ = v611
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v619 int32
	_ = v619
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v645 int32
	_ = v645
	var v647 int32
	_ = v647
	var v651 int32
	_ = v651
	var v654 int32
	_ = v654
	var v667 int32
	_ = v667
	var v679 int64
	_ = v679
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v692 int64
	_ = v692
	var v694 int32
	_ = v694
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v704 int64
	_ = v704
	var v707 int32
	_ = v707
	var v710 int64
	_ = v710
	var v714 int32
	_ = v714
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v723 int32
	_ = v723
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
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
	var v757 int32
	_ = v757
	var v758 int64
	_ = v758
	var v763 int64
	_ = v763
	var v770 int32
	_ = v770
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v775 int32
	_ = v775
	var v784 int32
	_ = v784
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v789 int32
	_ = v789
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v796 int32
	_ = v796
	var v801 int32
	_ = v801
	var v804 int32
	_ = v804
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v813 int32
	_ = v813
	var v816 int32
	_ = v816
	var v817 int64
	_ = v817
	var v819 int32
	_ = v819
	var v823 int32
	_ = v823
	var v824 int32
	_ = v824
	var v825 int32
	_ = v825
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v831 int32
	_ = v831
	var v834 int32
	_ = v834
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v845 int32
	_ = v845
	var v849 int32
	_ = v849
	var v851 int64
	_ = v851
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v864 int32
	_ = v864
	var v865 int64
	_ = v865
	var v868 int32
	_ = v868
	var v872 int32
	_ = v872
	var v873 int64
	_ = v873
	var v875 int32
	_ = v875
	var v876 int64
	_ = v876
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v888 int64
	_ = v888
	var v892 int32
	_ = v892
	var v897 int32
	_ = v897
	var v899 int32
	_ = v899
	var v902 int32
	_ = v902
	var v905 int64
	_ = v905
	var v906 int64
	_ = v906
	var v911 int64
	_ = v911
	var v914 int64
	_ = v914
	var v921 int32
	_ = v921
	var v922 int64
	_ = v922
	var v923 int64
	_ = v923
	var v930 int32
	_ = v930
	var v931 int32
	_ = v931
	var v935 int32
	_ = v935
	var v936 int32
	_ = v936
	var v941 int32
	_ = v941
	var v948 int32
	_ = v948
	var v950 int32
	_ = v950
	var v954 int32
	_ = v954
	var v957 int32
	_ = v957
	var v962 int32
	_ = v962
	var v963 int32
	_ = v963
	var v965 int32
	_ = v965
	var v966 int32
	_ = v966
	var v968 int32
	_ = v968
	var v974 int64
	_ = v974
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v982 int32
	_ = v982
	var v985 int32
	_ = v985
	var v997 int32
	_ = v997
	var v1000 int32
	_ = v1000
	var v1003 int32
	_ = v1003
	var v1004 int32
	_ = v1004
	var v1005 int64
	_ = v1005
	var v1006 int32
	_ = v1006
	var v1007 int64
	_ = v1007
	var v1011 int32
	_ = v1011
	var v1012 int32
	_ = v1012
	var v1013 int32
	_ = v1013
	var v1014 int32
	_ = v1014
	var v1015 int32
	_ = v1015
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1018 int32
	_ = v1018
	var v1022 int32
	_ = v1022
	var v1023 int32
	_ = v1023
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1026 int32
	_ = v1026
	var v1029 int64
	_ = v1029
	var v1033 int32
	_ = v1033
	var v1034 int32
	_ = v1034
	var v1035 int32
	_ = v1035
	var v1037 int32
	_ = v1037
	var v1039 int32
	_ = v1039
	var v1044 int32
	_ = v1044
	var v1047 int64
	_ = v1047
	var v1059 int32
	_ = v1059
	var v1060 int32
	_ = v1060
	var v1061 int32
	_ = v1061
	var v1062 int32
	_ = v1062
	var v1065 int32
	_ = v1065
	var v1066 int32
	_ = v1066
	var v1070 int32
	_ = v1070
	var v1071 int32
	_ = v1071
	var v1075 int32
	_ = v1075
	var v1078 int32
	_ = v1078
	var v1079 int64
	_ = v1079
	var v1085 int32
	_ = v1085
	var v1091 int32
	_ = v1091
	var v1093 int32
	_ = v1093
	var v1097 int32
	_ = v1097
	var v1103 int32
	_ = v1103
	var v1106 int32
	_ = v1106
	var v1107 int32
	_ = v1107
	var v1108 int32
	_ = v1108
	var v1111 int32
	_ = v1111
	var v1112 int32
	_ = v1112
	var v1113 int32
	_ = v1113
	var v1114 int32
	_ = v1114
	var v1119 int32
	_ = v1119
	var v1122 int32
	_ = v1122
	var v1125 int32
	_ = v1125
	var v1128 int32
	_ = v1128
	var v1131 int32
	_ = v1131
	var v1132 int32
	_ = v1132
	var v1133 int32
	_ = v1133
	var v1137 int32
	_ = v1137
	var v1140 int32
	_ = v1140
	var v1141 int32
	_ = v1141
	var v1143 int32
	_ = v1143
	var v1145 int32
	_ = v1145
	var v1147 int32
	_ = v1147
	var v1149 int32
	_ = v1149
	var v1150 int32
	_ = v1150
	var v1151 int32
	_ = v1151
	var v1152 int32
	_ = v1152
	var v1154 int32
	_ = v1154
	var v1157 int32
	_ = v1157
	var v1159 int32
	_ = v1159
	var v1160 int32
	_ = v1160
	var v1162 int32
	_ = v1162
	var v1163 int32
	_ = v1163
	var v1164 int32
	_ = v1164
	var v1166 int32
	_ = v1166
	var v1169 int32
	_ = v1169
	var v1171 int32
	_ = v1171
	var v1172 int32
	_ = v1172
	var v1173 int32
	_ = v1173
	var v1174 int32
	_ = v1174
	var v1176 int32
	_ = v1176
	var v1179 int32
	_ = v1179
	var v1180 int32
	_ = v1180
	var v1181 int32
	_ = v1181
	var v1182 int32
	_ = v1182
	var v1187 int32
	_ = v1187
	var v1188 int32
	_ = v1188
	var v1189 int32
	_ = v1189
	var v1190 int32
	_ = v1190
	var v1194 int32
	_ = v1194
	var v1199 int32
	_ = v1199
	var v1200 int32
	_ = v1200
	var v1201 int32
	_ = v1201
	var v1205 int32
	_ = v1205
	var v1206 int32
	_ = v1206
	var v1207 int32
	_ = v1207
	var v1208 int32
	_ = v1208
	var v1211 int32
	_ = v1211
	var v1216 int32
	_ = v1216
	var v1217 int32
	_ = v1217
	var v1218 int32
	_ = v1218
	var v1219 int64
	_ = v1219
	var v1223 int32
	_ = v1223
	var v1224 int32
	_ = v1224
	var v1225 int32
	_ = v1225
	var v1230 int32
	_ = v1230
	var v1232 int32
	_ = v1232
	var v1233 int32
	_ = v1233
	var v1239 int32
	_ = v1239
	var v1241 int32
	_ = v1241
	var v1242 int32
	_ = v1242
	var v1243 int32
	_ = v1243
	var v1245 int32
	_ = v1245
	var v1246 int32
	_ = v1246
	var v1249 int64
	_ = v1249
	var v1267 int64
	_ = v1267
	var v1291 int32
	_ = v1291
	var v1292 int32
	_ = v1292
	var v1293 int32
	_ = v1293
	var v1295 int32
	_ = v1295
	var v1296 int32
	_ = v1296
	var v1297 int32
	_ = v1297
	var v1300 int32
	_ = v1300
	var v1301 int32
	_ = v1301
	var v1304 int32
	_ = v1304
	var v1305 int32
	_ = v1305
	var v1306 int32
	_ = v1306
	var v1307 int32
	_ = v1307
	var v1309 int32
	_ = v1309
	var v1310 int32
	_ = v1310
	var v1311 int32
	_ = v1311
	var v1312 int32
	_ = v1312
	var v1315 int32
	_ = v1315
	var v1316 int32
	_ = v1316
	var v1319 int32
	_ = v1319
	var v1320 int32
	_ = v1320
	var v1325 int32
	_ = v1325
	var v1326 int32
	_ = v1326
	var v1327 int32
	_ = v1327
	var v1330 int32
	_ = v1330
	var v1333 int64
	_ = v1333
	var v1344 int32
	_ = v1344
	var v1345 int32
	_ = v1345
	var v1346 int32
	_ = v1346
	var v1347 int32
	_ = v1347
	var v1348 int32
	_ = v1348
	var v1351 int32
	_ = v1351
	var v1352 int32
	_ = v1352
	var v1355 int32
	_ = v1355
	var v1361 int32
	_ = v1361
	var v1362 int32
	_ = v1362
	var v1377 int32
	_ = v1377
	var v1404 int32
	_ = v1404
	var v1405 int32
	_ = v1405
	var v1408 int32
	_ = v1408
	var v1411 int32
	_ = v1411
	var v1412 int32
	_ = v1412
	var v1413 int32
	_ = v1413
	var v1414 int32
	_ = v1414
	var v1415 int32
	_ = v1415
	var v1416 int32
	_ = v1416
	var v1417 int64
	_ = v1417
	var v1422 int32
	_ = v1422
	var v1423 int32
	_ = v1423
	var v1424 int32
	_ = v1424
	var v1428 int32
	_ = v1428
	var v1429 int32
	_ = v1429
	var v1430 int32
	_ = v1430
	var v1434 int32
	_ = v1434
	var v1435 int32
	_ = v1435
	var v1436 int32
	_ = v1436
	var v1438 int32
	_ = v1438
	var v1439 int32
	_ = v1439
	var v1441 int64
	_ = v1441
	var v1445 int32
	_ = v1445
	var v1446 int32
	_ = v1446
	var v1448 int32
	_ = v1448
	var v1450 int32
	_ = v1450
	var v1453 int32
	_ = v1453
	var v1454 int32
	_ = v1454
	var v1470 int32
	_ = v1470
	var v1477 int64
	_ = v1477
	var v1497 int32
	_ = v1497
	var v1498 int32
	_ = v1498
	var v1499 int32
	_ = v1499
	var v1501 int32
	_ = v1501
	var v1502 int32
	_ = v1502
	var v1503 int32
	_ = v1503
	var v1506 int32
	_ = v1506
	var v1507 int32
	_ = v1507
	var v1508 int32
	_ = v1508
	var v1513 int32
	_ = v1513
	var v1514 int32
	_ = v1514
	var v1515 int32
	_ = v1515
	var v1518 int32
	_ = v1518
	var v1520 int32
	_ = v1520
	var v1524 int32
	_ = v1524
	var v1529 int32
	_ = v1529
	var v1530 int32
	_ = v1530
	var v1531 int32
	_ = v1531
	var v1535 int32
	_ = v1535
	var v1536 int32
	_ = v1536
	var v1537 int32
	_ = v1537
	var v1538 int32
	_ = v1538
	var v1539 int32
	_ = v1539
	var v1543 int32
	_ = v1543
	var v1545 int32
	_ = v1545
	var v1551 int32
	_ = v1551
	var v1555 int32
	_ = v1555
	var v1556 int32
	_ = v1556
	var v1557 int32
	_ = v1557
	var v1558 int64
	_ = v1558
	var v1559 int32
	_ = v1559
	var v1560 int32
	_ = v1560
	var v1561 int32
	_ = v1561
	var v1562 int32
	_ = v1562
	var v1563 int64
	_ = v1563
	var v1564 int32
	_ = v1564
	var v1565 int32
	_ = v1565
	var v1566 int32
	_ = v1566
	var v1567 int32
	_ = v1567
	var v1568 int32
	_ = v1568
	var v1569 int64
	_ = v1569
	var v1570 int32
	_ = v1570
	var v1571 int32
	_ = v1571
	var v1572 int32
	_ = v1572
	var v1573 int32
	_ = v1573
	var v1574 int64
	_ = v1574
	var v1575 int32
	_ = v1575
	var v1576 int32
	_ = v1576
	var v1577 int32
	_ = v1577
	var v1579 int32
	_ = v1579
	var v1580 int32
	_ = v1580
	var v1583 int32
	_ = v1583
	var v1584 int32
	_ = v1584
	var v1586 int32
	_ = v1586
	var v1590 int32
	_ = v1590
	var v1591 int32
	_ = v1591
	var v1592 int32
	_ = v1592
	var v1593 int32
	_ = v1593
	var v1594 int64
	_ = v1594
	var v1595 int32
	_ = v1595
	var v1596 int32
	_ = v1596
	var v1597 int32
	_ = v1597
	var v1599 int32
	_ = v1599
	var v1603 int32
	_ = v1603
	var v1605 int32
	_ = v1605
	var v1606 int32
	_ = v1606
	var v1607 int32
	_ = v1607
	var v1608 int32
	_ = v1608
	var v1609 int32
	_ = v1609
	var v1612 int32
	_ = v1612
	var v1613 int32
	_ = v1613
	var v1614 int32
	_ = v1614
	var v1618 int32
	_ = v1618
	var v1620 int32
	_ = v1620
	var v1621 int32
	_ = v1621
	var v1622 int32
	_ = v1622
	var v1623 int32
	_ = v1623
	var v1624 int32
	_ = v1624
	var v1625 int32
	_ = v1625
	var v1626 int32
	_ = v1626
	var v1627 int32
	_ = v1627
	var v1631 int32
	_ = v1631
	var v1632 int32
	_ = v1632
	var v1636 int32
	_ = v1636
	var v1637 int32
	_ = v1637
	var v1638 int32
	_ = v1638
	var v1639 int32
	_ = v1639
	var v1640 int32
	_ = v1640
	var v1641 int32
	_ = v1641
	var v1642 int32
	_ = v1642
	var v1644 int32
	_ = v1644
	var v1645 int32
	_ = v1645
	var v1646 int32
	_ = v1646
	var v1648 int32
	_ = v1648
	var v1649 int32
	_ = v1649
	var v1650 int32
	_ = v1650
	var v1651 int32
	_ = v1651
	var v1652 int32
	_ = v1652
	var v1656 int32
	_ = v1656
	var v1657 int32
	_ = v1657
	var v1658 int32
	_ = v1658
	var v1663 int32
	_ = v1663
	var v1676 int32
	_ = v1676
	var v1678 int32
	_ = v1678
	var v1683 int32
	_ = v1683
	var v1684 int32
	_ = v1684
	var v1687 int32
	_ = v1687
	var v1688 int32
	_ = v1688
	var v1689 int32
	_ = v1689
	var v1690 int32
	_ = v1690
	var v1693 int32
	_ = v1693
	var v1694 int32
	_ = v1694
	var v1696 int32
	_ = v1696
	var v1697 int32
	_ = v1697
	var v1703 int32
	_ = v1703
	var v1704 int32
	_ = v1704
	var v1717 int32
	_ = v1717
	var v1719 int32
	_ = v1719
	var v1733 int64
	_ = v1733
	var v1737 int32
	_ = v1737
	var v1742 int32
	_ = v1742
	var v1745 int32
	_ = v1745
	var v1746 int32
	_ = v1746
	var v1749 int64
	_ = v1749
	var v1755 int32
	_ = v1755
	var v1756 int32
	_ = v1756
	var v1757 int32
	_ = v1757
	var v1762 int32
	_ = v1762
	var v1763 int32
	_ = v1763
	var v1765 int32
	_ = v1765
	var v1766 int32
	_ = v1766
	var v1767 int32
	_ = v1767
	var v1796 int32
	_ = v1796
	var v1802 int64
	_ = v1802
	var v1812 int32
	_ = v1812
	var v1813 int32
	_ = v1813
	var v1817 int32
	_ = v1817
	var v1818 int32
	_ = v1818
	var v1819 int32
	_ = v1819
	var v1821 int32
	_ = v1821
	var v1835 int32
	_ = v1835
	var v1836 int32
	_ = v1836
	var v1845 int32
	_ = v1845
	var v1846 int32
	_ = v1846
	var v1848 int32
	_ = v1848
	var v1849 int32
	_ = v1849
	var v1852 int32
	_ = v1852
	var v1875 int32
	_ = v1875
	var v1878 int32
	_ = v1878
	var v1879 int32
	_ = v1879
	var v1886 int32
	_ = v1886
	var v1887 int32
	_ = v1887
	var v1888 int32
	_ = v1888
	var v1889 int32
	_ = v1889
	var v1890 int32
	_ = v1890
	var v1893 int32
	_ = v1893
	var v1896 int32
	_ = v1896
	var v1898 int32
	_ = v1898
	var v1899 int32
	_ = v1899
	var v1901 int32
	_ = v1901
	var v1908 int64
	_ = v1908
	var v1915 int32
	_ = v1915
	var v1916 int32
	_ = v1916
	var v1917 int32
	_ = v1917
	var v1919 int32
	_ = v1919
	var v1922 int32
	_ = v1922
	var v1924 int32
	_ = v1924
	var v1925 int32
	_ = v1925
	var v1926 int32
	_ = v1926
	var v1927 int32
	_ = v1927
	var v1929 int32
	_ = v1929
	var v1930 int32
	_ = v1930
	var v1936 int32
	_ = v1936
	var v1938 int64
	_ = v1938
	var v1939 int64
	_ = v1939
	var v1941 int64
	_ = v1941
	var v1945 int32
	_ = v1945
	var v1953 int32
	_ = v1953
	var v1954 int32
	_ = v1954
	var v1957 int32
	_ = v1957
	var v1960 int32
	_ = v1960
	var v1963 int32
	_ = v1963
	var v1967 int32
	_ = v1967
	var v1983 int64
	_ = v1983
	var v1988 int32
	_ = v1988
	var v1989 int32
	_ = v1989
	var v1990 int32
	_ = v1990
	var v1991 int32
	_ = v1991
	var v1996 int32
	_ = v1996
	var v1997 int32
	_ = v1997
	var v1998 int32
	_ = v1998
	var v1999 int32
	_ = v1999
	var v2000 int32
	_ = v2000
	var v2004 int32
	_ = v2004
	var v2005 int32
	_ = v2005
	var v2006 int32
	_ = v2006
	var v2012 int32
	_ = v2012
	var v2014 int32
	_ = v2014
	var v2015 int64
	_ = v2015
	var v2018 int32
	_ = v2018
	var v2019 int32
	_ = v2019
	var v2021 int32
	_ = v2021
	var v2024 int32
	_ = v2024
	var v2027 int32
	_ = v2027
	var v2028 int32
	_ = v2028
	var v2029 int32
	_ = v2029
	var v2035 int32
	_ = v2035
	var v2038 int32
	_ = v2038
	var v2039 int32
	_ = v2039
	var v2046 int32
	_ = v2046
	var v2047 int32
	_ = v2047
	var v2051 int32
	_ = v2051
	var v2056 int32
	_ = v2056
	var v2057 int32
	_ = v2057
	var v2058 int32
	_ = v2058
	var v2061 int32
	_ = v2061
	var v2069 int32
	_ = v2069
	var v2070 int32
	_ = v2070
	var v2072 int32
	_ = v2072
	var v2075 int32
	_ = v2075
	var v2076 int32
	_ = v2076
	var v2078 int32
	_ = v2078
	var v2079 int32
	_ = v2079
	var v2083 int32
	_ = v2083
	var v2089 int32
	_ = v2089
	var v2093 int32
	_ = v2093
	var v2094 int32
	_ = v2094
	var v2098 int32
	_ = v2098
	var v2099 int32
	_ = v2099
	var v2100 int32
	_ = v2100
	var v2107 int32
	_ = v2107
	var v2108 int32
	_ = v2108
	var v2110 int32
	_ = v2110
	var v2111 int32
	_ = v2111
	var v2112 int32
	_ = v2112
	var v2113 int64
	_ = v2113
	var v2126 int32
	_ = v2126
	var v2127 int32
	_ = v2127
	var v2128 int32
	_ = v2128
	var v2131 int32
	_ = v2131
	var v2134 int32
	_ = v2134
	var v2135 int32
	_ = v2135
	var v2141 int32
	_ = v2141
	var v2144 int32
	_ = v2144
	var v2145 int32
	_ = v2145
	var v2146 int32
	_ = v2146
	var v2147 int32
	_ = v2147
	var v2154 int32
	_ = v2154
	var v2155 int32
	_ = v2155
	var v2158 int32
	_ = v2158
	var v2162 int64
	_ = v2162
	var v2164 int32
	_ = v2164
	var v2167 int32
	_ = v2167
	var v2168 int32
	_ = v2168
	var v2169 int32
	_ = v2169
	var v2170 int32
	_ = v2170
	var v2171 int32
	_ = v2171
	var v2172 int64
	_ = v2172
	var v2173 int64
	_ = v2173
	var v2177 int64
	_ = v2177
	var v2181 int64
	_ = v2181
	var v2184 int32
	_ = v2184
	var v2185 int32
	_ = v2185
	var v2186 int32
	_ = v2186
	var v2189 int32
	_ = v2189
	var v2190 int32
	_ = v2190
	var v2194 int32
	_ = v2194
	var v2198 int32
	_ = v2198
	var v2201 int64
	_ = v2201
	var v2206 int32
	_ = v2206
	var v2207 int32
	_ = v2207
	var v2212 int32
	_ = v2212
	var v2213 int32
	_ = v2213
	var v2214 int32
	_ = v2214
	var v2215 int32
	_ = v2215
	var v2216 int32
	_ = v2216
	var v2218 int32
	_ = v2218
	var v2219 int32
	_ = v2219
	var v2223 int32
	_ = v2223
	var v2224 int32
	_ = v2224
	var v2228 int32
	_ = v2228
	var v2231 int32
	_ = v2231
	var v2234 int32
	_ = v2234
	var v2238 int32
	_ = v2238
	var v2245 int32
	_ = v2245
	var v2246 int32
	_ = v2246
	var v2247 int32
	_ = v2247
	var v2248 int32
	_ = v2248
	var v2251 int32
	_ = v2251
	var v2252 int32
	_ = v2252
	var v2253 int32
	_ = v2253
	var v2257 int32
	_ = v2257
	var v2264 int32
	_ = v2264
	var v2265 int32
	_ = v2265
	var v2266 int32
	_ = v2266
	var v2270 int32
	_ = v2270
	var v2276 int32
	_ = v2276
	var v2280 int32
	_ = v2280
	var v2283 int32
	_ = v2283
	var v2290 int32
	_ = v2290
	var v2313 int32
	_ = v2313
	var v2314 int32
	_ = v2314
	var v2318 int32
	_ = v2318
	var v2322 int32
	_ = v2322
	var v2325 int64
	_ = v2325
	var v2329 int32
	_ = v2329
	var v2330 int32
	_ = v2330
	var v2335 int32
	_ = v2335
	var v2336 int32
	_ = v2336
	var v2341 int32
	_ = v2341
	var v2342 int32
	_ = v2342
	var v2343 int32
	_ = v2343
	var v2346 int32
	_ = v2346
	var v2347 int32
	_ = v2347
	var v2349 int32
	_ = v2349
	var v2386 int32
	_ = v2386
	var v2387 int64
	_ = v2387
	var v2393 int32
	_ = v2393
	var v2399 int32
	_ = v2399
	var v2401 int32
	_ = v2401
	var v2402 int32
	_ = v2402
	var v2403 int32
	_ = v2403
	var v2406 int32
	_ = v2406
	var v2415 int32
	_ = v2415
	var v2448 int32
	_ = v2448
	var v2454 int32
	_ = v2454
	var v2494 int32
	_ = v2494
	var v2495 int32
	_ = v2495
	var v2496 int32
	_ = v2496
	var v2500 int32
	_ = v2500
	var v2501 int32
	_ = v2501
	var v2502 int32
	_ = v2502
	var v2503 int32
	_ = v2503
	var v2505 int32
	_ = v2505
	var v2506 int32
	_ = v2506
	var v2507 int32
	_ = v2507
	var v2510 int32
	_ = v2510
	var v2511 int32
	_ = v2511
	var v2514 int32
	_ = v2514
	var v2515 int32
	_ = v2515
	var v2516 int32
	_ = v2516
	var v2518 int32
	_ = v2518
	var v2519 int32
	_ = v2519
	var v2520 int32
	_ = v2520
	var v2523 int32
	_ = v2523
	var v2528 int32
	_ = v2528
	var v2533 int32
	_ = v2533
	var v2534 int32
	_ = v2534
	var v2571 int32
	_ = v2571
	var v2572 int64
	_ = v2572
	var v2577 int32
	_ = v2577
	var v2582 int32
	_ = v2582
	var v2587 int32
	_ = v2587
	var v2589 int32
	_ = v2589
	var v2594 int32
	_ = v2594
	var v2597 int64
	_ = v2597
	var v2600 int32
	_ = v2600
	var v2601 int32
	_ = v2601
	var v2602 int32
	_ = v2602
	var v2604 int32
	_ = v2604
	var v2608 int32
	_ = v2608
	var v2610 int64
	_ = v2610
	var v2611 int64
	_ = v2611
	var v2616 int32
	_ = v2616
	var v2652 int32
	_ = v2652
	v3 = int32(0)
	v37 = m.G0
	F__ZN9Statement16push_active_stmtE15active_dml_stmt(m, l1, int32(3))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L10
L3:
	;
	goto L759
L4:
	;
	v2610 = *(*int64)(unsafe.Add(mBase, uint64(uint32(l1))+3808))
	v2611 = *(*int64)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[14090])))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(l1))+3808)) = v2610 + v2611
	v2616 = v2608
	goto L3
L5:
	;
	v2608 = int32(0)
	goto L4
L6:
	;
	v2601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2600)), 0, 4)))
	v2602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2601)), 8, 4)))
	m.T0[v2602].(func(*base.Module, int32))(m, v2600)
	mBase = m.M
	v2604 = m.ExcPending
	if v2604 != 0 {
		goto L1
	} else {
		goto L758
	}
L7:
	;
	v2589 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+20))
	if v2589 == int32(0) {
		v2608 = v2587
		goto L4
	} else {
		goto L755
	}
L8:
	;
	v2587 = base.B2i32(v2533 != int32(0))
	goto L7
L9:
	;
	v2582 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+20))
	if v2582 == int32(0) {
		goto L5
	} else {
		goto L754
	}
L10:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 49, 1))))
	if v43 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	v2571 = int32(m.ExcTag)
	v2572 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v37
	goto L750
L13:
	;
	v2495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v2496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2495)), 556, 4)))
	v2500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v2500 != 0 {
		goto L730
	} else {
		goto L731
	}
L14:
	;
	v134 = m.G0
	v136 = v134 - int32(272)
	m.G0 = v136
	v138 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 224, 4))) = v138
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+168)) = v138
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v136))+167)) = uint8(v138)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4644, 1))))
	goto L60
L15:
	;
	v46 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+16))
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4644, 1))))
	if v47 != int32(1) {
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v130 = F__ZN11Sql_cmd_dml13execute_innerEP3THD(m, l0, l1)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L12
	} else {
		goto L57
	}
L18:
	;
	v50 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+20))
	if v50 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	goto L22
L20:
	;
	goto L21
L21:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4058, 1))))
	if v56&int32(8) != 0 {
		goto L28
	} else {
		goto L29
	}
L22:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
	m.T0[v52].(func(*base.Module, int32))(m, v50)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L21
L24:
	;
	goto L12
L25:
	;
	goto L23
L26:
	;
	v121 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+16))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 2392, 4)))
	if v122 != 0 {
		goto L53
	} else {
		goto L54
	}
L27:
	;
	if v61 != 0 {
		goto L45
	} else {
		goto L46
	}
L28:
	;
	goto L31
L29:
	;
	goto L30
L30:
	;
	v70 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+16))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 2392, 4)))
	if v71 != 0 {
		v119 = int32(0)
		goto L26
	} else {
		goto L36
	}
L31:
	;
	v59 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+20))
	v61 = F_alloc_root(m, v59, int32(32))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	m.ExcPending = 0
	m.G0 = v37
	F__ZSt9terminatev(m)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L12
	} else {
		goto L35
	}
L34:
	;
	goto L27
L35:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L36:
	;
	goto L37
L37:
	;
	v72 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+20))
	v74 = F_alloc_root(m, v72, int32(32))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	if v74 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L39:
	;
	m.ExcPending = 0
	m.G0 = v37
	F__ZSt9terminatev(m)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L12
	} else {
		goto L41
	}
L40:
	;
	goto L38
L41:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L42:
	;
	v2616 = int32(1)
	goto L3
L43:
	;
	goto L44
L44:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v74))+4)) = l1
	v88 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 24, 1))) = uint8(v88)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v74)))) = int32(16782488)
	v119 = v74
	goto L26
L45:
	;
	v92 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 24, 1))) = uint8(v92)
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v61))+16)) = int64(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v61))+4)) = l1
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v61)))) = int32(16785880)
	goto L47
L46:
	;
	goto L47
L47:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1212, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v99
	v102 = F__Znwm(m, int32(36))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L12
	} else {
		goto L48
	}
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = int32(16009828)
	goto L49
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 32, 4))) = l1
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v102))+8)) = l1 + int32(1752)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v102))+4)) = l1 + int32(1728)
	goto L52
L50:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+1212)) = v102
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v102)))) = int32(16785996)
	v119 = v61
	goto L26
L52:
	;
	goto L50
L53:
	;
	v123 = v122
	goto L55
L54:
	;
	v123 = v119
	goto L55
L55:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = v123
	v125 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+49)))
	if v125 != int32(1) {
		goto L14
	} else {
		goto L56
	}
L56:
	;
	goto L17
L57:
	;
	v2494 = v130
	goto L13
L58:
	;
	goto L725
L59:
	;
	v2401 = int32(1)
	if v2280 != 0 {
		v2415 = v2401
		goto L58
	} else {
		goto L723
	}
L60:
	;
	v146 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+16))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 132, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 324, 4)))
	v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 1504, 8)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 400, 4)))
	v151 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v147))+32))
	v152 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v147))+144))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 772, 4)))
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 164, 1))))
	v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18549652, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7164, 8))) = base.I64_rotl(v156, int64(32))
	v160 = int32(0)
	*(*uint16)(unsafe.Add(mBase, uint64(uint32(v136))+152)) = uint16(v160)
	*(*uint16)(unsafe.Add(mBase, uint64(uint32(v136))+108)) = uint16(v160)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v136))+154)) = uint8(v160)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+104)) = int32(16785812)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+124)) = int32(64)
	v170 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+20))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+112)) = v170
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 1200, 1))))
	v173 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
	v175 = F__ZN10TABLE_LIST14handle_derivedEP3LEXj(m, v148, v173, int32(16))
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	goto L59
L62:
	;
	v2386 = int32(m.ExcTag)
	v2387 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v136
	goto L718
L63:
	;
	v177 = int32(1)
	if v175 != 0 {
		v2415 = v177
		goto L58
	} else {
		goto L64
	}
L64:
	;
	v178 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
	v180 = F__ZN10TABLE_LIST14handle_derivedEP3LEXj(m, v148, v178, int32(2))
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L62
	} else {
		goto L65
	}
L65:
	;
	if v180 != 0 {
		v2415 = v177
		goto L58
	} else {
		goto L66
	}
L66:
	;
	v182 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v148))+148))
	v183 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v148))+576)))
	if v183 == int32(1) {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	if v203 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L68:
	;
	v203 = v201
	goto L67
L69:
	;
	v186 = v148
	goto L72
L70:
	;
	goto L71
L71:
	;
	v201 = int32(0)
	goto L68
L72:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 244, 4)))
	if v187 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	goto L71
L74:
	;
	v203 = int32(1)
	goto L67
L75:
	;
	goto L76
L76:
	;
	v191 = int32(1)
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 132, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 320, 4)))
	if v193 != v191 {
		v201 = v191
		goto L68
	} else {
		goto L77
	}
L77:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 324, 4)))
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 576, 1))))
	if v197 != 0 {
		v186 = v196
		goto L72
	} else {
		goto L78
	}
L78:
	;
	goto L73
L79:
	;
	v206 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v148))+44))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+36)) = int32(8773739)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+32)) = v206
	F_my_error(m, int32(1288), int32(0), v136+int32(32))
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L62
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	if v182 != 0 {
		goto L84
	} else {
		goto L85
	}
L82:
	;
	v2415 = v177
	goto L58
L83:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+116)) = v182
	v226 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+136)) = v227
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4160, 1))))
	if v229 != 0 {
		goto L89
	} else {
		goto L90
	}
L84:
	;
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 528, 1))))
	if v216 != 0 {
		goto L83
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v217 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v148))+380))
	v218 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v148))+388))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+4)) = v218
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136)))) = v217
	F_my_error(m, int32(1395), int32(0), v136)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L62
	} else {
		goto L88
	}
L87:
	;
	goto L86
L88:
	;
	v2415 = v177
	goto L58
L89:
	;
	v230 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v226))+1640))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v226))+1640)) = v230 | int64(4)
	goto L91
L90:
	;
	goto L91
L91:
	;
	v234 = F__ZN13st_select_lex28optimize_constant_subqueriesEv(m, v147)
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L62
	} else {
		goto L92
	}
L92:
	;
	if v234 != 0 {
		v2415 = v177
		goto L58
	} else {
		goto L93
	}
L93:
	;
	if v153 != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 284, 4)))
	v239 = m.T0[v238].(func(*base.Module, int32) int32)(m, v153)
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L62
	} else {
		goto L97
	}
L95:
	;
	v241 = int32(1)
	goto L96
L96:
	;
	v242 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l1))+1906)))
	if v242&int32(1) == int32(0) {
		v261 = v3
		goto L98
	} else {
		goto L99
	}
L97:
	;
	v241 = v239
	goto L96
L98:
	;
	v262 = int32(0)
	if base.B2i32(v153 == v262)|(v241^int32(1)) == v262 {
		goto L102
	} else {
		goto L103
	}
L99:
	;
	v247 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 4160, 1))))
	v249 = int32(0)
	v250 = base.B2i32(v248 == v249)
	if v241&v250 == v249 {
		v261 = v250
		goto L98
	} else {
		goto L100
	}
L100:
	;
	v255 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+2516))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 700, 4)))
	F_my_message(m, int32(1175), v257, int32(0))
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L62
	} else {
		goto L101
	}
L101:
	;
	v2415 = v177
	goto L58
L102:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 172, 4)))
	v271 = m.T0[v270].(func(*base.Module, int32) int32)(m, v153)
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L62
	} else {
		goto L105
	}
L103:
	;
	v273 = v241
	goto L104
L104:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 556, 4)))
	if v275 == int32(5) {
		v2415 = v177
		goto L58
	} else {
		goto L106
	}
L105:
	;
	v273 = v271
	goto L104
L106:
	;
	v278 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+140))
	if v278 != 0 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 16, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 20, 4)))
	v284 = base.B2i32(v279|v280 != int32(0))
	goto L109
L108:
	;
	v284 = v3
	goto L109
L109:
	;
	v285 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v286 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 16, 8)))
	if v286&int64(281474976710657) == int64(0) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 112, 4)))
	v292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 10, 1))))
	v297 = base.B2i32(v292&int32(1) == int32(0))
	goto L112
L111:
	;
	v297 = v3
	goto L112
L112:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+40)) = int64(0)
	v301 = l0 + int32(40)
	if v273&((v145^int32(1))&base.B2i32(v149 == int64(-1))) == int32(0) {
		goto L124
	} else {
		goto L125
	}
L113:
	;
	if v2283 != 0 {
		goto L703
	} else {
		goto L704
	}
L114:
	;
	F__ZN10SQL_SELECTD2Ev(m, v2266)
	mBase = m.M
	v2276 = m.ExcPending
	if v2276 != 0 {
		goto L62
	} else {
		goto L702
	}
L115:
	;
	if v2253 == int32(0) {
		v2280 = v2251
		v2283 = v2252
		v2290 = v2257
		goto L113
	} else {
		goto L701
	}
L116:
	;
	v2245 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+20))
	v2246 = F__ZN11Delete_plan24save_explain_delete_dataEP3THDP11st_mem_root(m, v136+int32(104), l1, v2245)
	mBase = m.M
	v2247 = m.ExcPending
	if v2247 != 0 {
		goto L62
	} else {
		goto L700
	}
L117:
	;
	v2231 = int32(0)
	v2251 = int32(1)
	v2252 = v2231
	v2253 = v2228
	v2257 = v2231
	goto L115
L118:
	;
	v1983 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 8)))
	if v1983 != int64(0) {
		goto L592
	} else {
		goto L593
	}
L119:
	;
	v477 = F__Z16prune_partitionsP3THDP5TABLEP4Item(m, l1, v182, v473)
	mBase = m.M
	v478 = m.ExcPending
	if v478 != 0 {
		goto L62
	} else {
		goto L159
	}
L120:
	;
	v467 = F__Z34substitute_indexed_vcols_for_tableP5TABLEP4ItemP8st_orderP13st_select_lex(m, v182, v463, v150, v147)
	mBase = m.M
	v468 = m.ExcPending
	if v468 != 0 {
		goto L62
	} else {
		goto L157
	}
L121:
	;
	if v150|v455 == int32(0) {
		goto L154
	} else {
		goto L155
	}
L122:
	;
	v412 = int32(0)
	if v388 == v412 {
		v454 = v411
		v455 = v412
		goto L121
	} else {
		goto L147
	}
L123:
	;
	v2234 = int32(0)
	v2238 = v406
	goto L116
L124:
	;
	v380 = int32(0)
	if v153 == v380 {
		v454 = v149
		v455 = v380
		goto L121
	} else {
		goto L142
	}
L125:
	;
	v310 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[13745])))
	if v284|base.B2i32(v310 == int32(2)) != 0 {
		goto L124
	} else {
		goto L126
	}
L126:
	;
	v314 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 776, 4)))
	if v315 == int32(1) {
		goto L124
	} else {
		goto L127
	}
L127:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 1240, 4)))
	if v318 != 0 {
		goto L124
	} else {
		goto L128
	}
L128:
	;
	v319 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4)))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 320, 4)))
	v323 = m.T0[v322].(func(*base.Module, int32, int32) int32)(m, v319, int32(18))
	mBase = m.M
	v324 = m.ExcPending
	if v324 != 0 {
		goto L62
	} else {
		goto L129
	}
L129:
	;
	v325 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v326 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v136))+154)) = uint8(v326)
	v329 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v136))+128)) = v329
	v331 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
	v332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 4160, 1))))
	if v332 != 0 {
		v406 = v326
		goto L123
	} else {
		goto L130
	}
L130:
	;
	v333 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v334 = int32(0)
	v336 = F__ZN7handler18prepare_for_modifyEbb(m, v333, v334, v334)
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L62
	} else {
		goto L131
	}
L131:
	;
	v338 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v339 = F__ZN7handler18ha_delete_all_rowsEv(m, v338)
	mBase = m.M
	v340 = m.ExcPending
	if v340 != 0 {
		goto L62
	} else {
		goto L132
	}
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 268, 4))) = v339
	if v339 != 0 {
		goto L135
	} else {
		goto L136
	}
L133:
	;
	v375 = int32(0)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v136))+154)) = uint8(v375)
	goto L124
L134:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+268)) = v368
	v371 = int32(0)
	v1953 = v371
	v1954 = v371
	v1957 = v371
	v1960 = v326
	v1963 = v368
	v1967 = v371
	goto L118
L135:
	;
	if v339 == int32(131) {
		goto L133
	} else {
		goto L138
	}
L136:
	;
	goto L137
L137:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 8))) = v329
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+268)) = int32(-1)
	v356 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+20))
	v357 = F__ZN11Delete_plan24save_explain_delete_dataEP3THDP11st_mem_root(m, v136+int32(104), l1, v356)
	mBase = m.M
	v358 = m.ExcPending
	if v358 != 0 {
		goto L62
	} else {
		goto L140
	}
L138:
	;
	v344 = int32(0)
	v345 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 40, 4)))
	m.T0[v348].(func(*base.Module, int32, int32, int32))(m, v345, v339, v344)
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L62
	} else {
		goto L139
	}
L139:
	;
	v368 = v344
	goto L134
L140:
	;
	v359 = int32(0)
	v360 = int32(1)
	if v357 != 0 {
		v1953 = v359
		v1954 = v359
		v1957 = v359
		v1960 = v326
		v1963 = v360
		v1967 = v359
		goto L118
	} else {
		goto L141
	}
L141:
	;
	v368 = v360
	goto L134
L142:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4)))
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 308, 4)))
	v388 = m.T0[v387].(func(*base.Module, int32, int32, int32, int32) int32)(m, v153, l1, v136+int32(56), int32(1))
	mBase = m.M
	v389 = m.ExcPending
	if v389 != 0 {
		goto L62
	} else {
		goto L143
	}
L143:
	;
	v390 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+56))
	if v390 != int32(3) {
		v411 = v149
		goto L122
	} else {
		goto L144
	}
L144:
	;
	v393 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v136))+108)) = uint8(v393)
	v396 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
	v397 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 4160, 1))))
	if v397 != 0 {
		v406 = v393
		goto L123
	} else {
		goto L145
	}
L145:
	;
	v399 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v396))+4058)))
	if v399&int32(8) == int32(0) {
		v411 = int64(0)
		goto L122
	} else {
		goto L146
	}
L146:
	;
	v406 = v393
	goto L123
L147:
	;
	v415 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
	v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 116, 1))))
	if v416 != int32(1) {
		v432 = v388
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v433 = int32(0)
	v435 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l1))+1868)))
	if v435&int32(64) == v433 {
		v463 = v432
		v465 = v411
		v466 = base.B2i32(v150 != v433)
		goto L120
	} else {
		goto L152
	}
L149:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v136))+56)) = int64(4294968064)
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4)))
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 416, 4)))
	v423 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v136))+56))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v136))+24)) = v423
	v428 = m.T0[v422].(func(*base.Module, int32, int32, int32, int32) int32)(m, v388, l1, v136+int32(24), int32(0))
	mBase = m.M
	v429 = m.ExcPending
	if v429 != 0 {
		goto L62
	} else {
		goto L150
	}
L150:
	;
	if v428 != 0 {
		v432 = v428
		goto L148
	} else {
		goto L151
	}
L151:
	;
	v454 = v411
	v455 = int32(0)
	goto L121
L152:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v136))+56)) = int64(4294968060)
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 4)))
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 416, 4)))
	v444 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v136))+56))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v136))+16)) = v444
	v449 = m.T0[v443].(func(*base.Module, int32, int32, int32, int32) int32)(m, v432, l1, v136+int32(16), int32(0))
	mBase = m.M
	v450 = m.ExcPending
	if v450 != 0 {
		goto L62
	} else {
		goto L153
	}
L153:
	;
	v454 = v411
	v455 = v449
	goto L121
L154:
	;
	v473 = int32(0)
	v475 = v454
	v476 = v3
	goto L119
L155:
	;
	goto L156
L156:
	;
	v463 = v455
	v465 = v454
	v466 = base.B2i32(v150 != int32(0))
	goto L120
L157:
	;
	if v467 == int32(0) {
		v473 = v463
		v475 = v465
		v476 = v466
		goto L119
	} else {
		goto L158
	}
L158:
	;
	v2415 = int32(1)
	goto L58
L159:
	;
	if v477 != 0 {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	v480 = F__ZN13st_select_lex31optimize_unflattened_subqueriesEb(m, v147, int32(0))
	mBase = m.M
	v481 = m.ExcPending
	if v481 != 0 {
		goto L62
	} else {
		goto L163
	}
L161:
	;
	goto L162
L162:
	;
	v536 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 0, 4)))
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 320, 4)))
	v540 = m.T0[v539].(func(*base.Module, int32, int32) int32)(m, v536, int32(18))
	mBase = m.M
	v541 = m.ExcPending
	if v541 != 0 {
		goto L62
	} else {
		goto L187
	}
L163:
	;
	if v480 != 0 {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v2415 = int32(1)
	goto L58
L165:
	;
	goto L166
L166:
	;
	F__Z20free_underlaid_joinsP3THDP13st_select_lex(m, v147)
	mBase = m.M
	v484 = m.ExcPending
	if v484 != 0 {
		goto L62
	} else {
		goto L167
	}
L167:
	;
	v485 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v136))+109)) = uint8(v485)
	v487 = int32(0)
	v489 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
	v490 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 4160, 1))))
	if v490 != 0 {
		v2234 = v487
		v2238 = v487
		goto L116
	} else {
		goto L168
	}
L168:
	;
	v491 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v489))+4058)))
	if v491&int32(8) != 0 {
		v2234 = v487
		v2238 = v487
		goto L116
	} else {
		goto L169
	}
L169:
	;
	v494 = F__ZN3THD19binlog_for_noop_dmlEb(m, l1, v297)
	mBase = m.M
	v495 = m.ExcPending
	if v495 != 0 {
		goto L62
	} else {
		goto L170
	}
L170:
	;
	if v494 != 0 {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	v2415 = int32(1)
	goto L58
L172:
	;
	goto L173
L173:
	;
	v497 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 2320, 4)))
	v499 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 498, 1))))
	if v499&int32(1) == int32(0) {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v504 = F__ZN13st_select_lex16save_leaf_tablesEP3THD(m, v498, l1)
	mBase = m.M
	v505 = m.ExcPending
	if v505 != 0 {
		goto L62
	} else {
		goto L177
	}
L175:
	;
	goto L176
L176:
	;
	v519 = int32(0)
	v520 = int64(0)
	*(*int64)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11233]))) = v520
	v525 = *(*int64)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[14077])))
	goto L180
L177:
	;
	v506 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 2320, 4)))
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v507))+496)) = v508 | int32(65536)
	v512 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 2320, 4)))
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v513))+496)) = v514 & int32(-16385)
	goto L176
L178:
	;
	v2415 = v519
	goto L58
L180:
	;
	goto L181
L181:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[14077]))) = v525 + v520
	v532 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11234])))
	v533 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11235])))
	if v533 != 0 {
		goto L183
	} else {
		goto L184
	}
L182:
	;
	goto L178
L183:
	;
	v534 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 564, 1))))
	if v534 != 0 {
		goto L182
	} else {
		goto L186
	}
L184:
	;
	goto L185
L185:
	;
	F__ZN16Diagnostics_area13set_ok_statusEyyPKc(m, v532, v520, v520, v519)
	mBase = m.M
	goto L182
L186:
	;
	goto L185
L187:
	;
	v550 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))))
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 284, 4)))
	if v551 != 0 {
		goto L189
	} else {
		goto L190
	}
L188:
	;
	v679 = int64(0)
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v182))+400)) = v679
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v182))+56)) = v679
	v688 = F__Z11make_selectP5TABLEyyP4ItemP9SORT_INFObPi(m, v182, v679, v679, v473, int32(0), v136+int32(268))
	mBase = m.M
	v689 = m.ExcPending
	if v689 != 0 {
		goto L62
	} else {
		goto L224
	}
L189:
	;
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 40, 4)))
	v554 = v552
	goto L191
L190:
	;
	v554 = int32(0)
	goto L191
L191:
	;
	v555 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+2232))
	switch v555 - int32(2) {
	case 0, 2:
		goto L195
	default:
		goto L194
	}
L192:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v182))+392)) = v574
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 660, 4)))
	if v576 != 0 {
		goto L202
	} else {
		goto L203
	}
L193:
	;
	v568 = int64(1)
	v569 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 8, 8)))
	if base.Ui64(v569) <= base.Ui64(v568) {
		goto L199
	} else {
		goto L200
	}
L194:
	;
	v566 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v567 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 192, 8)))
	v574 = v567
	goto L192
L195:
	;
	v558 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 530, 1))))
	if v558 != int32(1) {
		goto L194
	} else {
		goto L196
	}
L196:
	;
	if v554 == int32(0) {
		goto L194
	} else {
		goto L197
	}
L197:
	;
	v563 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 0, 1))))
	if v563 == int32(0) {
		goto L193
	} else {
		goto L198
	}
L198:
	;
	goto L194
L199:
	;
	v572 = v568
	goto L201
L200:
	;
	v572 = v569
	goto L201
L201:
	;
	v574 = v572
	goto L192
L202:
	;
	v577 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v578 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v182))+392)) = v578
	goto L204
L203:
	;
	goto L204
L204:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 644, 4)))
	if v580 != 0 {
		goto L205
	} else {
		goto L206
	}
L205:
	;
	v581 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+112))
	v588 = v581
	goto L208
L206:
	;
	goto L207
L207:
	;
	goto L188
L208:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 116, 4))) = int32(0)
	v597 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+2232))
	switch v597 - int32(2) {
	case 0, 2:
		goto L212
	default:
		goto L211
	}
L209:
	;
	goto L207
L210:
	;
	v667 = v588 + int32(120)
	if base.Ui32(v667) < base.Ui32(v581+v580*int32(120)) {
		v588 = v667
		goto L208
	} else {
		goto L223
	}
L211:
	;
	v654 = int32(0)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v588))+32)) = uint8(v654)
	goto L210
L212:
	;
	v600 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v182))+530)))
	if v600 != int32(1) {
		goto L211
	} else {
		goto L213
	}
L213:
	;
	v603 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v588))+88))
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 0, 4)))
	if v604 == int32(0) {
		goto L211
	} else {
		goto L214
	}
L214:
	;
	v607 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v588))+32)) = uint8(v607)
	if v607 != int32(1) {
		goto L210
	} else {
		goto L215
	}
L215:
	;
	v611 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v588))+20))
	if v611 == int32(0) {
		goto L210
	} else {
		goto L216
	}
L216:
	;
	v614 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v588))+72))
	v615 = int32(0)
	v619 = v614
	v621 = v615
	v622 = v615
	goto L217
L217:
	;
	v627 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+116))
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 0, 4)))
	v629 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 100, 2))))
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v627+v629<<(uint(int32(2))%32))), 0, 4)))
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 116, 4)))
	if v634 == int32(0) {
		v647 = v622
		goto L219
	} else {
		goto L220
	}
L218:
	;
	goto L210
L219:
	;
	v651 = v621 + int32(1)
	if base.Ui32(v651) < base.Ui32(v611) {
		v619 = v619 + int32(28)
		v621 = v651
		v622 = v647
		goto L217
	} else {
		goto L222
	}
L220:
	;
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 12, 4)))
	if base.F64_ne(base.F64_div(base.F64_convert_i32_u(v637), float64(100000)), float64(1)) != 0 {
		v647 = v622
		goto L219
	} else {
		goto L221
	}
L221:
	;
	v645 = v622 | int32(1)<<(uint(v621)%32)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v588))+116)) = v645
	v647 = v645
	goto L219
L222:
	;
	goto L218
L223:
	;
	goto L209
L224:
	;
	v690 = int32(1)
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 268, 4)))
	if v691 != 0 {
		v2415 = v690
		goto L58
	} else {
		goto L225
	}
L225:
	;
	if v688 != 0 {
		goto L229
	} else {
		goto L230
	}
L226:
	;
	v801 = base.B2i32(v151&int64(4194304) == int64(0))
	if v801 == int32(0) {
		goto L275
	} else {
		goto L276
	}
L227:
	;
	v775 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11442])))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11442]))) = v775 | int32(32)
	goto L264
L228:
	;
	v714 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v136))+108)) = uint8(v714)
	v717 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
	v718 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v717)), 4160, 1))))
	if v718 != 0 {
		v2234 = v688
		v2238 = v714
		goto L116
	} else {
		goto L239
	}
L229:
	;
	v692 = int64(-1)
	v694 = int32(0)
	v698 = F__ZN10SQL_SELECT17test_quick_selectEP3THD6BitmapILj64EEyybbbbN9Item_func6BitmapE(m, v688, l1, v692, int64(0), v475, v261, v694, v694, v694, v692)
	mBase = m.M
	v699 = m.ExcPending
	if v699 != 0 {
		goto L62
	} else {
		goto L232
	}
L230:
	;
	goto L231
L231:
	;
	if v475 == int64(0) {
		goto L228
	} else {
		goto L237
	}
L232:
	;
	if v475 == int64(0) {
		goto L228
	} else {
		goto L233
	}
L233:
	;
	if v698 != int32(1) {
		goto L228
	} else {
		goto L234
	}
L234:
	;
	v704 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v182))+392))
	if v704 == int64(0) {
		goto L228
	} else {
		goto L235
	}
L235:
	;
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 0, 4)))
	if v707 != 0 {
		goto L226
	} else {
		goto L236
	}
L236:
	;
	goto L227
L237:
	;
	v710 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v182))+392))
	if v710 != int64(0) {
		goto L227
	} else {
		goto L238
	}
L238:
	;
	goto L228
L239:
	;
	v719 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v717))+4058)))
	if v719&int32(8) != 0 {
		v2234 = v688
		v2238 = v714
		goto L116
	} else {
		goto L240
	}
L240:
	;
	if v688 != 0 {
		goto L241
	} else {
		goto L242
	}
L241:
	;
	F__ZN10SQL_SELECTD2Ev(m, v688)
	mBase = m.M
	v723 = m.ExcPending
	if v723 != 0 {
		goto L62
	} else {
		goto L244
	}
L242:
	;
	goto L243
L243:
	;
	v725 = F__ZN13st_select_lex31optimize_unflattened_subqueriesEb(m, v147, int32(0))
	mBase = m.M
	v726 = m.ExcPending
	if v726 != 0 {
		goto L62
	} else {
		goto L245
	}
L244:
	;
	goto L243
L245:
	;
	if v725 != 0 {
		v2415 = v690
		goto L58
	} else {
		goto L246
	}
L246:
	;
	F__Z20free_underlaid_joinsP3THDP13st_select_lex(m, v147)
	mBase = m.M
	v728 = m.ExcPending
	if v728 != 0 {
		goto L62
	} else {
		goto L247
	}
L247:
	;
	v729 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11234])))
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 556, 4)))
	if v730 == int32(5) {
		v2415 = v690
		goto L58
	} else {
		goto L248
	}
L248:
	;
	v733 = F__ZN3THD19binlog_for_noop_dmlEb(m, l1, v297)
	mBase = m.M
	v734 = m.ExcPending
	if v734 != 0 {
		goto L62
	} else {
		goto L249
	}
L249:
	;
	if v733 != 0 {
		v2415 = v690
		goto L58
	} else {
		goto L250
	}
L250:
	;
	v735 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v735)), 2320, 4)))
	v737 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 498, 1))))
	if v737&int32(1) == int32(0) {
		goto L251
	} else {
		goto L252
	}
L251:
	;
	v742 = F__ZN13st_select_lex16save_leaf_tablesEP3THD(m, v736, l1)
	mBase = m.M
	v743 = m.ExcPending
	if v743 != 0 {
		goto L62
	} else {
		goto L254
	}
L252:
	;
	goto L253
L253:
	;
	v757 = int32(0)
	v758 = int64(0)
	*(*int64)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11233]))) = v758
	v763 = *(*int64)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[14077])))
	goto L257
L254:
	;
	v744 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 2320, 4)))
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v745)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v745))+496)) = v746 | int32(65536)
	v750 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750)), 2320, 4)))
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v751))+496)) = v752 & int32(-16385)
	goto L253
L255:
	;
	v2415 = v757
	goto L58
L257:
	;
	goto L258
L258:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[14077]))) = v763 + v758
	v770 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11234])))
	v771 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11235])))
	if v771 != 0 {
		goto L260
	} else {
		goto L261
	}
L259:
	;
	goto L255
L260:
	;
	v772 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v770)), 564, 1))))
	if v772 != 0 {
		goto L259
	} else {
		goto L263
	}
L261:
	;
	goto L262
L262:
	;
	F__ZN16Diagnostics_area13set_ok_statusEyyPKc(m, v770, v758, v758, v757)
	mBase = m.M
	goto L259
L263:
	;
	goto L262
L264:
	;
	if v149 != int64(-1) {
		goto L226
	} else {
		goto L265
	}
L265:
	;
	if v261^int32(1) != 0 {
		goto L226
	} else {
		goto L266
	}
L266:
	;
	if v688 != 0 {
		goto L267
	} else {
		goto L268
	}
L267:
	;
	F__ZN10SQL_SELECTD2Ev(m, v688)
	mBase = m.M
	v784 = m.ExcPending
	if v784 != 0 {
		goto L62
	} else {
		goto L270
	}
L268:
	;
	goto L269
L269:
	;
	v786 = F__ZN13st_select_lex31optimize_unflattened_subqueriesEb(m, v147, int32(0))
	mBase = m.M
	v787 = m.ExcPending
	if v787 != 0 {
		goto L62
	} else {
		goto L271
	}
L270:
	;
	goto L269
L271:
	;
	if v786 != 0 {
		v2415 = v690
		goto L58
	} else {
		goto L272
	}
L272:
	;
	F__Z20free_underlaid_joinsP3THDP13st_select_lex(m, v147)
	mBase = m.M
	v789 = m.ExcPending
	if v789 != 0 {
		goto L62
	} else {
		goto L273
	}
L273:
	;
	v791 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+2516))
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 0, 4)))
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792)), 700, 4)))
	F_my_message(m, int32(1175), v793, int32(0))
	mBase = m.M
	v796 = m.ExcPending
	if v796 != 0 {
		goto L62
	} else {
		goto L274
	}
L274:
	;
	v2415 = v690
	goto L58
L275:
	;
	v804 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804)), 0, 4)))
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 340, 4)))
	v808 = m.T0[v807].(func(*base.Module, int32, int32) int32)(m, v804, int32(1))
	mBase = m.M
	v809 = m.ExcPending
	if v809 != 0 {
		goto L62
	} else {
		goto L278
	}
L276:
	;
	goto L277
L277:
	;
	if v688 != 0 {
		goto L279
	} else {
		goto L280
	}
L278:
	;
	goto L277
L279:
	;
	v816 = v688 + int32(176)
	goto L281
L280:
	;
	v813 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v816 = v813 + int32(192)
	goto L281
L281:
	;
	v817 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+32)) = v817
	v819 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v147))+144))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 956, 4))) = l0
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v136))+128)) = v817
	v823 = F__ZN13st_select_lex31optimize_unflattened_subqueriesEb(m, v147, int32(0))
	mBase = m.M
	v824 = m.ExcPending
	if v824 != 0 {
		goto L62
	} else {
		goto L282
	}
L282:
	;
	if v823 != 0 {
		v2415 = v690
		goto L58
	} else {
		goto L283
	}
L283:
	;
	v825 = int32(0)
	if v476 == v825 {
		v868 = v825
		goto L286
	} else {
		goto L287
	}
L284:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v136))+144)) = v876
	v878 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
	v879 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 4160, 1))))
	if v879 != 0 {
		goto L298
	} else {
		goto L299
	}
L285:
	;
	v873 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 280, 8)))
	v875 = v872
	v876 = v873
	goto L284
L286:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+120)) = v688
	if v688 != 0 {
		v872 = v868
		goto L285
	} else {
		goto L297
	}
L287:
	;
	F__ZN5TABLE22update_const_key_partsEP4Item(m, v182, v473)
	mBase = m.M
	v829 = m.ExcPending
	if v829 != 0 {
		goto L62
	} else {
		goto L288
	}
L288:
	;
	v830 = F__Z19simple_remove_constP8st_orderP4Item(m, v150, v473)
	mBase = m.M
	v831 = m.ExcPending
	if v831 != 0 {
		goto L62
	} else {
		goto L289
	}
L289:
	;
	if v688 == int32(0) {
		goto L290
	} else {
		goto L291
	}
L290:
	;
	v849 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v182))+518)) = uint8(v849)
	v851 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v136))+128))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v136))+56)) = v851
	v859 = F__Z19get_index_for_orderP8st_orderP5TABLEP10SQL_SELECTyPyPbS6_(m, v830, v182, v688, v475, v136+int32(56), v136+int32(152), v136+int32(167))
	mBase = m.M
	v860 = m.ExcPending
	if v860 != 0 {
		goto L62
	} else {
		goto L295
	}
L291:
	;
	v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 0, 4)))
	if v834 == int32(0) {
		goto L290
	} else {
		goto L292
	}
L292:
	;
	v837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v834)), 0, 4)))
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 28, 4)))
	v839 = m.T0[v838].(func(*base.Module, int32) int32)(m, v834)
	mBase = m.M
	v840 = m.ExcPending
	if v840 != 0 {
		goto L62
	} else {
		goto L293
	}
L293:
	;
	if v839 == int32(0) {
		goto L290
	} else {
		goto L294
	}
L294:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+124)) = int32(64)
	v845 = int32(0)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v136))+152)) = uint8(v845)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+120)) = v688
	v872 = v830
	goto L285
L295:
	;
	v861 = int32(0)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v182))+518)) = uint8(v861)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+124)) = v859
	v864 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v136))+152)))
	if v864 != 0 {
		v868 = v830
		goto L286
	} else {
		goto L296
	}
L296:
	;
	v865 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v136))+56))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v136))+128)) = v865
	v868 = v830
	goto L286
L297:
	;
	v875 = v868
	v876 = int64(0)
	goto L284
L298:
	;
	v2234 = v688
	v2238 = int32(0)
	goto L116
L299:
	;
	goto L300
L300:
	;
	v883 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+20))
	v884 = F__ZN11Delete_plan24save_explain_delete_dataEP3THDP11st_mem_root(m, v136+int32(104), l1, v883)
	mBase = m.M
	v885 = m.ExcPending
	if v885 != 0 {
		goto L62
	} else {
		goto L301
	}
L301:
	;
	if v884 == int32(0) {
		v2228 = v688
		goto L117
	} else {
		goto L302
	}
L302:
	;
	v888 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 424, 8)))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v884))+424)) = v888 + int64(1)
	v892 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 452, 1))))
	if v892 == int32(1) {
		goto L303
	} else {
		goto L304
	}
L303:
	;
	v897 = m.G0
	v899 = v897 - int32(16)
	m.G0 = v899
	v902 = F_gettimeofday(m, v899)
	mBase = m.M
	if v902 == int32(0) {
		goto L308
	} else {
		goto L309
	}
L304:
	;
	goto L305
L305:
	;
	if v688 != 0 {
		goto L316
	} else {
		goto L317
	}
L306:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v884))+440)) = v914
	v921 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[13742])))
	if v921 != 0 {
		goto L312
	} else {
		goto L313
	}
L307:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8))) = v914
	m.G0 = v899 + int32(16)
	goto L306
L308:
	;
	v905 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v899)), 8, 8)))
	v906 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v899))))
	v914 = v905 + v906*int64(1000000)
	goto L307
L309:
	;
	goto L310
L310:
	;
	v911 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8)))
	v914 = v911 + int64(1)
	goto L307
L311:
	;
	goto L305
L312:
	;
	v922 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v921)), 0, 8)))
	v923 = *(*int64)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[13743])))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v921)))) = v922 + (v914 - v923)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[13742]))) = int32(0)
	goto L314
L313:
	;
	goto L314
L314:
	;
	goto L311
L315:
	;
	v935 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v936 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 22, 1))))
	v941 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[13745])))
	if v284|(base.B2i32(v936&int32(16) == int32(0))|base.B2i32(v941 == int32(2))) != 0 {
		goto L321
	} else {
		goto L322
	}
L316:
	;
	v930 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 0, 4)))
	if v930 != 0 {
		goto L315
	} else {
		goto L319
	}
L317:
	;
	goto L318
L318:
	;
	v931 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+3640))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+3640)) = v931 + int32(1)
	goto L315
L319:
	;
	goto L318
L320:
	;
	v1875 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[13971])))
	if v1875 == int32(0) {
		goto L564
	} else {
		goto L565
	}
L321:
	;
	v1044 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v136))+152)))
	if v1044 == int32(1) {
		goto L352
	} else {
		goto L353
	}
L322:
	;
	if v145&int32(1) != 0 {
		goto L321
	} else {
		goto L323
	}
L323:
	;
	v948 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 1240, 4)))
	if v948 != 0 {
		goto L321
	} else {
		goto L324
	}
L324:
	;
	F__ZN5TABLE30mark_columns_needed_for_deleteEv(m, v182)
	mBase = m.M
	v950 = m.ExcPending
	if v950 != 0 {
		goto L62
	} else {
		goto L325
	}
L325:
	;
	v954 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+120))
	if v954 == int32(0) {
		goto L328
	} else {
		goto L329
	}
L326:
	;
	if v997 != 0 {
		goto L321
	} else {
		goto L338
	}
L327:
	;
	goto L326
L328:
	;
	v997 = int32(0)
	goto L327
L329:
	;
	v957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954)), 0, 4)))
	if v957 == int32(0) {
		goto L328
	} else {
		goto L330
	}
L330:
	;
	v962 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+336))
	v963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v962)), 0, 4)))
	v965 = v954 + int32(4)
	v966 = v957
	goto L331
L331:
	;
	v968 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966)), 100, 2))))
	v974 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963+int32(base.Ui32(v968)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v974)>>(uint(base.I64_extend_i32_u(v968))%64))&int64(1)) != 0 {
		goto L333
	} else {
		goto L334
	}
L332:
	;
	goto L328
L333:
	;
	v980 = int32(1)
	v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966)), 124, 4)))
	v982 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v981)), 4, 4)))
	if v982 != v980 {
		v997 = v980
		goto L327
	} else {
		goto L336
	}
L334:
	;
	goto L335
L335:
	;
	v985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v965)), 0, 4)))
	if v985 != 0 {
		v965 = v965 + int32(4)
		v966 = v985
		goto L331
	} else {
		goto L337
	}
L336:
	;
	goto L335
L337:
	;
	goto L332
L338:
	;
	if v688 == int32(0) {
		goto L339
	} else {
		goto L340
	}
L339:
	;
	v1022 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v1023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1022)), 0, 4)))
	v1024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1023)), 680, 4)))
	v1025 = m.T0[v1024].(func(*base.Module, int32) int32)(m, v1022)
	mBase = m.M
	v1026 = m.ExcPending
	if v1026 != 0 {
		goto L62
	} else {
		goto L346
	}
L340:
	;
	v1000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 4, 4)))
	if v1000 == int32(0) {
		goto L339
	} else {
		goto L341
	}
L341:
	;
	v1003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000)), 0, 4)))
	v1004 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1003)), 236, 4)))
	v1005 = m.T0[v1004].(func(*base.Module, int32) int64)(m, v1000)
	mBase = m.M
	v1006 = m.ExcPending
	if v1006 != 0 {
		goto L62
	} else {
		goto L342
	}
L342:
	;
	v1007 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v182))+440))
	if v1007 != v1005&int64(9223372036854775807) {
		goto L321
	} else {
		goto L343
	}
L343:
	;
	v1011 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v1012 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v688))+4))
	v1013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 0, 4)))
	v1014 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 540, 4)))
	v1015 = m.T0[v1014].(func(*base.Module, int32, int32) int32)(m, v1011, v1012)
	mBase = m.M
	v1016 = m.ExcPending
	if v1016 != 0 {
		goto L62
	} else {
		goto L344
	}
L344:
	;
	if v1015 != 0 {
		goto L321
	} else {
		goto L345
	}
L345:
	;
	v1017 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v1018 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v688))+4))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 412, 4))) = v1018
	goto L339
L346:
	;
	if v1025 != 0 {
		goto L321
	} else {
		goto L347
	}
L347:
	;
	v1029 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18550072, 0, 8)))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11538]))) = base.I64_rotl(v1029, int64(32))
	v1033 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v1034 = F__ZN7handler21ha_direct_delete_rowsEPy(m, v1033, v301)
	mBase = m.M
	v1035 = m.ExcPending
	if v1035 != 0 {
		goto L62
	} else {
		goto L348
	}
L348:
	;
	if v1034 != 0 {
		goto L349
	} else {
		goto L350
	}
L349:
	;
	v1037 = v1034
	goto L351
L350:
	;
	v1037 = int32(-1)
	goto L351
L351:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+268)) = v1037
	v1039 = int32(0)
	v1845 = v1039
	v1846 = v688
	v1848 = v884
	v1849 = int32(0)
	v1852 = v1039
	goto L320
L352:
	;
	v1047 = int64(0)
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v136))+92)) = v1047
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+84)) = int32(65536)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+80)) = v688
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v136))+72)) = v1047
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v136))+64)) = int64(-1)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+56)) = v875
	goto L356
L353:
	;
	v1106 = int32(0)
	v1107 = v688
	goto L354
L354:
	;
	if v1107 != 0 {
		goto L381
	} else {
		goto L382
	}
L355:
	;
	goto L372
L356:
	;
	v1059 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
	v1060 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1059)), 2352, 4)))
	v1061 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 4, 4)))
	v1062 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061)), 392, 4)))
	v1065 = F__Z8filesortP3THDP5TABLEP8FilesortP16Filesort_trackerP4JOINy(m, l1, v182, v136+int32(56), v1062, int32(0), int64(0))
	mBase = m.M
	v1066 = m.ExcPending
	if v1066 != 0 {
		goto L358
	} else {
		goto L359
	}
L357:
	;
	v1093 = v1071
	goto L355
L358:
	;
	v1078 = int32(m.ExcTag)
	v1079 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v136
	goto L367
L359:
	;
	if v1065 == int32(0) {
		v1093 = v688
		goto L355
	} else {
		goto L360
	}
L360:
	;
	if v688 != 0 {
		goto L361
	} else {
		goto L362
	}
L361:
	;
	F__ZN10SQL_SELECTD2Ev(m, v688)
	mBase = m.M
	v1070 = m.ExcPending
	if v1070 != 0 {
		goto L358
	} else {
		goto L364
	}
L362:
	;
	goto L363
L363:
	;
	v1071 = int32(0)
	if v145&int32(1) != 0 {
		v1093 = v1071
		goto L355
	} else {
		goto L365
	}
L364:
	;
	goto L363
L365:
	;
	F__Z20free_underlaid_joinsP3THDP13st_select_lex(m, v147)
	mBase = m.M
	v1075 = m.ExcPending
	if v1075 != 0 {
		goto L358
	} else {
		goto L366
	}
L366:
	;
	goto L357
L367:
	;
	F__ZN8Filesort7cleanupEv(m, v136+int32(56))
	mBase = m.M
	v1085 = m.ExcPending
	if v1085 != 0 {
		goto L369
	} else {
		goto L370
	}
L368:
	;
	{
		m.ExcTag = uint32(v1078)
		m.ExcVals[0] = uint64(v1079)
		m.ExcPending = 1
	}
	goto L62
L369:
	;
	m.ExcPending = 0
	m.G0 = v136
	F__ZSt9terminatev(m)
	mBase = m.M
	v1091 = m.ExcPending
	if v1091 != 0 {
		goto L62
	} else {
		goto L371
	}
L370:
	;
	goto L368
L371:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L372:
	;
	F__ZN8Filesort7cleanupEv(m, v136+int32(56))
	mBase = m.M
	v1097 = m.ExcPending
	if v1097 != 0 {
		goto L374
	} else {
		goto L375
	}
L373:
	;
	if v1065 == int32(0) {
		v2228 = v1093
		goto L117
	} else {
		goto L377
	}
L374:
	;
	m.ExcPending = 0
	m.G0 = v136
	F__ZSt9terminatev(m)
	mBase = m.M
	v1103 = m.ExcPending
	if v1103 != 0 {
		goto L62
	} else {
		goto L376
	}
L375:
	;
	goto L373
L376:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L377:
	;
	v1106 = v1065
	v1107 = v1093
	goto L354
L378:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+268)) = v1143
	v1145 = int32(0)
	if v1143 != 0 {
		goto L393
	} else {
		goto L394
	}
L379:
	;
	v1137 = int32(1)
	v1140 = F__Z16init_read_recordP11READ_RECORDP3THDP5TABLEP10SQL_SELECTP9SORT_INFOibb(m, v136+int32(168), l1, v182, v1107, v1106, v1137, v1137, int32(0))
	mBase = m.M
	v1141 = m.ExcPending
	if v1141 != 0 {
		goto L62
	} else {
		goto L392
	}
L380:
	;
	v1131 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v136))+167)))
	v1132 = F__Z20init_read_record_idxP11READ_RECORDP3THDP5TABLEbjb(m, v136+int32(168), l1, v182, v1128, v1131)
	mBase = m.M
	v1133 = m.ExcPending
	if v1133 != 0 {
		goto L62
	} else {
		goto L391
	}
L381:
	;
	v1108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1107)), 0, 4)))
	if v1108 == int32(0) {
		goto L384
	} else {
		goto L385
	}
L382:
	;
	goto L383
L383:
	;
	v1125 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+124))
	if v1125 == int32(64) {
		goto L379
	} else {
		goto L390
	}
L384:
	;
	v1119 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+124))
	if v1119 == int32(64) {
		goto L379
	} else {
		goto L388
	}
L385:
	;
	v1111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1108)), 0, 4)))
	v1112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1111)), 12, 4)))
	v1113 = m.T0[v1112].(func(*base.Module, int32) int32)(m, v1108)
	mBase = m.M
	v1114 = m.ExcPending
	if v1114 != 0 {
		goto L62
	} else {
		goto L386
	}
L386:
	;
	if v1113 == int32(0) {
		goto L384
	} else {
		goto L387
	}
L387:
	;
	v2264 = int32(1)
	v2265 = v1106
	v2266 = v1107
	v2270 = int32(0)
	goto L114
L388:
	;
	v1122 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1107))))
	if v1122 == int32(0) {
		v1128 = v1119
		goto L380
	} else {
		goto L389
	}
L389:
	;
	goto L379
L390:
	;
	v1128 = v1125
	goto L380
L391:
	;
	v1143 = v1132
	goto L378
L392:
	;
	v1143 = v1140
	goto L378
L393:
	;
	v2251 = int32(1)
	v2252 = v1106
	v2253 = v1107
	v2257 = v1145
	goto L115
L394:
	;
	goto L395
L395:
	;
	v1147 = int32(1)
	v1149 = F__Z12init_ftfuncsP3THDP13st_select_lexb(m, l1, v147, v1147)
	mBase = m.M
	v1150 = m.ExcPending
	if v1150 != 0 {
		goto L62
	} else {
		goto L396
	}
L396:
	;
	if v1149 != 0 {
		v2251 = v1147
		v2252 = v1106
		v2253 = v1107
		v2257 = v1145
		goto L115
	} else {
		goto L397
	}
L397:
	;
	v1151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 1240, 4)))
	if v1151 != 0 {
		goto L399
	} else {
		goto L400
	}
L398:
	;
	v1179 = F__ZN5TABLE41prepare_triggers_for_delete_stmt_or_eventEv(m, v182)
	mBase = m.M
	v1180 = m.ExcPending
	if v1180 != 0 {
		goto L62
	} else {
		goto L410
	}
L399:
	;
	v1152 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))))
	v1154 = v1152 + int32(312)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+340)) = v1154
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+336)) = v1154
	v1157 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	if v1157 != 0 {
		goto L402
	} else {
		goto L403
	}
L400:
	;
	goto L401
L401:
	;
	F__ZN5TABLE30mark_columns_needed_for_deleteEv(m, v182)
	mBase = m.M
	v1176 = m.ExcPending
	if v1176 != 0 {
		goto L62
	} else {
		goto L408
	}
L402:
	;
	v1159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1157)), 0, 4)))
	v1160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1159)), 120, 4)))
	m.T0[v1160].(func(*base.Module, int32, int32))(m, v1157, int32(0))
	mBase = m.M
	v1162 = m.ExcPending
	if v1162 != 0 {
		goto L62
	} else {
		goto L405
	}
L403:
	;
	v1164 = v1154
	goto L404
L404:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+344)) = v1164
	v1166 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+132))
	if v1166 == int32(0) {
		goto L398
	} else {
		goto L406
	}
L405:
	;
	v1163 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+340))
	v1164 = v1163
	goto L404
L406:
	;
	v1169 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v1171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1169)), 0, 4)))
	v1172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1171)), 320, 4)))
	v1173 = m.T0[v1172].(func(*base.Module, int32, int32) int32)(m, v1169, int32(64))
	mBase = m.M
	v1174 = m.ExcPending
	if v1174 != 0 {
		goto L62
	} else {
		goto L407
	}
L407:
	;
	goto L398
L408:
	;
	goto L398
L409:
	;
	if v145&int32(1) == int32(0) {
		goto L414
	} else {
		goto L415
	}
L410:
	;
	if v1179 != 0 {
		v1194 = v1145
		goto L409
	} else {
		goto L411
	}
L411:
	;
	v1181 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v1182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1181)), 22, 1))))
	if v1182&int32(8) == int32(0) {
		v1194 = v1145
		goto L409
	} else {
		goto L412
	}
L412:
	;
	v1187 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1181))))
	v1188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1187)), 128, 4)))
	v1189 = m.T0[v1188].(func(*base.Module, int32) int32)(m, v1181)
	mBase = m.M
	v1190 = m.ExcPending
	if v1190 != 0 {
		goto L62
	} else {
		goto L413
	}
L413:
	;
	v1194 = v1189 ^ int32(1)
	goto L409
L414:
	;
	v1216 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
	v1217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 2352, 4)))
	v1218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1217)), 4, 4)))
	v1219 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218)), 400, 8)))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v1218))+400)) = v1219 + int64(1)
	v1223 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11234])))
	v1224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223)), 688, 4)))
	v1225 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1224)), 64, 4))) = v1225
	if v154&v1225 != 0 {
		v1377 = int32(0)
		goto L419
	} else {
		goto L420
	}
L415:
	;
	v1199 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11234])))
	v1200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1199)), 556, 4)))
	if v1200 != 0 {
		goto L414
	} else {
		goto L416
	}
L416:
	;
	v1201 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+20))
	v1205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1201)), 0, 4)))
	v1206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1205)), 28, 4)))
	v1207 = m.T0[v1206].(func(*base.Module, int32, int32, int32) int32)(m, v1201, v144+int32(1968), int32(3))
	mBase = m.M
	v1208 = m.ExcPending
	if v1208 != 0 {
		goto L62
	} else {
		goto L417
	}
L417:
	;
	if v1207 == int32(0) {
		goto L414
	} else {
		goto L418
	}
L418:
	;
	v1211 = int32(0)
	v1953 = v1106
	v1954 = v1107
	v1957 = v1211
	v1960 = v1211
	v1963 = v1211
	v1967 = v1211
	goto L118
L419:
	;
	v1404 = v148 + int32(1240)
	v1405 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+140))
	if v1405 == int32(0) {
		goto L462
	} else {
		goto L463
	}
L420:
	;
	goto L421
L421:
	;
	v1230 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+20))
	v1232 = F_alloc_root(m, v1230, int32(816))
	mBase = m.M
	v1233 = m.ExcPending
	if v1233 != 0 {
		goto L423
	} else {
		goto L424
	}
L422:
	;
	if v1232 != 0 {
		goto L426
	} else {
		goto L427
	}
L423:
	;
	m.ExcPending = 0
	m.G0 = v136
	F__ZSt9terminatev(m)
	mBase = m.M
	v1239 = m.ExcPending
	if v1239 != 0 {
		goto L62
	} else {
		goto L425
	}
L424:
	;
	goto L422
L425:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L426:
	;
	v1241 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v1242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1241)), 396, 4)))
	v1243 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+1976))
	v1245 = F__ZN6UniqueC2EPFiPvPKvS2_ES0_jmj(m, v1232, int32(9633), v1241, v1242, v1243, int32(0))
	mBase = m.M
	v1246 = m.ExcPending
	if v1246 != 0 {
		goto L62
	} else {
		goto L429
	}
L427:
	;
	goto L428
L428:
	;
	v1249 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18549892, 0, 8)))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11538]))) = base.I64_rotl(v1249, int64(32))
	v1267 = v475
	goto L430
L429:
	;
	goto L428
L430:
	;
	v1291 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+176))
	v1292 = m.T0[v1291].(func(*base.Module, int32) int32)(m, v136+int32(168))
	mBase = m.M
	v1293 = m.ExcPending
	if v1293 != 0 {
		goto L62
	} else {
		goto L432
	}
L431:
	;
	F__Z15end_read_recordP11READ_RECORD(m, v136+int32(168))
	mBase = m.M
	v1344 = m.ExcPending
	if v1344 != 0 {
		goto L62
	} else {
		goto L450
	}
L432:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+268)) = v1292
	if v1292 != 0 {
		goto L433
	} else {
		goto L434
	}
L433:
	;
	goto L431
L434:
	;
	v1295 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[13971])))
	if v1295 != 0 {
		goto L433
	} else {
		goto L435
	}
L435:
	;
	v1296 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11234])))
	v1297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1296)), 556, 4)))
	if v1297 == int32(5) {
		goto L433
	} else {
		goto L436
	}
L436:
	;
	v1300 = F__ZL24record_should_be_deletedP3THDP5TABLEP10SQL_SELECTP14Explain_deleteb(m, l1, v182, v1107, v1218)
	mBase = m.M
	v1301 = m.ExcPending
	if v1301 != 0 {
		goto L62
	} else {
		goto L437
	}
L437:
	;
	if v1300 == int32(0) {
		goto L430
	} else {
		goto L438
	}
L438:
	;
	v1304 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v1305 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+36))
	v1306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1304)), 0, 4)))
	v1307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1306)), 316, 4)))
	m.T0[v1307].(func(*base.Module, int32, int32))(m, v1304, v1305)
	mBase = m.M
	v1309 = m.ExcPending
	if v1309 != 0 {
		goto L62
	} else {
		goto L439
	}
L439:
	;
	v1310 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v1311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1310)), 124, 4)))
	v1312 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1232)), 536, 1))))
	if v1312&int32(2) != 0 {
		goto L441
	} else {
		goto L442
	}
L440:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+268)) = v1330
	if v1330 != 0 {
		goto L433
	} else {
		goto L447
	}
L441:
	;
	v1325 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1232))+484))
	v1326 = F_tree_insert(m, v1232+int32(200), v1311, int32(0), v1325)
	mBase = m.M
	v1327 = m.ExcPending
	if v1327 != 0 {
		goto L62
	} else {
		goto L446
	}
L442:
	;
	v1315 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1232))+464))
	v1316 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1232))+28))
	if base.Ui32(v1315) < base.Ui32(v1316) {
		goto L441
	} else {
		goto L443
	}
L443:
	;
	v1319 = F__ZN6Unique5flushEv(m, v1232)
	mBase = m.M
	v1320 = m.ExcPending
	if v1320 != 0 {
		goto L62
	} else {
		goto L444
	}
L444:
	;
	if v1319 != 0 {
		v1330 = int32(1)
		goto L440
	} else {
		goto L445
	}
L445:
	;
	goto L441
L446:
	;
	v1330 = base.B2i32(v1326 == int32(0))
	goto L440
L447:
	;
	v1333 = v1267 - int64(1)
	if v149 == int64(-1) {
		v1267 = v1333
		goto L430
	} else {
		goto L448
	}
L448:
	;
	if v1333 != int64(0) {
		v1267 = v1333
		goto L430
	} else {
		goto L449
	}
L449:
	;
	goto L433
L450:
	;
	v1345 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v1346 = F__ZN7handler19ha_index_or_rnd_endEv(m, v1345)
	mBase = m.M
	v1347 = m.ExcPending
	if v1347 != 0 {
		goto L62
	} else {
		goto L452
	}
L451:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+268)) = int32(1)
	v1845 = v1106
	v1846 = v1107
	v1848 = v1218
	v1849 = v1232
	v1852 = v1194
	goto L320
L452:
	;
	if v1346 != 0 {
		goto L451
	} else {
		goto L453
	}
L453:
	;
	v1348 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+268))
	if int32(0) < v1348 {
		goto L451
	} else {
		goto L454
	}
L454:
	;
	v1351 = F__ZN6Unique3getEP5TABLE(m, v1232, v182)
	mBase = m.M
	v1352 = m.ExcPending
	if v1352 != 0 {
		goto L62
	} else {
		goto L455
	}
L455:
	;
	if v1351 != 0 {
		goto L451
	} else {
		goto L456
	}
L456:
	;
	v1355 = int32(0)
	v1361 = F__Z16init_read_recordP11READ_RECORDP3THDP5TABLEP10SQL_SELECTP9SORT_INFOibb(m, v136+int32(168), l1, v182, v1355, v1232+int32(568), v1355, int32(1), v1355)
	mBase = m.M
	v1362 = m.ExcPending
	if v1362 != 0 {
		goto L62
	} else {
		goto L457
	}
L457:
	;
	if v1361 == int32(0) {
		v1377 = v1232
		goto L419
	} else {
		goto L458
	}
L458:
	;
	goto L451
L459:
	;
	v1438 = F__ZN7handler18prepare_for_modifyEbb(m, v1434, v1436, int32(1))
	mBase = m.M
	v1439 = m.ExcPending
	if v1439 != 0 {
		goto L62
	} else {
		goto L467
	}
L460:
	;
	v1430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1404)), 0, 4)))
	v1434 = v1428
	v1435 = v1429
	v1436 = base.B2i32(v1430 != int32(0))
	goto L459
L461:
	;
	v1424 = int32(1)
	if v1422 == v1424 {
		v1434 = v1423
		v1435 = v3
		v1436 = v1424
		goto L459
	} else {
		goto L466
	}
L462:
	;
	v1414 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v1415 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))))
	v1416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1415)), 776, 4)))
	if v1416 != 0 {
		v1422 = v1416
		v1423 = v1414
		goto L461
	} else {
		goto L465
	}
L463:
	;
	v1408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1405)), 0, 4)))
	if v1408 == int32(0) {
		goto L462
	} else {
		goto L464
	}
L464:
	;
	v1411 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v1412 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))))
	v1413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1412)), 776, 4)))
	v1422 = v1413
	v1423 = v1411
	goto L461
L465:
	;
	v1417 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1414)), 16, 8)))
	v1428 = v1414
	v1429 = base.B2i32(v1417&int64(281474976710657) == int64(0))
	goto L460
L466:
	;
	v1428 = v1423
	v1429 = v3
	goto L460
L467:
	;
	v1441 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18550072, 0, 8)))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11538]))) = base.I64_rotl(v1441, int64(32))
	v1445 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
	v1446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1445)), 2320, 4)))
	F__Z19fix_rownum_pointersP3THDP13st_select_lexPy(m, v1446, v301)
	mBase = m.M
	v1448 = m.ExcPending
	if v1448 != 0 {
		goto L62
	} else {
		goto L468
	}
L468:
	;
	v1450 = v172 & int32(2)
	v1453 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11234])))
	v1454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1453)), 688, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1454)), 64, 4))) = int32(0)
	v1470 = v154 ^ int32(1)
	v1477 = v475
	goto L469
L469:
	;
	v1497 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+176))
	v1498 = m.T0[v1497].(func(*base.Module, int32) int32)(m, v136+int32(168))
	mBase = m.M
	v1499 = m.ExcPending
	if v1499 != 0 {
		goto L62
	} else {
		goto L471
	}
L470:
	;
	v1835 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11234])))
	v1836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1835)), 688, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1836)), 64, 4))) = int32(1)
	v1845 = v1106
	v1846 = v1107
	v1848 = v1218
	v1849 = v1377
	v1852 = v1194
	goto L320
L471:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+268)) = v1498
	if v1498 != 0 {
		goto L472
	} else {
		goto L473
	}
L472:
	;
	goto L470
L473:
	;
	v1501 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[13971])))
	if v1501 != 0 {
		goto L472
	} else {
		goto L474
	}
L474:
	;
	v1502 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11234])))
	v1503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1502)), 556, 4)))
	if v1503 == int32(5) {
		goto L472
	} else {
		goto L475
	}
L475:
	;
	v1506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1502)), 688, 4)))
	v1507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1506)), 64, 4)))
	v1508 = int32(1)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1506))+64)) = v1507 + v1508
	if v154&v1508 != 0 {
		goto L476
	} else {
		goto L477
	}
L476:
	;
	v1513 = F__ZL24record_should_be_deletedP3THDP5TABLEP10SQL_SELECTP14Explain_deleteb(m, l1, v182, v1107, v1218)
	mBase = m.M
	v1514 = m.ExcPending
	if v1514 != 0 {
		goto L62
	} else {
		goto L479
	}
L477:
	;
	v1515 = v1470
	goto L478
L478:
	;
	if v1515&int32(1) != 0 {
		goto L480
	} else {
		goto L481
	}
L479:
	;
	v1515 = v1513
	goto L478
L480:
	;
	v1518 = int32(0)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v136))+55)) = uint8(v1518)
	if v1450 != 0 {
		goto L486
	} else {
		goto L487
	}
L481:
	;
	goto L482
L482:
	;
	v1812 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11234])))
	v1813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1812)), 556, 4)))
	if v1813 == int32(5) {
		goto L472
	} else {
		goto L561
	}
L483:
	;
	v1470 = int32(1)
	v1477 = v1802
	goto L469
L484:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+268)) = v1796
	goto L472
L485:
	;
	v1796 = int32(1)
	goto L484
L486:
	;
	if v145&int32(1) != 0 {
		goto L492
	} else {
		goto L493
	}
L487:
	;
	v1520 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+140))
	if v1520 == int32(0) {
		goto L486
	} else {
		goto L488
	}
L488:
	;
	v1524 = int32(0)
	v1529 = F__ZN19Table_triggers_list16process_triggersEP3THD14trg_event_type20trg_action_time_typebPbP4ListI4ItemE(m, v1520, l1, int32(2), v1524, v1524, v136+int32(55), v1524)
	mBase = m.M
	v1530 = m.ExcPending
	if v1530 != 0 {
		goto L62
	} else {
		goto L489
	}
L489:
	;
	if v1529 != 0 {
		goto L485
	} else {
		goto L490
	}
L490:
	;
	v1531 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v136))+55)))
	if v1531 != 0 {
		v1802 = v1477
		goto L483
	} else {
		goto L491
	}
L491:
	;
	goto L486
L492:
	;
	v1535 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+20))
	v1536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1535)), 0, 4)))
	v1537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1536)), 0, 4)))
	v1538 = m.T0[v1537].(func(*base.Module, int32, int32) int32)(m, v1535, v144+int32(1968))
	mBase = m.M
	v1539 = m.ExcPending
	if v1539 != 0 {
		goto L62
	} else {
		goto L495
	}
L493:
	;
	goto L494
L494:
	;
	v1543 = int32(0)
	v1545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1404)), 0, 4)))
	if base.B2i32(v1435 == v1543)|base.B2i32(v1545 == v1543) == v1543 {
		goto L499
	} else {
		goto L500
	}
L495:
	;
	if v1538 < int32(0) {
		goto L485
	} else {
		goto L496
	}
L496:
	;
	goto L494
L497:
	;
	if v1719 == int32(0) {
		goto L549
	} else {
		goto L550
	}
L498:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+268)) = v1717
	v1719 = v1717
	goto L497
L499:
	;
	v1551 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v136))+56)) = uint8(v1551)
	v1555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1404)), 36, 4)))
	v1556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1555)), 0, 4)))
	v1557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1556)), 336, 4)))
	v1558 = m.T0[v1557].(func(*base.Module, int32, int32) int64)(m, v1555, l1)
	mBase = m.M
	v1559 = m.ExcPending
	if v1559 != 0 {
		goto L62
	} else {
		goto L503
	}
L500:
	;
	goto L501
L501:
	;
	v1689 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))))
	v1690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1689)), 776, 4)))
	v1693 = F__ZN5TABLE10delete_rowILb0EEEib(m, v182, base.B2i32(v1690 == int32(1)))
	mBase = m.M
	v1694 = m.ExcPending
	if v1694 != 0 {
		goto L62
	} else {
		goto L545
	}
L502:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+268)) = v1676
	if v1676 != 0 {
		v1719 = v1676
		goto L497
	} else {
		goto L542
	}
L503:
	;
	v1560 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1404))+16))
	v1561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1560)), 0, 4)))
	v1562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1561)), 336, 4)))
	v1563 = m.T0[v1562].(func(*base.Module, int32, int32) int64)(m, v1560, l1)
	mBase = m.M
	v1564 = m.ExcPending
	if v1564 != 0 {
		goto L62
	} else {
		goto L504
	}
L504:
	;
	v1565 = base.B2i32(v1563 <= v1558)
	v1566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1404)), 40, 4)))
	v1567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1566)), 0, 4)))
	v1568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1567)), 336, 4)))
	v1569 = m.T0[v1568].(func(*base.Module, int32, int32) int64)(m, v1566, l1)
	mBase = m.M
	v1570 = m.ExcPending
	if v1570 != 0 {
		goto L62
	} else {
		goto L505
	}
L505:
	;
	v1571 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1404))+24))
	v1572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1571)), 0, 4)))
	v1573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1572)), 336, 4)))
	v1574 = m.T0[v1573].(func(*base.Module, int32, int32) int64)(m, v1571, l1)
	mBase = m.M
	v1575 = m.ExcPending
	if v1575 != 0 {
		goto L62
	} else {
		goto L506
	}
L506:
	;
	v1576 = base.B2i32(v1569 <= v1574)
	v1577 = v1565 & v1576
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+int32(56))), 0, 1))) = uint8(v1577)
	v1579 = int32(0)
	if v1577 != 0 {
		v1663 = v1579
		goto L507
	} else {
		goto L508
	}
L507:
	;
	v1676 = v1663
	goto L502
L508:
	;
	v1580 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))))
	v1583 = base.B2i32(v1558 < v1563)
	if v1558 < v1563 {
		goto L509
	} else {
		goto L510
	}
L509:
	;
	v1584 = int32(806)
	goto L511
L510:
	;
	v1584 = int32(804)
	goto L511
L511:
	;
	v1586 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1580+v1584)), 0, 2))))
	v1590 = v148 + int32(1264)
	if v1558 < v1563 {
		goto L512
	} else {
		goto L513
	}
L512:
	;
	v1591 = v148 + int32(1256)
	goto L514
L513:
	;
	v1591 = v1590
	goto L514
L514:
	;
	v1592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1591)), 0, 4)))
	v1593 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v1594 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1593)), 416, 8)))
	v1595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1580)), 424, 4)))
	if v1595 != 0 {
		goto L515
	} else {
		goto L516
	}
L515:
	;
	v1596 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+40))
	v1597 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+36))
	base.MemoryCopy(m, v1596, v1597, v1595)
	goto L517
L516:
	;
	goto L517
L517:
	;
	v1599 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+116))
	v1603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1599+v1586<<(uint(int32(2))%32))), 0, 4)))
	v1605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 0, 4)))
	v1606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1605)), 64, 4)))
	v1607 = m.T0[v1606].(func(*base.Module, int32, int32, int32) int32)(m, v1592, v1603, int32(1))
	mBase = m.M
	v1608 = m.ExcPending
	if v1608 != 0 {
		goto L62
	} else {
		goto L519
	}
L518:
	;
	v1639 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))))
	v1640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1639)), 424, 4)))
	if v1640 != 0 {
		goto L532
	} else {
		goto L533
	}
L519:
	;
	if v1607 != 0 {
		v1638 = v1607
		goto L518
	} else {
		goto L520
	}
L520:
	;
	v1609 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+132))
	if v1609 == int32(0) {
		goto L521
	} else {
		goto L522
	}
L521:
	;
	v1620 = F__ZN5TABLE23update_generated_fieldsEv(m, v182)
	mBase = m.M
	v1621 = m.ExcPending
	if v1621 != 0 {
		goto L62
	} else {
		goto L524
	}
L522:
	;
	v1612 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+112))
	v1613 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))))
	v1614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1613)), 688, 4)))
	v1618 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1612+v1614*int32(120))), 33, 1))))
	if v1618 != 0 {
		goto L521
	} else {
		goto L523
	}
L523:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+128)) = v1609
	goto L521
L524:
	;
	if v1620 != 0 {
		v1638 = v1620
		goto L518
	} else {
		goto L525
	}
L525:
	;
	v1622 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v1623 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+40))
	v1624 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+36))
	v1625 = F__ZN7handler13ha_update_rowEPKhS1_(m, v1622, v1623, v1624)
	mBase = m.M
	v1626 = m.ExcPending
	if v1626 != 0 {
		goto L62
	} else {
		goto L526
	}
L526:
	;
	if v1625 != 0 {
		v1638 = v1625
		goto L518
	} else {
		goto L527
	}
L527:
	;
	v1627 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+140))
	if v1627 == int32(0) {
		goto L528
	} else {
		goto L529
	}
L528:
	;
	v1638 = int32(0)
	goto L518
L529:
	;
	goto L530
L530:
	;
	v1631 = int32(0)
	v1632 = int32(1)
	v1636 = F__ZN19Table_triggers_list16process_triggersEP3THD14trg_event_type20trg_action_time_typebPbP4ListI4ItemE(m, v1627, l1, v1631, v1632, v1632, v1631, v1631)
	mBase = m.M
	v1637 = m.ExcPending
	if v1637 != 0 {
		goto L62
	} else {
		goto L531
	}
L531:
	;
	v1638 = v1636
	goto L518
L532:
	;
	v1641 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+36))
	v1642 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+40))
	base.MemoryCopy(m, v1641, v1642, v1640)
	goto L534
L533:
	;
	goto L534
L534:
	;
	if v1638 != 0 {
		goto L535
	} else {
		goto L536
	}
L535:
	;
	v1644 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v1645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1644)), 0, 4)))
	v1646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1645)), 380, 4)))
	m.T0[v1646].(func(*base.Module, int32, int64))(m, v1644, v1594)
	mBase = m.M
	v1648 = m.ExcPending
	if v1648 != 0 {
		goto L62
	} else {
		goto L538
	}
L536:
	;
	goto L537
L537:
	;
	if v1563 <= v1558 {
		v1663 = v1579
		goto L507
	} else {
		goto L539
	}
L538:
	;
	v1676 = v1638
	goto L502
L539:
	;
	if v1569 <= v1574 {
		v1663 = v1579
		goto L507
	} else {
		goto L540
	}
L540:
	;
	v1649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1590)), 0, 4)))
	v1650 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+116))
	v1651 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))))
	v1652 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1651)), 804, 2))))
	v1656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1650+v1652<<(uint(int32(2))%32))), 0, 4)))
	v1657 = F__ZN5TABLE18period_make_insertEP4ItemP5Field(m, v182, v1649, v1656)
	mBase = m.M
	v1658 = m.ExcPending
	if v1658 != 0 {
		goto L62
	} else {
		goto L541
	}
L541:
	;
	v1663 = v1657
	goto L507
L542:
	;
	v1678 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v136))+56)))
	if v1678&int32(1) == int32(0) {
		v1719 = v1676
		goto L497
	} else {
		goto L543
	}
L543:
	;
	v1683 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))))
	v1684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1683)), 776, 4)))
	v1687 = F__ZN5TABLE10delete_rowILb0EEEib(m, v182, base.B2i32(v1684 == int32(1)))
	mBase = m.M
	v1688 = m.ExcPending
	if v1688 != 0 {
		goto L62
	} else {
		goto L544
	}
L544:
	;
	v1717 = v1687
	goto L498
L545:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+268)) = v1693
	if v1693 != 0 {
		v1719 = v1693
		goto L497
	} else {
		goto L546
	}
L546:
	;
	v1696 = int32(0)
	v1697 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1404))))
	if v1435|base.B2i32(v1697 == v1696) != 0 {
		v1719 = v1696
		goto L497
	} else {
		goto L547
	}
L547:
	;
	v1703 = F__ZN5TABLE22insert_portion_of_timeEP3THDRK19vers_select_conds_tPy(m, v182, l1, v1404, v136+int32(56))
	mBase = m.M
	v1704 = m.ExcPending
	if v1704 != 0 {
		goto L62
	} else {
		goto L548
	}
L548:
	;
	v1717 = v1703
	goto L498
L549:
	;
	v1733 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v301)))) = v1733 + int64(1)
	if v1450 != 0 {
		goto L552
	} else {
		goto L553
	}
L550:
	;
	goto L551
L551:
	;
	v1755 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v1756 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
	v1757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1756)), 4058, 4)))
	v1762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1755)), 0, 4)))
	v1763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 40, 4)))
	m.T0[v1763].(func(*base.Module, int32, int32, int32))(m, v1755, v1719, int32(base.Ui32(v1757)>>(uint(int32(1))%32))&int32(2048))
	mBase = m.M
	v1765 = m.ExcPending
	if v1765 != 0 {
		goto L62
	} else {
		goto L559
	}
L552:
	;
	v1749 = v1477 - int64(1)
	if v149 == int64(-1) {
		v1802 = v1749
		goto L483
	} else {
		goto L557
	}
L553:
	;
	v1737 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+140))
	if v1737 == int32(0) {
		goto L552
	} else {
		goto L554
	}
L554:
	;
	v1742 = int32(0)
	v1745 = F__ZN19Table_triggers_list16process_triggersEP3THD14trg_event_type20trg_action_time_typebPbP4ListI4ItemE(m, v1737, l1, int32(2), int32(1), v1742, v1742, v1742)
	mBase = m.M
	v1746 = m.ExcPending
	if v1746 != 0 {
		goto L62
	} else {
		goto L555
	}
L555:
	;
	if v1745 != 0 {
		goto L485
	} else {
		goto L556
	}
L556:
	;
	goto L552
L557:
	;
	if v1749 != int64(0) {
		v1802 = v1749
		goto L483
	} else {
		goto L558
	}
L558:
	;
	v1796 = int32(-1)
	goto L484
L559:
	;
	v1766 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11234])))
	v1767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1766)), 556, 4)))
	if v1767 != int32(5) {
		v1802 = v1477
		goto L483
	} else {
		goto L560
	}
L560:
	;
	goto L485
L561:
	;
	v1817 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v1818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1817)), 0, 4)))
	v1819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1818)), 360, 4)))
	m.T0[v1819].(func(*base.Module, int32))(m, v1817)
	mBase = m.M
	v1821 = m.ExcPending
	if v1821 != 0 {
		goto L62
	} else {
		goto L562
	}
L562:
	;
	v1470 = int32(0)
	goto L469
L563:
	;
	if v1852 == int32(0) {
		goto L568
	} else {
		goto L569
	}
L564:
	;
	v1878 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11234])))
	v1879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1878)), 556, 4)))
	if v1879 != int32(5) {
		goto L563
	} else {
		goto L567
	}
L565:
	;
	goto L566
L566:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+268)) = int32(1)
	goto L563
L567:
	;
	goto L566
L568:
	;
	v1908 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18549580, 0, 8)))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11538]))) = base.I64_rotl(v1908, int64(32))
	F__Z15end_read_recordP11READ_RECORD(m, v136+int32(168))
	mBase = m.M
	v1915 = m.ExcPending
	if v1915 != 0 {
		goto L62
	} else {
		goto L576
	}
L569:
	;
	v1886 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v1887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1886)), 0, 4)))
	v1888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1887)), 140, 4)))
	v1889 = m.T0[v1888].(func(*base.Module, int32) int32)(m, v1886)
	mBase = m.M
	v1890 = m.ExcPending
	if v1890 != 0 {
		goto L62
	} else {
		goto L570
	}
L570:
	;
	if v1889 == int32(0) {
		goto L568
	} else {
		goto L571
	}
L571:
	;
	v1893 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+268))
	if v1893 != int32(1) {
		goto L572
	} else {
		goto L573
	}
L572:
	;
	v1896 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v1898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1896)), 0, 4)))
	v1899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1898)), 40, 4)))
	m.T0[v1899].(func(*base.Module, int32, int32, int32))(m, v1896, v1889, int32(0))
	mBase = m.M
	v1901 = m.ExcPending
	if v1901 != 0 {
		goto L62
	} else {
		goto L575
	}
L573:
	;
	goto L574
L574:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+268)) = int32(1)
	goto L568
L575:
	;
	goto L574
L576:
	;
	v1916 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v148))+1240))
	if v1916 != 0 {
		goto L577
	} else {
		goto L578
	}
L577:
	;
	v1917 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	F__ZN7handler25ha_release_auto_incrementEv(m, v1917)
	mBase = m.M
	v1919 = m.ExcPending
	if v1919 != 0 {
		goto L62
	} else {
		goto L580
	}
L578:
	;
	goto L579
L579:
	;
	if v801 == int32(0) {
		goto L581
	} else {
		goto L582
	}
L580:
	;
	goto L579
L581:
	;
	v1922 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v1924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1922)), 0, 4)))
	v1925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1924)), 340, 4)))
	v1926 = m.T0[v1925].(func(*base.Module, int32, int32) int32)(m, v1922, int32(0))
	mBase = m.M
	v1927 = m.ExcPending
	if v1927 != 0 {
		goto L62
	} else {
		goto L584
	}
L582:
	;
	goto L583
L583:
	;
	v1929 = int32(0)
	v1930 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1848)), 452, 1))))
	if v1930 != int32(1) {
		goto L585
	} else {
		goto L586
	}
L584:
	;
	goto L583
L585:
	;
	v1953 = v1845
	v1954 = v1846
	v1957 = v1849
	v1960 = v1929
	v1963 = int32(0)
	v1967 = v1875
	goto L118
L586:
	;
	goto L587
L587:
	;
	v1936 = v1848 + int32(424)
	v1938 = F_my_timer_microseconds(m)
	mBase = m.M
	v1939 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1936)), 16, 8)))
	v1941 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v1936))+8))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v1936))+8)) = v1938 - v1939 + v1941
	F__Z24process_gap_time_trackerP3THDy(m, l1, v1938)
	mBase = m.M
	v1945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1936)), 24, 4)))
	if v1945 != 0 {
		goto L589
	} else {
		goto L590
	}
L588:
	;
	v1953 = v1845
	v1954 = v1846
	v1957 = v1849
	v1960 = v1929
	v1963 = int32(0)
	v1967 = v1875
	goto L118
L589:
	;
	F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, l1, v1945, v1938)
	mBase = m.M
	goto L591
L590:
	;
	goto L591
L591:
	;
	goto L588
L592:
	;
	F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc(m, l1, v148, int32(1))
	mBase = m.M
	v1988 = m.ExcPending
	if v1988 != 0 {
		goto L62
	} else {
		goto L595
	}
L593:
	;
	goto L594
L594:
	;
	v1989 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
	v1990 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1989)), 2320, 4)))
	v1991 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1990)), 498, 1))))
	if v1991&int32(1) == int32(0) {
		goto L596
	} else {
		goto L597
	}
L595:
	;
	goto L594
L596:
	;
	v1996 = F__ZN13st_select_lex16save_leaf_tablesEP3THD(m, v1990, l1)
	mBase = m.M
	v1997 = m.ExcPending
	if v1997 != 0 {
		goto L62
	} else {
		goto L599
	}
L597:
	;
	goto L598
L598:
	;
	if v1957 != 0 {
		goto L600
	} else {
		goto L601
	}
L599:
	;
	v1998 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
	v1999 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998)), 2320, 4)))
	v2000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1999))+496)) = v2000 | int32(65536)
	v2004 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
	v2005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2004)), 2320, 4)))
	v2006 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2005)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2005))+496)) = v2006 & int32(-16385)
	goto L598
L600:
	;
	F__ZN6UniqueD2Ev(m, v1957)
	mBase = m.M
	v2012 = m.ExcPending
	if v2012 != 0 {
		goto L62
	} else {
		goto L603
	}
L601:
	;
	goto L602
L602:
	;
	if v1954 != 0 {
		goto L604
	} else {
		goto L605
	}
L603:
	;
	goto L602
L604:
	;
	F__ZN10SQL_SELECTD2Ev(m, v1954)
	mBase = m.M
	v2014 = m.ExcPending
	if v2014 != 0 {
		goto L62
	} else {
		goto L607
	}
L605:
	;
	goto L606
L606:
	;
	if v297 != 0 {
		goto L608
	} else {
		goto L609
	}
L607:
	;
	goto L606
L608:
	;
	v2024 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+268))
	if v2024 < int32(0) {
		goto L614
	} else {
		goto L615
	}
L609:
	;
	v2015 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v301))))
	if v2015 == int64(0) {
		goto L608
	} else {
		goto L610
	}
L610:
	;
	v2018 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[13983])))
	v2019 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2018)), 12, 1))) = uint8(v2019)
	v2021 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[13983])))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2021)), 28, 1))) = uint8(v2019)
	goto L608
L611:
	;
	v2145 = int32(0)
	v2146 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
	v2147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2146)), 4058, 4)))
	if v2145 <= v2144 {
		goto L659
	} else {
		goto L660
	}
L612:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[13745]))) = v2100
	v2141 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+268))
	v2144 = v2141
	goto L611
L613:
	;
	v2127 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))))
	v2128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2127)), 552, 4)))
	if v2128 == int32(0) {
		v2144 = v2126
		goto L611
	} else {
		goto L655
	}
L614:
	;
	v2035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	if v2035 == int32(1) {
		v2126 = v2024
		goto L613
	} else {
		goto L618
	}
L615:
	;
	v2027 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[13983])))
	v2028 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2027)), 28, 1))))
	if v2028 != 0 {
		goto L614
	} else {
		goto L616
	}
L616:
	;
	v2029 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l1))+1908)))
	if v2029&int32(16) == int32(0) {
		v2126 = v2024
		goto L613
	} else {
		goto L617
	}
L617:
	;
	goto L614
L618:
	;
	v2038 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))))
	v2039 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2038)), 636, 4)))
	if v2039 != int32(1) {
		v2126 = v2024
		goto L613
	} else {
		goto L619
	}
L619:
	;
	if v2024 < int32(0) {
		goto L621
	} else {
		goto L622
	}
L620:
	;
	v2078 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))))
	v2079 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2078)), 776, 4)))
	if v2079 != int32(2) {
		goto L637
	} else {
		goto L638
	}
L621:
	;
	F__ZN3THD11clear_errorEb(m, l1)
	mBase = m.M
	v2046 = m.ExcPending
	if v2046 != 0 {
		goto L62
	} else {
		goto L624
	}
L622:
	;
	goto L623
L623:
	;
	v2047 = int32(0)
	if base.B2i32(v1967 == v2047) == v2047 {
		goto L628
	} else {
		goto L629
	}
L624:
	;
	v2076 = int32(0)
	goto L620
L625:
	;
	v2076 = v2075
	goto L620
L626:
	;
	v2075 = v2072
	goto L625
L627:
	;
	v2070 = F__ZN3THD12killed_errnoEv(m, l1)
	mBase = m.M
	v2072 = v2070
	goto L626
L628:
	;
	v2051 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[13971])))
	if v2051&int32(-2) != int32(2) {
		goto L627
	} else {
		goto L631
	}
L629:
	;
	goto L630
L630:
	;
	v2056 = int32(0)
	v2057 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11234])))
	v2058 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2057)), 556, 4)))
	if v2058 != int32(5) {
		v2072 = v2056
		goto L626
	} else {
		goto L632
	}
L631:
	;
	goto L630
L632:
	;
	v2061 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v2057))+8))
	if v2061 == int32(0) {
		v2072 = v2056
		goto L626
	} else {
		goto L633
	}
L633:
	;
	__sv1, __sv1__h = base.Simd_p_fx133(m, v2061, 0x5250000041d, 0x787000004a0)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L634
	} else {
		goto L635
	}
L634:
	;
	v2069 = int32(0)
	goto L636
L635:
	;
	v2069 = v2061
	goto L636
L636:
	;
	v2075 = v2069
	goto L625
L637:
	;
	v2083 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l1))+1908)))
	if v2083&int32(16) == int32(0) {
		goto L641
	} else {
		goto L642
	}
L638:
	;
	v2099 = int32(1)
	goto L639
L639:
	;
	v2100 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[13745])))
	if v2099 == int32(0) {
		goto L647
	} else {
		goto L648
	}
L640:
	;
	v2099 = v2098
	goto L639
L641:
	;
	v2098 = int32(0)
	goto L640
L642:
	;
	goto L643
L643:
	;
	v2089 = F__ZNK3THD21binlog_get_cache_mngrEv(m, l1)
	mBase = m.M
	if v2089 == int32(0) {
		goto L644
	} else {
		goto L645
	}
L644:
	;
	v2098 = int32(1)
	goto L640
L645:
	;
	goto L646
L646:
	;
	v2093 = F__Z15use_trans_cachePK3THDb(m, l1, v297)
	mBase = m.M
	v2094 = F__Z29binlog_get_pending_rows_eventP17binlog_cache_mngrb(m, v2089, v2093)
	mBase = m.M
	v2098 = base.B2i32(v2094 == int32(0))
	goto L640
L647:
	;
	goto L650
L648:
	;
	if v2100 == int32(1) {
		goto L647
	} else {
		goto L649
	}
L649:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[13745]))) = int32(1)
	goto L647
L650:
	;
	v2107 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+64))
	v2108 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+68))
	v2110 = F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m, l1, v1963, v2107, v2108, v297, int32(0), v2076)
	mBase = m.M
	v2111 = m.ExcPending
	if v2111 != 0 {
		goto L652
	} else {
		goto L653
	}
L651:
	;
	if v2110 <= int32(0) {
		goto L612
	} else {
		goto L654
	}
L652:
	;
	v2112 = int32(m.ExcTag)
	v2113 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v136
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9620, 4))) = v2100
	{
		m.ExcTag = uint32(v2112)
		m.ExcVals[0] = uint64(v2113)
		m.ExcPending = 1
	}
	goto L62
L653:
	;
	goto L651
L654:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[13745]))) = v2100
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+268)) = int32(1)
	v2126 = int32(1)
	goto L613
L655:
	;
	v2131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2127)), 636, 4)))
	if v2131 != int32(1) {
		v2144 = v2126
		goto L611
	} else {
		goto L656
	}
L656:
	;
	v2134 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v2135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2134)), 369, 1))))
	if v2135 != int32(1) {
		v2144 = v2126
		goto L611
	} else {
		goto L657
	}
L657:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2127))+636)) = int32(2)
	v2144 = v2126
	goto L611
L658:
	;
	if v1953 != 0 {
		goto L680
	} else {
		goto L681
	}
L659:
	;
	if v2147&int32(4096) == int32(0) {
		goto L658
	} else {
		goto L662
	}
L660:
	;
	goto L661
L661:
	;
	if v2147&int32(8) != 0 {
		v2280 = v2145
		v2283 = v1953
		v2290 = v1960
		goto L113
	} else {
		goto L665
	}
L662:
	;
	v2154 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11234])))
	v2155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2154)), 556, 4)))
	if v2155 == int32(5) {
		goto L658
	} else {
		goto L663
	}
L663:
	;
	v2158 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11432]))))
	if v2158 != 0 {
		goto L658
	} else {
		goto L664
	}
L664:
	;
	goto L661
L665:
	;
	v2162 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v301))))
	F__ZN3THD20collect_unit_resultsEyy(m, l1, int64(0), v2162)
	mBase = m.M
	v2164 = m.ExcPending
	if v2164 != 0 {
		goto L62
	} else {
		goto L666
	}
L666:
	;
	if v145&int32(1) != 0 {
		goto L667
	} else {
		goto L668
	}
L667:
	;
	v2167 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+20))
	v2168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2167)), 0, 4)))
	v2169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2168)), 36, 4)))
	v2170 = m.T0[v2169].(func(*base.Module, int32) int32)(m, v2167)
	mBase = m.M
	v2171 = m.ExcPending
	if v2171 != 0 {
		goto L62
	} else {
		goto L670
	}
L668:
	;
	goto L669
L669:
	;
	v2172 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v301))))
	v2173 = int64(0)
	*(*int64)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11233]))) = v2172
	v2177 = *(*int64)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[14077])))
	if v2173 < v2172 {
		goto L672
	} else {
		goto L673
	}
L670:
	;
	goto L658
L671:
	;
	goto L658
L672:
	;
	v2181 = v2172
	goto L674
L673:
	;
	v2181 = v2173
	goto L674
L674:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[14077]))) = v2177 + v2181
	v2184 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11234])))
	v2185 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11235])))
	if v2185 != 0 {
		goto L676
	} else {
		goto L677
	}
L675:
	;
	goto L671
L676:
	;
	v2186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2184)), 564, 1))))
	if v2186 != 0 {
		goto L675
	} else {
		goto L679
	}
L677:
	;
	goto L678
L678:
	;
	F__ZN16Diagnostics_area13set_ok_statusEyyPKc(m, v2184, v2172, v2173, int32(0))
	mBase = m.M
	goto L675
L679:
	;
	goto L678
L680:
	;
	v2189 = F__ZN9SORT_INFOD2Ev(m, v1953)
	mBase = m.M
	v2190 = m.ExcPending
	if v2190 != 0 {
		goto L62
	} else {
		goto L683
	}
L681:
	;
	goto L682
L682:
	;
	if v1960 == int32(0) {
		goto L688
	} else {
		goto L689
	}
L683:
	;
	if v2189 == int32(0) {
		goto L685
	} else {
		goto L686
	}
L684:
	;
	goto L682
L685:
	;
	F_dlfree(m, v2189)
	mBase = m.M
	goto L684
L686:
	;
	v2194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2194 == int32(0) {
		goto L685
	} else {
		goto L687
	}
L687:
	;
	v2198 = F_malloc_usable_size(m, v2189)
	mBase = m.M
	v2201 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2198))
	goto L685
L688:
	;
	F__Z20free_underlaid_joinsP3THDP13st_select_lex(m, v147)
	mBase = m.M
	v2212 = m.ExcPending
	if v2212 != 0 {
		goto L62
	} else {
		goto L692
	}
L689:
	;
	v2206 = F__ZN13st_select_lex31optimize_unflattened_subqueriesEb(m, v147, int32(0))
	mBase = m.M
	v2207 = m.ExcPending
	if v2207 != 0 {
		goto L62
	} else {
		goto L690
	}
L690:
	;
	if v2206 == int32(0) {
		goto L688
	} else {
		goto L691
	}
L691:
	;
	v2415 = int32(1)
	goto L58
L692:
	;
	v2213 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v2214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213)), 412, 4)))
	if v2214 != 0 {
		goto L693
	} else {
		goto L694
	}
L693:
	;
	v2215 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v2213))))
	v2216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2215)), 544, 4)))
	m.T0[v2216].(func(*base.Module, int32))(m, v2213)
	mBase = m.M
	v2218 = m.ExcPending
	if v2218 != 0 {
		goto L62
	} else {
		goto L696
	}
L694:
	;
	goto L695
L695:
	;
	v2219 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v136))+268))
	if int32(0) <= v2219 {
		goto L697
	} else {
		goto L698
	}
L696:
	;
	goto L695
L697:
	;
	v2415 = int32(1)
	goto L58
L698:
	;
	goto L699
L699:
	;
	v2223 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11234])))
	v2224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2223)), 556, 4)))
	v2415 = base.B2i32(v2224 == int32(5))
	goto L58
L700:
	;
	v2248 = int32(0)
	v2251 = base.B2i32(v2246 == v2248)
	v2252 = v2248
	v2253 = v2234
	v2257 = v2238
	goto L115
L701:
	;
	v2264 = v2251
	v2265 = v2252
	v2266 = v2253
	v2270 = v2257
	goto L114
L702:
	;
	v2280 = v2264
	v2283 = v2265
	v2290 = v2270
	goto L113
L703:
	;
	v2313 = F__ZN9SORT_INFOD2Ev(m, v2283)
	mBase = m.M
	v2314 = m.ExcPending
	if v2314 != 0 {
		goto L62
	} else {
		goto L706
	}
L704:
	;
	goto L705
L705:
	;
	v2329 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11234])))
	v2330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2329)), 556, 4)))
	if v2290^int32(1)|base.B2i32(v2330 == int32(5)) != 0 {
		goto L711
	} else {
		goto L712
	}
L706:
	;
	if v2313 == int32(0) {
		goto L708
	} else {
		goto L709
	}
L707:
	;
	goto L705
L708:
	;
	F_dlfree(m, v2313)
	mBase = m.M
	goto L707
L709:
	;
	v2318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2318 == int32(0) {
		goto L708
	} else {
		goto L710
	}
L710:
	;
	v2322 = F_malloc_usable_size(m, v2313)
	mBase = m.M
	v2325 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2322))
	goto L708
L711:
	;
	F__Z20free_underlaid_joinsP3THDP13st_select_lex(m, v147)
	mBase = m.M
	v2341 = m.ExcPending
	if v2341 != 0 {
		goto L62
	} else {
		goto L715
	}
L712:
	;
	v2335 = F__ZN13st_select_lex31optimize_unflattened_subqueriesEb(m, v147, int32(0))
	mBase = m.M
	v2336 = m.ExcPending
	if v2336 != 0 {
		goto L62
	} else {
		goto L713
	}
L713:
	;
	if v2335 == int32(0) {
		goto L711
	} else {
		goto L714
	}
L714:
	;
	v2415 = int32(1)
	goto L58
L715:
	;
	v2342 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4))
	v2343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2342)), 412, 4)))
	if v2343 == int32(0) {
		goto L59
	} else {
		goto L716
	}
L716:
	;
	v2346 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v2342))))
	v2347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2346)), 544, 4)))
	m.T0[v2347].(func(*base.Module, int32))(m, v2342)
	mBase = m.M
	v2349 = m.ExcPending
	if v2349 != 0 {
		goto L62
	} else {
		goto L717
	}
L717:
	;
	goto L61
L718:
	;
	F__Z15end_read_recordP11READ_RECORD(m, v136+int32(168))
	mBase = m.M
	v2393 = m.ExcPending
	if v2393 != 0 {
		goto L720
	} else {
		goto L721
	}
L719:
	;
	{
		m.ExcTag = uint32(v2386)
		m.ExcVals[0] = uint64(v2387)
		m.ExcPending = 1
	}
	goto L12
L720:
	;
	m.ExcPending = 0
	m.G0 = v136
	F__ZSt9terminatev(m)
	mBase = m.M
	v2399 = m.ExcPending
	if v2399 != 0 {
		goto L12
	} else {
		goto L722
	}
L721:
	;
	goto L719
L722:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L723:
	;
	v2402 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11234])))
	v2403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2402)), 556, 4)))
	if v2403 == int32(5) {
		v2415 = v2401
		goto L58
	} else {
		goto L724
	}
L724:
	;
	v2406 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[13971])))
	v2415 = base.B2i32(v2406 != int32(0))
	goto L58
L725:
	;
	F__Z15end_read_recordP11READ_RECORD(m, v136+int32(168))
	mBase = m.M
	v2448 = m.ExcPending
	if v2448 != 0 {
		goto L727
	} else {
		goto L728
	}
L726:
	;
	m.G0 = v136 + int32(272)
	v2494 = v2415
	goto L13
L727:
	;
	m.ExcPending = 0
	m.G0 = v136
	F__ZSt9terminatev(m)
	mBase = m.M
	v2454 = m.ExcPending
	if v2454 != 0 {
		goto L12
	} else {
		goto L729
	}
L728:
	;
	goto L726
L729:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L730:
	;
	v2501 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+1212))
	if v2501 != 0 {
		goto L733
	} else {
		goto L734
	}
L731:
	;
	goto L732
L732:
	;
	if v2494|base.B2i32(v2496 == int32(5)) != 0 {
		goto L740
	} else {
		goto L741
	}
L733:
	;
	goto L736
L734:
	;
	v2507 = v2500
	goto L735
L735:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+1212)) = v2507
	goto L732
L736:
	;
	v2502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2501)), 0, 4)))
	v2503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2502)), 32, 4)))
	m.T0[v2503].(func(*base.Module, int32))(m, v2501)
	mBase = m.M
	v2505 = m.ExcPending
	if v2505 != 0 {
		goto L738
	} else {
		goto L739
	}
L737:
	;
	v2506 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+72))
	v2507 = v2506
	goto L735
L738:
	;
	goto L12
L739:
	;
	goto L737
L740:
	;
	v2510 = int32(1)
	v2511 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+49)))
	if v2511 != v2510 {
		v2587 = v2510
		goto L7
	} else {
		goto L743
	}
L741:
	;
	goto L742
L742:
	;
	v2519 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
	v2520 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2519)), 4160, 1))))
	if v2520 == int32(0) {
		goto L745
	} else {
		goto L746
	}
L743:
	;
	v2514 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+20))
	v2515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2514)), 0, 4)))
	v2516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2515)), 44, 4)))
	m.T0[v2516].(func(*base.Module, int32))(m, v2514)
	mBase = m.M
	v2518 = m.ExcPending
	if v2518 != 0 {
		goto L12
	} else {
		goto L744
	}
L744:
	;
	v2587 = v2510
	goto L7
L745:
	;
	v2523 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v2519))+4058)))
	if v2523&int32(8) == int32(0) {
		goto L9
	} else {
		goto L748
	}
L746:
	;
	goto L747
L747:
	;
	v2528 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v2519))+2352))
	v2533 = F__ZN13Explain_query12send_explainEP3THDb(m, v2528, l1, int32(base.Ui32(v2520&int32(2))>>(uint(int32(1))%32)))
	mBase = m.M
	v2534 = m.ExcPending
	if v2534 != 0 {
		goto L12
	} else {
		goto L749
	}
L748:
	;
	goto L747
L749:
	;
	goto L8
L750:
	;
	v2577 = F_pop_dynamic(m, l1+int32(124))
	mBase = m.M
	goto L753
L751:
	;
	{
		m.ExcTag = uint32(v2571)
		m.ExcVals[0] = uint64(v2572)
		m.ExcPending = 1
	}
	goto L1
L753:
	;
	goto L751
L754:
	;
	v2600 = v2582
	goto L6
L755:
	;
	if v2587 == int32(0) {
		v2600 = v2589
		goto L6
	} else {
		goto L756
	}
L756:
	;
	v2594 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+49)))
	if v2594 != int32(1) {
		v2600 = v2589
		goto L6
	} else {
		goto L757
	}
L757:
	;
	v2597 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2589)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+40)) = v2597
	v2600 = v2589
	goto L6
L758:
	;
	goto L5
L759:
	;
	v2652 = F_pop_dynamic(m, l1+int32(124))
	mBase = m.M
	goto L762
L760:
	;
	return v2616
L762:
	;
	goto L760
}
func F__ZN14Sql_cmd_update13prepare_innerEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v11 int64
	_ = v11
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int64
	_ = v23
	var v27 int32
	_ = v27
	var v29 int64
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int64
	_ = v129
	var v135 int32
	_ = v135
	var v145 int32
	_ = v145
	var v154, v154__h uint64
	_, _ = v154, v154__h
	var v165 int32
	_ = v165
	var v179 int32
	_ = v179
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v202 int64
	_ = v202
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int64
	_ = v209
	var v210 int32
	_ = v210
	var v211 int64
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v224 int64
	_ = v224
	var v231 int32
	_ = v231
	var v232 int64
	_ = v232
	var v236 int32
	_ = v236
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
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v261 int32
	_ = v261
	var v262 int64
	_ = v262
	var v263 int32
	_ = v263
	var v264 int64
	_ = v264
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int64
	_ = v333
	var v334 int64
	_ = v334
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v443 int32
	_ = v443
	var v448 int32
	_ = v448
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
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	var v470 int64
	_ = v470
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v477 int64
	_ = v477
	var v482 int32
	_ = v482
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v512 int32
	_ = v512
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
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
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v588 int32
	_ = v588
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v619 int64
	_ = v619
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v634 int32
	_ = v634
	v11 = int64(0)
	v16 = m.G0
	v18 = v16 + int32(-64)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 132, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 324, 4)))
	v23 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v21))+32))
	F__Z36read_statistics_for_tables_if_neededP3THDP10TABLE_LIST(m, l1, v22)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18549652, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7164, 8))) = base.I64_rotl(v29, int64(32))
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 57, 1))))
	if v33 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	m.G0 = v18 - int32(-64)
	return v634
L4:
	;
	v36 = int32(1)
	v37 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+16))
	v39 = F__Z20mysql_handle_derivedP3LEXj(m, v37, v36)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L1
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1240, 4)))
	if v42 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	if v39 != 0 {
		v634 = v36
		goto L3
	} else {
		goto L8
	}
L8:
	;
	goto L6
L9:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+57)))
	if v57 != 0 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v22))+481)))
	if v45 == int32(0) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v48 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v22))+28))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 4))) = v48
	F_my_error(m, int32(1965), int32(0), v16+int32(-16))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v634 = int32(1)
	goto L3
L13:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+57)))
	if v89 != 0 {
		goto L29
	} else {
		goto L30
	}
L14:
	;
	v58 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v22))+4))
	v60 = F__Z12unique_tableP3THDP10TABLE_LISTS2_j(m, l1, v22, v58, int32(0))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L1
	} else {
		goto L15
	}
L15:
	;
	if v60 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v22))+481)))
	if v64&int32(16) == int32(0) {
		goto L13
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v69 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4732, 4)))
	if v70 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L18
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = int32(8643695)
	F_my_error(m, int32(1235), int32(0), v16+int32(-32))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L1
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v22))+481)))
	if v80&int32(16) != 0 {
		goto L13
	} else {
		goto L24
	}
L23:
	;
	v634 = int32(1)
	goto L3
L24:
	;
	v83 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v69))+132))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 396, 4)))
	if v84 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 436, 4)))
	if v85 != 0 {
		goto L13
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v86 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+57)) = uint8(v86)
	goto L13
L28:
	;
	goto L27
L29:
	;
	goto L35
L30:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v22))+481)))
	if v90 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v98 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+16))
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4059, 1))))
	if v99&int32(16) == int32(0) {
		goto L29
	} else {
		goto L34
	}
L32:
	;
	v93 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v21))+288))
	if base.Ui32(v93) < base.Ui32(int32(2)) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v96 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+57)) = uint8(v96)
	goto L29
L34:
	;
	v104 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v98))+108))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v98))+108)) = v104 | int32(131072)
	goto L29
L35:
	;
	v109 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+20))
	v111 = F_alloc_root(m, v109, int32(168))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	if v111 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L1
	} else {
		goto L39
	}
L38:
	;
	goto L36
L39:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = int32(0)
	v634 = int32(1)
	goto L3
L41:
	;
	goto L42
L42:
	;
	v124 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+16))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4058, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4080, 4)))
	v127 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 24, 1))) = uint8(v127)
	v129 = int64(0)
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v111))+16)) = v129
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+4)) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 44, 4))) = v127
	v135 = v21 + int32(280)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+32)) = v135
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+28)) = v22
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v111)))) = int32(16843664)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 56, 4))) = v127
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+40)) = v111 + int32(36)
	v145 = int32(18586424)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+36)) = v145
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 60, 8))) = v129
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+52)) = v111 + int32(48)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+48)) = v145
	v154, v154__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v111, int32(80), v154, v154__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 124, 4))) = v127
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+112)) = v127
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+100)) = v124 + int32(2668)
	v165 = v21 + int32(360)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+96)) = v165
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 144, 8))) = v129
	*(*uint16)(unsafe.Add(mBase, uint64(uint32(v111))+140)) = uint16(v127)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+132)) = v126
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+128)) = v127
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+120)) = v111 + int32(116)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+116)) = v145
	v179 = int32(1)
	__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(0x101, 0x0, int32(3), int32(base.Ui32(v125)>>(uint(int32(12))%32))&v179)
	base.Simd_p_v128_store32_lane(m, v111, int32(136), v127, __sv1, __sv1__h)
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 360, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 4, 4)))
	if v191 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v195 = v191
	v196 = v190
	v202 = v11
	goto L46
L44:
	;
	v224 = v11
	goto L45
L45:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 160, 8))) = v224
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = v111
	v231 = m.G0
	v232 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v111))+160))
	if v232 == int64(0) {
		goto L51
	} else {
		goto L52
	}
L46:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 240, 4)))
	v209 = m.T0[v208].(func(*base.Module, int32) int64)(m, v195)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L1
	} else {
		goto L48
	}
L47:
	;
	v224 = v211
	goto L45
L48:
	;
	v211 = v209 | v202
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4, 4)))
	if v213 != 0 {
		v195 = v213
		v196 = v212
		v202 = v211
		goto L46
	} else {
		goto L49
	}
L49:
	;
	goto L47
L50:
	;
	if v443 != 0 {
		v634 = v179
		goto L3
	} else {
		goto L100
	}
L51:
	;
	v236 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+2516))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 384, 4)))
	F_my_message(m, int32(1096), v238, int32(0))
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L1
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v243 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+32))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 4, 4)))
	if v245 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v443 = int32(1)
	goto L50
L55:
	;
	v249 = v244
	v250 = v245
	goto L58
L56:
	;
	goto L57
L57:
	;
	v314 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+36))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
	if v315 != 0 {
		goto L72
	} else {
		goto L73
	}
L58:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 96, 4)))
	if v261 != 0 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	goto L57
L60:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 4, 4)))
	if v298 != 0 {
		v249 = v297
		v250 = v298
		goto L58
	} else {
		goto L71
	}
L61:
	;
	v262 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v111))+160))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 148, 4)))
	v264 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 440, 8)))
	if v262&v264 == int64(0) {
		goto L60
	} else {
		goto L62
	}
L62:
	;
	goto L63
L63:
	;
	v268 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+20))
	v270 = F_alloc_root(m, v268, int32(8))
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	if v270 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L65:
	;
	m.ExcPending = 0
	m.G0 = v231
	F__ZSt9terminatev(m)
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L1
	} else {
		goto L67
	}
L66:
	;
	goto L64
L67:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L68:
	;
	v280 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+40))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 4))) = int32(0)
	v443 = int32(1)
	goto L50
L69:
	;
	goto L70
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 4, 4))) = v250
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v270)))) = int32(18586424)
	v287 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+40))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4))) = v270
	v289 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+40))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+40)) = v290
	v292 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+44))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+44)) = v292 + int32(1)
	goto L60
L71:
	;
	goto L59
L72:
	;
	v319 = v314
	v320 = v315
	goto L75
L73:
	;
	goto L74
L74:
	;
	v386 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+56))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+112)) = v386
	v388 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+20))
	v390 = v386 << (uint(int32(2)) % 32)
	v391 = F_alloc_root(m, v388, v390)
	mBase = m.M
	v392 = m.ExcPending
	if v392 != 0 {
		goto L1
	} else {
		goto L91
	}
L75:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 96, 4)))
	if v331 != 0 {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	goto L74
L77:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 4, 4)))
	if v370 != 0 {
		v319 = v369
		v320 = v370
		goto L75
	} else {
		goto L89
	}
L78:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 148, 4)))
	v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 440, 8)))
	v334 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v111))+160))
	if v333&v334 == int64(0) {
		goto L77
	} else {
		goto L79
	}
L79:
	;
	goto L80
L80:
	;
	v338 = m.G1
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+int32(372))), 0, 4)))
	goto L83
L81:
	;
	if v343 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L82:
	;
	m.ExcPending = 0
	m.G0 = v231
	F__ZSt9terminatev(m)
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L1
	} else {
		goto L85
	}
L83:
	;
	v343 = F_thd_alloc(m, v341, int32(8))
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L82
	} else {
		goto L84
	}
L84:
	;
	goto L81
L85:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L86:
	;
	v353 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+52))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 4))) = int32(0)
	goto L77
L87:
	;
	goto L88
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 4, 4))) = v320
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v343)))) = int32(18586424)
	v359 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+52))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 4))) = v343
	v361 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+52))
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+52)) = v362
	v364 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+56))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+56)) = v364 + int32(1)
	goto L77
L89:
	;
	goto L76
L90:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+64)) = v391
	v400 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+20))
	v401 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+112))
	v403 = v401 * int32(120)
	v404 = F_alloc_root(m, v400, v403)
	mBase = m.M
	v405 = m.ExcPending
	if v405 != 0 {
		goto L1
	} else {
		goto L95
	}
L91:
	;
	if v391 == int32(0) {
		goto L90
	} else {
		goto L92
	}
L92:
	;
	if v390 == int32(0) {
		goto L90
	} else {
		goto L93
	}
L93:
	;
	base.MemoryFill(m, v391, int32(0), v390)
	goto L90
L94:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+76)) = v404
	v413 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+20))
	v414 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+112))
	v417 = F_alloc_root(m, v413, v414<<(uint(int32(2))%32))
	mBase = m.M
	v418 = m.ExcPending
	if v418 != 0 {
		goto L1
	} else {
		goto L98
	}
L95:
	;
	if v404 == int32(0) {
		goto L94
	} else {
		goto L96
	}
L96:
	;
	if v403 == int32(0) {
		goto L94
	} else {
		goto L97
	}
L97:
	;
	base.MemoryFill(m, v404, int32(0), v403)
	goto L94
L98:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+104)) = v417
	v420 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+20))
	v421 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+112))
	v424 = F_alloc_root(m, v420, v421<<(uint(int32(2))%32))
	mBase = m.M
	v425 = m.ExcPending
	if v425 != 0 {
		goto L1
	} else {
		goto L99
	}
L99:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v111))+108)) = v424
	v443 = int32(0)
	goto L50
L100:
	;
	v448 = int32(0)
	v450 = F__Z12setup_tablesP3THDP23Name_resolution_contextP4ListI10TABLE_LISTEPS4_RS5_bb(m, l1, v21+int32(44), v21+int32(232), v22, v135, v448, v448)
	mBase = m.M
	v451 = m.ExcPending
	if v451 != 0 {
		goto L1
	} else {
		goto L101
	}
L101:
	;
	if v450 != 0 {
		v634 = v179
		goto L3
	} else {
		goto L102
	}
L102:
	;
	v452 = F__ZN13st_select_lex16vers_setup_condsEP3THDP10TABLE_LIST(m, v21, l1, v22)
	mBase = m.M
	v453 = m.ExcPending
	if v453 != 0 {
		goto L1
	} else {
		goto L103
	}
L103:
	;
	if v452 != 0 {
		v634 = v179
		goto L3
	} else {
		goto L104
	}
L104:
	;
	v454 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
	v455 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 4160, 1))))
	goto L105
L105:
	;
	v456 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+20))
	v458 = F_alloc_root(m, v456, int32(960))
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	if v458 == int32(0) {
		v634 = v179
		goto L3
	} else {
		goto L110
	}
L107:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L1
	} else {
		goto L109
	}
L108:
	;
	goto L106
L109:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L110:
	;
	if v455 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v470 = v23 | int64(4)
	goto L113
L112:
	;
	v470 = v23
	goto L113
L113:
	;
	v473 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+20))
	v474 = F__ZN4JOINC2EP3THDR4ListI4ItemEyP13select_result(m, v458, l1, v165, v470|int64(37383395344512), v473)
	mBase = m.M
	v475 = m.ExcPending
	if v475 != 0 {
		goto L1
	} else {
		goto L114
	}
L114:
	;
	v477 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18549640, 0, 8)))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11538]))) = base.I64_rotl(v477, int64(32))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v21))+144)) = v474
	v482 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 4528, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 492, 4))) = int32(3)
	v487 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v21))+104))
	v488 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v21))+396))
	v489 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v21))+400))
	v490 = int32(0)
	v494 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+16))
	v497 = F__ZN4JOIN7prepareEP10TABLE_LISTP4ItemjP8st_orderbS5_S3_S5_P13st_select_lexP18st_select_lex_unit(m, v474, v22, v487, v488, v489, v490, v490, v490, v490, v21, v494+int32(120))
	mBase = m.M
	v498 = m.ExcPending
	if v498 != 0 {
		goto L1
	} else {
		goto L115
	}
L115:
	;
	if v497 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v501 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+57)))
	if v501 != 0 {
		goto L119
	} else {
		goto L120
	}
L117:
	;
	goto L118
L118:
	;
	if v470&int64(4) != int64(0) {
		v634 = v179
		goto L3
	} else {
		goto L148
	}
L119:
	;
	v507 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v22))+1240))
	if v507 != 0 {
		goto L122
	} else {
		goto L123
	}
L120:
	;
	v502 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v21))+264))
	if v502 == int32(0) {
		goto L119
	} else {
		goto L121
	}
L121:
	;
	v505 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+57)) = uint8(v505)
	goto L119
L122:
	;
	v512 = v165
	goto L126
L123:
	;
	goto L124
L124:
	;
	v583 = int32(0)
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 4, 4)))
	if v585 == v583 {
		v634 = v583
		goto L3
	} else {
		goto L143
	}
L125:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1256, 4)))
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 0, 4)))
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 284, 4)))
	v551 = m.T0[v550].(func(*base.Module, int32) int32)(m, v548)
	mBase = m.M
	v552 = m.ExcPending
	if v552 != 0 {
		goto L1
	} else {
		goto L136
	}
L126:
	;
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 4)))
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 4, 4)))
	if v524 == int32(0) {
		goto L125
	} else {
		goto L128
	}
L127:
	;
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 52, 4)))
	v539 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v22))+1268))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = v539
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v18))+16)) = v538
	F_my_error(m, int32(4157), int32(0), v16+int32(-48))
	mBase = m.M
	v547 = m.ExcPending
	if v547 != 0 {
		goto L1
	} else {
		goto L134
	}
L128:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 0, 4)))
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 712, 4)))
	v529 = m.T0[v528].(func(*base.Module, int32) int32)(m, v524)
	mBase = m.M
	v530 = m.ExcPending
	if v530 != 0 {
		goto L1
	} else {
		goto L129
	}
L129:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 152, 4)))
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1276, 4)))
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 152, 4)))
	if v531 != v533 {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1280, 4)))
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 152, 4)))
	if v536 != v531 {
		v512 = v523
		goto L126
	} else {
		goto L133
	}
L131:
	;
	goto L132
L132:
	;
	goto L127
L133:
	;
	goto L132
L134:
	;
	v634 = v179
	goto L3
L135:
	;
	v565 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v22))+148))
	v566 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 522, 1))) = uint8(v566)
	goto L124
L136:
	;
	if v551 != 0 {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1264, 4)))
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 0, 4)))
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 284, 4)))
	v556 = m.T0[v555].(func(*base.Module, int32) int32)(m, v553)
	mBase = m.M
	v557 = m.ExcPending
	if v557 != 0 {
		goto L1
	} else {
		goto L140
	}
L138:
	;
	goto L139
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(8768912)
	F_my_error(m, int32(1487), int32(0), v18)
	mBase = m.M
	v564 = m.ExcPending
	if v564 != 0 {
		goto L1
	} else {
		goto L142
	}
L140:
	;
	if v556 != 0 {
		goto L135
	} else {
		goto L141
	}
L141:
	;
	goto L139
L142:
	;
	v634 = v179
	goto L3
L143:
	;
	v588 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+16))
	v593 = v588 + int32(2668)
	v594 = v584
	v595 = v585
	goto L144
L144:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 0, 4)))
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 4, 4)))
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 0, 4)))
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 844, 4)))
	v610 = m.T0[v609].(func(*base.Module, int32, int32, int32) int32)(m, v607, l1, v595)
	mBase = m.M
	v611 = m.ExcPending
	if v611 != 0 {
		goto L1
	} else {
		goto L146
	}
L145:
	;
	v634 = v583
	goto L3
L146:
	;
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 0, 4)))
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612)), 4, 4)))
	if v613 != 0 {
		v593 = v606
		v594 = v612
		v595 = v613
		goto L144
	} else {
		goto L147
	}
L147:
	;
	goto L145
L148:
	;
	v619 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18549580, 0, 8)))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[11538]))) = base.I64_rotl(v619, int64(32))
	v623 = F__ZN13st_select_lex7cleanupEv(m, v21)
	mBase = m.M
	v624 = m.ExcPending
	if v624 != 0 {
		goto L1
	} else {
		goto L149
	}
L149:
	;
	v634 = v179
	goto L3
}

package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL29ddl_log_execute_entry_no_lockP3THDj(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int64
	_ = v101
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int64
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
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
	var v263 int32
	_ = v263
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v401 int32
	_ = v401
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v446 int32
	_ = v446
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v484 int32
	_ = v484
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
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
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v520 int32
	_ = v520
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v598 int32
	_ = v598
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v611 int32
	_ = v611
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v627 int64
	_ = v627
	var v629 int64
	_ = v629
	var v631 int64
	_ = v631
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v638 int32
	_ = v638
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v652 int32
	_ = v652
	var v663 int32
	_ = v663
	var v666 int32
	_ = v666
	var v669 int32
	_ = v669
	var v674 int32
	_ = v674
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
	var v687 int64
	_ = v687
	var v689 int64
	_ = v689
	var v694 int32
	_ = v694
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v701 int32
	_ = v701
	var v703 int32
	_ = v703
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v713 int32
	_ = v713
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v725 int32
	_ = v725
	var v727 int32
	_ = v727
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v737 int32
	_ = v737
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v755 int32
	_ = v755
	var v760 int32
	_ = v760
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v775 int32
	_ = v775
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v800 int32
	_ = v800
	var v802 int32
	_ = v802
	var v804 int32
	_ = v804
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v816 int32
	_ = v816
	var v819 int32
	_ = v819
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v824 int32
	_ = v824
	var v826 int32
	_ = v826
	var v830 int32
	_ = v830
	var v831 int32
	_ = v831
	var v835 int32
	_ = v835
	var v840 int32
	_ = v840
	var v846 int64
	_ = v846
	var v848 int64
	_ = v848
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v853 int32
	_ = v853
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v869 int32
	_ = v869
	var v870 int32
	_ = v870
	var v874 int32
	_ = v874
	var v879 int32
	_ = v879
	var v884 int32
	_ = v884
	var v886 int32
	_ = v886
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v893 int32
	_ = v893
	var v897 int32
	_ = v897
	var v899 int32
	_ = v899
	var v902 int32
	_ = v902
	var v906 int32
	_ = v906
	var v909 int32
	_ = v909
	var v911 int32
	_ = v911
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v921 int32
	_ = v921
	var v926 int32
	_ = v926
	var v927 int32
	_ = v927
	var v929 int32
	_ = v929
	var v930 int32
	_ = v930
	var v934 int32
	_ = v934
	var v936 int32
	_ = v936
	var v937 int32
	_ = v937
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v949 int32
	_ = v949
	var v951 int32
	_ = v951
	var v952 int32
	_ = v952
	var v953 int32
	_ = v953
	var v955 int32
	_ = v955
	var v959 int32
	_ = v959
	var v960 int32
	_ = v960
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v976 int32
	_ = v976
	var v983 int32
	_ = v983
	var v984 int32
	_ = v984
	var v987 int32
	_ = v987
	var v988 int32
	_ = v988
	var v989 int32
	_ = v989
	var v990 int32
	_ = v990
	var v996 int32
	_ = v996
	var v997 int32
	_ = v997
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
	var v1009 int32
	_ = v1009
	var v1010 int32
	_ = v1010
	var v1014 int32
	_ = v1014
	var v1015 int32
	_ = v1015
	var v1018 int32
	_ = v1018
	var v1019 int32
	_ = v1019
	var v1021 int32
	_ = v1021
	var v1023 int32
	_ = v1023
	var v1024 int32
	_ = v1024
	var v1027 int32
	_ = v1027
	var v1031 int32
	_ = v1031
	var v1033 int32
	_ = v1033
	var v1036 int32
	_ = v1036
	var v1037 int32
	_ = v1037
	var v1038 int32
	_ = v1038
	var v1039 int32
	_ = v1039
	var v1040 int32
	_ = v1040
	var v1042 int32
	_ = v1042
	var v1043 int32
	_ = v1043
	var v1047 int32
	_ = v1047
	var v1048 int32
	_ = v1048
	var v1056 int32
	_ = v1056
	var v1057 int32
	_ = v1057
	var v1060 int32
	_ = v1060
	var v1061 int32
	_ = v1061
	var v1064 int32
	_ = v1064
	var v1071 int32
	_ = v1071
	var v1072 int32
	_ = v1072
	var v1075 int32
	_ = v1075
	var v1076 int32
	_ = v1076
	var v1077 int32
	_ = v1077
	var v1083 int32
	_ = v1083
	var v1084 int32
	_ = v1084
	var v1086 int32
	_ = v1086
	var v1087 int32
	_ = v1087
	var v1088 int32
	_ = v1088
	var v1094 int32
	_ = v1094
	var v1095 int32
	_ = v1095
	var v1099 int32
	_ = v1099
	var v1100 int32
	_ = v1100
	var v1103 int32
	_ = v1103
	var v1104 int32
	_ = v1104
	var v1106 int32
	_ = v1106
	var v1108 int32
	_ = v1108
	var v1109 int32
	_ = v1109
	var v1112 int32
	_ = v1112
	var v1116 int64
	_ = v1116
	var v1120 int32
	_ = v1120
	var v1121 int32
	_ = v1121
	var v1123 int32
	_ = v1123
	var v1124 int32
	_ = v1124
	var v1127 int32
	_ = v1127
	var v1130 int32
	_ = v1130
	var v1131 int32
	_ = v1131
	var v1132 int32
	_ = v1132
	var v1137 int32
	_ = v1137
	var v1138 int32
	_ = v1138
	var v1139 int32
	_ = v1139
	var v1150 int32
	_ = v1150
	var v1151 int32
	_ = v1151
	var v1152 int64
	_ = v1152
	var v1153 int64
	_ = v1153
	var v1155 int64
	_ = v1155
	var v1158 int32
	_ = v1158
	var v1162 int32
	_ = v1162
	var v1164 int32
	_ = v1164
	var v1165 int32
	_ = v1165
	var v1168 int32
	_ = v1168
	var v1169 int32
	_ = v1169
	var v1171 int32
	_ = v1171
	var v1172 int32
	_ = v1172
	var v1175 int32
	_ = v1175
	var v1180 int32
	_ = v1180
	var v1182 int32
	_ = v1182
	var v1183 int32
	_ = v1183
	var v1184 int32
	_ = v1184
	var v1188 int32
	_ = v1188
	var v1189 int32
	_ = v1189
	var v1191 int32
	_ = v1191
	var v1192 int32
	_ = v1192
	var v1193 int32
	_ = v1193
	var v1194 int32
	_ = v1194
	var v1198 int32
	_ = v1198
	var v1199 int32
	_ = v1199
	var v1201 int32
	_ = v1201
	var v1205 int32
	_ = v1205
	var v1206 int64
	_ = v1206
	var v1208 int32
	_ = v1208
	var v1209 int32
	_ = v1209
	var v1213 int32
	_ = v1213
	var v1215 int32
	_ = v1215
	var v1217 int32
	_ = v1217
	var v1219 int32
	_ = v1219
	var v1221 int32
	_ = v1221
	var v1222 int32
	_ = v1222
	var v1225 int32
	_ = v1225
	var v1228 int32
	_ = v1228
	var v1231 int32
	_ = v1231
	var v1236 int32
	_ = v1236
	var v1242 int32
	_ = v1242
	var v1243 int32
	_ = v1243
	var v1245 int32
	_ = v1245
	var v1247 int32
	_ = v1247
	var v1248 int32
	_ = v1248
	var v1249 int64
	_ = v1249
	var v1251 int64
	_ = v1251
	var v1253 int32
	_ = v1253
	var v1259 int32
	_ = v1259
	var v1261 int64
	_ = v1261
	var v1263 int64
	_ = v1263
	var v1271 int32
	_ = v1271
	var v1272 int32
	_ = v1272
	var v1273 int32
	_ = v1273
	var v1274 int32
	_ = v1274
	var v1278 int32
	_ = v1278
	var v1281 int32
	_ = v1281
	var v1284 int32
	_ = v1284
	var v1286 int32
	_ = v1286
	var v1290 int32
	_ = v1290
	var v1292 int32
	_ = v1292
	var v1296 int32
	_ = v1296
	var v1297 int32
	_ = v1297
	var v1299 int32
	_ = v1299
	var v1303 int32
	_ = v1303
	var v1305 int32
	_ = v1305
	var v1308 int32
	_ = v1308
	var v1312 int32
	_ = v1312
	var v1315 int32
	_ = v1315
	var v1317 int32
	_ = v1317
	var v1321 int32
	_ = v1321
	var v1322 int32
	_ = v1322
	var v1327 int32
	_ = v1327
	var v1333 int32
	_ = v1333
	var v1336 int32
	_ = v1336
	var v1337 int32
	_ = v1337
	var v1339 int32
	_ = v1339
	var v1340 int32
	_ = v1340
	var v1341 int32
	_ = v1341
	var v1343 int32
	_ = v1343
	var v1344 int32
	_ = v1344
	var v1345 int32
	_ = v1345
	var v1346 int32
	_ = v1346
	var v1348 int32
	_ = v1348
	var v1350 int32
	_ = v1350
	var v1351 int32
	_ = v1351
	var v1360 int32
	_ = v1360
	var v1361 int32
	_ = v1361
	var v1363 int32
	_ = v1363
	var v1364 int32
	_ = v1364
	var v1365 int32
	_ = v1365
	var v1366 int32
	_ = v1366
	var v1370 int32
	_ = v1370
	var v1371 int32
	_ = v1371
	var v1373 int32
	_ = v1373
	var v1377 int32
	_ = v1377
	var v1378 int32
	_ = v1378
	var v1379 int32
	_ = v1379
	var v1383 int32
	_ = v1383
	var v1385 int32
	_ = v1385
	var v1387 int32
	_ = v1387
	var v1389 int32
	_ = v1389
	var v1391 int32
	_ = v1391
	var v1392 int32
	_ = v1392
	var v1394 int32
	_ = v1394
	var v1396 int32
	_ = v1396
	var v1399 int32
	_ = v1399
	var v1404 int32
	_ = v1404
	var v1410 int32
	_ = v1410
	var v1411 int32
	_ = v1411
	var v1413 int32
	_ = v1413
	var v1415 int32
	_ = v1415
	var v1416 int32
	_ = v1416
	var v1417 int64
	_ = v1417
	var v1419 int64
	_ = v1419
	var v1421 int32
	_ = v1421
	var v1422 int32
	_ = v1422
	var v1427 int32
	_ = v1427
	var v1428 int32
	_ = v1428
	var v1433 int32
	_ = v1433
	var v1434 int32
	_ = v1434
	var v1435 int32
	_ = v1435
	var v1440 int32
	_ = v1440
	var v1445 int32
	_ = v1445
	var v1447 int32
	_ = v1447
	var v1451 int32
	_ = v1451
	var v1452 int32
	_ = v1452
	var v1454 int32
	_ = v1454
	var v1458 int32
	_ = v1458
	var v1460 int32
	_ = v1460
	var v1463 int32
	_ = v1463
	var v1467 int32
	_ = v1467
	var v1470 int32
	_ = v1470
	var v1472 int32
	_ = v1472
	var v1476 int32
	_ = v1476
	var v1477 int32
	_ = v1477
	var v1482 int32
	_ = v1482
	var v1487 int32
	_ = v1487
	var v1488 int32
	_ = v1488
	var v1489 int32
	_ = v1489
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
	var v1504 int32
	_ = v1504
	var v1505 int32
	_ = v1505
	var v1511 int32
	_ = v1511
	var v1512 int32
	_ = v1512
	var v1514 int32
	_ = v1514
	var v1515 int32
	_ = v1515
	var v1516 int32
	_ = v1516
	var v1517 int32
	_ = v1517
	var v1521 int32
	_ = v1521
	var v1522 int32
	_ = v1522
	var v1524 int32
	_ = v1524
	var v1528 int32
	_ = v1528
	var v1529 int32
	_ = v1529
	var v1530 int32
	_ = v1530
	var v1534 int32
	_ = v1534
	var v1536 int32
	_ = v1536
	var v1538 int32
	_ = v1538
	var v1540 int32
	_ = v1540
	var v1542 int32
	_ = v1542
	var v1543 int32
	_ = v1543
	var v1545 int32
	_ = v1545
	var v1547 int32
	_ = v1547
	var v1550 int32
	_ = v1550
	var v1555 int32
	_ = v1555
	var v1561 int32
	_ = v1561
	var v1562 int32
	_ = v1562
	var v1564 int32
	_ = v1564
	var v1566 int32
	_ = v1566
	var v1567 int32
	_ = v1567
	var v1568 int32
	_ = v1568
	var v1570 int32
	_ = v1570
	var v1573 int32
	_ = v1573
	var v1576 int32
	_ = v1576
	var v1577 int32
	_ = v1577
	var v1578 int32
	_ = v1578
	var v1583 int32
	_ = v1583
	var v1584 int32
	_ = v1584
	var v1585 int32
	_ = v1585
	var v1587 int32
	_ = v1587
	var v1588 int32
	_ = v1588
	var v1593 int32
	_ = v1593
	var v1594 int32
	_ = v1594
	var v1595 int32
	_ = v1595
	var v1600 int32
	_ = v1600
	var v1601 int32
	_ = v1601
	var v1602 int32
	_ = v1602
	var v1607 int32
	_ = v1607
	var v1608 int32
	_ = v1608
	var v1609 int32
	_ = v1609
	var v1612 int32
	_ = v1612
	var v1619 int32
	_ = v1619
	var v1621 int32
	_ = v1621
	var v1626 int32
	_ = v1626
	var v1627 int32
	_ = v1627
	var v1633 int32
	_ = v1633
	var v1634 int32
	_ = v1634
	var v1636 int32
	_ = v1636
	var v1639 int32
	_ = v1639
	var v1644 int32
	_ = v1644
	var v1650 int32
	_ = v1650
	var v1651 int32
	_ = v1651
	var v1653 int32
	_ = v1653
	var v1655 int32
	_ = v1655
	var v1656 int32
	_ = v1656
	var v1657 int32
	_ = v1657
	var v1658 int64
	_ = v1658
	var v1662 int32
	_ = v1662
	var v1667 int32
	_ = v1667
	var v1672 int32
	_ = v1672
	var v1673 int32
	_ = v1673
	var v1674 int32
	_ = v1674
	var v1678 int32
	_ = v1678
	var v1679 int32
	_ = v1679
	var v1680 int32
	_ = v1680
	var v1683 int32
	_ = v1683
	var v1688 int32
	_ = v1688
	var v1694 int32
	_ = v1694
	var v1695 int32
	_ = v1695
	var v1697 int32
	_ = v1697
	var v1699 int32
	_ = v1699
	var v1700 int32
	_ = v1700
	var v1701 int32
	_ = v1701
	var v1705 int32
	_ = v1705
	var v1706 int32
	_ = v1706
	var v1708 int32
	_ = v1708
	var v1709 int32
	_ = v1709
	var v1711 int32
	_ = v1711
	var v1713 int32
	_ = v1713
	var v1718 int32
	_ = v1718
	var v1719 int32
	_ = v1719
	var v1721 int32
	_ = v1721
	var v1723 int32
	_ = v1723
	var v1729 int32
	_ = v1729
	var v1730 int32
	_ = v1730
	var v1732 int32
	_ = v1732
	var v1734 int32
	_ = v1734
	var v1739 int32
	_ = v1739
	var v1740 int32
	_ = v1740
	var v1744 int32
	_ = v1744
	var v1746 int32
	_ = v1746
	var v1751 int32
	_ = v1751
	var v1752 int32
	_ = v1752
	var v1754 int32
	_ = v1754
	var v1756 int32
	_ = v1756
	var v1761 int32
	_ = v1761
	var v1762 int32
	_ = v1762
	var v1767 int32
	_ = v1767
	var v1768 int32
	_ = v1768
	var v1770 int32
	_ = v1770
	var v1772 int32
	_ = v1772
	var v1777 int32
	_ = v1777
	var v1778 int32
	_ = v1778
	var v1779 int32
	_ = v1779
	var v1782 int32
	_ = v1782
	var v1787 int32
	_ = v1787
	var v1793 int32
	_ = v1793
	var v1794 int32
	_ = v1794
	var v1796 int32
	_ = v1796
	var v1798 int32
	_ = v1798
	var v1799 int32
	_ = v1799
	var v1801 int32
	_ = v1801
	var v1807 int32
	_ = v1807
	var v1808 int32
	_ = v1808
	var v1810 int32
	_ = v1810
	var v1812 int32
	_ = v1812
	var v1820 int32
	_ = v1820
	var v1821 int32
	_ = v1821
	var v1827 int32
	_ = v1827
	var v1832 int32
	_ = v1832
	var v1833 int32
	_ = v1833
	var v1835 int32
	_ = v1835
	var v1836 int32
	_ = v1836
	var v1837 int32
	_ = v1837
	var v1845 int32
	_ = v1845
	var v1846 int32
	_ = v1846
	var v1852 int32
	_ = v1852
	var v1853 int32
	_ = v1853
	var v1858 int32
	_ = v1858
	var v1859 int32
	_ = v1859
	var v1860 int32
	_ = v1860
	var v1863 int32
	_ = v1863
	var v1868 int32
	_ = v1868
	var v1874 int32
	_ = v1874
	var v1875 int32
	_ = v1875
	var v1877 int32
	_ = v1877
	var v1879 int32
	_ = v1879
	var v1880 int32
	_ = v1880
	var v1885 int32
	_ = v1885
	var v1886 int32
	_ = v1886
	var v1890 int32
	_ = v1890
	var v1891 int32
	_ = v1891
	var v1896 int32
	_ = v1896
	var v1897 int32
	_ = v1897
	var v1901 int32
	_ = v1901
	var v1902 int32
	_ = v1902
	var v1903 int32
	_ = v1903
	var v1906 int32
	_ = v1906
	var v1911 int32
	_ = v1911
	var v1917 int32
	_ = v1917
	var v1918 int32
	_ = v1918
	var v1920 int32
	_ = v1920
	var v1922 int32
	_ = v1922
	var v1923 int32
	_ = v1923
	var v1924 int32
	_ = v1924
	var v1925 int64
	_ = v1925
	var v1927 int64
	_ = v1927
	var v1930 int32
	_ = v1930
	var v1931 int32
	_ = v1931
	var v1934 int32
	_ = v1934
	var v1941 int32
	_ = v1941
	var v1944 int32
	_ = v1944
	var v1945 int32
	_ = v1945
	var v1947 int32
	_ = v1947
	var v1954 int32
	_ = v1954
	var v1958 int32
	_ = v1958
	var v1959 int32
	_ = v1959
	var v1962 int32
	_ = v1962
	var v1963 int32
	_ = v1963
	var v1964 int64
	_ = v1964
	var v1965 int32
	_ = v1965
	var v1967 int32
	_ = v1967
	var v1968 int32
	_ = v1968
	var v1971 int32
	_ = v1971
	var v1972 int32
	_ = v1972
	var v1974 int32
	_ = v1974
	var v1982 int32
	_ = v1982
	var v1991 int32
	_ = v1991
	var v1994 int32
	_ = v1994
	var v1995 int32
	_ = v1995
	var v1999 int32
	_ = v1999
	var v2000 int32
	_ = v2000
	var v2003 int32
	_ = v2003
	var v2004 int32
	_ = v2004
	var v2008 int32
	_ = v2008
	var v2009 int32
	_ = v2009
	var v2012 int32
	_ = v2012
	var v2013 int32
	_ = v2013
	var v2023 int32
	_ = v2023
	var v2027 int32
	_ = v2027
	var v2028 int32
	_ = v2028
	var v2032 int32
	_ = v2032
	var v2035 int32
	_ = v2035
	var v2042 int32
	_ = v2042
	var v2050 int64
	_ = v2050
	var v2051 int32
	_ = v2051
	var v2052 int32
	_ = v2052
	var v2056 int32
	_ = v2056
	var v2058 int32
	_ = v2058
	var v2061 int32
	_ = v2061
	var v2065 int32
	_ = v2065
	var v2066 int32
	_ = v2066
	var v2067 int32
	_ = v2067
	var v2084 int32
	_ = v2084
	var v2085 int32
	_ = v2085
	var v2091 int32
	_ = v2091
	var v2093 int32
	_ = v2093
	var v2096 int32
	_ = v2096
	var v2101 int32
	_ = v2101
	var v2102 int32
	_ = v2102
	var v2103 int32
	_ = v2103
	var v2108 int32
	_ = v2108
	var v2110 int32
	_ = v2110
	var v2112 int32
	_ = v2112
	var v2115 int32
	_ = v2115
	var v2122 int32
	_ = v2122
	var v2123 int32
	_ = v2123
	var v2127 int32
	_ = v2127
	var v2134 int64
	_ = v2134
	var v2144 int32
	_ = v2144
	var v2148 int32
	_ = v2148
	var v2149 int32
	_ = v2149
	var v2152 int32
	_ = v2152
	var v2153 int32
	_ = v2153
	var v2157 int32
	_ = v2157
	var v2158 int32
	_ = v2158
	var v2161 int32
	_ = v2161
	var v2162 int32
	_ = v2162
	var v2164 int32
	_ = v2164
	var v2165 int32
	_ = v2165
	var v2166 int32
	_ = v2166
	var v2169 int32
	_ = v2169
	var v2170 int32
	_ = v2170
	var v2172 int32
	_ = v2172
	var v2176 int32
	_ = v2176
	var v2177 int32
	_ = v2177
	var v2178 int32
	_ = v2178
	var v2182 int32
	_ = v2182
	var v2196 int32
	_ = v2196
	var v2200 int32
	_ = v2200
	var v2201 int32
	_ = v2201
	var v2204 int32
	_ = v2204
	var v2205 int32
	_ = v2205
	var v2208 int32
	_ = v2208
	var v2214 int32
	_ = v2214
	var v2215 int32
	_ = v2215
	var v2218 int32
	_ = v2218
	var v2219 int32
	_ = v2219
	var v2222 int32
	_ = v2222
	var v2223 int32
	_ = v2223
	var v2224 int32
	_ = v2224
	var v2230 int32
	_ = v2230
	var v2234 int32
	_ = v2234
	var v2235 int32
	_ = v2235
	var v2244 int32
	_ = v2244
	var v2251 int32
	_ = v2251
	var v2254 int32
	_ = v2254
	var v2259 int32
	_ = v2259
	var v2265 int32
	_ = v2265
	var v2266 int32
	_ = v2266
	var v2268 int32
	_ = v2268
	var v2270 int32
	_ = v2270
	var v2271 int32
	_ = v2271
	var v2286 int32
	_ = v2286
	var v2289 int32
	_ = v2289
	var v2300 int64
	_ = v2300
	var v2302 int64
	_ = v2302
	var v2304 int32
	_ = v2304
	var v2306 int32
	_ = v2306
	var v2314 int64
	_ = v2314
	var v2318 int64
	_ = v2318
	var v2322 int64
	_ = v2322
	var v2326 int32
	_ = v2326
	var v2327 int32
	_ = v2327
	var v2329 int32
	_ = v2329
	var v2331 int32
	_ = v2331
	var v2334 int32
	_ = v2334
	var v2336 int32
	_ = v2336
	var v2342 int32
	_ = v2342
	var v2343 int32
	_ = v2343
	var v2345 int32
	_ = v2345
	var v2356 int32
	_ = v2356
	var v2362 int32
	_ = v2362
	var v2372 int32
	_ = v2372
	var v2376 int32
	_ = v2376
	var v2380 int64
	_ = v2380
	var v2383 int32
	_ = v2383
	var v2384 int32
	_ = v2384
	var v2385 int32
	_ = v2385
	var v2387 int64
	_ = v2387
	var v2392 int32
	_ = v2392
	var v2395 int64
	_ = v2395
	var v2398 int32
	_ = v2398
	var v2399 int32
	_ = v2399
	var v2401 int32
	_ = v2401
	var v2405 int32
	_ = v2405
	var v2406 int32
	_ = v2406
	var v2410 int32
	_ = v2410
	var v2416 int32
	_ = v2416
	var v2417 int32
	_ = v2417
	var v2421 int32
	_ = v2421
	var v2423 int32
	_ = v2423
	var v2424 int32
	_ = v2424
	var v2425 int32
	_ = v2425
	var v2429 int32
	_ = v2429
	var v2430 int64
	_ = v2430
	var v2432 int64
	_ = v2432
	var v2434 int32
	_ = v2434
	var v2435 int32
	_ = v2435
	var v2439 int32
	_ = v2439
	var v2441 int32
	_ = v2441
	var v2443 int32
	_ = v2443
	var v2445 int32
	_ = v2445
	var v2447 int32
	_ = v2447
	var v2448 int32
	_ = v2448
	var v2453 int32
	_ = v2453
	var v2460 int32
	_ = v2460
	var v2463 int32
	_ = v2463
	var v2468 int32
	_ = v2468
	var v2474 int32
	_ = v2474
	var v2475 int32
	_ = v2475
	var v2477 int32
	_ = v2477
	var v2479 int32
	_ = v2479
	var v2480 int32
	_ = v2480
	var v2481 int32
	_ = v2481
	var v2482 int32
	_ = v2482
	var v2483 int32
	_ = v2483
	var v2486 int32
	_ = v2486
	var v2492 int32
	_ = v2492
	var v2493 int32
	_ = v2493
	var v2498 int32
	_ = v2498
	var v2500 int32
	_ = v2500
	var v2502 int32
	_ = v2502
	var v2503 int32
	_ = v2503
	var v2504 int32
	_ = v2504
	var v2505 int32
	_ = v2505
	var v2508 int32
	_ = v2508
	var v2510 int32
	_ = v2510
	var v2515 int32
	_ = v2515
	var v2517 int32
	_ = v2517
	var v2518 int32
	_ = v2518
	var v2523 int32
	_ = v2523
	var v2528 int32
	_ = v2528
	var v2529 int32
	_ = v2529
	var v2535 int32
	_ = v2535
	var v2536 int32
	_ = v2536
	var v2541 int32
	_ = v2541
	var v2543 int32
	_ = v2543
	var v2545 int32
	_ = v2545
	var v2546 int32
	_ = v2546
	var v2547 int32
	_ = v2547
	var v2548 int32
	_ = v2548
	var v2551 int32
	_ = v2551
	var v2553 int32
	_ = v2553
	var v2558 int32
	_ = v2558
	var v2560 int32
	_ = v2560
	var v2561 int32
	_ = v2561
	var v2566 int32
	_ = v2566
	var v2571 int32
	_ = v2571
	var v2572 int32
	_ = v2572
	var v2580 int32
	_ = v2580
	var v2590 int32
	_ = v2590
	var v2591 int32
	_ = v2591
	var v2593 int32
	_ = v2593
	var v2594 int32
	_ = v2594
	var v2596 int32
	_ = v2596
	var v2598 int32
	_ = v2598
	var v2600 int32
	_ = v2600
	var v2602 int32
	_ = v2602
	var v2606 int32
	_ = v2606
	var v2607 int32
	_ = v2607
	var v2610 int32
	_ = v2610
	var v2616 int32
	_ = v2616
	var v2617 int32
	_ = v2617
	var v2618 int32
	_ = v2618
	var v2619 int32
	_ = v2619
	var v2623 int32
	_ = v2623
	var v2624 int32
	_ = v2624
	var v2626 int32
	_ = v2626
	var v2632 int32
	_ = v2632
	var v2639 int32
	_ = v2639
	var v2640 int32
	_ = v2640
	var v2641 int32
	_ = v2641
	var v2644 int32
	_ = v2644
	var v2645 int32
	_ = v2645
	var v2646 int32
	_ = v2646
	var v2649 int32
	_ = v2649
	var v2678 int32
	_ = v2678
	var v2679 int32
	_ = v2679
	var v2681 int32
	_ = v2681
	var v2695 int32
	_ = v2695
	var v2698 int32
	_ = v2698
	var v2699 int32
	_ = v2699
	var v2714 int32
	_ = v2714
	var v2715 int32
	_ = v2715
	var v2716 int32
	_ = v2716
	var v2719 int32
	_ = v2719
	var v2721 int32
	_ = v2721
	var v2722 int32
	_ = v2722
	var v2724 int32
	_ = v2724
	var v2725 int32
	_ = v2725
	var v2728 int32
	_ = v2728
	var v2729 int32
	_ = v2729
	var v2733 int32
	_ = v2733
	var v2736 int32
	_ = v2736
	var v2742 int32
	_ = v2742
	var v2763 int32
	_ = v2763
	v26 = m.G0
	v28 = v26 - int32(2096)
	m.G0 = v28
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414812, 0, 4)))
	F__Z14init_sql_allocjP11st_mem_rootjjm(m, v31, v28+int32(284), int32(4096), int32(0), int32(65536))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16842692, 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16842688, 0, 4)))
	v46 = v28 + int32(328)
	v48 = v28 + int32(352)
	v52 = v28 + int32(376)
	v54 = v28 + int32(344)
	v56 = v28 + int32(448)
	v58 = l1
	goto L4
L3:
	;
	F_free_root(m, v28+int32(284), int32(0))
	mBase = m.M
	v2763 = m.ExcPending
	if v2763 != 0 {
		goto L1
	} else {
		goto L674
	}
L4:
	;
	v84 = F__ZL18read_ddl_log_entryjP16st_ddl_log_entry(m, v58, v28+int32(320))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L1
	} else {
		goto L6
	}
L5:
	;
	v2715 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+456))
	v2716 = m.G1
	v2719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2716+int32(368))), 0, 4)))
	goto L667
L6:
	;
	if v84 != 0 {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	v86 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8))) = v86
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 5, 8))) = v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 440, 4))) = int32(16839852)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 444, 4))) = int32(0)
	v94 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+428))
	if v94 == int32(3) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L5
L9:
	;
	v2714 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+416))
	if v2714 != 0 {
		v58 = v2714
		goto L4
	} else {
		goto L666
	}
L10:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v28))+436)))
	if v97 == int32(255) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v100 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+420))
	v101 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+336))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1520, 8))) = v101
	v104 = v28 + int32(440)
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	if v106 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v109 = int32(0)
	v110 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+336))
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27401568, 0, 1))))
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))))
	if v115 == v109 {
		v138 = v114
		v139 = v115
		goto L19
	} else {
		goto L20
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4))) = v106
	goto L15
L14:
	;
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[437]))) = v104
	goto L12
L16:
	;
	v2695 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+452))
	if int32(0) < v2695 {
		goto L8
	} else {
		goto L664
	}
L17:
	;
	v191 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+432))
	switch v191 - int32(1) {
	case 0, 2:
		goto L61
	case 1:
		goto L60
	case 3:
		goto L59
	case 4:
		goto L58
	case 5:
		goto L57
	case 6:
		goto L56
	case 7:
		goto L55
	case 8:
		goto L54
	case 9:
		goto L53
	case 10:
		goto L52
	case 11:
		goto L51
	case 12:
		goto L50
	case 13:
		goto L49
	case 14:
		goto L48
	case 15:
		goto L47
	case 16:
		goto L46
	default:
		goto L45
	}
L18:
	;
	if v140 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L19:
	;
	v140 = v139 - v138
	goto L18
L20:
	;
	if v114 != v115 {
		v138 = v114
		v139 = v115
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v123 = v110 + int32(1)
	v124 = int32(27401569)
	goto L22
L22:
	;
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))))
	if v128 == int32(0) {
		v138 = v127
		v139 = v128
		goto L19
	} else {
		goto L24
	}
L23:
	;
	v138 = v127
	v139 = v128
	goto L19
L24:
	;
	v131 = int32(1)
	if v127 == v128 {
		v123 = v123 + v131
		v124 = v124 + v131
		goto L22
	} else {
		goto L25
	}
L25:
	;
	goto L23
L26:
	;
	v189 = v109
	v190 = int32(0)
	goto L17
L27:
	;
	goto L28
L28:
	;
	v144 = int32(0)
	v145 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+340))
	if v145 == v144 {
		v189 = v109
		v190 = v144
		goto L17
	} else {
		goto L29
	}
L29:
	;
	v151 = F__Z19plugin_lock_by_nameP3THDPK25st_mysql_const_lex_stringi(m, l0, v28+int32(1520), int32(1))
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L1
	} else {
		goto L30
	}
L30:
	;
	if v151 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v155 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+1520))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+256)) = v155
	F_my_error(m, int32(1286), int32(64), v28+int32(256))
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L1
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+int32(36))), 0, 4)))
	if v165 != 0 {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	goto L16
L35:
	;
	v179 = m.T0[v166].(func(*base.Module, int32, int32, int32) int32)(m, v165, int32(0), v28+int32(284))
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L1
	} else {
		goto L41
	}
L36:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 104, 4)))
	if v166 != 0 {
		goto L35
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v168 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+1520))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+272)) = v168
	F_my_error(m, int32(4182), int32(64), v28+int32(272))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L1
	} else {
		goto L40
	}
L39:
	;
	goto L38
L40:
	;
	goto L16
L41:
	;
	if v179 == int32(0) {
		goto L16
	} else {
		goto L42
	}
L42:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 700, 4)))
	v185 = m.T0[v184].(func(*base.Module, int32) int64)(m, v179)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L1
	} else {
		goto L43
	}
L43:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 16, 8))) = v185
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 112, 4)))
	v189 = v188
	v190 = v179
	goto L17
L44:
	;
	v2678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4)))
	v2679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2678)), 16, 4)))
	m.T0[v2679].(func(*base.Module, int32))(m, v190)
	mBase = m.M
	v2681 = m.ExcPending
	if v2681 != 0 {
		goto L1
	} else {
		goto L663
	}
L45:
	;
	if v190 == int32(0) {
		goto L16
	} else {
		goto L662
	}
L46:
	;
	v2594 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v28))+424)))
	if v2594 != 0 {
		goto L642
	} else {
		goto L643
	}
L47:
	;
	v1924 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v28))+424)))
	v1925 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+344))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1536, 8))) = v1925
	v1927 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+320))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2088, 8))) = v1927
	v1930 = F__Z19plugin_lock_by_nameP3THDPK25st_mysql_const_lex_stringi(m, l0, v28+int32(360), int32(1))
	mBase = m.M
	v1931 = m.ExcPending
	if v1931 != 0 {
		goto L1
	} else {
		goto L483
	}
L48:
	;
	v1701 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+368))
	v1705 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+344))
	v1706 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+320))
	v1708 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v28+int32(992), int32(511), v1705, v1706, v42, int32(0))
	mBase = m.M
	v1709 = m.ExcPending
	if v1709 != 0 {
		goto L1
	} else {
		goto L439
	}
L49:
	;
	v1657 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+368))
	v1658 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+408))
	if v1658 != int64(0) {
		goto L429
	} else {
		goto L430
	}
L50:
	;
	v1568 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+372))
	v1570 = v1568 + int32(1)
	if v1570 != 0 {
		goto L408
	} else {
		goto L409
	}
L51:
	;
	v1417 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+344))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1536, 8))) = v1417
	v1419 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+320))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2088, 8))) = v1419
	v1421 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+368))
	v1422 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v28))+424)))
	if v1422 != 0 {
		goto L374
	} else {
		goto L375
	}
L52:
	;
	v1249 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+344))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2088, 8))) = v1249
	v1251 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+368))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+2080)) = v1251
	v1253 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v28))+436)))
	switch v1253 {
	case 0:
		goto L341
	case 1:
		goto L340
	default:
		goto L45
	}
L53:
	;
	v1116 = *(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+100))
	v1120 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+344))
	v1121 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+320))
	v1123 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v28+int32(992), int32(511), v1120, v1121, v42, int32(0))
	mBase = m.M
	v1124 = m.ExcPending
	if v1124 != 0 {
		goto L1
	} else {
		goto L313
	}
L54:
	;
	v1033 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v28))+436)))
	if v1033 == int32(0) {
		goto L287
	} else {
		goto L288
	}
L55:
	;
	v846 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+344))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1536, 8))) = v846
	v848 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+320))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2088, 8))) = v848
	v851 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v28))+436)))
	switch v851 {
	case 0:
		goto L232
	case 1:
		goto L231
	case 2:
		v955 = base.I32_wrap_i64(v846)
		goto L230
	case 3:
		goto L229
	default:
		goto L45
	}
L56:
	;
	v773 = int32(27500608)
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500608, 0, 4))) = v775
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500616, 0, 4))) = int32(0)
	v783 = F__ZN6String6appendEPKcm(m, v773, int32(8927121), int32(21))
	mBase = m.M
	v784 = m.ExcPending
	if v784 != 0 {
		goto L1
	} else {
		goto L213
	}
L57:
	;
	v687 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+328))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1536, 8))) = v687
	v689 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+320))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2088, 8))) = v689
	v694 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+344))
	v698 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v28+int32(992), int32(511), v694, base.I32_wrap_i64(v689), int32(27401568), int32(0))
	mBase = m.M
	v699 = m.ExcPending
	if v699 != 0 {
		goto L1
	} else {
		goto L195
	}
L58:
	;
	v579 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v28))+436)))
	switch v579 {
	case 0:
		goto L176
	case 1:
		goto L175
	case 2:
		goto L174
	default:
		goto L45
	}
L59:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500948, 0, 4)))
	v506 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v28))+436)))
	switch v506 {
	case 0:
		goto L160
	case 1:
		goto L161
	case 2:
		goto L162
	default:
		goto L45
	}
L60:
	;
	if v140 == int32(0) {
		goto L111
	} else {
		goto L112
	}
L61:
	;
	v194 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v28))+436)))
	if v194 != 0 {
		goto L60
	} else {
		goto L62
	}
L62:
	;
	if v140 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v314 = F__ZL31ddl_log_increment_phase_no_lockj(m, v100)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L1
	} else {
		goto L106
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+96)) = int32(27401568)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+100)) = int32(0)
	v202 = v28 + int32(992)
	v203 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+320))
	v208 = m.G0
	v210 = v208 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 12, 4))) = v28 + int32(96)
	if v203 != 0 {
		goto L68
	} else {
		goto L69
	}
L65:
	;
	goto L66
L66:
	;
	v283 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+320))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 116, 4)))
	v285 = m.T0[v284].(func(*base.Module, int32, int32) int32)(m, v189, v283)
	mBase = m.M
	v286 = m.ExcPending
	if v286 != 0 {
		goto L1
	} else {
		goto L90
	}
L67:
	;
	v238 = F_my_delete(m, v28+int32(992), int32(48))
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L1
	} else {
		goto L77
	}
L68:
	;
	v212 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v210))+12))
	v213 = v202
	v214 = v203
	v215 = v212
	goto L71
L69:
	;
	v228 = v202
	goto L70
L70:
	;
	v233 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))) = uint8(v233)
	goto L67
L71:
	;
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 1))) = uint8(v218)
	if v218 != 0 {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	v228 = v213
	goto L70
L73:
	;
	v220 = int32(1)
	v213 = v213 + v220
	v214 = v214 + v220
	goto L71
L74:
	;
	goto L75
L75:
	;
	v225 = v215 + int32(4)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v210))+12)) = v225
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 4)))
	if v227 != 0 {
		v214 = v227
		v215 = v225
		goto L71
	} else {
		goto L76
	}
L76:
	;
	goto L72
L77:
	;
	if v238 != 0 {
		goto L45
	} else {
		goto L78
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+80)) = int32(8536183)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+84)) = int32(0)
	v245 = v28 + int32(992)
	v246 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+320))
	v251 = m.G0
	v253 = v251 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 12, 4))) = v28 + int32(80)
	if v246 != 0 {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	v281 = F_my_delete(m, v28+int32(992), int32(0))
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L1
	} else {
		goto L89
	}
L80:
	;
	v255 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v253))+12))
	v256 = v245
	v257 = v246
	v258 = v255
	goto L83
L81:
	;
	v271 = v245
	goto L82
L82:
	;
	v276 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 1))) = uint8(v276)
	goto L79
L83:
	;
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))) = uint8(v261)
	if v261 != 0 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	v271 = v256
	goto L82
L85:
	;
	v263 = int32(1)
	v256 = v256 + v263
	v257 = v257 + v263
	goto L83
L86:
	;
	goto L87
L87:
	;
	v268 = v258 + int32(4)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v253))+12)) = v268
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4)))
	if v270 != 0 {
		v257 = v270
		v258 = v268
		goto L83
	} else {
		goto L88
	}
L88:
	;
	goto L84
L89:
	;
	goto L63
L90:
	;
	if v285 == int32(0) {
		goto L63
	} else {
		goto L91
	}
L91:
	;
	v290 = int32(1)
	if v285 <= int32(1145) {
		goto L96
	} else {
		goto L97
	}
L92:
	;
	if v310 == int32(0) {
		goto L45
	} else {
		goto L105
	}
L93:
	;
	goto L92
L94:
	;
	v310 = int32(0)
	goto L93
L95:
	;
	if v285 != int32(6) {
		goto L94
	} else {
		goto L103
	}
L96:
	;
	switch v285 - int32(29) {
	case 0, 15:
		v310 = v290
		goto L93
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto L94
	default:
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	if v285 == int32(1146) {
		v310 = v290
		goto L93
	} else {
		goto L100
	}
L99:
	;
	switch v285 - int32(138) {
	case 0, 17:
		v310 = v290
		goto L93
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto L94
	default:
		goto L95
	}
L100:
	;
	if v285 == int32(1347) {
		v310 = v290
		goto L93
	} else {
		goto L101
	}
L101:
	;
	if v285 != int32(1932) {
		goto L94
	} else {
		goto L102
	}
L102:
	;
	v310 = v290
	goto L93
L103:
	;
	v305 = F__my_thread_var(m)
	mBase = m.M
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4)))
	if v306 == int32(44) {
		v310 = v290
		goto L93
	} else {
		goto L104
	}
L104:
	;
	goto L94
L105:
	;
	goto L63
L106:
	;
	if v314 != 0 {
		goto L45
	} else {
		goto L107
	}
L107:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v319 = F_my_sync(m, v317, int32(16))
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L1
	} else {
		goto L108
	}
L108:
	;
	v321 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+432))
	if v321 == int32(1) {
		goto L45
	} else {
		goto L109
	}
L109:
	;
	goto L60
L110:
	;
	v497 = F__ZL31ddl_log_increment_phase_no_lockj(m, v100)
	mBase = m.M
	v498 = m.ExcPending
	if v498 != 0 {
		goto L1
	} else {
		goto L157
	}
L111:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+64)) = int32(27401568)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+68)) = int32(0)
	v332 = v28 + int32(992)
	v333 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+320))
	v338 = m.G0
	v340 = v338 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 12, 4))) = v28 - int32(-64)
	if v333 != 0 {
		goto L115
	} else {
		goto L116
	}
L112:
	;
	goto L113
L113:
	;
	v493 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+328))
	v494 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+320))
	v495 = F__ZN7handler15ha_rename_tableEPKcS1_(m, v190, v493, v494)
	mBase = m.M
	v496 = m.ExcPending
	if v496 != 0 {
		goto L1
	} else {
		goto L156
	}
L114:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+48)) = int32(27401568)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+52)) = int32(0)
	v370 = v28 + int32(464)
	v371 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+328))
	v376 = m.G0
	v378 = v376 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 12, 4))) = v28 + int32(48)
	if v371 != 0 {
		goto L125
	} else {
		goto L126
	}
L115:
	;
	v342 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v340))+12))
	v343 = v332
	v344 = v333
	v345 = v342
	goto L118
L116:
	;
	v358 = v332
	goto L117
L117:
	;
	v363 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 1))) = uint8(v363)
	goto L114
L118:
	;
	v348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 1))) = uint8(v348)
	if v348 != 0 {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	v358 = v343
	goto L117
L120:
	;
	v350 = int32(1)
	v343 = v343 + v350
	v344 = v344 + v350
	goto L118
L121:
	;
	goto L122
L122:
	;
	v355 = v345 + int32(4)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v340))+12)) = v355
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 4)))
	if v357 != 0 {
		v344 = v357
		v345 = v355
		goto L118
	} else {
		goto L123
	}
L123:
	;
	goto L119
L124:
	;
	v408 = F_my_rename(m, v28+int32(464), v28+int32(992), int32(16))
	mBase = m.M
	v409 = m.ExcPending
	if v409 != 0 {
		goto L1
	} else {
		goto L134
	}
L125:
	;
	v380 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v378))+12))
	v381 = v370
	v382 = v371
	v383 = v380
	goto L128
L126:
	;
	v396 = v370
	goto L127
L127:
	;
	v401 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 1))) = uint8(v401)
	goto L124
L128:
	;
	v386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 1))) = uint8(v386)
	if v386 != 0 {
		goto L130
	} else {
		goto L131
	}
L129:
	;
	v396 = v381
	goto L127
L130:
	;
	v388 = int32(1)
	v381 = v381 + v388
	v382 = v382 + v388
	goto L128
L131:
	;
	goto L132
L132:
	;
	v393 = v383 + int32(4)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v378))+12)) = v393
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 4)))
	if v395 != 0 {
		v382 = v395
		v383 = v393
		goto L128
	} else {
		goto L133
	}
L133:
	;
	goto L129
L134:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+32)) = int32(8536183)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+36)) = int32(0)
	v415 = v28 + int32(992)
	v416 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+320))
	v421 = m.G0
	v423 = v421 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 12, 4))) = v28 + int32(32)
	if v416 != 0 {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+16)) = int32(8536183)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+20)) = int32(0)
	v453 = v28 + int32(464)
	v454 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+328))
	v455 = int32(16)
	v459 = m.G0
	v461 = v459 - v455
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 12, 4))) = v28 + v455
	if v454 != 0 {
		goto L146
	} else {
		goto L147
	}
L136:
	;
	v425 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v423))+12))
	v426 = v415
	v427 = v416
	v428 = v425
	goto L139
L137:
	;
	v441 = v415
	goto L138
L138:
	;
	v446 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 1))) = uint8(v446)
	goto L135
L139:
	;
	v431 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 1))) = uint8(v431)
	if v431 != 0 {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	v441 = v426
	goto L138
L141:
	;
	v433 = int32(1)
	v426 = v426 + v433
	v427 = v427 + v433
	goto L139
L142:
	;
	goto L143
L143:
	;
	v438 = v428 + int32(4)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v423))+12)) = v438
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 4)))
	if v440 != 0 {
		v427 = v440
		v428 = v438
		goto L139
	} else {
		goto L144
	}
L144:
	;
	goto L140
L145:
	;
	v491 = F_my_rename(m, v28+int32(464), v28+int32(992), int32(16))
	mBase = m.M
	v492 = m.ExcPending
	if v492 != 0 {
		goto L1
	} else {
		goto L155
	}
L146:
	;
	v463 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v461))+12))
	v464 = v453
	v465 = v454
	v466 = v463
	goto L149
L147:
	;
	v479 = v453
	goto L148
L148:
	;
	v484 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 1))) = uint8(v484)
	goto L145
L149:
	;
	v469 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 1))) = uint8(v469)
	if v469 != 0 {
		goto L151
	} else {
		goto L152
	}
L150:
	;
	v479 = v464
	goto L148
L151:
	;
	v471 = int32(1)
	v464 = v464 + v471
	v465 = v465 + v471
	goto L149
L152:
	;
	goto L153
L153:
	;
	v476 = v466 + int32(4)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v461))+12)) = v476
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 0, 4)))
	if v478 != 0 {
		v465 = v478
		v466 = v476
		goto L149
	} else {
		goto L154
	}
L154:
	;
	goto L150
L155:
	;
	goto L110
L156:
	;
	goto L110
L157:
	;
	if v497 != 0 {
		goto L45
	} else {
		goto L158
	}
L158:
	;
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v502 = F_my_sync(m, v500, int32(16))
	mBase = m.M
	v503 = m.ExcPending
	if v503 != 0 {
		goto L1
	} else {
		goto L159
	}
L159:
	;
	goto L45
L160:
	;
	v557 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+368))
	v558 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+320))
	v559 = F__ZN7handler15ha_rename_tableEPKcS1_(m, v190, v557, v558)
	mBase = m.M
	v560 = m.ExcPending
	if v560 != 0 {
		goto L1
	} else {
		goto L171
	}
L161:
	;
	v532 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+320))
	v533 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+328))
	v534 = F__ZN7handler15ha_rename_tableEPKcS1_(m, v190, v532, v533)
	mBase = m.M
	v535 = m.ExcPending
	if v535 != 0 {
		goto L1
	} else {
		goto L167
	}
L162:
	;
	v507 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+328))
	v508 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+368))
	v509 = F__ZN7handler15ha_rename_tableEPKcS1_(m, v190, v507, v508)
	mBase = m.M
	v510 = m.ExcPending
	if v510 != 0 {
		goto L1
	} else {
		goto L163
	}
L163:
	;
	v511 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 2, 1))))
	v513 = v511 - int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v505))+2)) = uint8(v513)
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v518 = *(*int32)(unsafe.Add(mBase, _consts[269]))
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
	v524 = F_my_pwrite(m, v516, v518, v520, base.I64_extend_i32_u(v520*v100), int32(20))
	mBase = m.M
	v525 = m.ExcPending
	if v525 != 0 {
		goto L1
	} else {
		goto L164
	}
L164:
	;
	if v524 != 0 {
		goto L44
	} else {
		goto L165
	}
L165:
	;
	v527 = *(*int32)(unsafe.Add(mBase, _consts[270]))
	v529 = F_my_sync(m, v527, int32(16))
	mBase = m.M
	v530 = m.ExcPending
	if v530 != 0 {
		goto L1
	} else {
		goto L166
	}
L166:
	;
	goto L161
L167:
	;
	v536 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 2, 1))))
	v538 = v536 - int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v505))+2)) = uint8(v538)
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v543 = *(*int32)(unsafe.Add(mBase, _consts[269]))
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
	v549 = F_my_pwrite(m, v541, v543, v545, base.I64_extend_i32_u(v545*v100), int32(20))
	mBase = m.M
	v550 = m.ExcPending
	if v550 != 0 {
		goto L1
	} else {
		goto L168
	}
L168:
	;
	if v549 != 0 {
		goto L44
	} else {
		goto L169
	}
L169:
	;
	v552 = *(*int32)(unsafe.Add(mBase, _consts[270]))
	v554 = F_my_sync(m, v552, int32(16))
	mBase = m.M
	v555 = m.ExcPending
	if v555 != 0 {
		goto L1
	} else {
		goto L170
	}
L170:
	;
	goto L160
L171:
	;
	v561 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 0, 1))) = uint8(v561)
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v566 = *(*int32)(unsafe.Add(mBase, _consts[269]))
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
	v572 = F_my_pwrite(m, v564, v566, v568, base.I64_extend_i32_u(v568*v100), int32(20))
	mBase = m.M
	v573 = m.ExcPending
	if v573 != 0 {
		goto L1
	} else {
		goto L172
	}
L172:
	;
	v575 = *(*int32)(unsafe.Add(mBase, _consts[270]))
	v577 = F_my_sync(m, v575, int32(16))
	mBase = m.M
	v578 = m.ExcPending
	if v578 != 0 {
		goto L1
	} else {
		goto L173
	}
L173:
	;
	goto L44
L174:
	;
	F__ZL20execute_rename_tableP3THDP16st_ddl_log_entryP7handlerPK25st_mysql_const_lex_stringS7_S7_S7_jPcS8_(m, l0, v190, v54, v28+int32(320), v48, v46, int32(0), v28+int32(464), v28+int32(992))
	mBase = m.M
	v623 = m.ExcPending
	if v623 != 0 {
		goto L1
	} else {
		goto L182
	}
L175:
	;
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
	v594 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+420))
	v595 = int32(8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1536, 2))) = uint16(v595)
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v607 = F_my_pwrite(m, v598, v28+int32(1536), int32(2), base.I64_extend_i32_u(v593*v594+v595), int32(20))
	mBase = m.M
	v608 = m.ExcPending
	if v608 != 0 {
		goto L1
	} else {
		goto L181
	}
L176:
	;
	F__ZL15rename_triggersP3THDP16st_ddl_log_entryb(m, l0, v28+int32(320), int32(0))
	mBase = m.M
	v584 = m.ExcPending
	if v584 != 0 {
		goto L1
	} else {
		goto L177
	}
L177:
	;
	v585 = F__ZL31ddl_log_increment_phase_no_lockj(m, v100)
	mBase = m.M
	v586 = m.ExcPending
	if v586 != 0 {
		goto L1
	} else {
		goto L178
	}
L178:
	;
	if v585 != 0 {
		goto L45
	} else {
		goto L179
	}
L179:
	;
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v590 = F_my_sync(m, v588, int32(16))
	mBase = m.M
	v591 = m.ExcPending
	if v591 != 0 {
		goto L1
	} else {
		goto L180
	}
L180:
	;
	goto L175
L181:
	;
	v609 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v28))+424)))
	v611 = v609 | int32(8)
	*(*uint16)(unsafe.Add(mBase, uint64(uint32(v28))+424)) = uint16(v611)
	goto L174
L182:
	;
	v624 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v28))+424)))
	if v624&int32(8) != 0 {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	v627 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+328))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2088, 8))) = v627
	v629 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+344))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+2080)) = v629
	v631 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+352))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+2072)) = v631
	v633 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+324))
	v634 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+320))
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	if v636 != 0 {
		goto L187
	} else {
		goto L188
	}
L184:
	;
	goto L185
L185:
	;
	v666 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1536, 1))) = uint8(v666)
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
	v680 = F_my_pwrite(m, v669, v28+int32(1536), int32(1), base.I64_extend_i32_u(v674*v100+int32(2)), int32(20))
	mBase = m.M
	v681 = m.ExcPending
	if v681 != 0 {
		goto L1
	} else {
		goto L192
	}
L186:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+2068)) = v652
	F__Z27rename_table_in_stat_tablesP3THDPK25st_mysql_const_lex_stringS3_S3_S3_(m, l0, v28+int32(2080), v28+int32(2064), v28+int32(2072), v28+int32(2088))
	mBase = m.M
	v663 = m.ExcPending
	if v663 != 0 {
		goto L1
	} else {
		goto L191
	}
L187:
	;
	v638 = v28 + int32(1536)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+2064)) = v638
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406124, 0, 4)))
	v649 = F__Z10strconvertPK15charset_info_stPKcmS1_PcmPj(m, v641, v634, v633, v643, v638, int32(512), v28+int32(1532))
	mBase = m.M
	v650 = m.ExcPending
	if v650 != 0 {
		goto L1
	} else {
		goto L190
	}
L188:
	;
	goto L189
L189:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+2064)) = v634
	v652 = v633
	goto L186
L190:
	;
	v652 = v649
	goto L186
L191:
	;
	goto L185
L192:
	;
	if v680 != 0 {
		goto L45
	} else {
		goto L193
	}
L193:
	;
	v683 = *(*int32)(unsafe.Add(mBase, _consts[270]))
	v685 = F_my_sync(m, v683, int32(16))
	mBase = m.M
	v686 = m.ExcPending
	if v686 != 0 {
		goto L1
	} else {
		goto L194
	}
L194:
	;
	goto L45
L195:
	;
	if v698 != 0 {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	v701 = v28 + int32(992)
	v703 = int32(126)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v701+v698)), 0, 2))) = uint16(v703)
	v708 = F_my_delete(m, v701, int32(0))
	mBase = m.M
	v709 = m.ExcPending
	if v709 != 0 {
		goto L1
	} else {
		goto L199
	}
L197:
	;
	goto L198
L198:
	;
	v713 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(992)+v698)), 0, 1))) = uint8(v713)
	v718 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+352))
	v719 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+328))
	v722 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v28+int32(464), int32(511), v718, v719, int32(27401568), v713)
	mBase = m.M
	v723 = m.ExcPending
	if v723 != 0 {
		goto L1
	} else {
		goto L200
	}
L199:
	;
	goto L198
L200:
	;
	if v722 != 0 {
		goto L201
	} else {
		goto L202
	}
L201:
	;
	v725 = v28 + int32(464)
	v727 = int32(126)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725+v722)), 0, 2))) = uint16(v727)
	v732 = F_my_delete(m, v725, int32(0))
	mBase = m.M
	v733 = m.ExcPending
	if v733 != 0 {
		goto L1
	} else {
		goto L204
	}
L202:
	;
	goto L203
L203:
	;
	v737 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(464)+v722)), 0, 1))) = uint8(v737)
	v742 = F_access(m, v28+int32(992), v737)
	mBase = m.M
	v743 = m.ExcPending
	if v743 != 0 {
		goto L1
	} else {
		goto L205
	}
L204:
	;
	goto L203
L205:
	;
	if v742 == int32(0) {
		goto L206
	} else {
		goto L207
	}
L206:
	;
	v750 = F__Z17mysql_rename_viewP3THDPK25st_mysql_const_lex_stringS3_S3_S3_(m, l0, v48, v28+int32(1536), v54, v28+int32(2088))
	mBase = m.M
	v751 = m.ExcPending
	if v751 != 0 {
		goto L1
	} else {
		goto L209
	}
L207:
	;
	goto L208
L208:
	;
	v752 = int32(255)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v28))+2080)) = uint8(v752)
	v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
	v766 = F_my_pwrite(m, v755, v28+int32(2080), int32(1), base.I64_extend_i32_u(v760*v100+int32(2)), int32(20))
	mBase = m.M
	v767 = m.ExcPending
	if v767 != 0 {
		goto L1
	} else {
		goto L210
	}
L209:
	;
	goto L208
L210:
	;
	if v766 != 0 {
		goto L45
	} else {
		goto L211
	}
L211:
	;
	v769 = *(*int32)(unsafe.Add(mBase, _consts[270]))
	v771 = F_my_sync(m, v769, int32(16))
	mBase = m.M
	v772 = m.ExcPending
	if v772 != 0 {
		goto L1
	} else {
		goto L212
	}
L212:
	;
	goto L45
L213:
	;
	v785 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+372))
	if v785 != 0 {
		goto L214
	} else {
		goto L215
	}
L214:
	;
	v787 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+368))
	v788 = F__ZN6String6appendEPKcm(m, int32(27500608), v787, v785)
	mBase = m.M
	v789 = m.ExcPending
	if v789 != 0 {
		goto L1
	} else {
		goto L217
	}
L215:
	;
	goto L216
L216:
	;
	v800 = *(*int32)(unsafe.Add(mBase, _consts[944]))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500704, 0, 4))) = v800
	v802 = int32(27500632)
	v804 = *(*int32)(unsafe.Add(mBase, _consts[431]))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500632, 0, 4))) = v804
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500640, 0, 4))) = int32(0)
	v812 = F__ZN6String6appendEPKcm(m, v802, int32(8927051), int32(20))
	mBase = m.M
	v813 = m.ExcPending
	if v813 != 0 {
		goto L1
	} else {
		goto L219
	}
L217:
	;
	v790 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1536, 1))) = uint8(v790)
	v796 = F__ZN6String6appendEPKcm(m, int32(27500608), v28+int32(1536), int32(1))
	mBase = m.M
	v797 = m.ExcPending
	if v797 != 0 {
		goto L1
	} else {
		goto L218
	}
L218:
	;
	goto L216
L219:
	;
	v816 = *(*int32)(unsafe.Add(mBase, _consts[949]))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500708, 0, 4))) = v816
	v819 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+352))
	goto L222
L220:
	;
	goto L45
L221:
	;
	goto L220
L222:
	;
	v822 = int32(27500712)
	v823 = v819
	v824 = int32(191)
	goto L225
L224:
	;
	v840 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 0, 1))) = uint8(v840)
	goto L221
L225:
	;
	v826 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v823)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v822)), 0, 1))) = uint8(v826)
	if v826 == int32(0) {
		goto L221
	} else {
		goto L227
	}
L226:
	;
	goto L224
L227:
	;
	v830 = int32(1)
	v831 = v822 + v830
	v835 = v824 - v830
	if v835 != 0 {
		v822 = v831
		v823 = v823 + v830
		v824 = v835
		goto L225
	} else {
		goto L228
	}
L228:
	;
	goto L226
L229:
	;
	v1027 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500704, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500616, 0, 4))) = v1027
	v1031 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500708, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500640, 0, 4))) = v1031
	goto L45
L230:
	;
	v959 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 0, 1))))
	v960 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27500712, 0, 1))))
	if v960 == int32(0) {
		v983 = v959
		v984 = v960
		goto L268
	} else {
		goto L269
	}
L231:
	;
	v944 = F__ZN19Table_triggers_list17drop_all_triggersEP3THDPK25st_mysql_const_lex_stringS4_m(m, l0, v28+int32(1536), v28+int32(2088))
	mBase = m.M
	v945 = m.ExcPending
	if v945 != 0 {
		goto L1
	} else {
		goto L263
	}
L232:
	;
	v852 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+368))
	if v189 != 0 {
		goto L235
	} else {
		goto L236
	}
L233:
	;
	v929 = F__ZL31ddl_log_increment_phase_no_lockj(m, v100)
	mBase = m.M
	v930 = m.ExcPending
	if v930 != 0 {
		goto L1
	} else {
		goto L257
	}
L234:
	;
	v874 = int32(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+116)) = v874
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+112)) = int32(27401568)
	v879 = v28 + int32(992)
	v884 = m.G0
	v886 = v884 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v886)), 12, 4))) = v28 + int32(112)
	if v852 == v874 {
		v916 = v879
		goto L243
	} else {
		goto L244
	}
L235:
	;
	v853 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v28))+460)) = uint8(v853)
	v859 = F__ZL18execute_drop_tableP3THDP10handlertonPK25st_mysql_const_lex_stringS5_PKc(m, l0, v189, v28+int32(1536), v28+int32(2088), v852)
	mBase = m.M
	v860 = m.ExcPending
	if v860 != 0 {
		goto L1
	} else {
		goto L238
	}
L236:
	;
	goto L237
L237:
	;
	v869 = F__Z21ha_delete_table_forceP3THDPKcPK25st_mysql_const_lex_stringS5_(m, l0, v852, v28+int32(1536), v28+int32(2088))
	mBase = m.M
	v870 = m.ExcPending
	if v870 != 0 {
		goto L1
	} else {
		goto L240
	}
L238:
	;
	v861 = int32(0)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v28))+460)) = uint8(v861)
	if v859 == v861 {
		goto L234
	} else {
		goto L239
	}
L239:
	;
	goto L45
L240:
	;
	if int32(0) < v869 {
		goto L233
	} else {
		goto L241
	}
L241:
	;
	goto L234
L242:
	;
	v926 = F_my_delete(m, v28+int32(992), int32(48))
	mBase = m.M
	v927 = m.ExcPending
	if v927 != 0 {
		goto L1
	} else {
		goto L256
	}
L243:
	;
	v921 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v916)), 0, 1))) = uint8(v921)
	goto L242
L244:
	;
	v890 = v28 + int32(1504)
	v891 = v879
	v893 = v852
	goto L245
L245:
	;
	if v891 == v890 {
		goto L247
	} else {
		goto L248
	}
L246:
	;
	v916 = v897
	goto L243
L247:
	;
	v916 = v890
	goto L243
L248:
	;
	goto L249
L249:
	;
	v897 = v891
	v899 = v893
	goto L251
L250:
	;
	v911 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v886))+12))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v886))+12)) = v911 + int32(4)
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v911)), 0, 4)))
	if v915 != 0 {
		v891 = v897
		v893 = v915
		goto L245
	} else {
		goto L255
	}
L251:
	;
	v902 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v899)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897)), 0, 1))) = uint8(v902)
	if v902 == int32(0) {
		goto L250
	} else {
		goto L253
	}
L252:
	;
	v916 = v890
	goto L243
L253:
	;
	v906 = int32(1)
	v909 = v897 + v906
	if v909 != v890 {
		v897 = v909
		v899 = v899 + v906
		goto L251
	} else {
		goto L254
	}
L254:
	;
	goto L252
L255:
	;
	goto L246
L256:
	;
	goto L233
L257:
	;
	if v929 == int32(0) {
		goto L258
	} else {
		goto L259
	}
L258:
	;
	v934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v936 = F_my_sync(m, v934, int32(16))
	mBase = m.M
	v937 = m.ExcPending
	if v937 != 0 {
		goto L1
	} else {
		goto L261
	}
L259:
	;
	goto L260
L260:
	;
	if v929 != 0 {
		goto L45
	} else {
		goto L262
	}
L261:
	;
	goto L260
L262:
	;
	goto L231
L263:
	;
	v946 = F__ZL31ddl_log_increment_phase_no_lockj(m, v100)
	mBase = m.M
	v947 = m.ExcPending
	if v947 != 0 {
		goto L1
	} else {
		goto L264
	}
L264:
	;
	if v946 != 0 {
		goto L45
	} else {
		goto L265
	}
L265:
	;
	v949 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v951 = F_my_sync(m, v949, int32(16))
	mBase = m.M
	v952 = m.ExcPending
	if v952 != 0 {
		goto L1
	} else {
		goto L266
	}
L266:
	;
	v953 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+1536))
	v955 = v953
	goto L230
L267:
	;
	if v984-v983 != 0 {
		goto L275
	} else {
		goto L276
	}
L268:
	;
	goto L267
L269:
	;
	if v959 != v960 {
		v983 = v959
		v984 = v960
		goto L268
	} else {
		goto L270
	}
L270:
	;
	v968 = int32(27500713)
	v969 = v955 + int32(1)
	goto L271
L271:
	;
	v972 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 0, 1))))
	v973 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v968)), 0, 1))))
	if v973 == int32(0) {
		v983 = v972
		v984 = v973
		goto L268
	} else {
		goto L273
	}
L272:
	;
	v983 = v972
	v984 = v973
	goto L268
L273:
	;
	v976 = int32(1)
	if v972 == v973 {
		v968 = v968 + v976
		v969 = v969 + v976
		goto L271
	} else {
		goto L274
	}
L274:
	;
	goto L272
L275:
	;
	v987 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+1540))
	v988 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, int32(27500608), v955, v987)
	mBase = m.M
	v989 = m.ExcPending
	if v989 != 0 {
		goto L1
	} else {
		goto L278
	}
L276:
	;
	goto L277
L277:
	;
	v999 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+2088))
	v1000 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+2092))
	v1001 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, int32(27500608), v999, v1000)
	mBase = m.M
	v1002 = m.ExcPending
	if v1002 != 0 {
		goto L1
	} else {
		goto L280
	}
L278:
	;
	v990 = int32(46)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v28))+2080)) = uint8(v990)
	v996 = F__ZN6String6appendEPKcm(m, int32(27500608), v28+int32(2080), int32(1))
	mBase = m.M
	v997 = m.ExcPending
	if v997 != 0 {
		goto L1
	} else {
		goto L279
	}
L279:
	;
	goto L277
L280:
	;
	v1003 = int32(44)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v28))+2080)) = uint8(v1003)
	v1009 = F__ZN6String6appendEPKcm(m, int32(27500608), v28+int32(2080), int32(1))
	mBase = m.M
	v1010 = m.ExcPending
	if v1010 != 0 {
		goto L1
	} else {
		goto L281
	}
L281:
	;
	v1014 = F__ZL26ddl_log_drop_to_binary_logP3THDP16st_ddl_log_entryP6String(m, l0, v28+int32(320), int32(27500608))
	mBase = m.M
	v1015 = m.ExcPending
	if v1015 != 0 {
		goto L1
	} else {
		goto L282
	}
L282:
	;
	if v1014 == int32(0) {
		goto L45
	} else {
		goto L283
	}
L283:
	;
	v1018 = F__ZL31ddl_log_increment_phase_no_lockj(m, v100)
	mBase = m.M
	v1019 = m.ExcPending
	if v1019 != 0 {
		goto L1
	} else {
		goto L284
	}
L284:
	;
	if v1018 != 0 {
		goto L45
	} else {
		goto L285
	}
L285:
	;
	v1021 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v1023 = F_my_sync(m, v1021, int32(16))
	mBase = m.M
	v1024 = m.ExcPending
	if v1024 != 0 {
		goto L1
	} else {
		goto L286
	}
L286:
	;
	goto L45
L287:
	;
	v1036 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+324))
	v1037 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+320))
	v1038 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+348))
	v1039 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+344))
	v1040 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+368))
	v1042 = F_my_delete(m, v1040, int32(48))
	mBase = m.M
	v1043 = m.ExcPending
	if v1043 != 0 {
		goto L1
	} else {
		goto L290
	}
L288:
	;
	goto L289
L289:
	;
	v1112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500704, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500640, 0, 4))) = v1112
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500616, 0, 4))) = v1112
	goto L45
L290:
	;
	v1047 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1039)), 0, 1))))
	v1048 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27500712, 0, 1))))
	if v1048 == int32(0) {
		v1071 = v1047
		v1072 = v1048
		goto L292
	} else {
		goto L293
	}
L291:
	;
	if v1072-v1071 != 0 {
		goto L299
	} else {
		goto L300
	}
L292:
	;
	goto L291
L293:
	;
	if v1047 != v1048 {
		v1071 = v1047
		v1072 = v1048
		goto L292
	} else {
		goto L294
	}
L294:
	;
	v1056 = int32(27500713)
	v1057 = v1039 + int32(1)
	goto L295
L295:
	;
	v1060 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1057)), 0, 1))))
	v1061 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1056)), 0, 1))))
	if v1061 == int32(0) {
		v1071 = v1060
		v1072 = v1061
		goto L292
	} else {
		goto L297
	}
L296:
	;
	v1071 = v1060
	v1072 = v1061
	goto L292
L297:
	;
	v1064 = int32(1)
	if v1060 == v1061 {
		v1056 = v1056 + v1064
		v1057 = v1057 + v1064
		goto L295
	} else {
		goto L298
	}
L298:
	;
	goto L296
L299:
	;
	v1075 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, int32(27500632), v1039, v1038)
	mBase = m.M
	v1076 = m.ExcPending
	if v1076 != 0 {
		goto L1
	} else {
		goto L302
	}
L300:
	;
	goto L301
L301:
	;
	v1086 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, int32(27500632), v1037, v1036)
	mBase = m.M
	v1087 = m.ExcPending
	if v1087 != 0 {
		goto L1
	} else {
		goto L304
	}
L302:
	;
	v1077 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1536, 1))) = uint8(v1077)
	v1083 = F__ZN6String6appendEPKcm(m, int32(27500632), v28+int32(1536), int32(1))
	mBase = m.M
	v1084 = m.ExcPending
	if v1084 != 0 {
		goto L1
	} else {
		goto L303
	}
L303:
	;
	goto L301
L304:
	;
	v1088 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1536, 1))) = uint8(v1088)
	v1094 = F__ZN6String6appendEPKcm(m, int32(27500632), v28+int32(1536), int32(1))
	mBase = m.M
	v1095 = m.ExcPending
	if v1095 != 0 {
		goto L1
	} else {
		goto L305
	}
L305:
	;
	v1099 = F__ZL26ddl_log_drop_to_binary_logP3THDP16st_ddl_log_entryP6String(m, l0, v28+int32(320), int32(27500632))
	mBase = m.M
	v1100 = m.ExcPending
	if v1100 != 0 {
		goto L1
	} else {
		goto L306
	}
L306:
	;
	if v1099 == int32(0) {
		goto L45
	} else {
		goto L307
	}
L307:
	;
	v1103 = F__ZL31ddl_log_increment_phase_no_lockj(m, v100)
	mBase = m.M
	v1104 = m.ExcPending
	if v1104 != 0 {
		goto L1
	} else {
		goto L308
	}
L308:
	;
	if v1103 != 0 {
		goto L45
	} else {
		goto L309
	}
L309:
	;
	v1106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v1108 = F_my_sync(m, v1106, int32(16))
	mBase = m.M
	v1109 = m.ExcPending
	if v1109 != 0 {
		goto L1
	} else {
		goto L310
	}
L310:
	;
	goto L45
L311:
	;
	v1228 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2088, 1))) = uint8(v1228)
	v1231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v1236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
	v1242 = F_my_pwrite(m, v1231, v28+int32(2088), int32(1), base.I64_extend_i32_u(v1236*v100+int32(2)), int32(20))
	mBase = m.M
	v1243 = m.ExcPending
	if v1243 != 0 {
		goto L1
	} else {
		goto L337
	}
L312:
	;
	v1150 = F_my_stat(m, v28+int32(992), v28+int32(1536), int32(0))
	mBase = m.M
	v1151 = m.ExcPending
	if v1151 != 0 {
		goto L1
	} else {
		goto L319
	}
L313:
	;
	if v1123 == int32(0) {
		goto L314
	} else {
		goto L315
	}
L314:
	;
	v1127 = int32(0)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v28))+992)) = uint8(v1127)
	goto L312
L315:
	;
	goto L316
L316:
	;
	v1130 = v28 + int32(992)
	v1131 = v1130 + v1123
	v1132 = int32(126)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1131)), 0, 2))) = uint16(v1132)
	v1137 = F_my_delete(m, v1130, int32(0))
	mBase = m.M
	v1138 = m.ExcPending
	if v1138 != 0 {
		goto L1
	} else {
		goto L317
	}
L317:
	;
	v1139 = int32(0)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v1131)))) = uint8(v1139)
	if v1137 == v1139 {
		goto L311
	} else {
		goto L318
	}
L318:
	;
	goto L312
L319:
	;
	v1152 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+408))
	v1153 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1584, 8)))
	if v1150 != 0 {
		goto L320
	} else {
		goto L321
	}
L320:
	;
	v1155 = v1153
	goto L322
L321:
	;
	v1155 = int64(1)
	goto L322
L322:
	;
	if v1152 == v1155 {
		goto L311
	} else {
		goto L323
	}
L323:
	;
	v1158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	if v1158 == int32(1) {
		goto L311
	} else {
		goto L324
	}
L324:
	;
	v1162 = v28 + int32(992)
	v1164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v1165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v1168 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v1162, int32(511), v1164, v1165, int32(8749918), int32(0))
	mBase = m.M
	v1169 = m.ExcPending
	if v1169 != 0 {
		goto L1
	} else {
		goto L325
	}
L325:
	;
	v1171 = F_my_delete(m, v1162, int32(0))
	mBase = m.M
	v1172 = m.ExcPending
	if v1172 != 0 {
		goto L1
	} else {
		goto L326
	}
L326:
	;
	v1175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500608, 0, 4))) = v1175
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500616, 0, 4))) = int32(0)
	v1180 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+372))
	if v1180 != 0 {
		goto L328
	} else {
		goto L329
	}
L327:
	;
	v1201 = *(*int32)(unsafe.Add(mBase, _consts[700]))
	if v1201 == int32(1) {
		goto L311
	} else {
		goto L335
	}
L328:
	;
	v1182 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+368))
	v1183 = F__ZN6String6appendEPKcm(m, int32(27500608), v1182, v1180)
	mBase = m.M
	v1184 = m.ExcPending
	if v1184 != 0 {
		goto L1
	} else {
		goto L331
	}
L329:
	;
	goto L330
L330:
	;
	v1188 = F__ZN6String6appendEPKcm(m, int32(27500608), int32(8927072), int32(23))
	mBase = m.M
	v1189 = m.ExcPending
	if v1189 != 0 {
		goto L1
	} else {
		goto L332
	}
L331:
	;
	goto L327
L332:
	;
	v1191 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+328))
	v1192 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+332))
	v1193 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, int32(27500608), v1191, v1192)
	mBase = m.M
	v1194 = m.ExcPending
	if v1194 != 0 {
		goto L1
	} else {
		goto L333
	}
L333:
	;
	v1198 = F__ZN6String6appendEPKcm(m, int32(27500608), int32(8827072), int32(32))
	mBase = m.M
	v1199 = m.ExcPending
	if v1199 != 0 {
		goto L1
	} else {
		goto L334
	}
L334:
	;
	goto L327
L335:
	;
	v1205 = F___pthread_mutex_unlock(m, int32(27500920))
	mBase = m.M
	v1206 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+344))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+100)) = v1206
	v1208 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[406])))
	v1209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1208)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1208))+32)) = v1209 | int32(16)
	v1213 = int32(1)
	v1215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500612, 0, 4)))
	v1217 = *(*int32)(unsafe.Add(mBase, _consts[944]))
	v1219 = int32(0)
	v1221 = F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m, l0, v1213, v1215, v1217, v1213, v1219, v1219)
	mBase = m.M
	v1222 = m.ExcPending
	if v1222 != 0 {
		goto L1
	} else {
		goto L336
	}
L336:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+100)) = v1116
	v1225 = F___pthread_mutex_lock(m, int32(27500920))
	mBase = m.M
	goto L311
L337:
	;
	if v1242 != 0 {
		goto L45
	} else {
		goto L338
	}
L338:
	;
	v1245 = *(*int32)(unsafe.Add(mBase, _consts[270]))
	v1247 = F_my_sync(m, v1245, int32(16))
	mBase = m.M
	v1248 = m.ExcPending
	if v1248 != 0 {
		goto L1
	} else {
		goto L339
	}
L339:
	;
	goto L45
L340:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500616, 0, 4))) = int32(0)
	v1360 = F__ZN6String6appendEPKcm(m, int32(27500608), int32(8927096), int32(24))
	mBase = m.M
	v1361 = m.ExcPending
	if v1361 != 0 {
		goto L1
	} else {
		goto L364
	}
L341:
	;
	v1259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v1261 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632632, 0, 8)))
	v1263 = int64(32)
	v1271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1259)), 108, 4)))
	v1272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271)), 4, 4)))
	v1273 = m.T0[v1272].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v1259, base.I32_wrap_i64(v1261), base.I32_wrap_i64(int64(base.Ui64(v1261)>>(uint(v1263)%64))), base.I32_wrap_i64(v1249), base.I32_wrap_i64(int64(base.Ui64(v1249)>>(uint(v1263)%64))), int32(0))
	mBase = m.M
	v1274 = m.ExcPending
	if v1274 != 0 {
		goto L1
	} else {
		goto L342
	}
L342:
	;
	F__Z21drop_database_objectsP3THDPK25st_mysql_const_lex_stringS3_b(m, l0, v28+int32(2080), v28+int32(2088), base.B2i32(v1273 == int32(0)))
	mBase = m.M
	v1278 = m.ExcPending
	if v1278 != 0 {
		goto L1
	} else {
		goto L343
	}
L343:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+128)) = int32(8443746)
	v1281 = int32(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+132)) = v1281
	v1284 = v28 + int32(992)
	v1286 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+2080))
	v1290 = m.G0
	v1292 = v1290 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1292)), 12, 4))) = v28 + int32(128)
	if v1286 == v1281 {
		v1322 = v1284
		goto L345
	} else {
		goto L346
	}
L344:
	;
	v1333 = int32(8953159)
	v1336 = F_fn_format(m, v28+int32(1536), v28+int32(992), v1333, v1333, int32(260))
	mBase = m.M
	v1337 = m.ExcPending
	if v1337 != 0 {
		goto L1
	} else {
		goto L358
	}
L345:
	;
	v1327 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322)), 0, 1))) = uint8(v1327)
	goto L344
L346:
	;
	v1296 = v28 + int32(1504)
	v1297 = v1284
	v1299 = v1286
	goto L347
L347:
	;
	if v1297 == v1296 {
		goto L349
	} else {
		goto L350
	}
L348:
	;
	v1322 = v1303
	goto L345
L349:
	;
	v1322 = v1296
	goto L345
L350:
	;
	goto L351
L351:
	;
	v1303 = v1297
	v1305 = v1299
	goto L353
L352:
	;
	v1317 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1292))+12))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1292))+12)) = v1317 + int32(4)
	v1321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1317)), 0, 4)))
	if v1321 != 0 {
		v1297 = v1303
		v1299 = v1321
		goto L347
	} else {
		goto L357
	}
L353:
	;
	v1308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1305)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1303)), 0, 1))) = uint8(v1308)
	if v1308 == int32(0) {
		goto L352
	} else {
		goto L355
	}
L354:
	;
	v1322 = v1296
	goto L345
L355:
	;
	v1312 = int32(1)
	v1315 = v1303 + v1312
	if v1315 != v1296 {
		v1303 = v1315
		v1305 = v1305 + v1312
		goto L353
	} else {
		goto L356
	}
L356:
	;
	goto L354
L357:
	;
	goto L348
L358:
	;
	v1339 = F_my_handler_delete_with_symlink(m, v1336, int32(0))
	mBase = m.M
	v1340 = m.ExcPending
	if v1340 != 0 {
		goto L1
	} else {
		goto L359
	}
L359:
	;
	v1341 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+2080))
	v1343 = F__Z16rm_dir_w_symlinkPKcc(m, v1341, int32(0))
	mBase = m.M
	v1344 = m.ExcPending
	if v1344 != 0 {
		goto L1
	} else {
		goto L360
	}
L360:
	;
	v1345 = F__ZL31ddl_log_increment_phase_no_lockj(m, v100)
	mBase = m.M
	v1346 = m.ExcPending
	if v1346 != 0 {
		goto L1
	} else {
		goto L361
	}
L361:
	;
	if v1345 != 0 {
		goto L45
	} else {
		goto L362
	}
L362:
	;
	v1348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v1350 = F_my_sync(m, v1348, int32(16))
	mBase = m.M
	v1351 = m.ExcPending
	if v1351 != 0 {
		goto L1
	} else {
		goto L363
	}
L363:
	;
	goto L340
L364:
	;
	v1363 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+2088))
	v1364 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+2092))
	v1365 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, int32(27500608), v1363, v1364)
	mBase = m.M
	v1366 = m.ExcPending
	if v1366 != 0 {
		goto L1
	} else {
		goto L365
	}
L365:
	;
	v1370 = F__ZN6String6appendEPKcm(m, int32(27500608), int32(8827072), int32(32))
	mBase = m.M
	v1371 = m.ExcPending
	if v1371 != 0 {
		goto L1
	} else {
		goto L366
	}
L366:
	;
	v1373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	if v1373 != int32(1) {
		goto L367
	} else {
		goto L368
	}
L367:
	;
	v1377 = F___pthread_mutex_unlock(m, int32(27500920))
	mBase = m.M
	v1378 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[406])))
	v1379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1378)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1378))+32)) = v1379 | int32(16)
	v1383 = int32(1)
	v1385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500612, 0, 4)))
	v1387 = *(*int32)(unsafe.Add(mBase, _consts[944]))
	v1389 = int32(0)
	v1391 = F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m, l0, v1383, v1385, v1387, v1383, v1389, v1389)
	mBase = m.M
	v1392 = m.ExcPending
	if v1392 != 0 {
		goto L1
	} else {
		goto L370
	}
L368:
	;
	goto L369
L369:
	;
	v1396 = int32(255)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v28))+1536)) = uint8(v1396)
	v1399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v1404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
	v1410 = F_my_pwrite(m, v1399, v28+int32(1536), int32(1), base.I64_extend_i32_u(v1404*v100+int32(2)), int32(20))
	mBase = m.M
	v1411 = m.ExcPending
	if v1411 != 0 {
		goto L1
	} else {
		goto L371
	}
L370:
	;
	v1394 = F___pthread_mutex_lock(m, int32(27500920))
	mBase = m.M
	goto L369
L371:
	;
	if v1410 != 0 {
		goto L45
	} else {
		goto L372
	}
L372:
	;
	v1413 = *(*int32)(unsafe.Add(mBase, _consts[270]))
	v1415 = F_my_sync(m, v1413, int32(16))
	mBase = m.M
	v1416 = m.ExcPending
	if v1416 != 0 {
		goto L1
	} else {
		goto L373
	}
L373:
	;
	goto L45
L374:
	;
	v1435 = int32(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+148)) = v1435
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+144)) = int32(27401568)
	v1440 = v28 + int32(992)
	v1445 = m.G0
	v1447 = v1445 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1447)), 12, 4))) = v28 + int32(144)
	if v1421 == v1435 {
		v1477 = v1440
		goto L382
	} else {
		goto L383
	}
L375:
	;
	if v189 != 0 {
		goto L376
	} else {
		goto L377
	}
L376:
	;
	v1427 = F__ZL18execute_drop_tableP3THDP10handlertonPK25st_mysql_const_lex_stringS5_PKc(m, l0, v189, v28+int32(1536), v28+int32(2088), v1421)
	mBase = m.M
	v1428 = m.ExcPending
	if v1428 != 0 {
		goto L1
	} else {
		goto L379
	}
L377:
	;
	goto L378
L378:
	;
	v1433 = F__Z21ha_delete_table_forceP3THDPKcPK25st_mysql_const_lex_stringS5_(m, l0, v1421, v28+int32(1536), v28+int32(2088))
	mBase = m.M
	v1434 = m.ExcPending
	if v1434 != 0 {
		goto L1
	} else {
		goto L380
	}
L379:
	;
	goto L374
L380:
	;
	goto L374
L381:
	;
	v1487 = F_my_delete(m, v28+int32(992), int32(48))
	mBase = m.M
	v1488 = m.ExcPending
	if v1488 != 0 {
		goto L1
	} else {
		goto L395
	}
L382:
	;
	v1482 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1477)), 0, 1))) = uint8(v1482)
	goto L381
L383:
	;
	v1451 = v28 + int32(1504)
	v1452 = v1440
	v1454 = v1421
	goto L384
L384:
	;
	if v1452 == v1451 {
		goto L386
	} else {
		goto L387
	}
L385:
	;
	v1477 = v1458
	goto L382
L386:
	;
	v1477 = v1451
	goto L382
L387:
	;
	goto L388
L388:
	;
	v1458 = v1452
	v1460 = v1454
	goto L390
L389:
	;
	v1472 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1447))+12))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1447))+12)) = v1472 + int32(4)
	v1476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1472)), 0, 4)))
	if v1476 != 0 {
		v1452 = v1458
		v1454 = v1476
		goto L384
	} else {
		goto L394
	}
L390:
	;
	v1463 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1460)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1458)), 0, 1))) = uint8(v1463)
	if v1463 == int32(0) {
		goto L389
	} else {
		goto L392
	}
L391:
	;
	v1477 = v1451
	goto L382
L392:
	;
	v1467 = int32(1)
	v1470 = v1458 + v1467
	if v1470 != v1451 {
		v1458 = v1470
		v1460 = v1460 + v1467
		goto L390
	} else {
		goto L393
	}
L393:
	;
	goto L391
L394:
	;
	goto L385
L395:
	;
	v1489 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v28))+436)))
	if v1489 != int32(1) {
		goto L396
	} else {
		goto L397
	}
L396:
	;
	v1547 = int32(255)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v28))+2080)) = uint8(v1547)
	v1550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v1555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
	v1561 = F_my_pwrite(m, v1550, v28+int32(2080), int32(1), base.I64_extend_i32_u(v1555*v100+int32(2)), int32(20))
	mBase = m.M
	v1562 = m.ExcPending
	if v1562 != 0 {
		goto L1
	} else {
		goto L405
	}
L397:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500616, 0, 4))) = int32(0)
	v1498 = F__ZN6String6appendEPKcm(m, int32(27500608), int32(8927121), int32(21))
	mBase = m.M
	v1499 = m.ExcPending
	if v1499 != 0 {
		goto L1
	} else {
		goto L398
	}
L398:
	;
	v1501 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+1536))
	v1502 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+1540))
	v1503 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, int32(27500608), v1501, v1502)
	mBase = m.M
	v1504 = m.ExcPending
	if v1504 != 0 {
		goto L1
	} else {
		goto L399
	}
L399:
	;
	v1505 = int32(46)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v28))+2080)) = uint8(v1505)
	v1511 = F__ZN6String6appendEPKcm(m, int32(27500608), v28+int32(2080), int32(1))
	mBase = m.M
	v1512 = m.ExcPending
	if v1512 != 0 {
		goto L1
	} else {
		goto L400
	}
L400:
	;
	v1514 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+2088))
	v1515 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+2092))
	v1516 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, int32(27500608), v1514, v1515)
	mBase = m.M
	v1517 = m.ExcPending
	if v1517 != 0 {
		goto L1
	} else {
		goto L401
	}
L401:
	;
	v1521 = F__ZN6String6appendEPKcm(m, int32(27500608), int32(8827072), int32(32))
	mBase = m.M
	v1522 = m.ExcPending
	if v1522 != 0 {
		goto L1
	} else {
		goto L402
	}
L402:
	;
	v1524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	if v1524 == int32(1) {
		goto L396
	} else {
		goto L403
	}
L403:
	;
	v1528 = F___pthread_mutex_unlock(m, int32(27500920))
	mBase = m.M
	v1529 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[406])))
	v1530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1529)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1529))+32)) = v1530 | int32(16)
	v1534 = int32(1)
	v1536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500612, 0, 4)))
	v1538 = *(*int32)(unsafe.Add(mBase, _consts[944]))
	v1540 = int32(0)
	v1542 = F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m, l0, v1534, v1536, v1538, v1534, v1540, v1540)
	mBase = m.M
	v1543 = m.ExcPending
	if v1543 != 0 {
		goto L1
	} else {
		goto L404
	}
L404:
	;
	v1545 = F___pthread_mutex_lock(m, int32(27500920))
	mBase = m.M
	goto L396
L405:
	;
	if v1561 != 0 {
		goto L45
	} else {
		goto L406
	}
L406:
	;
	v1564 = *(*int32)(unsafe.Add(mBase, _consts[270]))
	v1566 = F_my_sync(m, v1564, int32(16))
	mBase = m.M
	v1567 = m.ExcPending
	if v1567 != 0 {
		goto L1
	} else {
		goto L407
	}
L407:
	;
	goto L45
L408:
	;
	v1573 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+368))
	base.MemoryCopy(m, v28+int32(992), v1573, v1570)
	goto L410
L409:
	;
	goto L410
L410:
	;
	v1576 = v28 + int32(992)
	v1577 = v1576 + v1568
	v1578 = int32(126)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1577)), 0, 2))) = uint16(v1578)
	v1583 = F_my_delete(m, v1576, int32(48))
	mBase = m.M
	v1584 = m.ExcPending
	if v1584 != 0 {
		goto L1
	} else {
		goto L411
	}
L411:
	;
	v1585 = int32(0)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v1577)))) = uint8(v1585)
	v1587 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v28))+436)))
	switch v1587 {
	case 0:
		goto L415
	case 1:
		goto L414
	case 2:
		goto L413
	default:
		goto L412
	}
L412:
	;
	v1636 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1536, 1))) = uint8(v1636)
	v1639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v1644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
	v1650 = F_my_pwrite(m, v1639, v28+int32(1536), int32(1), base.I64_extend_i32_u(v1644*v100+int32(2)), int32(20))
	mBase = m.M
	v1651 = m.ExcPending
	if v1651 != 0 {
		goto L1
	} else {
		goto L425
	}
L413:
	;
	v1612 = v1568 + int32(2)
	if v1612 != 0 {
		goto L419
	} else {
		goto L420
	}
L414:
	;
	v1602 = int32(45)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v1577)))) = uint8(v1602)
	v1607 = F_my_delete(m, v28+int32(992), int32(48))
	mBase = m.M
	v1608 = m.ExcPending
	if v1608 != 0 {
		goto L1
	} else {
		goto L418
	}
L415:
	;
	v1588 = int32(45)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v1577)))) = uint8(v1588)
	v1593 = F_my_delete(m, v28+int32(992), int32(48))
	mBase = m.M
	v1594 = m.ExcPending
	if v1594 != 0 {
		goto L1
	} else {
		goto L416
	}
L416:
	;
	v1595 = int32(0)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v1577)))) = uint8(v1595)
	v1600 = F_my_delete(m, v28+int32(992), int32(48))
	mBase = m.M
	v1601 = m.ExcPending
	if v1601 != 0 {
		goto L1
	} else {
		goto L417
	}
L417:
	;
	goto L412
L418:
	;
	v1609 = int32(0)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v1577)))) = uint8(v1609)
	goto L412
L419:
	;
	base.MemoryCopy(m, v28+int32(464), v28+int32(992), v1612)
	goto L421
L420:
	;
	goto L421
L421:
	;
	v1619 = v28 + int32(464)
	v1621 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1619+v1568)), 0, 1))) = uint8(v1621)
	v1626 = F_access(m, v1619, int32(0))
	mBase = m.M
	v1627 = m.ExcPending
	if v1627 != 0 {
		goto L1
	} else {
		goto L422
	}
L422:
	;
	if v1626 != 0 {
		goto L412
	} else {
		goto L423
	}
L423:
	;
	v1633 = F_my_rename(m, v28+int32(464), v28+int32(992), int32(16))
	mBase = m.M
	v1634 = m.ExcPending
	if v1634 != 0 {
		goto L1
	} else {
		goto L424
	}
L424:
	;
	goto L412
L425:
	;
	if v1650 != 0 {
		goto L45
	} else {
		goto L426
	}
L426:
	;
	v1653 = *(*int32)(unsafe.Add(mBase, _consts[270]))
	v1655 = F_my_sync(m, v1653, int32(16))
	mBase = m.M
	v1656 = m.ExcPending
	if v1656 != 0 {
		goto L1
	} else {
		goto L427
	}
L427:
	;
	goto L45
L428:
	;
	v1680 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1536, 1))) = uint8(v1680)
	v1683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v1688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
	v1694 = F_my_pwrite(m, v1683, v28+int32(1536), int32(1), base.I64_extend_i32_u(v1688*v100+int32(2)), int32(20))
	mBase = m.M
	v1695 = m.ExcPending
	if v1695 != 0 {
		goto L1
	} else {
		goto L436
	}
L429:
	;
	v1662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v1667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
	v1672 = F_my_pread(m, v1662, v28+int32(1536), int32(1), base.I64_extend_i32_u(v1667*base.I32_wrap_i64(v1658)), int32(20))
	mBase = m.M
	v1673 = m.ExcPending
	if v1673 != 0 {
		goto L1
	} else {
		goto L432
	}
L430:
	;
	goto L431
L431:
	;
	v1678 = F_my_delete(m, v1657, int32(48))
	mBase = m.M
	v1679 = m.ExcPending
	if v1679 != 0 {
		goto L1
	} else {
		goto L435
	}
L432:
	;
	if v1672 != 0 {
		goto L428
	} else {
		goto L433
	}
L433:
	;
	v1674 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1536, 1))))
	if v1674 == int32(1) {
		goto L428
	} else {
		goto L434
	}
L434:
	;
	goto L431
L435:
	;
	goto L428
L436:
	;
	if v1694 != 0 {
		goto L45
	} else {
		goto L437
	}
L437:
	;
	v1697 = *(*int32)(unsafe.Add(mBase, _consts[270]))
	v1699 = F_my_sync(m, v1697, int32(16))
	mBase = m.M
	v1700 = m.ExcPending
	if v1700 != 0 {
		goto L1
	} else {
		goto L438
	}
L438:
	;
	goto L45
L439:
	;
	if v1708 != 0 {
		goto L440
	} else {
		goto L441
	}
L440:
	;
	v1711 = v28 + int32(992)
	v1713 = int32(126)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1711+v1708)), 0, 2))) = uint16(v1713)
	v1718 = F_my_delete(m, v1711, int32(0))
	mBase = m.M
	v1719 = m.ExcPending
	if v1719 != 0 {
		goto L1
	} else {
		goto L443
	}
L441:
	;
	goto L442
L442:
	;
	v1721 = v28 + int32(992)
	v1723 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1721+v1708)), 0, 1))) = uint8(v1723)
	v1729 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v1721, int32(511), v1705, v1701, v40, v1723)
	mBase = m.M
	v1730 = m.ExcPending
	if v1730 != 0 {
		goto L1
	} else {
		goto L444
	}
L443:
	;
	goto L442
L444:
	;
	if v1729 != 0 {
		goto L445
	} else {
		goto L446
	}
L445:
	;
	v1732 = v28 + int32(992)
	v1734 = int32(126)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1732+v1729)), 0, 2))) = uint16(v1734)
	v1739 = F_my_delete(m, v1732, int32(0))
	mBase = m.M
	v1740 = m.ExcPending
	if v1740 != 0 {
		goto L1
	} else {
		goto L448
	}
L446:
	;
	goto L447
L447:
	;
	v1744 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(992)+v1729)), 0, 1))) = uint8(v1744)
	v1746 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v28))+436)))
	switch v1746 {
	case 0:
		goto L449
	case 1:
		goto L451
	case 2:
		goto L450
	default:
		goto L45
	}
L448:
	;
	goto L447
L449:
	;
	v1885 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v28+int32(992), int32(512), v1705, v1706, v42, int32(0))
	mBase = m.M
	v1886 = m.ExcPending
	if v1886 != 0 {
		goto L1
	} else {
		goto L476
	}
L450:
	;
	v1801 = v28 + int32(992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1536, 4))) = v1801
	v1807 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v1801, int32(512), v1705, v1706, v42, int32(0))
	mBase = m.M
	v1808 = m.ExcPending
	if v1808 != 0 {
		goto L1
	} else {
		goto L459
	}
L451:
	;
	v1751 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v28+int32(992), int32(512), v1705, v1706, v42, int32(0))
	mBase = m.M
	v1752 = m.ExcPending
	if v1752 != 0 {
		goto L1
	} else {
		goto L452
	}
L452:
	;
	v1754 = v28 + int32(992)
	v1756 = int32(45)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1751+v1754)), 0, 2))) = uint16(v1756)
	v1761 = F_my_delete(m, v1754, int32(48))
	mBase = m.M
	v1762 = m.ExcPending
	if v1762 != 0 {
		goto L1
	} else {
		goto L453
	}
L453:
	;
	v1767 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v28+int32(992), int32(512), v1705, v1701, v40, int32(0))
	mBase = m.M
	v1768 = m.ExcPending
	if v1768 != 0 {
		goto L1
	} else {
		goto L454
	}
L454:
	;
	v1770 = v28 + int32(992)
	v1772 = int32(45)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1767+v1770)), 0, 2))) = uint16(v1772)
	v1777 = F_my_delete(m, v1770, int32(48))
	mBase = m.M
	v1778 = m.ExcPending
	if v1778 != 0 {
		goto L1
	} else {
		goto L455
	}
L455:
	;
	v1779 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1536, 1))) = uint8(v1779)
	v1782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v1787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
	v1793 = F_my_pwrite(m, v1782, v28+int32(1536), int32(1), base.I64_extend_i32_u(v1787*v100+int32(2)), int32(20))
	mBase = m.M
	v1794 = m.ExcPending
	if v1794 != 0 {
		goto L1
	} else {
		goto L456
	}
L456:
	;
	if v1793 != 0 {
		goto L45
	} else {
		goto L457
	}
L457:
	;
	v1796 = *(*int32)(unsafe.Add(mBase, _consts[270]))
	v1798 = F_my_sync(m, v1796, int32(16))
	mBase = m.M
	v1799 = m.ExcPending
	if v1799 != 0 {
		goto L1
	} else {
		goto L458
	}
L458:
	;
	goto L45
L459:
	;
	v1810 = v28 + int32(992)
	v1812 = int32(45)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1807+v1810)), 0, 2))) = uint16(v1812)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1540, 4))) = v1807 + int32(1)
	v1820 = F_access(m, v1810, int32(0))
	mBase = m.M
	v1821 = m.ExcPending
	if v1821 != 0 {
		goto L1
	} else {
		goto L460
	}
L460:
	;
	if v1820 == int32(0) {
		goto L461
	} else {
		goto L462
	}
L461:
	;
	F__Z27sql_restore_definition_filePK25st_mysql_const_lex_string(m, v28+int32(1536))
	mBase = m.M
	v1827 = m.ExcPending
	if v1827 != 0 {
		goto L1
	} else {
		goto L464
	}
L462:
	;
	goto L463
L463:
	;
	v1832 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v28+int32(992), int32(512), v1705, v1701, v40, int32(0))
	mBase = m.M
	v1833 = m.ExcPending
	if v1833 != 0 {
		goto L1
	} else {
		goto L465
	}
L464:
	;
	goto L463
L465:
	;
	v1835 = v28 + int32(992)
	v1836 = v1832 + v1835
	v1837 = int32(45)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1836)), 0, 2))) = uint16(v1837)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+1540)) = v1832 + int32(1)
	v1845 = F_access(m, v1835, int32(0))
	mBase = m.M
	v1846 = m.ExcPending
	if v1846 != 0 {
		goto L1
	} else {
		goto L467
	}
L466:
	;
	v1860 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2088, 1))) = uint8(v1860)
	v1863 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v1868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
	v1874 = F_my_pwrite(m, v1863, v28+int32(2088), int32(1), base.I64_extend_i32_u(v1868*v100+int32(2)), int32(20))
	mBase = m.M
	v1875 = m.ExcPending
	if v1875 != 0 {
		goto L1
	} else {
		goto L473
	}
L467:
	;
	if v1845 == int32(0) {
		goto L468
	} else {
		goto L469
	}
L468:
	;
	F__Z27sql_restore_definition_filePK25st_mysql_const_lex_string(m, v28+int32(1536))
	mBase = m.M
	v1852 = m.ExcPending
	if v1852 != 0 {
		goto L1
	} else {
		goto L471
	}
L469:
	;
	goto L470
L470:
	;
	v1853 = int32(0)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v1836)))) = uint8(v1853)
	v1858 = F_my_delete(m, v28+int32(992), int32(48))
	mBase = m.M
	v1859 = m.ExcPending
	if v1859 != 0 {
		goto L1
	} else {
		goto L472
	}
L471:
	;
	goto L466
L472:
	;
	goto L466
L473:
	;
	if v1874 != 0 {
		goto L45
	} else {
		goto L474
	}
L474:
	;
	v1877 = *(*int32)(unsafe.Add(mBase, _consts[270]))
	v1879 = F_my_sync(m, v1877, int32(16))
	mBase = m.M
	v1880 = m.ExcPending
	if v1880 != 0 {
		goto L1
	} else {
		goto L475
	}
L475:
	;
	goto L45
L476:
	;
	v1890 = F_my_delete(m, v28+int32(992), int32(48))
	mBase = m.M
	v1891 = m.ExcPending
	if v1891 != 0 {
		goto L1
	} else {
		goto L477
	}
L477:
	;
	v1896 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v28+int32(992), int32(512), v1705, v1701, v40, int32(0))
	mBase = m.M
	v1897 = m.ExcPending
	if v1897 != 0 {
		goto L1
	} else {
		goto L478
	}
L478:
	;
	v1901 = F_my_delete(m, v28+int32(992), int32(48))
	mBase = m.M
	v1902 = m.ExcPending
	if v1902 != 0 {
		goto L1
	} else {
		goto L479
	}
L479:
	;
	v1903 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1536, 1))) = uint8(v1903)
	v1906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v1911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
	v1917 = F_my_pwrite(m, v1906, v28+int32(1536), int32(1), base.I64_extend_i32_u(v1911*v100+int32(2)), int32(20))
	mBase = m.M
	v1918 = m.ExcPending
	if v1918 != 0 {
		goto L1
	} else {
		goto L480
	}
L480:
	;
	if v1917 != 0 {
		goto L45
	} else {
		goto L481
	}
L481:
	;
	v1920 = *(*int32)(unsafe.Add(mBase, _consts[270]))
	v1922 = F_my_sync(m, v1920, int32(16))
	mBase = m.M
	v1923 = m.ExcPending
	if v1923 != 0 {
		goto L1
	} else {
		goto L482
	}
L482:
	;
	goto L45
L483:
	;
	if v1930 == int32(0) {
		goto L484
	} else {
		goto L485
	}
L484:
	;
	v1934 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+360))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+160)) = v1934
	F_my_error(m, int32(1286), int32(64), v28+int32(160))
	mBase = m.M
	v1941 = m.ExcPending
	if v1941 != 0 {
		goto L1
	} else {
		goto L487
	}
L485:
	;
	goto L486
L486:
	;
	v1944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1930+int32(36))), 0, 4)))
	if v1944 != 0 {
		goto L489
	} else {
		goto L490
	}
L487:
	;
	goto L45
L488:
	;
	v1958 = m.T0[v1945].(func(*base.Module, int32, int32, int32) int32)(m, v1944, int32(0), v28+int32(284))
	mBase = m.M
	v1959 = m.ExcPending
	if v1959 != 0 {
		goto L1
	} else {
		goto L494
	}
L489:
	;
	v1945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1944)), 104, 4)))
	if v1945 != 0 {
		goto L488
	} else {
		goto L492
	}
L490:
	;
	goto L491
L491:
	;
	v1947 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+360))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+176)) = v1947
	F_my_error(m, int32(4182), int32(64), v28+int32(176))
	mBase = m.M
	v1954 = m.ExcPending
	if v1954 != 0 {
		goto L1
	} else {
		goto L493
	}
L492:
	;
	goto L491
L493:
	;
	goto L45
L494:
	;
	if v1958 == int32(0) {
		goto L45
	} else {
		goto L495
	}
L495:
	;
	v1962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1958)), 0, 4)))
	v1963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1962)), 700, 4)))
	v1964 = m.T0[v1963].(func(*base.Module, int32) int64)(m, v1958)
	mBase = m.M
	v1965 = m.ExcPending
	if v1965 != 0 {
		goto L1
	} else {
		goto L496
	}
L496:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1958)), 16, 8))) = v1964
	v1967 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1958)), 112, 4)))
	v1968 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v28))+424)))
	if v1968&int32(16) != 0 {
		goto L497
	} else {
		goto L498
	}
L497:
	;
	v1971 = v1967
	goto L499
L498:
	;
	v1971 = v189
	goto L499
L499:
	;
	v1972 = int32(0)
	v1974 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v28))+436)))
	switch v1974 {
	case 0:
		goto L502
	case 1:
		goto L514
	case 2:
		goto L512
	case 3:
		v1994 = v1972
		v1995 = v1972
		goto L511
	case 4:
		goto L513
	case 5:
		goto L503
	case 6:
		goto L510
	case 7:
		goto L509
	case 8:
		goto L507
	case 9:
		goto L506
	case 10:
		goto L504
	default:
		goto L500
	}
L500:
	;
	v2590 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1958))))
	v2591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2590)), 16, 4)))
	m.T0[v2591].(func(*base.Module, int32))(m, v1958)
	mBase = m.M
	v2593 = m.ExcPending
	if v2593 != 0 {
		goto L1
	} else {
		goto L641
	}
L501:
	;
	F__ZL12update_phasejh(m, v100, int32(255))
	mBase = m.M
	v2580 = m.ExcPending
	if v2580 != 0 {
		goto L1
	} else {
		goto L640
	}
L502:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+224)) = int32(27401568)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+228)) = int32(0)
	v2492 = v28 + int32(992)
	v2493 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+368))
	v2498 = m.G0
	v2500 = v2498 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2500)), 12, 4))) = v28 + int32(224)
	if v2493 != 0 {
		goto L619
	} else {
		goto L620
	}
L503:
	;
	if v1971 != 0 {
		goto L613
	} else {
		goto L614
	}
L504:
	;
	v2372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500664, 0, 4)))
	if v2372 == int32(0) {
		goto L598
	} else {
		goto L599
	}
L505:
	;
	v2300 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+328))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+320)) = v2300
	v2302 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+376))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+328)) = v2302
	v2304 = m.G0
	v2306 = v2304 - int32(576)
	m.G0 = v2306
	v2314 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(352))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2306)), 560, 8))) = v2314
	v2318 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(344))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v2306))+552)) = v2318
	v2322 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(376))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2306)), 568, 8))) = v2322
	v2326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(332))), 0, 4)))
	v2327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(328))), 0, 4)))
	v2329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	if v2329 != 0 {
		goto L592
	} else {
		goto L593
	}
L506:
	;
	if v1924&int32(1) == int32(0) {
		goto L504
	} else {
		goto L590
	}
L507:
	;
	if v1924&int32(1) == int32(0) {
		goto L504
	} else {
		goto L587
	}
L508:
	;
	v2251 = int32(8)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v28))+2080)) = uint8(v2251)
	v2254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v2259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
	v2265 = F_my_pwrite(m, v2254, v28+int32(2080), int32(1), base.I64_extend_i32_u(v2259*v100+int32(2)), int32(20))
	mBase = m.M
	v2266 = m.ExcPending
	if v2266 != 0 {
		goto L1
	} else {
		goto L584
	}
L509:
	;
	if v1924&int32(1) == int32(0) {
		goto L568
	} else {
		goto L569
	}
L510:
	;
	v2148 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+352))
	v2149 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+328))
	v2152 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v28+int32(464), int32(512), v2148, v2149, int32(8953159), int32(0))
	mBase = m.M
	v2153 = m.ExcPending
	if v2153 != 0 {
		goto L1
	} else {
		goto L558
	}
L511:
	;
	v1999 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+344))
	v2000 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+320))
	v2003 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v28+int32(464), int32(512), v1999, v2000, int32(27401568), int32(0))
	mBase = m.M
	v2004 = m.ExcPending
	if v2004 != 0 {
		goto L1
	} else {
		goto L518
	}
L512:
	;
	v1994 = int32(1)
	v1995 = v1972
	goto L511
L513:
	;
	v1994 = v1972
	v1995 = int32(1)
	goto L511
L514:
	;
	F__Z14quick_rm_tableP3THDP10handlertonPK25st_mysql_const_lex_stringS5_jPKc(m, l0, v1971, v28+int32(1536), v28+int32(2088), int32(23), int32(0))
	mBase = m.M
	v1982 = m.ExcPending
	if v1982 != 0 {
		goto L1
	} else {
		goto L515
	}
L515:
	;
	if v1924&int32(1) != 0 {
		goto L501
	} else {
		goto L516
	}
L516:
	;
	F__ZL20execute_rename_tableP3THDP16st_ddl_log_entryP7handlerPK25st_mysql_const_lex_stringS7_S7_S7_jPcS8_(m, l0, v190, v48, v52, v48, v46, int32(1), v28+int32(464), v28+int32(992))
	mBase = m.M
	v1991 = m.ExcPending
	if v1991 != 0 {
		goto L1
	} else {
		goto L517
	}
L517:
	;
	goto L501
L518:
	;
	v2008 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+352))
	v2009 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+328))
	v2012 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v28+int32(992), int32(512), v2008, v2009, int32(27401568), int32(0))
	mBase = m.M
	v2013 = m.ExcPending
	if v2013 != 0 {
		goto L1
	} else {
		goto L519
	}
L519:
	;
	if v2012 == int32(0) {
		goto L520
	} else {
		goto L521
	}
L520:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+192)) = int32(8666112)
	F_my_error(m, int32(1815), int32(0), v28+int32(192))
	mBase = m.M
	v2023 = m.ExcPending
	if v2023 != 0 {
		goto L1
	} else {
		goto L523
	}
L521:
	;
	goto L522
L522:
	;
	v2027 = F_access(m, v28+int32(464), int32(0))
	mBase = m.M
	v2028 = m.ExcPending
	if v2028 != 0 {
		goto L1
	} else {
		goto L524
	}
L523:
	;
	goto L500
L524:
	;
	if v2027 != 0 {
		goto L525
	} else {
		goto L526
	}
L525:
	;
	v2127 = v1994
	goto L527
L526:
	;
	v2032 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402648, 0, 4)))
	v2035 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(992)+(v2012-v2032))), 0, 1))) = uint8(v2035)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+2084)) = int32(16)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+2080)) = v28 + int32(384)
	if v1995 != 0 {
		goto L529
	} else {
		goto L530
	}
L527:
	;
	if v2127 == int32(0) {
		goto L508
	} else {
		goto L555
	}
L528:
	;
	v2103 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v28))+436)))
	if v2103 != int32(2) {
		goto L550
	} else {
		goto L551
	}
L529:
	;
	v2058 = v2032
	goto L531
L530:
	;
	v2042 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 292, 4)))
	if v1994|base.B2i32(v2042 == int32(0)) != 0 {
		goto L528
	} else {
		goto L532
	}
L531:
	;
	v2061 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(464)+(v2003-v2058))), 0, 1))) = uint8(v2061)
	v2065 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1967)), 116, 4)))
	v2066 = m.T0[v2065].(func(*base.Module, int32, int32) int32)(m, v1967, v28+int32(464))
	mBase = m.M
	v2067 = m.ExcPending
	if v2067 != 0 {
		goto L1
	} else {
		goto L535
	}
L532:
	;
	v2050 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+408))
	v2051 = m.T0[v2042].(func(*base.Module, int32, int32, int32, int64) int32)(m, v189, v28+int32(992), v28+int32(2080), v2050)
	mBase = m.M
	v2052 = m.ExcPending
	if v2052 != 0 {
		goto L1
	} else {
		goto L533
	}
L533:
	;
	if v2051 == int32(0) {
		goto L528
	} else {
		goto L534
	}
L534:
	;
	v2056 = *(*int32)(unsafe.Add(mBase, _consts[931]))
	v2058 = v2056
	goto L531
L535:
	;
	if v2066 <= int32(1145) {
		goto L540
	} else {
		goto L541
	}
L536:
	;
	v2091 = v28 + int32(464)
	v2093 = *(*int32)(unsafe.Add(mBase, _consts[931]))
	v2096 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2091+(v2003-v2093))), 0, 1))) = uint8(v2096)
	v2101 = F_my_delete(m, v2091, int32(48))
	mBase = m.M
	v2102 = m.ExcPending
	if v2102 != 0 {
		goto L1
	} else {
		goto L549
	}
L537:
	;
	goto L536
L538:
	;
	goto L537
L539:
	;
	if v2066 != int32(6) {
		goto L538
	} else {
		goto L547
	}
L540:
	;
	switch v2066 - int32(29) {
	case 0, 15:
		goto L537
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto L538
	default:
		goto L543
	}
L541:
	;
	goto L542
L542:
	;
	if v2066 == int32(1146) {
		goto L537
	} else {
		goto L544
	}
L543:
	;
	switch v2066 - int32(138) {
	case 0, 17:
		goto L537
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto L538
	default:
		goto L539
	}
L544:
	;
	if v2066 == int32(1347) {
		goto L537
	} else {
		goto L545
	}
L545:
	;
	if v2066 != int32(1932) {
		goto L538
	} else {
		goto L546
	}
L546:
	;
	goto L537
L547:
	;
	v2084 = F__my_thread_var(m)
	mBase = m.M
	v2085 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2084)), 0, 4)))
	if v2085 == int32(44) {
		goto L537
	} else {
		goto L548
	}
L548:
	;
	goto L538
L549:
	;
	goto L501
L550:
	;
	F__ZL12update_phasejh(m, v100, int32(2))
	mBase = m.M
	v2108 = m.ExcPending
	if v2108 != 0 {
		goto L1
	} else {
		goto L553
	}
L551:
	;
	goto L552
L552:
	;
	v2110 = v28 + int32(992)
	v2112 = *(*int32)(unsafe.Add(mBase, _consts[931]))
	v2115 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2110+(v2012-v2112))), 0, 1))) = uint8(v2115)
	v2122 = F_my_rename(m, v28+int32(464), v2110, int32(16))
	mBase = m.M
	v2123 = m.ExcPending
	if v2123 != 0 {
		goto L1
	} else {
		goto L554
	}
L553:
	;
	goto L552
L554:
	;
	v2127 = int32(1)
	goto L527
L555:
	;
	if v1924&int32(1) == int32(0) {
		goto L508
	} else {
		goto L556
	}
L556:
	;
	v2134 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+328))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+320)) = v2134
	F__ZL20execute_rename_tableP3THDP16st_ddl_log_entryP7handlerPK25st_mysql_const_lex_stringS7_S7_S7_jPcS8_(m, l0, v190, v54, v28+int32(320), v54, v52, int32(0), v28+int32(464), v28+int32(992))
	mBase = m.M
	v2144 = m.ExcPending
	if v2144 != 0 {
		goto L1
	} else {
		goto L557
	}
L557:
	;
	goto L508
L558:
	;
	v2157 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+344))
	v2158 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+320))
	v2161 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v28+int32(992), int32(512), v2157, v2158, int32(8953159), int32(0))
	mBase = m.M
	v2162 = m.ExcPending
	if v2162 != 0 {
		goto L1
	} else {
		goto L559
	}
L559:
	;
	v2164 = v28 + int32(464)
	v2165 = F_strlen(m, v2164)
	mBase = m.M
	v2166 = v2165 + v2164
	goto L560
L560:
	;
	if v1967 != 0 {
		goto L561
	} else {
		goto L562
	}
L561:
	;
	v2169 = F__ZL18execute_drop_tableP3THDP10handlertonPK25st_mysql_const_lex_stringS5_PKc(m, l0, v1967, v48, v46, v28+int32(464))
	mBase = m.M
	v2170 = m.ExcPending
	if v2170 != 0 {
		goto L1
	} else {
		goto L564
	}
L562:
	;
	goto L563
L563:
	;
	v2172 = F___stpcpy(m, v2166, int32(27401568))
	mBase = m.M
	goto L565
L564:
	;
	goto L563
L565:
	;
	v2176 = F_my_delete(m, v28+int32(464), int32(48))
	mBase = m.M
	v2177 = m.ExcPending
	if v2177 != 0 {
		goto L1
	} else {
		goto L566
	}
L566:
	;
	v2178 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2166)), 0, 1))) = uint8(v2178)
	F__ZL12update_phasejh(m, v100, int32(7))
	mBase = m.M
	v2182 = m.ExcPending
	if v2182 != 0 {
		goto L1
	} else {
		goto L567
	}
L567:
	;
	goto L509
L568:
	;
	F__ZL20execute_rename_tableP3THDP16st_ddl_log_entryP7handlerPK25st_mysql_const_lex_stringS7_S7_S7_jPcS8_(m, l0, v190, v54, v28+int32(320), v48, v46, int32(1), v28+int32(464), v28+int32(992))
	mBase = m.M
	v2196 = m.ExcPending
	if v2196 != 0 {
		goto L1
	} else {
		goto L571
	}
L569:
	;
	goto L570
L570:
	;
	F__ZL20execute_rename_tableP3THDP16st_ddl_log_entryP7handlerPK25st_mysql_const_lex_stringS7_S7_S7_jPcS8_(m, l0, v190, v54, v28+int32(320), v54, v52, int32(1), v28+int32(464), v28+int32(992))
	mBase = m.M
	v2244 = m.ExcPending
	if v2244 != 0 {
		goto L1
	} else {
		goto L583
	}
L571:
	;
	v2200 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+352))
	v2201 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+376))
	v2204 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v28+int32(464), int32(512), v2200, v2201, int32(8953159), int32(3))
	mBase = m.M
	v2205 = m.ExcPending
	if v2205 != 0 {
		goto L1
	} else {
		goto L572
	}
L572:
	;
	if v1967 != 0 {
		goto L573
	} else {
		goto L574
	}
L573:
	;
	v2208 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v28))+424)))
	if v2208&int32(2) != 0 {
		goto L576
	} else {
		goto L577
	}
L574:
	;
	goto L575
L575:
	;
	v2230 = F___stpcpy(m, v28+int32(464)+v2204, int32(27401568))
	mBase = m.M
	goto L581
L576:
	;
	v2214 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+352))
	v2215 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+328))
	v2218 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v28+int32(992), int32(512), v2214, v2215, int32(8953159), int32(0))
	mBase = m.M
	v2219 = m.ExcPending
	if v2219 != 0 {
		goto L1
	} else {
		goto L579
	}
L577:
	;
	v2222 = v28 + int32(464)
	goto L578
L578:
	;
	v2223 = F__ZL18execute_drop_tableP3THDP10handlertonPK25st_mysql_const_lex_stringS5_PKc(m, l0, v1967, v48, v46, v2222)
	mBase = m.M
	v2224 = m.ExcPending
	if v2224 != 0 {
		goto L1
	} else {
		goto L580
	}
L579:
	;
	v2222 = v28 + int32(992)
	goto L578
L580:
	;
	goto L575
L581:
	;
	v2234 = F_my_delete(m, v28+int32(464), int32(48))
	mBase = m.M
	v2235 = m.ExcPending
	if v2235 != 0 {
		goto L1
	} else {
		goto L582
	}
L582:
	;
	goto L508
L583:
	;
	goto L508
L584:
	;
	if v2265 != 0 {
		goto L507
	} else {
		goto L585
	}
L585:
	;
	v2268 = *(*int32)(unsafe.Add(mBase, _consts[270]))
	v2270 = F_my_sync(m, v2268, int32(16))
	mBase = m.M
	v2271 = m.ExcPending
	if v2271 != 0 {
		goto L1
	} else {
		goto L586
	}
L586:
	;
	goto L507
L587:
	;
	F__ZL15rename_triggersP3THDP16st_ddl_log_entryb(m, l0, v28+int32(320), int32(1))
	mBase = m.M
	v2286 = m.ExcPending
	if v2286 != 0 {
		goto L1
	} else {
		goto L588
	}
L588:
	;
	F__ZL12update_phasejh(m, v100, int32(9))
	mBase = m.M
	v2289 = m.ExcPending
	if v2289 != 0 {
		goto L1
	} else {
		goto L589
	}
L589:
	;
	goto L505
L590:
	;
	goto L505
L591:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2306))+548)) = v2345
	F__Z27rename_table_in_stat_tablesP3THDPK25st_mysql_const_lex_stringS3_S3_S3_(m, l0, v2306+int32(560), v2306+int32(544), v2306+int32(552), v2306+int32(568))
	mBase = m.M
	v2356 = m.ExcPending
	if v2356 != 0 {
		goto L1
	} else {
		goto L596
	}
L592:
	;
	v2331 = v2306 + int32(16)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2306))+544)) = v2331
	v2334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v2336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406124, 0, 4)))
	v2342 = F__Z10strconvertPK15charset_info_stPKcmS1_PcmPj(m, v2334, v2327, v2326, v2336, v2331, int32(512), v2306+int32(12))
	mBase = m.M
	v2343 = m.ExcPending
	if v2343 != 0 {
		goto L1
	} else {
		goto L595
	}
L593:
	;
	goto L594
L594:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2306))+544)) = v2327
	v2345 = v2326
	goto L591
L595:
	;
	v2345 = v2342
	goto L591
L596:
	;
	m.G0 = v2306 + int32(576)
	F__ZL12update_phasejh(m, v100, int32(9))
	mBase = m.M
	v2362 = m.ExcPending
	if v2362 != 0 {
		goto L1
	} else {
		goto L597
	}
L597:
	;
	goto L504
L598:
	;
	*(*int32)(unsafe.Add(mBase, _consts[953])) = int32(0)
	v2460 = int32(255)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v28))+2080)) = uint8(v2460)
	v2463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v2468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
	v2474 = F_my_pwrite(m, v2463, v28+int32(2080), int32(1), base.I64_extend_i32_u(v2468*v100+int32(2)), int32(20))
	mBase = m.M
	v2475 = m.ExcPending
	if v2475 != 0 {
		goto L1
	} else {
		goto L610
	}
L599:
	;
	v2376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	if v2376 == int32(1) {
		goto L598
	} else {
		goto L600
	}
L600:
	;
	v2380 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27500912, 0, 8)))
	if v2380 == int64(0) {
		goto L601
	} else {
		goto L602
	}
L601:
	;
	v2383 = int32(27406276)
	v2384 = F___pthread_mutex_lock(m, v2383)
	mBase = m.M
	v2385 = int32(27464208)
	v2387 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27464208, 0, 8)))
	*(*int64)(unsafe.Add(mBase, _consts[474])) = v2387 + int64(1)
	v2392 = F___pthread_mutex_unlock(m, v2383)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, _consts[954])) = v2387
	v2395 = v2387
	goto L603
L602:
	;
	v2395 = v2380
	goto L603
L603:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[937]))) = v2395
	v2398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500904, 0, 4)))
	v2399 = m.G0
	v2401 = v2399 - int32(16)
	m.G0 = v2401
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2401)), 8, 8))) = v2395
	v2405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v2406 = int32(8)
	v2410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
	v2416 = F_my_pwrite(m, v2405, v2401+v2406, v2406, base.I64_extend_i32_u(v2410*v2398+int32(10)), int32(20))
	mBase = m.M
	v2417 = m.ExcPending
	if v2417 != 0 {
		goto L1
	} else {
		goto L604
	}
L604:
	;
	if v2416 == int32(0) {
		goto L605
	} else {
		goto L606
	}
L605:
	;
	v2421 = *(*int32)(unsafe.Add(mBase, _consts[270]))
	v2423 = F_my_sync(m, v2421, int32(16))
	mBase = m.M
	v2424 = m.ExcPending
	if v2424 != 0 {
		goto L1
	} else {
		goto L608
	}
L606:
	;
	goto L607
L607:
	;
	v2425 = int32(16)
	m.G0 = v2401 + v2425
	v2429 = F___pthread_mutex_unlock(m, int32(27500920))
	mBase = m.M
	v2430 = *(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+100))
	v2432 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27500684, 0, 8)))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+100)) = v2432
	v2434 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[406])))
	v2435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2434)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2434))+32)) = v2435 | v2425
	v2439 = int32(1)
	v2441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500660, 0, 4)))
	v2443 = *(*int32)(unsafe.Add(mBase, _consts[953]))
	v2445 = int32(0)
	v2447 = F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m, l0, v2439, v2441, v2443, v2439, v2445, v2445)
	mBase = m.M
	v2448 = m.ExcPending
	if v2448 != 0 {
		goto L1
	} else {
		goto L609
	}
L608:
	;
	goto L607
L609:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+100)) = v2430
	*(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[937]))) = int64(0)
	v2453 = F___pthread_mutex_lock(m, int32(27500920))
	mBase = m.M
	goto L598
L610:
	;
	if v2474 != 0 {
		goto L500
	} else {
		goto L611
	}
L611:
	;
	v2477 = *(*int32)(unsafe.Add(mBase, _consts[270]))
	v2479 = F_my_sync(m, v2477, int32(16))
	mBase = m.M
	v2480 = m.ExcPending
	if v2480 != 0 {
		goto L1
	} else {
		goto L612
	}
L612:
	;
	goto L500
L613:
	;
	v2481 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+368))
	v2482 = F__ZL18execute_drop_tableP3THDP10handlertonPK25st_mysql_const_lex_stringS5_PKc(m, l0, v1971, v48, v46, v2481)
	mBase = m.M
	v2483 = m.ExcPending
	if v2483 != 0 {
		goto L1
	} else {
		goto L616
	}
L614:
	;
	goto L615
L615:
	;
	F__ZL12update_phasejh(m, v100, int32(0))
	mBase = m.M
	v2486 = m.ExcPending
	if v2486 != 0 {
		goto L1
	} else {
		goto L617
	}
L616:
	;
	goto L615
L617:
	;
	goto L502
L618:
	;
	v2528 = F_my_delete(m, v28+int32(992), int32(48))
	mBase = m.M
	v2529 = m.ExcPending
	if v2529 != 0 {
		goto L1
	} else {
		goto L628
	}
L619:
	;
	v2502 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v2500))+12))
	v2503 = v2492
	v2504 = v2493
	v2505 = v2502
	goto L622
L620:
	;
	v2518 = v2492
	goto L621
L621:
	;
	v2523 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2518)), 0, 1))) = uint8(v2523)
	goto L618
L622:
	;
	v2508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2504)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2503)), 0, 1))) = uint8(v2508)
	if v2508 != 0 {
		goto L624
	} else {
		goto L625
	}
L623:
	;
	v2518 = v2503
	goto L621
L624:
	;
	v2510 = int32(1)
	v2503 = v2503 + v2510
	v2504 = v2504 + v2510
	goto L622
L625:
	;
	goto L626
L626:
	;
	v2515 = v2505 + int32(4)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2500))+12)) = v2515
	v2517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2505)), 0, 4)))
	if v2517 != 0 {
		v2504 = v2517
		v2505 = v2515
		goto L622
	} else {
		goto L627
	}
L627:
	;
	goto L623
L628:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+208)) = int32(8536183)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+212)) = int32(0)
	v2535 = v28 + int32(992)
	v2536 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+368))
	v2541 = m.G0
	v2543 = v2541 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2543)), 12, 4))) = v28 + int32(208)
	if v2536 != 0 {
		goto L630
	} else {
		goto L631
	}
L629:
	;
	v2571 = F_my_delete(m, v28+int32(992), int32(48))
	mBase = m.M
	v2572 = m.ExcPending
	if v2572 != 0 {
		goto L1
	} else {
		goto L639
	}
L630:
	;
	v2545 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v2543))+12))
	v2546 = v2535
	v2547 = v2536
	v2548 = v2545
	goto L633
L631:
	;
	v2561 = v2535
	goto L632
L632:
	;
	v2566 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2561)), 0, 1))) = uint8(v2566)
	goto L629
L633:
	;
	v2551 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2547)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2546)), 0, 1))) = uint8(v2551)
	if v2551 != 0 {
		goto L635
	} else {
		goto L636
	}
L634:
	;
	v2561 = v2546
	goto L632
L635:
	;
	v2553 = int32(1)
	v2546 = v2546 + v2553
	v2547 = v2547 + v2553
	goto L633
L636:
	;
	goto L637
L637:
	;
	v2558 = v2548 + int32(4)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2543))+12)) = v2558
	v2560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2548)), 0, 4)))
	if v2560 != 0 {
		v2547 = v2560
		v2548 = v2558
		goto L633
	} else {
		goto L638
	}
L638:
	;
	goto L634
L639:
	;
	goto L501
L640:
	;
	goto L500
L641:
	;
	goto L45
L642:
	;
	v2596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500668, 0, 4)))
	v2598 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+408))
	v2600 = v2598 + int32(1)
	if base.Ui32(v2600) <= base.Ui32(v2596) {
		goto L645
	} else {
		goto L646
	}
L643:
	;
	goto L644
L644:
	;
	v2623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500668, 0, 4)))
	v2624 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+380))
	v2626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500664, 0, 4)))
	if base.Ui32(v2623) < base.Ui32(v2624+v2626) {
		goto L654
	} else {
		goto L655
	}
L645:
	;
	v2602 = v2596
	goto L647
L646:
	;
	v2602 = int32(0)
	goto L647
L647:
	;
	if v2602 == int32(0) {
		goto L648
	} else {
		goto L649
	}
L648:
	;
	v2606 = F__ZN13Binary_string10real_allocEm(m, int32(27500660), v2600)
	mBase = m.M
	v2607 = m.ExcPending
	if v2607 != 0 {
		goto L1
	} else {
		goto L651
	}
L649:
	;
	goto L650
L650:
	;
	v2610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500680, 0, 4))) = v2610
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500664, 0, 4))) = int32(0)
	v2616 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+344))
	v2617 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+348))
	v2618 = F__ZN13Binary_string4copyEPKcm(m, int32(27500684), v2616, v2617)
	mBase = m.M
	v2619 = m.ExcPending
	if v2619 != 0 {
		goto L1
	} else {
		goto L653
	}
L651:
	;
	if v2606 != 0 {
		goto L45
	} else {
		goto L652
	}
L652:
	;
	goto L650
L653:
	;
	goto L644
L654:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+240)) = int32(8590468)
	v2632 = int32(0)
	*(*int32)(unsafe.Add(mBase, _consts[953])) = v2632
	F_my_error(m, int32(1815), v2632, v28+int32(240))
	mBase = m.M
	v2639 = m.ExcPending
	if v2639 != 0 {
		goto L1
	} else {
		goto L657
	}
L655:
	;
	goto L656
L656:
	;
	v2640 = int32(27500660)
	v2641 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+376))
	v2644 = v2624 + int32(1)
	if v2644 != 0 {
		goto L659
	} else {
		goto L660
	}
L657:
	;
	goto L45
L658:
	;
	goto L45
L659:
	;
	v2645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500660, 0, 4)))
	v2646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500660, 4, 4)))
	base.MemoryCopy(m, v2645+v2646, v2641, v2644)
	goto L661
L660:
	;
	goto L661
L661:
	;
	v2649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500660, 4, 4)))
	*(*int32)(unsafe.Add(mBase, _consts[953])) = v2649 + v2624
	goto L658
L662:
	;
	goto L44
L663:
	;
	goto L16
L664:
	;
	v2698 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[437])))
	v2699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2698)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[437]))) = v2699
	goto L665
L665:
	;
	goto L9
L666:
	;
	goto L3
L667:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2719)), 0, 4))) = v2715
	v2721 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[437])))
	v2722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2721)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[437]))) = v2722
	goto L668
L668:
	;
	v2724 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+432))
	v2725 = m.G1
	v2728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2725+int32(368))), 0, 4)))
	goto L669
L669:
	;
	v2729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2728)), 0, 4)))
	if base.Ui32(v2724) <= base.Ui32(int32(17)) {
		goto L670
	} else {
		goto L671
	}
L670:
	;
	v2733 = v2724
	goto L672
L671:
	;
	v2733 = int32(0)
	goto L672
L672:
	;
	v2736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2733<<(uint(int32(2))%32))), 18631168, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+8)) = v2736
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+4)) = v58
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v28)))) = v2729
	F__Z15sql_print_errorPKcz(m, int32(8907867), v28)
	mBase = m.M
	v2742 = m.ExcPending
	if v2742 != 0 {
		goto L1
	} else {
		goto L673
	}
L673:
	;
	goto L3
L674:
	;
	m.G0 = v28 + int32(2096)
	return
}
func F__ZL29fts_query_add_word_for_parserP23st_mysql_ftparser_paramPKciP30st_mysql_ftparser_boolean_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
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
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v221 int32
	_ = v221
	var v229 int32
	_ = v229
	v5 = int32(0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	switch v11 - int32(1) {
	case 0:
		goto L6
	case 1:
		goto L5
	case 2:
		goto L4
	case 3:
		goto L7
	default:
		v221 = v5
		goto L2
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8875331), int32(8703855), int32(189))
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L15
	} else {
		goto L87
	}
L2:
	;
	return v221
L3:
	;
	v221 = int32(0)
	goto L2
L4:
	;
	v186 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4))) = v186
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4)))
	if v188 == v186 {
		v200 = v10
		goto L79
	} else {
		goto L80
	}
L5:
	;
	v112 = int32(1)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if base.Ui32(v112) < base.Ui32(v113-int32(5)) {
		v221 = v112
		goto L2
	} else {
		goto L49
	}
L6:
	;
	if base.Ui32(l2-int32(337)) < base.Ui32(int32(-336)) {
		v60 = v5
		goto L11
	} else {
		goto L12
	}
L7:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v14 != int32(4) {
		v221 = v5
		goto L2
	} else {
		goto L8
	}
L8:
	;
	goto L6
L9:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 13, 1))))
	if v68 != 0 {
		goto L28
	} else {
		goto L29
	}
L10:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8576593), int32(8702075), int32(67))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L15
	} else {
		goto L27
	}
L11:
	;
	goto L9
L12:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v21 == int32(37) {
		v60 = v5
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+l2-int32(1))), 0, 1))))
	if v27 == int32(37) {
		v60 = v5
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v32 = F___wrap_calloc(m, int32(1), int32(56))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	return int32(0)
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(2)
	v39 = F___wrap_malloc(m, int32(8))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v43 = F___wrap_malloc(m, l2+int32(1))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4))) = l2
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v39)))) = v43
	if l2 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	base.MemoryCopy(m, v43, l1, l2)
	goto L21
L20:
	;
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4))) = v39
	v50 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v43)), 0, 1))) = uint8(v50)
	v52 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+12))
	v53 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+8))
	if v53 == v50 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+12)) = v32
	v60 = v32
	goto L11
L23:
	;
	if v52 != 0 {
		goto L10
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 36, 4))) = v32
	goto L22
L26:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+8)) = v32
	goto L22
L27:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L28:
	;
	F__Z25fts_ast_term_set_wildcardP14fts_ast_node_t(m, v60)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L15
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v71 == int32(4) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L30
L32:
	;
	F__Z16fts_ast_add_nodeP14fts_ast_node_tS0_(m, v10, v60)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L15
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v79 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l3))+4))
	if int32(0) < v79 {
		v97 = int32(2)
		goto L37
	} else {
		goto L38
	}
L35:
	;
	return int32(0)
L36:
	;
	F__Z16fts_ast_add_nodeP14fts_ast_node_tS0_(m, v10, v60)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L15
	} else {
		goto L48
	}
L37:
	;
	v98 = F__Z24fts_ast_create_node_operPv14fts_ast_oper_t(m, v9, v97)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L15
	} else {
		goto L43
	}
L38:
	;
	if v79 < int32(0) {
		v97 = int32(1)
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v86 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l3))+8))
	if int32(0) < v86 {
		v97 = int32(4)
		goto L37
	} else {
		goto L40
	}
L40:
	;
	if v86 < int32(0) {
		v97 = int32(5)
		goto L37
	} else {
		goto L41
	}
L41:
	;
	v92 = int32(*(*int8)(unsafe.Add(mBase, uint64(uint32(l3))+12)))
	if v92 <= int32(0) {
		goto L36
	} else {
		goto L42
	}
L42:
	;
	v97 = int32(3)
	goto L37
L43:
	;
	if v98 == int32(0) {
		goto L36
	} else {
		goto L44
	}
L44:
	;
	v102 = F__Z24fts_ast_create_node_listPvP14fts_ast_node_t(m, v9, v98)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L15
	} else {
		goto L45
	}
L45:
	;
	F__Z16fts_ast_add_nodeP14fts_ast_node_tS0_(m, v102, v60)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L15
	} else {
		goto L46
	}
L46:
	;
	F__Z16fts_ast_add_nodeP14fts_ast_node_tS0_(m, v10, v102)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L15
	} else {
		goto L47
	}
L47:
	;
	goto L3
L48:
	;
	goto L3
L49:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if int32(0) < v119 {
		v137 = int32(2)
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	if v150 != 0 {
		goto L66
	} else {
		goto L67
	}
L51:
	;
	v138 = F__Z24fts_ast_create_node_operPv14fts_ast_oper_t(m, v9, v137)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L15
	} else {
		goto L59
	}
L52:
	;
	if v119 < int32(0) {
		v137 = int32(1)
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	if int32(0) < v126 {
		v137 = int32(4)
		goto L51
	} else {
		goto L54
	}
L54:
	;
	if v126 < int32(0) {
		v137 = int32(5)
		goto L51
	} else {
		goto L55
	}
L55:
	;
	v132 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
	if v132 <= int32(0) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v149 = v10
	goto L50
L57:
	;
	goto L58
L58:
	;
	v137 = int32(3)
	goto L51
L59:
	;
	if v138 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v149 = v10
	goto L50
L61:
	;
	goto L62
L62:
	;
	v142 = F__Z24fts_ast_create_node_listPvP14fts_ast_node_t(m, v9, v138)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L15
	} else {
		goto L63
	}
L63:
	;
	F__Z16fts_ast_add_nodeP14fts_ast_node_tS0_(m, v10, v142)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L15
	} else {
		goto L64
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 48, 4))) = v10
	v147 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 52, 1))) = uint8(v147)
	v149 = v142
	goto L50
L65:
	;
	F__Z16fts_ast_add_nodeP14fts_ast_node_tS0_(m, v149, v177)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L15
	} else {
		goto L78
	}
L66:
	;
	v153 = F___wrap_calloc(m, int32(1), int32(56))
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L15
	} else {
		goto L70
	}
L67:
	;
	goto L68
L68:
	;
	v173 = F__Z31fts_ast_create_node_subexp_listPvP14fts_ast_node_t(m, v9, int32(0))
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L15
	} else {
		goto L77
	}
L69:
	;
	v177 = v153
	goto L65
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 8, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v153)))) = int32(4)
	v159 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+12))
	v160 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+8))
	if v160 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8576593), int32(8702075), int32(67))
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L15
	} else {
		goto L76
	}
L72:
	;
	if v159 != 0 {
		goto L71
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 36, 4))) = v153
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+12)) = v153
	goto L69
L75:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+8)) = v153
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+12)) = v153
	goto L69
L76:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L77:
	;
	v177 = v173
	goto L65
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 48, 4))) = v149
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+24)) = v177
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+28)) = v182 + int32(1)
	goto L3
L79:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+24)) = v200
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
	if v203 <= int32(0) {
		v221 = int32(1)
		goto L2
	} else {
		goto L86
	}
L80:
	;
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 52, 1))))
	if v191 != int32(1) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v200 = v188
	goto L79
L82:
	;
	goto L83
L83:
	;
	v194 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v188))+48))
	if v194 == int32(0) {
		goto L1
	} else {
		goto L84
	}
L84:
	;
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 52, 1))))
	if v197 == int32(1) {
		goto L1
	} else {
		goto L85
	}
L85:
	;
	v200 = v194
	goto L79
L86:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+28)) = v203 - int32(1)
	goto L3
L87:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL29rbt_remove_node_and_rebalanceP8ib_rbt_tP13ib_rbt_node_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v246 int32
	_ = v246
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v299 int32
	_ = v299
	var v305 int32
	_ = v305
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v326 int32
	_ = v326
	var v334 int32
	_ = v334
	var v339 int32
	_ = v339
	var v344 int32
	_ = v344
	var v349 int32
	_ = v349
	var v354 int32
	_ = v354
	var v359 int32
	_ = v359
	var v364 int32
	_ = v364
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	var v379 int32
	_ = v379
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v11 == v12 {
		goto L12
	} else {
		goto L13
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8576496), int32(8702624), int32(655))
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L36
	} else {
		goto L137
	}
L2:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8791430), int32(8702624), int32(646))
	mBase = m.M
	v374 = m.ExcPending
	if v374 != 0 {
		goto L36
	} else {
		goto L136
	}
L3:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8576496), int32(8702624), int32(633))
	mBase = m.M
	v369 = m.ExcPending
	if v369 != 0 {
		goto L36
	} else {
		goto L135
	}
L4:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8576496), int32(8702624), int32(622))
	mBase = m.M
	v364 = m.ExcPending
	if v364 != 0 {
		goto L36
	} else {
		goto L134
	}
L5:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8576496), int32(8702624), int32(595))
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L36
	} else {
		goto L133
	}
L6:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8791466), int32(8702624), int32(587))
	mBase = m.M
	v354 = m.ExcPending
	if v354 != 0 {
		goto L36
	} else {
		goto L132
	}
L7:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8576496), int32(8702624), int32(574))
	mBase = m.M
	v349 = m.ExcPending
	if v349 != 0 {
		goto L36
	} else {
		goto L131
	}
L8:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8576496), int32(8702624), int32(562))
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L36
	} else {
		goto L130
	}
L9:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8826259), int32(8702624), int32(471))
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L36
	} else {
		goto L129
	}
L10:
	;
	v98 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+12)) = v98
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8)) = v98
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4)) = v98
	if v93 == int32(1) {
		goto L47
	} else {
		goto L48
	}
L11:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
	if l1 == v80 {
		goto L42
	} else {
		goto L43
	}
L12:
	;
	v78 = v10
	goto L11
L13:
	;
	goto L14
L14:
	;
	if v10 == v12 {
		v78 = v11
		goto L11
	} else {
		goto L15
	}
L15:
	;
	v18 = v10
	goto L16
L16:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	if v24 != v12 {
		v18 = v24
		goto L16
	} else {
		goto L18
	}
L17:
	;
	if v18 != v12 {
		goto L22
	} else {
		goto L23
	}
L18:
	;
	goto L17
L19:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8826259), int32(8702624), int32(471))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L36
	} else {
		goto L40
	}
L20:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8826259), int32(8702624), int32(471))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L36
	} else {
		goto L39
	}
L21:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8576454), int32(8702624), int32(524))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L36
	} else {
		goto L38
	}
L22:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	if v27 == v12 {
		goto L21
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8576479), int32(8702624), int32(523))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L36
	} else {
		goto L37
	}
L25:
	;
	v29 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v18))+8))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	if v18 == v30 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v36 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v18))+12))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4))) = v36
	v38 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v18))+4)) = v38
	v40 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v18))+8)) = v40
	v42 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v18))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4))) = v18
	v44 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v18))+8))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4))) = v18
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	if l1 == v47 {
		goto L32
	} else {
		goto L33
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+4)) = v29
	goto L26
L28:
	;
	goto L29
L29:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	if v33 != v18 {
		goto L20
	} else {
		goto L30
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+8)) = v29
	goto L26
L31:
	;
	v53 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+12))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v18))+12)) = v53
	v55 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v18)))) = v55
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l1)))) = v42
	v93 = v42
	v95 = v29
	goto L10
L32:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v46))+4)) = v18
	goto L31
L33:
	;
	goto L34
L34:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
	if v50 != l1 {
		goto L19
	} else {
		goto L35
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v46))+8)) = v18
	goto L31
L36:
	;
	return
L37:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L38:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L39:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L40:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L41:
	;
	v86 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+12))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 12, 4))) = v86
	v88 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
	v93 = v88
	v95 = v78
	goto L10
L42:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v79))+4)) = v78
	goto L41
L43:
	;
	goto L44
L44:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
	if v83 != l1 {
		goto L9
	} else {
		goto L45
	}
L45:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v79))+8)) = v78
	goto L41
L46:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8702624), int32(703))
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L36
	} else {
		goto L128
	}
L47:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4))) = int32(0)
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	if v108 != int32(1) {
		v299 = v95
		goto L51
	} else {
		goto L52
	}
L48:
	;
	goto L49
L49:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v326 - int32(1)
	return
L50:
	;
	v311 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = v311
	v313 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4))) = v311
	goto L49
L51:
	;
	v305 = v299
	goto L50
L52:
	;
	v117 = v95
	goto L54
L53:
	;
	v274 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v120))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 4))) = v274
	v276 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4))) = v276
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v120)))) = v276
	v280 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v120))+4))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v120))+4)) = v281
	if v204 != v281 {
		goto L121
	} else {
		goto L122
	}
L54:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 12, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4)))
	if v117 == v121 {
		goto L58
	} else {
		goto L59
	}
L55:
	;
	if v231 != int32(1) {
		v271 = v228
		v273 = v230
		goto L53
	} else {
		goto L111
	}
L56:
	;
	goto L55
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(0)
	v246 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v120))))
	if v246 == int32(1) {
		v117 = v120
		goto L54
	} else {
		goto L110
	}
L58:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))))
	if v123 == v124 {
		goto L8
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
	if v202 != v117 {
		goto L46
	} else {
		goto L95
	}
L61:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	if v126 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v120)))) = int32(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v123)))) = int32(1)
	v133 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v120))+8))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v120))+8)) = v134
	if v124 != v134 {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	v148 = v123
	goto L64
L64:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 8, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v148))+4))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	if v153 == int32(1) {
		goto L74
	} else {
		goto L75
	}
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 12, 4))) = v120
	goto L67
L66:
	;
	goto L67
L67:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 12, 4))) = v138
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 4, 4)))
	if v140 == v120 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v133))+4)) = v120
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v120))+12)) = v133
	v146 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v120))+8))
	if v146 == v124 {
		goto L7
	} else {
		goto L72
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v138))+4)) = v133
	goto L68
L70:
	;
	goto L71
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 8, 4))) = v133
	goto L68
L72:
	;
	v148 = v146
	goto L64
L73:
	;
	v183 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v120))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4))) = v183
	v185 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4))) = v185
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v120)))) = v185
	v189 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v120))+8))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v120))+8)) = v190
	if v124 != v190 {
		goto L88
	} else {
		goto L89
	}
L74:
	;
	if v151 != int32(1) {
		v180 = v148
		v182 = v150
		goto L73
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	if v151 != int32(1) {
		v180 = v148
		v182 = v150
		goto L73
	} else {
		goto L78
	}
L77:
	;
	v239 = v148
	goto L57
L78:
	;
	if v153 != 0 {
		goto L6
	} else {
		goto L79
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v148)))) = int32(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v152)))) = int32(1)
	v164 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v148))+4))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v148))+4)) = v165
	if v124 != v165 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 12, 4))) = v148
	goto L82
L81:
	;
	goto L82
L82:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 12, 4))) = v169
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 8, 4)))
	if v171 == v148 {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v164))+8)) = v148
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v148))+12)) = v164
	v177 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v120))+8))
	if v177 == v124 {
		goto L5
	} else {
		goto L87
	}
L84:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v169))+8)) = v164
	goto L83
L85:
	;
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v169))+4)) = v164
	goto L83
L87:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 8, 4)))
	v180 = v177
	v182 = v179
	goto L73
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4))) = v120
	goto L90
L89:
	;
	goto L90
L90:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 12, 4))) = v194
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
	if v196 == v120 {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v189))+4)) = v120
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v120))+12)) = v189
	v299 = v117
	goto L51
L92:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v194))+4)) = v189
	goto L91
L93:
	;
	goto L94
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 8, 4))) = v189
	goto L91
L95:
	;
	v204 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))))
	if v121 == v204 {
		goto L4
	} else {
		goto L96
	}
L96:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	if v206 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v120)))) = int32(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v121)))) = int32(1)
	v213 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v120))+4))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v120))+4)) = v214
	if v204 != v214 {
		goto L100
	} else {
		goto L101
	}
L98:
	;
	v228 = v121
	goto L99
L99:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 4, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 8, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
	if v233 != int32(1) {
		goto L56
	} else {
		goto L108
	}
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 12, 4))) = v120
	goto L102
L101:
	;
	goto L102
L102:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 12, 4))) = v218
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 8, 4)))
	if v220 == v120 {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v213))+8)) = v120
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v120))+12)) = v213
	v226 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v120))+4))
	if v226 == v204 {
		goto L3
	} else {
		goto L107
	}
L104:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v218))+8)) = v213
	goto L103
L105:
	;
	goto L106
L106:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v218))+4)) = v213
	goto L103
L107:
	;
	v228 = v226
	goto L99
L108:
	;
	if v231 != int32(1) {
		v271 = v228
		v273 = v230
		goto L53
	} else {
		goto L109
	}
L109:
	;
	v239 = v228
	goto L57
L110:
	;
	v305 = v120
	goto L50
L111:
	;
	if v233 != 0 {
		goto L2
	} else {
		goto L112
	}
L112:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v228)))) = int32(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v232)))) = int32(1)
	v255 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v228))+8))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v228))+8)) = v256
	if v204 != v256 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 12, 4))) = v228
	goto L115
L114:
	;
	goto L115
L115:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 12, 4))) = v260
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 4, 4)))
	if v262 == v228 {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v255))+4)) = v228
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v228))+12)) = v255
	v268 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v120))+4))
	if v268 == v204 {
		goto L1
	} else {
		goto L120
	}
L117:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v260))+4)) = v255
	goto L116
L118:
	;
	goto L119
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 8, 4))) = v255
	goto L116
L120:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 4, 4)))
	v271 = v268
	v273 = v270
	goto L53
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 12, 4))) = v120
	goto L123
L122:
	;
	goto L123
L123:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 12, 4))) = v285
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 8, 4)))
	if v287 == v120 {
		goto L125
	} else {
		goto L126
	}
L124:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v280))+8)) = v120
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v120))+12)) = v280
	v299 = v117
	goto L51
L125:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v285))+8)) = v280
	goto L124
L126:
	;
	goto L127
L127:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v285))+4)) = v280
	goto L124
L128:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L129:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L130:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L131:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L132:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L133:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L134:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L135:
	;
	base.Wasm_trap_unreachable()
	for {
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
}
func F__ZL29row_undo_ins_remove_clust_recP11undo_node_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int64
	_ = v4
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v58 int64
	_ = v58
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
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
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int64
	_ = v144
	var v151 int32
	_ = v151
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int64
	_ = v169
	var v170 int64
	_ = v170
	var v172 int64
	_ = v172
	var v174 int64
	_ = v174
	var v177 int64
	_ = v177
	var v179 int64
	_ = v179
	var v181 int64
	_ = v181
	var v183 int64
	_ = v183
	var v207 int32
	_ = v207
	var v210 int64
	_ = v210
	var v214 int32
	_ = v214
	var v215 int64
	_ = v215
	var v217 int64
	_ = v217
	var v219 int64
	_ = v219
	var v222 int64
	_ = v222
	var v224 int64
	_ = v224
	var v226 int64
	_ = v226
	var v228 int64
	_ = v228
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v341 int32
	_ = v341
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v388 int32
	_ = v388
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v464 int32
	_ = v464
	var v467 int32
	_ = v467
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v553 int32
	_ = v553
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v561 int32
	_ = v561
	var v563 int32
	_ = v563
	var v573 int32
	_ = v573
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v590 int32
	_ = v590
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v597 int32
	_ = v597
	var v599 int32
	_ = v599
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
	var v612 int32
	_ = v612
	var v617 int32
	_ = v617
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v626 int32
	_ = v626
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v646 int32
	_ = v646
	var v648 int32
	_ = v648
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v656 int32
	_ = v656
	var v658 int32
	_ = v658
	var v664 int32
	_ = v664
	var v667 int32
	_ = v667
	var v669 int32
	_ = v669
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v690 int32
	_ = v690
	var v694 int32
	_ = v694
	var v697 int64
	_ = v697
	var v701 int32
	_ = v701
	var v738 int32
	_ = v738
	var v741 int32
	_ = v741
	var v744 int32
	_ = v744
	var v745 int64
	_ = v745
	var v747 int32
	_ = v747
	var v748 int32
	_ = v748
	var v753 int32
	_ = v753
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v762 int32
	_ = v762
	var v766 int32
	_ = v766
	var v769 int32
	_ = v769
	var v774 int32
	_ = v774
	var v777 int64
	_ = v777
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v781 int32
	_ = v781
	var v794 int32
	_ = v794
	var v800 int32
	_ = v800
	var v805 int32
	_ = v805
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v810 int32
	_ = v810
	var v813 int32
	_ = v813
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v822 int32
	_ = v822
	var v825 int32
	_ = v825
	var v832 int32
	_ = v832
	var v839 int32
	_ = v839
	var v843 int64
	_ = v843
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v853 int32
	_ = v853
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v859 int64
	_ = v859
	var v861 int32
	_ = v861
	var v862 int32
	_ = v862
	var v874 int32
	_ = v874
	var v881 int32
	_ = v881
	var v883 int32
	_ = v883
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v888 int32
	_ = v888
	var v890 int32
	_ = v890
	var v897 int32
	_ = v897
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v916 int32
	_ = v916
	var v922 int32
	_ = v922
	var v927 int32
	_ = v927
	var v934 int32
	_ = v934
	var v935 int32
	_ = v935
	var v938 int32
	_ = v938
	var v939 int32
	_ = v939
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v953 int32
	_ = v953
	var v954 int32
	_ = v954
	var v957 int32
	_ = v957
	var v964 int32
	_ = v964
	var v965 int32
	_ = v965
	var v967 int32
	_ = v967
	var v972 int32
	_ = v972
	var v974 int32
	_ = v974
	var v978 int32
	_ = v978
	var v982 int32
	_ = v982
	var v986 int32
	_ = v986
	var v987 int32
	_ = v987
	var v994 int32
	_ = v994
	var v998 int32
	_ = v998
	var v1001 int64
	_ = v1001
	var v1012 int32
	_ = v1012
	var v1013 int32
	_ = v1013
	var v1015 int32
	_ = v1015
	var v1019 int32
	_ = v1019
	var v1020 int32
	_ = v1020
	var v1024 int32
	_ = v1024
	var v1028 int32
	_ = v1028
	var v1031 int64
	_ = v1031
	var v1041 int32
	_ = v1041
	var v1043 int32
	_ = v1043
	var v1044 int32
	_ = v1044
	var v1045 int32
	_ = v1045
	var v1049 int32
	_ = v1049
	var v1067 int32
	_ = v1067
	var v1069 int32
	_ = v1069
	var v1070 int32
	_ = v1070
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
	var v1079 int32
	_ = v1079
	var v1080 int32
	_ = v1080
	var v1085 int32
	_ = v1085
	var v1093 int32
	_ = v1093
	var v1113 int32
	_ = v1113
	var v1115 int32
	_ = v1115
	var v1133 int32
	_ = v1133
	var v1134 int32
	_ = v1134
	var v1137 int32
	_ = v1137
	var v1138 int32
	_ = v1138
	var v1139 int32
	_ = v1139
	var v1143 int32
	_ = v1143
	var v1163 int32
	_ = v1163
	var v1173 int32
	_ = v1173
	var v1174 int32
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1179 int32
	_ = v1179
	var v1182 int32
	_ = v1182
	var v1186 int32
	_ = v1186
	var v1188 int32
	_ = v1188
	var v1190 int32
	_ = v1190
	var v1201 int32
	_ = v1201
	var v1212 int32
	_ = v1212
	var v1216 int32
	_ = v1216
	var v1217 int32
	_ = v1217
	var v1224 int32
	_ = v1224
	var v1226 int32
	_ = v1226
	var v1228 int32
	_ = v1228
	var v1231 int32
	_ = v1231
	var v1234 int32
	_ = v1234
	var v1235 int32
	_ = v1235
	var v1239 int32
	_ = v1239
	var v1247 int32
	_ = v1247
	var v1257 int32
	_ = v1257
	var v1258 int32
	_ = v1258
	var v1259 int32
	_ = v1259
	var v1263 int32
	_ = v1263
	var v1266 int32
	_ = v1266
	var v1270 int32
	_ = v1270
	var v1272 int32
	_ = v1272
	var v1274 int32
	_ = v1274
	var v1283 int32
	_ = v1283
	var v1286 int32
	_ = v1286
	var v1287 int32
	_ = v1287
	var v1291 int32
	_ = v1291
	var v1314 int32
	_ = v1314
	var v1315 int32
	_ = v1315
	var v1325 int32
	_ = v1325
	var v1336 int32
	_ = v1336
	var v1338 int32
	_ = v1338
	var v1341 int32
	_ = v1341
	var v1342 int32
	_ = v1342
	var v1343 int32
	_ = v1343
	var v1360 int32
	_ = v1360
	var v1363 int32
	_ = v1363
	var v1367 int32
	_ = v1367
	var v1369 int32
	_ = v1369
	var v1372 int32
	_ = v1372
	var v1373 int32
	_ = v1373
	var v1380 int32
	_ = v1380
	var v1389 int32
	_ = v1389
	var v1401 int32
	_ = v1401
	var v1402 int32
	_ = v1402
	var v1409 int32
	_ = v1409
	var v1417 int32
	_ = v1417
	var v1432 int32
	_ = v1432
	var v1449 int32
	_ = v1449
	var v1452 int32
	_ = v1452
	var v1456 int32
	_ = v1456
	var v1458 int32
	_ = v1458
	var v1460 int32
	_ = v1460
	var v1461 int32
	_ = v1461
	var v1464 int32
	_ = v1464
	var v1466 int32
	_ = v1466
	var v1468 int32
	_ = v1468
	var v1469 int32
	_ = v1469
	var v1475 int32
	_ = v1475
	var v1476 int32
	_ = v1476
	var v1481 int32
	_ = v1481
	var v1484 int32
	_ = v1484
	var v1487 int32
	_ = v1487
	var v1488 int32
	_ = v1488
	var v1489 int32
	_ = v1489
	var v1497 int32
	_ = v1497
	var v1508 int32
	_ = v1508
	var v1510 int32
	_ = v1510
	var v1512 int64
	_ = v1512
	var v1516 int64
	_ = v1516
	var v1520 int64
	_ = v1520
	var v1522 int32
	_ = v1522
	var v1528 int32
	_ = v1528
	var v1529 int32
	_ = v1529
	var v1533 int32
	_ = v1533
	var v1536 int32
	_ = v1536
	var v1550 int32
	_ = v1550
	var v1568 int32
	_ = v1568
	var v1573 int32
	_ = v1573
	var v1577 int32
	_ = v1577
	var v1597 int32
	_ = v1597
	var v1598 int64
	_ = v1598
	var v1604 int32
	_ = v1604
	var v1608 int32
	_ = v1608
	var v1609 int32
	_ = v1609
	var v1610 int32
	_ = v1610
	var v1613 int32
	_ = v1613
	var v1615 int32
	_ = v1615
	var v1618 int32
	_ = v1618
	var v1620 int32
	_ = v1620
	v2 = int32(0)
	v4 = int64(0)
	v20 = m.G0
	v22 = v20 - int32(752)
	m.G0 = v22
	v25 = l0 + int32(88)
	v27 = v22 + int32(16)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 688, 4))) = v2
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+160)) = v2
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v27))+24)) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+12)) = v28
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 704, 8))) = v4
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+20)) = v22 + int32(48)
	v43 = v22 + int32(180)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+176)) = v43
	v46 = v22 + int32(188)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+168)) = v46
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+164)) = v46
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+172)) = v43
	goto L1
L1:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+40))
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1439, 1))))
	goto L3
L2:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L3:
	;
	v58 = v4
	goto L7
L4:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+168)) = int32(1)
	if v1389 != 0 {
		goto L454
	} else {
		goto L455
	}
L5:
	;
	v1597 = int32(m.ExcTag)
	v1598 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v22
	F__ZN5mtr_tD2Ev(m, v27)
	mBase = m.M
	v1604 = m.ExcPending
	if v1604 != 0 {
		goto L452
	} else {
		goto L453
	}
L6:
	;
	v1401 = F__Z25btr_cur_optimistic_deleteP9btr_cur_tmP5mtr_t(m, v25, int32(0), v27)
	mBase = m.M
	v1402 = m.ExcPending
	if v1402 != 0 {
		goto L5
	} else {
		goto L416
	}
L7:
	;
	v74 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = v74
	if v58 != int64(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v251 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+40))
	v252 = F__Z20dict_drop_index_treeP10btr_pcur_tP5trx_tP5mtr_t(m, v25, v27)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L5
	} else {
		goto L43
	}
L9:
	;
	v80 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+40))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 1464, 4)))
	v84 = F__Z21dict_table_open_on_idyb15dict_table_op_tP3THDPP10MDL_ticket(m, v58, v52&int32(1), int32(3), v81, v22+int32(12))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L5
	} else {
		goto L12
	}
L10:
	;
	v86 = v74
	goto L11
L11:
	;
	v87 = int32(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+688)) = v87
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+160)) = v87
	*(*uint16)(unsafe.Add(mBase, uint64(uint32(v27))+4)) = uint16(v87)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27)))) = v87
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v27))+696)) = int64(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+16)) = v87
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 712, 4))) = v87
	v104 = v22 + int32(180)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+176)) = v104
	v107 = v22 + int32(188)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+168)) = v107
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+164)) = v107
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+172)) = v104
	v111 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v27))+6)))
	v113 = v111 & int32(192)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v27))+6)) = uint8(v113)
	goto L13
L12:
	;
	v86 = v84
	goto L11
L13:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4)))
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 37, 1))))
	if v116&int32(64) != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v129 = int32(10)
	v131 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+72)))
	if v131 == v129 {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v27))+6)))
	v121 = v119 | int32(3)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v27))+6)) = uint8(v121)
	goto L14
L16:
	;
	goto L17
L17:
	;
	v123 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v115))+28))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 32, 4)))
	if v124 == int32(0) {
		goto L14
	} else {
		goto L18
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+16)) = v123
	goto L14
L19:
	;
	v134 = v129
	goto L21
L20:
	;
	v134 = int32(2)
	goto L21
L21:
	;
	v135 = F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t(m, v25, v134, v27)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L5
	} else {
		goto L22
	}
L22:
	;
	if v135 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8761436), int32(8702884), int32(107))
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L5
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 8)))
	if v144 != int64(3) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	goto L2
L27:
	;
	if v144 != int64(2) {
		v1389 = v86
		goto L6
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	if v58 != int64(0) {
		goto L39
	} else {
		goto L40
	}
L30:
	;
	v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142-int32(4))), 0, 2))))
	if v151&int32(65031) != int32(4608) {
		v1389 = v86
		goto L6
	} else {
		goto L31
	}
L31:
	;
	if v151&int32(256) != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v168 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+40))
	v169 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 8)))
	v170 = int64(56)
	v172 = int64(65280)
	v174 = int64(40)
	v177 = int64(16711680)
	v179 = int64(24)
	v181 = int64(4278190080)
	v183 = int64(8)
	F__ZN5trx_t11evict_tableEyb(m, v168, v169<<(uint(v170)%64)|v169&v172<<(uint(v174)%64)|(v169&v177<<(uint(v179)%64)|v169&v181<<(uint(v183)%64))|(int64(base.Ui64(v169)>>(uint(v183)%64))&v181|int64(base.Ui64(v169)>>(uint(v179)%64))&v177|(int64(base.Ui64(v169)>>(uint(v174)%64))&v172|int64(base.Ui64(v169)>>(uint(v170)%64)))), int32(0))
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L5
	} else {
		goto L38
	}
L33:
	;
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142-int32(7))), 0, 1))))
	if v160 == int32(8) {
		goto L32
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v165 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142-int32(8))), 0, 2))))
	if v165 != int32(2048) {
		v1389 = v86
		goto L6
	} else {
		goto L37
	}
L36:
	;
	v1389 = v86
	goto L6
L37:
	;
	goto L32
L38:
	;
	v1389 = v86
	goto L6
L39:
	;
	goto L8
L40:
	;
	v210 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 8)))
	if v210 == int64(0) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	F__ZN5mtr_t6commitEv(m, v27)
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L5
	} else {
		goto L42
	}
L42:
	;
	v215 = int64(56)
	v217 = int64(65280)
	v219 = int64(40)
	v222 = int64(16711680)
	v224 = int64(24)
	v226 = int64(4278190080)
	v228 = int64(8)
	v58 = v210<<(uint(v215)%64) | v210&v217<<(uint(v219)%64) | (v210&v222<<(uint(v224)%64) | v210&v226<<(uint(v228)%64)) | (int64(base.Ui64(v210)>>(uint(v228)%64))&v226 | int64(base.Ui64(v210)>>(uint(v224)%64))&v222 | (int64(base.Ui64(v210)>>(uint(v219)%64))&v217 | int64(base.Ui64(v210)>>(uint(v215)%64))))
	goto L7
L43:
	;
	if v252 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	if v86 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	v1325 = v86
	v1336 = int32(-1)
	goto L46
L46:
	;
	F__ZN5mtr_t6commitEv(m, v27)
	mBase = m.M
	v1338 = m.ExcPending
	if v1338 != 0 {
		goto L5
	} else {
		goto L407
	}
L47:
	;
	v1314 = F__Z21fil_delete_tablespacej(m, v252)
	mBase = m.M
	v1315 = m.ExcPending
	if v1315 != 0 {
		goto L5
	} else {
		goto L406
	}
L48:
	;
	v256 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+40))
	v257 = m.G0
	v259 = v257 - int32(16)
	m.G0 = v259
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 12, 4))) = v86
	v264 = int32(0)
	v266 = v256 + int32(1752)
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 4, 4)))
	if v267 == v264 {
		v738 = v264
		goto L50
	} else {
		goto L51
	}
L49:
	;
	F__ZN10lock_sys_t7wr_lockEv(m)
	mBase = m.M
	v1041 = m.ExcPending
	if v1041 != 0 {
		goto L5
	} else {
		goto L317
	}
L50:
	;
	if v738 == int32(0) {
		goto L49
	} else {
		goto L215
	}
L51:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+int32(12))), 0, 4)))
	v272 = v256 + int32(1756)
	v274 = v267
	v278 = v272
	goto L52
L52:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 16, 4)))
	v293 = base.B2i32(base.Ui32(v292) < base.Ui32(v270))
	if base.Ui32(v292) < base.Ui32(v270) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v300 = int32(0)
	if v294 == v272 {
		v701 = v300
		goto L61
	} else {
		goto L62
	}
L54:
	;
	v294 = v278
	goto L56
L55:
	;
	v294 = v274
	goto L56
L56:
	;
	if base.Ui32(v292) < base.Ui32(v270) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v297 = int32(4)
	goto L59
L58:
	;
	v297 = int32(0)
	goto L59
L59:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+v297)), 0, 4)))
	if v299 != 0 {
		v274 = v299
		v278 = v294
		goto L52
	} else {
		goto L60
	}
L60:
	;
	goto L53
L61:
	;
	v738 = v701
	goto L50
L62:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 16, 4)))
	if base.Ui32(v270) < base.Ui32(v302) {
		v701 = v300
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v304 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v294))+4))
	if v304 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v368 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v266))))
	if v294 == v368 {
		goto L74
	} else {
		goto L75
	}
L65:
	;
	v308 = v294
	goto L68
L66:
	;
	goto L67
L67:
	;
	v341 = v304
	goto L71
L68:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 8, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4)))
	if v308 != v327 {
		v308 = v326
		goto L68
	} else {
		goto L70
	}
L69:
	;
	v350 = v326
	goto L64
L70:
	;
	goto L69
L71:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 4)))
	if v348 != 0 {
		v341 = v348
		goto L71
	} else {
		goto L73
	}
L72:
	;
	v350 = v341
	goto L64
L73:
	;
	goto L72
L74:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v266)))) = v350
	goto L76
L75:
	;
	goto L76
L76:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v266))+8)) = v371 - int32(1)
	v381 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v294))))
	if v381 != 0 {
		goto L80
	} else {
		goto L81
	}
L77:
	;
	if v294 == int32(0) {
		goto L212
	} else {
		goto L213
	}
L78:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 0, 4)))
	if v426 == v419 {
		goto L89
	} else {
		goto L90
	}
L79:
	;
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 8, 4))) = v414
	v419 = v408
	v420 = v414
	v421 = v410
	v425 = int32(0)
	goto L78
L80:
	;
	v382 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v294))+4))
	if v382 == int32(0) {
		v408 = v294
		v410 = v381
		goto L79
	} else {
		goto L83
	}
L81:
	;
	v396 = v294
	goto L82
L82:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 4, 4)))
	if v402 != 0 {
		v408 = v396
		v410 = v402
		goto L79
	} else {
		goto L87
	}
L83:
	;
	v388 = v382
	goto L84
L84:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4)))
	if v393 != 0 {
		v388 = v393
		goto L84
	} else {
		goto L86
	}
L85:
	;
	v396 = v388
	goto L82
L86:
	;
	goto L85
L87:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 8, 4)))
	v419 = v396
	v420 = v403
	v421 = int32(0)
	v425 = int32(1)
	goto L78
L88:
	;
	v438 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 12, 1))))
	if v294 != v419 {
		goto L95
	} else {
		goto L96
	}
L89:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v420)))) = v421
	if v267 == v419 {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	goto L91
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 4, 4))) = v421
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 8, 4)))
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 4)))
	v436 = v267
	v437 = v435
	goto L88
L92:
	;
	v436 = v421
	v437 = int32(0)
	goto L88
L93:
	;
	goto L94
L94:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 8, 4)))
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 4, 4)))
	v436 = v267
	v437 = v432
	goto L88
L95:
	;
	v440 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v294))+8))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v419))+8)) = v440
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 4)))
	if v442 == v294 {
		goto L99
	} else {
		goto L100
	}
L96:
	;
	v456 = v436
	goto L97
L97:
	;
	if v456 == int32(0) {
		goto L108
	} else {
		goto L109
	}
L98:
	;
	v446 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v294))))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v419)))) = v446
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 8, 4))) = v419
	v449 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v294))+4))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v419))+4)) = v449
	if v449 != 0 {
		goto L102
	} else {
		goto L103
	}
L99:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v440)))) = v419
	goto L98
L100:
	;
	goto L101
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 4, 4))) = v419
	goto L98
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 8, 4))) = v419
	goto L104
L103:
	;
	goto L104
L104:
	;
	v452 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v294))+12)))
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v419))+12)) = uint8(v452)
	if v436 == v294 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v455 = v419
	goto L107
L106:
	;
	v455 = v436
	goto L107
L107:
	;
	v456 = v455
	goto L97
L108:
	;
	goto L77
L109:
	;
	if v438&int32(1) == int32(0) {
		goto L108
	} else {
		goto L110
	}
L110:
	;
	if v425 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v464 = v456
	v467 = v437
	goto L114
L112:
	;
	goto L113
L113:
	;
	v677 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 12, 1))) = uint8(v677)
	goto L108
L114:
	;
	v472 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 12, 1))))
	v473 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v467))+8))
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 0, 4)))
	if v474 != v467 {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 8, 4)))
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 0, 4)))
	if v667 == v672 {
		goto L208
	} else {
		goto L209
	}
L117:
	;
	if v472&int32(1) == int32(0) {
		goto L120
	} else {
		goto L121
	}
L118:
	;
	goto L119
L119:
	;
	if v472&int32(1) == int32(0) {
		goto L165
	} else {
		goto L166
	}
L120:
	;
	v480 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v467))+12)) = uint8(v480)
	v482 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 12, 1))) = uint8(v482)
	v484 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v467))+8))
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 4, 4)))
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v484))+4)) = v486
	if v486 != 0 {
		goto L123
	} else {
		goto L124
	}
L121:
	;
	v501 = v464
	v504 = v467
	goto L122
L122:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 0, 4)))
	if v506 != 0 {
		goto L137
	} else {
		goto L138
	}
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 8, 4))) = v484
	goto L125
L124:
	;
	goto L125
L125:
	;
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 8, 4))) = v489
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 0, 4)))
	if v491 == v484 {
		goto L127
	} else {
		goto L128
	}
L126:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v485)))) = v484
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v484))+8)) = v485
	v497 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v467))))
	if v464 == v497 {
		goto L130
	} else {
		goto L131
	}
L127:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v489)))) = v485
	goto L126
L128:
	;
	goto L129
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 4, 4))) = v485
	goto L126
L130:
	;
	v499 = v467
	goto L132
L131:
	;
	v499 = v464
	goto L132
L132:
	;
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 4, 4)))
	v501 = v499
	v504 = v500
	goto L122
L133:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 8, 4)))
	v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 12, 1))) = uint8(v549)
	v551 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v548))+12)) = uint8(v551)
	v553 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v547))+4))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 12, 1))) = uint8(v551)
	v556 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v547))+8))
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 4, 4)))
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v556))+4)) = v558
	if v558 != 0 {
		goto L158
	} else {
		goto L159
	}
L134:
	;
	v529 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 12, 1))) = uint8(v529)
	v531 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 12, 1))) = uint8(v531)
	v533 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v504))))
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v504)))) = v534
	if v534 != 0 {
		goto L151
	} else {
		goto L152
	}
L135:
	;
	v525 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 12, 1))))
	if v525 == int32(1) {
		goto L134
	} else {
		goto L150
	}
L136:
	;
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 4, 4)))
	if v521 == int32(0) {
		goto L134
	} else {
		goto L149
	}
L137:
	;
	v507 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 12, 1))))
	if v507 != int32(1) {
		goto L136
	} else {
		goto L140
	}
L138:
	;
	goto L139
L139:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 4, 4)))
	if v510 != 0 {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	goto L139
L141:
	;
	v511 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 12, 1))))
	if v511 != int32(1) {
		v524 = v510
		goto L135
	} else {
		goto L144
	}
L142:
	;
	goto L143
L143:
	;
	v514 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 12, 1))) = uint8(v514)
	v516 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v504))+8))
	if v501 != v516 {
		goto L145
	} else {
		goto L146
	}
L144:
	;
	goto L143
L145:
	;
	v518 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 12, 1))))
	if v518 != 0 {
		v664 = v501
		v667 = v516
		goto L116
	} else {
		goto L148
	}
L146:
	;
	goto L147
L147:
	;
	v519 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 12, 1))) = uint8(v519)
	goto L77
L148:
	;
	goto L147
L149:
	;
	v524 = v521
	goto L135
L150:
	;
	v547 = v504
	goto L133
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 8, 4))) = v504
	goto L153
L152:
	;
	goto L153
L153:
	;
	v537 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v504))+8))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 8, 4))) = v537
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 0, 4)))
	if v539 == v504 {
		goto L155
	} else {
		goto L156
	}
L154:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v533))+4)) = v504
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v504))+8)) = v533
	v547 = v533
	goto L133
L155:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v537)))) = v533
	goto L154
L156:
	;
	goto L157
L157:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 4, 4))) = v533
	goto L154
L158:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 8, 4))) = v556
	goto L160
L159:
	;
	goto L160
L160:
	;
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 8, 4))) = v561
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 0, 4)))
	if v563 == v556 {
		goto L162
	} else {
		goto L163
	}
L161:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v557)))) = v556
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v556))+8)) = v557
	goto L77
L162:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v561)))) = v557
	goto L161
L163:
	;
	goto L164
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 4, 4))) = v557
	goto L161
L165:
	;
	v573 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v467))+12)) = uint8(v573)
	v575 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 12, 1))) = uint8(v575)
	v577 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v467))+8))
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 0, 4)))
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v577)))) = v579
	if v579 != 0 {
		goto L168
	} else {
		goto L169
	}
L166:
	;
	v594 = v464
	v597 = v467
	goto L167
L167:
	;
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 4)))
	if v599 == int32(0) {
		goto L179
	} else {
		goto L180
	}
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579)), 8, 4))) = v577
	goto L170
L169:
	;
	goto L170
L170:
	;
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 8, 4))) = v582
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 0, 4)))
	if v584 == v577 {
		goto L172
	} else {
		goto L173
	}
L171:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v578))+4)) = v577
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v577))+8)) = v578
	v590 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v467))+4))
	if v464 == v590 {
		goto L175
	} else {
		goto L176
	}
L172:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v582)))) = v578
	goto L171
L173:
	;
	goto L174
L174:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 4, 4))) = v578
	goto L171
L175:
	;
	v592 = v467
	goto L177
L176:
	;
	v592 = v464
	goto L177
L177:
	;
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 0, 4)))
	v594 = v592
	v597 = v593
	goto L167
L178:
	;
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 8, 4)))
	v644 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 12, 1))) = uint8(v644)
	v646 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v643))+12)) = uint8(v646)
	v648 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v642))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 12, 1))) = uint8(v646)
	v651 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v642))+8))
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 0, 4)))
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v651)))) = v653
	if v653 != 0 {
		goto L201
	} else {
		goto L202
	}
L179:
	;
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 4, 4)))
	if v605 != 0 {
		goto L183
	} else {
		goto L184
	}
L180:
	;
	v602 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 12, 1))))
	if v602 == int32(1) {
		goto L179
	} else {
		goto L181
	}
L181:
	;
	v642 = v597
	goto L178
L182:
	;
	if v599 != 0 {
		goto L188
	} else {
		goto L189
	}
L183:
	;
	v606 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 12, 1))))
	if v606 != int32(1) {
		goto L182
	} else {
		goto L186
	}
L184:
	;
	goto L185
L185:
	;
	v609 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 12, 1))) = uint8(v609)
	v611 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v597))+8))
	v612 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v611)), 12, 1))))
	if base.B2i32(v612 == int32(1))&base.B2i32(v594 != v611) != 0 {
		v664 = v594
		v667 = v611
		goto L116
	} else {
		goto L187
	}
L186:
	;
	goto L185
L187:
	;
	v617 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v611))+12)) = uint8(v617)
	goto L77
L188:
	;
	v619 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 12, 1))))
	if v619 != int32(1) {
		goto L191
	} else {
		goto L192
	}
L189:
	;
	v623 = v605
	goto L190
L190:
	;
	v624 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 12, 1))) = uint8(v624)
	v626 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 12, 1))) = uint8(v626)
	v628 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v597))+4))
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v597))+4)) = v629
	if v629 != 0 {
		goto L194
	} else {
		goto L195
	}
L191:
	;
	v642 = v597
	goto L178
L192:
	;
	goto L193
L193:
	;
	v622 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v597))+4))
	v623 = v622
	goto L190
L194:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 8, 4))) = v597
	goto L196
L195:
	;
	goto L196
L196:
	;
	v632 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v597))+8))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 8, 4))) = v632
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 0, 4)))
	if v634 == v597 {
		goto L198
	} else {
		goto L199
	}
L197:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v628)))) = v597
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v597))+8)) = v628
	v642 = v628
	goto L178
L198:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v632)))) = v628
	goto L197
L199:
	;
	goto L200
L200:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 4, 4))) = v628
	goto L197
L201:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 8, 4))) = v651
	goto L203
L202:
	;
	goto L203
L203:
	;
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 8, 4))) = v656
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 0, 4)))
	if v658 == v651 {
		goto L205
	} else {
		goto L206
	}
L204:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v652))+4)) = v651
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v651))+8)) = v652
	goto L77
L205:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v656)))) = v652
	goto L204
L206:
	;
	goto L207
L207:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 4, 4))) = v652
	goto L204
L208:
	;
	v674 = int32(4)
	goto L210
L209:
	;
	v674 = int32(0)
	goto L210
L210:
	;
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669+v674)), 0, 4)))
	v464 = v664
	v467 = v676
	goto L114
L211:
	;
	v701 = int32(1)
	goto L61
L212:
	;
	F_dlfree(m, v294)
	mBase = m.M
	goto L211
L213:
	;
	v690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v690 == int32(0) {
		goto L212
	} else {
		goto L214
	}
L214:
	;
	v694 = F_malloc_usable_size(m, v294)
	mBase = m.M
	v697 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v694))
	goto L212
L215:
	;
	v741 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 1424, 1))))
	if v741 != int32(1) {
		goto L49
	} else {
		goto L216
	}
L216:
	;
	v744 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v259))+12))
	v745 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 8)))
	v747 = int32(0)
	v748 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18640024), int32(0), 4)))))
	if v748 == v747 {
		goto L49
	} else {
		goto L217
	}
L217:
	;
	goto L218
L218:
	;
	v753 = F___pthread_mutex_lock(m, int32(18640000))
	mBase = m.M
	goto L219
L219:
	;
	v759 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18640024), int32(0), 4)))))
	if v759 != 0 {
		goto L221
	} else {
		goto L222
	}
L221:
	;
	v760 = m.G0
	v762 = v760 - int32(32)
	m.G0 = v762
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 8, 8))) = v745
	goto L224
L222:
	;
	goto L223
L223:
	;
	v1012 = F__ZN9trx_sys_t18recovery_prune_lowEv(m)
	mBase = m.M
	v1013 = m.ExcPending
	if v1013 != 0 {
		goto L5
	} else {
		goto L305
	}
L224:
	;
	v766 = v759 + int32(4)
	v769 = int32(0)
	v774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 4, 4)))
	if v774 == v769 {
		v874 = v769
		goto L228
	} else {
		goto L229
	}
L225:
	;
	if v874 == int32(0) {
		goto L260
	} else {
		goto L261
	}
L227:
	;
	goto L225
L228:
	;
	goto L227
L229:
	;
	v777 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762+int32(8))), 0, 8)))
	v779 = int32(1540483477)
	v780 = base.I32_wrap_i64(v777) * v779
	v781 = int32(24)
	v794 = base.I32_wrap_i64(int64(base.Ui64(v777)>>(uint(int64(32))%64))) * v779
	v800 = ((int32(base.Ui32(v780)>>(uint(v781)%32))^v780)*v779^int32(-561034072))*v779 ^ (int32(base.Ui32(v794)>>(uint(v781)%32))^v794)*v779
	v805 = (int32(base.Ui32(v800)>>(uint(int32(13))%32)) ^ v800) * v779
	v808 = int32(base.Ui32(v805)>>(uint(int32(15))%32)) ^ v805
	v809 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v766))))
	v810 = int32(1)
	v813 = base.I32_popcnt(v774)
	if base.Ui32(v813) <= base.Ui32(v810) {
		v818 = v808 & (v774 - v810)
		goto L230
	} else {
		goto L231
	}
L230:
	;
	v822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809+v818<<(uint(int32(2))%32))), 0, 4)))
	if v822 == int32(0) {
		v874 = v769
		goto L228
	} else {
		goto L233
	}
L231:
	;
	if base.Ui32(v808) < base.Ui32(v774) {
		v818 = v808
		goto L230
	} else {
		goto L232
	}
L232:
	;
	v817 = base.I32_rem_u_s(v808, v774)
	v818 = v817
	goto L230
L233:
	;
	v825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v822)), 0, 4)))
	if v825 == int32(0) {
		v874 = v769
		goto L228
	} else {
		goto L234
	}
L234:
	;
	if base.Ui32(v813) < base.Ui32(int32(2)) {
		goto L236
	} else {
		goto L237
	}
L235:
	;
	v874 = v862
	goto L228
L236:
	;
	v832 = v825
	goto L239
L237:
	;
	goto L238
L238:
	;
	v846 = v825
	goto L248
L239:
	;
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 4, 4)))
	if v808 != v839 {
		goto L242
	} else {
		goto L243
	}
L240:
	;
	v874 = v769
	goto L228
L241:
	;
	v845 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v832))))
	if v845 != 0 {
		v832 = v845
		goto L239
	} else {
		goto L247
	}
L242:
	;
	if (v774-int32(1))&v839 != v818 {
		v874 = v769
		goto L228
	} else {
		goto L245
	}
L243:
	;
	goto L244
L244:
	;
	v843 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 8, 8)))
	if v843 == v777 {
		v862 = v832
		goto L235
	} else {
		goto L246
	}
L245:
	;
	goto L241
L246:
	;
	goto L241
L247:
	;
	goto L240
L248:
	;
	v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v846)), 4, 4)))
	if v808 != v853 {
		goto L251
	} else {
		goto L252
	}
L249:
	;
	v874 = v769
	goto L228
L250:
	;
	v861 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v846))))
	if v861 != 0 {
		v846 = v861
		goto L248
	} else {
		goto L259
	}
L251:
	;
	if base.Ui32(v774) <= base.Ui32(v853) {
		goto L254
	} else {
		goto L255
	}
L252:
	;
	goto L253
L253:
	;
	v859 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v846)), 8, 8)))
	if v859 == v777 {
		v862 = v846
		goto L235
	} else {
		goto L258
	}
L254:
	;
	v856 = base.I32_rem_u_s(v853, v774)
	v857 = v856
	goto L256
L255:
	;
	v857 = v853
	goto L256
L256:
	;
	if v857 != v818 {
		v874 = v769
		goto L228
	} else {
		goto L257
	}
L257:
	;
	goto L250
L258:
	;
	goto L250
L259:
	;
	goto L249
L260:
	;
	m.G0 = v762 + int32(32)
	goto L223
L261:
	;
	v881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v874)), 20, 4)))
	v883 = v881 - int32(1)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v874))+20)) = v883
	if v883 != 0 {
		goto L260
	} else {
		goto L262
	}
L262:
	;
	v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 0, 4)))
	v886 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v874))+16))
	F__Z11mdl_releaseP3THDP10MDL_ticket(m, v885, v886)
	mBase = m.M
	v888 = m.ExcPending
	if v888 != 0 {
		goto L5
	} else {
		goto L263
	}
L263:
	;
	v890 = v762 + int32(20)
	v897 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v874))+4))
	v898 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v766))+4))
	v899 = base.I32_popcnt(v898)
	if base.Ui32(v899) <= base.Ui32(int32(1)) {
		goto L266
	} else {
		goto L267
	}
L264:
	;
	v986 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 20, 4)))
	v987 = int32(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v762))+20)) = v987
	if v986 == v987 {
		goto L260
	} else {
		goto L300
	}
L265:
	;
	v908 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v766))))
	v911 = v908 + v907<<(uint(int32(2))%32)
	v912 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v911)), 0, 4)))
	v916 = v912
	goto L270
L266:
	;
	v907 = (v898 - int32(1)) & v897
	goto L265
L267:
	;
	goto L268
L268:
	;
	if base.Ui32(v897) < base.Ui32(v898) {
		v907 = v897
		goto L265
	} else {
		goto L269
	}
L269:
	;
	v906 = base.I32_rem_u_s(v897, v898)
	v907 = v906
	goto L265
L270:
	;
	v922 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v916)), 0, 4)))
	if v922 != v874 {
		v916 = v922
		goto L270
	} else {
		goto L272
	}
L271:
	;
	if v759+int32(12) != v916 {
		goto L274
	} else {
		goto L275
	}
L272:
	;
	goto L271
L273:
	;
	v953 = int32(0)
	v954 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v874))))
	if v954 == v953 {
		v974 = v953
		goto L292
	} else {
		goto L293
	}
L274:
	;
	v927 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v916)), 4, 4)))
	if base.Ui32(v899) <= base.Ui32(int32(1)) {
		goto L278
	} else {
		goto L279
	}
L275:
	;
	goto L276
L276:
	;
	v938 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v874))))
	if v938 != 0 {
		goto L283
	} else {
		goto L284
	}
L277:
	;
	if v935 == v907 {
		goto L273
	} else {
		goto L282
	}
L278:
	;
	v935 = v927 & (v898 - int32(1))
	goto L277
L279:
	;
	goto L280
L280:
	;
	if base.Ui32(v927) < base.Ui32(v898) {
		v935 = v927
		goto L277
	} else {
		goto L281
	}
L281:
	;
	v934 = base.I32_rem_u_s(v927, v898)
	v935 = v934
	goto L277
L282:
	;
	goto L276
L283:
	;
	v939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v938)), 4, 4)))
	if base.Ui32(v899) <= base.Ui32(int32(1)) {
		goto L287
	} else {
		goto L288
	}
L284:
	;
	goto L285
L285:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v911)))) = int32(0)
	goto L273
L286:
	;
	if v947 == v907 {
		goto L273
	} else {
		goto L291
	}
L287:
	;
	v947 = v939 & (v898 - int32(1))
	goto L286
L288:
	;
	goto L289
L289:
	;
	if base.Ui32(v939) < base.Ui32(v898) {
		v947 = v939
		goto L286
	} else {
		goto L290
	}
L290:
	;
	v946 = base.I32_rem_u_s(v939, v898)
	v947 = v946
	goto L286
L291:
	;
	goto L285
L292:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v916)))) = v974
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v874)))) = int32(0)
	v978 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 8, 1))) = uint8(v978)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v890))+4)) = v766
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v890)))) = v874
	v982 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v766))+12)) = v982 - v978
	goto L264
L293:
	;
	v957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954)), 4, 4)))
	if base.Ui32(v899) <= base.Ui32(int32(1)) {
		goto L295
	} else {
		goto L296
	}
L294:
	;
	if v907 == v965 {
		v974 = v954
		goto L292
	} else {
		goto L299
	}
L295:
	;
	v965 = v957 & (v898 - int32(1))
	goto L294
L296:
	;
	goto L297
L297:
	;
	if base.Ui32(v957) < base.Ui32(v898) {
		v965 = v957
		goto L294
	} else {
		goto L298
	}
L298:
	;
	v964 = base.I32_rem_u_s(v957, v898)
	v965 = v964
	goto L294
L299:
	;
	v967 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v766))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967+v965<<(uint(int32(2))%32))), 0, 4))) = v916
	v972 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v874))))
	v974 = v972
	goto L292
L300:
	;
	if v986 == int32(0) {
		goto L302
	} else {
		goto L303
	}
L301:
	;
	goto L260
L302:
	;
	F_dlfree(m, v986)
	mBase = m.M
	goto L301
L303:
	;
	v994 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v994 == int32(0) {
		goto L302
	} else {
		goto L304
	}
L304:
	;
	v998 = F_malloc_usable_size(m, v986)
	mBase = m.M
	v1001 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v998))
	goto L302
L305:
	;
	goto L306
L306:
	;
	v1015 = F___pthread_mutex_unlock(m, int32(18640000))
	mBase = m.M
	goto L307
L307:
	;
	if v1012 != 0 {
		goto L309
	} else {
		goto L310
	}
L309:
	;
	v1019 = F__ZN12recovery_mdlD2Ev(m, v1012)
	mBase = m.M
	v1020 = m.ExcPending
	if v1020 != 0 {
		goto L5
	} else {
		goto L312
	}
L310:
	;
	goto L311
L311:
	;
	goto L49
L312:
	;
	if v1019 == int32(0) {
		goto L314
	} else {
		goto L315
	}
L313:
	;
	goto L311
L314:
	;
	F_dlfree(m, v1019)
	mBase = m.M
	goto L313
L315:
	;
	v1024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1024 == int32(0) {
		goto L314
	} else {
		goto L316
	}
L316:
	;
	v1028 = F_malloc_usable_size(m, v1019)
	mBase = m.M
	v1031 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1028))
	goto L314
L317:
	;
	F__ZN5trx_t10mutex_lockEv(m, v256)
	mBase = m.M
	v1043 = m.ExcPending
	if v1043 != 0 {
		goto L5
	} else {
		goto L318
	}
L318:
	;
	v1044 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v259))+12))
	v1045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1044)), 360, 4)))
	if v1045 != 0 {
		goto L319
	} else {
		goto L320
	}
L319:
	;
	v1049 = v1045
	goto L322
L320:
	;
	goto L321
L321:
	;
	v1113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 1292, 4)))
	if v1113 != 0 {
		goto L339
	} else {
		goto L340
	}
L322:
	;
	v1067 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1049)), 48, 4)))
	F__Z14ut_list_removeI12ut_list_baseI9ib_lock_tMS1_12ut_list_nodeIS1_EEEvRT_PNS6_9elem_typeE(m, v256+int32(1284), v1049)
	mBase = m.M
	v1069 = m.ExcPending
	if v1069 != 0 {
		goto L5
	} else {
		goto L324
	}
L323:
	;
	goto L321
L324:
	;
	v1070 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v259))+12))
	v1072 = v1070 + int32(356)
	v1073 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1072)), 0, 4)))
	if v1073 != 0 {
		goto L326
	} else {
		goto L327
	}
L325:
	;
	if v1067 != 0 {
		v1049 = v1067
		goto L322
	} else {
		goto L338
	}
L326:
	;
	v1074 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1049))+48))
	if v1074 != 0 {
		goto L330
	} else {
		goto L331
	}
L327:
	;
	goto L328
L328:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824017), int32(8594867), int32(333))
	mBase = m.M
	v1093 = m.ExcPending
	if v1093 != 0 {
		goto L5
	} else {
		goto L337
	}
L329:
	;
	v1080 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1049))+48))
	if v1079 != 0 {
		goto L334
	} else {
		goto L335
	}
L330:
	;
	v1075 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1049))+44))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 44, 4))) = v1075
	v1079 = v1075
	goto L329
L331:
	;
	goto L332
L332:
	;
	v1077 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1049))+44))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1072)), 8, 4))) = v1077
	v1079 = v1077
	goto L329
L333:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v1049))+44)) = int64(0)
	v1085 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1072))))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1072)))) = v1085 - int32(1)
	goto L325
L334:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1079)), 48, 4))) = v1080
	goto L333
L335:
	;
	goto L336
L336:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1072)), 4, 4))) = v1080
	goto L333
L337:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L338:
	;
	goto L323
L339:
	;
	v1115 = v1113
	goto L342
L340:
	;
	goto L341
L341:
	;
	goto L349
L342:
	;
	v1133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1115)), 4, 4)))
	v1134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1115)), 56, 1))))
	if v1134&int32(8) != 0 {
		goto L344
	} else {
		goto L345
	}
L343:
	;
	goto L341
L344:
	;
	if v1133 != 0 {
		v1115 = v1133
		goto L342
	} else {
		goto L348
	}
L345:
	;
	v1137 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1115))+12))
	v1138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1137)), 16, 4)))
	v1139 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v259))+12))
	if v1138 != v1139 {
		goto L344
	} else {
		goto L346
	}
L346:
	;
	F__ZL26lock_rec_dequeue_from_pageP9ib_lock_tb(m, v1115, int32(0))
	mBase = m.M
	v1143 = m.ExcPending
	if v1143 != 0 {
		goto L5
	} else {
		goto L347
	}
L347:
	;
	goto L344
L348:
	;
	goto L343
L349:
	;
	v1163 = int32(27587584)
	goto L353
L350:
	;
	goto L365
L352:
	;
	goto L350
L353:
	;
	v1173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 4, 4)))
	v1174 = *(*int32)(unsafe.Add(mBase, _consts[1049]))
	v1175 = int32(1)
	v1179 = v1174 & int32(2147483647)
	if v1179 != v1175 {
		goto L355
	} else {
		goto L356
	}
L354:
	;
	if v1186 != 0 {
		goto L362
	} else {
		goto L363
	}
L355:
	;
	v1182 = v1174 - v1175
	goto L357
L356:
	;
	v1182 = int32(0)
	goto L357
L357:
	;
	if v1179 != int32(2147483647) {
		goto L358
	} else {
		goto L359
	}
L358:
	;
	v1186 = v1182
	goto L360
L359:
	;
	v1186 = int32(0)
	goto L360
L360:
	;
	v1188 = base.AtomicRmwCmpxchg32(m, v1163, int32(0), v1174, v1186)
	if v1188 != v1174 {
		goto L353
	} else {
		goto L361
	}
L361:
	;
	goto L354
L362:
	;
	goto L352
L363:
	;
	v1190 = int32(0)
	if base.B2i32(v1173 == v1190)&base.B2i32(v1190 <= v1174) != 0 {
		goto L362
	} else {
		goto L364
	}
L364:
	;
	F___wasilibc_futex_wake_wasix(m, v1163, v1179)
	mBase = m.M
	goto L362
L365:
	;
	v1201 = F___pthread_mutex_unlock(m, v256+int32(88))
	mBase = m.M
	goto L366
L366:
	;
	m.G0 = v259 + int32(16)
	if v52&int32(1) != 0 {
		goto L368
	} else {
		goto L369
	}
L368:
	;
	v1226 = int32(1)
	v1228 = base.AtomicRmwSub32(m, v86, int32(352), v1226)
	if v1228 == v1226 {
		goto L380
	} else {
		goto L381
	}
L369:
	;
	goto L370
L370:
	;
	v1212 = int32(0)
	v1216 = base.AtomicRmwCmpxchg32(m, int32(18741824), v1212, v1212, int32(2147483647))
	if v1216 != 0 {
		goto L374
	} else {
		goto L375
	}
L371:
	;
	if v1217 == int32(0) {
		goto L368
	} else {
		goto L377
	}
L373:
	;
	goto L371
L374:
	;
	v1217 = int32(10)
	goto L376
L375:
	;
	v1217 = v1212
	goto L376
L376:
	;
	goto L373
L377:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v1224 = m.ExcPending
	if v1224 != 0 {
		goto L5
	} else {
		goto L378
	}
L378:
	;
	goto L368
L379:
	;
	if v52&int32(1) == int32(0) {
		goto L385
	} else {
		goto L386
	}
L380:
	;
	v1231 = int32(0)
	F__ZN10dict_sys_t6removeEP12dict_table_tbb(m, v86, v1231, v1231)
	mBase = m.M
	v1234 = m.ExcPending
	if v1234 != 0 {
		goto L5
	} else {
		goto L383
	}
L381:
	;
	goto L382
L382:
	;
	v1235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 32, 4)))
	if v1235 != v252 {
		goto L379
	} else {
		goto L384
	}
L383:
	;
	goto L379
L384:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v86))+28)) = int32(0)
	v1239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v86))+36)) = v1239 | int32(8388608)
	goto L379
L385:
	;
	goto L388
L386:
	;
	goto L387
L387:
	;
	v1283 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v22))+12))
	if v1283 == int32(0) {
		goto L47
	} else {
		goto L404
	}
L388:
	;
	v1247 = int32(18741824)
	goto L392
L389:
	;
	goto L387
L391:
	;
	goto L389
L392:
	;
	v1257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v1258 = *(*int32)(unsafe.Add(mBase, _consts[1051]))
	v1259 = int32(1)
	v1263 = v1258 & int32(2147483647)
	if v1263 != v1259 {
		goto L394
	} else {
		goto L395
	}
L393:
	;
	if v1270 != 0 {
		goto L401
	} else {
		goto L402
	}
L394:
	;
	v1266 = v1258 - v1259
	goto L396
L395:
	;
	v1266 = int32(0)
	goto L396
L396:
	;
	if v1263 != int32(2147483647) {
		goto L397
	} else {
		goto L398
	}
L397:
	;
	v1270 = v1266
	goto L399
L398:
	;
	v1270 = int32(0)
	goto L399
L399:
	;
	v1272 = base.AtomicRmwCmpxchg32(m, v1247, int32(0), v1258, v1270)
	if v1272 != v1258 {
		goto L392
	} else {
		goto L400
	}
L400:
	;
	goto L393
L401:
	;
	goto L391
L402:
	;
	v1274 = int32(0)
	if base.B2i32(v1257 == v1274)&base.B2i32(v1274 <= v1258) != 0 {
		goto L401
	} else {
		goto L403
	}
L403:
	;
	F___wasilibc_futex_wake_wasix(m, v1247, v1263)
	mBase = m.M
	goto L401
L404:
	;
	v1286 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+40))
	v1287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1286)), 1464, 4)))
	F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v1287+int32(296), v1283)
	mBase = m.M
	v1291 = m.ExcPending
	if v1291 != 0 {
		goto L5
	} else {
		goto L405
	}
L405:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v22))+12)) = int32(0)
	goto L47
L406:
	;
	v1325 = int32(0)
	v1336 = v1314
	goto L46
L407:
	;
	if v1336 != int32(-1) {
		goto L408
	} else {
		goto L409
	}
L408:
	;
	v1341 = F__Z18os_file_close_funci(m, v1336)
	mBase = m.M
	v1342 = m.ExcPending
	if v1342 != 0 {
		goto L5
	} else {
		goto L411
	}
L409:
	;
	goto L410
L410:
	;
	v1343 = int32(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+688)) = v1343
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+160)) = v1343
	*(*uint16)(unsafe.Add(mBase, uint64(uint32(v27))+4)) = uint16(v1343)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27)))) = v1343
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v27))+696)) = int64(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+16)) = v1343
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+712)) = v1343
	v1360 = v22 + int32(180)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+176)) = v1360
	v1363 = v22 + int32(188)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+168)) = v1363
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+164)) = v1363
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+172)) = v1360
	v1367 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v27))+6)))
	v1369 = v1367 & int32(192)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v27))+6)) = uint8(v1369)
	goto L412
L411:
	;
	goto L410
L412:
	;
	v1372 = F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t(m, v25, int32(2), v27)
	mBase = m.M
	v1373 = m.ExcPending
	if v1373 != 0 {
		goto L5
	} else {
		goto L413
	}
L413:
	;
	if v1372 == int32(0) {
		v1389 = v1325
		goto L6
	} else {
		goto L414
	}
L414:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8761577), int32(8702884), int32(189))
	mBase = m.M
	v1380 = m.ExcPending
	if v1380 != 0 {
		goto L5
	} else {
		goto L415
	}
L415:
	;
	goto L2
L416:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 740, 4))) = v1401
	if v1401 != int32(1000) {
		v1550 = v1401
		goto L417
	} else {
		goto L418
	}
L417:
	;
	if v1550 != 0 {
		goto L447
	} else {
		goto L448
	}
L418:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+132)) = int32(8)
	F__ZN5mtr_t6commitEv(m, v27)
	mBase = m.M
	v1409 = m.ExcPending
	if v1409 != 0 {
		goto L5
	} else {
		goto L419
	}
L419:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+168)) = int32(1)
	v1417 = int32(0)
	goto L420
L420:
	;
	v1432 = int32(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+688)) = v1432
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+160)) = v1432
	*(*uint16)(unsafe.Add(mBase, uint64(uint32(v27))+4)) = uint16(v1432)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27)))) = v1432
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v27))+696)) = int64(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+16)) = v1432
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+712)) = v1432
	v1449 = v22 + int32(180)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+176)) = v1449
	v1452 = v22 + int32(188)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+168)) = v1452
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+164)) = v1452
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+172)) = v1449
	v1456 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v27))+6)))
	v1458 = v1456 & int32(192)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v27))+6)) = uint8(v1458)
	goto L422
L422:
	;
	v1460 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v50))+16))
	v1461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1460)), 37, 1))))
	if v1461&int32(64) != 0 {
		goto L424
	} else {
		goto L425
	}
L423:
	;
	v1475 = F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t(m, v25, int32(42), v27)
	mBase = m.M
	v1476 = m.ExcPending
	if v1476 != 0 {
		goto L5
	} else {
		goto L428
	}
L424:
	;
	v1464 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v27))+6)))
	v1466 = v1464 | int32(3)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v27))+6)) = uint8(v1466)
	goto L423
L425:
	;
	goto L426
L426:
	;
	v1468 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1460))+28))
	v1469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1468)), 32, 4)))
	if v1469 == int32(0) {
		goto L423
	} else {
		goto L427
	}
L427:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+16)) = v1468
	goto L423
L428:
	;
	if v1475 != 0 {
		goto L429
	} else {
		goto L430
	}
L429:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8761728), int32(8702884), int32(208))
	mBase = m.M
	v1481 = m.ExcPending
	if v1481 != 0 {
		goto L5
	} else {
		goto L432
	}
L430:
	;
	goto L431
L431:
	;
	v1484 = int32(0)
	v1487 = F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t(m, v22+int32(740), v1484, v25, v1484, int32(1), v27)
	mBase = m.M
	v1488 = m.ExcPending
	if v1488 != 0 {
		goto L5
	} else {
		goto L433
	}
L432:
	;
	goto L2
L433:
	;
	v1489 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v22))+740))
	if v1489 != int32(14) {
		v1550 = v1489
		goto L417
	} else {
		goto L434
	}
L434:
	;
	if base.Ui32(int32(99)) < base.Ui32(v1417) {
		v1550 = v1489
		goto L417
	} else {
		goto L435
	}
L435:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+132)) = int32(8)
	F__ZN5mtr_t6commitEv(m, v27)
	mBase = m.M
	v1497 = m.ExcPending
	if v1497 != 0 {
		goto L5
	} else {
		goto L436
	}
L436:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+168)) = int32(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 744, 8))) = int64(50000000)
	v1508 = m.G0
	v1510 = v1508 - int32(16)
	m.G0 = v1510
	v1512 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(744))), 0, 8)))
	if v1512 <= int64(0) {
		goto L438
	} else {
		goto L439
	}
L437:
	;
	v1417 = v1417 + int32(1)
	goto L420
L438:
	;
	m.G0 = v1510 + int32(16)
	goto L437
L439:
	;
	v1516 = base.I64_div_u_s(v1512, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1510)), 0, 8))) = v1516
	v1520 = v1516*int64(3294967296) + v1512
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1510)), 8, 4))) = uint32(v1520)
	v1522 = m.G1
	goto L440
L440:
	;
	v1528 = F_clock_nanosleep(m, v1510)
	mBase = m.M
	if v1528 != 0 {
		goto L442
	} else {
		goto L443
	}
L441:
	;
	goto L438
L442:
	;
	v1529 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1529)), 0, 4))) = v1528
	v1533 = int32(-1)
	goto L444
L443:
	;
	v1533 = int32(0)
	goto L444
L444:
	;
	if v1533 != int32(-1) {
		goto L438
	} else {
		goto L445
	}
L445:
	;
	v1536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1522)), 0, 4)))
	if v1536 == int32(27) {
		goto L440
	} else {
		goto L446
	}
L446:
	;
	goto L441
L447:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+132)) = int32(8)
	F__ZN5mtr_t6commitEv(m, v27)
	mBase = m.M
	v1577 = m.ExcPending
	if v1577 != 0 {
		goto L5
	} else {
		goto L451
	}
L448:
	;
	v1568 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+72)))
	if v1568 != int32(10) {
		goto L447
	} else {
		goto L449
	}
L449:
	;
	F__Z17btr_reset_instantRK12dict_index_tbP5mtr_t(m, v50, int32(1), v27)
	mBase = m.M
	v1573 = m.ExcPending
	if v1573 != 0 {
		goto L5
	} else {
		goto L450
	}
L450:
	;
	goto L447
L451:
	;
	goto L4
L452:
	;
	return int32(0)
L453:
	;
	{
		m.ExcTag = uint32(v1597)
		m.ExcVals[0] = uint64(v1598)
		m.ExcPending = 1
	}
	goto L452
L454:
	;
	v1608 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+40))
	v1609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1608)), 1464, 4)))
	v1610 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v22))+12))
	v1613 = base.AtomicRmwSub32(m, v1389, int32(352), int32(1))
	F__Z11mdl_releaseP3THDP10MDL_ticket(m, v1609, v1610)
	mBase = m.M
	v1615 = m.ExcPending
	if v1615 != 0 {
		goto L452
	} else {
		goto L457
	}
L455:
	;
	goto L456
L456:
	;
	v1618 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v22))+740))
	F__ZN5mtr_tD2Ev(m, v27)
	mBase = m.M
	v1620 = m.ExcPending
	if v1620 != 0 {
		goto L452
	} else {
		goto L458
	}
L457:
	;
	goto L456
L458:
	;
	m.G0 = v22 + int32(752)
	return v1618
}

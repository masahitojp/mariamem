package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Item_in_subselect24create_in_to_exists_condEP4JOIN(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v62 int32
	_ = v62
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v107 int32
	_ = v107
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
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
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v268 int64
	_ = v268
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v294 int64
	_ = v294
	var v299 int64
	_ = v299
	var v304 int32
	_ = v304
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int64
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v364 int64
	_ = v364
	var v369 int64
	_ = v369
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v379 int64
	_ = v379
	var v381 int32
	_ = v381
	var v386 int32
	_ = v386
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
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
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v412 int32
	_ = v412
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int64
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v461 int64
	_ = v461
	var v466 int64
	_ = v466
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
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
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v517 int32
	_ = v517
	var v520 int32
	_ = v520
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v533 int32
	_ = v533
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v538 int64
	_ = v538
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v572 int64
	_ = v572
	var v577 int64
	_ = v577
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v588 int64
	_ = v588
	var v590 int32
	_ = v590
	var v595 int32
	_ = v595
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v603 int64
	_ = v603
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v657 int32
	_ = v657
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v662 int64
	_ = v662
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v684 int32
	_ = v684
	var v696 int64
	_ = v696
	var v701 int64
	_ = v701
	var v706 int32
	_ = v706
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v712 int64
	_ = v712
	var v714 int32
	_ = v714
	var v719 int32
	_ = v719
	var v723 int32
	_ = v723
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v739 int32
	_ = v739
	var v742 int32
	_ = v742
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v787 int32
	_ = v787
	var v790 int32
	_ = v790
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v803 int32
	_ = v803
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v810 int32
	_ = v810
	var v816 int64
	_ = v816
	var v826 int32
	_ = v826
	var v828 int32
	_ = v828
	var v830 int32
	_ = v830
	var v842 int64
	_ = v842
	var v847 int64
	_ = v847
	var v852 int32
	_ = v852
	var v854 int32
	_ = v854
	var v859 int64
	_ = v859
	var v861 int32
	_ = v861
	var v866 int32
	_ = v866
	var v870 int32
	_ = v870
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v874 int32
	_ = v874
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v894 int32
	_ = v894
	var v907 int32
	_ = v907
	var v909 int32
	_ = v909
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v913 int32
	_ = v913
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v917 int32
	_ = v917
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v923 int32
	_ = v923
	var v924 int32
	_ = v924
	var v927 int32
	_ = v927
	var v932 int64
	_ = v932
	var v936 int32
	_ = v936
	var v938 int32
	_ = v938
	var v939 int32
	_ = v939
	var v944 int64
	_ = v944
	var v947 int32
	_ = v947
	var v952 int32
	_ = v952
	var v957 int32
	_ = v957
	var v958 int32
	_ = v958
	var v966 int32
	_ = v966
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v975 int32
	_ = v975
	var v976 int32
	_ = v976
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v984 int32
	_ = v984
	var v986 int32
	_ = v986
	var v987 int32
	_ = v987
	var v993 int32
	_ = v993
	var v994 int32
	_ = v994
	var v995 int32
	_ = v995
	var v996 int32
	_ = v996
	var v997 int32
	_ = v997
	var v998 int32
	_ = v998
	var v999 int32
	_ = v999
	var v1000 int32
	_ = v1000
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1009 int32
	_ = v1009
	var v1010 int32
	_ = v1010
	var v1012 int32
	_ = v1012
	var v1013 int32
	_ = v1013
	var v1019 int32
	_ = v1019
	var v1020 int32
	_ = v1020
	var v1021 int32
	_ = v1021
	var v1027 int32
	_ = v1027
	var v1028 int32
	_ = v1028
	var v1029 int32
	_ = v1029
	var v1032 int32
	_ = v1032
	var v1034 int32
	_ = v1034
	var v1036 int64
	_ = v1036
	var v1045 int32
	_ = v1045
	var v1047 int32
	_ = v1047
	var v1049 int32
	_ = v1049
	var v1051 int32
	_ = v1051
	var v1052 int32
	_ = v1052
	var v1059 int32
	_ = v1059
	var v1061 int64
	_ = v1061
	var v1093 int64
	_ = v1093
	var v1095 int64
	_ = v1095
	var v1100 int32
	_ = v1100
	var v1102 int32
	_ = v1102
	var v1104 int32
	_ = v1104
	var v1110, v1110__h uint64
	_, _ = v1110, v1110__h
	var v1131 int32
	_ = v1131
	var v1132 int32
	_ = v1132
	var v1134 int32
	_ = v1134
	var v1135 int32
	_ = v1135
	var v1141 int32
	_ = v1141
	var v1142 int32
	_ = v1142
	var v1143 int32
	_ = v1143
	var v1145 int32
	_ = v1145
	var v1146 int32
	_ = v1146
	var v1152 int32
	_ = v1152
	var v1153 int32
	_ = v1153
	var v1154 int32
	_ = v1154
	var v1160 int32
	_ = v1160
	var v1161 int32
	_ = v1161
	var v1162 int32
	_ = v1162
	var v1163 int32
	_ = v1163
	var v1169 int64
	_ = v1169
	var v1179 int32
	_ = v1179
	var v1181 int32
	_ = v1181
	var v1183 int32
	_ = v1183
	var v1194 int64
	_ = v1194
	var v1199 int64
	_ = v1199
	var v1204 int32
	_ = v1204
	var v1209 int32
	_ = v1209
	var v1210 int32
	_ = v1210
	var v1212 int32
	_ = v1212
	var v1213 int32
	_ = v1213
	var v1219 int32
	_ = v1219
	var v1220 int32
	_ = v1220
	var v1221 int32
	_ = v1221
	var v1222 int32
	_ = v1222
	var v1228 int32
	_ = v1228
	var v1231 int32
	_ = v1231
	var v1232 int32
	_ = v1232
	var v1233 int32
	_ = v1233
	var v1234 int32
	_ = v1234
	var v1235 int32
	_ = v1235
	var v1236 int32
	_ = v1236
	var v1241 int32
	_ = v1241
	var v1244 int32
	_ = v1244
	var v1245 int32
	_ = v1245
	var v1246 int32
	_ = v1246
	var v1247 int32
	_ = v1247
	var v1248 int32
	_ = v1248
	var v1251 int32
	_ = v1251
	var v1252 int32
	_ = v1252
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
	var v1259 int32
	_ = v1259
	var v1260 int32
	_ = v1260
	var v1261 int32
	_ = v1261
	var v1262 int32
	_ = v1262
	var v1263 int32
	_ = v1263
	var v1266 int32
	_ = v1266
	var v1270 int32
	_ = v1270
	var v1273 int32
	_ = v1273
	var v1274 int32
	_ = v1274
	var v1276 int32
	_ = v1276
	var v1277 int32
	_ = v1277
	var v1283 int32
	_ = v1283
	var v1287 int32
	_ = v1287
	var v1288 int32
	_ = v1288
	var v1289 int32
	_ = v1289
	var v1290 int32
	_ = v1290
	var v1292 int32
	_ = v1292
	var v1296 int64
	_ = v1296
	var v1306 int32
	_ = v1306
	var v1308 int32
	_ = v1308
	var v1310 int32
	_ = v1310
	var v1320 int32
	_ = v1320
	var v1325 int64
	_ = v1325
	var v1330 int64
	_ = v1330
	var v1335 int32
	_ = v1335
	var v1337 int32
	_ = v1337
	var v1341 int32
	_ = v1341
	var v1344 int32
	_ = v1344
	var v1345 int32
	_ = v1345
	var v1347 int32
	_ = v1347
	var v1348 int32
	_ = v1348
	var v1354 int32
	_ = v1354
	var v1358 int32
	_ = v1358
	var v1359 int32
	_ = v1359
	var v1360 int32
	_ = v1360
	var v1373 int32
	_ = v1373
	var v1377 int32
	_ = v1377
	var v1378 int32
	_ = v1378
	var v1380 int32
	_ = v1380
	var v1381 int32
	_ = v1381
	var v1387 int32
	_ = v1387
	var v1388 int32
	_ = v1388
	var v1389 int32
	_ = v1389
	var v1391 int32
	_ = v1391
	var v1392 int32
	_ = v1392
	var v1398 int32
	_ = v1398
	var v1399 int32
	_ = v1399
	var v1400 int32
	_ = v1400
	var v1406 int32
	_ = v1406
	var v1407 int32
	_ = v1407
	var v1408 int32
	_ = v1408
	var v1409 int32
	_ = v1409
	var v1415 int64
	_ = v1415
	var v1425 int32
	_ = v1425
	var v1427 int32
	_ = v1427
	var v1429 int32
	_ = v1429
	var v1441 int64
	_ = v1441
	var v1446 int64
	_ = v1446
	var v1451 int32
	_ = v1451
	var v1456 int32
	_ = v1456
	var v1459 int32
	_ = v1459
	var v1460 int32
	_ = v1460
	var v1461 int32
	_ = v1461
	var v1462 int32
	_ = v1462
	var v1463 int32
	_ = v1463
	var v1464 int32
	_ = v1464
	var v1469 int32
	_ = v1469
	var v1472 int32
	_ = v1472
	var v1473 int32
	_ = v1473
	var v1474 int32
	_ = v1474
	var v1475 int32
	_ = v1475
	var v1476 int32
	_ = v1476
	var v1479 int32
	_ = v1479
	var v1480 int32
	_ = v1480
	var v1481 int32
	_ = v1481
	var v1482 int32
	_ = v1482
	var v1483 int32
	_ = v1483
	var v1484 int32
	_ = v1484
	var v1485 int32
	_ = v1485
	var v1486 int32
	_ = v1486
	var v1487 int32
	_ = v1487
	var v1488 int32
	_ = v1488
	var v1489 int32
	_ = v1489
	var v1490 int32
	_ = v1490
	var v1491 int32
	_ = v1491
	var v1494 int32
	_ = v1494
	var v1498 int32
	_ = v1498
	var v1501 int32
	_ = v1501
	var v1502 int32
	_ = v1502
	var v1504 int32
	_ = v1504
	var v1505 int32
	_ = v1505
	var v1511 int32
	_ = v1511
	var v1515 int32
	_ = v1515
	var v1516 int32
	_ = v1516
	var v1517 int32
	_ = v1517
	var v1518 int32
	_ = v1518
	var v1520 int32
	_ = v1520
	var v1524 int64
	_ = v1524
	var v1534 int32
	_ = v1534
	var v1536 int32
	_ = v1536
	var v1538 int32
	_ = v1538
	var v1548 int32
	_ = v1548
	var v1553 int64
	_ = v1553
	var v1558 int64
	_ = v1558
	var v1563 int32
	_ = v1563
	var v1565 int32
	_ = v1565
	var v1571 int32
	_ = v1571
	var v1572 int32
	_ = v1572
	var v1573 int32
	_ = v1573
	var v1575 int32
	_ = v1575
	var v1576 int32
	_ = v1576
	var v1582 int32
	_ = v1582
	var v1583 int32
	_ = v1583
	var v1584 int32
	_ = v1584
	var v1585 int32
	_ = v1585
	var v1589 int32
	_ = v1589
	var v1598 int32
	_ = v1598
	var v1599 int32
	_ = v1599
	var v1601 int32
	_ = v1601
	var v1603 int32
	_ = v1603
	var v1607 int32
	_ = v1607
	var v1609 int32
	_ = v1609
	var v1612 int32
	_ = v1612
	var v1613 int32
	_ = v1613
	var v1615 int32
	_ = v1615
	var v1616 int32
	_ = v1616
	var v1622 int32
	_ = v1622
	var v1624 int32
	_ = v1624
	var v1630 int32
	_ = v1630
	var v1634 int32
	_ = v1634
	var v1643 int32
	_ = v1643
	var v1644 int32
	_ = v1644
	var v1646 int32
	_ = v1646
	var v1647 int32
	_ = v1647
	var v1653 int32
	_ = v1653
	var v1654 int32
	_ = v1654
	var v1655 int32
	_ = v1655
	var v1657 int32
	_ = v1657
	var v1658 int32
	_ = v1658
	var v1664 int32
	_ = v1664
	var v1665 int32
	_ = v1665
	var v1666 int32
	_ = v1666
	var v1667 int32
	_ = v1667
	var v1668 int32
	_ = v1668
	var v1669 int32
	_ = v1669
	var v1670 int32
	_ = v1670
	var v1671 int32
	_ = v1671
	var v1675 int32
	_ = v1675
	var v1676 int32
	_ = v1676
	var v1680 int32
	_ = v1680
	var v1681 int32
	_ = v1681
	var v1683 int32
	_ = v1683
	var v1684 int32
	_ = v1684
	var v1690 int32
	_ = v1690
	var v1691 int32
	_ = v1691
	var v1692 int32
	_ = v1692
	var v1698 int32
	_ = v1698
	var v1699 int32
	_ = v1699
	var v1702 int32
	_ = v1702
	var v1705 int32
	_ = v1705
	var v1707 int32
	_ = v1707
	var v1709 int64
	_ = v1709
	var v1718 int32
	_ = v1718
	var v1720 int32
	_ = v1720
	var v1722 int32
	_ = v1722
	var v1724 int32
	_ = v1724
	var v1725 int32
	_ = v1725
	var v1732 int32
	_ = v1732
	var v1734 int64
	_ = v1734
	var v1766 int64
	_ = v1766
	var v1768 int64
	_ = v1768
	var v1773 int32
	_ = v1773
	var v1775 int32
	_ = v1775
	var v1777 int32
	_ = v1777
	var v1783, v1783__h uint64
	_, _ = v1783, v1783__h
	var v1804 int32
	_ = v1804
	var v1807 int32
	_ = v1807
	var v1809 int32
	_ = v1809
	var v1810 int32
	_ = v1810
	var v1815 int32
	_ = v1815
	var v1816 int32
	_ = v1816
	var v1818 int32
	_ = v1818
	var v1819 int32
	_ = v1819
	var v1825 int32
	_ = v1825
	var v1826 int32
	_ = v1826
	var v1827 int32
	_ = v1827
	var v1829 int32
	_ = v1829
	var v1830 int32
	_ = v1830
	var v1836 int32
	_ = v1836
	var v1837 int32
	_ = v1837
	var v1838 int32
	_ = v1838
	var v1844 int32
	_ = v1844
	var v1845 int32
	_ = v1845
	var v1846 int32
	_ = v1846
	var v1847 int32
	_ = v1847
	var v1853 int64
	_ = v1853
	var v1863 int32
	_ = v1863
	var v1865 int32
	_ = v1865
	var v1867 int32
	_ = v1867
	var v1879 int64
	_ = v1879
	var v1884 int64
	_ = v1884
	var v1889 int32
	_ = v1889
	var v1894 int32
	_ = v1894
	var v1895 int32
	_ = v1895
	var v1897 int32
	_ = v1897
	var v1898 int32
	_ = v1898
	var v1904 int32
	_ = v1904
	var v1905 int32
	_ = v1905
	var v1906 int32
	_ = v1906
	var v1908 int32
	_ = v1908
	var v1909 int32
	_ = v1909
	var v1915 int32
	_ = v1915
	var v1916 int32
	_ = v1916
	var v1917 int32
	_ = v1917
	var v1923 int32
	_ = v1923
	var v1924 int32
	_ = v1924
	var v1927 int32
	_ = v1927
	var v1928 int32
	_ = v1928
	var v1934 int64
	_ = v1934
	var v1944 int32
	_ = v1944
	var v1946 int32
	_ = v1946
	var v1948 int32
	_ = v1948
	var v1959 int64
	_ = v1959
	var v1964 int64
	_ = v1964
	var v1969 int32
	_ = v1969
	var v1974 int32
	_ = v1974
	var v1975 int32
	_ = v1975
	var v1977 int32
	_ = v1977
	var v1978 int32
	_ = v1978
	var v1984 int32
	_ = v1984
	var v1985 int32
	_ = v1985
	var v1986 int32
	_ = v1986
	var v1987 int32
	_ = v1987
	var v1993 int32
	_ = v1993
	var v1994 int32
	_ = v1994
	var v1995 int32
	_ = v1995
	var v1996 int32
	_ = v1996
	var v1997 int32
	_ = v1997
	var v1998 int32
	_ = v1998
	var v2003 int32
	_ = v2003
	var v2006 int32
	_ = v2006
	var v2007 int32
	_ = v2007
	var v2008 int32
	_ = v2008
	var v2009 int32
	_ = v2009
	var v2010 int32
	_ = v2010
	var v2013 int32
	_ = v2013
	var v2014 int32
	_ = v2014
	var v2015 int32
	_ = v2015
	var v2016 int32
	_ = v2016
	var v2017 int32
	_ = v2017
	var v2018 int32
	_ = v2018
	var v2019 int32
	_ = v2019
	var v2020 int32
	_ = v2020
	var v2021 int32
	_ = v2021
	var v2022 int32
	_ = v2022
	var v2023 int32
	_ = v2023
	var v2024 int32
	_ = v2024
	var v2025 int32
	_ = v2025
	var v2028 int32
	_ = v2028
	var v2032 int32
	_ = v2032
	var v2035 int32
	_ = v2035
	var v2036 int32
	_ = v2036
	var v2038 int32
	_ = v2038
	var v2039 int32
	_ = v2039
	var v2045 int32
	_ = v2045
	var v2046 int32
	_ = v2046
	var v2049 int32
	_ = v2049
	var v2050 int32
	_ = v2050
	var v2051 int32
	_ = v2051
	var v2052 int32
	_ = v2052
	var v2054 int32
	_ = v2054
	var v2058 int64
	_ = v2058
	var v2068 int32
	_ = v2068
	var v2070 int32
	_ = v2070
	var v2072 int32
	_ = v2072
	var v2082 int32
	_ = v2082
	var v2087 int64
	_ = v2087
	var v2092 int64
	_ = v2092
	var v2097 int32
	_ = v2097
	var v2099 int32
	_ = v2099
	var v2100 int32
	_ = v2100
	var v2102 int32
	_ = v2102
	var v2103 int32
	_ = v2103
	var v2109 int32
	_ = v2109
	var v2112 int32
	_ = v2112
	var v2113 int32
	_ = v2113
	var v2114 int32
	_ = v2114
	var v2115 int32
	_ = v2115
	var v2117 int32
	_ = v2117
	var v2121 int64
	_ = v2121
	var v2131 int32
	_ = v2131
	var v2133 int32
	_ = v2133
	var v2135 int32
	_ = v2135
	var v2145 int32
	_ = v2145
	var v2150 int64
	_ = v2150
	var v2155 int64
	_ = v2155
	var v2160 int32
	_ = v2160
	var v2162 int32
	_ = v2162
	var v2163 int32
	_ = v2163
	var v2168 int32
	_ = v2168
	var v2171 int32
	_ = v2171
	var v2172 int32
	_ = v2172
	var v2174 int32
	_ = v2174
	var v2175 int32
	_ = v2175
	var v2181 int32
	_ = v2181
	var v2185 int32
	_ = v2185
	var v2186 int32
	_ = v2186
	var v2187 int32
	_ = v2187
	var v2200 int32
	_ = v2200
	var v2204 int32
	_ = v2204
	var v2205 int32
	_ = v2205
	var v2206 int32
	_ = v2206
	var v2213 int32
	_ = v2213
	var v2214 int32
	_ = v2214
	var v2215 int32
	_ = v2215
	var v2216 int32
	_ = v2216
	var v2217 int32
	_ = v2217
	var v2218 int32
	_ = v2218
	var v2223 int32
	_ = v2223
	var v2226 int32
	_ = v2226
	var v2227 int32
	_ = v2227
	var v2229 int32
	_ = v2229
	var v2230 int32
	_ = v2230
	var v2236 int32
	_ = v2236
	var v2240 int32
	_ = v2240
	var v2241 int32
	_ = v2241
	var v2242 int32
	_ = v2242
	var v2243 int32
	_ = v2243
	var v2245 int32
	_ = v2245
	var v2249 int64
	_ = v2249
	var v2259 int32
	_ = v2259
	var v2261 int32
	_ = v2261
	var v2263 int32
	_ = v2263
	var v2273 int32
	_ = v2273
	var v2278 int64
	_ = v2278
	var v2283 int64
	_ = v2283
	var v2288 int32
	_ = v2288
	var v2290 int32
	_ = v2290
	var v2294 int32
	_ = v2294
	var v2297 int32
	_ = v2297
	var v2298 int32
	_ = v2298
	var v2300 int32
	_ = v2300
	var v2301 int32
	_ = v2301
	var v2307 int32
	_ = v2307
	var v2311 int32
	_ = v2311
	var v2312 int32
	_ = v2312
	var v2313 int32
	_ = v2313
	var v2326 int32
	_ = v2326
	var v2333 int32
	_ = v2333
	var v2338 int32
	_ = v2338
	var v2339 int32
	_ = v2339
	var v2340 int32
	_ = v2340
	var v2357 int32
	_ = v2357
	var v2372 int32
	_ = v2372
	var v2375 int32
	_ = v2375
	var v2389 int32
	_ = v2389
	var v2391 int32
	_ = v2391
	var v2396 int32
	_ = v2396
	var v2398 int32
	_ = v2398
	var v2399 int32
	_ = v2399
	var v2400 int32
	_ = v2400
	var v2401 int32
	_ = v2401
	var v2403 int32
	_ = v2403
	var v2404 int32
	_ = v2404
	var v2405 int32
	_ = v2405
	var v2406 int32
	_ = v2406
	var v2408 int32
	_ = v2408
	var v2410 int32
	_ = v2410
	var v2411 int32
	_ = v2411
	var v2415 int64
	_ = v2415
	var v2417 int32
	_ = v2417
	var v2418 int32
	_ = v2418
	var v2419 int32
	_ = v2419
	var v2424 int32
	_ = v2424
	var v2428 int32
	_ = v2428
	var v2430 int32
	_ = v2430
	var v2431 int32
	_ = v2431
	var v2432 int32
	_ = v2432
	var v2433 int32
	_ = v2433
	var v2434 int32
	_ = v2434
	var v2439 int32
	_ = v2439
	var v2440 int32
	_ = v2440
	var v2441 int32
	_ = v2441
	var v2442 int32
	_ = v2442
	var v2444 int32
	_ = v2444
	var v2449 int32
	_ = v2449
	var v2484 int32
	_ = v2484
	var v2485 int32
	_ = v2485
	var v2486 int32
	_ = v2486
	var v2487 int32
	_ = v2487
	var v2488 int32
	_ = v2488
	var v2489 int32
	_ = v2489
	var v2490 int32
	_ = v2490
	var v2491 int32
	_ = v2491
	var v2492 int32
	_ = v2492
	var v2493 int32
	_ = v2493
	var v2496 int32
	_ = v2496
	var v2497 int32
	_ = v2497
	var v2498 int32
	_ = v2498
	var v2499 int32
	_ = v2499
	var v2501 int32
	_ = v2501
	var v2502 int32
	_ = v2502
	var v2503 int32
	_ = v2503
	var v2505 int32
	_ = v2505
	var v2508 int32
	_ = v2508
	var v2509 int32
	_ = v2509
	var v2510 int32
	_ = v2510
	var v2511 int32
	_ = v2511
	var v2512 int32
	_ = v2512
	var v2514 int32
	_ = v2514
	var v2515 int32
	_ = v2515
	var v2517 int32
	_ = v2517
	v3 = int32(0)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 684, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, v19)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 1))))
	if v26&int32(64) != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v164 = l1 + int32(904)
	v166 = l1 + int32(900)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 684, 4)))
	v170 = m.T0[v169].(func(*base.Module, int32) int32)(m, v167)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L1
	} else {
		goto L24
	}
L4:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	if v29 != 0 {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	if base.Ui32(v22) <= base.Ui32(int32(1)) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 68, 2))))
	if v33&int32(1) == int32(0) {
		goto L3
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4)))
	v40 = F_alloc_root(m, v39, v22)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L1
	} else {
		goto L10
	}
L9:
	;
	goto L8
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v40
	if v22 == int32(0) {
		goto L3
	} else {
		goto L11
	}
L11:
	;
	if v40 == int32(0) {
		goto L3
	} else {
		goto L12
	}
L12:
	;
	v47 = int32(3)
	v48 = v22 & v47
	v49 = int32(0)
	if base.Ui32(v47) <= base.Ui32(v22-int32(1)) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v62 = v49
	goto L16
L14:
	;
	v107 = v49
	goto L15
L15:
	;
	v125 = v107
	v129 = v48
	goto L20
L16:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	v76 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+v62)), 0, 1))) = uint8(v76)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+v62+v76)), 0, 1))) = uint8(v76)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+v62+int32(2))), 0, 1))) = uint8(v76)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v62+int32(3))), 0, 1))) = uint8(v76)
	v97 = v62 + int32(4)
	if v22&int32(-4) != v97 {
		v62 = v97
		goto L16
	} else {
		goto L18
	}
L17:
	;
	if v48 == int32(0) {
		goto L3
	} else {
		goto L19
	}
L18:
	;
	goto L17
L19:
	;
	v107 = v97
	goto L15
L20:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	v139 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v125)), 0, 1))) = uint8(v139)
	v144 = v129 - v139
	if v144 != 0 {
		v125 = v125 + v139
		v129 = v144
		goto L20
	} else {
		goto L22
	}
L21:
	;
	goto L3
L22:
	;
	goto L21
L23:
	;
	v2485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v2486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2485)), 0, 4)))
	v2487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2486)), 284, 4)))
	v2488 = m.T0[v2487].(func(*base.Module, int32) int32)(m, v2485)
	mBase = m.M
	v2489 = m.ExcPending
	if v2489 != 0 {
		goto L1
	} else {
		goto L598
	}
L24:
	;
	if v170 == int32(1) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v174 = m.G0
	v176 = v174 - int32(16)
	m.G0 = v176
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 568, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 392, 4)))
	if v179 != 0 {
		goto L33
	} else {
		goto L34
	}
L26:
	;
	goto L27
L27:
	;
	v907 = m.G0
	v909 = v907 - int32(16)
	m.G0 = v909
	v911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 568, 4)))
	v912 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v912)), 0, 4)))
	v914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 684, 4)))
	v915 = m.T0[v914].(func(*base.Module, int32) int32)(m, v912)
	mBase = m.M
	v916 = m.ExcPending
	if v916 != 0 {
		goto L1
	} else {
		goto L204
	}
L28:
	;
	m.G0 = v176 + int32(16)
	v2484 = v894
	goto L23
L29:
	;
	v894 = int32(1)
	goto L28
L30:
	;
	if v212 != 0 {
		goto L164
	} else {
		goto L165
	}
L31:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 360, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 320, 4)))
	if v222 != 0 {
		goto L46
	} else {
		goto L47
	}
L32:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 204, 4)))
	m.T0[v204].(func(*base.Module, int32, int32))(m, v176+int32(8), l0)
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L1
	} else {
		goto L39
	}
L33:
	;
	v180 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))) = v180
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = v180
	v200 = v3
	goto L32
L34:
	;
	goto L35
L35:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 396, 4)))
	v185 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))) = v185
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = v185
	if v184 != 0 {
		v200 = v3
		goto L32
	} else {
		goto L36
	}
L36:
	;
	v189 = int32(1)
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 496, 4)))
	if v190&int32(8) != 0 {
		v200 = v189
		goto L32
	} else {
		goto L37
	}
L37:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 332, 4)))
	if v193|v190&int32(16) == int32(0) {
		goto L31
	} else {
		goto L38
	}
L38:
	;
	v200 = v189
	goto L32
L39:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	goto L40
L40:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 20, 4)))
	v212 = F_alloc_root(m, v210, int32(164))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	m.ExcPending = 0
	m.G0 = v176
	F__ZSt9terminatev(m)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L1
	} else {
		goto L44
	}
L43:
	;
	goto L30
L44:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L45:
	;
	v603 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16778224, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 8, 8))) = v603
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4)))
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	goto L135
L46:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 8, 4)))
	v239 = m.T0[v238].(func(*base.Module, int32, int32, int32, int32) int32)(m, v234, v235, v236, v221)
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L1
	} else {
		goto L53
	}
L47:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 8, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 12, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4)))
	if v225 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 24, 4)))
	if base.Ui32(int32(3)) <= base.Ui32(v226-int32(1)) {
		goto L46
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 152, 4)))
	if v231 != 0 {
		goto L45
	} else {
		goto L52
	}
L51:
	;
	goto L45
L52:
	;
	goto L46
L53:
	;
	v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 1))))
	if v241&int32(64) != 0 {
		v484 = v239
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v486 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 1))))
	if v486&int32(64) != 0 {
		v585 = v484
		goto L108
	} else {
		goto L109
	}
L55:
	;
	v244 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 68, 2))))
	if v244&int32(1) == int32(0) {
		v484 = v239
		goto L54
	} else {
		goto L56
	}
L56:
	;
	goto L57
L57:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 20, 4)))
	v252 = F_alloc_root(m, v250, int32(136))
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	if v252 != 0 {
		goto L62
	} else {
		goto L63
	}
L59:
	;
	m.ExcPending = 0
	m.G0 = v176
	F__ZSt9terminatev(m)
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L1
	} else {
		goto L61
	}
L60:
	;
	goto L58
L61:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L62:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v261 = F__ZN4ItemC2EP3THD(m, v252, v260)
	mBase = m.M
	v262 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 96, 4))) = v262
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 80, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 112, 1))) = uint8(v262)
	v268 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 104, 8))) = v268
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 88, 4))) = v221
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 120, 8))) = v268
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 84, 4))) = v261 + int32(88)
	v278 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 68, 2))))
	v280 = v278 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 68, 2))) = uint16(v280)
	v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4))) = int32(16361128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 70, 2))) = uint16(v282)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 132, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 128, 4))) = int32(16246564)
	v294 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4))) = int32(16245664)
	v299 = v294 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v299)>>(uint(int64(32))%64))) != 0 {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	goto L64
L64:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 68, 2))))
	if v310&int32(1) != 0 {
		goto L68
	} else {
		goto L69
	}
L65:
	;
	v304 = int32(-1)
	goto L67
L66:
	;
	v304 = base.I32_wrap_i64(v299)
	goto L67
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 4, 4))) = v304
	goto L64
L68:
	;
	F__ZN17Item_in_subselect43disable_cond_guard_for_const_null_left_exprEi(m, l0)
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L1
	} else {
		goto L71
	}
L69:
	;
	v376 = v252
	goto L70
L70:
	;
	v379 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16007648, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 52, 8))) = v379
	v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 68, 1))))
	if v381&int32(4) == int32(0) {
		goto L82
	} else {
		goto L83
	}
L71:
	;
	goto L72
L72:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 20, 4)))
	v318 = F_alloc_root(m, v316, int32(136))
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	if v318 == int32(0) {
		goto L29
	} else {
		goto L77
	}
L74:
	;
	m.ExcPending = 0
	m.G0 = v176
	F__ZSt9terminatev(m)
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L1
	} else {
		goto L76
	}
L75:
	;
	goto L73
L76:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L77:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	v330 = int64(0)
	v331 = F__ZN4ItemC2EP3THD(m, v318, v328)
	mBase = m.M
	v332 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 96, 4))) = v332
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 80, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 112, 1))) = uint8(v332)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 104, 8))) = v330
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 88, 4))) = v252
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 120, 8))) = v330
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 84, 4))) = v331 + int32(88)
	v348 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 68, 2))))
	v350 = v348 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 68, 2))) = uint16(v350)
	v352 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4))) = int32(16361128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 70, 2))) = uint16(v352)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 132, 4))) = v329
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 128, 4))) = int32(16830828)
	v364 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4))) = int32(16829928)
	v369 = v364 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v369)>>(uint(int64(32))%64))) != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	v376 = v331
	goto L70
L79:
	;
	v374 = int32(-1)
	goto L81
L80:
	;
	v374 = base.I32_wrap_i64(v369)
	goto L81
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 4, 4))) = v374
	goto L78
L82:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 496, 4))) = v386 | int32(256)
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 4)))
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 44, 4)))
	v394 = m.T0[v393].(func(*base.Module, int32, int32, int32) int32)(m, v376, v390, int32(0))
	mBase = m.M
	v395 = m.ExcPending
	if v395 != 0 {
		goto L1
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = v376
	goto L87
L85:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 496, 4))) = v396 & int32(-257)
	if v394 != 0 {
		goto L29
	} else {
		goto L86
	}
L86:
	;
	goto L84
L87:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 20, 4)))
	v405 = F_alloc_root(m, v403, int32(152))
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	if v405 == int32(0) {
		goto L92
	} else {
		goto L93
	}
L89:
	;
	m.ExcPending = 0
	m.G0 = v176
	F__ZSt9terminatev(m)
	mBase = m.M
	v412 = m.ExcPending
	if v412 != 0 {
		goto L1
	} else {
		goto L91
	}
L90:
	;
	goto L88
L91:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L92:
	;
	v484 = int32(0)
	goto L54
L93:
	;
	goto L94
L94:
	;
	goto L95
L95:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 20, 4)))
	v419 = F_alloc_root(m, v417, int32(136))
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	if v419 != 0 {
		goto L100
	} else {
		goto L101
	}
L97:
	;
	m.ExcPending = 0
	m.G0 = v176
	F__ZSt9terminatev(m)
	mBase = m.M
	v426 = m.ExcPending
	if v426 != 0 {
		goto L1
	} else {
		goto L99
	}
L98:
	;
	goto L96
L99:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L100:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v428 = int64(0)
	v429 = F__ZN4ItemC2EP3THD(m, v419, v427)
	mBase = m.M
	v430 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 96, 4))) = v430
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 80, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 112, 1))) = uint8(v430)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 104, 8))) = v428
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 88, 4))) = v221
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 120, 8))) = v428
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 84, 4))) = v429 + int32(88)
	v446 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 68, 2))))
	v448 = v446 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 68, 2))) = uint16(v448)
	v450 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 4))) = int32(16361128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 70, 2))) = uint16(v450)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 128, 4))) = int32(16245612)
	v461 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 4))) = int32(16244712)
	v466 = v461 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v466)>>(uint(int64(32))%64))) != 0 {
		goto L104
	} else {
		goto L105
	}
L101:
	;
	goto L102
L102:
	;
	v473 = F__ZN9Item_condC2EP3THDP4ItemS3_(m, v405, v416, v239, v419)
	mBase = m.M
	v474 = m.ExcPending
	if v474 != 0 {
		goto L1
	} else {
		goto L107
	}
L103:
	;
	goto L102
L104:
	;
	v471 = int32(-1)
	goto L106
L105:
	;
	v471 = base.I32_wrap_i64(v466)
	goto L106
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 4, 4))) = v471
	goto L103
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 128, 4))) = int32(16251328)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 0, 4))) = int32(16250428)
	v484 = v473
	goto L54
L108:
	;
	v586 = int32(0)
	v588 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16007656, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 52, 8))) = v588
	v590 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 68, 1))))
	if v590&int32(4) == v586 {
		goto L130
	} else {
		goto L131
	}
L109:
	;
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v490 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 68, 2))))
	if v490&int32(1) == int32(0) {
		v585 = v484
		goto L108
	} else {
		goto L110
	}
L110:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 0, 4)))
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 284, 4)))
	v497 = m.T0[v496].(func(*base.Module, int32) int32)(m, v489)
	mBase = m.M
	v498 = m.ExcPending
	if v498 != 0 {
		goto L1
	} else {
		goto L112
	}
L111:
	;
	goto L120
L112:
	;
	if v497 == int32(0) {
		goto L111
	} else {
		goto L113
	}
L113:
	;
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 0, 4)))
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 800, 4)))
	v503 = m.T0[v502].(func(*base.Module, int32) int32)(m, v489)
	mBase = m.M
	v504 = m.ExcPending
	if v504 != 0 {
		goto L1
	} else {
		goto L114
	}
L114:
	;
	if v503 != 0 {
		goto L111
	} else {
		goto L115
	}
L115:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 0, 4)))
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 688, 4)))
	v509 = m.T0[v508].(func(*base.Module, int32, int32) int32)(m, v505, int32(0))
	mBase = m.M
	v510 = m.ExcPending
	if v510 != 0 {
		goto L1
	} else {
		goto L116
	}
L116:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 0, 4)))
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 348, 4)))
	v513 = m.T0[v512].(func(*base.Module, int32) int32)(m, v509)
	mBase = m.M
	v514 = m.ExcPending
	if v514 != 0 {
		goto L1
	} else {
		goto L117
	}
L117:
	;
	if v513 == int32(0) {
		goto L111
	} else {
		goto L118
	}
L118:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	if v517 == int32(0) {
		goto L111
	} else {
		goto L119
	}
L119:
	;
	v520 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v520)
	goto L111
L120:
	;
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 20, 4)))
	v526 = F_alloc_root(m, v524, int32(136))
	mBase = m.M
	v527 = m.ExcPending
	if v527 != 0 {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	if v526 == int32(0) {
		goto L29
	} else {
		goto L125
	}
L122:
	;
	m.ExcPending = 0
	m.G0 = v176
	F__ZSt9terminatev(m)
	mBase = m.M
	v533 = m.ExcPending
	if v533 != 0 {
		goto L1
	} else {
		goto L124
	}
L123:
	;
	goto L121
L124:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L125:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	v538 = int64(0)
	v539 = F__ZN4ItemC2EP3THD(m, v526, v536)
	mBase = m.M
	v540 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 96, 4))) = v540
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 80, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 112, 1))) = uint8(v540)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 104, 8))) = v538
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 88, 4))) = v484
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 120, 8))) = v538
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 84, 4))) = v539 + int32(88)
	v556 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 68, 2))))
	v558 = v556 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 68, 2))) = uint16(v558)
	v560 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 0, 4))) = int32(16361128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 70, 2))) = uint16(v560)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 132, 4))) = v537
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 128, 4))) = int32(16830828)
	v572 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 0, 4))) = int32(16829928)
	v577 = v572 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v577)>>(uint(int64(32))%64))) != 0 {
		goto L127
	} else {
		goto L128
	}
L126:
	;
	v585 = v539
	goto L108
L127:
	;
	v582 = int32(-1)
	goto L129
L128:
	;
	v582 = base.I32_wrap_i64(v577)
	goto L129
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 4, 4))) = v582
	goto L126
L130:
	;
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 0, 4)))
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 44, 4)))
	v599 = m.T0[v598].(func(*base.Module, int32, int32, int32) int32)(m, v585, v595, int32(0))
	mBase = m.M
	v600 = m.ExcPending
	if v600 != 0 {
		goto L1
	} else {
		goto L133
	}
L131:
	;
	goto L132
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))) = v585
	v894 = v586
	goto L28
L133:
	;
	if v599 != 0 {
		goto L29
	} else {
		goto L134
	}
L134:
	;
	goto L132
L135:
	;
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 20, 4)))
	v610 = F_alloc_root(m, v608, int32(164))
	mBase = m.M
	v611 = m.ExcPending
	if v611 != 0 {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	if v610 != 0 {
		goto L140
	} else {
		goto L141
	}
L137:
	;
	m.ExcPending = 0
	m.G0 = v176
	F__ZSt9terminatev(m)
	mBase = m.M
	v617 = m.ExcPending
	if v617 != 0 {
		goto L1
	} else {
		goto L139
	}
L138:
	;
	goto L136
L139:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L140:
	;
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 500, 4)))
	v626 = F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b(m, v610, v618, v178+int32(44), v621, int32(18559808), v176+int32(8), int32(0))
	mBase = m.M
	v627 = m.ExcPending
	if v627 != 0 {
		goto L1
	} else {
		goto L143
	}
L141:
	;
	goto L142
L142:
	;
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 0, 4)))
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 8, 4)))
	v634 = m.T0[v633].(func(*base.Module, int32, int32, int32, int32) int32)(m, v606, v607, v605, v610)
	mBase = m.M
	v635 = m.ExcPending
	if v635 != 0 {
		goto L1
	} else {
		goto L144
	}
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 160, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 0, 4))) = int32(16291548)
	goto L142
L144:
	;
	v636 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 1))))
	if v636&int32(64) != 0 {
		v709 = v634
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v710 = int32(0)
	v712 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16007648, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 52, 8))) = v712
	v714 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 68, 1))))
	if v714&int32(4) == v710 {
		goto L159
	} else {
		goto L160
	}
L146:
	;
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v640 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 68, 2))))
	if v640&int32(1) == int32(0) {
		v709 = v634
		goto L145
	} else {
		goto L147
	}
L147:
	;
	F__ZN17Item_in_subselect43disable_cond_guard_for_const_null_left_exprEi(m, l0)
	mBase = m.M
	v646 = m.ExcPending
	if v646 != 0 {
		goto L1
	} else {
		goto L148
	}
L148:
	;
	goto L149
L149:
	;
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v647)), 20, 4)))
	v650 = F_alloc_root(m, v648, int32(136))
	mBase = m.M
	v651 = m.ExcPending
	if v651 != 0 {
		goto L151
	} else {
		goto L152
	}
L150:
	;
	if v650 == int32(0) {
		goto L29
	} else {
		goto L154
	}
L151:
	;
	m.ExcPending = 0
	m.G0 = v176
	F__ZSt9terminatev(m)
	mBase = m.M
	v657 = m.ExcPending
	if v657 != 0 {
		goto L1
	} else {
		goto L153
	}
L152:
	;
	goto L150
L153:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L154:
	;
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	v662 = int64(0)
	v663 = F__ZN4ItemC2EP3THD(m, v650, v660)
	mBase = m.M
	v664 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 96, 4))) = v664
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 80, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 112, 1))) = uint8(v664)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 104, 8))) = v662
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 88, 4))) = v634
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 120, 8))) = v662
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 84, 4))) = v663 + int32(88)
	v680 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 68, 2))))
	v682 = v680 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 68, 2))) = uint16(v682)
	v684 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 0, 4))) = int32(16361128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 70, 2))) = uint16(v684)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 132, 4))) = v661
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 128, 4))) = int32(16830828)
	v696 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 0, 4))) = int32(16829928)
	v701 = v696 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v701)>>(uint(int64(32))%64))) != 0 {
		goto L156
	} else {
		goto L157
	}
L155:
	;
	v709 = v663
	goto L145
L156:
	;
	v706 = int32(-1)
	goto L158
L157:
	;
	v706 = base.I32_wrap_i64(v701)
	goto L158
L158:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 4, 4))) = v706
	goto L155
L159:
	;
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 496, 4))) = v719 | int32(256)
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 0, 4)))
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 44, 4)))
	v727 = m.T0[v726].(func(*base.Module, int32, int32, int32) int32)(m, v709, v723, int32(0))
	mBase = m.M
	v728 = m.ExcPending
	if v728 != 0 {
		goto L1
	} else {
		goto L162
	}
L160:
	;
	goto L161
L161:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = v709
	v894 = v710
	goto L28
L162:
	;
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 496, 4))) = v729 & int32(-257)
	if v727 != 0 {
		goto L29
	} else {
		goto L163
	}
L163:
	;
	goto L161
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 4, 4))) = int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = int32(8800495)
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 500, 4)))
	v746 = F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b(m, v212, v739, v178+int32(44), v742, v176, v176+int32(8), int32(0))
	mBase = m.M
	v747 = m.ExcPending
	if v747 != 0 {
		goto L1
	} else {
		goto L167
	}
L165:
	;
	goto L166
L166:
	;
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4)))
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 8, 4)))
	v754 = m.T0[v753].(func(*base.Module, int32, int32, int32, int32) int32)(m, v208, v209, v207, v212)
	mBase = m.M
	v755 = m.ExcPending
	if v755 != 0 {
		goto L1
	} else {
		goto L168
	}
L167:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 160, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 4))) = int32(16291548)
	goto L166
L168:
	;
	v756 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 1))))
	if v756&int32(64) != 0 {
		goto L170
	} else {
		goto L171
	}
L169:
	;
	if v200 != 0 {
		goto L196
	} else {
		goto L197
	}
L170:
	;
	v854 = v754
	goto L169
L171:
	;
	goto L172
L172:
	;
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v760 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 68, 2))))
	if v760&int32(1) == int32(0) {
		goto L173
	} else {
		goto L174
	}
L173:
	;
	v854 = v754
	goto L169
L174:
	;
	goto L175
L175:
	;
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 0, 4)))
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v765)), 284, 4)))
	v767 = m.T0[v766].(func(*base.Module, int32) int32)(m, v759)
	mBase = m.M
	v768 = m.ExcPending
	if v768 != 0 {
		goto L1
	} else {
		goto L177
	}
L176:
	;
	goto L185
L177:
	;
	if v767 == int32(0) {
		goto L176
	} else {
		goto L178
	}
L178:
	;
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 0, 4)))
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 800, 4)))
	v773 = m.T0[v772].(func(*base.Module, int32) int32)(m, v759)
	mBase = m.M
	v774 = m.ExcPending
	if v774 != 0 {
		goto L1
	} else {
		goto L179
	}
L179:
	;
	if v773 != 0 {
		goto L176
	} else {
		goto L180
	}
L180:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 0, 4)))
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 688, 4)))
	v779 = m.T0[v778].(func(*base.Module, int32, int32) int32)(m, v775, int32(0))
	mBase = m.M
	v780 = m.ExcPending
	if v780 != 0 {
		goto L1
	} else {
		goto L181
	}
L181:
	;
	v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 0, 4)))
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781)), 348, 4)))
	v783 = m.T0[v782].(func(*base.Module, int32) int32)(m, v779)
	mBase = m.M
	v784 = m.ExcPending
	if v784 != 0 {
		goto L1
	} else {
		goto L182
	}
L182:
	;
	if v783 == int32(0) {
		goto L176
	} else {
		goto L183
	}
L183:
	;
	v787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	if v787 == int32(0) {
		goto L176
	} else {
		goto L184
	}
L184:
	;
	v790 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v787)), 0, 1))) = uint8(v790)
	goto L176
L185:
	;
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 20, 4)))
	v796 = F_alloc_root(m, v794, int32(136))
	mBase = m.M
	v797 = m.ExcPending
	if v797 != 0 {
		goto L187
	} else {
		goto L188
	}
L186:
	;
	if v796 == int32(0) {
		goto L190
	} else {
		goto L191
	}
L187:
	;
	m.ExcPending = 0
	m.G0 = v176
	F__ZSt9terminatev(m)
	mBase = m.M
	v803 = m.ExcPending
	if v803 != 0 {
		goto L1
	} else {
		goto L189
	}
L188:
	;
	goto L186
L189:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L190:
	;
	v854 = int32(0)
	goto L169
L191:
	;
	goto L192
L192:
	;
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v809 = F__ZN4ItemC2EP3THD(m, v796, v808)
	mBase = m.M
	v810 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809)), 96, 4))) = v810
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809)), 80, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809)), 112, 1))) = uint8(v810)
	v816 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809)), 104, 8))) = v816
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809)), 88, 4))) = v754
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809)), 120, 8))) = v816
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809)), 84, 4))) = v809 + int32(88)
	v826 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809)), 68, 2))))
	v828 = v826 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809)), 68, 2))) = uint16(v828)
	v830 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809)), 0, 4))) = int32(16361128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809)), 70, 2))) = uint16(v830)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809)), 132, 4))) = v807
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809)), 128, 4))) = int32(16830828)
	v842 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809)), 0, 4))) = int32(16829928)
	v847 = v842 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v847)>>(uint(int64(32))%64))) != 0 {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	v852 = int32(-1)
	goto L195
L194:
	;
	v852 = base.I32_wrap_i64(v847)
	goto L195
L195:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809)), 4, 4))) = v852
	v854 = v809
	goto L169
L196:
	;
	v859 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16007648, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 52, 8))) = v859
	goto L198
L197:
	;
	goto L198
L198:
	;
	v861 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 68, 1))))
	if v861&int32(4) == int32(0) {
		goto L199
	} else {
		goto L200
	}
L199:
	;
	v866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 496, 4))) = v866 | int32(256)
	v870 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 0, 4)))
	v873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 44, 4)))
	v874 = m.T0[v873].(func(*base.Module, int32, int32, int32) int32)(m, v854, v870, int32(0))
	mBase = m.M
	v875 = m.ExcPending
	if v875 != 0 {
		goto L1
	} else {
		goto L202
	}
L200:
	;
	goto L201
L201:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = v854
	v894 = int32(0)
	goto L28
L202:
	;
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 496, 4))) = v876 & int32(-257)
	if v874 != 0 {
		goto L29
	} else {
		goto L203
	}
L203:
	;
	goto L201
L204:
	;
	v917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 392, 4)))
	if v917 != 0 {
		v938 = v3
		goto L211
	} else {
		goto L212
	}
L205:
	;
	m.G0 = v909 + int32(16)
	v2484 = v2449
	goto L23
L206:
	;
	if v2375 != 0 {
		goto L574
	} else {
		goto L575
	}
L207:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = v2357
	v2372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	v2375 = v2372
	v2389 = v947
	goto L206
L208:
	;
	if v1615 == int32(0) {
		goto L570
	} else {
		goto L571
	}
L209:
	;
	v1624 = v911 + int32(44)
	v1630 = v3
	v1634 = v3
	goto L400
L210:
	;
	if v915 == int32(0) {
		goto L219
	} else {
		goto L220
	}
L211:
	;
	v939 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))) = v939
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = v939
	v944 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16778232, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 8, 8))) = v944
	v947 = v938
	goto L210
L212:
	;
	v918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 396, 4)))
	if v918 != 0 {
		v938 = v3
		goto L211
	} else {
		goto L213
	}
L213:
	;
	v919 = int32(1)
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v911)), 496, 4)))
	if v920&int32(8) != 0 {
		v938 = v919
		goto L211
	} else {
		goto L214
	}
L214:
	;
	v923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v911)), 336, 4)))
	if v923 != 0 {
		v938 = v919
		goto L211
	} else {
		goto L215
	}
L215:
	;
	v924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v911)), 320, 4)))
	if v924 == int32(0) {
		v938 = v919
		goto L211
	} else {
		goto L216
	}
L216:
	;
	v927 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))) = v927
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = v927
	v932 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16778232, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 8, 8))) = v932
	if v920&int32(16) != 0 {
		v947 = v919
		goto L210
	} else {
		goto L217
	}
L217:
	;
	if v915 != 0 {
		goto L209
	} else {
		goto L218
	}
L218:
	;
	v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	v2375 = v936
	v2389 = v919
	goto L206
L219:
	;
	v2357 = int32(0)
	goto L207
L220:
	;
	goto L221
L221:
	;
	v952 = v911 + int32(44)
	v957 = v3
	v958 = int32(0)
	v966 = v3
	goto L222
L222:
	;
	goto L224
L223:
	;
	v1609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	if v1609 == int32(0) {
		v2357 = v1598
		goto L207
	} else {
		goto L394
	}
L224:
	;
	v972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 20, 4)))
	v975 = F_alloc_root(m, v973, int32(448))
	mBase = m.M
	v976 = m.ExcPending
	if v976 != 0 {
		goto L226
	} else {
		goto L227
	}
L225:
	;
	if v975 != 0 {
		goto L229
	} else {
		goto L230
	}
L226:
	;
	m.ExcPending = 0
	m.G0 = v909
	F__ZSt9terminatev(m)
	mBase = m.M
	v982 = m.ExcPending
	if v982 != 0 {
		goto L1
	} else {
		goto L228
	}
L227:
	;
	goto L225
L228:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L229:
	;
	goto L232
L230:
	;
	goto L231
L231:
	;
	goto L254
L232:
	;
	v983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983)), 20, 4)))
	v986 = F_alloc_root(m, v984, int32(160))
	mBase = m.M
	v987 = m.ExcPending
	if v987 != 0 {
		goto L234
	} else {
		goto L235
	}
L233:
	;
	if v986 != 0 {
		goto L237
	} else {
		goto L238
	}
L234:
	;
	m.ExcPending = 0
	m.G0 = v909
	F__ZSt9terminatev(m)
	mBase = m.M
	v993 = m.ExcPending
	if v993 != 0 {
		goto L1
	} else {
		goto L236
	}
L235:
	;
	goto L233
L236:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L237:
	;
	v994 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	v996 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v995)), 132, 4)))
	v997 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v996)), 0, 4)))
	v998 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 692, 4)))
	v999 = m.T0[v998].(func(*base.Module, int32, int32) int32)(m, v996, v957)
	mBase = m.M
	v1000 = m.ExcPending
	if v1000 != 0 {
		goto L1
	} else {
		goto L240
	}
L238:
	;
	goto L239
L239:
	;
	goto L242
L240:
	;
	v1004 = F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b(m, v986, v994, v952, v999, int32(18559808), int32(16007640), int32(0))
	mBase = m.M
	v1005 = m.ExcPending
	if v1005 != 0 {
		goto L1
	} else {
		goto L241
	}
L241:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 0, 4))) = int32(16288844)
	goto L239
L242:
	;
	v1009 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1010 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1009)), 20, 4)))
	v1012 = F_alloc_root(m, v1010, int32(160))
	mBase = m.M
	v1013 = m.ExcPending
	if v1013 != 0 {
		goto L244
	} else {
		goto L245
	}
L243:
	;
	if v1012 != 0 {
		goto L247
	} else {
		goto L248
	}
L244:
	;
	m.ExcPending = 0
	m.G0 = v909
	F__ZSt9terminatev(m)
	mBase = m.M
	v1019 = m.ExcPending
	if v1019 != 0 {
		goto L1
	} else {
		goto L246
	}
L245:
	;
	goto L243
L246:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L247:
	;
	v1020 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1021 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v911)), 500, 4)))
	v1027 = F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b(m, v1012, v1020, v952, v1021+v966, int32(18559808), v909+int32(8), int32(0))
	mBase = m.M
	v1028 = m.ExcPending
	if v1028 != 0 {
		goto L1
	} else {
		goto L250
	}
L248:
	;
	goto L249
L249:
	;
	v1029 = F__ZN4ItemC2EP3THD(m, v975, v983)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 96, 4))) = int32(2)
	v1032 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 80, 4))) = v1032
	v1034 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 112, 1))) = uint8(v1034)
	v1036 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 104, 8))) = v1036
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 92, 4))) = v1012
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 88, 4))) = v986
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 120, 8))) = v1036
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 0, 4))) = int32(16360184)
	v1045 = v1029 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 84, 4))) = v1045
	v1047 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 68, 2))))
	v1049 = v1047 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 68, 2))) = uint16(v1049)
	v1051 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 70, 2))))
	v1052 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v986)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 0, 4))) = int32(16361128)
	v1059 = v1052 | v1051
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 70, 2))) = uint16(v1059)
	v1061 = int64(80)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 200, 8))) = v1061
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 192, 4))) = v1029 + int32(210)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 184, 8))) = v1036
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 168, 4))) = v1032
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 164, 1))) = uint8(v1034)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 148, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 144, 4))) = int32(18767492)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 140, 4))) = v1029 + int32(92)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 136, 4))) = v1045
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 208, 2))) = uint16(v1032)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 300, 8))) = v1061
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 309, 1))) = uint8(v1032)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 292, 4))) = v1029 + int32(310)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 196, 4))) = v1032
	v1093 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	v1095 = v1093 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v1095)>>(uint(int64(32))%64))) != 0 {
		goto L251
	} else {
		goto L252
	}
L250:
	;
	goto L249
L251:
	;
	v1100 = int32(-1)
	goto L253
L252:
	;
	v1100 = base.I32_wrap_i64(v1095)
	goto L253
L253:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 4, 4))) = v1100
	v1102 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 308, 1))) = uint8(v1102)
	v1104 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 392, 4))) = v1104
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 296, 4))) = v1102
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 412, 2))) = uint16(v1102)
	v1110, v1110__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1029, int32(396), v1110, v1110__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 416, 4))) = v1104
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 436, 2))) = uint16(v1102)
	base.Simd_p_v128_store(m, v1029, int32(420), v1110, v1110__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 440, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 128, 4))) = int32(16228340)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 0, 4))) = int32(16227428)
	goto L231
L254:
	;
	v1131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1131)), 20, 4)))
	v1134 = F_alloc_root(m, v1132, int32(136))
	mBase = m.M
	v1135 = m.ExcPending
	if v1135 != 0 {
		goto L256
	} else {
		goto L257
	}
L255:
	;
	if v1134 != 0 {
		goto L259
	} else {
		goto L260
	}
L256:
	;
	m.ExcPending = 0
	m.G0 = v909
	F__ZSt9terminatev(m)
	mBase = m.M
	v1141 = m.ExcPending
	if v1141 != 0 {
		goto L1
	} else {
		goto L258
	}
L257:
	;
	goto L255
L258:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L259:
	;
	goto L262
L260:
	;
	goto L261
L261:
	;
	goto L274
L262:
	;
	v1142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1142)), 20, 4)))
	v1145 = F_alloc_root(m, v1143, int32(160))
	mBase = m.M
	v1146 = m.ExcPending
	if v1146 != 0 {
		goto L264
	} else {
		goto L265
	}
L263:
	;
	if v1145 != 0 {
		goto L267
	} else {
		goto L268
	}
L264:
	;
	m.ExcPending = 0
	m.G0 = v909
	F__ZSt9terminatev(m)
	mBase = m.M
	v1152 = m.ExcPending
	if v1152 != 0 {
		goto L1
	} else {
		goto L266
	}
L265:
	;
	goto L263
L266:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L267:
	;
	v1153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v911)), 500, 4)))
	v1160 = F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b(m, v1145, v1153, v952, v1154+v966, int32(18559808), v909+int32(8), int32(0))
	mBase = m.M
	v1161 = m.ExcPending
	if v1161 != 0 {
		goto L1
	} else {
		goto L270
	}
L268:
	;
	goto L269
L269:
	;
	v1162 = F__ZN4ItemC2EP3THD(m, v1134, v1142)
	mBase = m.M
	v1163 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1162)), 96, 4))) = v1163
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1162)), 80, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1162)), 112, 1))) = uint8(v1163)
	v1169 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1162)), 104, 8))) = v1169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1162)), 88, 4))) = v1145
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1162)), 120, 8))) = v1169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1162)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1162)), 84, 4))) = v1162 + int32(88)
	v1179 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1162)), 68, 2))))
	v1181 = v1179 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1162)), 68, 2))) = uint16(v1181)
	v1183 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1145)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1162)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1162)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1162)), 0, 4))) = int32(16361128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1162)), 70, 2))) = uint16(v1183)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1162)), 128, 4))) = int32(16245612)
	v1194 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1162)), 0, 4))) = int32(16244712)
	v1199 = v1194 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v1199)>>(uint(int64(32))%64))) != 0 {
		goto L271
	} else {
		goto L272
	}
L270:
	;
	goto L269
L271:
	;
	v1204 = int32(-1)
	goto L273
L272:
	;
	v1204 = base.I32_wrap_i64(v1199)
	goto L273
L273:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1162)), 4, 4))) = v1204
	goto L261
L274:
	;
	v1209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1209)), 20, 4)))
	v1212 = F_alloc_root(m, v1210, int32(152))
	mBase = m.M
	v1213 = m.ExcPending
	if v1213 != 0 {
		goto L276
	} else {
		goto L277
	}
L275:
	;
	if v1212 != 0 {
		goto L279
	} else {
		goto L280
	}
L276:
	;
	m.ExcPending = 0
	m.G0 = v909
	F__ZSt9terminatev(m)
	mBase = m.M
	v1219 = m.ExcPending
	if v1219 != 0 {
		goto L1
	} else {
		goto L278
	}
L277:
	;
	goto L275
L278:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L279:
	;
	v1220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1221 = F__ZN9Item_condC2EP3THDP4ItemS3_(m, v1212, v1220, v975, v1134)
	mBase = m.M
	v1222 = m.ExcPending
	if v1222 != 0 {
		goto L1
	} else {
		goto L282
	}
L280:
	;
	goto L281
L281:
	;
	v1228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 1))))
	if v1228&int32(64) != 0 {
		goto L284
	} else {
		goto L285
	}
L282:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1221)), 128, 4))) = int32(16251328)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1221)), 0, 4))) = int32(16250428)
	goto L281
L283:
	;
	v1341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	if v1341 == int32(0) {
		v1373 = v1337
		goto L317
	} else {
		goto L318
	}
L284:
	;
	v1337 = v1212
	goto L283
L285:
	;
	goto L286
L286:
	;
	v1231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v1232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231)), 0, 4)))
	v1233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1232)), 688, 4)))
	v1234 = m.T0[v1233].(func(*base.Module, int32, int32) int32)(m, v1231, v957)
	mBase = m.M
	v1235 = m.ExcPending
	if v1235 != 0 {
		goto L1
	} else {
		goto L287
	}
L287:
	;
	v1236 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1234)), 68, 2))))
	if v1236&int32(1) == int32(0) {
		goto L288
	} else {
		goto L289
	}
L288:
	;
	v1337 = v1212
	goto L283
L289:
	;
	goto L290
L290:
	;
	v1241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	if v1241 == int32(0) {
		goto L291
	} else {
		goto L292
	}
L291:
	;
	v1337 = v1212
	goto L283
L292:
	;
	goto L293
L293:
	;
	v1244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v1245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1244)), 0, 4)))
	v1246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 284, 4)))
	v1247 = m.T0[v1246].(func(*base.Module, int32) int32)(m, v1244)
	mBase = m.M
	v1248 = m.ExcPending
	if v1248 != 0 {
		goto L1
	} else {
		goto L295
	}
L294:
	;
	goto L303
L295:
	;
	if v1247 == int32(0) {
		goto L294
	} else {
		goto L296
	}
L296:
	;
	v1251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1244)), 0, 4)))
	v1252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1251)), 800, 4)))
	v1253 = m.T0[v1252].(func(*base.Module, int32) int32)(m, v1244)
	mBase = m.M
	v1254 = m.ExcPending
	if v1254 != 0 {
		goto L1
	} else {
		goto L297
	}
L297:
	;
	if v1253 != 0 {
		goto L294
	} else {
		goto L298
	}
L298:
	;
	v1255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v1256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 0, 4)))
	v1257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1256)), 688, 4)))
	v1258 = m.T0[v1257].(func(*base.Module, int32, int32) int32)(m, v1255, v957)
	mBase = m.M
	v1259 = m.ExcPending
	if v1259 != 0 {
		goto L1
	} else {
		goto L299
	}
L299:
	;
	v1260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1258)), 0, 4)))
	v1261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 348, 4)))
	v1262 = m.T0[v1261].(func(*base.Module, int32) int32)(m, v1258)
	mBase = m.M
	v1263 = m.ExcPending
	if v1263 != 0 {
		goto L1
	} else {
		goto L300
	}
L300:
	;
	if v1262 == int32(0) {
		goto L294
	} else {
		goto L301
	}
L301:
	;
	v1266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	if v1266 == int32(0) {
		goto L294
	} else {
		goto L302
	}
L302:
	;
	v1270 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1266+v957)), 0, 1))) = uint8(v1270)
	goto L294
L303:
	;
	v1273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1273)), 20, 4)))
	v1276 = F_alloc_root(m, v1274, int32(136))
	mBase = m.M
	v1277 = m.ExcPending
	if v1277 != 0 {
		goto L305
	} else {
		goto L306
	}
L304:
	;
	if v1276 == int32(0) {
		goto L308
	} else {
		goto L309
	}
L305:
	;
	m.ExcPending = 0
	m.G0 = v909
	F__ZSt9terminatev(m)
	mBase = m.M
	v1283 = m.ExcPending
	if v1283 != 0 {
		goto L1
	} else {
		goto L307
	}
L306:
	;
	goto L304
L307:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L308:
	;
	v2449 = int32(1)
	goto L205
L309:
	;
	goto L310
L310:
	;
	v1287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	v1288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1289 = F__ZN4ItemC2EP3THD(m, v1276, v1288)
	mBase = m.M
	v1290 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 96, 4))) = v1290
	v1292 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 80, 4))) = v1292
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 112, 1))) = uint8(v1290)
	v1296 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 104, 8))) = v1296
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 88, 4))) = v1212
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 120, 8))) = v1296
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 84, 4))) = v1289 + int32(88)
	v1306 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 68, 2))))
	v1308 = v1306 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 68, 2))) = uint16(v1308)
	v1310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 0, 4))) = int32(16361128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 70, 2))) = uint16(v1310)
	if v1287 != 0 {
		goto L311
	} else {
		goto L312
	}
L311:
	;
	v1320 = v957 + v1287
	goto L313
L312:
	;
	v1320 = v1292
	goto L313
L313:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 132, 4))) = v1320
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 128, 4))) = int32(16830828)
	v1325 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 0, 4))) = int32(16829928)
	v1330 = v1325 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v1330)>>(uint(int64(32))%64))) != 0 {
		goto L314
	} else {
		goto L315
	}
L314:
	;
	v1335 = int32(-1)
	goto L316
L315:
	;
	v1335 = base.I32_wrap_i64(v1330)
	goto L316
L316:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 4, 4))) = v1335
	v1337 = v1289
	goto L283
L317:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = v1373
	goto L328
L318:
	;
	goto L319
L319:
	;
	v1344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1344)), 20, 4)))
	v1347 = F_alloc_root(m, v1345, int32(176))
	mBase = m.M
	v1348 = m.ExcPending
	if v1348 != 0 {
		goto L321
	} else {
		goto L322
	}
L320:
	;
	if v1347 == int32(0) {
		goto L324
	} else {
		goto L325
	}
L321:
	;
	m.ExcPending = 0
	m.G0 = v909
	F__ZSt9terminatev(m)
	mBase = m.M
	v1354 = m.ExcPending
	if v1354 != 0 {
		goto L1
	} else {
		goto L323
	}
L322:
	;
	goto L320
L323:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L324:
	;
	v1373 = int32(0)
	goto L317
L325:
	;
	goto L326
L326:
	;
	v1358 = F__ZN9Item_condC2EP3THDP4ItemS3_(m, v1347, v1344, v1341, v1337)
	mBase = m.M
	v1359 = m.ExcPending
	if v1359 != 0 {
		goto L1
	} else {
		goto L327
	}
L327:
	;
	v1360 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1358)), 168, 4))) = v1360
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1358)), 128, 4))) = int32(16250380)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1358)), 0, 4))) = int32(16249480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1358)), 160, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1358)), 156, 4))) = v1360
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1358)), 164, 4))) = v1358 + int32(160)
	v1373 = v1358
	goto L317
L328:
	;
	v1377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1377)), 20, 4)))
	v1380 = F_alloc_root(m, v1378, int32(136))
	mBase = m.M
	v1381 = m.ExcPending
	if v1381 != 0 {
		goto L330
	} else {
		goto L331
	}
L329:
	;
	if v1380 != 0 {
		goto L333
	} else {
		goto L334
	}
L330:
	;
	m.ExcPending = 0
	m.G0 = v909
	F__ZSt9terminatev(m)
	mBase = m.M
	v1387 = m.ExcPending
	if v1387 != 0 {
		goto L1
	} else {
		goto L332
	}
L331:
	;
	goto L329
L332:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L333:
	;
	goto L336
L334:
	;
	goto L335
L335:
	;
	v1456 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 1))))
	if v1456&int32(64) != 0 {
		goto L349
	} else {
		goto L350
	}
L336:
	;
	v1388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1388)), 20, 4)))
	v1391 = F_alloc_root(m, v1389, int32(160))
	mBase = m.M
	v1392 = m.ExcPending
	if v1392 != 0 {
		goto L338
	} else {
		goto L339
	}
L337:
	;
	if v1391 != 0 {
		goto L341
	} else {
		goto L342
	}
L338:
	;
	m.ExcPending = 0
	m.G0 = v909
	F__ZSt9terminatev(m)
	mBase = m.M
	v1398 = m.ExcPending
	if v1398 != 0 {
		goto L1
	} else {
		goto L340
	}
L339:
	;
	goto L337
L340:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L341:
	;
	v1399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v911)), 500, 4)))
	v1406 = F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b(m, v1391, v1399, v952, v1400+v966, int32(18559808), v909+int32(8), int32(0))
	mBase = m.M
	v1407 = m.ExcPending
	if v1407 != 0 {
		goto L1
	} else {
		goto L344
	}
L342:
	;
	goto L343
L343:
	;
	v1408 = F__ZN4ItemC2EP3THD(m, v1380, v1388)
	mBase = m.M
	v1409 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1408)), 96, 4))) = v1409
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1408)), 80, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1408)), 112, 1))) = uint8(v1409)
	v1415 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1408)), 104, 8))) = v1415
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1408)), 88, 4))) = v1391
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1408)), 120, 8))) = v1415
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1408)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1408)), 84, 4))) = v1408 + int32(88)
	v1425 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1408)), 68, 2))))
	v1427 = v1425 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1408)), 68, 2))) = uint16(v1427)
	v1429 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1391)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1408)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1408)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1408)), 0, 4))) = int32(16361128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1408)), 70, 2))) = uint16(v1429)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1408)), 132, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1408)), 128, 4))) = int32(16246564)
	v1441 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1408)), 0, 4))) = int32(16245664)
	v1446 = v1441 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v1446)>>(uint(int64(32))%64))) != 0 {
		goto L345
	} else {
		goto L346
	}
L344:
	;
	goto L343
L345:
	;
	v1451 = int32(-1)
	goto L347
L346:
	;
	v1451 = base.I32_wrap_i64(v1446)
	goto L347
L347:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1408)), 4, 4))) = v1451
	goto L335
L348:
	;
	if v958 == int32(0) {
		goto L383
	} else {
		goto L384
	}
L349:
	;
	v1565 = v1380
	goto L348
L350:
	;
	goto L351
L351:
	;
	v1459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v1460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1459)), 0, 4)))
	v1461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1460)), 688, 4)))
	v1462 = m.T0[v1461].(func(*base.Module, int32, int32) int32)(m, v1459, v957)
	mBase = m.M
	v1463 = m.ExcPending
	if v1463 != 0 {
		goto L1
	} else {
		goto L352
	}
L352:
	;
	v1464 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1462)), 68, 2))))
	if v1464&int32(1) == int32(0) {
		goto L353
	} else {
		goto L354
	}
L353:
	;
	v1565 = v1380
	goto L348
L354:
	;
	goto L355
L355:
	;
	v1469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	if v1469 == int32(0) {
		goto L356
	} else {
		goto L357
	}
L356:
	;
	v1565 = v1380
	goto L348
L357:
	;
	goto L358
L358:
	;
	v1472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v1473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1472)), 0, 4)))
	v1474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1473)), 284, 4)))
	v1475 = m.T0[v1474].(func(*base.Module, int32) int32)(m, v1472)
	mBase = m.M
	v1476 = m.ExcPending
	if v1476 != 0 {
		goto L1
	} else {
		goto L360
	}
L359:
	;
	goto L368
L360:
	;
	if v1475 == int32(0) {
		goto L359
	} else {
		goto L361
	}
L361:
	;
	v1479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1472)), 0, 4)))
	v1480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479)), 800, 4)))
	v1481 = m.T0[v1480].(func(*base.Module, int32) int32)(m, v1472)
	mBase = m.M
	v1482 = m.ExcPending
	if v1482 != 0 {
		goto L1
	} else {
		goto L362
	}
L362:
	;
	if v1481 != 0 {
		goto L359
	} else {
		goto L363
	}
L363:
	;
	v1483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v1484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1483)), 0, 4)))
	v1485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1484)), 688, 4)))
	v1486 = m.T0[v1485].(func(*base.Module, int32, int32) int32)(m, v1483, v957)
	mBase = m.M
	v1487 = m.ExcPending
	if v1487 != 0 {
		goto L1
	} else {
		goto L364
	}
L364:
	;
	v1488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1486)), 0, 4)))
	v1489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1488)), 348, 4)))
	v1490 = m.T0[v1489].(func(*base.Module, int32) int32)(m, v1486)
	mBase = m.M
	v1491 = m.ExcPending
	if v1491 != 0 {
		goto L1
	} else {
		goto L365
	}
L365:
	;
	if v1490 == int32(0) {
		goto L359
	} else {
		goto L366
	}
L366:
	;
	v1494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	if v1494 == int32(0) {
		goto L359
	} else {
		goto L367
	}
L367:
	;
	v1498 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1494+v957)), 0, 1))) = uint8(v1498)
	goto L359
L368:
	;
	v1501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1501)), 20, 4)))
	v1504 = F_alloc_root(m, v1502, int32(136))
	mBase = m.M
	v1505 = m.ExcPending
	if v1505 != 0 {
		goto L370
	} else {
		goto L371
	}
L369:
	;
	if v1504 == int32(0) {
		goto L373
	} else {
		goto L374
	}
L370:
	;
	m.ExcPending = 0
	m.G0 = v909
	F__ZSt9terminatev(m)
	mBase = m.M
	v1511 = m.ExcPending
	if v1511 != 0 {
		goto L1
	} else {
		goto L372
	}
L371:
	;
	goto L369
L372:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L373:
	;
	v2449 = int32(1)
	goto L205
L374:
	;
	goto L375
L375:
	;
	v1515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	v1516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1517 = F__ZN4ItemC2EP3THD(m, v1504, v1516)
	mBase = m.M
	v1518 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1517)), 96, 4))) = v1518
	v1520 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1517)), 80, 4))) = v1520
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1517)), 112, 1))) = uint8(v1518)
	v1524 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1517)), 104, 8))) = v1524
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1517)), 88, 4))) = v1380
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1517)), 120, 8))) = v1524
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1517)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1517)), 84, 4))) = v1517 + int32(88)
	v1534 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1517)), 68, 2))))
	v1536 = v1534 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1517)), 68, 2))) = uint16(v1536)
	v1538 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1380)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1517)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1517)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1517)), 0, 4))) = int32(16361128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1517)), 70, 2))) = uint16(v1538)
	if v1515 != 0 {
		goto L376
	} else {
		goto L377
	}
L376:
	;
	v1548 = v957 + v1515
	goto L378
L377:
	;
	v1548 = v1520
	goto L378
L378:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1517)), 132, 4))) = v1548
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1517)), 128, 4))) = int32(16830828)
	v1553 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1517)), 0, 4))) = int32(16829928)
	v1558 = v1553 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v1558)>>(uint(int64(32))%64))) != 0 {
		goto L379
	} else {
		goto L380
	}
L379:
	;
	v1563 = int32(-1)
	goto L381
L380:
	;
	v1563 = base.I32_wrap_i64(v1558)
	goto L381
L381:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1517)), 4, 4))) = v1563
	v1565 = v1517
	goto L348
L382:
	;
	v1601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1599)), 108, 4)))
	m.T0[v1601].(func(*base.Module, int32))(m, v1598)
	mBase = m.M
	v1603 = m.ExcPending
	if v1603 != 0 {
		goto L1
	} else {
		goto L392
	}
L383:
	;
	v1571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1565)), 0, 4)))
	v1598 = v1565
	v1599 = v1571
	goto L382
L384:
	;
	goto L385
L385:
	;
	goto L386
L386:
	;
	v1572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1572)), 20, 4)))
	v1575 = F_alloc_root(m, v1573, int32(176))
	mBase = m.M
	v1576 = m.ExcPending
	if v1576 != 0 {
		goto L388
	} else {
		goto L389
	}
L387:
	;
	v1583 = F__ZN9Item_condC2EP3THDP4ItemS3_(m, v1575, v1572, v958, v1565)
	mBase = m.M
	v1584 = m.ExcPending
	if v1584 != 0 {
		goto L1
	} else {
		goto L391
	}
L388:
	;
	m.ExcPending = 0
	m.G0 = v909
	F__ZSt9terminatev(m)
	mBase = m.M
	v1582 = m.ExcPending
	if v1582 != 0 {
		goto L1
	} else {
		goto L390
	}
L389:
	;
	goto L387
L390:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L391:
	;
	v1585 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 168, 4))) = v1585
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 128, 4))) = int32(16250380)
	v1589 = int32(16249480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 0, 4))) = v1589
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 160, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 156, 4))) = v1585
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 164, 4))) = v1583 + int32(160)
	v1598 = v1583
	v1599 = v1589
	goto L382
L392:
	;
	v1607 = v957 + int32(1)
	if v915 != v1607 {
		v957 = v1607
		v958 = v1598
		v966 = v966 + int32(4)
		goto L222
	} else {
		goto L393
	}
L393:
	;
	goto L223
L394:
	;
	goto L395
L395:
	;
	v1612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1612)), 20, 4)))
	v1615 = F_alloc_root(m, v1613, int32(176))
	mBase = m.M
	v1616 = m.ExcPending
	if v1616 != 0 {
		goto L397
	} else {
		goto L398
	}
L397:
	;
	m.ExcPending = 0
	m.G0 = v909
	F__ZSt9terminatev(m)
	mBase = m.M
	v1622 = m.ExcPending
	if v1622 != 0 {
		goto L1
	} else {
		goto L399
	}
L398:
	;
	goto L208
L399:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L400:
	;
	goto L402
L401:
	;
	v2375 = v2326
	v2389 = v919
	goto L206
L402:
	;
	v1643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1643)), 20, 4)))
	v1646 = F_alloc_root(m, v1644, int32(448))
	mBase = m.M
	v1647 = m.ExcPending
	if v1647 != 0 {
		goto L404
	} else {
		goto L405
	}
L403:
	;
	if v1646 != 0 {
		goto L407
	} else {
		goto L408
	}
L404:
	;
	m.ExcPending = 0
	m.G0 = v909
	F__ZSt9terminatev(m)
	mBase = m.M
	v1653 = m.ExcPending
	if v1653 != 0 {
		goto L1
	} else {
		goto L406
	}
L405:
	;
	goto L403
L406:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L407:
	;
	goto L410
L408:
	;
	goto L409
L409:
	;
	v1804 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	if v1804&int32(64) != 0 {
		v2205 = v1804
		v2206 = v1646
		goto L432
	} else {
		goto L433
	}
L410:
	;
	v1654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1654)), 20, 4)))
	v1657 = F_alloc_root(m, v1655, int32(160))
	mBase = m.M
	v1658 = m.ExcPending
	if v1658 != 0 {
		goto L412
	} else {
		goto L413
	}
L411:
	;
	if v1657 != 0 {
		goto L415
	} else {
		goto L416
	}
L412:
	;
	m.ExcPending = 0
	m.G0 = v909
	F__ZSt9terminatev(m)
	mBase = m.M
	v1664 = m.ExcPending
	if v1664 != 0 {
		goto L1
	} else {
		goto L414
	}
L413:
	;
	goto L411
L414:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L415:
	;
	v1665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	v1667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1666)), 132, 4)))
	v1668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 0, 4)))
	v1669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1668)), 692, 4)))
	v1670 = m.T0[v1669].(func(*base.Module, int32, int32) int32)(m, v1667, v1630)
	mBase = m.M
	v1671 = m.ExcPending
	if v1671 != 0 {
		goto L1
	} else {
		goto L418
	}
L416:
	;
	goto L417
L417:
	;
	goto L420
L418:
	;
	v1675 = F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b(m, v1657, v1665, v1624, v1670, int32(18559808), int32(16007640), int32(0))
	mBase = m.M
	v1676 = m.ExcPending
	if v1676 != 0 {
		goto L1
	} else {
		goto L419
	}
L419:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1675)), 0, 4))) = int32(16288844)
	goto L417
L420:
	;
	v1680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1680)), 20, 4)))
	v1683 = F_alloc_root(m, v1681, int32(160))
	mBase = m.M
	v1684 = m.ExcPending
	if v1684 != 0 {
		goto L422
	} else {
		goto L423
	}
L421:
	;
	if v1683 != 0 {
		goto L425
	} else {
		goto L426
	}
L422:
	;
	m.ExcPending = 0
	m.G0 = v909
	F__ZSt9terminatev(m)
	mBase = m.M
	v1690 = m.ExcPending
	if v1690 != 0 {
		goto L1
	} else {
		goto L424
	}
L423:
	;
	goto L421
L424:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L425:
	;
	v1691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v911)), 500, 4)))
	v1698 = F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b(m, v1683, v1691, v1624, v1692+v1634, int32(18559808), v909+int32(8), int32(0))
	mBase = m.M
	v1699 = m.ExcPending
	if v1699 != 0 {
		goto L1
	} else {
		goto L428
	}
L426:
	;
	goto L427
L427:
	;
	v1702 = F__ZN4ItemC2EP3THD(m, v1646, v1654)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 96, 4))) = int32(2)
	v1705 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 80, 4))) = v1705
	v1707 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 112, 1))) = uint8(v1707)
	v1709 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 104, 8))) = v1709
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 92, 4))) = v1683
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 88, 4))) = v1657
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 120, 8))) = v1709
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 0, 4))) = int32(16360184)
	v1718 = v1702 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 84, 4))) = v1718
	v1720 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 68, 2))))
	v1722 = v1720 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 68, 2))) = uint16(v1722)
	v1724 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1683)), 70, 2))))
	v1725 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1657)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 0, 4))) = int32(16361128)
	v1732 = v1725 | v1724
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 70, 2))) = uint16(v1732)
	v1734 = int64(80)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 200, 8))) = v1734
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 192, 4))) = v1702 + int32(210)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 184, 8))) = v1709
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 168, 4))) = v1705
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 164, 1))) = uint8(v1707)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 148, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 144, 4))) = int32(18767492)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 140, 4))) = v1702 + int32(92)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 136, 4))) = v1718
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 208, 2))) = uint16(v1705)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 300, 8))) = v1734
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 309, 1))) = uint8(v1705)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 292, 4))) = v1702 + int32(310)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 196, 4))) = v1705
	v1766 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	v1768 = v1766 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v1768)>>(uint(int64(32))%64))) != 0 {
		goto L429
	} else {
		goto L430
	}
L428:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1698)), 0, 4))) = int32(16288844)
	goto L427
L429:
	;
	v1773 = int32(-1)
	goto L431
L430:
	;
	v1773 = base.I32_wrap_i64(v1768)
	goto L431
L431:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 4, 4))) = v1773
	v1775 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 308, 1))) = uint8(v1775)
	v1777 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 392, 4))) = v1777
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 296, 4))) = v1775
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 412, 2))) = uint16(v1775)
	v1783, v1783__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1702, int32(396), v1783, v1783__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 416, 4))) = v1777
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 436, 2))) = uint16(v1775)
	base.Simd_p_v128_store(m, v1702, int32(420), v1783, v1783__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 440, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 128, 4))) = int32(16228340)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 0, 4))) = int32(16227428)
	goto L409
L432:
	;
	if v2205&int32(64) != 0 {
		goto L534
	} else {
		goto L535
	}
L433:
	;
	v1807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v911)), 500, 4)))
	v1809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1807+v1634)), 0, 4)))
	v1810 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1809)), 68, 2))))
	if v1810&int32(1) == int32(0) {
		v2205 = v1804
		v2206 = v1646
		goto L432
	} else {
		goto L434
	}
L434:
	;
	goto L435
L435:
	;
	v1815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1815)), 20, 4)))
	v1818 = F_alloc_root(m, v1816, int32(136))
	mBase = m.M
	v1819 = m.ExcPending
	if v1819 != 0 {
		goto L437
	} else {
		goto L438
	}
L436:
	;
	if v1818 != 0 {
		goto L440
	} else {
		goto L441
	}
L437:
	;
	m.ExcPending = 0
	m.G0 = v909
	F__ZSt9terminatev(m)
	mBase = m.M
	v1825 = m.ExcPending
	if v1825 != 0 {
		goto L1
	} else {
		goto L439
	}
L438:
	;
	goto L436
L439:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L440:
	;
	goto L443
L441:
	;
	goto L442
L442:
	;
	goto L455
L443:
	;
	v1826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1826)), 20, 4)))
	v1829 = F_alloc_root(m, v1827, int32(160))
	mBase = m.M
	v1830 = m.ExcPending
	if v1830 != 0 {
		goto L445
	} else {
		goto L446
	}
L444:
	;
	if v1829 != 0 {
		goto L448
	} else {
		goto L449
	}
L445:
	;
	m.ExcPending = 0
	m.G0 = v909
	F__ZSt9terminatev(m)
	mBase = m.M
	v1836 = m.ExcPending
	if v1836 != 0 {
		goto L1
	} else {
		goto L447
	}
L446:
	;
	goto L444
L447:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L448:
	;
	v1837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v911)), 500, 4)))
	v1844 = F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b(m, v1829, v1837, v1624, v1838+v1634, int32(18559808), v909+int32(8), int32(0))
	mBase = m.M
	v1845 = m.ExcPending
	if v1845 != 0 {
		goto L1
	} else {
		goto L451
	}
L449:
	;
	goto L450
L450:
	;
	v1846 = F__ZN4ItemC2EP3THD(m, v1818, v1826)
	mBase = m.M
	v1847 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1846)), 96, 4))) = v1847
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1846)), 80, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1846)), 112, 1))) = uint8(v1847)
	v1853 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1846)), 104, 8))) = v1853
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1846)), 88, 4))) = v1829
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1846)), 120, 8))) = v1853
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1846)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1846)), 84, 4))) = v1846 + int32(88)
	v1863 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1846)), 68, 2))))
	v1865 = v1863 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1846)), 68, 2))) = uint16(v1865)
	v1867 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1829)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1846)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1846)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1846)), 0, 4))) = int32(16361128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1846)), 70, 2))) = uint16(v1867)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1846)), 132, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1846)), 128, 4))) = int32(16246564)
	v1879 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1846)), 0, 4))) = int32(16245664)
	v1884 = v1879 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v1884)>>(uint(int64(32))%64))) != 0 {
		goto L452
	} else {
		goto L453
	}
L451:
	;
	goto L450
L452:
	;
	v1889 = int32(-1)
	goto L454
L453:
	;
	v1889 = base.I32_wrap_i64(v1884)
	goto L454
L454:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1846)), 4, 4))) = v1889
	goto L442
L455:
	;
	v1894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1894)), 20, 4)))
	v1897 = F_alloc_root(m, v1895, int32(136))
	mBase = m.M
	v1898 = m.ExcPending
	if v1898 != 0 {
		goto L457
	} else {
		goto L458
	}
L456:
	;
	if v1897 != 0 {
		goto L460
	} else {
		goto L461
	}
L457:
	;
	m.ExcPending = 0
	m.G0 = v909
	F__ZSt9terminatev(m)
	mBase = m.M
	v1904 = m.ExcPending
	if v1904 != 0 {
		goto L1
	} else {
		goto L459
	}
L458:
	;
	goto L456
L459:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L460:
	;
	goto L463
L461:
	;
	goto L462
L462:
	;
	goto L475
L463:
	;
	v1905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1905)), 20, 4)))
	v1908 = F_alloc_root(m, v1906, int32(160))
	mBase = m.M
	v1909 = m.ExcPending
	if v1909 != 0 {
		goto L465
	} else {
		goto L466
	}
L464:
	;
	if v1908 != 0 {
		goto L468
	} else {
		goto L469
	}
L465:
	;
	m.ExcPending = 0
	m.G0 = v909
	F__ZSt9terminatev(m)
	mBase = m.M
	v1915 = m.ExcPending
	if v1915 != 0 {
		goto L1
	} else {
		goto L467
	}
L466:
	;
	goto L464
L467:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L468:
	;
	v1916 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v911)), 500, 4)))
	v1923 = F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b(m, v1908, v1916, v1624, v1917+v1634, int32(18559808), v909+int32(8), int32(0))
	mBase = m.M
	v1924 = m.ExcPending
	if v1924 != 0 {
		goto L1
	} else {
		goto L471
	}
L469:
	;
	goto L470
L470:
	;
	v1927 = F__ZN4ItemC2EP3THD(m, v1897, v1905)
	mBase = m.M
	v1928 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 96, 4))) = v1928
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 80, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 112, 1))) = uint8(v1928)
	v1934 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 104, 8))) = v1934
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 88, 4))) = v1908
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 120, 8))) = v1934
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 84, 4))) = v1927 + int32(88)
	v1944 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 68, 2))))
	v1946 = v1944 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 68, 2))) = uint16(v1946)
	v1948 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1908)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 0, 4))) = int32(16361128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 70, 2))) = uint16(v1948)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 128, 4))) = int32(16245612)
	v1959 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 0, 4))) = int32(16244712)
	v1964 = v1959 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v1964)>>(uint(int64(32))%64))) != 0 {
		goto L472
	} else {
		goto L473
	}
L471:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1923)), 0, 4))) = int32(16288844)
	goto L470
L472:
	;
	v1969 = int32(-1)
	goto L474
L473:
	;
	v1969 = base.I32_wrap_i64(v1964)
	goto L474
L474:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 4, 4))) = v1969
	goto L462
L475:
	;
	v1974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1974)), 20, 4)))
	v1977 = F_alloc_root(m, v1975, int32(152))
	mBase = m.M
	v1978 = m.ExcPending
	if v1978 != 0 {
		goto L477
	} else {
		goto L478
	}
L476:
	;
	if v1977 != 0 {
		goto L480
	} else {
		goto L481
	}
L477:
	;
	m.ExcPending = 0
	m.G0 = v909
	F__ZSt9terminatev(m)
	mBase = m.M
	v1984 = m.ExcPending
	if v1984 != 0 {
		goto L1
	} else {
		goto L479
	}
L478:
	;
	goto L476
L479:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L480:
	;
	v1985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1986 = F__ZN9Item_condC2EP3THDP4ItemS3_(m, v1977, v1985, v1646, v1897)
	mBase = m.M
	v1987 = m.ExcPending
	if v1987 != 0 {
		goto L1
	} else {
		goto L483
	}
L481:
	;
	goto L482
L482:
	;
	v1993 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v1994 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1993)), 0, 4)))
	v1995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1994)), 688, 4)))
	v1996 = m.T0[v1995].(func(*base.Module, int32, int32) int32)(m, v1993, v1630)
	mBase = m.M
	v1997 = m.ExcPending
	if v1997 != 0 {
		goto L1
	} else {
		goto L486
	}
L483:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1986)), 128, 4))) = int32(16251328)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1986)), 0, 4))) = int32(16250428)
	goto L482
L484:
	;
	v2168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	if v2168 == int32(0) {
		v2200 = v2162
		goto L522
	} else {
		goto L523
	}
L485:
	;
	v2162 = v1818
	v2163 = v1977
	goto L484
L486:
	;
	v1998 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1996)), 68, 2))))
	if v1998&int32(1) == int32(0) {
		goto L485
	} else {
		goto L487
	}
L487:
	;
	v2003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	if v2003 == int32(0) {
		goto L485
	} else {
		goto L488
	}
L488:
	;
	v2006 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v2007 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2006)), 0, 4)))
	v2008 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2007)), 284, 4)))
	v2009 = m.T0[v2008].(func(*base.Module, int32) int32)(m, v2006)
	mBase = m.M
	v2010 = m.ExcPending
	if v2010 != 0 {
		goto L1
	} else {
		goto L490
	}
L489:
	;
	goto L498
L490:
	;
	if v2009 == int32(0) {
		goto L489
	} else {
		goto L491
	}
L491:
	;
	v2013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2006)), 0, 4)))
	v2014 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2013)), 800, 4)))
	v2015 = m.T0[v2014].(func(*base.Module, int32) int32)(m, v2006)
	mBase = m.M
	v2016 = m.ExcPending
	if v2016 != 0 {
		goto L1
	} else {
		goto L492
	}
L492:
	;
	if v2015 != 0 {
		goto L489
	} else {
		goto L493
	}
L493:
	;
	v2017 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v2018 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2017)), 0, 4)))
	v2019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2018)), 688, 4)))
	v2020 = m.T0[v2019].(func(*base.Module, int32, int32) int32)(m, v2017, v1630)
	mBase = m.M
	v2021 = m.ExcPending
	if v2021 != 0 {
		goto L1
	} else {
		goto L494
	}
L494:
	;
	v2022 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2020)), 0, 4)))
	v2023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2022)), 348, 4)))
	v2024 = m.T0[v2023].(func(*base.Module, int32) int32)(m, v2020)
	mBase = m.M
	v2025 = m.ExcPending
	if v2025 != 0 {
		goto L1
	} else {
		goto L495
	}
L495:
	;
	if v2024 == int32(0) {
		goto L489
	} else {
		goto L496
	}
L496:
	;
	v2028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	if v2028 == int32(0) {
		goto L489
	} else {
		goto L497
	}
L497:
	;
	v2032 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2028+v1630)), 0, 1))) = uint8(v2032)
	goto L489
L498:
	;
	v2035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v2036 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2035)), 20, 4)))
	v2038 = F_alloc_root(m, v2036, int32(136))
	mBase = m.M
	v2039 = m.ExcPending
	if v2039 != 0 {
		goto L500
	} else {
		goto L501
	}
L499:
	;
	v2046 = int32(1)
	if v2038 == int32(0) {
		v2449 = v2046
		goto L205
	} else {
		goto L503
	}
L500:
	;
	m.ExcPending = 0
	m.G0 = v909
	F__ZSt9terminatev(m)
	mBase = m.M
	v2045 = m.ExcPending
	if v2045 != 0 {
		goto L1
	} else {
		goto L502
	}
L501:
	;
	goto L499
L502:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L503:
	;
	v2049 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	v2050 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v2051 = F__ZN4ItemC2EP3THD(m, v2038, v2050)
	mBase = m.M
	v2052 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2051)), 96, 4))) = v2052
	v2054 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2051)), 80, 4))) = v2054
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2051)), 112, 1))) = uint8(v2052)
	v2058 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2051)), 104, 8))) = v2058
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2051)), 88, 4))) = v1977
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2051)), 120, 8))) = v2058
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2051)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2051)), 84, 4))) = v2051 + int32(88)
	v2068 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2051)), 68, 2))))
	v2070 = v2068 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2051)), 68, 2))) = uint16(v2070)
	v2072 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1977)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2051)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2051)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2051)), 0, 4))) = int32(16361128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2051)), 70, 2))) = uint16(v2072)
	if v2049 != 0 {
		goto L504
	} else {
		goto L505
	}
L504:
	;
	v2082 = v1630 + v2049
	goto L506
L505:
	;
	v2082 = v2054
	goto L506
L506:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2051)), 132, 4))) = v2082
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2051)), 128, 4))) = int32(16830828)
	v2087 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2051)), 0, 4))) = int32(16829928)
	v2092 = v2087 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v2092)>>(uint(int64(32))%64))) != 0 {
		goto L507
	} else {
		goto L508
	}
L507:
	;
	v2097 = int32(-1)
	goto L509
L508:
	;
	v2097 = base.I32_wrap_i64(v2092)
	goto L509
L509:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2051)), 4, 4))) = v2097
	goto L510
L510:
	;
	v2099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v2100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2099)), 20, 4)))
	v2102 = F_alloc_root(m, v2100, int32(136))
	mBase = m.M
	v2103 = m.ExcPending
	if v2103 != 0 {
		goto L512
	} else {
		goto L513
	}
L511:
	;
	if v2102 == int32(0) {
		v2449 = v2046
		goto L205
	} else {
		goto L515
	}
L512:
	;
	m.ExcPending = 0
	m.G0 = v909
	F__ZSt9terminatev(m)
	mBase = m.M
	v2109 = m.ExcPending
	if v2109 != 0 {
		goto L1
	} else {
		goto L514
	}
L513:
	;
	goto L511
L514:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L515:
	;
	v2112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	v2113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v2114 = F__ZN4ItemC2EP3THD(m, v2102, v2113)
	mBase = m.M
	v2115 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2114)), 96, 4))) = v2115
	v2117 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2114)), 80, 4))) = v2117
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2114)), 112, 1))) = uint8(v2115)
	v2121 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2114)), 104, 8))) = v2121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2114)), 88, 4))) = v1818
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2114)), 120, 8))) = v2121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2114)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2114)), 84, 4))) = v2114 + int32(88)
	v2131 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2114)), 68, 2))))
	v2133 = v2131 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2114)), 68, 2))) = uint16(v2133)
	v2135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1818)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2114)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2114)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2114)), 0, 4))) = int32(16361128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2114)), 70, 2))) = uint16(v2135)
	if v2112 != 0 {
		goto L516
	} else {
		goto L517
	}
L516:
	;
	v2145 = v2112 + v1630
	goto L518
L517:
	;
	v2145 = v2117
	goto L518
L518:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2114)), 132, 4))) = v2145
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2114)), 128, 4))) = int32(16830828)
	v2150 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2114)), 0, 4))) = int32(16829928)
	v2155 = v2150 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v2155)>>(uint(int64(32))%64))) != 0 {
		goto L519
	} else {
		goto L520
	}
L519:
	;
	v2160 = int32(-1)
	goto L521
L520:
	;
	v2160 = base.I32_wrap_i64(v2155)
	goto L521
L521:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2114)), 4, 4))) = v2160
	v2162 = v2114
	v2163 = v2051
	goto L484
L522:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = v2200
	v2204 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v2205 = v2204
	v2206 = v2163
	goto L432
L523:
	;
	goto L524
L524:
	;
	v2171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v2172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2171)), 20, 4)))
	v2174 = F_alloc_root(m, v2172, int32(176))
	mBase = m.M
	v2175 = m.ExcPending
	if v2175 != 0 {
		goto L526
	} else {
		goto L527
	}
L525:
	;
	if v2174 == int32(0) {
		goto L529
	} else {
		goto L530
	}
L526:
	;
	m.ExcPending = 0
	m.G0 = v909
	F__ZSt9terminatev(m)
	mBase = m.M
	v2181 = m.ExcPending
	if v2181 != 0 {
		goto L1
	} else {
		goto L528
	}
L527:
	;
	goto L525
L528:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L529:
	;
	v2200 = int32(0)
	goto L522
L530:
	;
	goto L531
L531:
	;
	v2185 = F__ZN9Item_condC2EP3THDP4ItemS3_(m, v2174, v2171, v2168, v2162)
	mBase = m.M
	v2186 = m.ExcPending
	if v2186 != 0 {
		goto L1
	} else {
		goto L532
	}
L532:
	;
	v2187 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2185)), 168, 4))) = v2187
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2185)), 128, 4))) = int32(16250380)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2185)), 0, 4))) = int32(16249480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2185)), 160, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2185)), 156, 4))) = v2187
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2185)), 164, 4))) = v2185 + int32(160)
	v2200 = v2185
	goto L522
L533:
	;
	v2294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	if v2294 == int32(0) {
		v2326 = v2290
		goto L558
	} else {
		goto L559
	}
L534:
	;
	v2290 = v2206
	goto L533
L535:
	;
	goto L536
L536:
	;
	v2213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v2214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2213)), 0, 4)))
	v2215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2214)), 688, 4)))
	v2216 = m.T0[v2215].(func(*base.Module, int32, int32) int32)(m, v2213, v1630)
	mBase = m.M
	v2217 = m.ExcPending
	if v2217 != 0 {
		goto L1
	} else {
		goto L537
	}
L537:
	;
	v2218 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2216)), 68, 2))))
	if v2218&int32(1) == int32(0) {
		goto L538
	} else {
		goto L539
	}
L538:
	;
	v2290 = v2206
	goto L533
L539:
	;
	goto L540
L540:
	;
	v2223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	if v2223 == int32(0) {
		goto L541
	} else {
		goto L542
	}
L541:
	;
	v2290 = v2206
	goto L533
L542:
	;
	goto L543
L543:
	;
	goto L544
L544:
	;
	v2226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v2227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2226)), 20, 4)))
	v2229 = F_alloc_root(m, v2227, int32(136))
	mBase = m.M
	v2230 = m.ExcPending
	if v2230 != 0 {
		goto L546
	} else {
		goto L547
	}
L545:
	;
	if v2229 == int32(0) {
		goto L549
	} else {
		goto L550
	}
L546:
	;
	m.ExcPending = 0
	m.G0 = v909
	F__ZSt9terminatev(m)
	mBase = m.M
	v2236 = m.ExcPending
	if v2236 != 0 {
		goto L1
	} else {
		goto L548
	}
L547:
	;
	goto L545
L548:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L549:
	;
	v2449 = int32(1)
	goto L205
L550:
	;
	goto L551
L551:
	;
	v2240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	v2241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v2242 = F__ZN4ItemC2EP3THD(m, v2229, v2241)
	mBase = m.M
	v2243 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2242)), 96, 4))) = v2243
	v2245 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2242)), 80, 4))) = v2245
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2242)), 112, 1))) = uint8(v2243)
	v2249 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2242)), 104, 8))) = v2249
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2242)), 88, 4))) = v2206
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2242)), 120, 8))) = v2249
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2242)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2242)), 84, 4))) = v2242 + int32(88)
	v2259 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2242)), 68, 2))))
	v2261 = v2259 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2242)), 68, 2))) = uint16(v2261)
	v2263 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2206)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2242)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2242)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2242)), 0, 4))) = int32(16361128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2242)), 70, 2))) = uint16(v2263)
	if v2240 != 0 {
		goto L552
	} else {
		goto L553
	}
L552:
	;
	v2273 = v2240 + v1630
	goto L554
L553:
	;
	v2273 = v2245
	goto L554
L554:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2242)), 132, 4))) = v2273
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2242)), 128, 4))) = int32(16830828)
	v2278 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2242)), 0, 4))) = int32(16829928)
	v2283 = v2278 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v2283)>>(uint(int64(32))%64))) != 0 {
		goto L555
	} else {
		goto L556
	}
L555:
	;
	v2288 = int32(-1)
	goto L557
L556:
	;
	v2288 = base.I32_wrap_i64(v2283)
	goto L557
L557:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2242)), 4, 4))) = v2288
	v2290 = v2242
	goto L533
L558:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))) = v2326
	v2333 = v1630 + int32(1)
	if v915 != v2333 {
		v1630 = v2333
		v1634 = v1634 + int32(4)
		goto L400
	} else {
		goto L569
	}
L559:
	;
	goto L560
L560:
	;
	v2297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v2298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2297)), 20, 4)))
	v2300 = F_alloc_root(m, v2298, int32(176))
	mBase = m.M
	v2301 = m.ExcPending
	if v2301 != 0 {
		goto L562
	} else {
		goto L563
	}
L561:
	;
	if v2300 == int32(0) {
		goto L565
	} else {
		goto L566
	}
L562:
	;
	m.ExcPending = 0
	m.G0 = v909
	F__ZSt9terminatev(m)
	mBase = m.M
	v2307 = m.ExcPending
	if v2307 != 0 {
		goto L1
	} else {
		goto L564
	}
L563:
	;
	goto L561
L564:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L565:
	;
	v2326 = int32(0)
	goto L558
L566:
	;
	goto L567
L567:
	;
	v2311 = F__ZN9Item_condC2EP3THDP4ItemS3_(m, v2300, v2297, v2294, v2290)
	mBase = m.M
	v2312 = m.ExcPending
	if v2312 != 0 {
		goto L1
	} else {
		goto L568
	}
L568:
	;
	v2313 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2311)), 168, 4))) = v2313
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2311)), 128, 4))) = int32(16250380)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2311)), 0, 4))) = int32(16249480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2311)), 160, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2311)), 156, 4))) = v2313
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2311)), 164, 4))) = v2311 + int32(160)
	v2326 = v2311
	goto L558
L569:
	;
	goto L401
L570:
	;
	v2357 = int32(0)
	goto L207
L571:
	;
	goto L572
L572:
	;
	v2338 = F__ZN9Item_condC2EP3THDP4ItemS3_(m, v1615, v1612, v1609, v1598)
	mBase = m.M
	v2339 = m.ExcPending
	if v2339 != 0 {
		goto L1
	} else {
		goto L573
	}
L573:
	;
	v2340 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2338)), 168, 4))) = v2340
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2338)), 128, 4))) = int32(16250380)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2338)), 0, 4))) = int32(16249480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2338)), 160, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2338)), 156, 4))) = v2340
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2338)), 164, 4))) = v2338 + int32(160)
	v2357 = v2338
	goto L207
L574:
	;
	v2391 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2375)), 68, 1))))
	if v2391&int32(4) == int32(0) {
		goto L577
	} else {
		goto L578
	}
L575:
	;
	goto L576
L576:
	;
	v2410 = int32(0)
	v2411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	if v2411 == v2410 {
		v2449 = v2410
		goto L205
	} else {
		goto L585
	}
L577:
	;
	v2396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v2398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2375)), 0, 4)))
	v2399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2398)), 44, 4)))
	v2400 = m.T0[v2399].(func(*base.Module, int32, int32, int32) int32)(m, v2375, v2396, int32(0))
	mBase = m.M
	v2401 = m.ExcPending
	if v2401 != 0 {
		goto L1
	} else {
		goto L580
	}
L578:
	;
	v2404 = v2375
	goto L579
L579:
	;
	v2405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2404)), 0, 4)))
	v2406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2405)), 108, 4)))
	m.T0[v2406].(func(*base.Module, int32))(m, v2404)
	mBase = m.M
	v2408 = m.ExcPending
	if v2408 != 0 {
		goto L1
	} else {
		goto L584
	}
L580:
	;
	if v2400 != 0 {
		goto L581
	} else {
		goto L582
	}
L581:
	;
	v2449 = int32(1)
	goto L205
L582:
	;
	goto L583
L583:
	;
	v2403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	v2404 = v2403
	goto L579
L584:
	;
	goto L576
L585:
	;
	if v2389 != 0 {
		goto L586
	} else {
		goto L587
	}
L586:
	;
	v2415 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16007648, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2411)), 52, 8))) = v2415
	v2417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	v2418 = v2417
	goto L588
L587:
	;
	v2418 = v2411
	goto L588
L588:
	;
	v2419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2418)), 68, 1))))
	if v2419&int32(4) == int32(0) {
		goto L589
	} else {
		goto L590
	}
L589:
	;
	v2424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v911)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v911)), 496, 4))) = v2424 | int32(256)
	v2428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v2430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2418)), 0, 4)))
	v2431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2430)), 44, 4)))
	v2432 = m.T0[v2431].(func(*base.Module, int32, int32, int32) int32)(m, v2418, v2428, int32(0))
	mBase = m.M
	v2433 = m.ExcPending
	if v2433 != 0 {
		goto L1
	} else {
		goto L592
	}
L590:
	;
	v2440 = v2418
	goto L591
L591:
	;
	v2441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2440)), 0, 4)))
	v2442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2441)), 108, 4)))
	m.T0[v2442].(func(*base.Module, int32))(m, v2440)
	mBase = m.M
	v2444 = m.ExcPending
	if v2444 != 0 {
		goto L1
	} else {
		goto L596
	}
L592:
	;
	v2434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v911)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v911)), 496, 4))) = v2434 & int32(-257)
	if v2432 != 0 {
		goto L593
	} else {
		goto L594
	}
L593:
	;
	v2449 = int32(1)
	goto L205
L594:
	;
	goto L595
L595:
	;
	v2439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	v2440 = v2439
	goto L591
L596:
	;
	v2449 = v2410
	goto L205
L597:
	;
	v2508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 568, 4)))
	v2509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2508)), 8, 4)))
	v2510 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2509)), 40, 1))))
	v2511 = int32(8)
	v2512 = v2510 | v2511
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2509)), 40, 1))) = uint8(v2512)
	v2514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 568, 4)))
	v2515 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2514)), 40, 1))))
	v2517 = v2515 | v2511
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2514)), 40, 1))) = uint8(v2517)
	return v2484
L598:
	;
	if v2488 != 0 {
		goto L599
	} else {
		goto L600
	}
L599:
	;
	v2490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2485)), 0, 4)))
	v2491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2490)), 800, 4)))
	v2492 = m.T0[v2491].(func(*base.Module, int32) int32)(m, v2485)
	mBase = m.M
	v2493 = m.ExcPending
	if v2493 != 0 {
		goto L1
	} else {
		goto L602
	}
L600:
	;
	goto L601
L601:
	;
	v2496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 568, 4)))
	v2497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2496)), 40, 1))))
	v2498 = int32(64)
	v2499 = v2497 | v2498
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2496)), 40, 1))) = uint8(v2499)
	v2501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 568, 4)))
	v2502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2501)), 8, 4)))
	v2503 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2502)), 40, 1))))
	v2505 = v2503 | v2498
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2502)), 40, 1))) = uint8(v2505)
	goto L597
L602:
	;
	if v2492 == int32(0) {
		goto L597
	} else {
		goto L603
	}
L603:
	;
	goto L601
}

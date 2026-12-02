package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN18Prepared_statement7prepareEPKcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int64
	_ = v83
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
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
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int64
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int64
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v150, v150__h uint64
	_, _ = v150, v150__h
	var v151 int32
	_ = v151
	var v161 int32
	_ = v161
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
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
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
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v347 int32
	_ = v347
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v382 int32
	_ = v382
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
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
	var v433 int32
	_ = v433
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
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v486 int32
	_ = v486
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v509 int32
	_ = v509
	var v512 int32
	_ = v512
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v537 int64
	_ = v537
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v572 int32
	_ = v572
	var v609 int32
	_ = v609
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v630 int32
	_ = v630
	var v638 int32
	_ = v638
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v666 int32
	_ = v666
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v678 int32
	_ = v678
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v684 int32
	_ = v684
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v690 int32
	_ = v690
	var v694 int32
	_ = v694
	var v697 int32
	_ = v697
	var v699 int32
	_ = v699
	var v701 int32
	_ = v701
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v734 int32
	_ = v734
	var v738 int32
	_ = v738
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v745 int32
	_ = v745
	var v747 int32
	_ = v747
	var v749 int32
	_ = v749
	var v751 int32
	_ = v751
	var v753 int32
	_ = v753
	var v755 int32
	_ = v755
	var v756 int64
	_ = v756
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v768 int32
	_ = v768
	var v769 int32
	_ = v769
	var v772 int32
	_ = v772
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v778 int32
	_ = v778
	var v780 int32
	_ = v780
	var v781 int32
	_ = v781
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	var v788 int32
	_ = v788
	var v790 int32
	_ = v790
	var v801 int32
	_ = v801
	var v804 int32
	_ = v804
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v812 int32
	_ = v812
	var v817 int32
	_ = v817
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v831 int32
	_ = v831
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v859 int32
	_ = v859
	var v866 int32
	_ = v866
	var v871 int32
	_ = v871
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v880 int32
	_ = v880
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v886 int32
	_ = v886
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v900 int32
	_ = v900
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v910 int32
	_ = v910
	var v912 int32
	_ = v912
	var v913 int32
	_ = v913
	var v916 int64
	_ = v916
	var v917 int32
	_ = v917
	var v918 int32
	_ = v918
	var v919 int64
	_ = v919
	var v922 int32
	_ = v922
	var v926 int32
	_ = v926
	var v927 int32
	_ = v927
	var v931 int32
	_ = v931
	var v934 int32
	_ = v934
	var v935 int32
	_ = v935
	var v940 int32
	_ = v940
	var v941 int32
	_ = v941
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v950 int32
	_ = v950
	var v951 int32
	_ = v951
	var v952 int32
	_ = v952
	var v956 int32
	_ = v956
	var v969 int32
	_ = v969
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v986 int32
	_ = v986
	var v987 int32
	_ = v987
	var v988 int32
	_ = v988
	var v989 int32
	_ = v989
	var v990 int32
	_ = v990
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v996 int32
	_ = v996
	var v997 int32
	_ = v997
	var v998 int32
	_ = v998
	var v999 int32
	_ = v999
	var v1001 int32
	_ = v1001
	var v1005 int32
	_ = v1005
	var v1013 int32
	_ = v1013
	var v1014 int32
	_ = v1014
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1023 int32
	_ = v1023
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1026 int32
	_ = v1026
	var v1028 int32
	_ = v1028
	var v1030 int32
	_ = v1030
	var v1031 int32
	_ = v1031
	var v1032 int32
	_ = v1032
	var v1035 int32
	_ = v1035
	var v1037 int32
	_ = v1037
	var v1038 int32
	_ = v1038
	var v1040 int32
	_ = v1040
	var v1042 int32
	_ = v1042
	var v1048 int32
	_ = v1048
	var v1053 int32
	_ = v1053
	var v1054 int32
	_ = v1054
	var v1057 int32
	_ = v1057
	var v1058 int32
	_ = v1058
	var v1059 int32
	_ = v1059
	var v1060 int32
	_ = v1060
	var v1061 int32
	_ = v1061
	var v1065 int32
	_ = v1065
	var v1066 int32
	_ = v1066
	var v1067 int32
	_ = v1067
	var v1068 int32
	_ = v1068
	var v1071 int32
	_ = v1071
	var v1072 int32
	_ = v1072
	var v1073 int32
	_ = v1073
	var v1074 int32
	_ = v1074
	var v1075 int32
	_ = v1075
	var v1076 int32
	_ = v1076
	var v1078 int32
	_ = v1078
	var v1085 int32
	_ = v1085
	var v1088 int32
	_ = v1088
	var v1092 int32
	_ = v1092
	var v1097 int32
	_ = v1097
	var v1098 int32
	_ = v1098
	var v1101 int32
	_ = v1101
	var v1102 int32
	_ = v1102
	var v1103 int32
	_ = v1103
	var v1104 int32
	_ = v1104
	var v1105 int32
	_ = v1105
	var v1109 int32
	_ = v1109
	var v1110 int32
	_ = v1110
	var v1111 int32
	_ = v1111
	var v1112 int32
	_ = v1112
	var v1113 int32
	_ = v1113
	var v1114 int32
	_ = v1114
	var v1115 int32
	_ = v1115
	var v1116 int32
	_ = v1116
	var v1117 int32
	_ = v1117
	var v1119 int32
	_ = v1119
	var v1120 int32
	_ = v1120
	var v1122 int32
	_ = v1122
	var v1124 int32
	_ = v1124
	var v1125 int32
	_ = v1125
	var v1130 int32
	_ = v1130
	var v1132 int32
	_ = v1132
	var v1133 int32
	_ = v1133
	var v1136 int32
	_ = v1136
	var v1138 int32
	_ = v1138
	var v1140 int64
	_ = v1140
	var v1142, v1142__h uint64
	_, _ = v1142, v1142__h
	var v1162 int64
	_ = v1162
	var v1174 int32
	_ = v1174
	var v1316 int64
	_ = v1316
	var v1330 int32
	_ = v1330
	var v1333 int32
	_ = v1333
	var v1334 int32
	_ = v1334
	var v1337 int32
	_ = v1337
	var v1338 int32
	_ = v1338
	var v1340 int32
	_ = v1340
	var v1341 int32
	_ = v1341
	var v1346 int32
	_ = v1346
	var v1347 int32
	_ = v1347
	var v1348 int32
	_ = v1348
	var v1349 int32
	_ = v1349
	var v1351 int32
	_ = v1351
	var v1352 int32
	_ = v1352
	var v1353 int32
	_ = v1353
	var v1354 int32
	_ = v1354
	var v1357 int32
	_ = v1357
	var v1358 int32
	_ = v1358
	var v1361 int32
	_ = v1361
	var v1362 int32
	_ = v1362
	var v1365 int32
	_ = v1365
	var v1366 int32
	_ = v1366
	var v1368, v1368__h uint64
	_, _ = v1368, v1368__h
	var v1371 int32
	_ = v1371
	var v1387 int32
	_ = v1387
	var v1398 int32
	_ = v1398
	var v1399 int32
	_ = v1399
	var v1401 int32
	_ = v1401
	var v1402 int32
	_ = v1402
	var v1403 int32
	_ = v1403
	var v1406 int32
	_ = v1406
	var v1407 int32
	_ = v1407
	var v1409 int32
	_ = v1409
	var v1411 int32
	_ = v1411
	var v1412 int32
	_ = v1412
	var v1415 int32
	_ = v1415
	var v1416 int32
	_ = v1416
	var v1419 int32
	_ = v1419
	var v1420 int32
	_ = v1420
	var v1422 int32
	_ = v1422
	var v1424 int32
	_ = v1424
	var v1429 int32
	_ = v1429
	var v1430 int32
	_ = v1430
	var v1432 int32
	_ = v1432
	var v1436 int32
	_ = v1436
	var v1437 int32
	_ = v1437
	var v1440 int32
	_ = v1440
	var v1449 int32
	_ = v1449
	var v1450 int32
	_ = v1450
	var v1453 int32
	_ = v1453
	var v1454 int32
	_ = v1454
	var v1455 int32
	_ = v1455
	var v1458 int32
	_ = v1458
	var v1459 int32
	_ = v1459
	var v1462 int32
	_ = v1462
	var v1463 int32
	_ = v1463
	var v1465 int32
	_ = v1465
	var v1472 int32
	_ = v1472
	var v1474 int32
	_ = v1474
	var v1481 int32
	_ = v1481
	var v1482 int32
	_ = v1482
	var v1484 int32
	_ = v1484
	var v1489 int32
	_ = v1489
	var v1492 int32
	_ = v1492
	var v1494 int32
	_ = v1494
	var v1497 int32
	_ = v1497
	var v1500 int32
	_ = v1500
	var v1501 int32
	_ = v1501
	var v1503 int32
	_ = v1503
	var v1508 int32
	_ = v1508
	var v1509 int64
	_ = v1509
	var v1512 int32
	_ = v1512
	var v1515 int32
	_ = v1515
	var v1517 int32
	_ = v1517
	var v1523 int32
	_ = v1523
	var v1524 int32
	_ = v1524
	var v1527 int32
	_ = v1527
	var v1529 int32
	_ = v1529
	var v1535 int32
	_ = v1535
	var v1536 int32
	_ = v1536
	var v1539 int32
	_ = v1539
	var v1541 int32
	_ = v1541
	var v1543 int32
	_ = v1543
	var v1549 int32
	_ = v1549
	var v1556 int32
	_ = v1556
	var v1557 int64
	_ = v1557
	var v1561 int32
	_ = v1561
	var v1569 int32
	_ = v1569
	var v1570 int64
	_ = v1570
	var v1580 int32
	_ = v1580
	var v1581 int32
	_ = v1581
	var v1584 int32
	_ = v1584
	var v1586 int32
	_ = v1586
	var v1592 int32
	_ = v1592
	var v1593 int32
	_ = v1593
	var v1596 int32
	_ = v1596
	var v1598 int32
	_ = v1598
	var v1604 int32
	_ = v1604
	var v1605 int32
	_ = v1605
	var v1608 int32
	_ = v1608
	var v1610 int32
	_ = v1610
	var v1612 int32
	_ = v1612
	var v1618 int32
	_ = v1618
	var v1621 int32
	_ = v1621
	var v1624 int32
	_ = v1624
	var v1626 int32
	_ = v1626
	var v1631 int32
	_ = v1631
	var v1637 int32
	_ = v1637
	var v1643 int32
	_ = v1643
	var v1646 int32
	_ = v1646
	var v1647 int32
	_ = v1647
	var v1648 int32
	_ = v1648
	var v1651 int32
	_ = v1651
	var v1655 int32
	_ = v1655
	var v1656 int32
	_ = v1656
	var v1657 int32
	_ = v1657
	var v1658 int32
	_ = v1658
	var v1661 int32
	_ = v1661
	var v1662 int32
	_ = v1662
	var v1663 int32
	_ = v1663
	var v1664 int32
	_ = v1664
	var v1665 int32
	_ = v1665
	var v1666 int32
	_ = v1666
	var v1668 int32
	_ = v1668
	var v1675 int32
	_ = v1675
	var v1676 int32
	_ = v1676
	var v1678 int32
	_ = v1678
	var v1680 int32
	_ = v1680
	var v1686 int32
	_ = v1686
	var v1692 int32
	_ = v1692
	var v1693 int32
	_ = v1693
	var v1696 int32
	_ = v1696
	var v1697 int32
	_ = v1697
	var v1698 int32
	_ = v1698
	var v1699 int32
	_ = v1699
	var v1700 int32
	_ = v1700
	var v1704 int32
	_ = v1704
	var v1705 int32
	_ = v1705
	var v1706 int32
	_ = v1706
	var v1707 int32
	_ = v1707
	var v1710 int32
	_ = v1710
	var v1711 int32
	_ = v1711
	var v1712 int32
	_ = v1712
	var v1713 int32
	_ = v1713
	var v1714 int32
	_ = v1714
	var v1715 int32
	_ = v1715
	var v1717 int32
	_ = v1717
	var v1724 int32
	_ = v1724
	var v1725 int32
	_ = v1725
	var v1726 int32
	_ = v1726
	var v1727 int32
	_ = v1727
	var v1728 int32
	_ = v1728
	var v1729 int32
	_ = v1729
	var v1732 int32
	_ = v1732
	var v1733 int32
	_ = v1733
	var v1734 int32
	_ = v1734
	var v1735 int32
	_ = v1735
	var v1736 int32
	_ = v1736
	var v1737 int32
	_ = v1737
	var v1741 int32
	_ = v1741
	var v1742 int32
	_ = v1742
	var v1745 int32
	_ = v1745
	var v1750 int32
	_ = v1750
	var v1751 int32
	_ = v1751
	var v1752 int32
	_ = v1752
	var v1754 int32
	_ = v1754
	var v1757 int32
	_ = v1757
	var v1760 int32
	_ = v1760
	var v1763 int32
	_ = v1763
	var v1765 int32
	_ = v1765
	var v1766 int32
	_ = v1766
	var v1772 int32
	_ = v1772
	var v1781 int32
	_ = v1781
	var v1788 int32
	_ = v1788
	var v1789 int32
	_ = v1789
	var v1790 int32
	_ = v1790
	var v1792 int32
	_ = v1792
	var v1796 int32
	_ = v1796
	var v1797 int32
	_ = v1797
	var v1798 int32
	_ = v1798
	var v1799 int32
	_ = v1799
	var v1802 int32
	_ = v1802
	var v1803 int32
	_ = v1803
	var v1804 int32
	_ = v1804
	var v1805 int32
	_ = v1805
	var v1806 int32
	_ = v1806
	var v1807 int32
	_ = v1807
	var v1809 int32
	_ = v1809
	var v1812 int32
	_ = v1812
	var v1815 int32
	_ = v1815
	var v1816 int32
	_ = v1816
	var v1819 int32
	_ = v1819
	var v1820 int32
	_ = v1820
	var v1821 int32
	_ = v1821
	var v1823 int32
	_ = v1823
	var v1824 int32
	_ = v1824
	var v1828 int32
	_ = v1828
	var v1831 int32
	_ = v1831
	var v1841 int32
	_ = v1841
	var v1842 int32
	_ = v1842
	var v1843 int32
	_ = v1843
	var v1844 int32
	_ = v1844
	var v1845 int32
	_ = v1845
	var v1846 int32
	_ = v1846
	var v1847 int32
	_ = v1847
	var v1849 int32
	_ = v1849
	var v1850 int32
	_ = v1850
	var v1851 int32
	_ = v1851
	var v1852 int32
	_ = v1852
	var v1854 int32
	_ = v1854
	var v1855 int32
	_ = v1855
	var v1857 int32
	_ = v1857
	var v1858 int32
	_ = v1858
	var v1861 int32
	_ = v1861
	var v1862 int32
	_ = v1862
	var v1863 int32
	_ = v1863
	var v1868 int32
	_ = v1868
	var v1871 int32
	_ = v1871
	var v1872 int32
	_ = v1872
	var v1873 int32
	_ = v1873
	var v1877 int32
	_ = v1877
	var v1880 int32
	_ = v1880
	var v1883 int32
	_ = v1883
	var v1884 int32
	_ = v1884
	var v1896 int32
	_ = v1896
	var v1910 int32
	_ = v1910
	var v1911 int32
	_ = v1911
	var v1912 int32
	_ = v1912
	var v1913 int32
	_ = v1913
	var v1916 int32
	_ = v1916
	var v1917 int32
	_ = v1917
	var v1918 int32
	_ = v1918
	var v1919 int32
	_ = v1919
	var v1926 int32
	_ = v1926
	var v1947 int32
	_ = v1947
	var v1948 int32
	_ = v1948
	var v1951 int32
	_ = v1951
	var v1952 int32
	_ = v1952
	var v1953 int32
	_ = v1953
	var v1954 int32
	_ = v1954
	var v1961 int32
	_ = v1961
	var v1962 int32
	_ = v1962
	var v1966 int32
	_ = v1966
	var v1980 int32
	_ = v1980
	var v1985 int32
	_ = v1985
	var v1986 int32
	_ = v1986
	var v1987 int32
	_ = v1987
	var v1988 int32
	_ = v1988
	var v1989 int32
	_ = v1989
	var v1992 int32
	_ = v1992
	var v2023 int32
	_ = v2023
	var v2040 int32
	_ = v2040
	var v2041 int32
	_ = v2041
	var v2042 int32
	_ = v2042
	var v2044 int32
	_ = v2044
	var v2049 int32
	_ = v2049
	var v2050 int32
	_ = v2050
	var v2053 int64
	_ = v2053
	var v2057 int32
	_ = v2057
	var v2062 int32
	_ = v2062
	var v2063 int32
	_ = v2063
	var v2064 int32
	_ = v2064
	var v2068 int32
	_ = v2068
	var v2070 int32
	_ = v2070
	var v2072 int32
	_ = v2072
	var v2073 int32
	_ = v2073
	var v2080 int32
	_ = v2080
	var v2084 int32
	_ = v2084
	var v2085 int32
	_ = v2085
	var v2089 int32
	_ = v2089
	var v2091 int32
	_ = v2091
	var v2092 int32
	_ = v2092
	var v2098 int32
	_ = v2098
	var v2099 int32
	_ = v2099
	var v2101 int32
	_ = v2101
	var v2103 int32
	_ = v2103
	var v2104 int32
	_ = v2104
	var v2106 int32
	_ = v2106
	var v2107 int32
	_ = v2107
	var v2111 int32
	_ = v2111
	var v2113 int32
	_ = v2113
	var v2114 int32
	_ = v2114
	var v2117 int32
	_ = v2117
	var v2119 int32
	_ = v2119
	var v2121 int32
	_ = v2121
	var v2122 int32
	_ = v2122
	var v2125 int32
	_ = v2125
	var v2128 int32
	_ = v2128
	var v2130 int32
	_ = v2130
	var v2132 int32
	_ = v2132
	var v2142 int32
	_ = v2142
	var v2143 int32
	_ = v2143
	var v2144 int32
	_ = v2144
	var v2145 int32
	_ = v2145
	var v2146 int32
	_ = v2146
	var v2147 int32
	_ = v2147
	var v2148 int32
	_ = v2148
	var v2150 int32
	_ = v2150
	var v2154 int32
	_ = v2154
	var v2155 int32
	_ = v2155
	var v2156 int32
	_ = v2156
	var v2157 int32
	_ = v2157
	var v2158 int32
	_ = v2158
	var v2159 int32
	_ = v2159
	var v2161 int32
	_ = v2161
	var v2162 int64
	_ = v2162
	var v2166 int32
	_ = v2166
	var v2169 int32
	_ = v2169
	var v2170 int32
	_ = v2170
	var v2172 int32
	_ = v2172
	var v2173 int32
	_ = v2173
	var v2178 int32
	_ = v2178
	var v2181 int32
	_ = v2181
	var v2187 int32
	_ = v2187
	var v2188 int32
	_ = v2188
	var v2190 int32
	_ = v2190
	var v2192 int32
	_ = v2192
	var v2194 int32
	_ = v2194
	var v2195 int32
	_ = v2195
	var v2206 int32
	_ = v2206
	var v2207 int32
	_ = v2207
	var v2212 int32
	_ = v2212
	var v2213 int32
	_ = v2213
	var v2218 int32
	_ = v2218
	var v2219 int32
	_ = v2219
	var v2224 int32
	_ = v2224
	var v2225 int32
	_ = v2225
	var v2229 int32
	_ = v2229
	var v2230 int32
	_ = v2230
	var v2232 int32
	_ = v2232
	var v2234 int32
	_ = v2234
	var v2240 int32
	_ = v2240
	var v2245 int32
	_ = v2245
	var v2246 int32
	_ = v2246
	var v2249 int32
	_ = v2249
	var v2250 int32
	_ = v2250
	var v2251 int32
	_ = v2251
	var v2252 int32
	_ = v2252
	var v2253 int32
	_ = v2253
	var v2257 int32
	_ = v2257
	var v2258 int32
	_ = v2258
	var v2259 int32
	_ = v2259
	var v2260 int32
	_ = v2260
	var v2263 int32
	_ = v2263
	var v2264 int32
	_ = v2264
	var v2265 int32
	_ = v2265
	var v2266 int32
	_ = v2266
	var v2267 int32
	_ = v2267
	var v2268 int32
	_ = v2268
	var v2270 int32
	_ = v2270
	var v2277 int32
	_ = v2277
	var v2279 int32
	_ = v2279
	var v2281 int32
	_ = v2281
	var v2284 int32
	_ = v2284
	var v2290 int32
	_ = v2290
	var v2306 int32
	_ = v2306
	var v2307 int32
	_ = v2307
	var v2309 int32
	_ = v2309
	var v2313 int32
	_ = v2313
	var v2314 int32
	_ = v2314
	var v2315 int32
	_ = v2315
	var v2317 int32
	_ = v2317
	var v2321 int32
	_ = v2321
	var v2322 int32
	_ = v2322
	var v2323 int32
	_ = v2323
	var v2324 int32
	_ = v2324
	var v2325 int32
	_ = v2325
	var v2326 int32
	_ = v2326
	var v2327 int32
	_ = v2327
	var v2328 int32
	_ = v2328
	var v2329 int32
	_ = v2329
	var v2331 int32
	_ = v2331
	var v2332 int64
	_ = v2332
	var v2335 int32
	_ = v2335
	var v2338 int32
	_ = v2338
	var v2340 int32
	_ = v2340
	var v2342 int32
	_ = v2342
	var v2348 int32
	_ = v2348
	var v2352 int32
	_ = v2352
	var v2354 int32
	_ = v2354
	var v2355 int32
	_ = v2355
	var v2358 int32
	_ = v2358
	var v2360 int32
	_ = v2360
	var v2362 int32
	_ = v2362
	var v2368 int32
	_ = v2368
	var v2375 int32
	_ = v2375
	var v2376 int32
	_ = v2376
	var v2377 int32
	_ = v2377
	var v2378 int32
	_ = v2378
	var v2379 int32
	_ = v2379
	var v2380 int32
	_ = v2380
	var v2381 int32
	_ = v2381
	var v2382 int32
	_ = v2382
	var v2384 int32
	_ = v2384
	var v2385 int32
	_ = v2385
	var v2392 int32
	_ = v2392
	var v2393 int32
	_ = v2393
	var v2396 int32
	_ = v2396
	var v2397 int32
	_ = v2397
	var v2399 int32
	_ = v2399
	var v2407 int32
	_ = v2407
	var v2411 int32
	_ = v2411
	var v2412 int32
	_ = v2412
	var v2416 int32
	_ = v2416
	var v2418 int32
	_ = v2418
	var v2419 int32
	_ = v2419
	var v2425 int32
	_ = v2425
	var v2426 int32
	_ = v2426
	var v2428 int32
	_ = v2428
	var v2430 int32
	_ = v2430
	var v2431 int32
	_ = v2431
	var v2433 int32
	_ = v2433
	var v2434 int32
	_ = v2434
	var v2438 int32
	_ = v2438
	var v2440 int32
	_ = v2440
	var v2441 int32
	_ = v2441
	var v2444 int32
	_ = v2444
	var v2446 int32
	_ = v2446
	var v2448 int32
	_ = v2448
	var v2449 int32
	_ = v2449
	var v2452 int32
	_ = v2452
	var v2455 int32
	_ = v2455
	var v2457 int32
	_ = v2457
	var v2459 int32
	_ = v2459
	var v2469 int32
	_ = v2469
	var v2470 int32
	_ = v2470
	var v2471 int32
	_ = v2471
	var v2472 int32
	_ = v2472
	var v2474 int32
	_ = v2474
	var v2475 int64
	_ = v2475
	var v2479 int32
	_ = v2479
	var v2482 int32
	_ = v2482
	var v2483 int32
	_ = v2483
	var v2484 int32
	_ = v2484
	var v2489 int32
	_ = v2489
	var v2492 int32
	_ = v2492
	var v2498 int32
	_ = v2498
	var v2499 int32
	_ = v2499
	var v2501 int32
	_ = v2501
	var v2503 int32
	_ = v2503
	var v2505 int32
	_ = v2505
	var v2506 int32
	_ = v2506
	var v2513 int32
	_ = v2513
	var v2514 int32
	_ = v2514
	var v2517 int32
	_ = v2517
	var v2518 int32
	_ = v2518
	var v2523 int32
	_ = v2523
	var v2550 int32
	_ = v2550
	var v2558 int32
	_ = v2558
	var v2559 int32
	_ = v2559
	var v2560 int32
	_ = v2560
	var v2561 int32
	_ = v2561
	var v2562 int64
	_ = v2562
	var v2566 int32
	_ = v2566
	var v2569 int32
	_ = v2569
	var v2570 int32
	_ = v2570
	var v2571 int32
	_ = v2571
	var v2572 int32
	_ = v2572
	var v2573 int32
	_ = v2573
	var v2574 int32
	_ = v2574
	var v2575 int32
	_ = v2575
	var v2576 int32
	_ = v2576
	var v2579 int32
	_ = v2579
	var v2582 int32
	_ = v2582
	var v2583 int32
	_ = v2583
	var v2584 int32
	_ = v2584
	var v2585 int32
	_ = v2585
	var v2588 int32
	_ = v2588
	var v2600 int32
	_ = v2600
	var v2602 int32
	_ = v2602
	var v2603 int32
	_ = v2603
	var v2610 int32
	_ = v2610
	var v2611 int32
	_ = v2611
	var v2613 int32
	_ = v2613
	var v2615 int32
	_ = v2615
	var v2618 int32
	_ = v2618
	var v2620 int32
	_ = v2620
	var v2623 int32
	_ = v2623
	var v2624 int32
	_ = v2624
	var v2625 int32
	_ = v2625
	var v2626 int32
	_ = v2626
	var v2627 int32
	_ = v2627
	var v2630 int32
	_ = v2630
	var v2631 int32
	_ = v2631
	var v2632 int32
	_ = v2632
	var v2633 int32
	_ = v2633
	var v2634 int32
	_ = v2634
	var v2635 int32
	_ = v2635
	var v2636 int32
	_ = v2636
	var v2640 int32
	_ = v2640
	var v2641 int32
	_ = v2641
	var v2642 int32
	_ = v2642
	var v2643 int32
	_ = v2643
	var v2644 int32
	_ = v2644
	var v2645 int32
	_ = v2645
	var v2646 int32
	_ = v2646
	var v2647 int32
	_ = v2647
	var v2648 int32
	_ = v2648
	var v2674 int32
	_ = v2674
	var v2677 int32
	_ = v2677
	var v2679 int32
	_ = v2679
	var v2680 int32
	_ = v2680
	var v2686 int32
	_ = v2686
	var v2690 int32
	_ = v2690
	var v2699 int32
	_ = v2699
	var v2702 int32
	_ = v2702
	var v2705 int32
	_ = v2705
	var v2706 int32
	_ = v2706
	var v2710 int32
	_ = v2710
	var v2712 int32
	_ = v2712
	var v2714 int32
	_ = v2714
	var v2715 int32
	_ = v2715
	var v2716 int32
	_ = v2716
	var v2717 int32
	_ = v2717
	var v2718 int32
	_ = v2718
	var v2719 int32
	_ = v2719
	var v2720 int32
	_ = v2720
	var v2726 int32
	_ = v2726
	var v2727 int32
	_ = v2727
	var v2731 int32
	_ = v2731
	var v2733 int32
	_ = v2733
	var v2734 int32
	_ = v2734
	var v2738 int32
	_ = v2738
	var v2739 int32
	_ = v2739
	var v2740 int32
	_ = v2740
	var v2741 int32
	_ = v2741
	var v2742 int32
	_ = v2742
	var v2767 int32
	_ = v2767
	var v2768 int64
	_ = v2768
	var v2773 int32
	_ = v2773
	var v2774 int32
	_ = v2774
	var v2799 int32
	_ = v2799
	var v2800 int64
	_ = v2800
	var v2805 int32
	_ = v2805
	var v2806 int32
	_ = v2806
	var v2831 int32
	_ = v2831
	var v2832 int64
	_ = v2832
	var v2838 int32
	_ = v2838
	var v2846 int32
	_ = v2846
	var v2865 int32
	_ = v2865
	var v2871 int32
	_ = v2871
	var v2875 int32
	_ = v2875
	var v2881 int32
	_ = v2881
	var v2885 int32
	_ = v2885
	var v2886 int32
	_ = v2886
	var v2912 int32
	_ = v2912
	var v2913 int32
	_ = v2913
	var v2915 int32
	_ = v2915
	var v2941 int32
	_ = v2941
	var v2942 int32
	_ = v2942
	var v2945 int32
	_ = v2945
	var v2946 int32
	_ = v2946
	var v2947 int32
	_ = v2947
	var v2949 int32
	_ = v2949
	var v2950 int32
	_ = v2950
	var v2956 int32
	_ = v2956
	var v2957 int32
	_ = v2957
	var v2958 int32
	_ = v2958
	var v2961 int32
	_ = v2961
	var v2962 int32
	_ = v2962
	var v2963 int32
	_ = v2963
	var v2964 int32
	_ = v2964
	var v2970 int32
	_ = v2970
	var v2972 int32
	_ = v2972
	var v2973 int32
	_ = v2973
	var v2976 int32
	_ = v2976
	var v2977 int32
	_ = v2977
	var v2979 int32
	_ = v2979
	var v2984 int32
	_ = v2984
	var v2985 int32
	_ = v2985
	var v2986 int32
	_ = v2986
	var v2987 int32
	_ = v2987
	var v2988 int32
	_ = v2988
	var v2990 int32
	_ = v2990
	var v2991 int32
	_ = v2991
	var v2993 int32
	_ = v2993
	var v2995 int32
	_ = v2995
	var v2996 int32
	_ = v2996
	var v2997 int32
	_ = v2997
	var v2999 int32
	_ = v2999
	var v3000 int32
	_ = v3000
	var v3001 int32
	_ = v3001
	var v3007 int32
	_ = v3007
	var v3010 int32
	_ = v3010
	var v3011 int32
	_ = v3011
	var v3014 int32
	_ = v3014
	var v3018 int32
	_ = v3018
	var v3020 int32
	_ = v3020
	var v3022 int32
	_ = v3022
	var v3023 int32
	_ = v3023
	var v3026 int32
	_ = v3026
	var v3027 int32
	_ = v3027
	var v3028 int32
	_ = v3028
	var v3029 int32
	_ = v3029
	var v3032 int32
	_ = v3032
	var v3038 int32
	_ = v3038
	var v3045 int32
	_ = v3045
	var v3046 int32
	_ = v3046
	var v3057 int32
	_ = v3057
	var v3058 int32
	_ = v3058
	var v3067 int32
	_ = v3067
	var v3068 int32
	_ = v3068
	var v3070 int32
	_ = v3070
	var v3074 int32
	_ = v3074
	var v3078 int32
	_ = v3078
	var v3079 int32
	_ = v3079
	var v3081 int32
	_ = v3081
	var v3082 int32
	_ = v3082
	var v3084 int32
	_ = v3084
	var v3091 int32
	_ = v3091
	var v3092 int32
	_ = v3092
	var v3093 int32
	_ = v3093
	var v3096 int32
	_ = v3096
	var v3097 int64
	_ = v3097
	var v3098 int64
	_ = v3098
	var v3105 int64
	_ = v3105
	var v3115 int32
	_ = v3115
	var v3123 int32
	_ = v3123
	var v3130 int32
	_ = v3130
	var v3131 int64
	_ = v3131
	var v3135 int32
	_ = v3135
	var v3145 int32
	_ = v3145
	var v3153 int32
	_ = v3153
	var v3160 int32
	_ = v3160
	var v3161 int64
	_ = v3161
	var v3164 int32
	_ = v3164
	var v3165 int32
	_ = v3165
	var v3168 int32
	_ = v3168
	var v3169 int32
	_ = v3169
	var v3171 int32
	_ = v3171
	var v3173 int32
	_ = v3173
	var v3174 int32
	_ = v3174
	var v3178 int32
	_ = v3178
	var v3187 int32
	_ = v3187
	var v3188 int32
	_ = v3188
	var v3196 int32
	_ = v3196
	var v3204 int32
	_ = v3204
	var v3212 int32
	_ = v3212
	var v3213 int32
	_ = v3213
	var v3221 int32
	_ = v3221
	var v3228 int32
	_ = v3228
	var v3229 int32
	_ = v3229
	v24 = m.G0
	v26 = v24 - int32(496)
	m.G0 = v26
	v30 = F__ZN9StatementC2Ev(m, v26+int32(216))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 3452, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 3452, 4))) = v35 + int32(1)
	goto L3
L3:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v41 = F_alloc_root(m, v39, int32(4808))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v41 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	m.ExcPending = 0
	m.G0 = v26
	F__ZSt9terminatev(m)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L1
	} else {
		goto L7
	}
L6:
	;
	goto L4
L7:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L8:
	;
	v3228 = F__ZN9StatementD2Ev(m, v3221)
	mBase = m.M
	v3229 = m.ExcPending
	if v3229 != 0 {
		goto L1
	} else {
		goto L792
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(0)
	v3212 = int32(1)
	v3213 = v26
	v3221 = v30
	goto L8
L10:
	;
	goto L11
L11:
	;
	goto L13
L12:
	;
	F__ZN10Yacc_stateD2Ev(m, v161)
	mBase = m.M
	v3204 = m.ExcPending
	if v3204 != 0 {
		goto L1
	} else {
		goto L791
	}
L13:
	;
	v54 = F__ZN3LEXC2Ev(m, v41)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		v3145 = v26
		v3153 = v30
		goto L15
	} else {
		goto L16
	}
L14:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = v3097*int64(1000000) + v3105
	v3168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v3169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3168)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 880, 4))) = v3169
	v3171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3168)), 2644, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4))) = v3171
	v3173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v3174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3173)), 4058, 4)))
	v3178 = int32(base.Ui32(v3174)>>(uint(int32(18))%32)) & int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 1))) = uint8(v3178)
	v3187 = v2995
	v3188 = v26
	v3196 = v30
	goto L12
L15:
	;
	v3160 = int32(m.ExcTag)
	v3161 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v3145
	v3164 = F__ZN9StatementD2Ev(m, v3153)
	mBase = m.M
	v3165 = m.ExcPending
	if v3165 != 0 {
		goto L1
	} else {
		goto L790
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4800, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = int32(16826896)
	v60 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4804, 4))) = v60
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4792, 4))) = v60
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4796, 4))) = v54 + int32(4792)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 2360, 4))) = v54
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 104, 4)))
	if v70 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	F__ZN9Statement22set_n_backup_statementEPS_S0_(m, v85, l0, v30)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		v3145 = v26
		v3153 = v30
		goto L15
	} else {
		goto L25
	}
L18:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 100, 4)))
	v73 = F_strmake_root(m, v71, v72, v70)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		v3145 = v26
		v3153 = v30
		goto L15
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = v83
	v85 = v69
	goto L17
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v73
	if v73 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v3212 = int32(1)
	v3213 = v26
	v3221 = v30
	goto L8
L23:
	;
	goto L24
L24:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v79
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v85 = v81
	goto L17
L25:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v90 = int32(12)
	v91 = l0 + v90
	v93 = v30 + v90
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 4))) = v94
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4))) = v96
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4))) = v98
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 20, 4))) = v100
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 16, 4))) = v102
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 24, 4))) = v104
	goto L26
L26:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v107 = F__Z11alloc_queryP3THDPKcm(m, v106, l1, l2)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		v3145 = v26
		v3153 = v30
		goto L15
	} else {
		goto L27
	}
L27:
	;
	if v107 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	F__ZN9Statement24restore_backup_statementEPS_S0_(m, v109, l0, v30)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		v3145 = v26
		v3153 = v30
		goto L15
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 20, 4)))
	F__ZNK8Sql_path11lex_cstringEP11st_mem_root(m, v26+int32(24), v128+int32(2648), v131)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		v3145 = v26
		v3153 = v30
		goto L15
	} else {
		goto L33
	}
L31:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 8, 4))) = v113
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4))) = v115
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 12, 4))) = v117
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 20, 4))) = v119
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 16, 4))) = v121
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 24, 4))) = v123
	goto L32
L32:
	;
	v3212 = int32(1)
	v3213 = v26
	v3221 = v30
	goto L8
L33:
	;
	v134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 872, 8))) = v134
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 9964, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 9964, 4))) = v91
	v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 64, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 64, 8))) = v139
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 72, 4))) = v141
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 5424, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 5424, 4))) = l0
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 140, 8))) = int64(0)
	v149 = v26 + int32(148)
	v150, v150__h = 0x0, 0x0
	v151 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 48, 4))) = v151
	base.Simd_p_v128_store(m, v149, int32(32), v150, v150__h)
	base.Simd_p_v128_store(m, v149, int32(16), v150, v150__h)
	base.Simd_p_v128_store(m, v149, v151, v150, v150__h)
	goto L34
L34:
	;
	v161 = v26 + int32(140)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 200, 8))) = int64(12884901889)
	goto L35
L35:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 64, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 68, 4)))
	v169 = F__ZN16Lex_input_stream4initEP3THDPcm(m, v26+int32(24), v166, v167, v168)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		v3115 = v26
		v3123 = v30
		goto L37
	} else {
		goto L38
	}
L36:
	;
	goto L14
L37:
	;
	v3130 = int32(m.ExcTag)
	v3131 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v3115
	F__ZN10Yacc_stateD2Ev(m, v161)
	mBase = m.M
	v3135 = m.ExcPending
	if v3135 != 0 {
		v3145 = v3115
		v3153 = v3123
		goto L15
	} else {
		goto L789
	}
L38:
	;
	if v169 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	F__ZN9Statement24restore_backup_statementEPS_S0_(m, v171, l0, v30)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		v3115 = v26
		v3123 = v30
		goto L37
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 108, 1))))
	v196 = v192&int32(249) | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 108, 1))) = uint8(v196)
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	F__Z9lex_startP3THD(m, v198)
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		v3115 = v26
		v3123 = v30
		goto L37
	} else {
		goto L44
	}
L42:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 8, 4))) = v175
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4))) = v177
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 12, 4))) = v179
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 20, 4))) = v181
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 16, 4))) = v183
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 24, 4))) = v185
	goto L43
L43:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 9964, 4))) = v137
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 5424, 4))) = v144
	v3187 = int32(1)
	v3188 = v26
	v3196 = v30
	goto L12
L44:
	;
	v201 = int32(1)
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 4162, 1))))
	v205 = v203 | v201
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 4162, 1))) = uint8(v205)
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v211 = F__Z9parse_sqlP3THDP12Parser_stateP19Object_creation_ctxb(m, v207, v26+int32(24), int32(0))
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		v3115 = v26
		v3123 = v30
		goto L37
	} else {
		goto L46
	}
L45:
	;
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 4072, 4)))
	if v657 != 0 {
		goto L120
	} else {
		goto L121
	}
L46:
	;
	if v211 != 0 {
		v638 = v201
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 16248, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 556, 4)))
	if v215 == int32(5) {
		v638 = v201
		goto L45
	} else {
		goto L48
	}
L48:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 2768, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v219
	if v219 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	if v329 != 0 {
		v638 = v201
		goto L45
	} else {
		goto L62
	}
L50:
	;
	v329 = int32(0)
	goto L49
L51:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	if base.Ui32(int32(65536)) <= base.Ui32(v219) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 2516, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 1560, 4)))
	F_my_message(m, int32(1390), v229, int32(0))
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		v3115 = v26
		v3123 = v30
		goto L37
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 20, 4)))
	v237 = F_alloc_root(m, v234, v219<<(uint(int32(2))%32))
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		v3115 = v26
		v3123 = v30
		goto L37
	} else {
		goto L56
	}
L55:
	;
	v329 = int32(1)
	goto L49
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4))) = v237
	if v237 == int32(0) {
		v329 = int32(1)
		goto L49
	} else {
		goto L57
	}
L57:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	if v243 == int32(0) {
		goto L50
	} else {
		goto L58
	}
L58:
	;
	v250 = v237
	v252 = v218 + int32(2760)
	goto L59
L59:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4))) = v272
	v275 = v250 + int32(4)
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	if base.Ui32(v275) < base.Ui32(v276+v277<<(uint(int32(2))%32)) {
		v250 = v275
		v252 = v271
		goto L59
	} else {
		goto L61
	}
L60:
	;
	goto L50
L61:
	;
	goto L60
L62:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	if v330 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v638 = int32(0)
	goto L45
L64:
	;
	goto L65
L65:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v335 = m.G0
	v337 = v335 - int32(16)
	m.G0 = v337
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 2324, 4)))
	if v339 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	m.G0 = v337 + int32(16)
	v623 = int32(0)
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 4058, 4)))
	if v609 != 0 {
		goto L117
	} else {
		goto L118
	}
L67:
	;
	v609 = int32(0)
	goto L66
L68:
	;
	v347 = v339
	goto L69
L69:
	;
	v365 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 496, 1))))
	if v365&int32(128) == int32(0) {
		goto L72
	} else {
		goto L73
	}
L70:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 2324, 4)))
	if v471 == int32(0) {
		goto L67
	} else {
		goto L104
	}
L71:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 16, 4)))
	if v470 != 0 {
		v347 = v470
		goto L69
	} else {
		goto L103
	}
L72:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 8, 4)))
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 1432, 4)))
	if v371 == int32(0) {
		goto L71
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	v382 = v347
	goto L77
L75:
	;
	v374 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 496, 1))))
	if v374&int32(128) == int32(0) {
		goto L71
	} else {
		goto L76
	}
L76:
	;
	goto L74
L77:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 8, 4)))
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 1408, 4)))
	if v404 != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	goto L71
L79:
	;
	v405 = int32(1)
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 4)))
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 856, 4)))
	v408 = m.T0[v407].(func(*base.Module, int32) int32)(m, v404)
	mBase = m.M
	v409 = m.ExcPending
	if v409 != 0 {
		v3115 = v26
		v3123 = v30
		goto L37
	} else {
		goto L82
	}
L80:
	;
	v445 = v403
	goto L81
L81:
	;
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 8, 4)))
	if v446 != 0 {
		v382 = v446
		goto L77
	} else {
		goto L102
	}
L82:
	;
	if v408 != int32(1) {
		v609 = v405
		goto L66
	} else {
		goto L83
	}
L83:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 12, 4)))
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4)))
	if v413 != 0 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 1432, 4)))
	if v420 != 0 {
		v609 = v405
		goto L66
	} else {
		goto L90
	}
L85:
	;
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 24, 4)))
	if base.Ui32(int32(3)) <= base.Ui32(v414-int32(1)) {
		goto L84
	} else {
		goto L88
	}
L86:
	;
	goto L87
L87:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 152, 4)))
	if v419 != 0 {
		v609 = v405
		goto L66
	} else {
		goto L89
	}
L88:
	;
	v609 = v405
	goto L66
L89:
	;
	goto L84
L90:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 320, 4)))
	if v421 != 0 {
		v609 = v405
		goto L66
	} else {
		goto L91
	}
L91:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 368, 4)))
	if v422 != int32(1) {
		v609 = v405
		goto L66
	} else {
		goto L92
	}
L92:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 104, 4)))
	if v425 != 0 {
		v609 = v405
		goto L66
	} else {
		goto L93
	}
L93:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 108, 4)))
	if v426 != 0 {
		v609 = v405
		goto L66
	} else {
		goto L94
	}
L94:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 332, 4)))
	if v427 != 0 {
		v609 = v405
		goto L66
	} else {
		goto L95
	}
L95:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 396, 4)))
	if v428 != 0 {
		v609 = v405
		goto L66
	} else {
		goto L96
	}
L96:
	;
	v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 432, 1))))
	if v429 != 0 {
		v609 = v405
		goto L66
	} else {
		goto L97
	}
L97:
	;
	v430 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 496, 1))))
	if v430&int32(24) != 0 {
		v609 = v405
		goto L66
	} else {
		goto L98
	}
L98:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 704, 4)))
	if v433 != 0 {
		v609 = v405
		goto L66
	} else {
		goto L99
	}
L99:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 360, 4)))
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 4, 4)))
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 4)))
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 112, 4)))
	v438 = m.T0[v437].(func(*base.Module, int32) int32)(m, v435)
	mBase = m.M
	v439 = m.ExcPending
	if v439 != 0 {
		v3115 = v26
		v3123 = v30
		goto L37
	} else {
		goto L101
	}
L100:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 8, 4)))
	v445 = v440
	goto L81
L101:
	;
	switch v438 {
	case 0, 12:
		v609 = v405
		goto L66
	default:
		goto L100
	}
L102:
	;
	goto L78
L103:
	;
	goto L70
L104:
	;
	v486 = v471
	goto L105
L105:
	;
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 8, 4)))
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 1408, 4)))
	if v500 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	goto L67
L107:
	;
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 16, 4)))
	if v572 != 0 {
		v486 = v572
		goto L105
	} else {
		goto L116
	}
L108:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 0, 4)))
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 356, 4)))
	v505 = m.T0[v504].(func(*base.Module, int32) int32)(m, v500)
	mBase = m.M
	v506 = m.ExcPending
	if v506 != 0 {
		v3115 = v26
		v3123 = v30
		goto L37
	} else {
		goto L109
	}
L109:
	;
	if v505 == int32(0) {
		goto L107
	} else {
		goto L110
	}
L110:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 264, 4)))
	v512 = v334 + int32(2760)
	goto L111
L111:
	;
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 4)))
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 4, 4)))
	if v534 == int32(0) {
		goto L107
	} else {
		goto L113
	}
L112:
	;
	v609 = v543
	goto L66
L113:
	;
	v537 = int64(4294967764)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 8, 8))) = v537
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 0, 4)))
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 8))) = v537
	v543 = int32(1)
	v545 = m.T0[v540].(func(*base.Module, int32, int32, int32, int32) int32)(m, v509, v337, v534, v543)
	mBase = m.M
	v546 = m.ExcPending
	if v546 != 0 {
		v3115 = v26
		v3123 = v30
		goto L37
	} else {
		goto L114
	}
L114:
	;
	if v545 == int32(0) {
		v512 = v533
		goto L111
	} else {
		goto L115
	}
L115:
	;
	goto L112
L116:
	;
	goto L106
L117:
	;
	v630 = int32(524288)
	goto L119
L118:
	;
	v630 = v623
	goto L119
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 4058, 4))) = v625&int32(-524289) | v630
	v638 = v623
	goto L45
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 8, 4))) = l0
	v659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v660 = v659
	goto L122
L121:
	;
	v660 = v656
	goto L122
L122:
	;
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 7160, 4)))
	v663 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 1712, 1))))
	if v663 != int32(1) {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v699 = int32(0)
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 4, 4)))
	switch v701 - int32(1) {
	case 0, 4, 5, 29, 39, 40:
		goto L134
	case 1, 2, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 33, 34, 35, 36, 37, 38, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69:
		v710 = v699
		goto L131
	case 3, 71:
		goto L133
	case 6, 70:
		goto L132
	case 31:
		goto L136
	default:
		goto L135
	}
L124:
	;
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 4, 4)))
	if base.Ui32(v666-int32(96)) < base.Ui32(int32(3)) {
		goto L123
	} else {
		goto L125
	}
L125:
	;
	if v666 == int32(31) {
		goto L123
	} else {
		goto L126
	}
L126:
	;
	F__ZN9Statement24restore_backup_statementEPS_S0_(m, v661, l0, v30)
	mBase = m.M
	v674 = m.ExcPending
	if v674 != 0 {
		v3115 = v26
		v3123 = v30
		goto L37
	} else {
		goto L127
	}
L127:
	;
	v675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v675)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 8, 4))) = v676
	v678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v675)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4))) = v678
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v675)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 12, 4))) = v680
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v675)), 20, 4))) = v682
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v675)), 16, 4))) = v684
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v675)), 24, 4))) = v686
	goto L128
L128:
	;
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 9964, 4))) = v137
	v690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 5424, 4))) = v144
	v694 = int32(0)
	F_my_error(m, int32(1820), v694, v694)
	mBase = m.M
	v697 = m.ExcPending
	if v697 != 0 {
		v3115 = v26
		v3123 = v30
		goto L37
	} else {
		goto L129
	}
L129:
	;
	v3187 = int32(1)
	v3188 = v26
	v3196 = v30
	goto L12
L130:
	;
	v742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 8, 4))) = v743
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4))) = v745
	v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 12, 4))) = v747
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 20, 4))) = v749
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 16, 4))) = v751
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 24, 4))) = v753
	goto L155
L131:
	;
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 4080, 4)))
	switch v711 - int32(1) {
	case 0:
		goto L139
	case 1:
		goto L140
	default:
		v718 = v710
		goto L138
	}
L132:
	;
	v710 = int32(4)
	goto L131
L133:
	;
	v710 = int32(2)
	goto L131
L134:
	;
	v710 = int32(1)
	goto L131
L135:
	;
	if v701 != int32(147) {
		v710 = v699
		goto L131
	} else {
		goto L137
	}
L136:
	;
	v710 = int32(7)
	goto L131
L137:
	;
	goto L134
L138:
	;
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 4732, 4)))
	if v719 == int32(0) {
		v728 = v718
		goto L141
	} else {
		goto L142
	}
L139:
	;
	v718 = v710 | int32(4)
	goto L138
L140:
	;
	v718 = v710 | int32(2)
	goto L138
L141:
	;
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 132, 4)))
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 324, 4)))
	if v730 != 0 {
		goto L146
	} else {
		goto L147
	}
L142:
	;
	switch v701 - int32(4) {
	case 0, 3:
		goto L143
	case 1, 2:
		v728 = v718
		goto L141
	default:
		goto L144
	}
L143:
	;
	v728 = v718 | int32(1)
	goto L141
L144:
	;
	if v701 != int32(40) {
		v728 = v718
		goto L141
	} else {
		goto L145
	}
L145:
	;
	goto L143
L146:
	;
	v731 = v730
	goto L149
L147:
	;
	goto L148
L148:
	;
	goto L130
L149:
	;
	v734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 556, 4)))
	if int32(7) <= v734 {
		goto L151
	} else {
		goto L152
	}
L150:
	;
	goto L148
L151:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 732, 1))) = uint8(v728)
	goto L153
L152:
	;
	goto L153
L153:
	;
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 0, 4)))
	if v738 != 0 {
		v731 = v738
		goto L149
	} else {
		goto L154
	}
L154:
	;
	goto L150
L155:
	;
	v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v756 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755)), 380, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 8))) = v756
	if v638 != 0 {
		goto L157
	} else {
		goto L158
	}
L156:
	;
	v2942 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v2945 = F__ZN18st_select_lex_unit7cleanupEv(m, v2942+int32(120))
	mBase = m.M
	v2946 = m.ExcPending
	if v2946 != 0 {
		v3115 = v26
		v3123 = v30
		goto L37
	} else {
		goto L742
	}
L157:
	;
	v2912 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v2913 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2912)), 4162, 1))))
	v2915 = v2913 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2912)), 4162, 1))) = uint8(v2915)
	v2941 = int32(1)
	goto L156
L158:
	;
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v759 = F__Z30run_set_statement_if_requestedP3THDP3LEX(m, v755, v758)
	mBase = m.M
	v760 = m.ExcPending
	if v760 != 0 {
		v3115 = v26
		v3123 = v30
		goto L37
	} else {
		goto L159
	}
L159:
	;
	if v759 != 0 {
		goto L157
	} else {
		goto L160
	}
L160:
	;
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 4, 4)))
	v764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 132, 4)))
	v768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 132, 4)))
	v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 324, 4)))
	if v769 == int32(0) {
		goto L162
	} else {
		goto L163
	}
L161:
	;
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 132, 4)))
	if v801 == int32(0) {
		goto L175
	} else {
		goto L176
	}
L162:
	;
	goto L161
L163:
	;
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 8, 4)))
	if v772 == v769 {
		goto L162
	} else {
		goto L164
	}
L164:
	;
	v775 = v769 + int32(4)
	v776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 12, 4)))
	if v775 == v776 {
		goto L165
	} else {
		goto L166
	}
L165:
	;
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 12, 4))) = v778
	goto L167
L166:
	;
	goto L167
L167:
	;
	v780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 8, 4)))
	v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 16, 4)))
	if v775 == v781 {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 16, 4))) = v780
	goto L170
L169:
	;
	goto L170
L170:
	;
	v785 = v762 + int32(8)
	v786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 0, 4))) = v786
	if v786 != 0 {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	v788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 8, 4))) = v788
	goto L173
L172:
	;
	goto L173
L173:
	;
	v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 4, 4))) = v790
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 8, 4))) = v775
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 8, 4))) = v785
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 0, 4))) = v769
	goto L162
L174:
	;
	F__ZN3LEX23resolve_optimizer_hintsEv(m, v762)
	mBase = m.M
	v829 = m.ExcPending
	if v829 != 0 {
		v3115 = v26
		v3123 = v30
		goto L37
	} else {
		goto L187
	}
L175:
	;
	goto L174
L176:
	;
	v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 588, 4)))
	if v804 == int32(1) {
		goto L175
	} else {
		goto L177
	}
L177:
	;
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 2324, 4)))
	if v807 != 0 {
		goto L178
	} else {
		goto L179
	}
L178:
	;
	v808 = v807
	goto L181
L179:
	;
	goto L180
L180:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 588, 4))) = int32(1)
	goto L175
L181:
	;
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808)), 588, 4)))
	if base.Ui32(v812) < base.Ui32(v804) {
		goto L183
	} else {
		goto L184
	}
L182:
	;
	goto L180
L183:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808)), 588, 4))) = v812 + int32(1)
	goto L185
L184:
	;
	goto L185
L185:
	;
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808)), 16, 4)))
	if v817 != 0 {
		v808 = v817
		goto L181
	} else {
		goto L186
	}
L186:
	;
	goto L182
L187:
	;
	v830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 8, 4)))
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 324, 4)))
	v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 132, 4)))
	v833 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 76, 1))) = uint8(v833)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 48, 4))) = v831
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 52, 4))) = v831
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 488, 1))) = uint8(v833)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 484, 4))) = v761 + int32(10272)
	v843 = v762 + int32(2704)
	goto L190
L188:
	;
	if v912 != 0 {
		goto L724
	} else {
		goto L725
	}
L189:
	;
	v2846 = int32(0)
	goto L188
L190:
	;
	v844 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 1872, 1))))
	if v844&int32(1) != 0 {
		goto L193
	} else {
		goto L194
	}
L192:
	;
	v2831 = int32(m.ExcTag)
	v2832 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	F__ZN15Opt_trace_startD2Ev(m, v26+int32(484))
	mBase = m.M
	v2838 = m.ExcPending
	if v2838 != 0 {
		v3115 = v26
		v3123 = v30
		goto L37
	} else {
		goto L723
	}
L193:
	;
	v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 4, 4)))
	v850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 64, 4)))
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 68, 4)))
	v852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 2484, 4)))
	F__ZN15Opt_trace_start14init_traceableEP3THDP10TABLE_LIST16enum_sql_commandP4ListI12set_var_baseEPKcmPK15charset_info_st(m, v26+int32(484), v761, v830, v849, v843, v850, v851, v852)
	mBase = m.M
	v854 = m.ExcPending
	if v854 != 0 {
		goto L192
	} else {
		goto L196
	}
L194:
	;
	goto L195
L195:
	;
	goto L197
L196:
	;
	goto L195
L197:
	;
	v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 10300, 4)))
	if v855 != 0 {
		goto L204
	} else {
		goto L205
	}
L199:
	;
	v2799 = int32(m.ExcTag)
	v2800 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v2805 = F__ZN18Json_writer_objectD2Ev(m, v26+int32(468))
	mBase = m.M
	v2806 = m.ExcPending
	if v2806 != 0 {
		goto L192
	} else {
		goto L722
	}
L200:
	;
	goto L222
L201:
	;
	v896 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 464, 1))) = uint8(v896)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 452, 4))) = int32(16762568)
	v900 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 460, 4))) = v900
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 456, 4))) = v900
	if v900 == v896 {
		goto L217
	} else {
		goto L218
	}
L202:
	;
	if v880 != 0 {
		goto L213
	} else {
		goto L214
	}
L203:
	;
	v866 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 480, 1))) = uint8(v866)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 468, 4))) = int32(16257352)
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 476, 4))) = v871
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 472, 4))) = v871
	if v871 == v866 {
		v894 = v855
		v895 = v866
		goto L201
	} else {
		goto L208
	}
L204:
	;
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 36, 4)))
	if v856 == int32(0) {
		goto L203
	} else {
		goto L207
	}
L205:
	;
	goto L206
L206:
	;
	v859 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 480, 1))) = uint8(v859)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 472, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 468, 4))) = int32(16257352)
	v880 = v855
	v882 = v859
	goto L202
L207:
	;
	goto L206
L208:
	;
	goto L209
L209:
	;
	F__ZN11Json_writer12start_objectEv(m, v871)
	mBase = m.M
	v877 = m.ExcPending
	if v877 != 0 {
		goto L211
	} else {
		goto L212
	}
L210:
	;
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 10300, 4)))
	v880 = v878
	v882 = v871
	goto L202
L211:
	;
	goto L192
L212:
	;
	goto L210
L213:
	;
	v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 36, 4)))
	if v883 == int32(0) {
		v894 = v880
		v895 = v882
		goto L201
	} else {
		goto L216
	}
L214:
	;
	goto L215
L215:
	;
	v886 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 464, 1))) = uint8(v886)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 456, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 452, 4))) = int32(16762568)
	v912 = v886
	v913 = v882
	goto L200
L216:
	;
	goto L215
L217:
	;
	v912 = int32(0)
	v913 = v895
	goto L200
L218:
	;
	goto L219
L219:
	;
	v907 = F__ZN11Json_writer10add_memberEPKc(m, v900, int32(8469046))
	mBase = m.M
	v908 = m.ExcPending
	if v908 != 0 {
		goto L199
	} else {
		goto L220
	}
L220:
	;
	F__ZN11Json_writer11start_arrayEv(m, v900)
	mBase = m.M
	v910 = m.ExcPending
	if v910 != 0 {
		goto L199
	} else {
		goto L221
	}
L221:
	;
	v912 = v900
	v913 = v895
	goto L200
L222:
	;
	if v830 == int32(0) {
		goto L225
	} else {
		goto L226
	}
L224:
	;
	v2767 = int32(m.ExcTag)
	v2768 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v2773 = F__ZN17Json_writer_arrayD2Ev(m, v26+int32(452))
	mBase = m.M
	v2774 = m.ExcPending
	if v2774 != 0 {
		goto L199
	} else {
		goto L721
	}
L225:
	;
	v926 = v763 << (uint(int32(2)) % 32)
	v927 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v926)), 27473744, 4)))
	if v927&int32(2048) != 0 {
		goto L230
	} else {
		goto L231
	}
L226:
	;
	v916 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 10192, 8)))
	v917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 16248, 4)))
	v918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v917)), 688, 4)))
	v919 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v918)), 72, 8)))
	if v916 == v919 {
		goto L225
	} else {
		goto L227
	}
L227:
	;
	F__ZN12Warning_info5clearEy(m, v918, v916)
	mBase = m.M
	v922 = m.ExcPending
	if v922 != 0 {
		goto L224
	} else {
		goto L228
	}
L228:
	;
	goto L225
L229:
	;
	switch v763 {
	case 0, 11, 12, 13, 14, 15, 16, 22, 25, 26, 28, 29, 66, 94, 95, 124, 156, 157:
		goto L266
	case 1, 147:
		goto L247
	default:
		goto L237
	case 4, 7, 71, 72:
		goto L267
	case 5, 40:
		goto L269
	case 6, 41:
		goto L258
	case 24:
		goto L248
	case 27:
		goto L249
	case 30:
		goto L268
	case 31:
		goto L257
	case 39, 45, 46, 47, 48, 51:
		goto L262
	case 69:
		goto L259
	case 74:
		goto L255
	case 80:
		goto L261
	case 85:
		goto L263
	case 88:
		goto L256
	case 92:
		goto L250
	case 93:
		goto L251
	case 96, 97, 98, 146:
		goto L264
	case 99:
		goto L254
	case 108:
		goto L260
	case 154:
		goto L252
	case 155:
		goto L253
	}
L230:
	;
	F__Z18mysql_ha_rm_tablesP3THDP10TABLE_LIST(m, v761, v830)
	mBase = m.M
	v931 = m.ExcPending
	if v931 != 0 {
		goto L224
	} else {
		goto L233
	}
L231:
	;
	v935 = v927
	goto L232
L232:
	;
	if v935&int32(1024) == int32(0) {
		goto L229
	} else {
		goto L234
	}
L233:
	;
	v934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v926+int32(27473744))), 0, 4)))
	v935 = v934
	goto L232
L234:
	;
	v940 = F__ZN3THD21open_temporary_tablesEP10TABLE_LIST(m, v761, v830)
	mBase = m.M
	v941 = m.ExcPending
	if v941 != 0 {
		goto L224
	} else {
		goto L235
	}
L235:
	;
	if v940 == int32(0) {
		goto L229
	} else {
		goto L236
	}
L236:
	;
	v2846 = int32(1)
	goto L188
L237:
	;
	v2674 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 1))))
	if v2674&int32(2) != 0 {
		v2846 = int32(0)
		goto L188
	} else {
		goto L698
	}
L238:
	;
	v2611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2610)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 424, 4))) = v2611
	v2613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2610)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 416, 4))) = v2613
	v2615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2610)), 4, 4)))
	if v2611 != 0 {
		goto L683
	} else {
		goto L684
	}
L239:
	;
	v2610 = v2582 + int32(360)
	goto L238
L240:
	;
	v2610 = v997 + int32(1568)
	goto L238
L241:
	;
	v2603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2583)), 1432, 4)))
	if v2603 == int32(0) {
		goto L239
	} else {
		goto L682
	}
L242:
	;
	v2602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2584)), 152, 4)))
	if v2602 != 0 {
		goto L240
	} else {
		goto L681
	}
L243:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 2392, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(32)
	F_my_error(m, int32(1037), int32(4096), v26)
	mBase = m.M
	v2600 = m.ExcPending
	if v2600 != 0 {
		goto L224
	} else {
		goto L680
	}
L244:
	;
	v2558 = F__Z30open_normal_and_derived_tablesP3THDP10TABLE_LISTjj(m, v996, v830, int32(512), int32(3))
	mBase = m.M
	v2559 = m.ExcPending
	if v2559 != 0 {
		goto L224
	} else {
		goto L669
	}
L245:
	;
	if v1016 == int32(0) {
		goto L243
	} else {
		goto L668
	}
L246:
	;
	if v2523 == int32(0) {
		goto L237
	} else {
		goto L667
	}
L247:
	;
	v2375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v2376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2375)), 132, 4)))
	v2377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2375)), 4392, 4)))
	v2378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2377)), 4, 4)))
	v2379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v2380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2375)), 8, 4)))
	v2381 = F__Z21create_table_precheckP3THDP10TABLE_LISTS2_(m, v2379, v2380)
	mBase = m.M
	v2382 = m.ExcPending
	if v2382 != 0 {
		goto L224
	} else {
		goto L624
	}
L248:
	;
	v2277 = m.G0
	v2279 = v2277 - int32(2096)
	m.G0 = v2279
	v2281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2279)), 2084, 4))) = int32(18584248)
	v2284 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2279)), 2092, 4))) = v2284
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2279)), 2088, 4))) = v2279 + int32(2084)
	v2290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2279)), 8, 4))) = v2290
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2279)), 24, 4))) = v2284
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2279)), 16, 8))) = int64(8796093024256)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2279)), 28, 2))) = uint16(v2284)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2279)), 12, 4))) = v2279 + int32(32)
	goto L593
L249:
	;
	v2229 = int32(0)
	v2230 = m.G0
	v2232 = v2230 - int32(16)
	m.G0 = v2232
	v2234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2232)), 4, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2232)), 12, 4))) = v2229
	v2240 = v2232 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2232)), 8, 4))) = v2240
	F__Z32mysqld_show_create_db_get_fieldsP3THDP4ListI4ItemE(m, v2234, v2240)
	mBase = m.M
	v2245 = m.ExcPending
	if v2245 != 0 {
		goto L224
	} else {
		goto L580
	}
L250:
	;
	v2224 = F__ZL30mysql_test_show_create_routineP18Prepared_statementPK10Sp_handler(m, l0, int32(18559228))
	mBase = m.M
	v2225 = m.ExcPending
	if v2225 != 0 {
		goto L224
	} else {
		goto L578
	}
L251:
	;
	v2218 = F__ZL30mysql_test_show_create_routineP18Prepared_statementPK10Sp_handler(m, l0, int32(18559232))
	mBase = m.M
	v2219 = m.ExcPending
	if v2219 != 0 {
		goto L224
	} else {
		goto L576
	}
L252:
	;
	v2212 = F__ZL30mysql_test_show_create_routineP18Prepared_statementPK10Sp_handler(m, l0, int32(18559236))
	mBase = m.M
	v2213 = m.ExcPending
	if v2213 != 0 {
		goto L224
	} else {
		goto L574
	}
L253:
	;
	v2206 = F__ZL30mysql_test_show_create_routineP18Prepared_statementPK10Sp_handler(m, l0, int32(18559240))
	mBase = m.M
	v2207 = m.ExcPending
	if v2207 != 0 {
		goto L224
	} else {
		goto L572
	}
L254:
	;
	v2068 = m.G0
	v2070 = v2068 - int32(16)
	m.G0 = v2070
	v2072 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v2073 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v2080 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2073)), 8, 4)))
	if v2080 == int32(0) {
		goto L540
	} else {
		goto L541
	}
L255:
	;
	v2040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v2041 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 2652, 4)))
	v2042 = m.G0
	v2044 = v2042 - int32(16)
	m.G0 = v2044
	v2049 = F__Z30open_normal_and_derived_tablesP3THDP10TABLE_LISTjj(m, v2040, v830, int32(512), int32(3))
	mBase = m.M
	v2050 = m.ExcPending
	if v2050 != 0 {
		goto L224
	} else {
		goto L534
	}
L256:
	;
	v1947 = int32(1)
	v1948 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v1951 = F__Z30open_normal_and_derived_tablesP3THDP10TABLE_LISTjj(m, v1948, v830, int32(512), int32(3))
	mBase = m.M
	v1952 = m.ExcPending
	if v1952 != 0 {
		goto L224
	} else {
		goto L521
	}
L257:
	;
	v1880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v1883 = F__Z30open_normal_and_derived_tablesP3THDP10TABLE_LISTjj(m, v1880, v830, int32(512), int32(3))
	mBase = m.M
	v1884 = m.ExcPending
	if v1884 != 0 {
		goto L224
	} else {
		goto L513
	}
L258:
	;
	v1815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v1816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 148, 4)))
	if v1816 != 0 {
		goto L499
	} else {
		goto L500
	}
L259:
	;
	v1724 = int32(0)
	v1725 = m.G0
	v1726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v1727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v1728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 132, 4)))
	v1729 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1728)), 76, 1))) = uint8(v1729)
	v1732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 4088, 4)))
	v1733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 2404, 4)))
	v1734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 2652, 4)))
	v1735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 4092, 4)))
	v1736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 132, 4)))
	v1737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1736)), 104, 4)))
	v1741 = F__ZL21mysql_ha_find_handlerP3THDPK25st_mysql_const_lex_string(m, v1726, v830+int32(44))
	mBase = m.M
	v1742 = m.ExcPending
	if v1742 != 0 {
		goto L224
	} else {
		goto L471
	}
L260:
	;
	v1675 = int32(0)
	v1676 = m.G0
	v1678 = v1676 - int32(16)
	m.G0 = v1678
	v1680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1678)), 4, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1678)), 12, 4))) = v1675
	v1686 = v1678 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1678)), 8, 4))) = v1686
	F__Z21xa_recover_get_fieldsP3THDP4ListI4ItemEPPFcPvS5_E(m, v1680, v1686, v1675)
	mBase = m.M
	v1692 = m.ExcPending
	if v1692 != 0 {
		goto L224
	} else {
		goto L457
	}
L261:
	;
	v1119 = int32(0)
	v1120 = m.G0
	v1122 = v1120 - int32(16)
	m.G0 = v1122
	v1124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v1125 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1122)), 4, 4))) = v1125
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1122)), 12, 4))) = v1119
	v1130 = v1122 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1122)), 8, 4))) = v1130
	v1132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v1133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1132)), 2372, 4)))
	v1136 = m.G0
	v1138 = v1136 - int32(7920)
	m.G0 = v1138
	v1140 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 3224, 8))) = v1140
	v1142, v1142__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1138, int32(3208), v1142, v1142__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 3392, 4))) = v1119
	base.Simd_p_v128_store(m, v1138, int32(2724), v1142, v1142__h)
	base.Simd_p_v128_store(m, v1138, int32(2740), v1142, v1142__h)
	base.Simd_p_v128_store(m, v1138, int32(3084), v1142, v1142__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 3404, 4))) = v1119
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 3384, 4))) = v1125
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 3972, 8))) = v1140
	v1162 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 3964, 8))) = v1162
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 3956, 8))) = v1162
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 3924, 8))) = v1140
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 3916, 8))) = v1162
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 3908, 8))) = v1162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 3476, 4))) = v1119
	v1174 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 3460, 4))) = v1174
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 3396, 4))) = v1125
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 3388, 4))) = v1138 + int32(3384)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 3400, 4))) = v1138 + int32(3396)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 4528, 8))) = v1140
	base.Simd_p_v128_store(m, v1138, int32(4512), v1142, v1142__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 4696, 4))) = v1119
	base.Simd_p_v128_store(m, v1138, int32(4028), v1142, v1142__h)
	base.Simd_p_v128_store(m, v1138, int32(4044), v1142, v1142__h)
	base.Simd_p_v128_store(m, v1138, int32(4388), v1142, v1142__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 4688, 4))) = v1125
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 4692, 4))) = v1138 + int32(4688)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 4708, 4))) = v1119
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 5276, 8))) = v1140
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 5268, 8))) = v1162
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 5260, 8))) = v1162
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 5228, 8))) = v1140
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 5220, 8))) = v1162
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 5212, 8))) = v1162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 4780, 4))) = v1119
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 4764, 4))) = v1174
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 4704, 4))) = v1138 + int32(4700)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 4700, 4))) = v1125
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 5832, 8))) = v1140
	base.Simd_p_v128_store(m, v1138, int32(5816), v1142, v1142__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 6000, 4))) = v1119
	base.Simd_p_v128_store(m, v1138, int32(5332), v1142, v1142__h)
	base.Simd_p_v128_store(m, v1138, int32(5348), v1142, v1142__h)
	base.Simd_p_v128_store(m, v1138, int32(5692), v1142, v1142__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 5992, 4))) = v1125
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 5996, 4))) = v1138 + int32(5992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 6012, 4))) = v1119
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 6580, 8))) = v1140
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 6572, 8))) = v1162
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 6564, 8))) = v1162
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 6532, 8))) = v1140
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 6524, 8))) = v1162
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 6516, 8))) = v1162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 6084, 4))) = v1119
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 6068, 4))) = v1174
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 6008, 4))) = v1138 + int32(6004)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 6004, 4))) = v1125
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 7136, 8))) = v1140
	base.Simd_p_v128_store(m, v1138, int32(7120), v1142, v1142__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 7304, 4))) = v1119
	base.Simd_p_v128_store(m, v1138, int32(6636), v1142, v1142__h)
	base.Simd_p_v128_store(m, v1138, int32(6652), v1142, v1142__h)
	base.Simd_p_v128_store(m, v1138, int32(6996), v1142, v1142__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 7296, 4))) = v1125
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 7300, 4))) = v1138 + int32(7296)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 7316, 4))) = v1119
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 7884, 8))) = v1140
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 7876, 8))) = v1162
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 7868, 8))) = v1162
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 7836, 8))) = v1140
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 7828, 8))) = v1162
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 7820, 8))) = v1162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 7388, 4))) = v1119
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 7372, 4))) = v1174
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 7312, 4))) = v1138 + int32(7308)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 7308, 4))) = v1125
	v1316 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1124)), 1880, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1124)), 1880, 8))) = v1316 & int64(-2147483649)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 2548, 4))) = v1125
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 2556, 4))) = v1119
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 2552, 4))) = v1138 + int32(2548)
	goto L318
L262:
	;
	v1085 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 416, 4))) = int32(18584248)
	v1088 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 424, 4))) = v1088
	v1092 = v26 + int32(416)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 420, 4))) = v1092
	F__Z32fill_check_table_metadata_fieldsP3THDP4ListI4ItemE(m, v1085, v1092)
	mBase = m.M
	v1097 = m.ExcPending
	if v1097 != 0 {
		goto L224
	} else {
		goto L308
	}
L263:
	;
	v1037 = int32(0)
	v1038 = m.G0
	v1040 = v1038 - int32(16)
	m.G0 = v1040
	v1042 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 4, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 12, 4))) = v1037
	v1048 = v1040 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 8, 4))) = v1048
	F__Z35fill_checksum_table_metadata_fieldsP3THDP4ListI4ItemE(m, v1042, v1048)
	mBase = m.M
	v1053 = m.ExcPending
	if v1053 != 0 {
		goto L224
	} else {
		goto L296
	}
L264:
	;
	v1030 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 2516, 4)))
	v1031 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 0, 4)))
	v1032 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1031)), 1180, 4)))
	F_my_message(m, int32(1295), v1032, int32(0))
	mBase = m.M
	v1035 = m.ExcPending
	if v1035 != 0 {
		goto L224
	} else {
		goto L295
	}
L265:
	;
	v1024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 4072, 4)))
	v1025 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1024)), 0, 4)))
	v1026 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 24, 4)))
	m.T0[v1026].(func(*base.Module, int32, int32))(m, v1024, v761)
	mBase = m.M
	v1028 = m.ExcPending
	if v1028 != 0 {
		goto L224
	} else {
		goto L294
	}
L266:
	;
	v996 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v997 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v998 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 132, 4)))
	v999 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 76, 1))) = uint8(v999)
	v1001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 2388, 4)))
	goto L279
L267:
	;
	v988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 4072, 4)))
	v989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 0, 4)))
	v990 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v989)), 4, 4)))
	v991 = m.T0[v990].(func(*base.Module, int32, int32) int32)(m, v988, v761)
	mBase = m.M
	v992 = m.ExcPending
	if v992 != 0 {
		goto L224
	} else {
		goto L277
	}
L268:
	;
	v971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v980 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 4080, 4)))
	v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 4058, 4)))
	v986 = F__ZL24mysql_test_insert_commonP18Prepared_statementP10TABLE_LISTR4ListI4ItemERS3_IS5_ES6_S6_15enum_duplicatesb(m, v971, v830, v762+int32(2656), v762+int32(2692), v762+int32(2680), v762+int32(2668), v980, int32(base.Ui32(v981&int32(4096))>>(uint(int32(12))%32)))
	mBase = m.M
	v987 = m.ExcPending
	if v987 != 0 {
		goto L224
	} else {
		goto L276
	}
L269:
	;
	v945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 4058, 4)))
	v946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 4080, 4)))
	v947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 556, 4)))
	if v947 != int32(9) {
		goto L270
	} else {
		goto L271
	}
L270:
	;
	v950 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v951 = F__ZN3THD21open_temporary_tablesEP10TABLE_LIST(m, v950, v830)
	mBase = m.M
	v952 = m.ExcPending
	if v952 != 0 {
		goto L224
	} else {
		goto L273
	}
L271:
	;
	goto L272
L272:
	;
	v956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v969 = F__ZL24mysql_test_insert_commonP18Prepared_statementP10TABLE_LISTR4ListI4ItemERS3_IS5_ES6_S6_15enum_duplicatesb(m, v956, v830, v762+int32(2656), v762+int32(2692), v762+int32(2680), v762+int32(2668), v946, base.B2i32(v945&int32(4096) != int32(0)))
	mBase = m.M
	v970 = m.ExcPending
	if v970 != 0 {
		goto L224
	} else {
		goto L275
	}
L273:
	;
	if v951 != 0 {
		v2523 = int32(1)
		goto L246
	} else {
		goto L274
	}
L274:
	;
	goto L272
L275:
	;
	v2523 = v969
	goto L246
L276:
	;
	v2523 = v986
	goto L246
L277:
	;
	if v991 == int32(0) {
		goto L265
	} else {
		goto L278
	}
L278:
	;
	v2846 = int32(1)
	goto L188
L279:
	;
	if v830 != 0 {
		goto L281
	} else {
		goto L282
	}
L281:
	;
	v1013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 2392, 4)))
	if v1013 != 0 {
		goto L244
	} else {
		goto L288
	}
L282:
	;
	v1005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16823388, 0, 4)))
	goto L285
L283:
	;
	goto L281
L285:
	;
	goto L286
L286:
	;
	goto L283
L288:
	;
	goto L289
L289:
	;
	v1014 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v1016 = F_alloc_root(m, v1014, int32(32))
	mBase = m.M
	v1017 = m.ExcPending
	if v1017 != 0 {
		goto L291
	} else {
		goto L292
	}
L291:
	;
	m.ExcPending = 0
	m.G0 = v26
	F__ZSt9terminatev(m)
	mBase = m.M
	v1023 = m.ExcPending
	if v1023 != 0 {
		goto L224
	} else {
		goto L293
	}
L292:
	;
	goto L245
L293:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L294:
	;
	goto L237
L295:
	;
	v2846 = int32(1)
	goto L188
L296:
	;
	v1054 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 1))))
	if v1054&int32(2) != 0 {
		v1078 = v1037
		goto L297
	} else {
		goto L298
	}
L297:
	;
	m.G0 = v1040 + int32(16)
	if v1078 != int32(2) {
		v2523 = v1078
		goto L246
	} else {
		goto L307
	}
L298:
	;
	v1057 = int32(1)
	v1058 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 12, 4)))
	v1059 = F__ZL14send_prep_stmtP18Prepared_statementj(m, l0, v1058)
	mBase = m.M
	v1060 = m.ExcPending
	if v1060 != 0 {
		goto L224
	} else {
		goto L299
	}
L299:
	;
	if v1059 != 0 {
		v1078 = v1057
		goto L297
	} else {
		goto L300
	}
L300:
	;
	v1061 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1042)), 1212, 4)))
	v1065 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061)), 0, 4)))
	v1066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1065)), 36, 4)))
	v1067 = m.T0[v1066].(func(*base.Module, int32, int32, int32) int32)(m, v1061, v1040+int32(4), int32(2))
	mBase = m.M
	v1068 = m.ExcPending
	if v1068 != 0 {
		goto L224
	} else {
		goto L301
	}
L301:
	;
	if v1067 != 0 {
		v1078 = v1057
		goto L297
	} else {
		goto L302
	}
L302:
	;
	v1071 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1042)), 1212, 4)))
	v1072 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1071)), 0, 4)))
	v1073 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1072)), 48, 4)))
	v1074 = m.T0[v1073].(func(*base.Module, int32) int32)(m, v1071)
	mBase = m.M
	v1075 = m.ExcPending
	if v1075 != 0 {
		goto L224
	} else {
		goto L303
	}
L303:
	;
	if v1074 != 0 {
		goto L304
	} else {
		goto L305
	}
L304:
	;
	v1076 = int32(1)
	goto L306
L305:
	;
	v1076 = int32(2)
	goto L306
L306:
	;
	v1078 = v1076
	goto L297
L307:
	;
	v2846 = int32(0)
	goto L188
L308:
	;
	v1098 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 1))))
	if v1098&int32(2) != 0 {
		v2523 = v1088
		goto L246
	} else {
		goto L309
	}
L309:
	;
	v1101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 424, 4)))
	v1102 = F__ZL14send_prep_stmtP18Prepared_statementj(m, l0, v1101)
	mBase = m.M
	v1103 = m.ExcPending
	if v1103 != 0 {
		goto L224
	} else {
		goto L310
	}
L310:
	;
	v1104 = int32(1)
	if v1102 != 0 {
		v2523 = v1104
		goto L246
	} else {
		goto L311
	}
L311:
	;
	v1105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1085)), 1212, 4)))
	v1109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1105)), 0, 4)))
	v1110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1109)), 36, 4)))
	v1111 = m.T0[v1110].(func(*base.Module, int32, int32, int32) int32)(m, v1105, v26+int32(416), int32(2))
	mBase = m.M
	v1112 = m.ExcPending
	if v1112 != 0 {
		goto L224
	} else {
		goto L312
	}
L312:
	;
	if v1111 != 0 {
		v2523 = v1104
		goto L246
	} else {
		goto L313
	}
L313:
	;
	v1113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1085)), 1212, 4)))
	v1114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1113)), 0, 4)))
	v1115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 48, 4)))
	v1116 = m.T0[v1115].(func(*base.Module, int32) int32)(m, v1113)
	mBase = m.M
	v1117 = m.ExcPending
	if v1117 != 0 {
		goto L224
	} else {
		goto L314
	}
L314:
	;
	if v1116 != 0 {
		v2523 = v1104
		goto L246
	} else {
		goto L315
	}
L315:
	;
	v2846 = int32(0)
	goto L188
L316:
	;
	goto L432
L317:
	;
	v1581 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 48, 1))))
	if v1581 == int32(1) {
		goto L410
	} else {
		goto L411
	}
L318:
	;
	F__ZL34initialize_tables_for_help_commandP3THDP10TABLE_LIST(m, v1138+int32(2704))
	mBase = m.M
	v1330 = m.ExcPending
	if v1330 != 0 {
		goto L320
	} else {
		goto L321
	}
L319:
	;
	v1580 = int32(0)
	goto L317
L320:
	;
	v1569 = int32(m.ExcTag)
	v1570 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1138
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1124)), 1880, 8))) = v1316
	{
		m.ExcTag = uint32(v1569)
		m.ExcVals[0] = uint64(v1570)
		m.ExcPending = 1
	}
	goto L224
L321:
	;
	v1333 = F__ZN15start_new_transC2EP3THD(m, v1138+int32(104), v1124)
	mBase = m.M
	v1334 = m.ExcPending
	if v1334 != 0 {
		goto L320
	} else {
		goto L322
	}
L322:
	;
	goto L323
L323:
	;
	v1337 = F__Z27open_system_tables_for_readP3THDP10TABLE_LIST(m, v1124, v1138+int32(2704))
	mBase = m.M
	v1338 = m.ExcPending
	if v1338 != 0 {
		goto L325
	} else {
		goto L326
	}
L324:
	;
	goto L319
L325:
	;
	v1556 = int32(m.ExcTag)
	v1557 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1138
	F__ZN15start_new_transD2Ev(m, v1333)
	mBase = m.M
	v1561 = m.ExcPending
	if v1561 != 0 {
		goto L320
	} else {
		goto L409
	}
L326:
	;
	if v1337 != 0 {
		goto L327
	} else {
		goto L328
	}
L327:
	;
	v1621 = int32(1)
	goto L316
L328:
	;
	goto L329
L329:
	;
	v1340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1124)), 48, 4)))
	v1341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1340)), 132, 4)))
	v1346 = F__ZL27init_items_for_help_commandILm4ELm12EEbP3THDP13st_select_lexRAT__10TABLE_LISTRAT0__13st_find_field(m, v1124, v1341, v1138+int32(2704), v1138+int32(2560))
	mBase = m.M
	v1347 = m.ExcPending
	if v1347 != 0 {
		goto L325
	} else {
		goto L330
	}
L330:
	;
	if v1346 != 0 {
		goto L331
	} else {
		goto L332
	}
L331:
	;
	v1348 = F__ZN3THD41commit_whole_transaction_and_close_tablesEv(m, v1124)
	mBase = m.M
	v1349 = m.ExcPending
	if v1349 != 0 {
		goto L325
	} else {
		goto L334
	}
L332:
	;
	goto L333
L333:
	;
	v1352 = F_strlen(m, v1133)
	mBase = m.M
	v1353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 2852, 4)))
	v1354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 2580, 4)))
	v1357 = F__Z23prepare_select_for_nameP3THDPKcmP5TABLEP5FieldPi(m, v1124, v1133, v1352, v1353, v1354, v1138+int32(100))
	mBase = m.M
	v1358 = m.ExcPending
	if v1358 != 0 {
		goto L325
	} else {
		goto L336
	}
L334:
	;
	F__ZN15start_new_trans23restore_old_transactionEv(m, v1333)
	mBase = m.M
	v1351 = m.ExcPending
	if v1351 != 0 {
		goto L325
	} else {
		goto L335
	}
L335:
	;
	v1621 = int32(0)
	goto L316
L336:
	;
	if v1357 == int32(0) {
		goto L337
	} else {
		goto L338
	}
L337:
	;
	v1361 = F__ZN3THD41commit_whole_transaction_and_close_tablesEv(m, v1124)
	mBase = m.M
	v1362 = m.ExcPending
	if v1362 != 0 {
		goto L325
	} else {
		goto L340
	}
L338:
	;
	goto L339
L339:
	;
	v1366 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 76, 4))) = v1366
	v1368, v1368__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1138, int32(80), v1368, v1368__h)
	v1371 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 96, 2))) = uint16(v1371)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 52, 4))) = v1366
	base.Simd_p_v128_store(m, v1138, int32(56), v1368, v1368__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 72, 2))) = uint16(v1371)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 28, 4))) = v1366
	base.Simd_p_v128_store(m, v1138, int32(32), v1368, v1368__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 48, 2))) = uint16(v1371)
	goto L342
L340:
	;
	F__ZN15start_new_trans23restore_old_transactionEv(m, v1333)
	mBase = m.M
	v1365 = m.ExcPending
	if v1365 != 0 {
		goto L325
	} else {
		goto L341
	}
L341:
	;
	v1621 = int32(1)
	goto L316
L342:
	;
	v1387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 2852, 4)))
	v1398 = F__Z13search_topicsP3THDP5TABLEP13st_find_fieldP10SQL_SELECTP4ListI6StringEPS8_SB_SB_(m, v1124, v1387, v1138+int32(2560), v1357, v1138+int32(2548), v1138+int32(76), v1138+int32(52), v1138+int32(28))
	mBase = m.M
	v1399 = m.ExcPending
	if v1399 != 0 {
		goto L344
	} else {
		goto L345
	}
L343:
	;
	goto L324
L344:
	;
	v1508 = int32(m.ExcTag)
	v1509 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1138
	v1512 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 48, 1))))
	if v1512 == int32(1) {
		goto L385
	} else {
		goto L386
	}
L345:
	;
	F__ZN10SQL_SELECTD2Ev(m, v1357)
	mBase = m.M
	v1401 = m.ExcPending
	if v1401 != 0 {
		goto L344
	} else {
		goto L346
	}
L346:
	;
	v1402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1124)), 16248, 4)))
	v1403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1402)), 556, 4)))
	if v1403 == int32(5) {
		goto L347
	} else {
		goto L348
	}
L347:
	;
	v1406 = F__ZN3THD41commit_whole_transaction_and_close_tablesEv(m, v1124)
	mBase = m.M
	v1407 = m.ExcPending
	if v1407 != 0 {
		goto L344
	} else {
		goto L350
	}
L348:
	;
	goto L349
L349:
	;
	if v1398 != 0 {
		v1453 = v1398
		goto L352
	} else {
		goto L353
	}
L350:
	;
	F__ZN15start_new_trans23restore_old_transactionEv(m, v1333)
	mBase = m.M
	v1409 = m.ExcPending
	if v1409 != 0 {
		goto L344
	} else {
		goto L351
	}
L351:
	;
	v1580 = int32(1)
	goto L317
L352:
	;
	switch v1453 {
	case 0:
		goto L367
	case 1:
		goto L366
	default:
		goto L365
	}
L353:
	;
	v1411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 6764, 4)))
	v1412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 2676, 4)))
	v1415 = F__Z23prepare_select_for_nameP3THDPKcmP5TABLEP5FieldPi(m, v1124, v1133, v1352, v1411, v1412, v1138+int32(100))
	mBase = m.M
	v1416 = m.ExcPending
	if v1416 != 0 {
		goto L344
	} else {
		goto L354
	}
L354:
	;
	if v1415 == int32(0) {
		goto L355
	} else {
		goto L356
	}
L355:
	;
	v1419 = F__ZN3THD41commit_whole_transaction_and_close_tablesEv(m, v1124)
	mBase = m.M
	v1420 = m.ExcPending
	if v1420 != 0 {
		goto L344
	} else {
		goto L358
	}
L356:
	;
	goto L357
L357:
	;
	v1424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 6764, 4)))
	v1429 = F__Z14search_keywordP3THDP5TABLEP13st_find_fieldP10SQL_SELECTPi(m, v1124, v1424, v1138+int32(2560), v1415, v1138+int32(16))
	mBase = m.M
	v1430 = m.ExcPending
	if v1430 != 0 {
		goto L344
	} else {
		goto L360
	}
L358:
	;
	F__ZN15start_new_trans23restore_old_transactionEv(m, v1333)
	mBase = m.M
	v1422 = m.ExcPending
	if v1422 != 0 {
		goto L344
	} else {
		goto L359
	}
L359:
	;
	v1580 = int32(1)
	goto L317
L360:
	;
	F__ZN10SQL_SELECTD2Ev(m, v1415)
	mBase = m.M
	v1432 = m.ExcPending
	if v1432 != 0 {
		goto L344
	} else {
		goto L361
	}
L361:
	;
	if v1429 != int32(1) {
		v1453 = int32(0)
		goto L352
	} else {
		goto L362
	}
L362:
	;
	v1436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 2852, 4)))
	v1437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 5460, 4)))
	v1440 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 16, 2))))
	v1449 = F__Z22get_topics_for_keywordP3THDP5TABLES2_P13st_find_fieldsP4ListI6StringEPS6_S9_S9_(m, v1124, v1436, v1437, v1138+int32(2560), v1440, v1138+int32(2548), v1138+int32(76), v1138+int32(52), v1138+int32(28))
	mBase = m.M
	v1450 = m.ExcPending
	if v1450 != 0 {
		goto L344
	} else {
		goto L363
	}
L363:
	;
	v1453 = v1449
	goto L352
L364:
	;
	v1500 = F__ZN3THD41commit_whole_transaction_and_close_tablesEv(m, v1124)
	mBase = m.M
	v1501 = m.ExcPending
	if v1501 != 0 {
		goto L344
	} else {
		goto L383
	}
L365:
	;
	F__ZL20fill_header_2_fieldsP3THDP4ListI4ItemEb(m, v1124, v1130, int32(0))
	mBase = m.M
	v1497 = m.ExcPending
	if v1497 != 0 {
		goto L344
	} else {
		goto L382
	}
L366:
	;
	F__ZL20fill_answer_1_fieldsP3THDP4ListI4ItemE(m, v1124, v1130)
	mBase = m.M
	v1494 = m.ExcPending
	if v1494 != 0 {
		goto L344
	} else {
		goto L381
	}
L367:
	;
	v1454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 4156, 4)))
	v1455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 2652, 4)))
	v1458 = F__Z23prepare_select_for_nameP3THDPKcmP5TABLEP5FieldPi(m, v1124, v1133, v1352, v1454, v1455, v1138+int32(100))
	mBase = m.M
	v1459 = m.ExcPending
	if v1459 != 0 {
		goto L344
	} else {
		goto L368
	}
L368:
	;
	if v1458 == int32(0) {
		goto L369
	} else {
		goto L370
	}
L369:
	;
	v1462 = F__ZN3THD41commit_whole_transaction_and_close_tablesEv(m, v1124)
	mBase = m.M
	v1463 = m.ExcPending
	if v1463 != 0 {
		goto L344
	} else {
		goto L372
	}
L370:
	;
	goto L371
L371:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 16, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 24, 4))) = int32(0)
	v1472 = v1138 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 20, 4))) = v1472
	v1474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 4156, 4)))
	v1481 = F__Z17search_categoriesP3THDP5TABLEP13st_find_fieldP10SQL_SELECTP4ListI6StringEPs(m, v1124, v1474, v1138+int32(2560), v1458, v1472, v1138+int32(14))
	mBase = m.M
	v1482 = m.ExcPending
	if v1482 != 0 {
		goto L344
	} else {
		goto L374
	}
L372:
	;
	F__ZN15start_new_trans23restore_old_transactionEv(m, v1333)
	mBase = m.M
	v1465 = m.ExcPending
	if v1465 != 0 {
		goto L344
	} else {
		goto L373
	}
L373:
	;
	v1580 = int32(1)
	goto L317
L374:
	;
	F__ZN10SQL_SELECTD2Ev(m, v1458)
	mBase = m.M
	v1484 = m.ExcPending
	if v1484 != 0 {
		goto L344
	} else {
		goto L375
	}
L375:
	;
	if v1481 == int32(1) {
		goto L376
	} else {
		goto L377
	}
L376:
	;
	F__ZL20fill_header_2_fieldsP3THDP4ListI4ItemEb(m, v1124, v1130, int32(1))
	mBase = m.M
	v1489 = m.ExcPending
	if v1489 != 0 {
		goto L344
	} else {
		goto L379
	}
L377:
	;
	goto L378
L378:
	;
	F__ZL20fill_header_2_fieldsP3THDP4ListI4ItemEb(m, v1124, v1130, int32(0))
	mBase = m.M
	v1492 = m.ExcPending
	if v1492 != 0 {
		goto L344
	} else {
		goto L380
	}
L379:
	;
	goto L364
L380:
	;
	goto L364
L381:
	;
	goto L364
L382:
	;
	goto L364
L383:
	;
	F__ZN15start_new_trans23restore_old_transactionEv(m, v1333)
	mBase = m.M
	v1503 = m.ExcPending
	if v1503 != 0 {
		goto L344
	} else {
		goto L384
	}
L384:
	;
	goto L343
L385:
	;
	goto L388
L386:
	;
	goto L387
L387:
	;
	v1524 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 72, 1))))
	if v1524 == int32(1) {
		goto L393
	} else {
		goto L394
	}
L388:
	;
	v1515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 32, 4)))
	F_my_free(m, v1515)
	mBase = m.M
	v1517 = m.ExcPending
	if v1517 != 0 {
		goto L390
	} else {
		goto L391
	}
L389:
	;
	goto L387
L390:
	;
	m.ExcPending = 0
	m.G0 = v1138
	F__ZSt9terminatev(m)
	mBase = m.M
	v1523 = m.ExcPending
	if v1523 != 0 {
		goto L325
	} else {
		goto L392
	}
L391:
	;
	goto L389
L392:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L393:
	;
	goto L396
L394:
	;
	goto L395
L395:
	;
	v1536 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 96, 1))))
	if v1536 == int32(1) {
		goto L401
	} else {
		goto L402
	}
L396:
	;
	v1527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 56, 4)))
	F_my_free(m, v1527)
	mBase = m.M
	v1529 = m.ExcPending
	if v1529 != 0 {
		goto L398
	} else {
		goto L399
	}
L397:
	;
	goto L395
L398:
	;
	m.ExcPending = 0
	m.G0 = v1138
	F__ZSt9terminatev(m)
	mBase = m.M
	v1535 = m.ExcPending
	if v1535 != 0 {
		goto L325
	} else {
		goto L400
	}
L399:
	;
	goto L397
L400:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L401:
	;
	v1539 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 96, 1))) = uint8(v1539)
	goto L404
L402:
	;
	goto L403
L403:
	;
	{
		m.ExcTag = uint32(v1508)
		m.ExcVals[0] = uint64(v1509)
		m.ExcPending = 1
	}
	goto L325
L404:
	;
	v1541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 80, 4)))
	F_my_free(m, v1541)
	mBase = m.M
	v1543 = m.ExcPending
	if v1543 != 0 {
		goto L406
	} else {
		goto L407
	}
L405:
	;
	goto L403
L406:
	;
	m.ExcPending = 0
	m.G0 = v1138
	F__ZSt9terminatev(m)
	mBase = m.M
	v1549 = m.ExcPending
	if v1549 != 0 {
		goto L325
	} else {
		goto L408
	}
L407:
	;
	goto L405
L408:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L409:
	;
	{
		m.ExcTag = uint32(v1556)
		m.ExcVals[0] = uint64(v1557)
		m.ExcPending = 1
	}
	goto L320
L410:
	;
	goto L413
L411:
	;
	goto L412
L412:
	;
	v1593 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 72, 1))))
	if v1593 == int32(1) {
		goto L418
	} else {
		goto L419
	}
L413:
	;
	v1584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 32, 4)))
	F_my_free(m, v1584)
	mBase = m.M
	v1586 = m.ExcPending
	if v1586 != 0 {
		goto L415
	} else {
		goto L416
	}
L414:
	;
	goto L412
L415:
	;
	m.ExcPending = 0
	m.G0 = v1138
	F__ZSt9terminatev(m)
	mBase = m.M
	v1592 = m.ExcPending
	if v1592 != 0 {
		goto L224
	} else {
		goto L417
	}
L416:
	;
	goto L414
L417:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L418:
	;
	goto L421
L419:
	;
	goto L420
L420:
	;
	v1605 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 96, 1))))
	if v1605 != int32(1) {
		v1621 = v1580
		goto L316
	} else {
		goto L426
	}
L421:
	;
	v1596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 56, 4)))
	F_my_free(m, v1596)
	mBase = m.M
	v1598 = m.ExcPending
	if v1598 != 0 {
		goto L423
	} else {
		goto L424
	}
L422:
	;
	goto L420
L423:
	;
	m.ExcPending = 0
	m.G0 = v1138
	F__ZSt9terminatev(m)
	mBase = m.M
	v1604 = m.ExcPending
	if v1604 != 0 {
		goto L224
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
	v1608 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 96, 1))) = uint8(v1608)
	goto L427
L427:
	;
	v1610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 80, 4)))
	F_my_free(m, v1610)
	mBase = m.M
	v1612 = m.ExcPending
	if v1612 != 0 {
		goto L429
	} else {
		goto L430
	}
L428:
	;
	v1621 = v1580
	goto L316
L429:
	;
	m.ExcPending = 0
	m.G0 = v1138
	F__ZSt9terminatev(m)
	mBase = m.M
	v1618 = m.ExcPending
	if v1618 != 0 {
		goto L224
	} else {
		goto L431
	}
L430:
	;
	goto L428
L431:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L432:
	;
	v1624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 2420, 4)))
	if v1624 != 0 {
		goto L435
	} else {
		goto L436
	}
L433:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1124)), 1880, 8))) = v1316
	m.G0 = v1138 + int32(7920)
	if v1621 != 0 {
		goto L442
	} else {
		goto L443
	}
L434:
	;
	m.ExcPending = 0
	m.G0 = v1138
	F__ZSt9terminatev(m)
	mBase = m.M
	v1637 = m.ExcPending
	if v1637 != 0 {
		goto L224
	} else {
		goto L440
	}
L435:
	;
	F__ZN15start_new_trans23restore_old_transactionEv(m, v1333)
	mBase = m.M
	v1626 = m.ExcPending
	if v1626 != 0 {
		goto L434
	} else {
		goto L438
	}
L436:
	;
	goto L437
L437:
	;
	F_free_root(m, v1333+int32(2324), int32(0))
	mBase = m.M
	v1631 = m.ExcPending
	if v1631 != 0 {
		goto L434
	} else {
		goto L439
	}
L438:
	;
	goto L437
L439:
	;
	goto L433
L440:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L441:
	;
	m.G0 = v1122 + int32(16)
	if v1668 != int32(2) {
		v2523 = v1668
		goto L246
	} else {
		goto L456
	}
L442:
	;
	v1668 = int32(1)
	goto L441
L443:
	;
	goto L444
L444:
	;
	v1643 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 1))))
	if v1643&int32(2) != 0 {
		v1668 = v1119
		goto L441
	} else {
		goto L445
	}
L445:
	;
	v1646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1122)), 12, 4)))
	v1647 = F__ZL14send_prep_stmtP18Prepared_statementj(m, l0, v1646)
	mBase = m.M
	v1648 = m.ExcPending
	if v1648 != 0 {
		goto L224
	} else {
		goto L446
	}
L446:
	;
	if v1647 != 0 {
		goto L447
	} else {
		goto L448
	}
L447:
	;
	v1668 = int32(1)
	goto L441
L448:
	;
	goto L449
L449:
	;
	v1651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1124)), 1212, 4)))
	v1655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1651)), 0, 4)))
	v1656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1655)), 36, 4)))
	v1657 = m.T0[v1656].(func(*base.Module, int32, int32, int32) int32)(m, v1651, v1122+int32(4), int32(2))
	mBase = m.M
	v1658 = m.ExcPending
	if v1658 != 0 {
		goto L224
	} else {
		goto L450
	}
L450:
	;
	if v1657 != 0 {
		v1668 = int32(1)
		goto L441
	} else {
		goto L451
	}
L451:
	;
	v1661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1124)), 1212, 4)))
	v1662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1661)), 0, 4)))
	v1663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1662)), 48, 4)))
	v1664 = m.T0[v1663].(func(*base.Module, int32) int32)(m, v1661)
	mBase = m.M
	v1665 = m.ExcPending
	if v1665 != 0 {
		goto L224
	} else {
		goto L452
	}
L452:
	;
	if v1664 != 0 {
		goto L453
	} else {
		goto L454
	}
L453:
	;
	v1666 = int32(1)
	goto L455
L454:
	;
	v1666 = int32(2)
	goto L455
L455:
	;
	v1668 = v1666
	goto L441
L456:
	;
	v2846 = int32(0)
	goto L188
L457:
	;
	v1693 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 1))))
	if v1693&int32(2) != 0 {
		v1717 = v1675
		goto L458
	} else {
		goto L459
	}
L458:
	;
	m.G0 = v1678 + int32(16)
	if v1717 != int32(2) {
		v2523 = v1717
		goto L246
	} else {
		goto L468
	}
L459:
	;
	v1696 = int32(1)
	v1697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1678)), 12, 4)))
	v1698 = F__ZL14send_prep_stmtP18Prepared_statementj(m, l0, v1697)
	mBase = m.M
	v1699 = m.ExcPending
	if v1699 != 0 {
		goto L224
	} else {
		goto L460
	}
L460:
	;
	if v1698 != 0 {
		v1717 = v1696
		goto L458
	} else {
		goto L461
	}
L461:
	;
	v1700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1680)), 1212, 4)))
	v1704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1700)), 0, 4)))
	v1705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1704)), 36, 4)))
	v1706 = m.T0[v1705].(func(*base.Module, int32, int32, int32) int32)(m, v1700, v1678+int32(4), int32(2))
	mBase = m.M
	v1707 = m.ExcPending
	if v1707 != 0 {
		goto L224
	} else {
		goto L462
	}
L462:
	;
	if v1706 != 0 {
		v1717 = v1696
		goto L458
	} else {
		goto L463
	}
L463:
	;
	v1710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1680)), 1212, 4)))
	v1711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1710)), 0, 4)))
	v1712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1711)), 48, 4)))
	v1713 = m.T0[v1712].(func(*base.Module, int32) int32)(m, v1710)
	mBase = m.M
	v1714 = m.ExcPending
	if v1714 != 0 {
		goto L224
	} else {
		goto L464
	}
L464:
	;
	if v1713 != 0 {
		goto L465
	} else {
		goto L466
	}
L465:
	;
	v1715 = int32(1)
	goto L467
L466:
	;
	v1715 = int32(2)
	goto L467
L467:
	;
	v1717 = v1715
	goto L458
L468:
	;
	v2846 = int32(0)
	goto L188
L469:
	;
	v2846 = base.B2i32(v1812 == int32(1))
	goto L188
L470:
	;
	if v1754 == int32(0) {
		v1812 = v1729
		goto L469
	} else {
		goto L477
	}
L471:
	;
	if v1741 == int32(0) {
		v1754 = v1724
		goto L470
	} else {
		goto L472
	}
L472:
	;
	v1745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1741)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 148, 4))) = v1745
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1745)), 144, 4))) = v830
	v1750 = F__ZL25mysql_ha_fix_cond_and_keyP11SQL_HANDLER18enum_ha_read_modesPKcP4ListI4ItemE16ha_rkey_functionPS5_b(m, v1741, v1732, v1733, v1734, v1735, v1737, int32(1))
	mBase = m.M
	v1751 = m.ExcPending
	if v1751 != 0 {
		goto L224
	} else {
		goto L473
	}
L473:
	;
	if v1750 != 0 {
		goto L474
	} else {
		goto L475
	}
L474:
	;
	v1752 = int32(0)
	goto L476
L475:
	;
	v1752 = v1741
	goto L476
L476:
	;
	v1754 = v1752
	goto L470
L477:
	;
	v1757 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 1))))
	if v1757&int32(2) != 0 {
		v1809 = v1724
		goto L478
	} else {
		goto L479
	}
L478:
	;
	v1812 = v1809
	goto L469
L479:
	;
	v1760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 2392, 4)))
	if v1760 == int32(0) {
		goto L480
	} else {
		goto L481
	}
L480:
	;
	goto L483
L481:
	;
	goto L482
L482:
	;
	v1788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1754)), 12, 4)))
	v1789 = F__ZL14send_prep_stmtP18Prepared_statementj(m, l0, v1788)
	mBase = m.M
	v1790 = m.ExcPending
	if v1790 != 0 {
		goto L224
	} else {
		goto L491
	}
L483:
	;
	v1763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v1765 = F_alloc_root(m, v1763, int32(32))
	mBase = m.M
	v1766 = m.ExcPending
	if v1766 != 0 {
		goto L485
	} else {
		goto L486
	}
L484:
	;
	if v1765 == int32(0) {
		goto L488
	} else {
		goto L489
	}
L485:
	;
	m.ExcPending = 0
	m.G0 = v1725
	F__ZSt9terminatev(m)
	mBase = m.M
	v1772 = m.ExcPending
	if v1772 != 0 {
		goto L224
	} else {
		goto L487
	}
L486:
	;
	goto L484
L487:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L488:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 2392, 4))) = int32(0)
	v1812 = int32(1)
	goto L469
L489:
	;
	goto L490
L490:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1765)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1765)), 4, 4))) = v1726
	v1781 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1765)), 24, 1))) = uint8(v1781)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1765)), 0, 4))) = int32(16780312)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 2392, 4))) = v1765
	goto L482
L491:
	;
	if v1789 != 0 {
		v1812 = int32(1)
		goto L469
	} else {
		goto L492
	}
L492:
	;
	v1792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 2392, 4)))
	v1796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1792)), 0, 4)))
	v1797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1796)), 28, 4)))
	v1798 = m.T0[v1797].(func(*base.Module, int32, int32, int32) int32)(m, v1792, v1754+int32(4), int32(2))
	mBase = m.M
	v1799 = m.ExcPending
	if v1799 != 0 {
		goto L224
	} else {
		goto L493
	}
L493:
	;
	if v1798 != 0 {
		v1809 = int32(1)
		goto L478
	} else {
		goto L494
	}
L494:
	;
	v1802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1726)), 1212, 4)))
	v1803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1802)), 0, 4)))
	v1804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1803)), 48, 4)))
	v1805 = m.T0[v1804].(func(*base.Module, int32) int32)(m, v1802)
	mBase = m.M
	v1806 = m.ExcPending
	if v1806 != 0 {
		goto L224
	} else {
		goto L495
	}
L495:
	;
	if v1805 != 0 {
		goto L496
	} else {
		goto L497
	}
L496:
	;
	v1807 = int32(1)
	goto L498
L497:
	;
	v1807 = int32(2)
	goto L498
L498:
	;
	v1809 = v1807
	goto L478
L499:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1816)), 52, 4))) = int32(1)
	goto L501
L500:
	;
	goto L501
L501:
	;
	v1819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v1820 = F__Z15insert_precheckP3THDP10TABLE_LIST(m, v1819)
	mBase = m.M
	v1821 = m.ExcPending
	if v1821 != 0 {
		goto L224
	} else {
		goto L502
	}
L502:
	;
	if v1820 != 0 {
		goto L503
	} else {
		goto L504
	}
L503:
	;
	v2846 = int32(1)
	goto L188
L504:
	;
	goto L505
L505:
	;
	v1823 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1815)), 132, 4)))
	v1824 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1823)), 324, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 404, 4))) = v830
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 492, 4))) = int32(0)
	v1828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 416, 4))) = int32(16768944)
	v1831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1828)), 48, 4)))
	v1841 = F__Z11open_tablesP3THDRK14DDL_options_stPP10TABLE_LISTPjjP19Prelocking_strategy(m, v1828, v1831+int32(3528), v26+int32(404), v26+int32(492), int32(512), v26+int32(416))
	mBase = m.M
	v1842 = m.ExcPending
	if v1842 != 0 {
		goto L224
	} else {
		goto L506
	}
L506:
	;
	v1843 = int32(1)
	if v1841 != 0 {
		v1873 = v1843
		goto L507
	} else {
		goto L508
	}
L507:
	;
	v1877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1815)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1877)), 324, 4))) = v1824
	v2523 = v1873
	goto L246
L508:
	;
	v1844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v1845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v1846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1845)), 132, 4)))
	v1847 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1846)), 76, 1))) = uint8(v1847)
	v1849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1844)), 48, 4)))
	v1850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1849)), 132, 4)))
	v1851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1850)), 324, 4)))
	v1852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1851)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1850)), 324, 4))) = v1852
	v1854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1844)), 48, 4)))
	v1855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1854)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1855)), 52, 4))) = v1852
	v1857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1844)), 48, 4)))
	v1858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1857)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1858)), 48, 4))) = v1852
	v1861 = F__Z27mysql_insert_select_prepareP3THDP13select_result(m, v1844, int32(0))
	mBase = m.M
	v1862 = m.ExcPending
	if v1862 != 0 {
		goto L224
	} else {
		goto L509
	}
L509:
	;
	if v1861 != 0 {
		v1873 = v1843
		goto L507
	} else {
		goto L510
	}
L510:
	;
	v1863 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1844)), 48, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1863)), 4528, 8))) = int64(0)
	v1868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1845)), 1532, 4)))
	v1871 = F__ZN18st_select_lex_unit7prepareEP10TABLE_LISTP13select_resulty(m, v1845+int32(120), v1868, int32(0), int64(35184372088832))
	mBase = m.M
	v1872 = m.ExcPending
	if v1872 != 0 {
		goto L224
	} else {
		goto L511
	}
L511:
	;
	v1873 = v1871
	goto L507
L512:
	;
	v2523 = v1926
	goto L246
L513:
	;
	if v1883 != 0 {
		v1926 = int32(1)
		goto L512
	} else {
		goto L514
	}
L514:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1880)), 7180, 4))) = int32(10)
	v1896 = v843
	goto L515
L515:
	;
	v1910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1896)), 0, 4)))
	v1911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1910)), 4, 4)))
	v1912 = int32(0)
	v1913 = base.B2i32(v1911 != v1912)
	if v1911 == v1912 {
		v1926 = v1913
		goto L512
	} else {
		goto L517
	}
L516:
	;
	v1926 = v1913
	goto L512
L517:
	;
	v1916 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1911)), 0, 4)))
	v1917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1916)), 16, 4)))
	v1918 = m.T0[v1917].(func(*base.Module, int32, int32) int32)(m, v1911, v1880)
	mBase = m.M
	v1919 = m.ExcPending
	if v1919 != 0 {
		goto L224
	} else {
		goto L518
	}
L518:
	;
	if v1918 == int32(0) {
		v1896 = v1910
		goto L515
	} else {
		goto L519
	}
L519:
	;
	goto L516
L520:
	;
	v2523 = v2023
	goto L246
L521:
	;
	if v1951 != 0 {
		v2023 = v1947
		goto L520
	} else {
		goto L522
	}
L522:
	;
	v1953 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762+int32(2668))), 0, 4)))
	v1954 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1953)), 4, 4)))
	if v1954 != 0 {
		goto L523
	} else {
		goto L524
	}
L523:
	;
	v1961 = v1954
	v1962 = v1953
	v1966 = v1953 + int32(4)
	goto L526
L524:
	;
	goto L525
L525:
	;
	v2023 = int32(0)
	goto L520
L526:
	;
	v1980 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1961)), 68, 1))))
	if v1980&int32(4) == int32(0) {
		goto L528
	} else {
		goto L529
	}
L527:
	;
	goto L525
L528:
	;
	v1985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1961)), 0, 4)))
	v1986 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1985)), 44, 4)))
	v1987 = m.T0[v1986].(func(*base.Module, int32, int32, int32) int32)(m, v1961, v1948, v1966)
	mBase = m.M
	v1988 = m.ExcPending
	if v1988 != 0 {
		goto L224
	} else {
		goto L531
	}
L529:
	;
	goto L530
L530:
	;
	v1989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1962)), 0, 4)))
	v1992 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1989)), 4, 4)))
	if v1992 != 0 {
		v1961 = v1992
		v1962 = v1989
		v1966 = v1989 + int32(4)
		goto L526
	} else {
		goto L533
	}
L531:
	;
	if v1987 != 0 {
		v2023 = v1947
		goto L520
	} else {
		goto L532
	}
L532:
	;
	goto L530
L533:
	;
	goto L527
L534:
	;
	if v2049 == int32(0) {
		goto L535
	} else {
		goto L536
	}
L535:
	;
	v2053 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2044)), 0, 8))) = v2053
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2044)), 8, 8))) = v2053
	v2057 = int32(0)
	v2062 = F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE(m, v2040, v2044, v2041, v2057, v2057, v2057, v2057, int32(21))
	mBase = m.M
	v2063 = m.ExcPending
	if v2063 != 0 {
		goto L224
	} else {
		goto L538
	}
L536:
	;
	v2064 = int32(1)
	goto L537
L537:
	;
	m.G0 = v2044 + int32(16)
	v2523 = v2064
	goto L246
L538:
	;
	v2064 = v2062
	goto L537
L539:
	;
	v2142 = int32(1)
	v2143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2073)), 2348, 4)))
	v2144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2143)), 8, 4)))
	v2145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2073)), 8, 4)))
	v2146 = F__ZN3THD21open_temporary_tablesEP10TABLE_LIST(m, v2072, v2145)
	mBase = m.M
	v2147 = m.ExcPending
	if v2147 != 0 {
		goto L224
	} else {
		goto L559
	}
L540:
	;
	goto L539
L541:
	;
	v2084 = v2073 + int32(8)
	v2085 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2080)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2084)), 0, 4))) = v2085
	if v2085 != 0 {
		goto L543
	} else {
		goto L544
	}
L542:
	;
	v2089 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2080)), 4, 4))) = v2089
	v2091 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2073)), 132, 4)))
	v2092 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2091)), 324, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2070+int32(15))), 0, 1))) = uint8(base.B2i32(v2092 != v2089))
	if v2092 == v2089 {
		goto L540
	} else {
		goto L546
	}
L543:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2085)), 8, 4))) = v2084
	goto L542
L544:
	;
	goto L545
L545:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2073)), 12, 4))) = v2084
	goto L542
L546:
	;
	v2098 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2073)), 132, 4)))
	v2099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2080)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2098)), 52, 4))) = v2099
	v2101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2073)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2101)), 48, 4))) = v2099
	v2103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2073)), 132, 4)))
	v2104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2080)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2103)), 324, 4))) = v2104
	v2106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2073)), 132, 4)))
	v2107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2106)), 320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2106)), 320, 4))) = v2107 - int32(1)
	v2111 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2080)), 0, 4))) = v2111
	v2113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2073)), 132, 4)))
	v2114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2113)), 324, 4)))
	if v2114 == v2111 {
		goto L540
	} else {
		goto L547
	}
L547:
	;
	v2117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2073)), 8, 4)))
	if v2117 == v2114 {
		goto L540
	} else {
		goto L548
	}
L548:
	;
	v2119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2114)), 8, 4)))
	v2121 = v2114 + int32(4)
	v2122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2073)), 12, 4)))
	if v2121 == v2122 {
		goto L549
	} else {
		goto L550
	}
L549:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2073)), 12, 4))) = v2119
	goto L551
L550:
	;
	goto L551
L551:
	;
	v2125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2073)), 16, 4)))
	if v2121 == v2125 {
		goto L552
	} else {
		goto L553
	}
L552:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2073)), 16, 4))) = v2119
	goto L554
L553:
	;
	goto L554
L554:
	;
	v2128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2121)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2119)), 0, 4))) = v2128
	if v2128 != 0 {
		goto L555
	} else {
		goto L556
	}
L555:
	;
	v2130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2114)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2128)), 8, 4))) = v2130
	goto L557
L556:
	;
	goto L557
L557:
	;
	v2132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2084)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2114)), 4, 4))) = v2132
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2132)), 8, 4))) = v2121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2114)), 8, 4))) = v2084
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2084)), 0, 4))) = v2114
	goto L540
L558:
	;
	v2173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2070)), 15, 1))))
	if v2080 == int32(0) {
		goto L565
	} else {
		goto L566
	}
L559:
	;
	if v2146 != 0 {
		v2172 = v2142
		goto L558
	} else {
		goto L560
	}
L560:
	;
	v2148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2073)), 4162, 1))))
	v2150 = v2148 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2073)), 4162, 1))) = uint8(v2150)
	v2154 = F__Z30open_normal_and_derived_tablesP3THDP10TABLE_LISTjj(m, v2072, v2145, int32(512), int32(3))
	mBase = m.M
	v2155 = m.ExcPending
	if v2155 != 0 {
		goto L224
	} else {
		goto L561
	}
L561:
	;
	if v2154 != 0 {
		v2172 = v2142
		goto L558
	} else {
		goto L562
	}
L562:
	;
	v2156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v2157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v2158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2157)), 132, 4)))
	v2159 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2158)), 76, 1))) = uint8(v2159)
	v2161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2156)), 48, 4)))
	v2162 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2161)), 4528, 8))) = v2162
	v2166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2157)), 1532, 4)))
	v2169 = F__ZN18st_select_lex_unit7prepareEP10TABLE_LISTP13select_resulty(m, v2157+int32(120), v2166, int32(0), v2162)
	mBase = m.M
	v2170 = m.ExcPending
	if v2170 != 0 {
		goto L224
	} else {
		goto L563
	}
L563:
	;
	v2172 = v2169
	goto L558
L564:
	;
	m.G0 = v2070 + int32(16)
	v2523 = v2172
	goto L246
L565:
	;
	goto L564
L566:
	;
	v2178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2073)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2080)), 4, 4))) = v2178
	v2181 = v2080 + int32(4)
	if v2178 != 0 {
		goto L568
	} else {
		goto L569
	}
L567:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2073)), 8, 4))) = v2080
	if v2173 == int32(0) {
		goto L565
	} else {
		goto L571
	}
L568:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2178)), 8, 4))) = v2181
	goto L567
L569:
	;
	goto L570
L570:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2073)), 12, 4))) = v2181
	goto L567
L571:
	;
	v2187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2073)), 132, 4)))
	v2188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2187)), 324, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2080)), 0, 4))) = v2188
	v2190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2073)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2190)), 48, 4))) = v2080
	v2192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2073)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2192)), 324, 4))) = v2080
	v2194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2073)), 132, 4)))
	v2195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2194)), 320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2194)), 320, 4))) = v2195 + int32(1)
	goto L565
L572:
	;
	if v2206 != int32(2) {
		v2523 = v2206
		goto L246
	} else {
		goto L573
	}
L573:
	;
	v2846 = int32(0)
	goto L188
L574:
	;
	if v2212 != int32(2) {
		v2523 = v2212
		goto L246
	} else {
		goto L575
	}
L575:
	;
	v2846 = int32(0)
	goto L188
L576:
	;
	if v2218 != int32(2) {
		v2523 = v2218
		goto L246
	} else {
		goto L577
	}
L577:
	;
	v2846 = int32(0)
	goto L188
L578:
	;
	if v2224 != int32(2) {
		v2523 = v2224
		goto L246
	} else {
		goto L579
	}
L579:
	;
	v2846 = int32(0)
	goto L188
L580:
	;
	v2246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 1))))
	if v2246&int32(2) != 0 {
		v2270 = v2229
		goto L581
	} else {
		goto L582
	}
L581:
	;
	m.G0 = v2232 + int32(16)
	if v2270 != int32(2) {
		v2523 = v2270
		goto L246
	} else {
		goto L591
	}
L582:
	;
	v2249 = int32(1)
	v2250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2232)), 12, 4)))
	v2251 = F__ZL14send_prep_stmtP18Prepared_statementj(m, l0, v2250)
	mBase = m.M
	v2252 = m.ExcPending
	if v2252 != 0 {
		goto L224
	} else {
		goto L583
	}
L583:
	;
	if v2251 != 0 {
		v2270 = v2249
		goto L581
	} else {
		goto L584
	}
L584:
	;
	v2253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2234)), 1212, 4)))
	v2257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2253)), 0, 4)))
	v2258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2257)), 36, 4)))
	v2259 = m.T0[v2258].(func(*base.Module, int32, int32, int32) int32)(m, v2253, v2232+int32(4), int32(2))
	mBase = m.M
	v2260 = m.ExcPending
	if v2260 != 0 {
		goto L224
	} else {
		goto L585
	}
L585:
	;
	if v2259 != 0 {
		v2270 = v2249
		goto L581
	} else {
		goto L586
	}
L586:
	;
	v2263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2234)), 1212, 4)))
	v2264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2263)), 0, 4)))
	v2265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2264)), 48, 4)))
	v2266 = m.T0[v2265].(func(*base.Module, int32) int32)(m, v2263)
	mBase = m.M
	v2267 = m.ExcPending
	if v2267 != 0 {
		goto L224
	} else {
		goto L587
	}
L587:
	;
	if v2266 != 0 {
		goto L588
	} else {
		goto L589
	}
L588:
	;
	v2268 = int32(1)
	goto L590
L589:
	;
	v2268 = int32(2)
	goto L590
L590:
	;
	v2270 = v2268
	goto L581
L591:
	;
	v2846 = int32(0)
	goto L188
L592:
	;
	v2355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2279)), 28, 1))))
	if v2355 == int32(1) {
		goto L615
	} else {
		goto L616
	}
L593:
	;
	v2306 = F__Z29mysqld_show_create_get_fieldsP3THDP10TABLE_LISTP4ListI4ItemEP6String(m, v2281, v830, v2279+int32(2084), v2279+int32(8))
	mBase = m.M
	v2307 = m.ExcPending
	if v2307 != 0 {
		goto L595
	} else {
		goto L596
	}
L594:
	;
	if v2328 != 0 {
		goto L612
	} else {
		goto L613
	}
L595:
	;
	v2331 = int32(m.ExcTag)
	v2332 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v2279
	v2335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2279)), 28, 1))))
	if v2335 == int32(1) {
		goto L604
	} else {
		goto L605
	}
L596:
	;
	if v2306 != 0 {
		v2354 = int32(1)
		goto L592
	} else {
		goto L597
	}
L597:
	;
	v2309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 1))))
	if v2309&int32(2) != 0 {
		v2354 = int32(0)
		goto L592
	} else {
		goto L598
	}
L598:
	;
	v2313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2279)), 2092, 4)))
	v2314 = F__ZL14send_prep_stmtP18Prepared_statementj(m, l0, v2313)
	mBase = m.M
	v2315 = m.ExcPending
	if v2315 != 0 {
		goto L595
	} else {
		goto L599
	}
L599:
	;
	if v2314 != 0 {
		v2354 = int32(1)
		goto L592
	} else {
		goto L600
	}
L600:
	;
	v2317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2281)), 1212, 4)))
	v2321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2317)), 0, 4)))
	v2322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2321)), 36, 4)))
	v2323 = m.T0[v2322].(func(*base.Module, int32, int32, int32) int32)(m, v2317, v2279+int32(2084), int32(2))
	mBase = m.M
	v2324 = m.ExcPending
	if v2324 != 0 {
		goto L595
	} else {
		goto L601
	}
L601:
	;
	if v2323 != 0 {
		v2354 = int32(1)
		goto L592
	} else {
		goto L602
	}
L602:
	;
	v2325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2281)), 1212, 4)))
	v2326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2325)), 0, 4)))
	v2327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2326)), 48, 4)))
	v2328 = m.T0[v2327].(func(*base.Module, int32) int32)(m, v2325)
	mBase = m.M
	v2329 = m.ExcPending
	if v2329 != 0 {
		goto L595
	} else {
		goto L603
	}
L603:
	;
	goto L594
L604:
	;
	v2338 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2279)), 28, 1))) = uint8(v2338)
	goto L607
L605:
	;
	goto L606
L606:
	;
	{
		m.ExcTag = uint32(v2331)
		m.ExcVals[0] = uint64(v2332)
		m.ExcPending = 1
	}
	goto L224
L607:
	;
	v2340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2279)), 12, 4)))
	F_my_free(m, v2340)
	mBase = m.M
	v2342 = m.ExcPending
	if v2342 != 0 {
		goto L609
	} else {
		goto L610
	}
L608:
	;
	goto L606
L609:
	;
	m.ExcPending = 0
	m.G0 = v2279
	F__ZSt9terminatev(m)
	mBase = m.M
	v2348 = m.ExcPending
	if v2348 != 0 {
		goto L224
	} else {
		goto L611
	}
L610:
	;
	goto L608
L611:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L612:
	;
	v2352 = int32(1)
	goto L614
L613:
	;
	v2352 = int32(2)
	goto L614
L614:
	;
	v2354 = v2352
	goto L592
L615:
	;
	v2358 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2279)), 28, 1))) = uint8(v2358)
	goto L618
L616:
	;
	goto L617
L617:
	;
	m.G0 = v2279 + int32(2096)
	if v2354 != int32(2) {
		v2523 = v2354
		goto L246
	} else {
		goto L623
	}
L618:
	;
	v2360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2279)), 12, 4)))
	F_my_free(m, v2360)
	mBase = m.M
	v2362 = m.ExcPending
	if v2362 != 0 {
		goto L620
	} else {
		goto L621
	}
L619:
	;
	goto L617
L620:
	;
	m.ExcPending = 0
	m.G0 = v2279
	F__ZSt9terminatev(m)
	mBase = m.M
	v2368 = m.ExcPending
	if v2368 != 0 {
		goto L224
	} else {
		goto L622
	}
L621:
	;
	goto L619
L622:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L623:
	;
	v2846 = int32(0)
	goto L188
L624:
	;
	if v2381 != 0 {
		goto L625
	} else {
		goto L626
	}
L625:
	;
	v2523 = int32(1)
	goto L246
L626:
	;
	goto L627
L627:
	;
	v2384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2376)), 368, 4)))
	if v2384 != 0 {
		goto L628
	} else {
		goto L629
	}
L628:
	;
	v2385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2375)), 3328, 4)))
	if v2385&int32(1) == int32(0) {
		goto L631
	} else {
		goto L632
	}
L629:
	;
	goto L630
L630:
	;
	v2513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v2514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2375)), 8, 4)))
	v2517 = F__Z30open_normal_and_derived_tablesP3THDP10TABLE_LISTjj(m, v2513, v2514, int32(512), int32(3))
	mBase = m.M
	v2518 = m.ExcPending
	if v2518 != 0 {
		goto L224
	} else {
		goto L666
	}
L631:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2380)), 616, 4))) = int32(2)
	goto L633
L632:
	;
	goto L633
L633:
	;
	v2392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v2393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2375)), 8, 4)))
	v2396 = F__Z30open_normal_and_derived_tablesP3THDP10TABLE_LISTjj(m, v2392, v2393, int32(512), int32(3))
	mBase = m.M
	v2397 = m.ExcPending
	if v2397 != 0 {
		goto L224
	} else {
		goto L634
	}
L634:
	;
	if v2396 != 0 {
		goto L635
	} else {
		goto L636
	}
L635:
	;
	v2523 = int32(1)
	goto L246
L636:
	;
	goto L637
L637:
	;
	v2399 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2376)), 76, 1))) = uint8(v2399)
	v2407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2375)), 8, 4)))
	if v2407 == int32(0) {
		goto L639
	} else {
		goto L640
	}
L638:
	;
	v2469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v2470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v2471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2470)), 132, 4)))
	v2472 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2471)), 76, 1))) = uint8(v2472)
	v2474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2469)), 48, 4)))
	v2475 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2474)), 4528, 8))) = v2475
	v2479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2470)), 1532, 4)))
	v2482 = F__ZN18st_select_lex_unit7prepareEP10TABLE_LISTP13select_resulty(m, v2470+int32(120), v2479, int32(0), v2475)
	mBase = m.M
	v2483 = m.ExcPending
	if v2483 != 0 {
		goto L224
	} else {
		goto L657
	}
L639:
	;
	goto L638
L640:
	;
	v2411 = v2375 + int32(8)
	v2412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2407)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2411)), 0, 4))) = v2412
	if v2412 != 0 {
		goto L642
	} else {
		goto L643
	}
L641:
	;
	v2416 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2407)), 4, 4))) = v2416
	v2418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2375)), 132, 4)))
	v2419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2418)), 324, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(416))), 0, 1))) = uint8(base.B2i32(v2419 != v2416))
	if v2419 == v2416 {
		goto L639
	} else {
		goto L645
	}
L642:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2412)), 8, 4))) = v2411
	goto L641
L643:
	;
	goto L644
L644:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2375)), 12, 4))) = v2411
	goto L641
L645:
	;
	v2425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2375)), 132, 4)))
	v2426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2407)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2425)), 52, 4))) = v2426
	v2428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2375)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2428)), 48, 4))) = v2426
	v2430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2375)), 132, 4)))
	v2431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2407)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2430)), 324, 4))) = v2431
	v2433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2375)), 132, 4)))
	v2434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2433)), 320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2433)), 320, 4))) = v2434 - int32(1)
	v2438 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2407)), 0, 4))) = v2438
	v2440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2375)), 132, 4)))
	v2441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2440)), 324, 4)))
	if v2441 == v2438 {
		goto L639
	} else {
		goto L646
	}
L646:
	;
	v2444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2375)), 8, 4)))
	if v2444 == v2441 {
		goto L639
	} else {
		goto L647
	}
L647:
	;
	v2446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2441)), 8, 4)))
	v2448 = v2441 + int32(4)
	v2449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2375)), 12, 4)))
	if v2448 == v2449 {
		goto L648
	} else {
		goto L649
	}
L648:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2375)), 12, 4))) = v2446
	goto L650
L649:
	;
	goto L650
L650:
	;
	v2452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2375)), 16, 4)))
	if v2448 == v2452 {
		goto L651
	} else {
		goto L652
	}
L651:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2375)), 16, 4))) = v2446
	goto L653
L652:
	;
	goto L653
L653:
	;
	v2455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2448)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2446)), 0, 4))) = v2455
	if v2455 != 0 {
		goto L654
	} else {
		goto L655
	}
L654:
	;
	v2457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2441)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2455)), 8, 4))) = v2457
	goto L656
L655:
	;
	goto L656
L656:
	;
	v2459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2411)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2441)), 4, 4))) = v2459
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2459)), 8, 4))) = v2448
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2441)), 8, 4))) = v2411
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2411)), 0, 4))) = v2441
	goto L639
L657:
	;
	v2484 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 416, 1))))
	if v2380 == int32(0) {
		goto L659
	} else {
		goto L660
	}
L658:
	;
	v2523 = v2482
	goto L246
L659:
	;
	goto L658
L660:
	;
	v2489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2375)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2380)), 4, 4))) = v2489
	v2492 = v2380 + int32(4)
	if v2489 != 0 {
		goto L662
	} else {
		goto L663
	}
L661:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2375)), 8, 4))) = v2380
	if v2484 == int32(0) {
		goto L659
	} else {
		goto L665
	}
L662:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2489)), 8, 4))) = v2492
	goto L661
L663:
	;
	goto L664
L664:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2375)), 12, 4))) = v2492
	goto L661
L665:
	;
	v2498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2375)), 132, 4)))
	v2499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2498)), 324, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2380)), 0, 4))) = v2499
	v2501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2375)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2501)), 48, 4))) = v2380
	v2503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2375)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2503)), 324, 4))) = v2380
	v2505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2375)), 132, 4)))
	v2506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2505)), 320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2505)), 320, 4))) = v2506 + int32(1)
	goto L659
L666:
	;
	v2523 = v2517
	goto L246
L667:
	;
	v2846 = int32(1)
	goto L188
L668:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1016)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1016)), 4, 4))) = v996
	v2550 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1016)), 24, 1))) = uint8(v2550)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1016)), 0, 4))) = int32(16780312)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 2392, 4))) = v1016
	goto L244
L669:
	;
	v2560 = int32(1)
	if v2558 != 0 {
		v2846 = v2560
		goto L188
	} else {
		goto L670
	}
L670:
	;
	v2561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v996)), 48, 4)))
	v2562 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2561)), 4528, 8))) = v2562
	v2566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 1532, 4)))
	v2569 = F__ZN18st_select_lex_unit7prepareEP10TABLE_LISTP13select_resulty(m, v997+int32(120), v2566, int32(0), v2562)
	mBase = m.M
	v2570 = m.ExcPending
	if v2570 != 0 {
		goto L224
	} else {
		goto L671
	}
L671:
	;
	if v2569 != 0 {
		v2846 = v2560
		goto L188
	} else {
		goto L672
	}
L672:
	;
	v2571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v996)), 48, 4)))
	v2572 = F__ZN3LEX36prepare_unreferenced_in_with_clausesEv(m, v2571)
	mBase = m.M
	v2573 = m.ExcPending
	if v2573 != 0 {
		goto L224
	} else {
		goto L673
	}
L673:
	;
	if v2572 != 0 {
		v2846 = v2560
		goto L188
	} else {
		goto L674
	}
L674:
	;
	v2574 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 4160, 1))))
	if v2574 != 0 {
		goto L237
	} else {
		goto L675
	}
L675:
	;
	v2575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v996)), 48, 4)))
	v2576 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2575)), 4058, 1))))
	if v2576&int32(8) != 0 {
		goto L237
	} else {
		goto L676
	}
L676:
	;
	v2579 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 1))))
	if v2579&int32(2) != 0 {
		goto L237
	} else {
		goto L677
	}
L677:
	;
	v2582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 132, 4)))
	v2583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2582)), 8, 4)))
	v2584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2583)), 12, 4)))
	v2585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2584)), 0, 4)))
	if v2585 == int32(0) {
		goto L242
	} else {
		goto L678
	}
L678:
	;
	v2588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2585)), 24, 4)))
	if base.Ui32(int32(3)) <= base.Ui32(v2588-int32(1)) {
		goto L241
	} else {
		goto L679
	}
L679:
	;
	goto L240
L680:
	;
	v2846 = int32(1)
	goto L188
L681:
	;
	goto L241
L682:
	;
	goto L240
L683:
	;
	v2618 = v2615
	goto L685
L684:
	;
	v2618 = v26 + int32(416)
	goto L685
L685:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 420, 4))) = v2618
	v2620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 1564, 4)))
	if v2620 != 0 {
		goto L686
	} else {
		goto L687
	}
L686:
	;
	v2623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2620)), 0, 4)))
	v2624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2623)), 20, 4)))
	v2625 = m.T0[v2624].(func(*base.Module, int32, int32, int32) int32)(m, v2620, v996, v26+int32(416))
	mBase = m.M
	v2626 = m.ExcPending
	if v2626 != 0 {
		goto L224
	} else {
		goto L689
	}
L687:
	;
	goto L688
L688:
	;
	v2627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 2392, 4)))
	v2630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2627)), 0, 4)))
	v2631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2630)), 24, 4)))
	v2632 = m.T0[v2631].(func(*base.Module, int32, int32) int32)(m, v2627, v26+int32(416))
	mBase = m.M
	v2633 = m.ExcPending
	if v2633 != 0 {
		goto L224
	} else {
		goto L691
	}
L689:
	;
	if v2625 != 0 {
		v2846 = v2560
		goto L188
	} else {
		goto L690
	}
L690:
	;
	goto L688
L691:
	;
	v2634 = F__ZL14send_prep_stmtP18Prepared_statementj(m, l0, v2632)
	mBase = m.M
	v2635 = m.ExcPending
	if v2635 != 0 {
		goto L224
	} else {
		goto L692
	}
L692:
	;
	if v2634 != 0 {
		v2846 = v2560
		goto L188
	} else {
		goto L693
	}
L693:
	;
	v2636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 2392, 4)))
	v2640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2636)), 0, 4)))
	v2641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2640)), 28, 4)))
	v2642 = m.T0[v2641].(func(*base.Module, int32, int32, int32) int32)(m, v2636, v26+int32(416), int32(2))
	mBase = m.M
	v2643 = m.ExcPending
	if v2643 != 0 {
		goto L224
	} else {
		goto L694
	}
L694:
	;
	if v2642 != 0 {
		v2846 = v2560
		goto L188
	} else {
		goto L695
	}
L695:
	;
	v2644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v996)), 1212, 4)))
	v2645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2644)), 0, 4)))
	v2646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2645)), 48, 4)))
	v2647 = m.T0[v2646].(func(*base.Module, int32) int32)(m, v2644)
	mBase = m.M
	v2648 = m.ExcPending
	if v2648 != 0 {
		goto L224
	} else {
		goto L696
	}
L696:
	;
	if v2647 != 0 {
		v2846 = v2560
		goto L188
	} else {
		goto L697
	}
L697:
	;
	v2846 = int32(0)
	goto L188
L698:
	;
	v2677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 4058, 4)))
	v2679 = v2677 & int32(8)
	v2680 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 4160, 1))))
	if v2680 != 0 {
		goto L702
	} else {
		goto L703
	}
L699:
	;
	v2738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 1212, 4)))
	v2739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2738)), 0, 4)))
	v2740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2739)), 48, 4)))
	v2741 = m.T0[v2740].(func(*base.Module, int32) int32)(m, v2738)
	mBase = m.M
	v2742 = m.ExcPending
	if v2742 != 0 {
		goto L224
	} else {
		goto L720
	}
L700:
	;
	v2731 = int32(0)
	v2733 = F__ZL14send_prep_stmtP18Prepared_statementj(m, l0, v2731)
	mBase = m.M
	v2734 = m.ExcPending
	if v2734 != 0 {
		goto L224
	} else {
		goto L718
	}
L701:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 432, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 420, 4))) = v761
	v2690 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 440, 1))) = uint8(v2690)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 416, 4))) = int32(16780312)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 404, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 412, 4))) = v2690
	v2699 = v26 + int32(404)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 408, 4))) = v2699
	v2702 = v26 + int32(416)
	v2705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 48, 4)))
	v2706 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2705)), 4058, 1))))
	if v2706&int32(16) != 0 {
		goto L707
	} else {
		goto L708
	}
L702:
	;
	v2686 = base.B2i32(v2679 != int32(0))
	goto L701
L703:
	;
	goto L704
L704:
	;
	if v2679 == int32(0) {
		goto L700
	} else {
		goto L705
	}
L705:
	;
	v2686 = int32(1)
	goto L701
L706:
	;
	v2714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2702)), 0, 4)))
	v2715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2714)), 16, 4)))
	v2716 = m.T0[v2715].(func(*base.Module, int32, int32, int32) int32)(m, v2702, v2699, int32(0))
	mBase = m.M
	v2717 = m.ExcPending
	if v2717 != 0 {
		goto L224
	} else {
		goto L712
	}
L707:
	;
	F__ZN3THD28make_explain_json_field_listER4ListI4ItemEb(m, v761, v2699, v2686)
	mBase = m.M
	v2710 = m.ExcPending
	if v2710 != 0 {
		goto L224
	} else {
		goto L710
	}
L708:
	;
	goto L709
L709:
	;
	F__ZN3THD23make_explain_field_listER4ListI4ItemEhb(m, v761, v2699, v2680, v2686)
	mBase = m.M
	v2712 = m.ExcPending
	if v2712 != 0 {
		goto L224
	} else {
		goto L711
	}
L710:
	;
	goto L706
L711:
	;
	goto L706
L712:
	;
	if v2716 != 0 {
		goto L189
	} else {
		goto L713
	}
L713:
	;
	v2718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 412, 4)))
	v2719 = F__ZL14send_prep_stmtP18Prepared_statementj(m, l0, v2718)
	mBase = m.M
	v2720 = m.ExcPending
	if v2720 != 0 {
		goto L224
	} else {
		goto L714
	}
L714:
	;
	if v2719 != 0 {
		goto L189
	} else {
		goto L715
	}
L715:
	;
	v2726 = F__ZN11select_send24send_result_set_metadataER4ListI4ItemEj(m, v26+int32(416), v26+int32(404), int32(2))
	mBase = m.M
	v2727 = m.ExcPending
	if v2727 != 0 {
		goto L224
	} else {
		goto L716
	}
L716:
	;
	if v2726 == int32(0) {
		goto L699
	} else {
		goto L717
	}
L717:
	;
	v2846 = int32(0)
	goto L188
L718:
	;
	if v2733 != 0 {
		v2846 = v2731
		goto L188
	} else {
		goto L719
	}
L719:
	;
	goto L699
L720:
	;
	v2846 = int32(0)
	goto L188
L721:
	;
	{
		m.ExcTag = uint32(v2767)
		m.ExcVals[0] = uint64(v2768)
		m.ExcPending = 1
	}
	goto L199
L722:
	;
	{
		m.ExcTag = uint32(v2799)
		m.ExcVals[0] = uint64(v2800)
		m.ExcPending = 1
	}
	goto L192
L723:
	;
	{
		m.ExcTag = uint32(v2831)
		m.ExcVals[0] = uint64(v2832)
		m.ExcPending = 1
	}
	v3115 = v26
	v3123 = v30
	goto L37
L724:
	;
	goto L727
L725:
	;
	goto L726
L726:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 468, 4))) = int32(16257352)
	if v913 != 0 {
		goto L732
	} else {
		goto L733
	}
L727:
	;
	F__ZN11Json_writer9end_arrayEv(m, v912)
	mBase = m.M
	v2865 = m.ExcPending
	if v2865 != 0 {
		goto L729
	} else {
		goto L730
	}
L728:
	;
	goto L726
L729:
	;
	m.ExcPending = 0
	m.G0 = v26
	F__ZSt9terminatev(m)
	mBase = m.M
	v2871 = m.ExcPending
	if v2871 != 0 {
		v3115 = v26
		v3123 = v30
		goto L37
	} else {
		goto L731
	}
L730:
	;
	goto L728
L731:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L732:
	;
	goto L735
L733:
	;
	goto L734
L734:
	;
	F__ZN15Opt_trace_startD2Ev(m, v26+int32(484))
	mBase = m.M
	v2885 = m.ExcPending
	if v2885 != 0 {
		v3115 = v26
		v3123 = v30
		goto L37
	} else {
		goto L740
	}
L735:
	;
	F__ZN11Json_writer10end_objectEv(m, v913)
	mBase = m.M
	v2875 = m.ExcPending
	if v2875 != 0 {
		goto L737
	} else {
		goto L738
	}
L736:
	;
	goto L734
L737:
	;
	m.ExcPending = 0
	m.G0 = v26
	F__ZSt9terminatev(m)
	mBase = m.M
	v2881 = m.ExcPending
	if v2881 != 0 {
		v3115 = v26
		v3123 = v30
		goto L37
	} else {
		goto L739
	}
L738:
	;
	goto L736
L739:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L740:
	;
	v2886 = int32(0)
	if v2846 == v2886 {
		v2941 = v2886
		goto L156
	} else {
		goto L741
	}
L741:
	;
	goto L157
L742:
	;
	v2947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	F__Z29close_thread_tables_for_queryP3THD(m, v2947)
	mBase = m.M
	v2949 = m.ExcPending
	if v2949 != 0 {
		v3115 = v26
		v3123 = v30
		goto L37
	} else {
		goto L743
	}
L743:
	;
	v2950 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint(m, v2950+int32(296), v26+int32(16))
	mBase = m.M
	v2956 = m.ExcPending
	if v2956 != 0 {
		v3115 = v26
		v3123 = v30
		goto L37
	} else {
		goto L744
	}
L744:
	;
	v2957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v2958 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2957)), 10449, 1))))
	if v2958 != int32(1) {
		goto L745
	} else {
		goto L746
	}
L745:
	;
	v2972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v2973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2972)), 4, 4)))
	if v2973 != int32(31) {
		goto L750
	} else {
		goto L751
	}
L746:
	;
	v2961 = F__Z23trans_rollback_implicitP3THD(m, v2957)
	mBase = m.M
	v2962 = m.ExcPending
	if v2962 != 0 {
		v3115 = v26
		v3123 = v30
		goto L37
	} else {
		goto L747
	}
L747:
	;
	v2963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v2964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2963)), 10340, 4)))
	if v2964&int32(1) != 0 {
		goto L745
	} else {
		goto L748
	}
L748:
	;
	F__ZN11MDL_context27release_transactional_locksEP3THD(m, v2963+int32(296))
	mBase = m.M
	v2970 = m.ExcPending
	if v2970 != 0 {
		v3115 = v26
		v3123 = v30
		goto L37
	} else {
		goto L749
	}
L749:
	;
	goto L745
L750:
	;
	v2976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2972)), 2432, 4)))
	if v2976 != 0 {
		goto L753
	} else {
		goto L754
	}
L751:
	;
	goto L752
L752:
	;
	v2984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v2985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2984)), 16, 4)))
	v2986 = m.T0[v2985].(func(*base.Module, int32, int32) int32)(m, l0, int32(1))
	mBase = m.M
	v2987 = m.ExcPending
	if v2987 != 0 {
		v3115 = v26
		v3123 = v30
		goto L37
	} else {
		goto L757
	}
L753:
	;
	v2977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2972)), 2428, 4)))
	F__Z18plugin_unlock_listP3THDPP13st_plugin_intm(m, v2977, v2976)
	mBase = m.M
	v2979 = m.ExcPending
	if v2979 != 0 {
		v3115 = v26
		v3123 = v30
		goto L37
	} else {
		goto L756
	}
L754:
	;
	goto L755
L755:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2972)), 2432, 4))) = int32(0)
	goto L752
L756:
	;
	goto L755
L757:
	;
	v2988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	F__ZN9Statement24restore_backup_statementEPS_S0_(m, v2988, l0, v30)
	mBase = m.M
	v2990 = m.ExcPending
	if v2990 != 0 {
		v3115 = v26
		v3123 = v30
		goto L37
	} else {
		goto L758
	}
L758:
	;
	v2991 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2991)), 9964, 4))) = v137
	v2993 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2993)), 5424, 4))) = v144
	v2995 = v2986 | v2941
	if v2995 != 0 {
		goto L759
	} else {
		goto L760
	}
L759:
	;
	v3091 = m.G0
	v3092 = int32(16)
	v3093 = v3091 - v3092
	m.G0 = v3093
	v3096 = F___clock_gettime(m, int32(0), v3093)
	mBase = m.M
	v3097 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3093)), 0, 8)))
	v3098 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3093)), 8, 4))))
	m.G0 = v3093 + v3092
	v3105 = base.I64_div_u_s(v3098, int64(1000))
	goto L788
L760:
	;
	v2996 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v2997 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2996)), 2336, 4)))
	if v2997 != 0 {
		goto L762
	} else {
		goto L763
	}
L761:
	;
	v3007 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465452, 0, 4)))
	if v3007 != int32(1) {
		goto L766
	} else {
		goto L767
	}
L762:
	;
	v2999 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405228, 0, 4)))
	if v2999 != 0 {
		goto L761
	} else {
		goto L765
	}
L763:
	;
	goto L764
L764:
	;
	v3000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v3001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3000)), 4058, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3000)), 4058, 4))) = v3001 & int32(-2049)
	goto L761
L765:
	;
	goto L764
L766:
	;
	v3010 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v3011 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3010)), 4, 4)))
	v3014 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3011<<(uint(int32(2))%32))), 27473744, 4)))
	goto L769
L767:
	;
	v3018 = int32(0)
	goto L768
L768:
	;
	v3020 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395636, 0, 1))))
	if v3020 != 0 {
		goto L770
	} else {
		goto L771
	}
L769:
	;
	v3018 = v3014 & int32(1)
	goto L768
L770:
	;
	v3026 = int32(1)
	goto L772
L771:
	;
	v3022 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v3023 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3022)), 2452, 1))))
	v3026 = base.B2i32(v3023 != int32(0))
	goto L772
L772:
	;
	v3027 = v3018 | v3026
	v3028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v3029 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3028)), 4, 4)))
	if v3029 == int32(0) {
		goto L773
	} else {
		goto L774
	}
L773:
	;
	v3032 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3028)), 4058, 4)))
	v3038 = int32(base.Ui32(v3032)>>(uint(int32(11))%32))&int32(1) | v3027
	goto L775
L774:
	;
	v3038 = v3027
	goto L775
L775:
	;
	if v3029 == int32(142) {
		goto L777
	} else {
		goto L778
	}
L776:
	;
	v3067 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v3068 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3067)), 4162, 1))))
	v3070 = v3068 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3067)), 4162, 1))) = uint8(v3070)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(2)
	v3074 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4))) = v3074 & int32(-2)
	v3078 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v3079 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3078)), 10476, 4)))
	if v3079 != 0 {
		goto L759
	} else {
		goto L786
	}
L777:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 820, 4))) = int32(11226)
	v3057 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v3058 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3057)), 572, 1))))
	if v3058 == int32(1) {
		goto L783
	} else {
		goto L784
	}
L778:
	;
	if v3038 == int32(0) {
		goto L777
	} else {
		goto L779
	}
L779:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 820, 4))) = int32(11222)
	v3045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v3046 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3045)), 572, 1))))
	if v3046 == int32(1) {
		goto L780
	} else {
		goto L781
	}
L780:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 4))) = int32(11223)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = int32(11224)
	goto L776
L781:
	;
	goto L782
L782:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 816, 4))) = int32(11225)
	goto L776
L783:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 4))) = int32(11223)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = int32(11227)
	goto L776
L784:
	;
	goto L785
L785:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 816, 4))) = int32(11228)
	goto L776
L786:
	;
	v3081 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v3082 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	F__Z17general_log_writeP3THD19enum_server_commandPKcm(m, v3078, int32(22), v3081, v3082)
	mBase = m.M
	v3084 = m.ExcPending
	if v3084 != 0 {
		v3115 = v26
		v3123 = v30
		goto L37
	} else {
		goto L787
	}
L787:
	;
	goto L759
L788:
	;
	goto L36
L789:
	;
	{
		m.ExcTag = uint32(v3130)
		m.ExcVals[0] = uint64(v3131)
		m.ExcPending = 1
	}
	v3145 = v3115
	v3153 = v3123
	goto L15
L790:
	;
	{
		m.ExcTag = uint32(v3160)
		m.ExcVals[0] = uint64(v3161)
		m.ExcPending = 1
	}
	goto L1
L791:
	;
	v3212 = v3187
	v3213 = v3188
	v3221 = v3196
	goto L8
L792:
	;
	m.G0 = v3213 + int32(496)
	return v3212
}

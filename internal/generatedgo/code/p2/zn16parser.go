package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN16Parser_templates4OR4CI6ParserNS_13OR_CONTAINER3IS1_NS1_17Unsigned_currencyENS1_15Prefix_currencyENS1_21Currency_prefix_flagsENS1_11ApproximateEEENS_4AND2IS1_NS_11TokenParserIS1_LN9Tokenizer7TokenIDE263EEENS_3OPTIS1_NS_4OR2CIS1_NS_13OR_CONTAINER2IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENS8_IS1_NSE_IS1_NSF_IS1_SH_NS1_7IntegerENS1_8FractionEEENS8_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsESK_EENS1_15Integer_elementELSB_0ELm1EEENSD_IS1_NSE_IS1_NS2_IS1_SL_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSL_34pDVCLU_signature_Opt_Fraction_bodyENSL_24pDV_Opt_Postfix_currencyEEEEEEESZ_EENSD_IS1_NS9_IS1_LSB_265EEEEEEES14_EEEEEENS8_IS1_NSN_IS1_NSO_IS1_NS1_12LS_containerES5_EENS_11TokenChoiceIS1_NS_16TokenChoiceCond2IS1_LSB_66ELSB_36EEEEELSB_0ELm1EEENSD_IS1_NSE_IS1_NSO_IS1_SG_S6_EENS8_IS1_NS1_14Zeros_or_ninesES17_EESZ_EEEEEENS8_IS1_NS1B_IS1_NS4_4CondEEENSD_IS1_NSE_IS1_NSF_IS1_NS1_20LFlagged_approximateES5_S6_EENSE_IS1_S1G_NS8_IS1_S1H_NSD_IS1_NSE_IS1_SJ_NS8_IS1_NSE_IS1_SM_NS8_IS1_SS_NSD_IS1_NS8_IS1_NS1_22Fraction_pDV_signatureENSN_IS1_NSO_IS1_SP_SU_EENS1_18Fractional_elementELSB_0ELm0EEEEEEEEENSL_3pDVEEES14_EES14_EEEEEES1X_EENS8_IS1_NS9_IS1_LSB_66EEENSD_IS1_S23_EEEEEEEEEENS_4AND3IS1_S1X_S14_NSD_IS1_NS1B_IS1_NSV_4CondEEEEEEEEC2EPS1_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v45 int32
	_ = v45
	var v47 int64
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int64
	_ = v56
	var v58 int32
	_ = v58
	var v60 int64
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v117 int32
	_ = v117
	var v118 int64
	_ = v118
	var v121 int64
	_ = v121
	var v123 int64
	_ = v123
	var v125 int64
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int64
	_ = v143
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v156 int64
	_ = v156
	var v157 int64
	_ = v157
	var v165 int64
	_ = v165
	var v168, v168__h uint64
	_, _ = v168, v168__h
	var v172, v172__h uint64
	_, _ = v172, v172__h
	var v175 int32
	_ = v175
	var v177 int64
	_ = v177
	var v180 int64
	_ = v180
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v270 int64
	_ = v270
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int64
	_ = v278
	var v281 int32
	_ = v281
	var v288 int32
	_ = v288
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v328 int64
	_ = v328
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v335 int64
	_ = v335
	var v341 int32
	_ = v341
	var v343 int64
	_ = v343
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v400 int64
	_ = v400
	var v402 int64
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v409 int32
	_ = v409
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
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v421 int64
	_ = v421
	var v424 int32
	_ = v424
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v434 int64
	_ = v434
	var v435 int64
	_ = v435
	var v443 int64
	_ = v443
	var v446, v446__h uint64
	_, _ = v446, v446__h
	var v450, v450__h uint64
	_, _ = v450, v450__h
	var v453 int32
	_ = v453
	var v455 int64
	_ = v455
	var v458 int64
	_ = v458
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v493, v493__h uint64
	_, _ = v493, v493__h
	var v494 int32
	_ = v494
	var v499 int64
	_ = v499
	var v502 int32
	_ = v502
	var v503 int64
	_ = v503
	var v506, v506__h uint64
	_, _ = v506, v506__h
	var v509 int32
	_ = v509
	var v510, v510__h uint64
	_, _ = v510, v510__h
	var v513 int32
	_ = v513
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v526 int32
	_ = v526
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v534 int32
	_ = v534
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v558 int64
	_ = v558
	var v560 int64
	_ = v560
	var v562, v562__h uint64
	_, _ = v562, v562__h
	var v565 int32
	_ = v565
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v590 int32
	_ = v590
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v604 int32
	_ = v604
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v620 int32
	_ = v620
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v628 int32
	_ = v628
	var v645 int32
	_ = v645
	var v648 int32
	_ = v648
	var v651 int32
	_ = v651
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v659 int32
	_ = v659
	var v662 int32
	_ = v662
	var v665 int32
	_ = v665
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v680 int32
	_ = v680
	var v683 int64
	_ = v683
	var v686 int64
	_ = v686
	var v689 int32
	_ = v689
	var v701 int32
	_ = v701
	var v704 int32
	_ = v704
	var v707 int32
	_ = v707
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v715 int32
	_ = v715
	var v718 int32
	_ = v718
	var v721 int32
	_ = v721
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v734 int32
	_ = v734
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v741 int32
	_ = v741
	var v750 int32
	_ = v750
	var v752 int64
	_ = v752
	var v754 int32
	_ = v754
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v761 int64
	_ = v761
	var v767 int32
	_ = v767
	var v769 int64
	_ = v769
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v780 int32
	_ = v780
	var v781 int32
	_ = v781
	var v783 int32
	_ = v783
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	var v788 int64
	_ = v788
	var v791 int32
	_ = v791
	var v797 int32
	_ = v797
	var v800 int32
	_ = v800
	var v803 int32
	_ = v803
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v811 int32
	_ = v811
	var v814 int32
	_ = v814
	var v817 int32
	_ = v817
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v828 int32
	_ = v828
	var v830 int32
	_ = v830
	var v833 int32
	_ = v833
	var v842 int32
	_ = v842
	var v844 int64
	_ = v844
	var v846 int32
	_ = v846
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v851 int64
	_ = v851
	var v853 int32
	_ = v853
	var v855 int64
	_ = v855
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v865 int32
	_ = v865
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v871 int32
	_ = v871
	var v874 int32
	_ = v874
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v879 int32
	_ = v879
	var v882 int32
	_ = v882
	var v885 int32
	_ = v885
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v893 int32
	_ = v893
	var v895 int32
	_ = v895
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v903 int64
	_ = v903
	var v905 int64
	_ = v905
	var v907, v907__h uint64
	_, _ = v907, v907__h
	var v910 int32
	_ = v910
	var v921 int32
	_ = v921
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v930 int32
	_ = v930
	var v931 int32
	_ = v931
	var v932 int32
	_ = v932
	var v935 int32
	_ = v935
	var v938 int32
	_ = v938
	var v941 int32
	_ = v941
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v949 int32
	_ = v949
	var v961 int32
	_ = v961
	var v966 int32
	_ = v966
	var v969 int32
	_ = v969
	var v972 int32
	_ = v972
	var v975 int32
	_ = v975
	var v976 int32
	_ = v976
	var v977 int32
	_ = v977
	var v980 int32
	_ = v980
	var v983 int32
	_ = v983
	var v986 int32
	_ = v986
	var v989 int32
	_ = v989
	var v990 int32
	_ = v990
	var v991 int32
	_ = v991
	var v994 int32
	_ = v994
	var v995 int32
	_ = v995
	var v1009 int64
	_ = v1009
	var v1025 int32
	_ = v1025
	var v1028 int32
	_ = v1028
	var v1031 int32
	_ = v1031
	var v1034 int32
	_ = v1034
	var v1037 int32
	_ = v1037
	var v1038 int32
	_ = v1038
	var v1039 int32
	_ = v1039
	var v1042 int32
	_ = v1042
	var v1045 int32
	_ = v1045
	var v1048 int32
	_ = v1048
	var v1051 int32
	_ = v1051
	var v1052 int32
	_ = v1052
	var v1053 int32
	_ = v1053
	var v1056 int32
	_ = v1056
	var v1058 int32
	_ = v1058
	var v1063 int32
	_ = v1063
	var v1064 int32
	_ = v1064
	var v1066 int32
	_ = v1066
	var v1070 int64
	_ = v1070
	var v1072 int64
	_ = v1072
	var v1075, v1075__h uint64
	_, _ = v1075, v1075__h
	var v1078 int32
	_ = v1078
	var v1089 int32
	_ = v1089
	var v1092 int32
	_ = v1092
	var v1093 int32
	_ = v1093
	var v1098 int32
	_ = v1098
	var v1099 int32
	_ = v1099
	var v1100 int32
	_ = v1100
	var v1103 int32
	_ = v1103
	var v1106 int32
	_ = v1106
	var v1109 int32
	_ = v1109
	var v1112 int32
	_ = v1112
	var v1113 int32
	_ = v1113
	var v1114 int32
	_ = v1114
	var v1117 int32
	_ = v1117
	var v1131 int32
	_ = v1131
	var v1136 int32
	_ = v1136
	var v1139 int32
	_ = v1139
	var v1142 int32
	_ = v1142
	var v1145 int32
	_ = v1145
	var v1148 int32
	_ = v1148
	var v1149 int32
	_ = v1149
	var v1150 int32
	_ = v1150
	var v1153 int32
	_ = v1153
	var v1156 int32
	_ = v1156
	var v1159 int32
	_ = v1159
	var v1162 int32
	_ = v1162
	var v1163 int32
	_ = v1163
	var v1164 int32
	_ = v1164
	var v1167 int32
	_ = v1167
	var v1168 int32
	_ = v1168
	var v1188 int64
	_ = v1188
	var v1190 int64
	_ = v1190
	var v1203 int32
	_ = v1203
	var v1206 int32
	_ = v1206
	var v1209 int32
	_ = v1209
	var v1212 int32
	_ = v1212
	var v1213 int32
	_ = v1213
	var v1214 int32
	_ = v1214
	var v1217 int32
	_ = v1217
	var v1220 int32
	_ = v1220
	var v1223 int32
	_ = v1223
	var v1226 int32
	_ = v1226
	var v1227 int32
	_ = v1227
	var v1228 int32
	_ = v1228
	var v1231 int32
	_ = v1231
	var v1232 int32
	_ = v1232
	var v1236 int32
	_ = v1236
	var v1238 int32
	_ = v1238
	var v1240 int32
	_ = v1240
	var v1241 int32
	_ = v1241
	var v1242 int32
	_ = v1242
	var v1244 int32
	_ = v1244
	var v1247 int32
	_ = v1247
	var v1248 int32
	_ = v1248
	var v1251 int32
	_ = v1251
	var v1257 int32
	_ = v1257
	var v1261 int32
	_ = v1261
	var v1262 int32
	_ = v1262
	var v1264 int32
	_ = v1264
	var v1265 int32
	_ = v1265
	var v1266 int32
	_ = v1266
	var v1270 int32
	_ = v1270
	var v1271 int32
	_ = v1271
	var v1273 int64
	_ = v1273
	var v1276 int32
	_ = v1276
	var v1281 int32
	_ = v1281
	var v1284 int32
	_ = v1284
	var v1288 int32
	_ = v1288
	var v1289 int32
	_ = v1289
	var v1290 int32
	_ = v1290
	var v1291 int32
	_ = v1291
	var v1295 int32
	_ = v1295
	var v1298 int32
	_ = v1298
	var v1301 int32
	_ = v1301
	var v1306 int32
	_ = v1306
	var v1307 int32
	_ = v1307
	var v1308 int32
	_ = v1308
	var v1310 int32
	_ = v1310
	var v1318 int32
	_ = v1318
	var v1321 int32
	_ = v1321
	var v1325 int32
	_ = v1325
	var v1326 int32
	_ = v1326
	var v1327 int32
	_ = v1327
	var v1331 int32
	_ = v1331
	var v1332 int32
	_ = v1332
	var v1334 int64
	_ = v1334
	var v1336 int32
	_ = v1336
	var v1344 int32
	_ = v1344
	var v1354 int32
	_ = v1354
	var v1356 int32
	_ = v1356
	var v1359 int32
	_ = v1359
	var v1360 int32
	_ = v1360
	var v1361 int32
	_ = v1361
	var v1365 int32
	_ = v1365
	var v1368 int32
	_ = v1368
	var v1371 int32
	_ = v1371
	var v1373 int32
	_ = v1373
	var v1374 int32
	_ = v1374
	var v1376 int64
	_ = v1376
	var v1378, v1378__h uint64
	_, _ = v1378, v1378__h
	var v1382 int32
	_ = v1382
	var v1387 int32
	_ = v1387
	var v1393 int32
	_ = v1393
	var v1403 int32
	_ = v1403
	var v1404 int64
	_ = v1404
	var v1411 int64
	_ = v1411
	var v1415 int64
	_ = v1415
	var v1417 int64
	_ = v1417
	var v1420, v1420__h uint64
	_, _ = v1420, v1420__h
	var v1423 int32
	_ = v1423
	var v1425 int64
	_ = v1425
	var v1427 int64
	_ = v1427
	v23 = m.G0
	v25 = v23 - int32(272)
	m.G0 = v25
	v28 = v25 + int32(72)
	v29 = m.G0
	v31 = v29 - int32(96)
	m.G0 = v31
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v33 == int32(263) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v58
	v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8))) = v60
	v63 = v25 + int32(84)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	if v64 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L2:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 88, 4))) = v45
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 8))) = v47
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m, v31, l1)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v36&int32(1) == int32(0) {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 88, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 8))) = int64(0)
	goto L1
L6:
	;
	goto L5
L7:
	;
	return int32(0)
L8:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v54
	v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v56
	goto L1
L9:
	;
	m.G0 = v31 + int32(96)
	v117 = int32(16784352)
	v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v118
	v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v121
	v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8)))
	v125 = int64(base.Ui64(v123) >> (uint(int64(32)) % 64))
	v126 = base.I32_wrap_i64(v125)
	v127 = base.I32_wrap_i64(v123)
	if v125 != int64(0) {
		goto L33
	} else {
		goto L34
	}
L10:
	;
	base.MemoryFill(m, v63, int32(0), int32(80))
	goto L9
L11:
	;
	goto L12
L12:
	;
	v70 = F__ZN16Parser_templates3OPTI6ParserNS_4OR2CIS1_NS_13OR_CONTAINER2IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENS_4AND2IS1_NS2_IS1_NS3_IS1_S5_NS1_7IntegerENS1_8FractionEEENS8_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsES9_EENS1_15Integer_elementELN9Tokenizer7TokenIDE0ELm1EEENS0_IS1_NS2_IS1_NS_13OR_CONTAINER3IS1_SA_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSA_34pDVCLU_signature_Opt_Fraction_bodyENSA_24pDV_Opt_Postfix_currencyEEEEEEESR_EENS0_IS1_NS_11TokenParserIS1_LSI_265EEEEEEESX_EEEC2EPS1_(m, v31, l1)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L7
	} else {
		goto L13
	}
L13:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	base.MemoryCopy(m, v63, v70, int32(80))
	if v72 == int32(0) {
		goto L9
	} else {
		goto L14
	}
L14:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	if v77 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v106 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v106)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8))) = int64(0)
	goto L9
L16:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v80) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v83) {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 28, 4)))
	if v86 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 4)))
	if v87 != 0 {
		goto L15
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 4)))
	if v88 == int32(0) {
		goto L15
	} else {
		goto L23
	}
L22:
	;
	goto L21
L23:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 4)))
	if v91 == int32(0) {
		goto L15
	} else {
		goto L24
	}
L24:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 56, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v94) {
		goto L15
	} else {
		goto L25
	}
L25:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 60, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v97) {
		goto L15
	} else {
		goto L26
	}
L26:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 64, 4)))
	if v100 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 68, 4)))
	if v101 != 0 {
		goto L15
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 76, 4)))
	if v102 == int32(0) {
		goto L15
	} else {
		goto L31
	}
L30:
	;
	goto L29
L31:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 84, 4)))
	if v105 != 0 {
		goto L9
	} else {
		goto L32
	}
L32:
	;
	goto L15
L33:
	;
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
	if v131 == int32(48) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	v135 = int32(0)
	goto L35
L35:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 36, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 28, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4)))
	if v127 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L36:
	;
	v134 = v126
	goto L38
L37:
	;
	v134 = int32(0)
	goto L38
L38:
	;
	v135 = v134
	goto L35
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v137
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v138
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v139
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v140
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v135 + v136
	v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8))) = v165
	base.Simd_p_fx429(m, v28, l0)
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v175
	v177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 84, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = v177
	v180 = v157 & int64(4294967295)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v180 | v156<<(uint(int64(32))%64)
	if base.I32_wrap_i64(v118) == int32(0) {
		goto L48
	} else {
		goto L49
	}
L40:
	;
	v143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 8)))
	v156 = int64(base.Ui64(v143) >> (uint(int64(32)) % 64))
	v157 = v143
	goto L39
L41:
	;
	goto L42
L42:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
	if v146 == int32(0) {
		v156 = v125
		v157 = v123
		goto L39
	} else {
		goto L43
	}
L43:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
	if v150 == v126+v127 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v153 = v146
	goto L46
L45:
	;
	v153 = int32(0)
	goto L46
L46:
	;
	v156 = base.I64_extend_i32_u(v153 + v126)
	v157 = v123
	goto L39
L47:
	;
	m.G0 = v25 + int32(272)
	return l0
L48:
	;
	v218 = m.G0
	v220 = v218 - int32(80)
	m.G0 = v220
	v223 = v25 + int32(176)
	v224 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 8, 1))) = uint8(v224)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 8))) = int64(0)
	v229 = l1 + int32(16)
	goto L72
L49:
	;
	if v121&int64(4294967295) == int64(0) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	if v180 == int64(0) {
		goto L48
	} else {
		goto L51
	}
L51:
	;
	if base.Ui32(int32(1)) < base.Ui32(v140) {
		goto L48
	} else {
		goto L52
	}
L52:
	;
	if base.Ui32(int32(1)) < base.Ui32(v139) {
		goto L48
	} else {
		goto L53
	}
L53:
	;
	if v137 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v199 = v138
	goto L56
L55:
	;
	v199 = int32(0)
	goto L56
L56:
	;
	if v199 != 0 {
		goto L48
	} else {
		goto L57
	}
L57:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v200 == int32(0) {
		goto L48
	} else {
		goto L58
	}
L58:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v203 == int32(0) {
		goto L48
	} else {
		goto L59
	}
L59:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v206) {
		goto L48
	} else {
		goto L60
	}
L60:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v209) {
		goto L48
	} else {
		goto L61
	}
L61:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v212 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v213 != 0 {
		goto L48
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v214 == int32(0) {
		goto L48
	} else {
		goto L66
	}
L65:
	;
	goto L64
L66:
	;
	if base.I32_wrap_i64(v177) != 0 {
		goto L47
	} else {
		goto L67
	}
L67:
	;
	goto L48
L68:
	;
	base.MemoryCopy(m, v625, v220, int32(80))
	if v628&int32(1) != 0 {
		goto L200
	} else {
		goto L201
	}
L69:
	;
	base.MemoryFill(m, v220, int32(0), int32(80))
	v624 = v616
	v625 = v617
	v628 = v620
	goto L68
L70:
	;
	v307 = v25 + int32(188)
	if v274&int32(1) != 0 {
		v616 = v276
		v617 = v307
		v620 = v274
		goto L69
	} else {
		goto L92
	}
L71:
	;
	v616 = v303
	v617 = v25 + int32(188)
	v620 = v302
	goto L69
L72:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v254 != 0 {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	v293 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v293)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 8, 1))) = uint8(v293)
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 4, 4)))
	v302 = v293
	v303 = v298
	goto L71
L74:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
	if v281 == int32(0) {
		goto L85
	} else {
		goto L86
	}
L75:
	;
	v255 = int32(0)
	goto L77
L76:
	;
	v255 = v253
	goto L77
L77:
	;
	if base.B2i32(v255 != int32(66))&base.B2i32(v255 != int32(36)) == int32(0) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m, v220, l1)
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L7
	} else {
		goto L81
	}
L79:
	;
	v274 = v254
	goto L80
L80:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 8, 1))) = uint8(v274)
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 4, 4)))
	v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v277 != 0 {
		goto L70
	} else {
		goto L83
	}
L81:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 8, 4))) = v268
	v270 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 8))) = v270
	if v253 != 0 {
		goto L74
	} else {
		goto L82
	}
L82:
	;
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	v274 = v272
	goto L80
L83:
	;
	if v276 != 0 {
		goto L70
	} else {
		goto L84
	}
L84:
	;
	v278 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 8))) = v278
	v302 = v274
	v303 = int32(0)
	goto L71
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4))) = v264
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 4, 4))) = v263
	goto L72
L86:
	;
	goto L87
L87:
	;
	if v263 == int32(0) {
		goto L72
	} else {
		goto L88
	}
L88:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 4, 4)))
	if v264 == v281+v288 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 4, 4))) = v263 + v288
	goto L72
L90:
	;
	goto L91
L91:
	;
	goto L73
L92:
	;
	if v276 == int32(0) {
		v616 = v276
		v617 = v307
		v620 = v274
		goto L69
	} else {
		goto L93
	}
L93:
	;
	v312 = m.G0
	v313 = int32(96)
	v314 = v312 - v313
	m.G0 = v314
	v316 = m.G0
	v318 = v316 - v313
	m.G0 = v318
	v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v320 != 0 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 8, 4))) = v341
	v343 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 80, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 8))) = v343
	v346 = v314 + int32(12)
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 8, 4)))
	if v347 == int32(0) {
		goto L100
	} else {
		goto L101
	}
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 88, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 80, 8))) = int64(0)
	goto L94
L96:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v321&int32(-2) != int32(262) {
		goto L95
	} else {
		goto L97
	}
L97:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 88, 4))) = v326
	v328 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 80, 8))) = v328
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m, v318, l1)
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		goto L7
	} else {
		goto L98
	}
L98:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v333
	v335 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v335
	goto L94
L99:
	;
	m.G0 = v318 + int32(96)
	v400 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 8)))
	v402 = int64(base.Ui64(v400) >> (uint(int64(32)) % 64))
	v403 = base.I32_wrap_i64(v402)
	v404 = base.I32_wrap_i64(v400)
	if v402 == int64(0) {
		goto L123
	} else {
		goto L124
	}
L100:
	;
	base.MemoryFill(m, v346, int32(0), int32(80))
	goto L99
L101:
	;
	goto L102
L102:
	;
	v353 = F__ZN16Parser_templates3OPTI6ParserNS_4OR2CIS1_NS_13OR_CONTAINER2IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENS_4AND2IS1_NS2_IS1_NS3_IS1_S5_NS1_7IntegerENS1_8FractionEEENS8_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsES9_EENS1_15Integer_elementELN9Tokenizer7TokenIDE0ELm1EEENS0_IS1_NS2_IS1_NS_13OR_CONTAINER3IS1_SA_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSA_34pDVCLU_signature_Opt_Fraction_bodyENSA_24pDV_Opt_Postfix_currencyEEEEEEESR_EENS0_IS1_NS_11TokenParserIS1_LSI_265EEEEEEESX_EEEC2EPS1_(m, v318, l1)
	mBase = m.M
	v354 = m.ExcPending
	if v354 != 0 {
		goto L7
	} else {
		goto L103
	}
L103:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 8, 4)))
	base.MemoryCopy(m, v346, v353, int32(80))
	if v355 == int32(0) {
		goto L99
	} else {
		goto L104
	}
L104:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4)))
	if v360 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v389 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v389)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 8))) = int64(0)
	goto L99
L106:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 20, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v363) {
		goto L105
	} else {
		goto L107
	}
L107:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 24, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v366) {
		goto L105
	} else {
		goto L108
	}
L108:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 28, 4)))
	if v369 != 0 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 32, 4)))
	if v370 != 0 {
		goto L105
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 40, 4)))
	if v371 == int32(0) {
		goto L105
	} else {
		goto L113
	}
L112:
	;
	goto L111
L113:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 48, 4)))
	if v374 == int32(0) {
		goto L105
	} else {
		goto L114
	}
L114:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 56, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v377) {
		goto L105
	} else {
		goto L115
	}
L115:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 60, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v380) {
		goto L105
	} else {
		goto L116
	}
L116:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 64, 4)))
	if v383 != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 68, 4)))
	if v384 != 0 {
		goto L105
	} else {
		goto L120
	}
L118:
	;
	goto L119
L119:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 76, 4)))
	if v385 == int32(0) {
		goto L105
	} else {
		goto L121
	}
L120:
	;
	goto L119
L121:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 84, 4)))
	if v388 != 0 {
		goto L99
	} else {
		goto L122
	}
L122:
	;
	goto L105
L123:
	;
	v413 = int32(0)
	goto L125
L124:
	;
	v409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 1))))
	if v409 == int32(48) {
		goto L126
	} else {
		goto L127
	}
L125:
	;
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 36, 4)))
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 32, 4)))
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 28, 4)))
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 24, 4)))
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 20, 4)))
	if v404 == int32(0) {
		goto L130
	} else {
		goto L131
	}
L126:
	;
	v412 = v403
	goto L128
L127:
	;
	v412 = int32(0)
	goto L128
L128:
	;
	v413 = v412
	goto L125
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 20, 4))) = v415
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 16, 4))) = v416
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 12, 4))) = v417
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 8, 4))) = v418
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 24, 4))) = v413 + v414
	v443 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 28, 8))) = v443
	base.Simd_p_fx300(m, v314, v220)
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 68, 4))) = v453
	v455 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 84, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 72, 8))) = v455
	v458 = v435 & int64(4294967295)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 8))) = v458 | v434<<(uint(int64(32))%64)
	if v458 == int64(0) {
		goto L138
	} else {
		goto L139
	}
L130:
	;
	v421 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 12, 8)))
	v434 = int64(base.Ui64(v421) >> (uint(int64(32)) % 64))
	v435 = v421
	goto L129
L131:
	;
	goto L132
L132:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 16, 4)))
	if v424 == int32(0) {
		v434 = v402
		v435 = v400
		goto L129
	} else {
		goto L133
	}
L133:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 12, 4)))
	if v428 == v403+v404 {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v431 = v424
	goto L136
L135:
	;
	v431 = int32(0)
	goto L136
L136:
	;
	v434 = base.I64_extend_i32_u(v431 + v403)
	v435 = v400
	goto L129
L137:
	;
	m.G0 = v314 + int32(96)
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
	if v522 != 0 {
		goto L161
	} else {
		goto L162
	}
L138:
	;
	v489 = F__ZN16Parser_templates4OR2CI6ParserNS_13OR_CONTAINER3IS1_NS1_8FractionENS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENS3_34pDVCLU_signature_Opt_Fraction_bodyENS3_24pDV_Opt_Postfix_currencyEEC2EPS1_(m, v314, l1)
	mBase = m.M
	v490 = m.ExcPending
	if v490 != 0 {
		goto L7
	} else {
		goto L156
	}
L139:
	;
	if base.Ui32(int32(1)) < base.Ui32(v418) {
		goto L138
	} else {
		goto L140
	}
L140:
	;
	if base.Ui32(int32(1)) < base.Ui32(v417) {
		goto L138
	} else {
		goto L141
	}
L141:
	;
	if v415 != 0 {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v470 = v416
	goto L144
L143:
	;
	v470 = int32(0)
	goto L144
L144:
	;
	if v470 != 0 {
		goto L138
	} else {
		goto L145
	}
L145:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 28, 4)))
	if v471 == int32(0) {
		goto L138
	} else {
		goto L146
	}
L146:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 36, 4)))
	if v474 == int32(0) {
		goto L138
	} else {
		goto L147
	}
L147:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 44, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v477) {
		goto L138
	} else {
		goto L148
	}
L148:
	;
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 48, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v480) {
		goto L138
	} else {
		goto L149
	}
L149:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 52, 4)))
	if v483 != 0 {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 56, 4)))
	if v484 != 0 {
		goto L138
	} else {
		goto L153
	}
L151:
	;
	goto L152
L152:
	;
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 64, 4)))
	if v485 == int32(0) {
		goto L138
	} else {
		goto L154
	}
L153:
	;
	goto L152
L154:
	;
	if base.I32_wrap_i64(v455) != 0 {
		goto L137
	} else {
		goto L155
	}
L155:
	;
	goto L138
L156:
	;
	v491 = int32(8)
	v492 = v220 + v491
	v493, v493__h = 0x0, 0x0
	v494 = int32(0)
	base.Simd_p_v128_store(m, v492, v494, v493, v493__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 16, 4))) = v494
	v499 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 8))) = v499
	v502 = v220 + int32(28)
	v503 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 0, 8))) = v503
	v509 = int32(24)
	base.Simd_p_fx332(m, v489, v502)
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 40, 4))) = v513
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 72, 8))) = v499
	goto L137
L157:
	;
	v614 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 8, 1))))
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 4, 4)))
	v624 = v615
	v625 = v307
	v628 = v614
	goto L68
L158:
	;
	if base.Ui32(int32(1)) < base.Ui32(v579) {
		goto L157
	} else {
		goto L184
	}
L159:
	;
	v576 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v576 != int32(1) {
		goto L157
	} else {
		goto L183
	}
L160:
	;
	v558 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))))
	v560 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 8))) = v560
	v562, v562__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v220, int32(8), v562, v562__h)
	v565 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 24, 4))) = v565
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 36, 8))) = v558
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 28, 8))) = v558
	base.Simd_p_v128_store(m, v220, int32(44), v562, v562__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 60, 4))) = v565
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 72, 8))) = v560
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 64, 8))) = v558
	goto L157
L161:
	;
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 8, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v523) {
		goto L164
	} else {
		goto L165
	}
L162:
	;
	goto L163
L163:
	;
	v555 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v555 != 0 {
		goto L157
	} else {
		goto L182
	}
L164:
	;
	v550 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v550 == int32(0) {
		goto L160
	} else {
		goto L181
	}
L165:
	;
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 12, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v526) {
		goto L164
	} else {
		goto L166
	}
L166:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 16, 4)))
	if v529 != 0 {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 20, 4)))
	if v530 != 0 {
		goto L164
	} else {
		goto L170
	}
L168:
	;
	goto L169
L169:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 28, 4)))
	if v531 == int32(0) {
		goto L164
	} else {
		goto L171
	}
L170:
	;
	goto L169
L171:
	;
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 36, 4)))
	if v534 == int32(0) {
		goto L164
	} else {
		goto L172
	}
L172:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 44, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v537) {
		goto L164
	} else {
		goto L173
	}
L173:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 48, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v540) {
		goto L164
	} else {
		goto L174
	}
L174:
	;
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 52, 4)))
	if v543 != 0 {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 56, 4)))
	if v544 != 0 {
		goto L164
	} else {
		goto L178
	}
L176:
	;
	goto L177
L177:
	;
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 64, 4)))
	if v545 == int32(0) {
		goto L164
	} else {
		goto L179
	}
L178:
	;
	goto L177
L179:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 72, 4)))
	if v548 != 0 {
		goto L159
	} else {
		goto L180
	}
L180:
	;
	goto L164
L181:
	;
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 12, 4)))
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 8, 4)))
	v579 = v554
	v580 = v553
	goto L158
L182:
	;
	goto L160
L183:
	;
	v579 = v523
	v580 = v526
	goto L158
L184:
	;
	if base.Ui32(int32(1)) < base.Ui32(v580) {
		goto L157
	} else {
		goto L185
	}
L185:
	;
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 16, 4)))
	if v585 != 0 {
		goto L186
	} else {
		goto L187
	}
L186:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 20, 4)))
	if v586 != 0 {
		goto L157
	} else {
		goto L189
	}
L187:
	;
	goto L188
L188:
	;
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 28, 4)))
	if v587 == int32(0) {
		goto L157
	} else {
		goto L190
	}
L189:
	;
	goto L188
L190:
	;
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 36, 4)))
	if v590 == int32(0) {
		goto L157
	} else {
		goto L191
	}
L191:
	;
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 44, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v593) {
		goto L157
	} else {
		goto L192
	}
L192:
	;
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 48, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v596) {
		goto L157
	} else {
		goto L193
	}
L193:
	;
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 52, 4)))
	if v599 != 0 {
		goto L194
	} else {
		goto L195
	}
L194:
	;
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 56, 4)))
	if v600 != 0 {
		goto L157
	} else {
		goto L197
	}
L195:
	;
	goto L196
L196:
	;
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 64, 4)))
	if v601 == int32(0) {
		goto L157
	} else {
		goto L198
	}
L197:
	;
	goto L196
L198:
	;
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 72, 4)))
	if v604 == int32(0) {
		goto L157
	} else {
		goto L199
	}
L199:
	;
	base.MemoryFill(m, v220, int32(0), int32(80))
	goto L157
L200:
	;
	v680 = int32(80)
	m.G0 = v220 + v680
	v683 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v683
	v686 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v686
	v689 = l0 + int32(16)
	base.MemoryCopy(m, v689, v25+int32(188), v680)
	if base.I32_wrap_i64(v686) == int32(0) {
		goto L221
	} else {
		goto L222
	}
L201:
	;
	if v624 == int32(0) {
		goto L200
	} else {
		goto L202
	}
L202:
	;
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 0, 4)))
	if v645 == int32(0) {
		goto L203
	} else {
		goto L204
	}
L203:
	;
	v674 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v674)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 8, 1))) = uint8(v674)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 8))) = int64(0)
	goto L200
L204:
	;
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 20, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v648) {
		goto L203
	} else {
		goto L205
	}
L205:
	;
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 24, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v651) {
		goto L203
	} else {
		goto L206
	}
L206:
	;
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 28, 4)))
	if v654 != 0 {
		goto L207
	} else {
		goto L208
	}
L207:
	;
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 32, 4)))
	if v655 != 0 {
		goto L203
	} else {
		goto L210
	}
L208:
	;
	goto L209
L209:
	;
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 40, 4)))
	if v656 == int32(0) {
		goto L203
	} else {
		goto L211
	}
L210:
	;
	goto L209
L211:
	;
	v659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 48, 4)))
	if v659 == int32(0) {
		goto L203
	} else {
		goto L212
	}
L212:
	;
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 56, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v662) {
		goto L203
	} else {
		goto L213
	}
L213:
	;
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 60, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v665) {
		goto L203
	} else {
		goto L214
	}
L214:
	;
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 64, 4)))
	if v668 != 0 {
		goto L215
	} else {
		goto L216
	}
L215:
	;
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 68, 4)))
	if v669 != 0 {
		goto L203
	} else {
		goto L218
	}
L216:
	;
	goto L217
L217:
	;
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 76, 4)))
	if v670 == int32(0) {
		goto L203
	} else {
		goto L219
	}
L218:
	;
	goto L217
L219:
	;
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 84, 4)))
	if v673 != 0 {
		goto L200
	} else {
		goto L220
	}
L220:
	;
	goto L203
L221:
	;
	v731 = v25 + int32(72)
	v732 = m.G0
	v734 = v732 - int32(112)
	m.G0 = v734
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v738 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v738 != 0 {
		goto L243
	} else {
		goto L244
	}
L222:
	;
	if v683&int64(4294967295) == int64(0) {
		goto L221
	} else {
		goto L223
	}
L223:
	;
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v701 == int32(0) {
		goto L221
	} else {
		goto L224
	}
L224:
	;
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v704) {
		goto L221
	} else {
		goto L225
	}
L225:
	;
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v707) {
		goto L221
	} else {
		goto L226
	}
L226:
	;
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v710 != 0 {
		goto L227
	} else {
		goto L228
	}
L227:
	;
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v711 != 0 {
		goto L221
	} else {
		goto L230
	}
L228:
	;
	goto L229
L229:
	;
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v712 == int32(0) {
		goto L221
	} else {
		goto L231
	}
L230:
	;
	goto L229
L231:
	;
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v715 == int32(0) {
		goto L221
	} else {
		goto L232
	}
L232:
	;
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v718) {
		goto L221
	} else {
		goto L233
	}
L233:
	;
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v721) {
		goto L221
	} else {
		goto L234
	}
L234:
	;
	v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v724 != 0 {
		goto L235
	} else {
		goto L236
	}
L235:
	;
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v725 != 0 {
		goto L221
	} else {
		goto L238
	}
L236:
	;
	goto L237
L237:
	;
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v726 == int32(0) {
		goto L221
	} else {
		goto L239
	}
L238:
	;
	goto L237
L239:
	;
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v729 != 0 {
		goto L47
	} else {
		goto L240
	}
L240:
	;
	goto L221
L241:
	;
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v734)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 8, 4))) = v767
	v769 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v734)), 96, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 0, 8))) = v769
	v772 = v25 + int32(84)
	v773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 8, 4)))
	if v773 == int32(0) {
		goto L250
	} else {
		goto L251
	}
L242:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v734)), 104, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v734)), 96, 8))) = int64(0)
	goto L241
L243:
	;
	v739 = int32(0)
	goto L245
L244:
	;
	v739 = v737
	goto L245
L245:
	;
	v741 = v739 - int32(67)
	if base.Ui32(int32(18)) < base.Ui32(v741) {
		goto L242
	} else {
		goto L246
	}
L246:
	;
	if int32(1)<<(uint(v741)%32)&int32(262657) == int32(0) {
		goto L242
	} else {
		goto L247
	}
L247:
	;
	v750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v734)), 104, 4))) = v750
	v752 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v734)), 96, 8))) = v752
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m, v734+int32(8), l1)
	mBase = m.M
	v758 = m.ExcPending
	if v758 != 0 {
		goto L7
	} else {
		goto L248
	}
L248:
	;
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v734)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v759
	v761 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v734)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v761
	goto L241
L249:
	;
	m.G0 = v734 + int32(112)
	v1188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 12, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v1188
	v1190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v1190
	base.MemoryCopy(m, v689, v25+int32(92), int32(80))
	if base.I32_wrap_i64(v1190) == int32(0) {
		goto L414
	} else {
		goto L415
	}
L250:
	;
	base.MemoryFill(m, v772, int32(0), int32(88))
	goto L249
L251:
	;
	goto L252
L252:
	;
	v780 = v734 + int32(8)
	v781 = m.G0
	v783 = v781 - int32(96)
	m.G0 = v783
	v785 = F__ZN16Parser_templates4OR2CI6ParserNS_10CONTAINER1IS1_NS1_16Approximate_tailENS1_11ApproximateEEENS_4AND2IS1_NS1_14Zeros_or_ninesENS_3OPTIS1_NS0_IS1_NS_13OR_CONTAINER2IS1_S3_NS1_12Decimal_tailENS1_4EEEEEEENS6_IS1_NS0_IS1_NS9_IS1_SA_NS1_7IntegerENS1_8FractionEEENS6_IS1_NS_4LISTIS1_NS2_IS1_NS1_6DigitsESD_EENS1_15Integer_elementELN9Tokenizer7TokenIDE0ELm1EEENS8_IS1_NS6_IS1_NS1_22Fraction_pDV_signatureENSG_IS1_NS2_IS1_SH_NS1_13Fraction_bodyEEENS1_18Fractional_elementELSL_0ELm0EEEEEEEEENSE_3pDVEEENS8_IS1_NS_11TokenParserIS1_LSL_265EEEEEEESZ_EEEEEESV_EC2EPS1_(m, v783, l1)
	mBase = m.M
	v786 = m.ExcPending
	if v786 != 0 {
		goto L7
	} else {
		goto L254
	}
L253:
	;
	v1131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 8, 4)))
	base.MemoryCopy(m, v772, v780, int32(88))
	if v1131 == int32(0) {
		goto L249
	} else {
		goto L394
	}
L254:
	;
	v788 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 0, 8))) = v788
	v791 = v734 + int32(16)
	base.MemoryCopy(m, v791, v785, int32(80))
	if base.I32_wrap_i64(v788) == int32(0) {
		goto L256
	} else {
		goto L257
	}
L255:
	;
	m.G0 = v783 + int32(96)
	v1025 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 0, 4)))
	if v1025 == int32(0) {
		goto L354
	} else {
		goto L355
	}
L256:
	;
	v826 = m.G0
	v828 = v826 - int32(96)
	m.G0 = v828
	v830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v830 == int32(66) {
		goto L277
	} else {
		goto L278
	}
L257:
	;
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 8, 4)))
	if v797 == int32(0) {
		goto L256
	} else {
		goto L258
	}
L258:
	;
	v800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 16, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v800) {
		goto L256
	} else {
		goto L259
	}
L259:
	;
	v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 20, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v803) {
		goto L256
	} else {
		goto L260
	}
L260:
	;
	v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 24, 4)))
	if v806 != 0 {
		goto L261
	} else {
		goto L262
	}
L261:
	;
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 28, 4)))
	if v807 != 0 {
		goto L256
	} else {
		goto L264
	}
L262:
	;
	goto L263
L263:
	;
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 36, 4)))
	if v808 == int32(0) {
		goto L256
	} else {
		goto L265
	}
L264:
	;
	goto L263
L265:
	;
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 44, 4)))
	if v811 == int32(0) {
		goto L256
	} else {
		goto L266
	}
L266:
	;
	v814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 52, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v814) {
		goto L256
	} else {
		goto L267
	}
L267:
	;
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 56, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v817) {
		goto L256
	} else {
		goto L268
	}
L268:
	;
	v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 60, 4)))
	if v820 != 0 {
		goto L269
	} else {
		goto L270
	}
L269:
	;
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 64, 4)))
	if v821 != 0 {
		goto L256
	} else {
		goto L272
	}
L270:
	;
	goto L271
L271:
	;
	v822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 72, 4)))
	if v822 == int32(0) {
		goto L256
	} else {
		goto L273
	}
L272:
	;
	goto L271
L273:
	;
	v825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 80, 4)))
	if v825 != 0 {
		goto L255
	} else {
		goto L274
	}
L274:
	;
	goto L256
L275:
	;
	v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v828)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 8, 4))) = v853
	v855 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v828)), 80, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 0, 8))) = v855
	v858 = v783 + int32(12)
	v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 8, 4)))
	if v859 == int32(0) {
		goto L283
	} else {
		goto L284
	}
L276:
	;
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v828)), 88, 4))) = v842
	v844 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v828)), 80, 8))) = v844
	v846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m, v828, l1)
	mBase = m.M
	v848 = m.ExcPending
	if v848 != 0 {
		goto L7
	} else {
		goto L281
	}
L277:
	;
	v833 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v833&int32(1) == int32(0) {
		goto L276
	} else {
		goto L280
	}
L278:
	;
	goto L279
L279:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v828)), 88, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v828)), 80, 8))) = int64(0)
	goto L275
L280:
	;
	goto L279
L281:
	;
	v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v828)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v849
	v851 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v828)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v851
	goto L275
L282:
	;
	m.G0 = v828 + int32(96)
	v1009 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 0, 8))) = v1009
	base.MemoryCopy(m, v791, v783+int32(12), int32(80))
	goto L255
L283:
	;
	base.MemoryFill(m, v858, int32(0), int32(80))
	goto L282
L284:
	;
	goto L285
L285:
	;
	v865 = F__ZN16Parser_templates4OR2CI6ParserNS_10CONTAINER1IS1_NS1_16Approximate_tailENS1_11ApproximateEEENS_4AND2IS1_NS1_14Zeros_or_ninesENS_3OPTIS1_NS0_IS1_NS_13OR_CONTAINER2IS1_S3_NS1_12Decimal_tailENS1_4EEEEEEENS6_IS1_NS0_IS1_NS9_IS1_SA_NS1_7IntegerENS1_8FractionEEENS6_IS1_NS_4LISTIS1_NS2_IS1_NS1_6DigitsESD_EENS1_15Integer_elementELN9Tokenizer7TokenIDE0ELm1EEENS8_IS1_NS6_IS1_NS1_22Fraction_pDV_signatureENSG_IS1_NS2_IS1_SH_NS1_13Fraction_bodyEEENS1_18Fractional_elementELSL_0ELm0EEEEEEEEENSE_3pDVEEENS8_IS1_NS_11TokenParserIS1_LSL_265EEEEEEESZ_EEEEEESV_EC2EPS1_(m, v828, l1)
	mBase = m.M
	v866 = m.ExcPending
	if v866 != 0 {
		goto L7
	} else {
		goto L291
	}
L286:
	;
	v961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 8, 4)))
	base.MemoryCopy(m, v858, v865, int32(80))
	if v961 == int32(0) {
		goto L282
	} else {
		goto L331
	}
L287:
	;
	goto L286
L288:
	;
	if base.Ui32(int32(1)) < base.Ui32(v925) {
		goto L287
	} else {
		goto L315
	}
L289:
	;
	v921 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v921 != int32(1) {
		goto L287
	} else {
		goto L314
	}
L290:
	;
	v903 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))))
	v905 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 0, 8))) = v905
	v907, v907__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v865, int32(8), v907, v907__h)
	v910 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 24, 4))) = v910
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 36, 8))) = v903
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 28, 8))) = v903
	base.Simd_p_v128_store(m, v865, int32(44), v907, v907__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 60, 4))) = v910
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 72, 8))) = v905
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 64, 8))) = v903
	goto L286
L291:
	;
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 0, 4)))
	if v867 != 0 {
		goto L292
	} else {
		goto L293
	}
L292:
	;
	v868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 8, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v868) {
		goto L295
	} else {
		goto L296
	}
L293:
	;
	goto L294
L294:
	;
	v900 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v900 != 0 {
		goto L287
	} else {
		goto L313
	}
L295:
	;
	v895 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v895 == int32(0) {
		goto L290
	} else {
		goto L312
	}
L296:
	;
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 12, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v871) {
		goto L295
	} else {
		goto L297
	}
L297:
	;
	v874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 16, 4)))
	if v874 != 0 {
		goto L298
	} else {
		goto L299
	}
L298:
	;
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 20, 4)))
	if v875 != 0 {
		goto L295
	} else {
		goto L301
	}
L299:
	;
	goto L300
L300:
	;
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 28, 4)))
	if v876 == int32(0) {
		goto L295
	} else {
		goto L302
	}
L301:
	;
	goto L300
L302:
	;
	v879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 36, 4)))
	if v879 == int32(0) {
		goto L295
	} else {
		goto L303
	}
L303:
	;
	v882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 44, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v882) {
		goto L295
	} else {
		goto L304
	}
L304:
	;
	v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 48, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v885) {
		goto L295
	} else {
		goto L305
	}
L305:
	;
	v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 52, 4)))
	if v888 != 0 {
		goto L306
	} else {
		goto L307
	}
L306:
	;
	v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 56, 4)))
	if v889 != 0 {
		goto L295
	} else {
		goto L309
	}
L307:
	;
	goto L308
L308:
	;
	v890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 64, 4)))
	if v890 == int32(0) {
		goto L295
	} else {
		goto L310
	}
L309:
	;
	goto L308
L310:
	;
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 72, 4)))
	if v893 != 0 {
		goto L289
	} else {
		goto L311
	}
L311:
	;
	goto L295
L312:
	;
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 12, 4)))
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 8, 4)))
	v924 = v898
	v925 = v899
	goto L288
L313:
	;
	goto L290
L314:
	;
	v924 = v871
	v925 = v868
	goto L288
L315:
	;
	if base.Ui32(int32(1)) < base.Ui32(v924) {
		goto L287
	} else {
		goto L316
	}
L316:
	;
	v930 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 16, 4)))
	if v930 != 0 {
		goto L317
	} else {
		goto L318
	}
L317:
	;
	v931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 20, 4)))
	if v931 != 0 {
		goto L287
	} else {
		goto L320
	}
L318:
	;
	goto L319
L319:
	;
	v932 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 28, 4)))
	if v932 == int32(0) {
		goto L287
	} else {
		goto L321
	}
L320:
	;
	goto L319
L321:
	;
	v935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 36, 4)))
	if v935 == int32(0) {
		goto L287
	} else {
		goto L322
	}
L322:
	;
	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 44, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v938) {
		goto L287
	} else {
		goto L323
	}
L323:
	;
	v941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 48, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v941) {
		goto L287
	} else {
		goto L324
	}
L324:
	;
	v944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 52, 4)))
	if v944 != 0 {
		goto L325
	} else {
		goto L326
	}
L325:
	;
	v945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 56, 4)))
	if v945 != 0 {
		goto L287
	} else {
		goto L328
	}
L326:
	;
	goto L327
L327:
	;
	v946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 64, 4)))
	if v946 == int32(0) {
		goto L287
	} else {
		goto L329
	}
L328:
	;
	goto L327
L329:
	;
	v949 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 72, 4)))
	if v949 == int32(0) {
		goto L287
	} else {
		goto L330
	}
L330:
	;
	base.MemoryFill(m, v865, int32(0), int32(80))
	goto L287
L331:
	;
	v966 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 0, 4)))
	if v966 == int32(0) {
		goto L332
	} else {
		goto L333
	}
L332:
	;
	v995 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v995)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 0, 8))) = int64(0)
	goto L282
L333:
	;
	v969 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 20, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v969) {
		goto L332
	} else {
		goto L334
	}
L334:
	;
	v972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 24, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v972) {
		goto L332
	} else {
		goto L335
	}
L335:
	;
	v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 28, 4)))
	if v975 != 0 {
		goto L336
	} else {
		goto L337
	}
L336:
	;
	v976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 32, 4)))
	if v976 != 0 {
		goto L332
	} else {
		goto L339
	}
L337:
	;
	goto L338
L338:
	;
	v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 40, 4)))
	if v977 == int32(0) {
		goto L332
	} else {
		goto L340
	}
L339:
	;
	goto L338
L340:
	;
	v980 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 48, 4)))
	if v980 == int32(0) {
		goto L332
	} else {
		goto L341
	}
L341:
	;
	v983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 56, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v983) {
		goto L332
	} else {
		goto L342
	}
L342:
	;
	v986 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 60, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v986) {
		goto L332
	} else {
		goto L343
	}
L343:
	;
	v989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 64, 4)))
	if v989 != 0 {
		goto L344
	} else {
		goto L345
	}
L344:
	;
	v990 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 68, 4)))
	if v990 != 0 {
		goto L332
	} else {
		goto L347
	}
L345:
	;
	goto L346
L346:
	;
	v991 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 76, 4)))
	if v991 == int32(0) {
		goto L332
	} else {
		goto L348
	}
L347:
	;
	goto L346
L348:
	;
	v994 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 84, 4)))
	if v994 != 0 {
		goto L282
	} else {
		goto L349
	}
L349:
	;
	goto L332
L350:
	;
	goto L253
L351:
	;
	if base.Ui32(int32(1)) < base.Ui32(v1093) {
		goto L350
	} else {
		goto L378
	}
L352:
	;
	v1089 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v1089 != int32(1) {
		goto L350
	} else {
		goto L377
	}
L353:
	;
	v1070 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))))
	v1072 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 8, 8))) = v1072
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 0, 8))) = v1070
	v1075, v1075__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v780, int32(16), v1075, v1075__h)
	v1078 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 32, 4))) = v1078
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 44, 8))) = v1070
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 36, 8))) = v1070
	base.Simd_p_v128_store(m, v780, int32(52), v1075, v1075__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 68, 4))) = v1078
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 80, 8))) = v1072
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 72, 8))) = v1070
	goto L253
L354:
	;
	v1066 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v1066 != 0 {
		goto L350
	} else {
		goto L376
	}
L355:
	;
	v1028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 8, 4)))
	if v1028 == int32(0) {
		goto L354
	} else {
		goto L356
	}
L356:
	;
	v1031 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 16, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v1031) {
		goto L357
	} else {
		goto L358
	}
L357:
	;
	v1058 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v1058 == int32(0) {
		goto L353
	} else {
		goto L374
	}
L358:
	;
	v1034 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 20, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v1034) {
		goto L357
	} else {
		goto L359
	}
L359:
	;
	v1037 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 24, 4)))
	if v1037 != 0 {
		goto L360
	} else {
		goto L361
	}
L360:
	;
	v1038 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 28, 4)))
	if v1038 != 0 {
		goto L357
	} else {
		goto L363
	}
L361:
	;
	goto L362
L362:
	;
	v1039 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 36, 4)))
	if v1039 == int32(0) {
		goto L357
	} else {
		goto L364
	}
L363:
	;
	goto L362
L364:
	;
	v1042 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 44, 4)))
	if v1042 == int32(0) {
		goto L357
	} else {
		goto L365
	}
L365:
	;
	v1045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 52, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v1045) {
		goto L357
	} else {
		goto L366
	}
L366:
	;
	v1048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 56, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v1048) {
		goto L357
	} else {
		goto L367
	}
L367:
	;
	v1051 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 60, 4)))
	if v1051 != 0 {
		goto L368
	} else {
		goto L369
	}
L368:
	;
	v1052 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 64, 4)))
	if v1052 != 0 {
		goto L357
	} else {
		goto L371
	}
L369:
	;
	goto L370
L370:
	;
	v1053 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 72, 4)))
	if v1053 == int32(0) {
		goto L357
	} else {
		goto L372
	}
L371:
	;
	goto L370
L372:
	;
	v1056 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 80, 4)))
	if v1056 != 0 {
		goto L352
	} else {
		goto L373
	}
L373:
	;
	goto L357
L374:
	;
	if v1028 == int32(0) {
		goto L350
	} else {
		goto L375
	}
L375:
	;
	v1063 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 20, 4)))
	v1064 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 16, 4)))
	v1092 = v1063
	v1093 = v1064
	goto L351
L376:
	;
	goto L353
L377:
	;
	v1092 = v1034
	v1093 = v1031
	goto L351
L378:
	;
	if base.Ui32(int32(1)) < base.Ui32(v1092) {
		goto L350
	} else {
		goto L379
	}
L379:
	;
	v1098 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 24, 4)))
	if v1098 != 0 {
		goto L380
	} else {
		goto L381
	}
L380:
	;
	v1099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 28, 4)))
	if v1099 != 0 {
		goto L350
	} else {
		goto L383
	}
L381:
	;
	goto L382
L382:
	;
	v1100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 36, 4)))
	if v1100 == int32(0) {
		goto L350
	} else {
		goto L384
	}
L383:
	;
	goto L382
L384:
	;
	v1103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 44, 4)))
	if v1103 == int32(0) {
		goto L350
	} else {
		goto L385
	}
L385:
	;
	v1106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 52, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v1106) {
		goto L350
	} else {
		goto L386
	}
L386:
	;
	v1109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 56, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v1109) {
		goto L350
	} else {
		goto L387
	}
L387:
	;
	v1112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 60, 4)))
	if v1112 != 0 {
		goto L388
	} else {
		goto L389
	}
L388:
	;
	v1113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 64, 4)))
	if v1113 != 0 {
		goto L350
	} else {
		goto L391
	}
L389:
	;
	goto L390
L390:
	;
	v1114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 72, 4)))
	if v1114 == int32(0) {
		goto L350
	} else {
		goto L392
	}
L391:
	;
	goto L390
L392:
	;
	v1117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 80, 4)))
	if v1117 == int32(0) {
		goto L350
	} else {
		goto L393
	}
L393:
	;
	base.MemoryFill(m, v780, int32(0), int32(88))
	goto L350
L394:
	;
	v1136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 12, 4)))
	if v1136 == int32(0) {
		goto L395
	} else {
		goto L396
	}
L395:
	;
	v1168 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v1168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 0, 8))) = int64(0)
	goto L249
L396:
	;
	v1139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 20, 4)))
	if v1139 == int32(0) {
		goto L395
	} else {
		goto L397
	}
L397:
	;
	v1142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 28, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v1142) {
		goto L395
	} else {
		goto L398
	}
L398:
	;
	v1145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 32, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v1145) {
		goto L395
	} else {
		goto L399
	}
L399:
	;
	v1148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 36, 4)))
	if v1148 != 0 {
		goto L400
	} else {
		goto L401
	}
L400:
	;
	v1149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 40, 4)))
	if v1149 != 0 {
		goto L395
	} else {
		goto L403
	}
L401:
	;
	goto L402
L402:
	;
	v1150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 48, 4)))
	if v1150 == int32(0) {
		goto L395
	} else {
		goto L404
	}
L403:
	;
	goto L402
L404:
	;
	v1153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 56, 4)))
	if v1153 == int32(0) {
		goto L395
	} else {
		goto L405
	}
L405:
	;
	v1156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 64, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v1156) {
		goto L395
	} else {
		goto L406
	}
L406:
	;
	v1159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 68, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v1159) {
		goto L395
	} else {
		goto L407
	}
L407:
	;
	v1162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 72, 4)))
	if v1162 != 0 {
		goto L408
	} else {
		goto L409
	}
L408:
	;
	v1163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 76, 4)))
	if v1163 != 0 {
		goto L395
	} else {
		goto L411
	}
L409:
	;
	goto L410
L410:
	;
	v1164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 84, 4)))
	if v1164 == int32(0) {
		goto L395
	} else {
		goto L412
	}
L411:
	;
	goto L410
L412:
	;
	v1167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 92, 4)))
	if v1167 != 0 {
		goto L249
	} else {
		goto L413
	}
L413:
	;
	goto L395
L414:
	;
	v1232 = int32(0)
	v1236 = m.G0
	v1238 = v1236 - int32(16)
	m.G0 = v1238
	v1240 = F__ZN16Parser_templates4AND2I6ParserNS1_22Fraction_pDV_signatureENS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsENS1_13Fraction_bodyEEENS1_18Fractional_elementELN9Tokenizer7TokenIDE0ELm0EEEEC2EPS1_(m, v25, l1)
	mBase = m.M
	v1241 = m.ExcPending
	if v1241 != 0 {
		goto L7
	} else {
		goto L435
	}
L415:
	;
	if v1188&int64(4294967295) == int64(0) {
		goto L414
	} else {
		goto L416
	}
L416:
	;
	v1203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v1203 == int32(0) {
		goto L414
	} else {
		goto L417
	}
L417:
	;
	v1206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v1206) {
		goto L414
	} else {
		goto L418
	}
L418:
	;
	v1209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v1209) {
		goto L414
	} else {
		goto L419
	}
L419:
	;
	v1212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v1212 != 0 {
		goto L420
	} else {
		goto L421
	}
L420:
	;
	v1213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v1213 != 0 {
		goto L414
	} else {
		goto L423
	}
L421:
	;
	goto L422
L422:
	;
	v1214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v1214 == int32(0) {
		goto L414
	} else {
		goto L424
	}
L423:
	;
	goto L422
L424:
	;
	v1217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v1217 == int32(0) {
		goto L414
	} else {
		goto L425
	}
L425:
	;
	v1220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v1220) {
		goto L414
	} else {
		goto L426
	}
L426:
	;
	v1223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v1223) {
		goto L414
	} else {
		goto L427
	}
L427:
	;
	v1226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v1226 != 0 {
		goto L428
	} else {
		goto L429
	}
L428:
	;
	v1227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v1227 != 0 {
		goto L414
	} else {
		goto L431
	}
L429:
	;
	goto L430
L430:
	;
	v1228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v1228 == int32(0) {
		goto L414
	} else {
		goto L432
	}
L431:
	;
	goto L430
L432:
	;
	v1231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v1231 != 0 {
		goto L47
	} else {
		goto L433
	}
L433:
	;
	goto L414
L434:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240)), 52, 4))) = v1291
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240)), 48, 4))) = v1290
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240)), 44, 4))) = v1288
	v1295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240)), 8, 4)))
	if v1295 == int32(0) {
		v1354 = v1232
		goto L449
	} else {
		goto L450
	}
L435:
	;
	v1242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240)), 8, 4)))
	if v1242 != 0 {
		goto L436
	} else {
		goto L437
	}
L436:
	;
	v1244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240)), 40, 1))))
	if v1244&int32(1) != 0 {
		v1288 = v1232
		v1289 = v1232
		v1290 = v1232
		v1291 = int32(0)
		goto L434
	} else {
		goto L439
	}
L437:
	;
	v1281 = v1232
	goto L438
L438:
	;
	v1284 = int32(0)
	v1288 = v1281
	v1289 = v1284
	v1290 = v1284
	v1291 = v1284
	goto L434
L439:
	;
	v1247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	v1248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v1248 == int32(265) {
		goto L441
	} else {
		goto L442
	}
L440:
	;
	v1264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v1265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v1266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m, v1238+int32(4), l1)
	mBase = m.M
	v1270 = m.ExcPending
	if v1270 != 0 {
		goto L7
	} else {
		goto L446
	}
L441:
	;
	v1251 = int32(1)
	if v1247&v1251 == int32(0) {
		goto L440
	} else {
		goto L444
	}
L442:
	;
	goto L443
L443:
	;
	v1257 = int32(0)
	if v1247&int32(1) != 0 {
		v1288 = v1232
		v1289 = v1257
		v1290 = v1232
		v1291 = v1257
		goto L434
	} else {
		goto L445
	}
L444:
	;
	goto L443
L445:
	;
	v1261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v1262 = int32(1)
	v1288 = v1261
	v1289 = v1262
	v1290 = v1232
	v1291 = v1262
	goto L434
L446:
	;
	v1271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1238)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v1271
	v1273 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1238)), 4, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v1273
	v1276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v1276 != int32(1) {
		v1288 = v1265
		v1289 = v1251
		v1290 = v1264
		v1291 = int32(265)
		goto L434
	} else {
		goto L447
	}
L447:
	;
	v1281 = int32(0)
	goto L438
L448:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240)), 64, 4))) = v1359
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240)), 60, 4))) = v1361
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240)), 56, 4))) = v1360
	v1365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240)), 8, 4)))
	if v1365 == int32(0) {
		goto L469
	} else {
		goto L470
	}
L449:
	;
	v1356 = int32(0)
	v1359 = v1356
	v1360 = v1354
	v1361 = v1356
	goto L448
L450:
	;
	v1298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240)), 40, 1))))
	if v1298&int32(1) != 0 {
		v1354 = v1232
		goto L449
	} else {
		goto L451
	}
L451:
	;
	v1301 = int32(0)
	if v1289 == v1301 {
		v1359 = v1301
		v1360 = v1232
		v1361 = v1301
		goto L448
	} else {
		goto L452
	}
L452:
	;
	v1306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v1307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v1307 != 0 {
		goto L455
	} else {
		goto L456
	}
L453:
	;
	if v1336&int32(1) == int32(0) {
		v1359 = v1306
		v1360 = v1326
		v1361 = v1325
		goto L448
	} else {
		goto L468
	}
L454:
	;
	v1344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v1359 = int32(1)
	v1360 = v1344
	v1361 = int32(0)
	goto L448
L455:
	;
	v1308 = int32(0)
	goto L457
L456:
	;
	v1308 = v1306
	goto L457
L457:
	;
	v1310 = v1308 - int32(67)
	if int32(1)<<(uint(v1310)%32)&int32(262657) != 0 {
		goto L458
	} else {
		goto L459
	}
L458:
	;
	v1318 = base.B2i32(base.Ui32(v1310) <= base.Ui32(int32(18)))
	goto L460
L459:
	;
	v1318 = int32(0)
	goto L460
L460:
	;
	if v1318 == int32(0) {
		goto L461
	} else {
		goto L462
	}
L461:
	;
	v1321 = int32(0)
	if v1307 == v1321 {
		goto L454
	} else {
		goto L464
	}
L462:
	;
	goto L463
L463:
	;
	v1325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v1326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v1327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m, v1238+int32(4), l1)
	mBase = m.M
	v1331 = m.ExcPending
	if v1331 != 0 {
		goto L7
	} else {
		goto L465
	}
L464:
	;
	v1359 = v1321
	v1360 = v1232
	v1361 = v1321
	goto L448
L465:
	;
	v1332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1238)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v1332
	v1334 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1238)), 4, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v1334
	v1336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v1306 != 0 {
		goto L453
	} else {
		goto L466
	}
L466:
	;
	if v1336&int32(1) != 0 {
		v1359 = int32(0)
		v1360 = v1326
		v1361 = v1325
		goto L448
	} else {
		goto L467
	}
L467:
	;
	goto L454
L468:
	;
	v1354 = int32(0)
	goto L449
L469:
	;
	m.G0 = v1238 + int32(16)
	v1403 = l0 + int32(24)
	v1404 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1403)), 0, 8))) = v1404
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1403)), 8, 8))) = v1404
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1403)), 16, 4))) = int32(0)
	v1411 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v1411
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v1411
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v1411
	v1415 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8))) = v1415
	v1417 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240)), 12, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v1417
	base.Simd_p_fx430(m, v1240, l0)
	v1423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v1423
	v1425 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240)), 44, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = v1425
	v1427 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = v1427
	goto L47
L470:
	;
	v1368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240)), 40, 1))))
	if v1368&int32(1) != 0 {
		goto L469
	} else {
		goto L471
	}
L471:
	;
	v1371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240)), 52, 4)))
	if v1359 != 0 {
		goto L472
	} else {
		goto L473
	}
L472:
	;
	v1373 = v1371
	goto L474
L473:
	;
	v1373 = int32(0)
	goto L474
L474:
	;
	if v1373 != 0 {
		goto L469
	} else {
		goto L475
	}
L475:
	;
	v1374 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v1374)
	v1376 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240)), 32, 8))) = v1376
	v1378, v1378__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1240, int32(16), v1378, v1378__h)
	v1382 = int32(0)
	base.Simd_p_v128_store(m, v1240, v1382, v1378, v1378__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240)), 40, 1))) = uint8(v1374)
	v1387 = v1240 + int32(44)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1387)), 0, 8))) = v1376
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1387)), 8, 4))) = v1382
	v1393 = v1240 + int32(56)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 0, 8))) = v1376
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393)), 8, 4))) = v1382
	goto L469
}

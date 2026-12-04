package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN16Parser_templates4AND2I6ParserNS_3OPTIS1_NS_4OR4CIS1_NS_13OR_CONTAINER4IS1_NS1_6FormatENS1_12Format_flagsENS1_11Prefix_signENS1_26Currency_with_postfix_signENS1_9Format_TMEEENS3_IS1_NS_13OR_CONTAINER2IS1_S8_NS1_17Unsigned_currencyENS1_12Postfix_signEEENS_11TokenParserIS1_LN9Tokenizer7TokenIDE264EEENS0_IS1_NSF_IS1_LSH_262EEENS_4OR3CIS1_NSB_IS1_NS1_32Currency0_tail_with_postfix_signENS1_16Approximate_tailESD_EESI_NS0_IS1_NS_4OR2CIS1_NSB_IS1_SM_NS1_12Decimal_tailENS1_4EEEEEEENS0_IS1_NSO_IS1_NSB_IS1_SP_NS1_7IntegerENS1_8FractionEEENS0_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsESS_EENS1_15Integer_elementELSH_0ELm1EEENS2_IS1_NSO_IS1_NS_13OR_CONTAINER3IS1_ST_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENST_34pDVCLU_signature_Opt_Fraction_bodyENST_24pDV_Opt_Postfix_currencyEEEEEEES18_EENS2_IS1_NSF_IS1_LSH_265EEEEEEES1D_EENS2_IS1_NS_11TokenChoiceIS1_NS_16TokenChoiceCond3IS1_LSH_83ELSH_256ELSH_258EEEEEEEEES1K_EEEENS0_IS1_NS3_IS1_NS11_IS1_SC_NS1_15Prefix_currencyENS1_21Currency_prefix_flagsENS1_11ApproximateEEENS0_IS1_NSF_IS1_LSH_263EEENS2_IS1_S1F_EEEENS0_IS1_NSV_IS1_NSW_IS1_NS1_12LS_containerES1P_EENS1G_IS1_NS_16TokenChoiceCond2IS1_LSH_66ELSH_36EEEEELSH_0ELm1EEENS2_IS1_NSO_IS1_NSW_IS1_SM_S1Q_EENS0_IS1_NS1_14Zeros_or_ninesES1T_EES18_EEEEEENS0_IS1_NS1G_IS1_NS1O_4CondEEENS2_IS1_NSO_IS1_NSB_IS1_NS1_20LFlagged_approximateES1P_S1Q_EENSO_IS1_S21_NS0_IS1_S22_NS2_IS1_NSO_IS1_SR_NS0_IS1_NSO_IS1_SU_NS0_IS1_S10_NS2_IS1_NS0_IS1_NS1_22Fraction_pDV_signatureENSV_IS1_NSW_IS1_SX_S13_EENS1_18Fractional_elementELSH_0ELm0EEEEEEEEENST_3pDVEEES1D_EES1D_EEEEEES2I_EENS0_IS1_NSF_IS1_LSH_66EEENS2_IS1_S2O_EEEEEEEEEENS_4AND3IS1_S2I_S1D_NS2_IS1_NS1G_IS1_NS14_4CondEEEEEEEEES1K_EENS1_31Postfix_specific_sign_signatureEEENS0_IS1_NSF_IS1_LSH_257EEENS2_IS1_NSK_IS1_NS11_IS1_NS1_14Format_FM_tailES7_NS1_15Unsigned_formatESD_EENS1G_IS1_NS1H_IS1_LSH_259ELSH_260ELSH_261EEEEENS0_IS1_NSF_IS1_LSH_83EEENS2_IS1_NSO_IS1_NSB_IS1_S36_SC_S9_EENSO_IS1_S1R_NS0_IS1_SJ_S1T_EES30_EES39_EEEEEES33_EEEEEENS2V_IS1_S3A_NS2_IS1_S34_EES3F_EES39_EEEENSF_IS1_LSH_2EEEEC2EPS1_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int64
	_ = v36
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v103 int32
	_ = v103
	var v105 int64
	_ = v105
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int64
	_ = v114
	var v116 int32
	_ = v116
	var v118 int64
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v140 int64
	_ = v140
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int64
	_ = v148
	var v150 int64
	_ = v150
	var v151 int32
	_ = v151
	var v152 int64
	_ = v152
	var v154, v154__h uint64
	_, _ = v154, v154__h
	var v157 int32
	_ = v157
	var v166 int64
	_ = v166
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v204 int32
	_ = v204
	var v206 int64
	_ = v206
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int64
	_ = v215
	var v217 int32
	_ = v217
	var v219 int64
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v288 int64
	_ = v288
	var v289 int64
	_ = v289
	var v292 int32
	_ = v292
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v348 int64
	_ = v348
	var v350 int64
	_ = v350
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v420 int64
	_ = v420
	var v422 int64
	_ = v422
	var v427, v427__h uint64
	_, _ = v427, v427__h
	var v430 int32
	_ = v430
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v500 int32
	_ = v500
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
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
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v534 int32
	_ = v534
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v542 int32
	_ = v542
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v569 int64
	_ = v569
	var v571 int64
	_ = v571
	var v573 int64
	_ = v573
	var v574 int64
	_ = v574
	var v588 int32
	_ = v588
	var v591 int32
	_ = v591
	var v594 int32
	_ = v594
	var v597 int32
	_ = v597
	var v600 int32
	_ = v600
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v608 int32
	_ = v608
	var v611 int32
	_ = v611
	var v614 int32
	_ = v614
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v633 int32
	_ = v633
	var v635 int32
	_ = v635
	var v637 int32
	_ = v637
	var v640 int32
	_ = v640
	var v649 int32
	_ = v649
	var v651 int64
	_ = v651
	var v653 int32
	_ = v653
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v660 int64
	_ = v660
	var v662 int32
	_ = v662
	var v664 int64
	_ = v664
	var v666 int32
	_ = v666
	var v669 int32
	_ = v669
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v682 int32
	_ = v682
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v699 int64
	_ = v699
	var v701 int32
	_ = v701
	var v719 int32
	_ = v719
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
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
	var v745 int32
	_ = v745
	var v748 int32
	_ = v748
	var v751 int32
	_ = v751
	var v754 int32
	_ = v754
	var v757 int32
	_ = v757
	var v760 int32
	_ = v760
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v768 int32
	_ = v768
	var v771 int32
	_ = v771
	var v774 int32
	_ = v774
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v782 int32
	_ = v782
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	var v788 int32
	_ = v788
	var v790 int64
	_ = v790
	var v793 int32
	_ = v793
	var v805 int64
	_ = v805
	var v808 int64
	_ = v808
	var v809 int64
	_ = v809
	var v811 int64
	_ = v811
	var v825 int32
	_ = v825
	var v828 int32
	_ = v828
	var v831 int32
	_ = v831
	var v834 int32
	_ = v834
	var v837 int32
	_ = v837
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v845 int32
	_ = v845
	var v848 int32
	_ = v848
	var v851 int32
	_ = v851
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v859 int32
	_ = v859
	var v870 int64
	_ = v870
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v877 int64
	_ = v877
	var v878 int32
	_ = v878
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v885 int64
	_ = v885
	var v887 int64
	_ = v887
	var v888, v888__h uint64
	_, _ = v888, v888__h
	var v891 int32
	_ = v891
	var v900 int64
	_ = v900
	var v929 int32
	_ = v929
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
	var v947 int32
	_ = v947
	var v950 int32
	_ = v950
	var v951 int32
	_ = v951
	var v952 int32
	_ = v952
	var v955 int32
	_ = v955
	var v958 int32
	_ = v958
	var v961 int32
	_ = v961
	var v964 int32
	_ = v964
	var v965 int32
	_ = v965
	var v966 int32
	_ = v966
	var v969 int32
	_ = v969
	var v972 int32
	_ = v972
	var v975 int32
	_ = v975
	var v978 int32
	_ = v978
	var v983 int32
	_ = v983
	var v984 int32
	_ = v984
	var v985 int32
	_ = v985
	var v987 int32
	_ = v987
	var v992 int64
	_ = v992
	var v994 int64
	_ = v994
	var v1000, v1000__h uint64
	_, _ = v1000, v1000__h
	var v1003 int32
	_ = v1003
	var v1016 int32
	_ = v1016
	var v1019 int32
	_ = v1019
	var v1020 int32
	_ = v1020
	var v1021 int32
	_ = v1021
	var v1028 int32
	_ = v1028
	var v1031 int32
	_ = v1031
	var v1034 int32
	_ = v1034
	var v1035 int32
	_ = v1035
	var v1036 int32
	_ = v1036
	var v1039 int32
	_ = v1039
	var v1042 int32
	_ = v1042
	var v1045 int32
	_ = v1045
	var v1048 int32
	_ = v1048
	var v1049 int32
	_ = v1049
	var v1050 int32
	_ = v1050
	var v1053 int32
	_ = v1053
	var v1056 int32
	_ = v1056
	var v1059 int32
	_ = v1059
	var v1076 int32
	_ = v1076
	var v1077 int32
	_ = v1077
	var v1078 int32
	_ = v1078
	var v1083 int32
	_ = v1083
	var v1086 int32
	_ = v1086
	var v1089 int32
	_ = v1089
	var v1092 int32
	_ = v1092
	var v1095 int32
	_ = v1095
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
	var v1120 int32
	_ = v1120
	var v1123 int32
	_ = v1123
	var v1126 int32
	_ = v1126
	var v1129 int32
	_ = v1129
	var v1138 int32
	_ = v1138
	var v1140 int64
	_ = v1140
	var v1142 int32
	_ = v1142
	var v1146 int32
	_ = v1146
	var v1147 int32
	_ = v1147
	var v1149 int64
	_ = v1149
	var v1151 int32
	_ = v1151
	var v1152 int32
	_ = v1152
	var v1157 int32
	_ = v1157
	var v1158 int32
	_ = v1158
	var v1159 int32
	_ = v1159
	var v1161 int64
	_ = v1161
	var v1167 int32
	_ = v1167
	var v1170 int32
	_ = v1170
	var v1173 int32
	_ = v1173
	var v1176 int32
	_ = v1176
	var v1179 int32
	_ = v1179
	var v1182 int32
	_ = v1182
	var v1183 int32
	_ = v1183
	var v1184 int32
	_ = v1184
	var v1187 int32
	_ = v1187
	var v1190 int32
	_ = v1190
	var v1193 int32
	_ = v1193
	var v1196 int32
	_ = v1196
	var v1197 int32
	_ = v1197
	var v1198 int32
	_ = v1198
	var v1201 int32
	_ = v1201
	var v1204 int32
	_ = v1204
	var v1207 int32
	_ = v1207
	var v1210 int32
	_ = v1210
	var v1211 int32
	_ = v1211
	v5 = int64(0)
	v21 = m.G0
	v23 = v21 - int32(32)
	m.G0 = v23
	v25 = m.G0
	v27 = v25 - int32(272)
	m.G0 = v27
	v31 = F__ZN16Parser_templates4OR4CI6ParserNS_13OR_CONTAINER2IS1_NS1_26Currency_with_postfix_signENS1_17Unsigned_currencyENS1_12Postfix_signEEENS_11TokenParserIS1_LN9Tokenizer7TokenIDE264EEENS_4AND2IS1_NS7_IS1_LS9_262EEENS_4OR3CIS1_NS2_IS1_NS1_32Currency0_tail_with_postfix_signENS1_16Approximate_tailES5_EESA_NSB_IS1_NS_4OR2CIS1_NS2_IS1_SF_NS1_12Decimal_tailENS1_4EEEEEEENSB_IS1_NSH_IS1_NS2_IS1_SI_NS1_7IntegerENS1_8FractionEEENSB_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsESL_EENS1_15Integer_elementELS9_0ELm1EEENS_3OPTIS1_NSH_IS1_NS_13OR_CONTAINER3IS1_SM_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSM_34pDVCLU_signature_Opt_Fraction_bodyENSM_24pDV_Opt_Postfix_currencyEEEEEEES12_EENSU_IS1_NS7_IS1_LS9_265EEEEEEES17_EENSU_IS1_NS_11TokenChoiceIS1_NS_16TokenChoiceCond3IS1_LS9_83ELS9_256ELS9_258EEEEEEEEES1E_EEEENSB_IS1_NS0_IS1_NSV_IS1_S4_NS1_15Prefix_currencyENS1_21Currency_prefix_flagsENS1_11ApproximateEEENSB_IS1_NS7_IS1_LS9_263EEENSU_IS1_S19_EEEENSB_IS1_NSO_IS1_NSP_IS1_NS1_12LS_containerES1J_EENS1A_IS1_NS_16TokenChoiceCond2IS1_LS9_66ELS9_36EEEEELS9_0ELm1EEENSU_IS1_NSH_IS1_NSP_IS1_SF_S1K_EENSB_IS1_NS1_14Zeros_or_ninesES1N_EES12_EEEEEENSB_IS1_NS1A_IS1_NS1I_4CondEEENSU_IS1_NSH_IS1_NS2_IS1_NS1_20LFlagged_approximateES1J_S1K_EENSH_IS1_S1V_NSB_IS1_S1W_NSU_IS1_NSH_IS1_SK_NSB_IS1_NSH_IS1_SN_NSB_IS1_ST_NSU_IS1_NSB_IS1_NS1_22Fraction_pDV_signatureENSO_IS1_NSP_IS1_SQ_SX_EENS1_18Fractional_elementELS9_0ELm0EEEEEEEEENSM_3pDVEEES17_EES17_EEEEEES2C_EENSB_IS1_NS7_IS1_LS9_66EEENSU_IS1_S2I_EEEEEEEEEENS_4AND3IS1_S2C_S17_NSU_IS1_NS1A_IS1_NSY_4CondEEEEEEEEES1E_EENS1_31Postfix_specific_sign_signatureEEC2EPS1_(m, v27+int32(128), l1)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v1076 = l0 + int32(128)
	v1077 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1078 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v1078 == int32(0) {
		goto L335
	} else {
		goto L336
	}
L2:
	;
	return int32(0)
L3:
	;
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v36
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v36
	v40 = l0 + int32(16)
	base.MemoryCopy(m, v40, v31, int32(104))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v36
	if base.I32_wrap_i64(v36) == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	m.G0 = v27 + int32(272)
	v929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v929 == int32(0) {
		goto L284
	} else {
		goto L285
	}
L5:
	;
	v86 = v27 + int32(128)
	v87 = m.G0
	v89 = v87 - int32(144)
	m.G0 = v89
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v91 == int32(257) {
		goto L29
	} else {
		goto L30
	}
L6:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v47 == int32(0) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v50 == int32(0) {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v53 == int32(0) {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v56) {
		goto L5
	} else {
		goto L10
	}
L10:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v59) {
		goto L5
	} else {
		goto L11
	}
L11:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v62 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v63 != 0 {
		goto L5
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v64 == int32(0) {
		goto L5
	} else {
		goto L16
	}
L15:
	;
	goto L14
L16:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v67 == int32(0) {
		goto L5
	} else {
		goto L17
	}
L17:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v70) {
		goto L5
	} else {
		goto L18
	}
L18:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v73) {
		goto L5
	} else {
		goto L19
	}
L19:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v76 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v77 != 0 {
		goto L5
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v78 == int32(0) {
		goto L5
	} else {
		goto L24
	}
L23:
	;
	goto L22
L24:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v81 == int32(0) {
		goto L5
	} else {
		goto L25
	}
L25:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v84 != 0 {
		goto L4
	} else {
		goto L26
	}
L26:
	;
	goto L5
L27:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4))) = v116
	v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 128, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 8))) = v118
	v121 = v27 + int32(140)
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4)))
	if v122 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L28:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 136, 4))) = v103
	v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 128, 8))) = v105
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m, v89+int32(8), l1)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L2
	} else {
		goto L33
	}
L29:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v94&int32(1) == int32(0) {
		goto L28
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 136, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 128, 8))) = int64(0)
	goto L27
L32:
	;
	goto L31
L33:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v112
	v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v114
	goto L27
L34:
	;
	m.G0 = v89 + int32(144)
	v569 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 12, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v569
	v571 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v571
	v573 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 124, 8)))
	v574 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 116, 8)))
	base.MemoryCopy(m, v40, v27+int32(148), int32(96))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v574
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = v573
	if base.I32_wrap_i64(v571) == int32(0) {
		goto L183
	} else {
		goto L184
	}
L35:
	;
	base.MemoryFill(m, v121, int32(0), int32(120))
	goto L34
L36:
	;
	goto L37
L37:
	;
	v129 = v89 + int32(8)
	v130 = m.G0
	v132 = v130 - int32(224)
	m.G0 = v132
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v134 != 0 {
		v150 = v5
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4)))
	base.MemoryCopy(m, v121, v129, int32(120))
	if v500 == int32(0) {
		goto L34
	} else {
		goto L159
	}
L39:
	;
	v151 = int32(16786528)
	v152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 8))) = v152
	v154, v154__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v129, int32(32), v154, v154__h)
	v157 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 48, 4))) = v157
	base.Simd_p_v128_store(m, v129, int32(68), v154, v154__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 84, 4))) = v157
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 104, 8))) = v150
	v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 24, 8))) = v166
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 8))) = v166
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 8))) = v166
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 60, 8))) = v166
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 52, 8))) = v166
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 112, 8))) = v166
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 96, 8))) = v166
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 88, 8))) = v166
	if base.I32_wrap_i64(v152) == v157 {
		goto L44
	} else {
		goto L45
	}
L40:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if base.Ui32(v135-int32(262)) < base.Ui32(int32(-3)) {
		v150 = v5
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m, v132+int32(104), l1)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L2
	} else {
		goto L42
	}
L42:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v146
	v148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v148
	v150 = v140
	goto L39
L43:
	;
	m.G0 = v132 + int32(224)
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	if v366 != 0 {
		goto L110
	} else {
		goto L111
	}
L44:
	;
	v187 = v132 + int32(104)
	v188 = m.G0
	v190 = v188 - int32(128)
	m.G0 = v190
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v192 == int32(83) {
		goto L50
	} else {
		goto L51
	}
L45:
	;
	if v166&int64(4294967295) == int64(0) {
		goto L44
	} else {
		goto L46
	}
L46:
	;
	if v150&int64(4294967295) != int64(0) {
		goto L43
	} else {
		goto L47
	}
L47:
	;
	goto L44
L48:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 120, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 8, 4))) = v217
	v219 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 112, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 8))) = v219
	v222 = v132 + int32(116)
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 8, 4)))
	if v223 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L49:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 120, 4))) = v204
	v206 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 112, 8))) = v206
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m, v190+int32(8), l1)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L2
	} else {
		goto L54
	}
L50:
	;
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v195&int32(1) == int32(0) {
		goto L49
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 120, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 112, 8))) = int64(0)
	goto L48
L53:
	;
	goto L52
L54:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v213
	v215 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v215
	goto L48
L55:
	;
	m.G0 = v190 + int32(128)
	v288 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
	v289 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 8))) = v289
	v292 = v89 + int32(16)
	base.MemoryCopy(m, v292, v132+int32(116), int32(104))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 112, 8))) = v288
	if base.I32_wrap_i64(v289) == int32(0) {
		goto L82
	} else {
		goto L83
	}
L56:
	;
	base.MemoryFill(m, v222, int32(0), int32(104))
	goto L55
L57:
	;
	goto L58
L58:
	;
	v231 = F__ZN16Parser_templates3OPTI6ParserNS_4OR2CIS1_NS_13OR_CONTAINER2IS1_NS1_15Unsigned_formatENS1_17Unsigned_currencyENS1_9Format_TMEEENS2_IS1_NS_13OR_CONTAINER3IS1_S5_NS1_15Prefix_currencyENS1_21Currency_prefix_flagsENS1_11ApproximateEEENS_4AND2IS1_NS_11TokenParserIS1_LN9Tokenizer7TokenIDE262EEENS0_IS1_NS2_IS1_NS3_IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENSD_IS1_NS2_IS1_NS3_IS1_SJ_NS1_7IntegerENS1_8FractionEEENSD_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsESM_EENS1_15Integer_elementELSG_0ELm1EEENS0_IS1_NS2_IS1_NS8_IS1_SN_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSN_34pDVCLU_signature_Opt_Fraction_bodyENSN_24pDV_Opt_Postfix_currencyEEEEEEES11_EENS0_IS1_NSE_IS1_LSG_265EEEEEEES16_EEEEEENS_4OR4CIS1_SC_NSD_IS1_NSE_IS1_LSG_263EEES19_EENSD_IS1_NSP_IS1_NSQ_IS1_NS1_12LS_containerESA_EENS_11TokenChoiceIS1_NS_16TokenChoiceCond2IS1_LSG_66ELSG_36EEEEELSG_0ELm1EEENS0_IS1_NS2_IS1_NSQ_IS1_SI_SB_EENSD_IS1_NS1_14Zeros_or_ninesES19_EES11_EEEEEENSD_IS1_NS1G_IS1_NS9_4CondEEENS0_IS1_NS2_IS1_NS3_IS1_NS1_20LFlagged_approximateESA_SB_EENS2_IS1_S1L_NSD_IS1_S1M_NS0_IS1_NS2_IS1_SL_NSD_IS1_NS2_IS1_SO_NSD_IS1_SU_NS0_IS1_NSD_IS1_NS1_22Fraction_pDV_signatureENSP_IS1_NSQ_IS1_SR_SW_EENS1_18Fractional_elementELSG_0ELm0EEEEEEEEENSN_3pDVEEES16_EES16_EEEEEES22_EENSD_IS1_NSE_IS1_LSG_66EEENS0_IS1_S28_EEEEEEEEEENS_4AND3IS1_S22_S16_NS0_IS1_NS1G_IS1_NSX_4CondEEEEEEEEEEENS1G_IS1_NS_16TokenChoiceCond3IS1_LSG_259ELSG_260ELSG_261EEEEEEEEC2EPS1_(m, v190+int32(8), l1)
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L2
	} else {
		goto L59
	}
L59:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 8, 4)))
	base.MemoryCopy(m, v222, v231, int32(104))
	if v233 == int32(0) {
		goto L55
	} else {
		goto L60
	}
L60:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 12, 4)))
	if v238 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v276 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v276)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 8))) = int64(0)
	goto L55
L62:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 20, 4)))
	if v241 == int32(0) {
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 28, 4)))
	if v244 == int32(0) {
		goto L61
	} else {
		goto L64
	}
L64:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 36, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v247) {
		goto L61
	} else {
		goto L65
	}
L65:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 40, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v250) {
		goto L61
	} else {
		goto L66
	}
L66:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 44, 4)))
	if v253 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 48, 4)))
	if v254 != 0 {
		goto L61
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 56, 4)))
	if v255 == int32(0) {
		goto L61
	} else {
		goto L71
	}
L70:
	;
	goto L69
L71:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 64, 4)))
	if v258 == int32(0) {
		goto L61
	} else {
		goto L72
	}
L72:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 72, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v261) {
		goto L61
	} else {
		goto L73
	}
L73:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 76, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v264) {
		goto L61
	} else {
		goto L74
	}
L74:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 80, 4)))
	if v267 != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 84, 4)))
	if v268 != 0 {
		goto L61
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 92, 4)))
	if v269 == int32(0) {
		goto L61
	} else {
		goto L79
	}
L78:
	;
	goto L77
L79:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 100, 4)))
	if v272 == int32(0) {
		goto L61
	} else {
		goto L80
	}
L80:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 108, 4)))
	if v275 != 0 {
		goto L55
	} else {
		goto L81
	}
L81:
	;
	goto L61
L82:
	;
	v345 = F__ZN16Parser_templates4OR4CI6ParserNS_13OR_CONTAINER2IS1_NS1_26Currency_with_postfix_signENS1_17Unsigned_currencyENS1_12Postfix_signEEENS_11TokenParserIS1_LN9Tokenizer7TokenIDE264EEENS_4AND2IS1_NS7_IS1_LS9_262EEENS_4OR3CIS1_NS2_IS1_NS1_32Currency0_tail_with_postfix_signENS1_16Approximate_tailES5_EESA_NSB_IS1_NS_4OR2CIS1_NS2_IS1_SF_NS1_12Decimal_tailENS1_4EEEEEEENSB_IS1_NSH_IS1_NS2_IS1_SI_NS1_7IntegerENS1_8FractionEEENSB_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsESL_EENS1_15Integer_elementELS9_0ELm1EEENS_3OPTIS1_NSH_IS1_NS_13OR_CONTAINER3IS1_SM_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSM_34pDVCLU_signature_Opt_Fraction_bodyENSM_24pDV_Opt_Postfix_currencyEEEEEEES12_EENSU_IS1_NS7_IS1_LS9_265EEEEEEES17_EENSU_IS1_NS_11TokenChoiceIS1_NS_16TokenChoiceCond3IS1_LS9_83ELS9_256ELS9_258EEEEEEEEES1E_EEEENSB_IS1_NS0_IS1_NSV_IS1_S4_NS1_15Prefix_currencyENS1_21Currency_prefix_flagsENS1_11ApproximateEEENSB_IS1_NS7_IS1_LS9_263EEENSU_IS1_S19_EEEENSB_IS1_NSO_IS1_NSP_IS1_NS1_12LS_containerES1J_EENS1A_IS1_NS_16TokenChoiceCond2IS1_LS9_66ELS9_36EEEEELS9_0ELm1EEENSU_IS1_NSH_IS1_NSP_IS1_SF_S1K_EENSB_IS1_NS1_14Zeros_or_ninesES1N_EES12_EEEEEENSB_IS1_NS1A_IS1_NS1I_4CondEEENSU_IS1_NSH_IS1_NS2_IS1_NS1_20LFlagged_approximateES1J_S1K_EENSH_IS1_S1V_NSB_IS1_S1W_NSU_IS1_NSH_IS1_SK_NSB_IS1_NSH_IS1_SN_NSB_IS1_ST_NSU_IS1_NSB_IS1_NS1_22Fraction_pDV_signatureENSO_IS1_NSP_IS1_SQ_SX_EENS1_18Fractional_elementELS9_0ELm0EEEEEEEEENSM_3pDVEEES17_EES17_EEEEEES2C_EENSB_IS1_NS7_IS1_LS9_66EEENSU_IS1_S2I_EEEEEEEEEENS_4AND3IS1_S2C_S17_NSU_IS1_NS1A_IS1_NSY_4CondEEEEEEEEES1E_EENS1_31Postfix_specific_sign_signatureEEC2EPS1_(m, v132, l1)
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L2
	} else {
		goto L105
	}
L83:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
	if v301 == int32(0) {
		goto L82
	} else {
		goto L84
	}
L84:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4)))
	if v304 == int32(0) {
		goto L82
	} else {
		goto L85
	}
L85:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 24, 4)))
	if v307 == int32(0) {
		goto L82
	} else {
		goto L86
	}
L86:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 32, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v310) {
		goto L82
	} else {
		goto L87
	}
L87:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 36, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v313) {
		goto L82
	} else {
		goto L88
	}
L88:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 40, 4)))
	if v316 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 44, 4)))
	if v317 != 0 {
		goto L82
	} else {
		goto L92
	}
L90:
	;
	goto L91
L91:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 52, 4)))
	if v318 == int32(0) {
		goto L82
	} else {
		goto L93
	}
L92:
	;
	goto L91
L93:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 60, 4)))
	if v321 == int32(0) {
		goto L82
	} else {
		goto L94
	}
L94:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 68, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v324) {
		goto L82
	} else {
		goto L95
	}
L95:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 72, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v327) {
		goto L82
	} else {
		goto L96
	}
L96:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 76, 4)))
	if v330 != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 80, 4)))
	if v331 != 0 {
		goto L82
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 88, 4)))
	if v332 == int32(0) {
		goto L82
	} else {
		goto L101
	}
L100:
	;
	goto L99
L101:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 96, 4)))
	if v335 == int32(0) {
		goto L82
	} else {
		goto L102
	}
L102:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 104, 4)))
	if v338 == int32(0) {
		goto L82
	} else {
		goto L103
	}
L103:
	;
	if v288&int64(4294967295) != int64(0) {
		goto L43
	} else {
		goto L104
	}
L104:
	;
	goto L82
L105:
	;
	v348 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 8))) = v348
	v350 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 96, 8)))
	base.MemoryCopy(m, v292, v345, int32(96))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 112, 8))) = v350
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 104, 8))) = v348
	goto L43
L106:
	;
	goto L38
L107:
	;
	if v447 == int32(0) {
		goto L106
	} else {
		goto L138
	}
L108:
	;
	v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v443 != int32(1) {
		goto L106
	} else {
		goto L137
	}
L109:
	;
	v420 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))))
	v422 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 24, 8))) = v422
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 8))) = v420
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 8))) = v420
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 8))) = v420
	v427, v427__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v129, int32(32), v427, v427__h)
	v430 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 48, 4))) = v430
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 60, 8))) = v420
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 52, 8))) = v420
	base.Simd_p_v128_store(m, v129, int32(68), v427, v427__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 84, 4))) = v430
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 112, 8))) = v420
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 104, 8))) = v420
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 96, 8))) = v422
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 88, 8))) = v420
	goto L38
L110:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
	if v367 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L111:
	;
	goto L112
L112:
	;
	v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v416 != 0 {
		goto L106
	} else {
		goto L136
	}
L113:
	;
	v410 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v410 == int32(0) {
		goto L109
	} else {
		goto L135
	}
L114:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4)))
	if v370 == int32(0) {
		goto L113
	} else {
		goto L115
	}
L115:
	;
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 24, 4)))
	if v373 == int32(0) {
		goto L113
	} else {
		goto L116
	}
L116:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 32, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v376) {
		goto L113
	} else {
		goto L117
	}
L117:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 36, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v379) {
		goto L113
	} else {
		goto L118
	}
L118:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 40, 4)))
	if v382 != 0 {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 44, 4)))
	if v383 != 0 {
		goto L113
	} else {
		goto L122
	}
L120:
	;
	goto L121
L121:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 52, 4)))
	if v384 == int32(0) {
		goto L113
	} else {
		goto L123
	}
L122:
	;
	goto L121
L123:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 60, 4)))
	if v387 == int32(0) {
		goto L113
	} else {
		goto L124
	}
L124:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 68, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v390) {
		goto L113
	} else {
		goto L125
	}
L125:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 72, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v393) {
		goto L113
	} else {
		goto L126
	}
L126:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 76, 4)))
	if v396 != 0 {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 80, 4)))
	if v397 != 0 {
		goto L113
	} else {
		goto L130
	}
L128:
	;
	goto L129
L129:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 88, 4)))
	if v398 == int32(0) {
		goto L113
	} else {
		goto L131
	}
L130:
	;
	goto L129
L131:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 96, 4)))
	if v401 == int32(0) {
		goto L113
	} else {
		goto L132
	}
L132:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 104, 4)))
	if v404 == int32(0) {
		goto L113
	} else {
		goto L133
	}
L133:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 112, 4)))
	if v407 != 0 {
		goto L108
	} else {
		goto L134
	}
L134:
	;
	goto L113
L135:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 24, 4)))
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4)))
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
	v446 = v413
	v447 = v415
	v448 = v414
	goto L107
L136:
	;
	goto L109
L137:
	;
	v446 = v373
	v447 = v367
	v448 = v370
	goto L107
L138:
	;
	if v448 == int32(0) {
		goto L106
	} else {
		goto L139
	}
L139:
	;
	if v446 == int32(0) {
		goto L106
	} else {
		goto L140
	}
L140:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 32, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v455) {
		goto L106
	} else {
		goto L141
	}
L141:
	;
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 36, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v458) {
		goto L106
	} else {
		goto L142
	}
L142:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 40, 4)))
	if v461 != 0 {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 44, 4)))
	if v462 != 0 {
		goto L106
	} else {
		goto L146
	}
L144:
	;
	goto L145
L145:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 52, 4)))
	if v463 == int32(0) {
		goto L106
	} else {
		goto L147
	}
L146:
	;
	goto L145
L147:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 60, 4)))
	if v466 == int32(0) {
		goto L106
	} else {
		goto L148
	}
L148:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 68, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v469) {
		goto L106
	} else {
		goto L149
	}
L149:
	;
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 72, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v472) {
		goto L106
	} else {
		goto L150
	}
L150:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 76, 4)))
	if v475 != 0 {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 80, 4)))
	if v476 != 0 {
		goto L106
	} else {
		goto L154
	}
L152:
	;
	goto L153
L153:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 88, 4)))
	if v477 == int32(0) {
		goto L106
	} else {
		goto L155
	}
L154:
	;
	goto L153
L155:
	;
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 96, 4)))
	if v480 == int32(0) {
		goto L106
	} else {
		goto L156
	}
L156:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 104, 4)))
	if v483 == int32(0) {
		goto L106
	} else {
		goto L157
	}
L157:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 112, 4)))
	if v486 == int32(0) {
		goto L106
	} else {
		goto L158
	}
L158:
	;
	base.MemoryFill(m, v129, int32(0), int32(120))
	goto L106
L159:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	if v505 == int32(0) {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	v549 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v549)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 8))) = int64(0)
	goto L34
L161:
	;
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 20, 4)))
	if v508 == int32(0) {
		goto L160
	} else {
		goto L162
	}
L162:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 28, 4)))
	if v511 == int32(0) {
		goto L160
	} else {
		goto L163
	}
L163:
	;
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 36, 4)))
	if v514 == int32(0) {
		goto L160
	} else {
		goto L164
	}
L164:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 44, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v517) {
		goto L160
	} else {
		goto L165
	}
L165:
	;
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 48, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v520) {
		goto L160
	} else {
		goto L166
	}
L166:
	;
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 52, 4)))
	if v523 != 0 {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 56, 4)))
	if v524 != 0 {
		goto L160
	} else {
		goto L170
	}
L168:
	;
	goto L169
L169:
	;
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 4)))
	if v525 == int32(0) {
		goto L160
	} else {
		goto L171
	}
L170:
	;
	goto L169
L171:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 72, 4)))
	if v528 == int32(0) {
		goto L160
	} else {
		goto L172
	}
L172:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 80, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v531) {
		goto L160
	} else {
		goto L173
	}
L173:
	;
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 84, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v534) {
		goto L160
	} else {
		goto L174
	}
L174:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 88, 4)))
	if v537 != 0 {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 92, 4)))
	if v538 != 0 {
		goto L160
	} else {
		goto L178
	}
L176:
	;
	goto L177
L177:
	;
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 100, 4)))
	if v539 == int32(0) {
		goto L160
	} else {
		goto L179
	}
L178:
	;
	goto L177
L179:
	;
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 108, 4)))
	if v542 == int32(0) {
		goto L160
	} else {
		goto L180
	}
L180:
	;
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 116, 4)))
	if v545 == int32(0) {
		goto L160
	} else {
		goto L181
	}
L181:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 124, 4)))
	if v548 != 0 {
		goto L34
	} else {
		goto L182
	}
L182:
	;
	goto L160
L183:
	;
	v633 = m.G0
	v635 = v633 - int32(128)
	m.G0 = v635
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v637 == int32(83) {
		goto L209
	} else {
		goto L210
	}
L184:
	;
	if v569&int64(4294967295) == int64(0) {
		goto L183
	} else {
		goto L185
	}
L185:
	;
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v588 == int32(0) {
		goto L183
	} else {
		goto L186
	}
L186:
	;
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v591 == int32(0) {
		goto L183
	} else {
		goto L187
	}
L187:
	;
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v594 == int32(0) {
		goto L183
	} else {
		goto L188
	}
L188:
	;
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v597) {
		goto L183
	} else {
		goto L189
	}
L189:
	;
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v600) {
		goto L183
	} else {
		goto L190
	}
L190:
	;
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v603 != 0 {
		goto L191
	} else {
		goto L192
	}
L191:
	;
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v604 != 0 {
		goto L183
	} else {
		goto L194
	}
L192:
	;
	goto L193
L193:
	;
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v605 == int32(0) {
		goto L183
	} else {
		goto L195
	}
L194:
	;
	goto L193
L195:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v608 == int32(0) {
		goto L183
	} else {
		goto L196
	}
L196:
	;
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v611) {
		goto L183
	} else {
		goto L197
	}
L197:
	;
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v614) {
		goto L183
	} else {
		goto L198
	}
L198:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v617 != 0 {
		goto L199
	} else {
		goto L200
	}
L199:
	;
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v618 != 0 {
		goto L183
	} else {
		goto L202
	}
L200:
	;
	goto L201
L201:
	;
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v619 == int32(0) {
		goto L183
	} else {
		goto L203
	}
L202:
	;
	goto L201
L203:
	;
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v622 == int32(0) {
		goto L183
	} else {
		goto L204
	}
L204:
	;
	if v573&int64(4294967295) == int64(0) {
		goto L183
	} else {
		goto L205
	}
L205:
	;
	if v574&int64(4294967295) != int64(0) {
		goto L4
	} else {
		goto L206
	}
L206:
	;
	goto L183
L207:
	;
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 120, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = v662
	v664 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 112, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 8))) = v664
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	if v666 == int32(0) {
		goto L218
	} else {
		goto L219
	}
L208:
	;
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 120, 4))) = v649
	v651 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 112, 8))) = v651
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m, v635+int32(8), l1)
	mBase = m.M
	v657 = m.ExcPending
	if v657 != 0 {
		goto L2
	} else {
		goto L213
	}
L209:
	;
	v640 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v640&int32(1) == int32(0) {
		goto L208
	} else {
		goto L212
	}
L210:
	;
	goto L211
L211:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 120, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 112, 8))) = int64(0)
	goto L207
L212:
	;
	goto L211
L213:
	;
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v658
	v660 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v660
	goto L207
L214:
	;
	base.MemoryCopy(m, v737, v635+int32(8), int32(104))
	v742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	if v742 == int32(0) {
		goto L228
	} else {
		goto L229
	}
L215:
	;
	v734 = F__ZN16Parser_templates3OPTI6ParserNS_4OR2CIS1_NS_13OR_CONTAINER2IS1_NS1_15Unsigned_formatENS1_17Unsigned_currencyENS1_9Format_TMEEENS2_IS1_NS_13OR_CONTAINER3IS1_S5_NS1_15Prefix_currencyENS1_21Currency_prefix_flagsENS1_11ApproximateEEENS_4AND2IS1_NS_11TokenParserIS1_LN9Tokenizer7TokenIDE262EEENS0_IS1_NS2_IS1_NS3_IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENSD_IS1_NS2_IS1_NS3_IS1_SJ_NS1_7IntegerENS1_8FractionEEENSD_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsESM_EENS1_15Integer_elementELSG_0ELm1EEENS0_IS1_NS2_IS1_NS8_IS1_SN_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSN_34pDVCLU_signature_Opt_Fraction_bodyENSN_24pDV_Opt_Postfix_currencyEEEEEEES11_EENS0_IS1_NSE_IS1_LSG_265EEEEEEES16_EEEEEENS_4OR4CIS1_SC_NSD_IS1_NSE_IS1_LSG_263EEES19_EENSD_IS1_NSP_IS1_NSQ_IS1_NS1_12LS_containerESA_EENS_11TokenChoiceIS1_NS_16TokenChoiceCond2IS1_LSG_66ELSG_36EEEEELSG_0ELm1EEENS0_IS1_NS2_IS1_NSQ_IS1_SI_SB_EENSD_IS1_NS1_14Zeros_or_ninesES19_EES11_EEEEEENSD_IS1_NS1G_IS1_NS9_4CondEEENS0_IS1_NS2_IS1_NS3_IS1_NS1_20LFlagged_approximateESA_SB_EENS2_IS1_S1L_NSD_IS1_S1M_NS0_IS1_NS2_IS1_SL_NSD_IS1_NS2_IS1_SO_NSD_IS1_SU_NS0_IS1_NSD_IS1_NS1_22Fraction_pDV_signatureENSP_IS1_NSQ_IS1_SR_SW_EENS1_18Fractional_elementELSG_0ELm0EEEEEEEEENSN_3pDVEEES16_EES16_EEEEEES22_EENSD_IS1_NSE_IS1_LSG_66EEENS0_IS1_S28_EEEEEEEEEENS_4AND3IS1_S22_S16_NS0_IS1_NS1G_IS1_NSX_4CondEEEEEEEEEEENS1G_IS1_NS_16TokenChoiceCond3IS1_LSG_259ELSG_260ELSG_261EEEEEEEEC2EPS1_(m, v635+int32(8), l1)
	mBase = m.M
	v735 = m.ExcPending
	if v735 != 0 {
		goto L2
	} else {
		goto L227
	}
L216:
	;
	base.MemoryFill(m, v635+int32(8), int32(0), int32(104))
	v736 = v723
	v737 = v724
	goto L214
L217:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4))) = int32(257)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4))) = v690
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = v691
	v719 = v27 + int32(24)
	v721 = v27 + int32(20)
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	if v722 != 0 {
		v730 = v721
		v731 = v719
		goto L215
	} else {
		goto L226
	}
L218:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 8))) = int64(0)
	v723 = v27 + int32(20)
	v724 = v27 + int32(24)
	goto L216
L219:
	;
	v669 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	v672 = int32(0)
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if base.B2i32(v669&int32(1) == v672)&base.B2i32(v674 == int32(257)) == v672 {
		goto L220
	} else {
		goto L221
	}
L220:
	;
	if v669&int32(1) != 0 {
		goto L218
	} else {
		goto L223
	}
L221:
	;
	goto L222
L222:
	;
	v690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m, v635+int32(8), l1)
	mBase = m.M
	v696 = m.ExcPending
	if v696 != 0 {
		goto L2
	} else {
		goto L224
	}
L223:
	;
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 8))) = int64(4294967296)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = v682
	v730 = v27 + int32(20)
	v731 = v27 + int32(24)
	goto L215
L224:
	;
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v697
	v699 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v699
	v701 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v701 != int32(1) {
		goto L217
	} else {
		goto L225
	}
L225:
	;
	goto L218
L226:
	;
	v723 = v721
	v724 = v719
	goto L216
L227:
	;
	v736 = v730
	v737 = v731
	goto L214
L228:
	;
	m.G0 = v635 + int32(128)
	v805 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v805
	v808 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
	v809 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v809
	v811 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 120, 8)))
	base.MemoryCopy(m, v40, v27+int32(24), int32(96))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v811
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = v808
	if base.I32_wrap_i64(v809) == int32(0) {
		goto L252
	} else {
		goto L253
	}
L229:
	;
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 0, 4)))
	if v745 == int32(0) {
		goto L230
	} else {
		goto L231
	}
L230:
	;
	v786 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v786)
	v788 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = v788
	v790 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 8))) = v790
	v793 = v27 + int32(12)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 0, 8))) = v790
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 8, 4))) = v788
	base.MemoryFill(m, v737, v788, int32(104))
	goto L228
L231:
	;
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 0, 4)))
	if v748 == int32(0) {
		goto L230
	} else {
		goto L232
	}
L232:
	;
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 8, 4)))
	if v751 == int32(0) {
		goto L230
	} else {
		goto L233
	}
L233:
	;
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 16, 4)))
	if v754 == int32(0) {
		goto L230
	} else {
		goto L234
	}
L234:
	;
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 24, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v757) {
		goto L230
	} else {
		goto L235
	}
L235:
	;
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 28, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v760) {
		goto L230
	} else {
		goto L236
	}
L236:
	;
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 32, 4)))
	if v763 != 0 {
		goto L237
	} else {
		goto L238
	}
L237:
	;
	v764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 36, 4)))
	if v764 != 0 {
		goto L230
	} else {
		goto L240
	}
L238:
	;
	goto L239
L239:
	;
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 44, 4)))
	if v765 == int32(0) {
		goto L230
	} else {
		goto L241
	}
L240:
	;
	goto L239
L241:
	;
	v768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 52, 4)))
	if v768 == int32(0) {
		goto L230
	} else {
		goto L242
	}
L242:
	;
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 60, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v771) {
		goto L230
	} else {
		goto L243
	}
L243:
	;
	v774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 64, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v774) {
		goto L230
	} else {
		goto L244
	}
L244:
	;
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 68, 4)))
	if v777 != 0 {
		goto L245
	} else {
		goto L246
	}
L245:
	;
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 72, 4)))
	if v778 != 0 {
		goto L230
	} else {
		goto L248
	}
L246:
	;
	goto L247
L247:
	;
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 80, 4)))
	if v779 == int32(0) {
		goto L230
	} else {
		goto L249
	}
L248:
	;
	goto L247
L249:
	;
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 88, 4)))
	if v782 == int32(0) {
		goto L230
	} else {
		goto L250
	}
L250:
	;
	v785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 96, 4)))
	if v785 != 0 {
		goto L228
	} else {
		goto L251
	}
L251:
	;
	goto L230
L252:
	;
	v870 = int64(0)
	v871 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v871 != 0 {
		v887 = v870
		goto L276
	} else {
		goto L277
	}
L253:
	;
	if v805&int64(4294967295) == int64(0) {
		goto L252
	} else {
		goto L254
	}
L254:
	;
	v825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v825 == int32(0) {
		goto L252
	} else {
		goto L255
	}
L255:
	;
	v828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v828 == int32(0) {
		goto L252
	} else {
		goto L256
	}
L256:
	;
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v831 == int32(0) {
		goto L252
	} else {
		goto L257
	}
L257:
	;
	v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v834) {
		goto L252
	} else {
		goto L258
	}
L258:
	;
	v837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v837) {
		goto L252
	} else {
		goto L259
	}
L259:
	;
	v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v840 != 0 {
		goto L260
	} else {
		goto L261
	}
L260:
	;
	v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v841 != 0 {
		goto L252
	} else {
		goto L263
	}
L261:
	;
	goto L262
L262:
	;
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v842 == int32(0) {
		goto L252
	} else {
		goto L264
	}
L263:
	;
	goto L262
L264:
	;
	v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v845 == int32(0) {
		goto L252
	} else {
		goto L265
	}
L265:
	;
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v848) {
		goto L252
	} else {
		goto L266
	}
L266:
	;
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v851) {
		goto L252
	} else {
		goto L267
	}
L267:
	;
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v854 != 0 {
		goto L268
	} else {
		goto L269
	}
L268:
	;
	v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v855 != 0 {
		goto L252
	} else {
		goto L271
	}
L269:
	;
	goto L270
L270:
	;
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v856 == int32(0) {
		goto L252
	} else {
		goto L272
	}
L271:
	;
	goto L270
L272:
	;
	v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v859 == int32(0) {
		goto L252
	} else {
		goto L273
	}
L273:
	;
	if v808&int64(4294967295) == int64(0) {
		goto L252
	} else {
		goto L274
	}
L274:
	;
	if v811&int64(4294967295) != int64(0) {
		goto L4
	} else {
		goto L275
	}
L275:
	;
	goto L252
L276:
	;
	v888, v888__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(40), v888, v888__h)
	v891 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v891
	base.Simd_p_v128_store(m, l0, int32(76), v888, v888__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v891
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v887
	v900 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v900
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v900
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v900
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v900
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v900
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = v900
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8))) = v900
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = v900
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v900
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = v900
	goto L4
L277:
	;
	v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if base.Ui32(v872-int32(262)) < base.Ui32(int32(-3)) {
		v887 = v870
		goto L276
	} else {
		goto L278
	}
L278:
	;
	v877 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m, v27+int32(260), l1)
	mBase = m.M
	v882 = m.ExcPending
	if v882 != 0 {
		goto L2
	} else {
		goto L279
	}
L279:
	;
	v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 268, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v883
	v885 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 260, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v885
	v887 = v877
	goto L276
L280:
	;
	goto L1
L281:
	;
	if v1019 == int32(0) {
		goto L280
	} else {
		goto L313
	}
L282:
	;
	v1016 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v1016 != int32(1) {
		goto L280
	} else {
		goto L312
	}
L283:
	;
	v992 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))))
	v994 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v994
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v992
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v992
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v992
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v992
	v1000, v1000__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(40), v1000, v1000__h)
	v1003 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v1003
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = v992
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8))) = v992
	base.Simd_p_v128_store(m, l0, int32(76), v1000, v1000__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v1003
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v992
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = v992
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v994
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = v992
	goto L1
L284:
	;
	v987 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v987 != 0 {
		goto L280
	} else {
		goto L311
	}
L285:
	;
	v932 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v932 == int32(0) {
		goto L284
	} else {
		goto L286
	}
L286:
	;
	v935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v935 == int32(0) {
		goto L287
	} else {
		goto L288
	}
L287:
	;
	v978 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v978 == int32(0) {
		goto L283
	} else {
		goto L309
	}
L288:
	;
	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v938 == int32(0) {
		goto L287
	} else {
		goto L289
	}
L289:
	;
	v941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v941 == int32(0) {
		goto L287
	} else {
		goto L290
	}
L290:
	;
	v944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v944) {
		goto L287
	} else {
		goto L291
	}
L291:
	;
	v947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v947) {
		goto L287
	} else {
		goto L292
	}
L292:
	;
	v950 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v950 != 0 {
		goto L293
	} else {
		goto L294
	}
L293:
	;
	v951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v951 != 0 {
		goto L287
	} else {
		goto L296
	}
L294:
	;
	goto L295
L295:
	;
	v952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v952 == int32(0) {
		goto L287
	} else {
		goto L297
	}
L296:
	;
	goto L295
L297:
	;
	v955 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v955 == int32(0) {
		goto L287
	} else {
		goto L298
	}
L298:
	;
	v958 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v958) {
		goto L287
	} else {
		goto L299
	}
L299:
	;
	v961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v961) {
		goto L287
	} else {
		goto L300
	}
L300:
	;
	v964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v964 != 0 {
		goto L301
	} else {
		goto L302
	}
L301:
	;
	v965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v965 != 0 {
		goto L287
	} else {
		goto L304
	}
L302:
	;
	goto L303
L303:
	;
	v966 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v966 == int32(0) {
		goto L287
	} else {
		goto L305
	}
L304:
	;
	goto L303
L305:
	;
	v969 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v969 == int32(0) {
		goto L287
	} else {
		goto L306
	}
L306:
	;
	v972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v972 == int32(0) {
		goto L287
	} else {
		goto L307
	}
L307:
	;
	v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v975 != 0 {
		goto L282
	} else {
		goto L308
	}
L308:
	;
	goto L287
L309:
	;
	if v932 == int32(0) {
		goto L280
	} else {
		goto L310
	}
L310:
	;
	v983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v1019 = v985
	v1020 = v984
	v1021 = v983
	goto L281
L311:
	;
	goto L283
L312:
	;
	v1019 = v935
	v1020 = v938
	v1021 = v941
	goto L281
L313:
	;
	if v1020 == int32(0) {
		goto L280
	} else {
		goto L314
	}
L314:
	;
	if v1021 == int32(0) {
		goto L280
	} else {
		goto L315
	}
L315:
	;
	v1028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v1028) {
		goto L280
	} else {
		goto L316
	}
L316:
	;
	v1031 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v1031) {
		goto L280
	} else {
		goto L317
	}
L317:
	;
	v1034 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v1034 != 0 {
		goto L318
	} else {
		goto L319
	}
L318:
	;
	v1035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v1035 != 0 {
		goto L280
	} else {
		goto L321
	}
L319:
	;
	goto L320
L320:
	;
	v1036 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v1036 == int32(0) {
		goto L280
	} else {
		goto L322
	}
L321:
	;
	goto L320
L322:
	;
	v1039 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v1039 == int32(0) {
		goto L280
	} else {
		goto L323
	}
L323:
	;
	v1042 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v1042) {
		goto L280
	} else {
		goto L324
	}
L324:
	;
	v1045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v1045) {
		goto L280
	} else {
		goto L325
	}
L325:
	;
	v1048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v1048 != 0 {
		goto L326
	} else {
		goto L327
	}
L326:
	;
	v1049 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v1049 != 0 {
		goto L280
	} else {
		goto L329
	}
L327:
	;
	goto L328
L328:
	;
	v1050 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v1050 == int32(0) {
		goto L280
	} else {
		goto L330
	}
L329:
	;
	goto L328
L330:
	;
	v1053 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v1053 == int32(0) {
		goto L280
	} else {
		goto L331
	}
L331:
	;
	v1056 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v1056 == int32(0) {
		goto L280
	} else {
		goto L332
	}
L332:
	;
	v1059 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v1059 == int32(0) {
		goto L280
	} else {
		goto L333
	}
L333:
	;
	base.MemoryFill(m, l0, int32(0), int32(128))
	goto L280
L334:
	;
	v1159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 8, 4))) = v1159
	v1161 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 0, 8))) = v1161
	if v1158 == int32(0) {
		goto L365
	} else {
		goto L366
	}
L335:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 8))) = int64(0)
	v1157 = v1077
	v1158 = v1078
	goto L334
L336:
	;
	if v1077 == int32(0) {
		goto L335
	} else {
		goto L337
	}
L337:
	;
	v1083 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v1083 == int32(0) {
		goto L335
	} else {
		goto L338
	}
L338:
	;
	v1086 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v1086 == int32(0) {
		goto L335
	} else {
		goto L339
	}
L339:
	;
	v1089 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v1089 == int32(0) {
		goto L335
	} else {
		goto L340
	}
L340:
	;
	v1092 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v1092) {
		goto L335
	} else {
		goto L341
	}
L341:
	;
	v1095 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v1095) {
		goto L335
	} else {
		goto L342
	}
L342:
	;
	v1098 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v1098 != 0 {
		goto L343
	} else {
		goto L344
	}
L343:
	;
	v1099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v1099 != 0 {
		goto L335
	} else {
		goto L346
	}
L344:
	;
	goto L345
L345:
	;
	v1100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v1100 == int32(0) {
		goto L335
	} else {
		goto L347
	}
L346:
	;
	goto L345
L347:
	;
	v1103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v1103 == int32(0) {
		goto L335
	} else {
		goto L348
	}
L348:
	;
	v1106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v1106) {
		goto L335
	} else {
		goto L349
	}
L349:
	;
	v1109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v1109) {
		goto L335
	} else {
		goto L350
	}
L350:
	;
	v1112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v1112 != 0 {
		goto L351
	} else {
		goto L352
	}
L351:
	;
	v1113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v1113 != 0 {
		goto L335
	} else {
		goto L354
	}
L352:
	;
	goto L353
L353:
	;
	v1114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v1114 == int32(0) {
		goto L335
	} else {
		goto L355
	}
L354:
	;
	goto L353
L355:
	;
	v1117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v1117 == int32(0) {
		goto L335
	} else {
		goto L356
	}
L356:
	;
	v1120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v1120 == int32(0) {
		goto L335
	} else {
		goto L357
	}
L357:
	;
	v1123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v1123 == int32(0) {
		goto L335
	} else {
		goto L358
	}
L358:
	;
	v1126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v1126 == int32(2) {
		goto L360
	} else {
		goto L361
	}
L359:
	;
	v1138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))) = v1138
	v1140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 8))) = v1140
	v1142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m, v23+int32(20), l1)
	mBase = m.M
	v1146 = m.ExcPending
	if v1146 != 0 {
		goto L2
	} else {
		goto L364
	}
L360:
	;
	v1129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	if v1129&int32(1) == int32(0) {
		goto L359
	} else {
		goto L363
	}
L361:
	;
	goto L362
L362:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 8))) = int64(0)
	v1157 = v1077
	v1158 = v1078
	goto L334
L363:
	;
	goto L362
L364:
	;
	v1147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v1147
	v1149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v1149
	v1151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1157 = v1151
	v1158 = v1152
	goto L334
L365:
	;
	m.G0 = v23 + int32(32)
	return l0
L366:
	;
	if v1157 == int32(0) {
		goto L365
	} else {
		goto L367
	}
L367:
	;
	v1167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v1167 == int32(0) {
		goto L365
	} else {
		goto L368
	}
L368:
	;
	v1170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v1170 == int32(0) {
		goto L365
	} else {
		goto L369
	}
L369:
	;
	v1173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v1173 == int32(0) {
		goto L365
	} else {
		goto L370
	}
L370:
	;
	v1176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v1176) {
		goto L365
	} else {
		goto L371
	}
L371:
	;
	v1179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v1179) {
		goto L365
	} else {
		goto L372
	}
L372:
	;
	v1182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v1182 != 0 {
		goto L373
	} else {
		goto L374
	}
L373:
	;
	v1183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v1183 != 0 {
		goto L365
	} else {
		goto L376
	}
L374:
	;
	goto L375
L375:
	;
	v1184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v1184 == int32(0) {
		goto L365
	} else {
		goto L377
	}
L376:
	;
	goto L375
L377:
	;
	v1187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v1187 == int32(0) {
		goto L365
	} else {
		goto L378
	}
L378:
	;
	v1190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v1190) {
		goto L365
	} else {
		goto L379
	}
L379:
	;
	v1193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v1193) {
		goto L365
	} else {
		goto L380
	}
L380:
	;
	v1196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v1196 != 0 {
		goto L381
	} else {
		goto L382
	}
L381:
	;
	v1197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v1197 != 0 {
		goto L365
	} else {
		goto L384
	}
L382:
	;
	goto L383
L383:
	;
	v1198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v1198 == int32(0) {
		goto L365
	} else {
		goto L385
	}
L384:
	;
	goto L383
L385:
	;
	v1201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v1201 == int32(0) {
		goto L365
	} else {
		goto L386
	}
L386:
	;
	v1204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v1204 == int32(0) {
		goto L365
	} else {
		goto L387
	}
L387:
	;
	v1207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v1207 == int32(0) {
		goto L365
	} else {
		goto L388
	}
L388:
	;
	v1210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if v1210 != 0 {
		goto L365
	} else {
		goto L389
	}
L389:
	;
	v1211 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v1211)
	base.MemoryFill(m, l0, int32(0), int32(128))
	goto L365
}

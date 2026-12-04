package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL28create_json_schema_min_itemsP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3, v3__h uint64
	_, _ = v3, v3__h
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v22 int32
	_ = v22
	v3, v3__h = 0x0, 0x0
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(32))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			v17, v17__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v7, int32(16), v17, v17__h)
			base.Simd_p_v128_store(m, v7, int32(0), v3, v3__h)
			v22 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v22)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16749760)
		} else {
		}
		return v7
	}
}
func F__ZL28get_schema_partitions_recordP3THDP10TABLE_LISTP5TABLEbPK25st_mysql_const_lex_stringS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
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
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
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
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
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
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int64
	_ = v198
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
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
	var v286 int32
	_ = v286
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
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v306 int32
	_ = v306
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v339 int32
	_ = v339
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v408 int64
	_ = v408
	var v411 int32
	_ = v411
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v490 int32
	_ = v490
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
	var v500 int32
	_ = v500
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v510 int32
	_ = v510
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v564 int32
	_ = v564
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v602 int32
	_ = v602
	var v604 int32
	_ = v604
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
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v624 int32
	_ = v624
	var v627 int32
	_ = v627
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v649 int64
	_ = v649
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v673 int32
	_ = v673
	var v675 int32
	_ = v675
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v693 int32
	_ = v693
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v709 int32
	_ = v709
	var v712 int32
	_ = v712
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v727 int32
	_ = v727
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v739 int32
	_ = v739
	var v740 int32
	_ = v740
	var v743 int32
	_ = v743
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v752 int64
	_ = v752
	var v753 int32
	_ = v753
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v769 int32
	_ = v769
	var v770 int32
	_ = v770
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v774 int32
	_ = v774
	var v780 int32
	_ = v780
	var v782 int32
	_ = v782
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v787 int32
	_ = v787
	var v789 int32
	_ = v789
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v795 int32
	_ = v795
	var v804 int32
	_ = v804
	var v807 int32
	_ = v807
	var v814 int32
	_ = v814
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v824 int32
	_ = v824
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v833 int32
	_ = v833
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v842 int32
	_ = v842
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v855 int32
	_ = v855
	var v857 int32
	_ = v857
	var v862 int64
	_ = v862
	var v864 int32
	_ = v864
	var v865 int32
	_ = v865
	var v869 int32
	_ = v869
	var v870 int32
	_ = v870
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v874 int32
	_ = v874
	var v875 int32
	_ = v875
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	var v882 int32
	_ = v882
	var v902 int32
	_ = v902
	var v907 int32
	_ = v907
	var v915 int32
	_ = v915
	var v918 int32
	_ = v918
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v928 int32
	_ = v928
	var v929 int32
	_ = v929
	var v930 int32
	_ = v930
	var v931 int32
	_ = v931
	var v933 int32
	_ = v933
	var v934 int32
	_ = v934
	var v935 int32
	_ = v935
	var v936 int32
	_ = v936
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v939 int32
	_ = v939
	var v940 int32
	_ = v940
	var v941 int32
	_ = v941
	var v944 int32
	_ = v944
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v948 int32
	_ = v948
	var v949 int32
	_ = v949
	var v950 int32
	_ = v950
	var v953 int32
	_ = v953
	var v954 int32
	_ = v954
	var v955 int32
	_ = v955
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v958 int32
	_ = v958
	var v959 int32
	_ = v959
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v964 int32
	_ = v964
	var v967 int32
	_ = v967
	var v968 int32
	_ = v968
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v976 int32
	_ = v976
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v988 int32
	_ = v988
	var v990 int32
	_ = v990
	var v991 int32
	_ = v991
	var v994 int32
	_ = v994
	var v995 int32
	_ = v995
	var v998 int32
	_ = v998
	var v999 int32
	_ = v999
	var v1002 int32
	_ = v1002
	var v1004 int32
	_ = v1004
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1012 int32
	_ = v1012
	var v1014 int32
	_ = v1014
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1018 int32
	_ = v1018
	var v1019 int32
	_ = v1019
	var v1020 int32
	_ = v1020
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1026 int64
	_ = v1026
	var v1028 int64
	_ = v1028
	var v1030 int32
	_ = v1030
	var v1031 int64
	_ = v1031
	var v1034 int32
	_ = v1034
	var v1035 int32
	_ = v1035
	var v1038 int32
	_ = v1038
	var v1039 int32
	_ = v1039
	var v1040 int32
	_ = v1040
	var v1041 int32
	_ = v1041
	var v1042 int32
	_ = v1042
	var v1043 int32
	_ = v1043
	var v1046 int32
	_ = v1046
	var v1048 int32
	_ = v1048
	var v1051 int32
	_ = v1051
	var v1054 int64
	_ = v1054
	var v1055 int64
	_ = v1055
	var v1060 int64
	_ = v1060
	var v1063 int64
	_ = v1063
	var v1070 int32
	_ = v1070
	var v1071 int64
	_ = v1071
	var v1072 int64
	_ = v1072
	var v1078 int32
	_ = v1078
	var v1079 int32
	_ = v1079
	var v1080 int32
	_ = v1080
	var v1081 int32
	_ = v1081
	var v1082 int32
	_ = v1082
	var v1083 int32
	_ = v1083
	var v1084 int32
	_ = v1084
	var v1086 int64
	_ = v1086
	var v1090 int64
	_ = v1090
	var v1091 int64
	_ = v1091
	var v1093 int64
	_ = v1093
	var v1097 int32
	_ = v1097
	var v1099 int32
	_ = v1099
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
	var v1113 int32
	_ = v1113
	var v1114 int32
	_ = v1114
	var v1119 int32
	_ = v1119
	var v1120 int32
	_ = v1120
	var v1121 int32
	_ = v1121
	var v1122 int32
	_ = v1122
	var v1132 int32
	_ = v1132
	var v1145 int32
	_ = v1145
	var v1148 int32
	_ = v1148
	var v1150 int32
	_ = v1150
	var v1152 int32
	_ = v1152
	var v1158 int32
	_ = v1158
	var v1177 int32
	_ = v1177
	var v1178 int64
	_ = v1178
	var v1181 int32
	_ = v1181
	var v1184 int32
	_ = v1184
	var v1186 int32
	_ = v1186
	var v1188 int32
	_ = v1188
	var v1196 int32
	_ = v1196
	var v1197 int32
	_ = v1197
	var v1200 int32
	_ = v1200
	var v1202 int32
	_ = v1202
	var v1204 int32
	_ = v1204
	var v1210 int32
	_ = v1210
	var v1212 int32
	_ = v1212
	var v1215 int32
	_ = v1215
	var v1217 int32
	_ = v1217
	var v1219 int32
	_ = v1219
	var v1225 int32
	_ = v1225
	v7 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(224)
	m.G0 = v21
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 136, 4))) = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 152, 4))) = v7
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 144, 8))) = int64(261993005117)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 156, 2))) = uint16(v7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 140, 4))) = v21 + int32(160)
	v35, v35__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v21, int32(116), v35, v35__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 132, 2))) = uint16(v7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 4))) = int32(18521900)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	goto L2
L1:
	;
	v1212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 156, 1))))
	if v1212 == int32(1) {
		goto L314
	} else {
		goto L315
	}
L2:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 660, 4)))
	if v44 != 0 {
		goto L9
	} else {
		goto L10
	}
L3:
	;
	goto L1
L4:
	;
	v1177 = int32(m.ExcTag)
	v1178 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	v1181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 132, 1))))
	if v1181 == int32(1) {
		goto L297
	} else {
		goto L298
	}
L5:
	;
	v1145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 132, 1))))
	if v1145 != int32(1) {
		goto L1
	} else {
		goto L291
	}
L6:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 36, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 8, 4)))
	if v327 != 0 {
		goto L85
	} else {
		goto L86
	}
L7:
	;
	v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 1))))
	if v293 != int32(1) {
		goto L6
	} else {
		goto L79
	}
L8:
	;
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 378, 1))))
	if v222 != int32(1) {
		goto L6
	} else {
		goto L66
	}
L9:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 424, 4)))
	if v46 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v216 = int32(0)
	F__ZL30store_schema_partitions_recordP3THDP5TABLES2_P17partition_elementP7handlerj(m, l0, l2, v216, v43, v216)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L4
	} else {
		goto L64
	}
L12:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 288, 4)))
	base.MemoryCopy(m, v47, v48, v46)
	goto L14
L13:
	;
	goto L14
L14:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 48, 4)))
	v56 = m.T0[v55].(func(*base.Module, int32, int32, int32, int32) int32)(m, v51, int32(8609852), int32(3), v24)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L4
	} else {
		goto L15
	}
L15:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 48, 4)))
	v64 = m.T0[v63].(func(*base.Module, int32, int32, int32, int32) int32)(m, v59, v60, v61, v24)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L4
	} else {
		goto L16
	}
L16:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 48, 4)))
	v72 = m.T0[v71].(func(*base.Module, int32, int32, int32, int32) int32)(m, v67, v68, v69, v24)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L4
	} else {
		goto L17
	}
L17:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 316, 4)))
	switch v74 - int32(1) {
	case 0, 2:
		goto L22
	case 1:
		goto L21
	case 3:
		goto L19
	default:
		goto L20
	}
L18:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 28, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 8, 4)))
	if v161 != 0 {
		goto L47
	} else {
		goto L48
	}
L19:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 28, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 48, 4)))
	v156 = m.T0[v155].(func(*base.Module, int32, int32, int32, int32) int32)(m, v151, int32(8777533), int32(11), v24)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L4
	} else {
		goto L46
	}
L20:
	;
	F_my_error(m, int32(1041), int32(4096), int32(0))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L4
	} else {
		goto L45
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 144, 4))) = int32(0)
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 380, 1))))
	if v112 == int32(1) {
		goto L34
	} else {
		goto L35
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 144, 4))) = int32(0)
	if v74 == int32(1) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 384, 1))))
	if v93 == int32(1) {
		goto L29
	} else {
		goto L30
	}
L24:
	;
	v85 = F__ZN6String6appendEPKcm(m, v21+int32(136), int32(8783398), int32(5))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L4
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v91 = F__ZN6String6appendEPKcm(m, v21+int32(136), int32(8724459), int32(4))
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L4
	} else {
		goto L28
	}
L27:
	;
	goto L23
L28:
	;
	goto L23
L29:
	;
	v100 = F__ZN6String6appendEPKcm(m, v21+int32(136), int32(8735218), int32(8))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L4
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 28, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 140, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 144, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 48, 4)))
	v108 = m.T0[v107].(func(*base.Module, int32, int32, int32, int32) int32)(m, v103, v104, v105, v24)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L4
	} else {
		goto L33
	}
L32:
	;
	goto L31
L33:
	;
	goto L18
L34:
	;
	v119 = F__ZN6String6appendEPKcm(m, v21+int32(136), int32(8927359), int32(7))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L4
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 378, 1))))
	if v121 == int32(1) {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	goto L36
L38:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 28, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 140, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 144, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 48, 4)))
	v142 = m.T0[v141].(func(*base.Module, int32, int32, int32, int32) int32)(m, v137, v138, v139, v24)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L4
	} else {
		goto L44
	}
L39:
	;
	v128 = F__ZN6String6appendEPKcm(m, v21+int32(136), int32(8719396), int32(3))
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L4
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v134 = F__ZN6String6appendEPKcm(m, v21+int32(136), int32(8765739), int32(4))
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L4
	} else {
		goto L43
	}
L42:
	;
	goto L38
L43:
	;
	goto L38
L44:
	;
	goto L18
L45:
	;
	v1132 = int32(1)
	goto L5
L46:
	;
	goto L18
L47:
	;
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))))
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 102, 1))))
	v166 = v162 & (v163 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))) = uint8(v166)
	goto L49
L48:
	;
	goto L49
L49:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 152, 4)))
	if v168 == int32(0) {
		goto L8
	} else {
		goto L50
	}
L50:
	;
	v171 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 4))) = v171
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v24
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 2))) = uint16(v171)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 8))) = int64(343597383680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v21 + int32(30)
	goto L51
L51:
	;
	F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m, v168, v21+int32(8), int32(41625), int32(0))
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v197 = int32(m.ExcTag)
	v198 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 1))))
	if v201 == int32(1) {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 36, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 48, 4)))
	v194 = m.T0[v193].(func(*base.Module, int32, int32, int32, int32) int32)(m, v188, v189, v190, v191)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	goto L7
L56:
	;
	v204 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 1))) = uint8(v204)
	goto L59
L57:
	;
	goto L58
L58:
	;
	{
		m.ExcTag = uint32(v197)
		m.ExcVals[0] = uint64(v198)
		m.ExcPending = 1
	}
	goto L4
L59:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	F_my_free(m, v206)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	goto L58
L61:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L4
	} else {
		goto L63
	}
L62:
	;
	goto L60
L63:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L64:
	;
	v220 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, l2)
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L4
	} else {
		goto L65
	}
L65:
	;
	v1132 = v220
	goto L5
L66:
	;
	v225 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 4))) = v225
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 40, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 4, 4)))
	if v229 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 48, 4)))
	v232 = v230
	v235 = v229
	v236 = v228
	goto L70
L68:
	;
	v269 = v225
	goto L69
L69:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 36, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 116, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 48, 4)))
	v291 = m.T0[v290].(func(*base.Module, int32, int32, int32, int32) int32)(m, v287, v288, v269, v24)
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L4
	} else {
		goto L78
	}
L70:
	;
	v251 = F_strlen(m, v235)
	mBase = m.M
	v252 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, v21+int32(112), v235, v251)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L4
	} else {
		goto L72
	}
L71:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 4)))
	v269 = v267
	goto L69
L72:
	;
	v255 = v232 - int32(1)
	if v255 != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v256 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 1))) = uint8(v256)
	v263 = F__ZN6String6appendEPKcm(m, v21+int32(112), v21+int32(8), int32(1))
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L4
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 4, 4)))
	if v266 != 0 {
		v232 = v255
		v235 = v266
		v236 = v265
		goto L70
	} else {
		goto L77
	}
L76:
	;
	goto L75
L77:
	;
	goto L71
L78:
	;
	goto L6
L79:
	;
	v296 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 1))) = uint8(v296)
	goto L80
L80:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	F_my_free(m, v298)
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	goto L6
L82:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L4
	} else {
		goto L84
	}
L83:
	;
	goto L81
L84:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L85:
	;
	v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 1))))
	v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 102, 1))))
	v332 = v328 & (v329 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 1))) = uint8(v332)
	goto L87
L86:
	;
	goto L87
L87:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 320, 4)))
	if v334 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v564 = int32(0)
	v577 = v44 + int32(16)
	v578 = v7
	goto L142
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 144, 4))) = int32(0)
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 380, 1))))
	if v339 == int32(1) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v346 = F__ZN6String6appendEPKcm(m, v21+int32(136), int32(8927359), int32(7))
	mBase = m.M
	v347 = m.ExcPending
	if v347 != 0 {
		goto L4
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	v348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 379, 1))))
	if v348 == int32(1) {
		goto L95
	} else {
		goto L96
	}
L93:
	;
	goto L92
L94:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 32, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 140, 4)))
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 144, 4)))
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 4)))
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 48, 4)))
	v369 = m.T0[v368].(func(*base.Module, int32, int32, int32, int32) int32)(m, v364, v365, v366, v24)
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L4
	} else {
		goto L100
	}
L95:
	;
	v355 = F__ZN6String6appendEPKcm(m, v21+int32(136), int32(8719396), int32(3))
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L4
	} else {
		goto L98
	}
L96:
	;
	goto L97
L97:
	;
	v361 = F__ZN6String6appendEPKcm(m, v21+int32(136), int32(8765739), int32(4))
	mBase = m.M
	v362 = m.ExcPending
	if v362 != 0 {
		goto L4
	} else {
		goto L99
	}
L98:
	;
	goto L94
L99:
	;
	goto L94
L100:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 32, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 8, 4)))
	if v373 != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v374 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 1))))
	v375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 102, 1))))
	v378 = v374 & (v375 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 1))) = uint8(v378)
	goto L103
L102:
	;
	goto L103
L103:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 156, 4)))
	if v380 != 0 {
		goto L106
	} else {
		goto L107
	}
L104:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 40, 4)))
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 8, 4)))
	if v531 == int32(0) {
		goto L88
	} else {
		goto L141
	}
L105:
	;
	v497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 1))))
	if v497 != int32(1) {
		goto L104
	} else {
		goto L135
	}
L106:
	;
	v381 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 4))) = v381
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v24
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 2))) = uint16(v381)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 8))) = int64(343597383680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v21 + int32(30)
	goto L109
L107:
	;
	goto L108
L108:
	;
	v426 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 379, 1))))
	if v426 != int32(1) {
		goto L104
	} else {
		goto L122
	}
L109:
	;
	F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m, v380, v21+int32(8), int32(41625), int32(0))
	mBase = m.M
	v396 = m.ExcPending
	if v396 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v407 = int32(m.ExcTag)
	v408 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	v411 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 1))))
	if v411 == int32(1) {
		goto L114
	} else {
		goto L115
	}
L112:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 40, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 48, 4)))
	v404 = m.T0[v403].(func(*base.Module, int32, int32, int32, int32) int32)(m, v398, v399, v400, v401)
	mBase = m.M
	v405 = m.ExcPending
	if v405 != 0 {
		goto L111
	} else {
		goto L113
	}
L113:
	;
	goto L105
L114:
	;
	v414 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 1))) = uint8(v414)
	goto L117
L115:
	;
	goto L116
L116:
	;
	{
		m.ExcTag = uint32(v407)
		m.ExcVals[0] = uint64(v408)
		m.ExcPending = 1
	}
	goto L4
L117:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	F_my_free(m, v416)
	mBase = m.M
	v418 = m.ExcPending
	if v418 != 0 {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	goto L116
L119:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v424 = m.ExcPending
	if v424 != 0 {
		goto L4
	} else {
		goto L121
	}
L120:
	;
	goto L118
L121:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L122:
	;
	v429 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 4))) = v429
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 52, 4)))
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 4, 4)))
	if v433 != 0 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 60, 4)))
	v436 = v434
	v439 = v433
	v440 = v432
	goto L126
L124:
	;
	v473 = v429
	goto L125
L125:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 40, 4)))
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 116, 4)))
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 0, 4)))
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 48, 4)))
	v495 = m.T0[v494].(func(*base.Module, int32, int32, int32, int32) int32)(m, v491, v492, v473, v24)
	mBase = m.M
	v496 = m.ExcPending
	if v496 != 0 {
		goto L4
	} else {
		goto L134
	}
L126:
	;
	v455 = F_strlen(m, v439)
	mBase = m.M
	v456 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, v21+int32(112), v439, v455)
	mBase = m.M
	v457 = m.ExcPending
	if v457 != 0 {
		goto L4
	} else {
		goto L128
	}
L127:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 4)))
	v473 = v471
	goto L125
L128:
	;
	v459 = v436 - int32(1)
	if v459 != 0 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v460 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 1))) = uint8(v460)
	v467 = F__ZN6String6appendEPKcm(m, v21+int32(112), v21+int32(8), int32(1))
	mBase = m.M
	v468 = m.ExcPending
	if v468 != 0 {
		goto L4
	} else {
		goto L132
	}
L130:
	;
	goto L131
L131:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 4)))
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 4, 4)))
	if v470 != 0 {
		v436 = v459
		v439 = v470
		v440 = v469
		goto L126
	} else {
		goto L133
	}
L132:
	;
	goto L131
L133:
	;
	goto L127
L134:
	;
	goto L104
L135:
	;
	v500 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 1))) = uint8(v500)
	goto L136
L136:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	F_my_free(m, v502)
	mBase = m.M
	v504 = m.ExcPending
	if v504 != 0 {
		goto L138
	} else {
		goto L139
	}
L137:
	;
	goto L104
L138:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v510 = m.ExcPending
	if v510 != 0 {
		goto L4
	} else {
		goto L140
	}
L139:
	;
	goto L137
L140:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L141:
	;
	v534 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 0, 1))))
	v535 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 102, 1))))
	v538 = v534 & (v535 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 0, 1))) = uint8(v538)
	goto L88
L142:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 0, 4)))
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 4, 4)))
	if v582 == int32(0) {
		goto L144
	} else {
		goto L145
	}
L143:
	;
	v1132 = v1122
	goto L5
L144:
	;
	v1132 = int32(0)
	goto L5
L145:
	;
	goto L146
L146:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 12, 4)))
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 56, 4)))
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 60, 4)))
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 0, 4)))
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 48, 4)))
	v593 = m.T0[v592].(func(*base.Module, int32, int32, int32, int32) int32)(m, v587, v588, v589, int32(18485312))
	mBase = m.M
	v594 = m.ExcPending
	if v594 != 0 {
		goto L4
	} else {
		goto L147
	}
L147:
	;
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 12, 4)))
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 8, 4)))
	if v597 != 0 {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v598 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 1))))
	v599 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 102, 1))))
	v602 = v598 & (v599 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 1))) = uint8(v602)
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v605 = v604
	goto L150
L149:
	;
	v605 = v595
	goto L150
L150:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 20, 4)))
	v607 = int32(1)
	v608 = v578 + v607
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 0, 4)))
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v611)), 72, 4)))
	v613 = m.T0[v612].(func(*base.Module, int32, int64, int32) int32)(m, v606, base.I64_extend_i32_u(v608), v607)
	mBase = m.M
	v614 = m.ExcPending
	if v614 != 0 {
		goto L4
	} else {
		goto L151
	}
L151:
	;
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v615)), 20, 4)))
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 8, 4)))
	if v617 != 0 {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v618 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 0, 1))))
	v619 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 102, 1))))
	v622 = v618 & (v619 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 0, 1))) = uint8(v622)
	goto L154
L153:
	;
	goto L154
L154:
	;
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 316, 4)))
	switch v624 - int32(1) {
	case 0:
		goto L158
	default:
		goto L155
	case 2:
		goto L157
	case 3:
		goto L156
	}
L155:
	;
	v902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 12, 4)))
	if v902 != 0 {
		goto L222
	} else {
		goto L223
	}
L156:
	;
	v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 224, 4)))
	v836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v835)), 76, 4)))
	if v836 == v582 {
		goto L214
	} else {
		goto L215
	}
L157:
	;
	v675 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 4))) = v675
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 144, 4))) = v675
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 24, 4)))
	v680 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 90, 1))))
	if v680 != int32(1) {
		goto L171
	} else {
		goto L172
	}
L158:
	;
	v627 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 384, 1))))
	if v627 == int32(1) {
		goto L160
	} else {
		goto L161
	}
L159:
	;
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 44, 4)))
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 8, 4)))
	if v666 == int32(0) {
		goto L155
	} else {
		goto L170
	}
L160:
	;
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 16, 4)))
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 4))) = int32(0)
	F__ZL32get_partition_column_descriptionP3THDP14partition_infoP10p_elem_valR6String(m, v44, v631, v21+int32(112))
	mBase = m.M
	v637 = m.ExcPending
	if v637 != 0 {
		goto L4
	} else {
		goto L163
	}
L161:
	;
	goto L162
L162:
	;
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 44, 4)))
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v647)), 0, 4)))
	v649 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 48, 8)))
	if v649 != int64(9223372036854775807) {
		goto L165
	} else {
		goto L166
	}
L163:
	;
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 44, 4)))
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 116, 4)))
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 4)))
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 0, 4)))
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 48, 4)))
	v644 = m.T0[v643].(func(*base.Module, int32, int32, int32, int32) int32)(m, v639, v640, v641, v24)
	mBase = m.M
	v645 = m.ExcPending
	if v645 != 0 {
		goto L4
	} else {
		goto L164
	}
L164:
	;
	goto L159
L165:
	;
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 72, 4)))
	v654 = m.T0[v653].(func(*base.Module, int32, int64, int32) int32)(m, v647, v649, int32(0))
	mBase = m.M
	v655 = m.ExcPending
	if v655 != 0 {
		goto L4
	} else {
		goto L168
	}
L166:
	;
	goto L167
L167:
	;
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 48, 4)))
	v659 = m.T0[v658].(func(*base.Module, int32, int32, int32, int32) int32)(m, v647, int32(8773136), int32(8), v24)
	mBase = m.M
	v660 = m.ExcPending
	if v660 != 0 {
		goto L4
	} else {
		goto L169
	}
L168:
	;
	goto L159
L169:
	;
	goto L159
L170:
	;
	v669 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 0, 1))))
	v670 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 102, 1))))
	v673 = v669 & (v670 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 0, 1))) = uint8(v673)
	goto L155
L171:
	;
	v709 = v582 + int32(16)
	v712 = v679
	goto L176
L172:
	;
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16786552, 0, 4)))
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16786556, 0, 4)))
	v689 = F__ZN6String6appendEPKcm(m, v21+int32(112), v686, v688)
	mBase = m.M
	v690 = m.ExcPending
	if v690 != 0 {
		goto L4
	} else {
		goto L173
	}
L173:
	;
	if v679 == int32(0) {
		goto L171
	} else {
		goto L174
	}
L174:
	;
	v693 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 1))) = uint8(v693)
	v700 = F__ZN6String6appendEPKcm(m, v21+int32(112), v21+int32(8), int32(1))
	mBase = m.M
	v701 = m.ExcPending
	if v701 != 0 {
		goto L4
	} else {
		goto L175
	}
L175:
	;
	goto L171
L176:
	;
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 0, 4)))
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 4, 4)))
	if v723 != 0 {
		goto L178
	} else {
		goto L179
	}
L177:
	;
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 44, 4)))
	v818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 116, 4)))
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 4)))
	v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 0, 4)))
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 48, 4)))
	v822 = m.T0[v821].(func(*base.Module, int32, int32, int32, int32) int32)(m, v817, v818, v819, v24)
	mBase = m.M
	v823 = m.ExcPending
	if v823 != 0 {
		goto L4
	} else {
		goto L212
	}
L178:
	;
	v724 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 384, 1))))
	if v724 == int32(1) {
		goto L182
	} else {
		goto L183
	}
L179:
	;
	goto L180
L180:
	;
	goto L177
L181:
	;
	v804 = v712 - int32(1)
	if v804 == int32(0) {
		v709 = v722
		v712 = v804
		goto L176
	} else {
		goto L210
	}
L182:
	;
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 48, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v727) {
		goto L185
	} else {
		goto L186
	}
L183:
	;
	goto L184
L184:
	;
	v752 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 0, 8)))
	v753 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 13, 1))))
	if v753 == int32(0) {
		goto L193
	} else {
		goto L194
	}
L185:
	;
	v734 = F__ZN6String6appendEPKcm(m, v21+int32(112), int32(8897850), int32(1))
	mBase = m.M
	v735 = m.ExcPending
	if v735 != 0 {
		goto L4
	} else {
		goto L188
	}
L186:
	;
	goto L187
L187:
	;
	F__ZL32get_partition_column_descriptionP3THDP14partition_infoP10p_elem_valR6String(m, v44, v723, v21+int32(112))
	mBase = m.M
	v739 = m.ExcPending
	if v739 != 0 {
		goto L4
	} else {
		goto L189
	}
L188:
	;
	goto L187
L189:
	;
	v740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 48, 4)))
	if base.Ui32(v740) < base.Ui32(int32(2)) {
		goto L181
	} else {
		goto L190
	}
L190:
	;
	v743 = int32(41)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 1))) = uint8(v743)
	v750 = F__ZN6String6appendEPKcm(m, v21+int32(112), v21+int32(8), int32(1))
	mBase = m.M
	v751 = m.ExcPending
	if v751 != 0 {
		goto L4
	} else {
		goto L191
	}
L191:
	;
	goto L181
L192:
	;
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 144, 4)))
	if v766 == int32(0) {
		goto L181
	} else {
		goto L198
	}
L193:
	;
	v759 = F__ZN6String7set_intExbPK15charset_info_st(m, v21+int32(136), v752, int32(0), v24)
	mBase = m.M
	v760 = m.ExcPending
	if v760 != 0 {
		goto L4
	} else {
		goto L196
	}
L194:
	;
	goto L195
L195:
	;
	v764 = F__ZN6String7set_intExbPK15charset_info_st(m, v21+int32(136), v752, int32(1), v24)
	mBase = m.M
	v765 = m.ExcPending
	if v765 != 0 {
		goto L4
	} else {
		goto L197
	}
L196:
	;
	goto L192
L197:
	;
	goto L192
L198:
	;
	v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 140, 4)))
	v770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 4)))
	v771 = v770 + v766
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 124, 4)))
	if base.Ui32(v772) <= base.Ui32(v771) {
		goto L199
	} else {
		goto L200
	}
L199:
	;
	v774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 128, 4)))
	if base.Ui32(v774) <= base.Ui32(int32(4095)) {
		goto L202
	} else {
		goto L203
	}
L200:
	;
	goto L201
L201:
	;
	v787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 116, 4)))
	v789 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v787+v771)), 0, 1))) = uint8(v789)
	if v766 != 0 {
		goto L207
	} else {
		goto L208
	}
L202:
	;
	v780 = v774<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 128, 4))) = v780
	v782 = v780
	goto L204
L203:
	;
	v782 = v774
	goto L204
L204:
	;
	v784 = F__ZN13Binary_string11realloc_rawEm(m, v21+int32(116), v782+v771)
	mBase = m.M
	v785 = m.ExcPending
	if v785 != 0 {
		goto L4
	} else {
		goto L205
	}
L205:
	;
	if v784 != 0 {
		goto L181
	} else {
		goto L206
	}
L206:
	;
	goto L201
L207:
	;
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 116, 4)))
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 4)))
	base.MemoryCopy(m, v791+v792, v769, v766)
	goto L209
L208:
	;
	goto L209
L209:
	;
	v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 4))) = v795 + v766
	goto L181
L210:
	;
	v807 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 1))) = uint8(v807)
	v814 = F__ZN6String6appendEPKcm(m, v21+int32(112), v21+int32(8), int32(1))
	mBase = m.M
	v815 = m.ExcPending
	if v815 != 0 {
		goto L4
	} else {
		goto L211
	}
L211:
	;
	v709 = v722
	v712 = v804
	goto L176
L212:
	;
	v824 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 44, 4)))
	v826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 8, 4)))
	if v826 == int32(0) {
		goto L155
	} else {
		goto L213
	}
L213:
	;
	v829 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 0, 1))))
	v830 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 102, 1))))
	v833 = v829 & (v830 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 0, 1))) = uint8(v833)
	goto L155
L214:
	;
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838)), 44, 4)))
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839)), 0, 4)))
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v842)), 48, 4)))
	v844 = m.T0[v843].(func(*base.Module, int32, int32, int32, int32) int32)(m, v839, int32(8726418), int32(7), v24)
	mBase = m.M
	v845 = m.ExcPending
	if v845 != 0 {
		goto L4
	} else {
		goto L217
	}
L215:
	;
	goto L216
L216:
	;
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v835)), 56, 4)))
	if int32(19) < v857 {
		goto L155
	} else {
		goto L219
	}
L217:
	;
	v846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v846)), 44, 4)))
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v847)), 8, 4)))
	if v848 == int32(0) {
		goto L155
	} else {
		goto L218
	}
L218:
	;
	v851 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 0, 1))))
	v852 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v847)), 102, 1))))
	v855 = v851 & (v852 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 0, 1))) = uint8(v855)
	goto L155
L219:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4))) = int32(0)
	v862 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 48, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 8))) = v862
	v864 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v865 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v864)), 44, 4)))
	v869 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 0, 4)))
	v870 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 84, 4)))
	v871 = m.T0[v870].(func(*base.Module, int32, int32, int32) int32)(m, v865, v21+int32(8), int32(39))
	mBase = m.M
	v872 = m.ExcPending
	if v872 != 0 {
		goto L4
	} else {
		goto L220
	}
L220:
	;
	v873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873)), 44, 4)))
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v874)), 8, 4)))
	if v875 == int32(0) {
		goto L155
	} else {
		goto L221
	}
L221:
	;
	v878 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v875)), 0, 1))))
	v879 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v874)), 102, 1))))
	v882 = v878 & (v879 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v875)), 0, 1))) = uint8(v882)
	goto L155
L222:
	;
	v907 = v564
	v915 = v582 + int32(4)
	v918 = int32(0)
	goto L225
L223:
	;
	goto L224
L224:
	;
	F__ZL30store_schema_partitions_recordP3THDP5TABLES2_P17partition_elementP7handlerj(m, l0, l2, v582, v43, v564)
	mBase = m.M
	v1119 = m.ExcPending
	if v1119 != 0 {
		goto L4
	} else {
		goto L288
	}
L225:
	;
	v924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v915)), 0, 4)))
	v925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 4, 4)))
	if v925 == int32(0) {
		v564 = v907
		v577 = v581
		v578 = v608
		goto L142
	} else {
		goto L227
	}
L226:
	;
	v1132 = int32(1)
	goto L5
L227:
	;
	v928 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 16, 4)))
	v930 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v925)), 56, 4)))
	v931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v925)), 60, 4)))
	v933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v929)), 0, 4)))
	v934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v933)), 48, 4)))
	v935 = m.T0[v934].(func(*base.Module, int32, int32, int32, int32) int32)(m, v929, v930, v931, int32(18485312))
	mBase = m.M
	v936 = m.ExcPending
	if v936 != 0 {
		goto L4
	} else {
		goto L228
	}
L228:
	;
	v937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 16, 4)))
	v939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v938)), 8, 4)))
	if v939 != 0 {
		goto L229
	} else {
		goto L230
	}
L229:
	;
	v940 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 0, 1))))
	v941 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v938)), 102, 1))))
	v944 = v940 & (v941 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 0, 1))) = uint8(v944)
	v946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v947 = v946
	goto L231
L230:
	;
	v947 = v937
	goto L231
L231:
	;
	v948 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v947)), 24, 4)))
	v949 = int32(1)
	v950 = v918 + v949
	v953 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v948)), 0, 4)))
	v954 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v953)), 72, 4)))
	v955 = m.T0[v954].(func(*base.Module, int32, int64, int32) int32)(m, v948, base.I64_extend_i32_u(v950), v949)
	mBase = m.M
	v956 = m.ExcPending
	if v956 != 0 {
		goto L4
	} else {
		goto L232
	}
L232:
	;
	v957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v958 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v957)), 24, 4)))
	v959 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958)), 8, 4)))
	if v959 != 0 {
		goto L233
	} else {
		goto L234
	}
L233:
	;
	v960 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v959)), 0, 1))))
	v961 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958)), 102, 1))))
	v964 = v960 & (v961 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v959)), 0, 1))) = uint8(v964)
	goto L235
L234:
	;
	goto L235
L235:
	;
	F__ZL30store_schema_partitions_recordP3THDP5TABLES2_P17partition_elementP7handlerj(m, l0, l2, v925, v43, v907)
	mBase = m.M
	v967 = m.ExcPending
	if v967 != 0 {
		goto L4
	} else {
		goto L236
	}
L236:
	;
	v968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v968 != 0 {
		goto L237
	} else {
		goto L238
	}
L237:
	;
	v970 = l0 + int32(5244)
	v971 = F___pthread_mutex_lock(m, v970)
	mBase = m.M
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10408, 4)))
	if v973 != 0 {
		goto L241
	} else {
		goto L242
	}
L238:
	;
	goto L239
L239:
	;
	v1016 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v1017 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v1018 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 8, 4)))
	v1019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1018)), 32, 4)))
	v1020 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1019)), 3568, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1019)), 3568, 4))) = v1020 + int32(1)
	v1024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 8, 4)))
	v1025 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1024)), 32, 4)))
	v1026 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 10112, 8)))
	v1028 = v1026 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 10112, 8))) = v1028
	v1030 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 48, 4)))
	v1031 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 4544, 8)))
	if base.Ui64(v1031) < base.Ui64(v1028) {
		goto L262
	} else {
		goto L263
	}
L240:
	;
	if v990 != 0 {
		goto L254
	} else {
		goto L255
	}
L241:
	;
	v974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 0, 4)))
	v990 = v974
	goto L240
L242:
	;
	goto L243
L243:
	;
	v976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	switch v976 - int32(4) {
	case 0, 1:
		goto L250
	default:
		goto L245
	case 4, 5:
		goto L249
	case 6:
		goto L247
	case 8, 9, 10, 11:
		v988 = int32(1927)
		goto L244
	case 12, 13:
		goto L248
	case 14, 15:
		goto L246
	}
L244:
	;
	v990 = v988
	goto L240
L245:
	;
	v988 = int32(0)
	goto L244
L246:
	;
	v990 = int32(1159)
	goto L240
L247:
	;
	v990 = int32(4052)
	goto L240
L248:
	;
	v990 = int32(1053)
	goto L240
L249:
	;
	v982 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10446, 1))))
	if v982 != 0 {
		goto L251
	} else {
		goto L252
	}
L250:
	;
	v990 = int32(1317)
	goto L240
L251:
	;
	v983 = int32(4192)
	goto L253
L252:
	;
	v983 = int32(1969)
	goto L253
L253:
	;
	v990 = v983
	goto L240
L254:
	;
	v991 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10408, 4)))
	if v991 != 0 {
		goto L258
	} else {
		goto L259
	}
L255:
	;
	goto L256
L256:
	;
	v1014 = F___pthread_mutex_unlock(m, v970)
	mBase = m.M
	v1132 = int32(1)
	goto L5
L257:
	;
	F_my_message(m, v990, v1009, int32(0))
	mBase = m.M
	v1012 = m.ExcPending
	if v1012 != 0 {
		goto L4
	} else {
		goto L261
	}
L258:
	;
	v1009 = v991 + int32(4)
	goto L257
L259:
	;
	goto L260
L260:
	;
	v994 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v995 = int32(1000)
	v998 = base.I32_div_s(v990-v995, v995)
	v999 = int32(2)
	v1002 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994+v998<<(uint(v999)%32))), 0, 4)))
	v1004 = base.I32_rem_s(v990, v995)
	v1008 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1002+v1004<<(uint(v999)%32))), 0, 4)))
	v1009 = v1008
	goto L257
L261:
	;
	goto L256
L262:
	;
	F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v1025)
	mBase = m.M
	v1034 = m.ExcPending
	if v1034 != 0 {
		goto L4
	} else {
		goto L265
	}
L263:
	;
	goto L264
L264:
	;
	v1035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 1064, 4)))
	if v1035 == int32(0) {
		goto L267
	} else {
		goto L268
	}
L265:
	;
	goto L264
L266:
	;
	v1103 = v907 + int32(1)
	if v1099 == int32(0) {
		v907 = v1103
		v915 = v924
		v918 = v950
		goto L225
	} else {
		goto L285
	}
L267:
	;
	v1038 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 0, 4)))
	v1039 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1038)), 648, 4)))
	v1040 = m.T0[v1039].(func(*base.Module, int32, int32) int32)(m, v1017, v1016)
	mBase = m.M
	v1041 = m.ExcPending
	if v1041 != 0 {
		goto L4
	} else {
		goto L270
	}
L268:
	;
	goto L269
L269:
	;
	v1042 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 8, 4)))
	v1043 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1042)), 32, 4)))
	v1046 = m.G0
	v1048 = v1046 - int32(16)
	m.G0 = v1048
	v1051 = F_gettimeofday(m, v1048)
	mBase = m.M
	if v1051 == int32(0) {
		goto L273
	} else {
		goto L274
	}
L270:
	;
	v1099 = v1040
	goto L266
L271:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1035)), 16, 8))) = v1063
	v1070 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1043)), 10640, 4)))
	if v1070 != 0 {
		goto L277
	} else {
		goto L278
	}
L272:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8))) = v1063
	m.G0 = v1048 + int32(16)
	goto L271
L273:
	;
	v1054 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1048)), 8, 8)))
	v1055 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1048)), 0, 8)))
	v1063 = v1054 + v1055*int64(1000000)
	goto L272
L274:
	;
	goto L275
L275:
	;
	v1060 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8)))
	v1063 = v1060 + int64(1)
	goto L272
L276:
	;
	v1078 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 0, 4)))
	v1079 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078)), 648, 4)))
	v1080 = m.T0[v1079].(func(*base.Module, int32, int32) int32)(m, v1017, v1016)
	mBase = m.M
	v1081 = m.ExcPending
	if v1081 != 0 {
		goto L4
	} else {
		goto L280
	}
L277:
	;
	v1071 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 0, 8)))
	v1072 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1043)), 10648, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 0, 8))) = v1071 + (v1063 - v1072)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1043)), 10640, 4))) = int32(0)
	goto L279
L278:
	;
	goto L279
L279:
	;
	goto L276
L280:
	;
	v1082 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 1064, 4)))
	v1083 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 8, 4)))
	v1084 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1083)), 32, 4)))
	v1086 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1082)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1082)), 0, 8))) = v1086 + int64(1)
	v1090 = F_my_timer_microseconds(m)
	mBase = m.M
	v1091 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1082)), 16, 8)))
	v1093 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1082)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1082)), 8, 8))) = v1090 - v1091 + v1093
	F__Z24process_gap_time_trackerP3THDy(m, v1084, v1090)
	mBase = m.M
	v1097 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1082)), 24, 4)))
	if v1097 != 0 {
		goto L282
	} else {
		goto L283
	}
L281:
	;
	v1099 = v1080
	goto L266
L282:
	;
	F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v1084, v1097, v1090)
	mBase = m.M
	goto L284
L283:
	;
	goto L284
L284:
	;
	goto L281
L285:
	;
	v1106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 144, 4)))
	v1107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1106)), 236, 4)))
	v1108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1107)), 40, 4)))
	v1111 = int32(0)
	v1113 = F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb(m, l0, l2, v1108, v1107+int32(36), v1099, v1111, v1111)
	mBase = m.M
	v1114 = m.ExcPending
	if v1114 != 0 {
		goto L4
	} else {
		goto L286
	}
L286:
	;
	if v1113 == int32(0) {
		v907 = v1103
		v915 = v924
		v918 = v950
		goto L225
	} else {
		goto L287
	}
L287:
	;
	goto L226
L288:
	;
	v1120 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, l2)
	mBase = m.M
	v1121 = m.ExcPending
	if v1121 != 0 {
		goto L4
	} else {
		goto L289
	}
L289:
	;
	v1122 = int32(1)
	if v1120 == int32(0) {
		v564 = v564 + v1122
		v577 = v581
		v578 = v608
		goto L142
	} else {
		goto L290
	}
L290:
	;
	goto L143
L291:
	;
	v1148 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 132, 1))) = uint8(v1148)
	goto L292
L292:
	;
	v1150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 116, 4)))
	F_my_free(m, v1150)
	mBase = m.M
	v1152 = m.ExcPending
	if v1152 != 0 {
		goto L294
	} else {
		goto L295
	}
L293:
	;
	goto L3
L294:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v1158 = m.ExcPending
	if v1158 != 0 {
		goto L4
	} else {
		goto L296
	}
L295:
	;
	goto L293
L296:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L297:
	;
	v1184 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 132, 1))) = uint8(v1184)
	goto L300
L298:
	;
	goto L299
L299:
	;
	v1197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 156, 1))))
	if v1197 == int32(1) {
		goto L306
	} else {
		goto L307
	}
L300:
	;
	v1186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 116, 4)))
	F_my_free(m, v1186)
	mBase = m.M
	v1188 = m.ExcPending
	if v1188 != 0 {
		goto L302
	} else {
		goto L303
	}
L301:
	;
	goto L299
L302:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v1196 = m.ExcPending
	if v1196 != 0 {
		goto L304
	} else {
		goto L305
	}
L303:
	;
	goto L301
L304:
	;
	return int32(0)
L305:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L306:
	;
	v1200 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 156, 1))) = uint8(v1200)
	goto L309
L307:
	;
	goto L308
L308:
	;
	{
		m.ExcTag = uint32(v1177)
		m.ExcVals[0] = uint64(v1178)
		m.ExcPending = 1
	}
	goto L304
L309:
	;
	v1202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 140, 4)))
	F_my_free(m, v1202)
	mBase = m.M
	v1204 = m.ExcPending
	if v1204 != 0 {
		goto L311
	} else {
		goto L312
	}
L310:
	;
	goto L308
L311:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v1210 = m.ExcPending
	if v1210 != 0 {
		goto L304
	} else {
		goto L313
	}
L312:
	;
	goto L310
L313:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L314:
	;
	v1215 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 156, 1))) = uint8(v1215)
	goto L317
L315:
	;
	goto L316
L316:
	;
	m.G0 = v21 + int32(224)
	return v1132
L317:
	;
	v1217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 140, 4)))
	F_my_free(m, v1217)
	mBase = m.M
	v1219 = m.ExcPending
	if v1219 != 0 {
		goto L319
	} else {
		goto L320
	}
L318:
	;
	goto L316
L319:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v1225 = m.ExcPending
	if v1225 != 0 {
		goto L304
	} else {
		goto L321
	}
L320:
	;
	goto L318
L321:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL28get_statement_id_as_hash_keyPKvPmc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(4)
	return l0 + int32(32)
}
func F__ZL28native_password_authenticateP13st_plugin_vioP25st_mysql_server_auth_info(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v20 float64
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1056, 4)))
	v11 = v9 + int32(10412)
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 10432, 1))))
	if v12 != 0 {
		v18 = v11
		for {
			v20 = F_my_rnd(m, v9+int32(1776))
			mBase = m.M
			v25 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(v20, float64(94)), float64(33)))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v25)
			v28 = v18 + int32(1)
			if base.Ui32(v28) < base.Ui32(v9+int32(10432)) {
				v18 = v28
				continue
			} else {
				break
			}
			break
		}
		v33 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))) = uint8(v33)
	} else {
	}
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v38 = m.T0[v37].(func(*base.Module, int32, int32, int32) int32)(m, l0, v11, int32(21))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		return int32(0)
	} else {
		if v38 == int32(0) {
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v49 = m.T0[v48].(func(*base.Module, int32, int32) int32)(m, l0, v7+int32(12))
			mBase = m.M
			v50 = m.ExcPending
			if v50 != 0 {
				return int32(0)
			} else {
				if int32(0) <= v49 {
					v53 = int32(-1)
				} else {
					v53 = int32(2)
				}
				v54 = v53
				m.G0 = v7 + int32(16)
				return v54
			}
		} else {
			v54 = int32(2)
			m.G0 = v7 + int32(16)
			return v54
		}
	}
}
func F__ZL28row_ins_foreign_fill_virtualP10upd_node_tPKhP12dict_index_tS0_P14dict_foreign_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68, v68__h uint64
	_, _ = v68, v68__h
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v90 int32
	_ = v90
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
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
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214, v214__h uint64
	_, _ = v214, v214__h
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v230 int32
	_ = v230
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
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v278 int64
	_ = v278
	var v280 int64
	_ = v280
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v334 int32
	_ = v334
	var v368 int32
	_ = v368
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v490 int32
	_ = v490
	var v518 int32
	_ = v518
	var v519 int64
	_ = v519
	var v525 int32
	_ = v525
	v28 = m.G0
	v30 = v28 - int32(640)
	m.G0 = v30
	v32 = m.G1
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(372))), 0, 4)))
	goto L1
L1:
	;
	v36 = int32(300)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 32, 2))) = uint16(v36)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v48 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, l1, l2, v30+int32(32), int32(base.Ui32(v40)>>(uint(int32(20))%32))&int32(1023), int32(-1), l0+int32(136))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L2
	} else {
		goto L3
	}
L2:
	;
	return int32(0)
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4))) = int32(0)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 52, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 44, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v62 = F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t(m, int32(1), l2, l1, v48, v55, v30+int32(636), v61)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4))) = v62
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 4))) = int32(0)
	v68, v68__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v30, int32(8), v68, v68__h)
	goto L5
L5:
	;
	v72 = v30 + int32(24)
	v77 = F__Z30innobase_allocate_row_for_vcolP3THDPK12dict_index_tPP16mem_block_info_tPP5TABLEP12VCOL_STORAGE(m, v35, l2, v72, v30+int32(28), v30+int32(8))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v518 = int32(m.ExcTag)
	v519 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v30
	F__ZN11ib_vcol_rowD2Ev(m, v30+int32(8))
	mBase = m.M
	v525 = m.ExcPending
	if v525 != 0 {
		goto L2
	} else {
		goto L70
	}
L8:
	;
	v79 = int32(13)
	if v77 == int32(0) {
		v368 = v79
		goto L9
	} else {
		goto L10
	}
L9:
	;
	goto L55
L10:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
	if v82 == int32(0) {
		v368 = v79
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v90 = v54 + int32(4)
	v98 = int32(0)
	v100 = v65
	goto L12
L12:
	;
	v120 = v98 & int32(65535)
	if base.Ui32(v120) < base.Ui32(int32(base.Ui32(v56)>>(uint(int32(10))%32))&int32(1023)) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4))) = v100
	v368 = int32(0)
	goto L9
L14:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	if v122 == int32(0) {
		v334 = v100
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	goto L13
L17:
	;
	v98 = v98 + int32(1)
	v100 = v334
	goto L12
L18:
	;
	v126 = v120 << (uint(int32(5)) % 32)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 56, 4)))
	v129 = v126 + v128
	v130 = v122
	v131 = v90
	goto L19
L19:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 4)))
	v158 = base.B2i32(base.Ui32(v157) < base.Ui32(v129))
	if base.Ui32(v157) < base.Ui32(v129) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v159 == v90 {
		v334 = v100
		goto L17
	} else {
		goto L28
	}
L21:
	;
	v159 = v131
	goto L23
L22:
	;
	v159 = v130
	goto L23
L23:
	;
	if base.Ui32(v157) < base.Ui32(v129) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v162 = int32(4)
	goto L26
L25:
	;
	v162 = int32(0)
	goto L26
L26:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130+v162)), 0, 4)))
	if v164 != 0 {
		v130 = v164
		v131 = v159
		goto L19
	} else {
		goto L27
	}
L27:
	;
	goto L20
L28:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 16, 4)))
	if base.Ui32(v129) < base.Ui32(v166) {
		v334 = v100
		goto L17
	} else {
		goto L29
	}
L29:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4)))
	v171 = int32(0)
	v175 = F__Z27innobase_get_computed_valueP8dtuple_tPK12dict_v_col_tPK12dict_index_tPP16mem_block_info_tS8_PK12dict_field_tP3THDP5TABLEPhPK12dict_table_tPK5upd_tb(m, v168, v129, l2, v72, v169, v171, v170, v82, v171, v171, v171)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L7
	} else {
		goto L30
	}
L30:
	;
	v177 = int32(103)
	if v175 == int32(0) {
		v368 = v177
		goto L9
	} else {
		goto L31
	}
L31:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 16, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 8, 4)))
	v183 = int32(24)
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182+v183)), 0, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182+int32(36))), 0, 4)))
	v190 = v188 + v183
	if base.Ui32(v185) < base.Ui32(v190) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v193 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v181, int32(20))
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L7
	} else {
		goto L35
	}
L33:
	;
	v200 = v190
	v201 = v182
	v202 = v188
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201+int32(36))), 0, 4))) = v200
	v208 = v180 + v100<<(uint(int32(5))%32)
	v209 = v201 + v202
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 28, 4))) = v209
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 16, 4))) = v211
	v213 = int32(0)
	base.Simd_p_fx0(m, v175, v209)
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217+int32(44))), 0, 4)))
	if base.Ui32(int32(base.Ui32(v220)>>(uint(int32(20))%32))&int32(1023)) <= base.Ui32(v120) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193+int32(36))), 0, 4)))
	v200 = v197 + int32(24)
	v201 = v193
	v202 = v197
	goto L34
L36:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8879289), int32(8574800), int32(117))
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L7
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v231 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 2, 2))) = uint16(v231)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 2))) = uint16(v98)
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 56, 4)))
	v236 = v235 + v126
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 4, 1))))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 24, 4)))
	v241 = v237 | v238&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 24, 4))) = v241
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 20, 4))) = v243
	v247 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 5, 2))))
	v250 = v241&int32(-16776961) | v247<<(uint(int32(8))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 24, 4))) = v250
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 4, 4)))
	v257 = v250&int32(-117440513) | v254&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 24, 4))) = v257
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 24, 4))) = v257&int32(-939524097) | v261&int32(939524096)
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4)))
	v272 = F__Z27innobase_get_computed_valueP8dtuple_tPK12dict_v_col_tPK12dict_index_tPP16mem_block_info_tS8_PK12dict_field_tP3THDP5TABLEPhPK12dict_table_tPK5upd_tb(m, v266, v129, l2, v72, v267, v231, v268, v82, v231, v57, v231)
	mBase = m.M
	v273 = m.ExcPending
	if v273 != 0 {
		goto L7
	} else {
		goto L40
	}
L39:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L40:
	;
	if v272 == int32(0) {
		v368 = v177
		goto L9
	} else {
		goto L41
	}
L41:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 24, 4))) = v276
	v278 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 16, 8))) = v278
	v280 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 8, 8))) = v280
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 28, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 8, 4)))
	if v283 != base.I32_wrap_i64(v278) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v286 = int32(1)
	v98 = v98 + v286
	v100 = v100 + v286
	goto L12
L43:
	;
	goto L44
L44:
	;
	if v283 == int32(-1) {
		v334 = v100
		goto L17
	} else {
		goto L45
	}
L45:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208+int32(8))), 0, 4)))
	v296 = int32(0)
	if v283 == v296 {
		v320 = v296
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v334 = v100 + base.B2i32(v320 != int32(0))
	goto L17
L47:
	;
	goto L46
L48:
	;
	v301 = v292
	v302 = v295
	v303 = v283
	goto L49
L49:
	;
	v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 1))))
	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 1))))
	if v307 == v308 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v320 = v307 - v308
	goto L47
L51:
	;
	v310 = int32(1)
	v315 = v303 - v310
	if v315 != 0 {
		v301 = v301 + v310
		v302 = v302 + v310
		v303 = v315
		goto L49
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	goto L50
L54:
	;
	v320 = v296
	goto L47
L55:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 4)))
	if v384 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	m.ExcPending = 0
	m.G0 = v30
	F__ZSt9terminatev(m)
	mBase = m.M
	v490 = m.ExcPending
	if v490 != 0 {
		goto L7
	} else {
		goto L69
	}
L58:
	;
	m.G0 = v30 + int32(640)
	return v368
L59:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
	if v387 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	F__Z26innobase_free_row_for_vcolP12VCOL_STORAGE(m, v30+int32(8))
	mBase = m.M
	v391 = m.ExcPending
	if v391 != 0 {
		goto L57
	} else {
		goto L63
	}
L61:
	;
	v393 = v384
	goto L62
L62:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 8, 4)))
	if v394 == int32(0) {
		goto L58
	} else {
		goto L64
	}
L63:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 4)))
	v393 = v392
	goto L62
L64:
	;
	v397 = v394
	goto L65
L65:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v393, v397)
	mBase = m.M
	v426 = m.ExcPending
	if v426 != 0 {
		goto L57
	} else {
		goto L67
	}
L66:
	;
	goto L58
L67:
	;
	if v424 != 0 {
		v397 = v424
		goto L65
	} else {
		goto L68
	}
L68:
	;
	goto L66
L69:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L70:
	;
	{
		m.ExcTag = uint32(v518)
		m.ExcVals[0] = uint64(v519)
		m.ExcPending = 1
	}
	goto L2
}

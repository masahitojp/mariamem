package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL26i_s_cmp_per_index_fill_lowP3THDP10TABLE_LISTP4Itemm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int64
	_ = v96
	var v97 int64
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v140 int32
	_ = v140
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v179 int64
	_ = v179
	var v180 int64
	_ = v180
	var v183 int32
	_ = v183
	var v211 int32
	_ = v211
	var v222 int32
	_ = v222
	var __phi222 int32
	_ = __phi222
	var v223 int32
	_ = v223
	var __phi223 int32
	_ = __phi223
	var v238 int64
	_ = v238
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v286 int32
	_ = v286
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v326 int64
	_ = v326
	var v334 int32
	_ = v334
	var v345 int32
	_ = v345
	var __phi345 int32
	_ = __phi345
	var v346 int32
	_ = v346
	var __phi346 int32
	_ = __phi346
	var v361 int64
	_ = v361
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403, v403__h uint64
	_, _ = v403, v403__h
	var v404 int32
	_ = v404
	var v405, v405__h uint64
	_, _ = v405, v405__h
	var v406 int64
	_ = v406
	var v407 int32
	_ = v407
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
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
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v540 int32
	_ = v540
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v573 int32
	_ = v573
	var v578 int32
	_ = v578
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v604 int32
	_ = v604
	var v651 int32
	_ = v651
	var v652 int64
	_ = v652
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v669 int32
	_ = v669
	var v674 int32
	_ = v674
	var v676 int32
	_ = v676
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v687 int32
	_ = v687
	var v689 int32
	_ = v689
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v703 int32
	_ = v703
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v714 int32
	_ = v714
	var v718 int32
	_ = v718
	var v722 int32
	_ = v722
	var v731 int32
	_ = v731
	var v740 int32
	_ = v740
	var v742 int32
	_ = v742
	var v758 int32
	_ = v758
	var v766 int64
	_ = v766
	var v770 int32
	_ = v770
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v776 int32
	_ = v776
	var v778 int64
	_ = v778
	var v780 int32
	_ = v780
	var v784 int32
	_ = v784
	var v789 int32
	_ = v789
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v795 int32
	_ = v795
	var v797 int64
	_ = v797
	var v799 int32
	_ = v799
	var v803 int32
	_ = v803
	var v809 int32
	_ = v809
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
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
	var v825 int32
	_ = v825
	var v828 int32
	_ = v828
	var v831 int32
	_ = v831
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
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
	var v853 int32
	_ = v853
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v863 int32
	_ = v863
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v875 int32
	_ = v875
	var v877 int32
	_ = v877
	var v879 int32
	_ = v879
	var v880 int32
	_ = v880
	var v881 int32
	_ = v881
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v887 int32
	_ = v887
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v901 int32
	_ = v901
	var v902 int32
	_ = v902
	var v905 int32
	_ = v905
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v909 int64
	_ = v909
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v917 int32
	_ = v917
	var v918 int32
	_ = v918
	var v920 int32
	_ = v920
	var v921 int32
	_ = v921
	var v922 int32
	_ = v922
	var v923 int32
	_ = v923
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v929 int32
	_ = v929
	var v930 int32
	_ = v930
	var v931 int64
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
	var v938 int64
	_ = v938
	var v940 int32
	_ = v940
	var v941 int32
	_ = v941
	var v942 int32
	_ = v942
	var v943 int32
	_ = v943
	var v944 int32
	_ = v944
	var v945 int64
	_ = v945
	var v947 int64
	_ = v947
	var v949 int32
	_ = v949
	var v950 int32
	_ = v950
	var v951 int32
	_ = v951
	var v952 int32
	_ = v952
	var v953 int32
	_ = v953
	var v954 int64
	_ = v954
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
	var v961 int64
	_ = v961
	var v963 int64
	_ = v963
	var v965 int32
	_ = v965
	var v966 int32
	_ = v966
	var v967 int32
	_ = v967
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v970 int32
	_ = v970
	var v973 int32
	_ = v973
	var v983 int32
	_ = v983
	var v984 int32
	_ = v984
	var v985 int32
	_ = v985
	var v989 int32
	_ = v989
	var v992 int32
	_ = v992
	var v996 int32
	_ = v996
	var v998 int32
	_ = v998
	var v1000 int32
	_ = v1000
	var v1010 int32
	_ = v1010
	var v1013 int32
	_ = v1013
	var v1018 int32
	_ = v1018
	var v1020 int32
	_ = v1020
	var v1023 int32
	_ = v1023
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1028 int32
	_ = v1028
	var v1029 int32
	_ = v1029
	var v1031 int32
	_ = v1031
	var v1033 int32
	_ = v1033
	var v1039 int32
	_ = v1039
	var v1040 int32
	_ = v1040
	var v1047 int32
	_ = v1047
	var v1051 int32
	_ = v1051
	var v1053 int32
	_ = v1053
	var v1055 int32
	_ = v1055
	var v1056 int32
	_ = v1056
	var v1058 int32
	_ = v1058
	var v1062 int32
	_ = v1062
	var v1066 int32
	_ = v1066
	var v1075 int32
	_ = v1075
	var v1084 int32
	_ = v1084
	var v1085 int32
	_ = v1085
	var v1090 int32
	_ = v1090
	var v1109 int32
	_ = v1109
	var v1111 int32
	_ = v1111
	var v1133 int32
	_ = v1133
	var v1134 int32
	_ = v1134
	var v1137 int32
	_ = v1137
	var v1162 int32
	_ = v1162
	var v1165 int32
	_ = v1165
	var v1175 int32
	_ = v1175
	var v1176 int32
	_ = v1176
	var v1177 int32
	_ = v1177
	var v1181 int32
	_ = v1181
	var v1184 int32
	_ = v1184
	var v1188 int32
	_ = v1188
	var v1190 int32
	_ = v1190
	var v1192 int32
	_ = v1192
	var v1204 int32
	_ = v1204
	var v1205 int32
	_ = v1205
	var v1207 int32
	_ = v1207
	var v1208 int32
	_ = v1208
	var v1210 int32
	_ = v1210
	var v1214 int32
	_ = v1214
	var v1220 int32
	_ = v1220
	var v1225 int32
	_ = v1225
	var v1226 int64
	_ = v1226
	var v1230 int32
	_ = v1230
	var v1231 int32
	_ = v1231
	var v1232 int32
	_ = v1232
	var v1234 int32
	_ = v1234
	var v1239 int32
	_ = v1239
	var v1240 int32
	_ = v1240
	var v1241 int32
	_ = v1241
	var v1243 int32
	_ = v1243
	var v1250 int32
	_ = v1250
	v4 = int32(0)
	v24 = m.G0
	v26 = v24 - int32(448)
	m.G0 = v26
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 116, 4)))
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746558, 0, 1))))
	if v31 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v26 + int32(448)
	return v1250
L2:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4))) = v34
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1012), int32(8682909), v26+int32(16))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v46 = F___pthread_mutex_lock(m, int32(27744980))
	mBase = m.M
	v48 = v26 + int32(440)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 436, 4))) = v48
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 440, 8))) = int64(0)
	goto L7
L5:
	;
	return int32(0)
L6:
	;
	v1250 = v4
	goto L1
L7:
	;
	v53 = v26 + int32(436)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619264, 0, 4)))
	v56 = m.G0
	v58 = v56 - int32(16)
	m.G0 = v58
	if v55 != int32(27619268) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L160
L9:
	;
	v651 = int32(m.ExcTag)
	v652 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v656 = v26 + int32(436)
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 440, 4)))
	if v657 != 0 {
		goto L156
	} else {
		goto L157
	}
L10:
	;
	v63 = v26 + int32(440)
	v68 = v55
	goto L13
L11:
	;
	goto L12
L12:
	;
	m.G0 = v58 + int32(16)
	goto L8
L13:
	;
	v88 = v58 + int32(12)
	v90 = v58 + int32(8)
	v92 = v68 + int32(16)
	v94 = v26 + int32(440)
	if v63 != v94 {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	goto L12
L15:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4)))
	if v397 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L16:
	;
	if base.Ui64(v97) < base.Ui64(v96) {
		goto L51
	} else {
		goto L52
	}
L17:
	;
	v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 8)))
	v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 8)))
	if base.Ui64(v97) <= base.Ui64(v96) {
		goto L16
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	if v63 != v102 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L19
L21:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	if v211 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L22:
	;
	if v101 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	v183 = v63
	goto L24
L24:
	;
	if v101 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L25:
	;
	v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 8)))
	v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 16, 8)))
	if base.Ui64(v179) <= base.Ui64(v180) {
		goto L21
	} else {
		goto L35
	}
L26:
	;
	v107 = v63
	goto L29
L27:
	;
	goto L28
L28:
	;
	v140 = v101
	goto L32
L29:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 8, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	if v107 == v130 {
		v107 = v129
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v157 = v129
	goto L25
L32:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4, 4)))
	if v155 != 0 {
		v140 = v155
		goto L32
	} else {
		goto L34
	}
L33:
	;
	v157 = v140
	goto L25
L34:
	;
	goto L33
L35:
	;
	v183 = v157
	goto L24
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v63
	v396 = v63
	goto L15
L37:
	;
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v183
	v396 = v183 + int32(4)
	goto L15
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v94
	v396 = v94
	goto L15
L40:
	;
	goto L41
L41:
	;
	__phi222 = v94
	__phi223 = v211
	v222 = __phi222
	v223 = __phi223
	goto L42
L42:
	;
	v238 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 16, 8)))
	if base.Ui64(v179) < base.Ui64(v238) {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v223
	v396 = v245
	goto L15
L44:
	;
	goto L43
L45:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
	if v240 != 0 {
		__phi222 = v223
		__phi223 = v240
		v222 = __phi222
		v223 = __phi223
		goto L42
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	if base.Ui64(v179) <= base.Ui64(v238) {
		v245 = v222
		goto L44
	} else {
		goto L49
	}
L48:
	;
	v245 = v223
	goto L44
L49:
	;
	v243 = v223 + int32(4)
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 4, 4)))
	if v244 != 0 {
		__phi222 = v243
		__phi223 = v244
		v222 = __phi222
		v223 = __phi223
		goto L42
	} else {
		goto L50
	}
L50:
	;
	v245 = v243
	goto L44
L51:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
	if v249 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	goto L53
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = v63
	v396 = v90
	goto L15
L54:
	;
	if v303 != v94 {
		goto L65
	} else {
		goto L66
	}
L55:
	;
	v253 = v63
	goto L58
L56:
	;
	goto L57
L57:
	;
	v286 = v249
	goto L61
L58:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 8, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 4)))
	if v253 != v276 {
		v253 = v275
		goto L58
	} else {
		goto L60
	}
L59:
	;
	v303 = v275
	goto L54
L60:
	;
	goto L59
L61:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4)))
	if v301 != 0 {
		v286 = v301
		goto L61
	} else {
		goto L63
	}
L62:
	;
	v303 = v286
	goto L54
L63:
	;
	goto L62
L64:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	if v334 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L65:
	;
	v326 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 16, 8)))
	if base.Ui64(v326) <= base.Ui64(v96) {
		goto L64
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	if v249 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	goto L67
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v63
	v396 = v26 + int32(444)
	goto L15
L70:
	;
	goto L71
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v303
	v396 = v303
	goto L15
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v94
	v396 = v94
	goto L15
L73:
	;
	goto L74
L74:
	;
	__phi345 = v94
	__phi346 = v334
	v345 = __phi345
	v346 = __phi346
	goto L75
L75:
	;
	v361 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 16, 8)))
	if base.Ui64(v96) < base.Ui64(v361) {
		goto L78
	} else {
		goto L79
	}
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v346
	v396 = v368
	goto L15
L77:
	;
	goto L76
L78:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4)))
	if v363 != 0 {
		__phi345 = v346
		__phi346 = v363
		v345 = __phi345
		v346 = __phi346
		goto L75
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	if base.Ui64(v96) <= base.Ui64(v361) {
		v368 = v345
		goto L77
	} else {
		goto L82
	}
L81:
	;
	v368 = v346
	goto L77
L82:
	;
	v366 = v346 + int32(4)
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 4, 4)))
	if v367 != 0 {
		__phi345 = v366
		__phi346 = v367
		v345 = __phi345
		v346 = __phi346
		goto L75
	} else {
		goto L83
	}
L83:
	;
	v368 = v366
	goto L77
L84:
	;
	v400 = F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIy15page_zip_stat_tEEPvEELb1EE8allocateEmPKS6_jbb(m)
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L9
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
	if v549 != 0 {
		goto L145
	} else {
		goto L146
	}
L87:
	;
	v402 = int32(0)
	v403, v403__h = base.Simd_p_v128_load_rng(m, v92, v402, int32(0), int32(32))
	v404 = int32(16)
	v405, v405__h = base.Simd_p_v128_load_nc(m, v92, v404)
	v406 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 32, 8)))
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 8, 4))) = v407
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 4, 4))) = v402
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 48, 8))) = v406
	base.Simd_p_v128_store(m, v400, int32(32), v405, v405__h)
	base.Simd_p_v128_store(m, v400, v404, v403, v403__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 0, 4))) = v402
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4))) = v400
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 4)))
	if v420 != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v420
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4)))
	v423 = v422
	goto L90
L89:
	;
	v423 = v400
	goto L90
L90:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	v428 = base.B2i32(v424 == v423)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 12, 1))) = uint8(v428)
	if v424 == v423 {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4))) = v540 + int32(1)
	goto L86
L92:
	;
	goto L91
L93:
	;
	v431 = v423
	goto L94
L94:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 8, 4)))
	v436 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 12, 1))))
	if v436 != 0 {
		goto L92
	} else {
		goto L96
	}
L95:
	;
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 4)))
	if v496 != v431 {
		goto L127
	} else {
		goto L128
	}
L96:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 8, 4)))
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
	if v438 == v435 {
		goto L99
	} else {
		goto L100
	}
L97:
	;
	goto L95
L98:
	;
	if v424 != v437 {
		v431 = v437
		goto L94
	} else {
		goto L125
	}
L99:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 4, 4)))
	if v440 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L100:
	;
	goto L101
L101:
	;
	if v438 == int32(0) {
		goto L97
	} else {
		goto L123
	}
L102:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 4)))
	if v450 == v431 {
		goto L106
	} else {
		goto L107
	}
L103:
	;
	v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 12, 1))))
	if v443 != 0 {
		goto L102
	} else {
		goto L104
	}
L104:
	;
	v444 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 12, 1))) = uint8(v444)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 12, 1))) = uint8(base.B2i32(v424 == v437))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 12, 1))) = uint8(v444)
	goto L98
L105:
	;
	v469 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 12, 1))) = uint8(v469)
	v471 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 12, 1))) = uint8(v471)
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 4)))
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 4))) = v474
	if v474 != 0 {
		goto L116
	} else {
		goto L117
	}
L106:
	;
	v467 = v435
	v468 = v437
	goto L105
L107:
	;
	goto L108
L108:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 4, 4)))
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 4, 4))) = v453
	if v453 != 0 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 8, 4))) = v435
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 8, 4)))
	v457 = v456
	goto L111
L110:
	;
	v457 = v437
	goto L111
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 8, 4))) = v457
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 0, 4)))
	if v459 == v435 {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 4))) = v435
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 8, 4))) = v452
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 8, 4)))
	v467 = v452
	v468 = v465
	goto L105
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 0, 4))) = v452
	goto L112
L114:
	;
	goto L115
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 4, 4))) = v452
	goto L112
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 8, 4))) = v468
	goto L118
L117:
	;
	goto L118
L118:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 8, 4))) = v477
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4)))
	if v479 == v468 {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 4, 4))) = v468
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 8, 4))) = v473
	goto L91
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4))) = v473
	goto L119
L121:
	;
	goto L122
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 4, 4))) = v473
	goto L119
L123:
	;
	v487 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 12, 1))))
	if v487 != 0 {
		goto L97
	} else {
		goto L124
	}
L124:
	;
	v488 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 12, 1))) = uint8(v488)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 12, 1))) = uint8(base.B2i32(v424 == v437))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 12, 1))) = uint8(v488)
	goto L98
L125:
	;
	goto L92
L126:
	;
	v514 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 12, 1))) = uint8(v514)
	v516 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 12, 1))) = uint8(v516)
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 4, 4)))
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 4, 4))) = v519
	if v519 != 0 {
		goto L137
	} else {
		goto L138
	}
L127:
	;
	v512 = v435
	v513 = v437
	goto L126
L128:
	;
	goto L129
L129:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 4))) = v498
	if v498 != 0 {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 8, 4))) = v435
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 8, 4)))
	v502 = v501
	goto L132
L131:
	;
	v502 = v437
	goto L132
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 8, 4))) = v502
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 0, 4)))
	if v504 == v435 {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 4, 4))) = v435
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 8, 4))) = v496
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 8, 4)))
	v512 = v496
	v513 = v510
	goto L126
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 0, 4))) = v496
	goto L133
L135:
	;
	goto L136
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 4, 4))) = v496
	goto L133
L137:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 8, 4))) = v513
	goto L139
L138:
	;
	goto L139
L139:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 8, 4))) = v522
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 0, 4)))
	if v524 == v513 {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 0, 4))) = v513
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 8, 4))) = v518
	goto L92
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 0, 4))) = v518
	goto L140
L142:
	;
	goto L143
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 4, 4))) = v518
	goto L140
L144:
	;
	if v604 != int32(27619268) {
		v68 = v604
		goto L13
	} else {
		goto L154
	}
L145:
	;
	v551 = v549
	goto L148
L146:
	;
	goto L147
L147:
	;
	v578 = v68
	goto L151
L148:
	;
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 0, 4)))
	if v573 != 0 {
		v551 = v573
		goto L148
	} else {
		goto L150
	}
L150:
	;
	v604 = v551
	goto L144
L151:
	;
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 8, 4)))
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 4)))
	if v578 != v598 {
		v578 = v597
		goto L151
	} else {
		goto L153
	}
L152:
	;
	v604 = v597
	goto L144
L153:
	;
	goto L152
L154:
	;
	goto L14
L155:
	;
	{
		m.ExcTag = uint32(v651)
		m.ExcVals[0] = uint64(v652)
		m.ExcPending = 1
	}
	goto L5
L156:
	;
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 0, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIy15page_zip_stat_tEENS_19__map_value_compareIyS3_NS_4lessIyEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m, v656, v658)
	mBase = m.M
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 4, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIy15page_zip_stat_tEENS_19__map_value_compareIyS3_NS_4lessIyEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m, v656, v660)
	mBase = m.M
	F___wrap_free(m, v657)
	mBase = m.M
	goto L158
L157:
	;
	goto L158
L158:
	;
	goto L155
L159:
	;
	v1239 = v26 + int32(436)
	v1240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 440, 4)))
	if v1240 != 0 {
		goto L356
	} else {
		goto L357
	}
L160:
	;
	v665 = F___pthread_mutex_unlock(m, int32(27744980))
	mBase = m.M
	goto L163
L161:
	;
	goto L159
L162:
	;
	v1225 = int32(m.ExcTag)
	v1226 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v1230 = v26 + int32(436)
	v1231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 440, 4)))
	if v1231 != 0 {
		goto L352
	} else {
		goto L353
	}
L163:
	;
	v666 = int32(18741824)
	v669 = F___pthread_rwlock_tryrdlock(m, v666)
	mBase = m.M
	if v669 != int32(10) {
		goto L167
	} else {
		goto L168
	}
L164:
	;
	v740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 436, 4)))
	v742 = v740
	v758 = v4
	goto L191
L166:
	;
	goto L164
L167:
	;
	goto L166
L168:
	;
	v674 = int32(-100)
	goto L169
L169:
	;
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	if v676 == int32(0) {
		goto L171
	} else {
		goto L172
	}
L170:
	;
	v689 = F___pthread_rwlock_tryrdlock(m, v666)
	mBase = m.M
	if v689 != int32(10) {
		goto L167
	} else {
		goto L177
	}
L171:
	;
	goto L170
L172:
	;
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	if v679 != 0 {
		goto L171
	} else {
		goto L173
	}
L173:
	;
	v680 = base.AtomicFence(m)
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	if v681 == int32(0) {
		goto L171
	} else {
		goto L174
	}
L174:
	;
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	if v684 != 0 {
		goto L171
	} else {
		goto L175
	}
L175:
	;
	v685 = base.AtomicFence(m)
	v687 = v674 + int32(2)
	if v687 != 0 {
		v674 = v687
		goto L169
	} else {
		goto L176
	}
L176:
	;
	goto L171
L177:
	;
	goto L178
L178:
	;
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v696 = int32(2147483647)
	if v695&v696 != v696 {
		goto L180
	} else {
		goto L181
	}
L179:
	;
	goto L167
L180:
	;
	v731 = F___pthread_rwlock_tryrdlock(m, v666)
	mBase = m.M
	if v731 == int32(10) {
		goto L178
	} else {
		goto L190
	}
L181:
	;
	goto L182
L182:
	;
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v707 = base.AtomicRmwCmpxchg32(m, v666, int32(4), v703, v703+int32(1))
	if v703 != v707 {
		goto L182
	} else {
		goto L184
	}
L183:
	;
	v709 = int32(-1)
	v711 = base.AtomicRmwCmpxchg32(m, v666, int32(0), v695, v709)
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 8, 4)))
	v714 = F___timedwait(m, v666, v709)
	mBase = m.M
	goto L185
L184:
	;
	goto L183
L185:
	;
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v722 = base.AtomicRmwCmpxchg32(m, v666, int32(4), v718, v718-int32(1))
	if v718 != v722 {
		goto L185
	} else {
		goto L187
	}
L186:
	;
	if v714 == int32(0) {
		goto L180
	} else {
		goto L188
	}
L187:
	;
	goto L186
L188:
	;
	if v714 != int32(27) {
		goto L167
	} else {
		goto L189
	}
L189:
	;
	goto L180
L190:
	;
	goto L179
L191:
	;
	if v742 == v48 {
		goto L194
	} else {
		goto L195
	}
L192:
	;
	goto L330
L193:
	;
	goto L192
L194:
	;
	v1162 = int32(0)
	goto L193
L195:
	;
	goto L196
L196:
	;
	v766 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 16, 8)))
	v770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741904, 0, 4)))
	if v770 != 0 {
		goto L200
	} else {
		goto L201
	}
L197:
	;
	v929 = int32(1)
	if v925 != 0 {
		v1162 = v929
		goto L193
	} else {
		goto L260
	}
L198:
	;
	if v809 != 0 {
		goto L226
	} else {
		goto L227
	}
L199:
	;
	goto L198
L200:
	;
	v773 = v770
	goto L203
L201:
	;
	goto L202
L202:
	;
	v789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741920, 0, 4)))
	if v789 != 0 {
		goto L213
	} else {
		goto L214
	}
L203:
	;
	v774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 92, 4)))
	if v774 != 0 {
		goto L205
	} else {
		goto L206
	}
L204:
	;
	goto L202
L205:
	;
	v776 = v774
	goto L208
L206:
	;
	goto L207
L207:
	;
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 156, 4)))
	if v784 != 0 {
		v773 = v784
		goto L203
	} else {
		goto L212
	}
L208:
	;
	v778 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 0, 8)))
	if v766 == v778 {
		v809 = v776
		goto L199
	} else {
		goto L210
	}
L209:
	;
	goto L207
L210:
	;
	v780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 60, 4)))
	if v780 != 0 {
		v776 = v780
		goto L208
	} else {
		goto L211
	}
L211:
	;
	goto L209
L212:
	;
	goto L204
L213:
	;
	v792 = v789
	goto L216
L214:
	;
	goto L215
L215:
	;
	v809 = int32(0)
	goto L199
L216:
	;
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792)), 92, 4)))
	if v793 != 0 {
		goto L218
	} else {
		goto L219
	}
L217:
	;
	goto L215
L218:
	;
	v795 = v793
	goto L221
L219:
	;
	goto L220
L220:
	;
	v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792)), 156, 4)))
	if v803 != 0 {
		v792 = v803
		goto L216
	} else {
		goto L225
	}
L221:
	;
	v797 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 0, 8)))
	if v766 == v797 {
		v809 = v795
		goto L199
	} else {
		goto L223
	}
L222:
	;
	goto L220
L223:
	;
	v799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 60, 4)))
	if v799 != 0 {
		v795 = v799
		goto L221
	} else {
		goto L224
	}
L224:
	;
	goto L222
L225:
	;
	goto L217
L226:
	;
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809)), 16, 4)))
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 12, 4)))
	F__Z12dict_fs2utf8PKcPcmS1_m(m, v812, v26+int32(240), v26+int32(32))
	mBase = m.M
	v818 = m.ExcPending
	if v818 != 0 {
		goto L162
	} else {
		goto L229
	}
L227:
	;
	goto L228
L228:
	;
	v887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 8, 4)))
	if v888 != 0 {
		goto L249
	} else {
		goto L250
	}
L229:
	;
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 8, 4)))
	if v820 != 0 {
		goto L230
	} else {
		goto L231
	}
L230:
	;
	v821 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 0, 1))))
	v822 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 102, 1))))
	v825 = v821 & (v822 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 0, 1))) = uint8(v825)
	goto L232
L231:
	;
	goto L232
L232:
	;
	v828 = v26 + int32(240)
	v831 = F_strlen(m, v828)
	mBase = m.M
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 0, 4)))
	v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v834)), 48, 4)))
	v836 = m.T0[v835].(func(*base.Module, int32, int32, int32, int32) int32)(m, v819, v828, v831, v833)
	mBase = m.M
	v837 = m.ExcPending
	if v837 != 0 {
		goto L162
	} else {
		goto L233
	}
L233:
	;
	v838 = int32(1)
	if v836 != 0 {
		v925 = v838
		goto L197
	} else {
		goto L234
	}
L234:
	;
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839)), 8, 4)))
	if v840 != 0 {
		goto L235
	} else {
		goto L236
	}
L235:
	;
	v841 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 0, 1))))
	v842 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839)), 102, 1))))
	v845 = v841 & (v842 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 0, 1))) = uint8(v845)
	goto L237
L236:
	;
	goto L237
L237:
	;
	v848 = v26 + int32(32)
	v851 = F_strlen(m, v848)
	mBase = m.M
	v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839)), 0, 4)))
	v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 48, 4)))
	v856 = m.T0[v855].(func(*base.Module, int32, int32, int32, int32) int32)(m, v839, v848, v851, v853)
	mBase = m.M
	v857 = m.ExcPending
	if v857 != 0 {
		goto L162
	} else {
		goto L238
	}
L238:
	;
	if v856 != 0 {
		v925 = v838
		goto L197
	} else {
		goto L239
	}
L239:
	;
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 8, 4)))
	v860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809)), 12, 4)))
	if v860 == int32(0) {
		goto L241
	} else {
		goto L242
	}
L240:
	;
	v925 = base.B2i32(v884 != int32(0))
	goto L197
L241:
	;
	v863 = int32(0)
	if v859 == v863 {
		v884 = v863
		goto L240
	} else {
		goto L244
	}
L242:
	;
	goto L243
L243:
	;
	if v859 != 0 {
		goto L245
	} else {
		goto L246
	}
L244:
	;
	v866 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v859)), 0, 1))))
	v867 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 102, 1))))
	v868 = v866 | v867
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v859)), 0, 1))) = uint8(v868)
	v925 = int32(0)
	goto L197
L245:
	;
	v871 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v859)), 0, 1))))
	v872 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 102, 1))))
	v875 = v871 & (v872 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v859)), 0, 1))) = uint8(v875)
	goto L247
L246:
	;
	goto L247
L247:
	;
	v877 = F_strlen(m, v860)
	mBase = m.M
	v879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 0, 4)))
	v881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 48, 4)))
	v882 = m.T0[v881].(func(*base.Module, int32, int32, int32, int32) int32)(m, v858, v860, v877, v879)
	mBase = m.M
	v883 = m.ExcPending
	if v883 != 0 {
		goto L162
	} else {
		goto L248
	}
L248:
	;
	v884 = v882
	goto L240
L249:
	;
	v889 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 0, 1))))
	v890 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 102, 1))))
	v891 = v889 | v890
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 0, 1))) = uint8(v891)
	goto L251
L250:
	;
	goto L251
L251:
	;
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893)), 8, 4)))
	if v894 != 0 {
		goto L252
	} else {
		goto L253
	}
L252:
	;
	v895 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894)), 0, 1))))
	v896 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893)), 102, 1))))
	v897 = v895 | v896
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894)), 0, 1))) = uint8(v897)
	goto L254
L253:
	;
	goto L254
L254:
	;
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	v900 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v899)), 8, 4)))
	if v900 != 0 {
		goto L255
	} else {
		goto L256
	}
L255:
	;
	v901 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 0, 1))))
	v902 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v899)), 102, 1))))
	v905 = v901 & (v902 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 0, 1))) = uint8(v905)
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	v908 = v907
	goto L257
L256:
	;
	v908 = v899
	goto L257
L257:
	;
	v909 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8))) = v909
	v911 = int32(32)
	v912 = v26 + v911
	v917 = F_snprintf(m, v912, v911, int32(8427347), v26)
	mBase = m.M
	v918 = m.ExcPending
	if v918 != 0 {
		goto L162
	} else {
		goto L258
	}
L258:
	;
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v908)), 0, 4)))
	v922 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v921)), 48, 4)))
	v923 = m.T0[v922].(func(*base.Module, int32, int32, int32, int32) int32)(m, v908, v912, v917, v920)
	mBase = m.M
	v924 = m.ExcPending
	if v924 != 0 {
		goto L162
	} else {
		goto L259
	}
L259:
	;
	v925 = v923
	goto L197
L260:
	;
	v930 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4)))
	v931 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 24, 4))))
	v933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v930)), 0, 4)))
	v934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v933)), 72, 4)))
	v935 = m.T0[v934].(func(*base.Module, int32, int64, int32) int32)(m, v930, v931, int32(1))
	mBase = m.M
	v936 = m.ExcPending
	if v936 != 0 {
		goto L162
	} else {
		goto L261
	}
L261:
	;
	if v935 != 0 {
		v1162 = v929
		goto L193
	} else {
		goto L262
	}
L262:
	;
	v937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4)))
	v938 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 28, 4))))
	v940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 0, 4)))
	v941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v940)), 72, 4)))
	v942 = m.T0[v941].(func(*base.Module, int32, int64, int32) int32)(m, v937, v938, int32(1))
	mBase = m.M
	v943 = m.ExcPending
	if v943 != 0 {
		goto L162
	} else {
		goto L263
	}
L263:
	;
	if v942 != 0 {
		v1162 = v929
		goto L193
	} else {
		goto L264
	}
L264:
	;
	v944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 20, 4)))
	v945 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 40, 8)))
	v947 = base.I64_div_u_s(v945, int64(1000000))
	v949 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v944)), 0, 4)))
	v950 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v949)), 72, 4)))
	v951 = m.T0[v950].(func(*base.Module, int32, int64, int32) int32)(m, v944, v947, int32(1))
	mBase = m.M
	v952 = m.ExcPending
	if v952 != 0 {
		goto L162
	} else {
		goto L265
	}
L265:
	;
	if v951 != 0 {
		v1162 = v929
		goto L193
	} else {
		goto L266
	}
L266:
	;
	v953 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4)))
	v954 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 32, 4))))
	v956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v953)), 0, 4)))
	v957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v956)), 72, 4)))
	v958 = m.T0[v957].(func(*base.Module, int32, int64, int32) int32)(m, v953, v954, int32(1))
	mBase = m.M
	v959 = m.ExcPending
	if v959 != 0 {
		goto L162
	} else {
		goto L267
	}
L267:
	;
	if v958 != 0 {
		v1162 = v929
		goto L193
	} else {
		goto L268
	}
L268:
	;
	v960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 4)))
	v961 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 48, 8)))
	v963 = base.I64_div_u_s(v961, int64(1000000))
	v965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v960)), 0, 4)))
	v966 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v965)), 72, 4)))
	v967 = m.T0[v966].(func(*base.Module, int32, int64, int32) int32)(m, v960, v963, int32(1))
	mBase = m.M
	v968 = m.ExcPending
	if v968 != 0 {
		goto L162
	} else {
		goto L269
	}
L269:
	;
	if v967 != 0 {
		v1162 = v929
		goto L193
	} else {
		goto L270
	}
L270:
	;
	v969 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v28)
	mBase = m.M
	v970 = m.ExcPending
	if v970 != 0 {
		goto L162
	} else {
		goto L271
	}
L271:
	;
	if v969 != 0 {
		v1162 = v929
		goto L193
	} else {
		goto L272
	}
L272:
	;
	if v758 == int32(1000) {
		goto L273
	} else {
		goto L274
	}
L273:
	;
	goto L276
L274:
	;
	v1084 = v758
	goto L275
L275:
	;
	v1085 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 4, 4)))
	if v1085 != 0 {
		goto L321
	} else {
		goto L322
	}
L276:
	;
	v973 = int32(18741824)
	goto L280
L277:
	;
	goto L292
L279:
	;
	goto L277
L280:
	;
	v983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v985 = int32(1)
	v989 = v984 & int32(2147483647)
	if v989 != v985 {
		goto L282
	} else {
		goto L283
	}
L281:
	;
	if v996 != 0 {
		goto L289
	} else {
		goto L290
	}
L282:
	;
	v992 = v984 - v985
	goto L284
L283:
	;
	v992 = int32(0)
	goto L284
L284:
	;
	if v989 != int32(2147483647) {
		goto L285
	} else {
		goto L286
	}
L285:
	;
	v996 = v992
	goto L287
L286:
	;
	v996 = int32(0)
	goto L287
L287:
	;
	v998 = base.AtomicRmwCmpxchg32(m, v973, int32(0), v984, v996)
	if v998 != v984 {
		goto L280
	} else {
		goto L288
	}
L288:
	;
	goto L281
L289:
	;
	goto L279
L290:
	;
	v1000 = int32(0)
	if base.B2i32(v983 == v1000)&base.B2i32(v1000 <= v984) != 0 {
		goto L289
	} else {
		goto L291
	}
L291:
	;
	F___wasilibc_futex_wake_wasix(m, v973, v989)
	mBase = m.M
	goto L289
L292:
	;
	v1010 = int32(18741824)
	v1013 = F___pthread_rwlock_tryrdlock(m, v1010)
	mBase = m.M
	if v1013 != int32(10) {
		goto L296
	} else {
		goto L297
	}
L293:
	;
	v1084 = int32(0)
	goto L275
L295:
	;
	goto L293
L296:
	;
	goto L295
L297:
	;
	v1018 = int32(-100)
	goto L298
L298:
	;
	v1020 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	if v1020 == int32(0) {
		goto L300
	} else {
		goto L301
	}
L299:
	;
	v1033 = F___pthread_rwlock_tryrdlock(m, v1010)
	mBase = m.M
	if v1033 != int32(10) {
		goto L296
	} else {
		goto L306
	}
L300:
	;
	goto L299
L301:
	;
	v1023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	if v1023 != 0 {
		goto L300
	} else {
		goto L302
	}
L302:
	;
	v1024 = base.AtomicFence(m)
	v1025 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	if v1025 == int32(0) {
		goto L300
	} else {
		goto L303
	}
L303:
	;
	v1028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	if v1028 != 0 {
		goto L300
	} else {
		goto L304
	}
L304:
	;
	v1029 = base.AtomicFence(m)
	v1031 = v1018 + int32(2)
	if v1031 != 0 {
		v1018 = v1031
		goto L298
	} else {
		goto L305
	}
L305:
	;
	goto L300
L306:
	;
	goto L307
L307:
	;
	v1039 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v1040 = int32(2147483647)
	if v1039&v1040 != v1040 {
		goto L309
	} else {
		goto L310
	}
L308:
	;
	goto L296
L309:
	;
	v1075 = F___pthread_rwlock_tryrdlock(m, v1010)
	mBase = m.M
	if v1075 == int32(10) {
		goto L307
	} else {
		goto L319
	}
L310:
	;
	goto L311
L311:
	;
	v1047 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v1051 = base.AtomicRmwCmpxchg32(m, v1010, int32(4), v1047, v1047+int32(1))
	if v1047 != v1051 {
		goto L311
	} else {
		goto L313
	}
L312:
	;
	v1053 = int32(-1)
	v1055 = base.AtomicRmwCmpxchg32(m, v1010, int32(0), v1039, v1053)
	v1056 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 8, 4)))
	v1058 = F___timedwait(m, v1010, v1053)
	mBase = m.M
	goto L314
L313:
	;
	goto L312
L314:
	;
	v1062 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v1066 = base.AtomicRmwCmpxchg32(m, v1010, int32(4), v1062, v1062-int32(1))
	if v1062 != v1066 {
		goto L314
	} else {
		goto L316
	}
L315:
	;
	if v1058 == int32(0) {
		goto L309
	} else {
		goto L317
	}
L316:
	;
	goto L315
L317:
	;
	if v1058 != int32(27) {
		goto L296
	} else {
		goto L318
	}
L318:
	;
	goto L309
L319:
	;
	goto L308
L320:
	;
	v742 = v1137
	v758 = v1084 + int32(1)
	goto L191
L321:
	;
	v1090 = v1085
	goto L324
L322:
	;
	goto L323
L323:
	;
	v1111 = v742
	goto L327
L324:
	;
	v1109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1090)), 0, 4)))
	if v1109 != 0 {
		v1090 = v1109
		goto L324
	} else {
		goto L326
	}
L326:
	;
	v1137 = v1090
	goto L320
L327:
	;
	v1133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1111)), 8, 4)))
	v1134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1133)), 0, 4)))
	if v1111 != v1134 {
		v1111 = v1133
		goto L327
	} else {
		goto L329
	}
L328:
	;
	v1137 = v1133
	goto L320
L329:
	;
	goto L328
L330:
	;
	v1165 = int32(18741824)
	goto L334
L331:
	;
	if l2 == int32(0) {
		goto L159
	} else {
		goto L346
	}
L333:
	;
	goto L331
L334:
	;
	v1175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v1176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v1177 = int32(1)
	v1181 = v1176 & int32(2147483647)
	if v1181 != v1177 {
		goto L336
	} else {
		goto L337
	}
L335:
	;
	if v1188 != 0 {
		goto L343
	} else {
		goto L344
	}
L336:
	;
	v1184 = v1176 - v1177
	goto L338
L337:
	;
	v1184 = int32(0)
	goto L338
L338:
	;
	if v1181 != int32(2147483647) {
		goto L339
	} else {
		goto L340
	}
L339:
	;
	v1188 = v1184
	goto L341
L340:
	;
	v1188 = int32(0)
	goto L341
L341:
	;
	v1190 = base.AtomicRmwCmpxchg32(m, v1165, int32(0), v1176, v1188)
	if v1190 != v1176 {
		goto L334
	} else {
		goto L342
	}
L342:
	;
	goto L335
L343:
	;
	goto L333
L344:
	;
	v1192 = int32(0)
	if base.B2i32(v1175 == v1192)&base.B2i32(v1192 <= v1176) != 0 {
		goto L343
	} else {
		goto L345
	}
L345:
	;
	F___wasilibc_futex_wake_wasix(m, v1165, v1181)
	mBase = m.M
	goto L343
L346:
	;
	v1204 = F___pthread_mutex_lock(m, int32(27744980))
	mBase = m.M
	v1205 = int32(27619264)
	v1207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619268, 0, 4)))
	if v1207 != 0 {
		goto L348
	} else {
		goto L349
	}
L347:
	;
	v1214 = int32(27619268)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619264, 0, 4))) = v1214
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27619268, 0, 8))) = int64(0)
	v1220 = F___pthread_mutex_unlock(m, int32(27744980))
	mBase = m.M
	goto L161
L348:
	;
	v1208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1207)), 0, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIy15page_zip_stat_tEENS_19__map_value_compareIyS3_NS_4lessIyEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m, v1205, v1208)
	mBase = m.M
	v1210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1207)), 4, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIy15page_zip_stat_tEENS_19__map_value_compareIyS3_NS_4lessIyEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m, v1205, v1210)
	mBase = m.M
	F___wrap_free(m, v1207)
	mBase = m.M
	goto L350
L349:
	;
	goto L350
L350:
	;
	goto L347
L351:
	;
	{
		m.ExcTag = uint32(v1225)
		m.ExcVals[0] = uint64(v1226)
		m.ExcPending = 1
	}
	goto L5
L352:
	;
	v1232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231)), 0, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIy15page_zip_stat_tEENS_19__map_value_compareIyS3_NS_4lessIyEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m, v1230, v1232)
	mBase = m.M
	v1234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231)), 4, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIy15page_zip_stat_tEENS_19__map_value_compareIyS3_NS_4lessIyEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m, v1230, v1234)
	mBase = m.M
	F___wrap_free(m, v1231)
	mBase = m.M
	goto L354
L353:
	;
	goto L354
L354:
	;
	goto L351
L355:
	;
	v1250 = v1162
	goto L1
L356:
	;
	v1241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240)), 0, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIy15page_zip_stat_tEENS_19__map_value_compareIyS3_NS_4lessIyEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m, v1239, v1241)
	mBase = m.M
	v1243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240)), 4, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIy15page_zip_stat_tEENS_19__map_value_compareIyS3_NS_4lessIyEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m, v1239, v1243)
	mBase = m.M
	F___wrap_free(m, v1240)
	mBase = m.M
	goto L358
L357:
	;
	goto L358
L358:
	;
	goto L355
}

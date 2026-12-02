package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_KeyPemToDerPassCb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	if l3 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l1 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v68 = int32(0)
	goto L3
L3:
	;
	m.G0 = v7 + int32(16)
	return v68
L4:
	;
	v53 = l1 - int32(1)
	v54 = F_strlen(m, l3)
	mBase = m.M
	if base.Ui32(v54) <= base.Ui32(v53) {
		goto L16
	} else {
		goto L17
	}
L5:
	;
	goto L4
L6:
	;
	goto L7
L7:
	;
	v16 = l1 - int32(1)
	if v16 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v19 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v19)
	goto L4
L9:
	;
	goto L10
L10:
	;
	v25 = int32(0)
	goto L12
L11:
	;
	v41 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))) = uint8(v41)
	goto L4
L12:
	;
	v29 = l0 + v25
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v25)), 0, 1))))
	if v31 == int32(0) {
		goto L11
	} else {
		goto L14
	}
L13:
	;
	v39 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v36)), 0, 1))) = uint8(v39)
	goto L4
L14:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))) = uint8(v31)
	v36 = v25 + int32(1)
	if v16 != v36 {
		v25 = v36
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	v56 = int32(-1)
	goto L18
L17:
	;
	v56 = int32(0)
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v56
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
	v68 = v54&v58 | v53&(v60^int32(-1))
	goto L3
}
func F_find_key_block(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int64
	_ = v40
	var v41 int64
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v58 int32
	_ = v58
	var v64 int64
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v189 int64
	_ = v189
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int64
	_ = v202
	var v203 int64
	_ = v203
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v233 int64
	_ = v233
	var v234 int64
	_ = v234
	var v235 int64
	_ = v235
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v310 int32
	_ = v310
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v407 int32
	_ = v407
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v434 int32
	_ = v434
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v472 int32
	_ = v472
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v548 int32
	_ = v548
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v564 int32
	_ = v564
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v581 int32
	_ = v581
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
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
	var v612 int32
	_ = v612
	var v614 int64
	_ = v614
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v623 int64
	_ = v623
	var v629 int32
	_ = v629
	var v634 int32
	_ = v634
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v650 int32
	_ = v650
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v658 int32
	_ = v658
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v669 int32
	_ = v669
	var v671 int32
	_ = v671
	var v677 int32
	_ = v677
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v687 int32
	_ = v687
	var v692 int32
	_ = v692
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v700 int32
	_ = v700
	var v704 int32
	_ = v704
	var v709 int32
	_ = v709
	var v718 int32
	_ = v718
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v727 int32
	_ = v727
	var v743 int32
	_ = v743
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v768 int32
	_ = v768
	var v772 int32
	_ = v772
	var v777 int32
	_ = v777
	var v786 int32
	_ = v786
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v794 int32
	_ = v794
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v803 int64
	_ = v803
	var v808 int32
	_ = v808
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v816 int64
	_ = v816
	var v817 int64
	_ = v817
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v825 int32
	_ = v825
	var v827 int32
	_ = v827
	var v829 int32
	_ = v829
	var v831 int32
	_ = v831
	var v835 int32
	_ = v835
	var v842 int32
	_ = v842
	var v843 int32
	_ = v843
	var v846 int32
	_ = v846
	var v847 int64
	_ = v847
	var v848 int64
	_ = v848
	var v849 int64
	_ = v849
	var v852 int32
	_ = v852
	var v853 int32
	_ = v853
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v860 int32
	_ = v860
	var v862 int32
	_ = v862
	var v866 int32
	_ = v866
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v878 int32
	_ = v878
	var v880 int32
	_ = v880
	var v898 int32
	_ = v898
	var v912 int32
	_ = v912
	var v913 int32
	_ = v913
	var v919 int32
	_ = v919
	var v921 int32
	_ = v921
	var v927 int32
	_ = v927
	var v933 int32
	_ = v933
	var v934 int32
	_ = v934
	var v937 int32
	_ = v937
	var v947 int32
	_ = v947
	var v950 int32
	_ = v950
	var v951 int32
	_ = v951
	var v955 int32
	_ = v955
	var v957 int32
	_ = v957
	var v959 int32
	_ = v959
	var v961 int32
	_ = v961
	var v963 int32
	_ = v963
	var v965 int32
	_ = v965
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v974 int32
	_ = v974
	var v975 int32
	_ = v975
	var v981 int32
	_ = v981
	var v991 int32
	_ = v991
	var v998 int32
	_ = v998
	var v1001 int32
	_ = v1001
	var v1006 int32
	_ = v1006
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1013 int32
	_ = v1013
	var v1015 int32
	_ = v1015
	var v1017 int32
	_ = v1017
	var v1019 int32
	_ = v1019
	var v1021 int32
	_ = v1021
	var v1023 int32
	_ = v1023
	var v1028 int32
	_ = v1028
	var v1031 int32
	_ = v1031
	var v1037 int32
	_ = v1037
	var v1040 int32
	_ = v1040
	var v1041 int32
	_ = v1041
	var v1045 int32
	_ = v1045
	var v1065 int32
	_ = v1065
	var v1066 int32
	_ = v1066
	var v1097 int32
	_ = v1097
	var v1102 int32
	_ = v1102
	var v1105 int32
	_ = v1105
	var v1106 int32
	_ = v1106
	var v1110 int32
	_ = v1110
	var v1130 int32
	_ = v1130
	var v1131 int32
	_ = v1131
	var v1132 int32
	_ = v1132
	var v1133 int32
	_ = v1133
	var v1134 int32
	_ = v1134
	var v1136 int32
	_ = v1136
	var v1138 int32
	_ = v1138
	var v1142 int32
	_ = v1142
	var v1146 int32
	_ = v1146
	var v1147 int32
	_ = v1147
	var v1149 int32
	_ = v1149
	var v1152 int32
	_ = v1152
	var v1156 int32
	_ = v1156
	var v1173 int32
	_ = v1173
	var v1174 int32
	_ = v1174
	var v1176 int32
	_ = v1176
	var v1178 int32
	_ = v1178
	var v1182 int32
	_ = v1182
	var v1186 int32
	_ = v1186
	var v1187 int32
	_ = v1187
	var v1189 int32
	_ = v1189
	var v1192 int32
	_ = v1192
	var v1196 int32
	_ = v1196
	var v1207 int32
	_ = v1207
	var v1215 int32
	_ = v1215
	var v1216 int32
	_ = v1216
	var v1220 int32
	_ = v1220
	var v1221 int32
	_ = v1221
	var v1222 int32
	_ = v1222
	var v1226 int32
	_ = v1226
	var v1233 int32
	_ = v1233
	var v1236 int32
	_ = v1236
	var v1237 int32
	_ = v1237
	var v1243 int32
	_ = v1243
	var v1254 int32
	_ = v1254
	var v1261 int32
	_ = v1261
	var v1265 int32
	_ = v1265
	var v1267 int32
	_ = v1267
	var v1269 int32
	_ = v1269
	var v1271 int32
	_ = v1271
	var v1273 int32
	_ = v1273
	var v1275 int32
	_ = v1275
	var v1282 int32
	_ = v1282
	var v1285 int32
	_ = v1285
	var v1289 int32
	_ = v1289
	var v1292 int32
	_ = v1292
	var v1293 int32
	_ = v1293
	var v1295 int32
	_ = v1295
	var v1296 int32
	_ = v1296
	var v1298 int32
	_ = v1298
	var v1300 int32
	_ = v1300
	var v1304 int32
	_ = v1304
	var v1306 int32
	_ = v1306
	var v1309 int32
	_ = v1309
	var v1313 int32
	_ = v1313
	var v1316 int32
	_ = v1316
	var v1319 int32
	_ = v1319
	var v1322 int32
	_ = v1322
	var v1327 int32
	_ = v1327
	var v1352 int32
	_ = v1352
	var v1355 int32
	_ = v1355
	var v1356 int32
	_ = v1356
	var v1360 int32
	_ = v1360
	var v1380 int32
	_ = v1380
	var v1381 int32
	_ = v1381
	var v1382 int32
	_ = v1382
	var v1385 int32
	_ = v1385
	var v1386 int32
	_ = v1386
	var v1389 int32
	_ = v1389
	var v1391 int64
	_ = v1391
	var v1406 int32
	_ = v1406
	var v1414 int32
	_ = v1414
	v7 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
	if v18 == v7 {
		v1414 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v16 + int32(16)
	return v1414
L2:
	;
	v22 = l0 + int32(108)
	goto L3
L3:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v40 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))))
	v41 = base.I64_div_u_s(l2, v40)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
	v45 = base.I32_div_u_s(l1+base.I32_wrap_i64(v41), v44)
	v49 = v36 + (v37-int32(1))&v45<<(uint(int32(2))%32)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	if v50 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v1414 = int32(0)
	goto L1
L5:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 24, 4))) = v150 + int32(1)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 4)))
	if v154 != 0 {
		goto L40
	} else {
		goto L41
	}
L6:
	;
	v58 = v50
	goto L9
L7:
	;
	goto L8
L8:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v82 != 0 {
		goto L17
	} else {
		goto L18
	}
L9:
	;
	v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 8)))
	if l2 == v64 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L8
L11:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4)))
	if v66 == l1 {
		v144 = v58
		goto L5
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	if v68 != 0 {
		v58 = v68
		goto L9
	} else {
		goto L15
	}
L14:
	;
	goto L13
L15:
	;
	goto L10
L16:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 16, 8))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 12, 4))) = l1
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	if v129 != 0 {
		goto L29
	} else {
		goto L30
	}
L17:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v83
	v126 = v82
	goto L16
L18:
	;
	goto L19
L19:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v85 < v86 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v85 + int32(1)
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v126 = v91 + v85<<(uint(int32(5))%32)
	goto L16
L21:
	;
	goto L22
L22:
	;
	v95 = m.G1
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+int32(368))), 0, 4)))
	goto L23
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 100, 4))) = v16
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = l1
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v102 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v98
	v123 = F___pthread_cond_timedwait(m, v98+int32(4), v22, int32(0))
	mBase = m.M
	goto L28
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 88, 4))) = v98 + int32(84)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 84, 4))) = v98
	goto L24
L26:
	;
	goto L27
L27:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 84, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 88, 4))) = v110
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 88, 4))) = v98 + int32(84)
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 84, 4))) = v116
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 84, 4))) = v98
	goto L24
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 100, 4))) = int32(0)
	goto L3
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4))) = v126
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v133 = v131
	goto L31
L30:
	;
	v133 = int32(0)
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 4))) = v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4))) = v133
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))) = v126
	v144 = v126
	goto L5
L32:
	;
	v1406 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
	if v1406 != 0 {
		goto L3
	} else {
		goto L373
	}
L33:
	;
	v1008 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 28, 4)))
	if v1008 != 0 {
		goto L253
	} else {
		goto L254
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v1001
	v1414 = v998
	goto L1
L35:
	;
	v998 = v154
	v1001 = v991
	goto L34
L36:
	;
	v950 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 28, 4)))
	if v950 != 0 {
		goto L241
	} else {
		goto L242
	}
L37:
	;
	v947 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if v947 != 0 {
		v1006 = int32(0)
		goto L33
	} else {
		goto L240
	}
L38:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v379 != 0 {
		goto L104
	} else {
		goto L105
	}
L39:
	;
	if v159 == int32(0) {
		goto L36
	} else {
		goto L79
	}
L40:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 4)))
	if v155 != v144 {
		goto L37
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if v165 == int32(0) {
		goto L38
	} else {
		goto L45
	}
L43:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 44, 4)))
	v159 = v157 & int32(2)
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if v160 == int32(0) {
		goto L39
	} else {
		goto L44
	}
L44:
	;
	v1006 = int32(base.Ui32(v159) >> (uint(int32(1)) % 32))
	goto L33
L45:
	;
	if v150 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v170 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 24, 4))) = v170
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4))) = v178
	if v178 != 0 {
		goto L50
	} else {
		goto L51
	}
L47:
	;
	goto L48
L48:
	;
	v261 = m.G1
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261+int32(368))), 0, 4)))
	goto L70
L49:
	;
	v1414 = v170
	goto L1
L50:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 4))) = v180
	goto L52
L51:
	;
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 4))) = int32(0)
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v184 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 84, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 100, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 12, 4))) = v187
	v189 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 16, 8))) = v189
	v194 = v185
	goto L56
L54:
	;
	goto L55
L55:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4))) = v252
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v144
	goto L49
L56:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 84, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 100, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 12, 4)))
	if v199 != v200 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 12, 4)))
	v233 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 16, 8)))
	v234 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))))
	v235 = base.I64_div_u_s(v233, v234)
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
	v239 = base.I32_div_u_s(v232+base.I32_wrap_i64(v235), v238)
	v243 = v228 + (v229-int32(1))&v239<<(uint(int32(2))%32)
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
	if v244 != 0 {
		goto L67
	} else {
		goto L68
	}
L58:
	;
	if v194 != v184 {
		v194 = v197
		goto L56
	} else {
		goto L66
	}
L59:
	;
	v202 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 8, 8)))
	v203 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 16, 8)))
	if v202 != v203 {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v207 = F_pthread_cond_signal(m, v194+int32(4))
	mBase = m.M
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 84, 4)))
	if v194 == v208 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 84, 4))) = int32(0)
	goto L58
L62:
	;
	v221 = int32(0)
	goto L64
L63:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 88, 4))) = v211
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4))) = v213
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v215 != v194 {
		goto L61
	} else {
		goto L65
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v221
	goto L61
L65:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 88, 4)))
	v221 = v217 - int32(84)
	goto L64
L66:
	;
	goto L57
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 4, 4))) = v144
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
	v248 = v246
	goto L69
L68:
	;
	v248 = int32(0)
	goto L69
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4))) = v243
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4))) = v248
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4))) = v144
	goto L49
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 100, 4))) = v144
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	if v266 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v264
	goto L75
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 88, 4))) = v264 + int32(84)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 84, 4))) = v264
	goto L71
L73:
	;
	goto L74
L74:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 84, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 88, 4))) = v274
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 88, 4))) = v264 + int32(84)
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 84, 4))) = v280
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 84, 4))) = v264
	goto L71
L75:
	;
	v300 = F___pthread_cond_timedwait(m, v264+int32(4), v22, int32(0))
	mBase = m.M
	goto L77
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 100, 4))) = int32(0)
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 24, 4))) = v304 - int32(1)
	goto L32
L77:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 84, 4)))
	if v301 != 0 {
		goto L75
	} else {
		goto L78
	}
L78:
	;
	goto L76
L79:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 44, 4)))
	if v310&int32(140) == int32(0) {
		goto L36
	} else {
		goto L80
	}
L80:
	;
	if v310&int32(8)|l4 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 28, 4)))
	if v320 != 0 {
		goto L84
	} else {
		goto L85
	}
L82:
	;
	goto L83
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 24, 4))) = v150
	v349 = m.G1
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349+int32(368))), 0, 4)))
	goto L95
L84:
	;
	v343 = v320
	goto L86
L85:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	if v154 == v321 {
		goto L88
	} else {
		goto L89
	}
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 28, 4))) = v343 + int32(1)
	v991 = int32(0)
	goto L35
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4))) = int32(0)
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 28, 4)))
	v343 = v340
	goto L86
L88:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
	goto L87
L89:
	;
	goto L90
L90:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 4, 4))) = v325
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4))) = v327
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v154 == v329 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v331
	goto L93
L92:
	;
	goto L93
L93:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v333 != v154 {
		goto L87
	} else {
		goto L94
	}
L94:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v335
	goto L87
L95:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 24, 4)))
	if v353 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 24, 4))) = v352
	goto L100
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 84, 4))) = v352
	goto L96
L98:
	;
	goto L99
L99:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 84, 4))) = v357
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 84, 4))) = v352
	goto L96
L100:
	;
	v377 = F___pthread_cond_timedwait(m, v352+int32(4), v22, int32(0))
	mBase = m.M
	goto L102
L101:
	;
	goto L32
L102:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 84, 4)))
	if v378 != 0 {
		goto L100
	} else {
		goto L103
	}
L103:
	;
	goto L101
L104:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v380 != 0 {
		goto L108
	} else {
		goto L109
	}
L105:
	;
	goto L106
L106:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v450 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L107:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v402 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v401 - v402
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 40, 8))) = int64(274877906944)
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 56, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 52, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 48, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 28, 4))) = v402
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 36, 4))) = v407
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 16, 4))) = v144
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 4))) = v399
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v426 = v419 + (v420-v402)&l1<<(uint(int32(2))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 12, 4))) = v426
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 8, 4))) = v428
	if v428 != 0 {
		goto L111
	} else {
		goto L112
	}
L108:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v381
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 4))) = int32(0)
	v399 = v380
	goto L107
L109:
	;
	goto L110
L110:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v389 = v385 + v386*int32(72)
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 32, 4))) = v390 + v391*v386
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v395 + int32(1)
	v399 = v389
	goto L107
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 12, 4))) = v399 + int32(8)
	goto L113
L112:
	;
	goto L113
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 4))) = v399
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 44, 4)))
	if v434&int32(32) == int32(0) {
		v998 = v399
		v1001 = v402
		goto L34
	} else {
		goto L114
	}
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 44, 4))) = v434 & int32(-33)
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v443 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v442 - v443
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v446 - v443
	v998 = v399
	v1001 = v402
	goto L34
L115:
	;
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 44, 4)))
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 16, 4)))
	if v144 != v556 {
		goto L140
	} else {
		goto L141
	}
L116:
	;
	v453 = m.G1
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453+int32(368))), 0, 4)))
	goto L119
L117:
	;
	goto L118
L118:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 56, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 52, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 4))) = v511
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 28, 4)))
	if v516 != 0 {
		goto L129
	} else {
		goto L130
	}
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 100, 4))) = v144
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	if v458 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v456
	goto L124
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 88, 4))) = v456 + int32(84)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 84, 4))) = v456
	goto L120
L122:
	;
	goto L123
L123:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 84, 4)))
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 88, 4))) = v466
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 88, 4))) = v456 + int32(84)
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 84, 4))) = v472
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 84, 4))) = v456
	goto L120
L124:
	;
	v492 = F___pthread_cond_timedwait(m, v456+int32(4), v22, int32(0))
	mBase = m.M
	goto L126
L125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 100, 4))) = int32(0)
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 4)))
	if v496 != 0 {
		v548 = v496
		goto L115
	} else {
		goto L128
	}
L126:
	;
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 84, 4)))
	if v493 != 0 {
		goto L124
	} else {
		goto L127
	}
L127:
	;
	goto L125
L128:
	;
	goto L118
L129:
	;
	v538 = v516
	goto L131
L130:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 4)))
	if v511 == v517 {
		goto L133
	} else {
		goto L134
	}
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 28, 4))) = v538 + int32(1)
	v548 = v511
	goto L115
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 4))) = int32(0)
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 28, 4)))
	v538 = v536
	goto L131
L133:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
	goto L132
L134:
	;
	goto L135
L135:
	;
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 4, 4))) = v521
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 0, 4))) = v523
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v511 == v525 {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v527
	goto L138
L137:
	;
	goto L138
L138:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v529 != v511 {
		goto L132
	} else {
		goto L139
	}
L139:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v531
	goto L132
L140:
	;
	if v555&int32(4) != 0 {
		goto L143
	} else {
		goto L144
	}
L141:
	;
	goto L142
L142:
	;
	v998 = v548
	v1001 = (v555 ^ int32(-1)) & int32(2)
	goto L34
L143:
	;
	v998 = v548
	v1001 = int32(2)
	goto L34
L144:
	;
	goto L145
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 44, 4))) = v555 | int32(4)
	v564 = int32(64)
	if v555&int32(32) == int32(0) {
		v634 = v564
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 16, 4)))
	if v643 != 0 {
		goto L165
	} else {
		goto L166
	}
L147:
	;
	if v555&int32(16) != 0 {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v572 = v548 + int32(24)
	v573 = m.G1
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573+int32(368))), 0, 4)))
	goto L151
L149:
	;
	goto L150
L150:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 44, 4))) = v555 | int32(276)
	v606 = F___pthread_mutex_unlock(m, v22)
	mBase = m.M
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 16, 4)))
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 12, 4)))
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 36, 4)))
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 32, 4)))
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 40, 4)))
	v614 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 16, 8)))
	v618 = F_my_pwrite(m, v608, v609+v610, v612-v609, v614+base.I64_extend_i32_u(v609), int32(36))
	mBase = m.M
	v621 = m.ExcPending
	if v621 != 0 {
		goto L160
	} else {
		goto L161
	}
L151:
	;
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 0, 4)))
	if v577 == int32(0) {
		goto L153
	} else {
		goto L154
	}
L152:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 0, 4))) = v576
	goto L156
L153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 84, 4))) = v576
	goto L152
L154:
	;
	goto L155
L155:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 84, 4))) = v581
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 84, 4))) = v576
	goto L152
L156:
	;
	v601 = F___pthread_cond_timedwait(m, v576+int32(4), v22, int32(0))
	mBase = m.M
	goto L158
L157:
	;
	v634 = v564
	goto L146
L158:
	;
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 84, 4)))
	if v602 != 0 {
		goto L156
	} else {
		goto L159
	}
L159:
	;
	goto L157
L160:
	;
	return int32(0)
L161:
	;
	v622 = F___pthread_mutex_lock(m, v22)
	mBase = m.M
	v623 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8))) = v623 + int64(1)
	if v618 != 0 {
		goto L162
	} else {
		goto L163
	}
L162:
	;
	v629 = int32(1)
	goto L164
L163:
	;
	v629 = int32(64)
	goto L164
L164:
	;
	v634 = v629
	goto L146
L165:
	;
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 44, 4))) = v644&int32(-281) | int32(8)
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 12, 4)))
	goto L169
L166:
	;
	goto L167
L167:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 40, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 44, 4))) = v634
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 16, 4))) = v144
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 36, 4))) = v898
	goto L229
L168:
	;
	v692 = v548 + int32(24)
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 0, 4)))
	if v697 != 0 {
		goto L182
	} else {
		goto L183
	}
L169:
	;
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 12, 4)))
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 8, 4)))
	if v654 != 0 {
		goto L172
	} else {
		goto L173
	}
L171:
	;
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v669 = v662 + (v663-int32(1))&v650<<(uint(int32(2))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 12, 4))) = v669
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 8, 4))) = v671
	if v671 != 0 {
		goto L175
	} else {
		goto L176
	}
L172:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 12, 4))) = v653
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 8, 4)))
	v658 = v656
	goto L174
L173:
	;
	v658 = int32(0)
	goto L174
L174:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 0, 4))) = v658
	goto L171
L175:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 12, 4))) = v548 + int32(8)
	goto L177
L176:
	;
	goto L177
L177:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 0, 4))) = v548
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 44, 4)))
	if v677&int32(32) != 0 {
		goto L178
	} else {
		goto L179
	}
L178:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 44, 4))) = v677 & int32(-33)
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v684 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v683 - v684
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v687 - v684
	goto L180
L179:
	;
	goto L180
L180:
	;
	goto L168
L181:
	;
	v718 = m.G1
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718+int32(368))), 0, 4)))
	goto L188
L182:
	;
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 84, 4)))
	v700 = v698
	goto L185
L183:
	;
	goto L184
L184:
	;
	goto L181
L185:
	;
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 84, 4))) = int32(0)
	v709 = F_pthread_cond_signal(m, v700+int32(4))
	mBase = m.M
	if v700 != v697 {
		v700 = v704
		goto L185
	} else {
		goto L187
	}
L186:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 0, 4))) = int32(0)
	goto L184
L187:
	;
	goto L186
L188:
	;
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 16, 4)))
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 24, 4)))
	if v723 != 0 {
		goto L189
	} else {
		goto L190
	}
L189:
	;
	v727 = v721 + int32(4)
	goto L192
L190:
	;
	goto L191
L191:
	;
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 0, 4)))
	if v765 != 0 {
		goto L197
	} else {
		goto L198
	}
L192:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 64, 4))) = v727
	v743 = F___pthread_cond_timedwait(m, v727, l0+int32(108), int32(0))
	mBase = m.M
	goto L194
L193:
	;
	goto L191
L194:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 64, 4))) = int32(0)
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 16, 4)))
	v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 24, 4)))
	if v747 != 0 {
		goto L192
	} else {
		goto L195
	}
L195:
	;
	goto L193
L196:
	;
	v786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 16, 4)))
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 4, 4)))
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 0, 4))) = v792
	if v792 != 0 {
		goto L204
	} else {
		goto L205
	}
L197:
	;
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v765)), 84, 4)))
	v768 = v766
	goto L200
L198:
	;
	goto L199
L199:
	;
	goto L196
L200:
	;
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 84, 4))) = int32(0)
	v777 = F_pthread_cond_signal(m, v768+int32(4))
	mBase = m.M
	if v768 != v765 {
		v768 = v772
		goto L200
	} else {
		goto L202
	}
L201:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 0, 4))) = int32(0)
	goto L199
L202:
	;
	goto L201
L203:
	;
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 12, 4)))
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 8, 4)))
	if v876 != 0 {
		goto L224
	} else {
		goto L225
	}
L204:
	;
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792)), 4, 4))) = v794
	goto L206
L205:
	;
	goto L206
L206:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 8, 4))) = int32(0)
	v798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v798 != 0 {
		goto L207
	} else {
		goto L208
	}
L207:
	;
	v799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 84, 4)))
	v800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v799)), 100, 4)))
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 12, 4))) = v801
	v803 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 16, 8))) = v803
	v808 = v799
	goto L210
L208:
	;
	goto L209
L209:
	;
	v866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 0, 4))) = v866
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v786
	goto L203
L210:
	;
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808)), 84, 4)))
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808)), 100, 4)))
	v813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 0, 4)))
	v814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 12, 4)))
	if v813 != v814 {
		goto L212
	} else {
		goto L213
	}
L211:
	;
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 12, 4)))
	v847 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 16, 8)))
	v848 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))))
	v849 = base.I64_div_u_s(v847, v848)
	v852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
	v853 = base.I32_div_u_s(v846+base.I32_wrap_i64(v849), v852)
	v857 = v842 + (v843-int32(1))&v853<<(uint(int32(2))%32)
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 0, 4)))
	if v858 != 0 {
		goto L221
	} else {
		goto L222
	}
L212:
	;
	if v808 != v798 {
		v808 = v811
		goto L210
	} else {
		goto L220
	}
L213:
	;
	v816 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 8, 8)))
	v817 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 16, 8)))
	if v816 != v817 {
		goto L212
	} else {
		goto L214
	}
L214:
	;
	v821 = F_pthread_cond_signal(m, v808+int32(4))
	mBase = m.M
	v822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808)), 84, 4)))
	if v808 == v822 {
		goto L216
	} else {
		goto L217
	}
L215:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808)), 84, 4))) = int32(0)
	goto L212
L216:
	;
	v835 = int32(0)
	goto L218
L217:
	;
	v825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v822)), 88, 4))) = v825
	v827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 0, 4))) = v827
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v829 != v808 {
		goto L215
	} else {
		goto L219
	}
L218:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v835
	goto L215
L219:
	;
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808)), 88, 4)))
	v835 = v831 - int32(84)
	goto L218
L220:
	;
	goto L211
L221:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 4, 4))) = v786
	v860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 0, 4)))
	v862 = v860
	goto L223
L222:
	;
	v862 = int32(0)
	goto L223
L223:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 4, 4))) = v857
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 0, 4))) = v862
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 0, 4))) = v786
	goto L203
L224:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 12, 4))) = v875
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 8, 4)))
	v880 = v878
	goto L226
L225:
	;
	v880 = int32(0)
	goto L226
L226:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v875)), 0, 4))) = v880
	goto L167
L227:
	;
	v998 = v548
	v1001 = int32(1)
	goto L34
L229:
	;
	goto L230
L230:
	;
	v912 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v919 = v912 + (v913-int32(1))&l1<<(uint(int32(2))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 12, 4))) = v919
	v921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v919)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 8, 4))) = v921
	if v921 != 0 {
		goto L234
	} else {
		goto L235
	}
L234:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v921)), 12, 4))) = v548 + int32(8)
	goto L236
L235:
	;
	goto L236
L236:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v919)), 0, 4))) = v548
	v927 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 44, 4)))
	if v927&int32(32) != 0 {
		goto L237
	} else {
		goto L238
	}
L237:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 44, 4))) = v927 & int32(-33)
	v933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v934 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v933 - v934
	v937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v937 - v934
	goto L239
L238:
	;
	goto L239
L239:
	;
	goto L227
L240:
	;
	goto L36
L241:
	;
	v974 = v155
	v975 = v950
	goto L243
L242:
	;
	v951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	if v154 == v951 {
		goto L245
	} else {
		goto L246
	}
L243:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 28, 4))) = v975 + int32(1)
	if v144 != v974 {
		v991 = int32(2)
		goto L35
	} else {
		goto L252
	}
L244:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4))) = int32(0)
	v970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 4)))
	v971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 28, 4)))
	v974 = v970
	v975 = v971
	goto L243
L245:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
	goto L244
L246:
	;
	goto L247
L247:
	;
	v955 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 4, 4))) = v955
	v957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 0, 4))) = v957
	v959 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v154 == v959 {
		goto L248
	} else {
		goto L249
	}
L248:
	;
	v961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v961
	goto L250
L249:
	;
	goto L250
L250:
	;
	v963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v963 != v154 {
		goto L244
	} else {
		goto L251
	}
L251:
	;
	v965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v965
	goto L244
L252:
	;
	v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 44, 4)))
	v991 = (v981 ^ int32(-1)) & int32(2)
	goto L35
L253:
	;
	v1031 = v1008
	goto L255
L254:
	;
	v1009 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	if v154 == v1009 {
		goto L257
	} else {
		goto L258
	}
L255:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 28, 4))) = v1031 + int32(1)
	if v1006 == int32(0) {
		goto L264
	} else {
		goto L265
	}
L256:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4))) = int32(0)
	v1028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 28, 4)))
	v1031 = v1028
	goto L255
L257:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
	goto L256
L258:
	;
	goto L259
L259:
	;
	v1013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1009)), 4, 4))) = v1013
	v1015 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 0, 4))) = v1015
	v1017 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v154 == v1017 {
		goto L260
	} else {
		goto L261
	}
L260:
	;
	v1019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v1019
	goto L262
L261:
	;
	goto L262
L262:
	;
	v1021 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v1021 != v154 {
		goto L256
	} else {
		goto L263
	}
L263:
	;
	v1023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v1023
	goto L256
L264:
	;
	v1037 = m.G1
	v1040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1037+int32(368))), 0, 4)))
	goto L267
L265:
	;
	goto L266
L266:
	;
	if l4 == int32(0) {
		goto L276
	} else {
		goto L277
	}
L267:
	;
	v1041 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 20, 4)))
	if v1041 == int32(0) {
		goto L269
	} else {
		goto L270
	}
L268:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 20, 4))) = v1040
	goto L272
L269:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 84, 4))) = v1040
	goto L268
L270:
	;
	goto L271
L271:
	;
	v1045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1041)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 84, 4))) = v1045
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1041)), 84, 4))) = v1040
	goto L268
L272:
	;
	v1065 = F___pthread_cond_timedwait(m, v1040+int32(4), v22, int32(0))
	mBase = m.M
	goto L274
L273:
	;
	goto L266
L274:
	;
	v1066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 84, 4)))
	if v1066 != 0 {
		goto L272
	} else {
		goto L275
	}
L275:
	;
	goto L273
L276:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(0)
	v1414 = v154
	goto L1
L277:
	;
	goto L278
L278:
	;
	goto L280
L279:
	;
	if v1097&int32(32) != 0 {
		goto L306
	} else {
		goto L307
	}
L280:
	;
	v1097 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 44, 4)))
	if v1097&int32(16) == int32(0) {
		goto L279
	} else {
		goto L282
	}
L281:
	;
	v1133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 4)))
	v1134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1133)), 24, 4)))
	v1136 = v1134 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1133)), 24, 4))) = v1136
	if v1136 != 0 {
		goto L293
	} else {
		goto L294
	}
L282:
	;
	v1102 = m.G1
	v1105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1102+int32(368))), 0, 4)))
	goto L283
L283:
	;
	v1106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 24, 4)))
	if v1106 == int32(0) {
		goto L285
	} else {
		goto L286
	}
L284:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 24, 4))) = v1105
	goto L288
L285:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1105)), 84, 4))) = v1105
	goto L284
L286:
	;
	goto L287
L287:
	;
	v1110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1106)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1105)), 84, 4))) = v1110
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1106)), 84, 4))) = v1105
	goto L284
L288:
	;
	v1130 = F___pthread_cond_timedwait(m, v1105+int32(4), v22, int32(0))
	mBase = m.M
	goto L290
L289:
	;
	v1132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if v1132 != 0 {
		goto L280
	} else {
		goto L292
	}
L290:
	;
	v1131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1105)), 84, 4)))
	if v1131 != 0 {
		goto L288
	} else {
		goto L291
	}
L291:
	;
	goto L289
L292:
	;
	goto L281
L293:
	;
	F_unreg_request_1(m, l0, v154, int32(1))
	mBase = m.M
	goto L32
L294:
	;
	v1138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 64, 4)))
	if v1138 == int32(0) {
		goto L293
	} else {
		goto L295
	}
L295:
	;
	v1142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 0, 4)))
	if v1142 == int32(0) {
		goto L297
	} else {
		goto L298
	}
L296:
	;
	goto L293
L297:
	;
	v1146 = F___private_cond_signal(m, v1138, int32(1))
	mBase = m.M
	goto L296
L298:
	;
	goto L299
L299:
	;
	v1147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 12, 4)))
	if v1147 != 0 {
		goto L300
	} else {
		goto L301
	}
L300:
	;
	v1149 = v1138 + int32(8)
	goto L303
L301:
	;
	goto L302
L302:
	;
	goto L296
L303:
	;
	v1152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1149)), 0, 4)))
	v1156 = base.AtomicRmwCmpxchg32(m, v1149, int32(0), v1152, v1152+int32(1))
	if v1152 != v1156 {
		goto L303
	} else {
		goto L305
	}
L304:
	;
	F___wasilibc_futex_wake_wasix(m, v1149, int32(1))
	mBase = m.M
	goto L302
L305:
	;
	goto L304
L306:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(0)
	v1414 = v154
	goto L1
L307:
	;
	goto L308
L308:
	;
	v1173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 4)))
	v1174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1173)), 24, 4)))
	v1176 = v1174 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1173)), 24, 4))) = v1176
	if v1176 != 0 {
		goto L309
	} else {
		goto L310
	}
L309:
	;
	v1207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 44, 1))))
	if v1207&int32(140) == int32(0) {
		goto L322
	} else {
		goto L323
	}
L310:
	;
	v1178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 64, 4)))
	if v1178 == int32(0) {
		goto L309
	} else {
		goto L311
	}
L311:
	;
	v1182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1178)), 0, 4)))
	if v1182 == int32(0) {
		goto L313
	} else {
		goto L314
	}
L312:
	;
	goto L309
L313:
	;
	v1186 = F___private_cond_signal(m, v1178, int32(1))
	mBase = m.M
	goto L312
L314:
	;
	goto L315
L315:
	;
	v1187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1178)), 12, 4)))
	if v1187 != 0 {
		goto L316
	} else {
		goto L317
	}
L316:
	;
	v1189 = v1178 + int32(8)
	goto L319
L317:
	;
	goto L318
L318:
	;
	goto L312
L319:
	;
	v1192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1189)), 0, 4)))
	v1196 = base.AtomicRmwCmpxchg32(m, v1189, int32(0), v1192, v1192+int32(1))
	if v1192 != v1196 {
		goto L319
	} else {
		goto L321
	}
L320:
	;
	F___wasilibc_futex_wake_wasix(m, v1189, int32(1))
	mBase = m.M
	goto L318
L321:
	;
	goto L320
L322:
	;
	v1215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 4)))
	if v1215 != 0 {
		goto L326
	} else {
		goto L327
	}
L323:
	;
	goto L324
L324:
	;
	F_unreg_request_1(m, l0, v154, int32(1))
	mBase = m.M
	goto L358
L325:
	;
	v1414 = int32(0)
	goto L1
L326:
	;
	v1216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 44, 4))) = v1216 | int32(8)
	v1220 = F__my_thread_var(m)
	mBase = m.M
	v1221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 4)))
	v1222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1221)), 24, 4)))
	if v1222 != 0 {
		goto L329
	} else {
		goto L330
	}
L327:
	;
	goto L328
L328:
	;
	F_unreg_request_1(m, l0, v154, int32(0))
	mBase = m.M
	v1254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 44, 4)))
	if v1254&int32(128) != 0 {
		goto L335
	} else {
		goto L336
	}
L329:
	;
	v1226 = v1220 + int32(4)
	goto L332
L330:
	;
	goto L331
L331:
	;
	v1243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 44, 4))) = v1243 & int32(-9)
	goto L328
L332:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 64, 4))) = v1226
	v1233 = F_pthread_cond_wait(m, v1226, l0+int32(108))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 64, 4))) = int32(0)
	v1236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 4)))
	v1237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1236)), 24, 4)))
	if v1237 != 0 {
		goto L332
	} else {
		goto L334
	}
L333:
	;
	goto L331
L334:
	;
	goto L333
L335:
	;
	goto L325
L336:
	;
	if v1254&int32(1) == int32(0) {
		goto L337
	} else {
		goto L338
	}
L337:
	;
	v1261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	if v154 == v1261 {
		goto L341
	} else {
		goto L342
	}
L338:
	;
	goto L339
L339:
	;
	v1282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 48, 4)))
	if v1282 == int32(1) {
		goto L348
	} else {
		goto L349
	}
L340:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4))) = int32(0)
	goto L339
L341:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
	goto L340
L342:
	;
	goto L343
L343:
	;
	v1265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1261)), 4, 4))) = v1265
	v1267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1265)), 0, 4))) = v1267
	v1269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v154 == v1269 {
		goto L344
	} else {
		goto L345
	}
L344:
	;
	v1271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v1271
	goto L346
L345:
	;
	goto L346
L346:
	;
	v1273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v1273 != v154 {
		goto L340
	} else {
		goto L347
	}
L347:
	;
	v1275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v1275
	goto L340
L348:
	;
	v1285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v1285 - int32(1)
	goto L350
L349:
	;
	goto L350
L350:
	;
	v1289 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 48, 4))) = v1289
	v1292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 12, 4)))
	v1293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 8, 4)))
	if v1293 != 0 {
		goto L351
	} else {
		goto L352
	}
L351:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 12, 4))) = v1292
	v1295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 8, 4)))
	v1296 = v1295
	goto L353
L352:
	;
	v1296 = v1289
	goto L353
L353:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1292)), 0, 4))) = v1296
	v1298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 4)))
	F_unlink_hash_1(m, l0, v1298)
	mBase = m.M
	v1300 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 4))) = v1300
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 40, 8))) = int64(0)
	v1304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 36, 4))) = v1304
	v1306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4))) = v1306
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v154
	v1309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v1309 + int32(1)
	v1313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 24, 4)))
	if v1313 == v1300 {
		goto L335
	} else {
		goto L354
	}
L354:
	;
	v1316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1313)), 84, 4)))
	v1319 = v1316
	goto L355
L355:
	;
	v1322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1319)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1319)), 84, 4))) = int32(0)
	v1327 = F_pthread_cond_signal(m, v1319+int32(4))
	mBase = m.M
	if v1319 != v1313 {
		v1319 = v1322
		goto L355
	} else {
		goto L357
	}
L356:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 24, 4))) = int32(0)
	goto L335
L357:
	;
	goto L356
L358:
	;
	v1352 = m.G1
	v1355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1352+int32(368))), 0, 4)))
	goto L360
L359:
	;
	v1414 = v1385
	goto L1
L360:
	;
	v1356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 24, 4)))
	if v1356 == int32(0) {
		goto L362
	} else {
		goto L363
	}
L361:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 24, 4))) = v1355
	goto L365
L362:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1355)), 84, 4))) = v1355
	goto L361
L363:
	;
	goto L364
L364:
	;
	v1360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1356)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1355)), 84, 4))) = v1360
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1356)), 84, 4))) = v1355
	goto L361
L365:
	;
	v1380 = F___pthread_cond_timedwait(m, v1355+int32(4), v22, int32(0))
	mBase = m.M
	goto L367
L366:
	;
	v1382 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if v1382 == int32(0) {
		goto L32
	} else {
		goto L369
	}
L367:
	;
	v1381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1355)), 84, 4)))
	if v1381 != 0 {
		goto L365
	} else {
		goto L368
	}
L368:
	;
	goto L366
L369:
	;
	v1385 = int32(0)
	v1386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 4)))
	if v1386 == v1385 {
		v1414 = v1385
		goto L1
	} else {
		goto L370
	}
L370:
	;
	v1389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 12, 4)))
	if v1389 != l1 {
		v1414 = v1385
		goto L1
	} else {
		goto L371
	}
L371:
	;
	v1391 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 16, 8)))
	if v1391 == l2 {
		goto L358
	} else {
		goto L372
	}
L372:
	;
	goto L359
L373:
	;
	goto L4
}
func F_get_key_index_stats(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 580, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v4
	return l0
}
func F_key_cache_insert(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65, 1))))
	if v6 == int32(0) {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
		v15 = m.T0[v14].(func(*base.Module, int32, int32, int64, int32, int32, int32) int32)(m, v11, l1, l2, int32(3), l3, l4)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			return v15
		}
	}
}

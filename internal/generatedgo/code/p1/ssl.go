package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_SSL_hmac(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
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
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100, v100__h uint64
	_, _ = v100, v100__h
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v188, v188__h uint64
	_, _ = v188, v188__h
	var v191 int32
	_ = v191
	var v192, v192__h uint64
	_, _ = v192, v192__h
	var v195 int32
	_ = v195
	var v196, v196__h uint64
	_, _ = v196, v196__h
	var v199 int32
	_ = v199
	var v200, v200__h uint64
	_, _ = v200, v200__h
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v311 int32
	_ = v311
	var v312, v312__h uint64
	_, _ = v312, v312__h
	var v315 int32
	_ = v315
	var v316, v316__h uint64
	_, _ = v316, v316__h
	var v319 int32
	_ = v319
	var v320, v320__h uint64
	_, _ = v320, v320__h
	var v323 int32
	_ = v323
	var v324, v324__h uint64
	_, _ = v324, v324__h
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v353 int32
	_ = v353
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v396 int32
	_ = v396
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v438 int32
	_ = v438
	var v439, v439__h uint64
	_, _ = v439, v439__h
	var v442 int32
	_ = v442
	var v443, v443__h uint64
	_, _ = v443, v443__h
	var v446 int32
	_ = v446
	var v447, v447__h uint64
	_, _ = v447, v447__h
	var v450 int32
	_ = v450
	var v451, v451__h uint64
	_, _ = v451, v451__h
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v480 int32
	_ = v480
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v523 int32
	_ = v523
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v539 int32
	_ = v539
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v565 int32
	_ = v565
	var v566, v566__h uint64
	_, _ = v566, v566__h
	var v569 int32
	_ = v569
	var v570, v570__h uint64
	_, _ = v570, v570__h
	var v573 int32
	_ = v573
	var v574, v574__h uint64
	_, _ = v574, v574__h
	var v577 int32
	_ = v577
	var v578, v578__h uint64
	_, _ = v578, v578__h
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v607 int32
	_ = v607
	var v613 int32
	_ = v613
	var v619 int32
	_ = v619
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v627 int32
	_ = v627
	var v631 int32
	_ = v631
	var v634 int32
	_ = v634
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v642 int32
	_ = v642
	var v647 int32
	_ = v647
	var v653 int32
	_ = v653
	var v655 int32
	_ = v655
	var v657 int32
	_ = v657
	var v659 int32
	_ = v659
	var v663 int32
	_ = v663
	var v666 int32
	_ = v666
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v689 int32
	_ = v689
	var v690, v690__h uint64
	_, _ = v690, v690__h
	var v693 int32
	_ = v693
	var v694, v694__h uint64
	_, _ = v694, v694__h
	var v697 int32
	_ = v697
	var v698, v698__h uint64
	_, _ = v698, v698__h
	var v701 int32
	_ = v701
	var v702, v702__h uint64
	_, _ = v702, v702__h
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v731 int32
	_ = v731
	var v738 int32
	_ = v738
	var v740 int32
	_ = v740
	var v745 int32
	_ = v745
	var v751 int32
	_ = v751
	var v755 int32
	_ = v755
	var v757 int32
	_ = v757
	var v760 int32
	_ = v760
	var v767 int32
	_ = v767
	var v777 int32
	_ = v777
	var v780 int32
	_ = v780
	var v784 int32
	_ = v784
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v793 int32
	_ = v793
	var v798 int32
	_ = v798
	var v802 int32
	_ = v802
	var v803, v803__h uint64
	_, _ = v803, v803__h
	var v804 int32
	_ = v804
	var v810, v810__h uint64
	_, _ = v810, v810__h
	var v815 int32
	_ = v815
	var v819 int32
	_ = v819
	var v825 int32
	_ = v825
	var v827 int32
	_ = v827
	var v829 int32
	_ = v829
	var v833 int32
	_ = v833
	var v837 int32
	_ = v837
	var v840 int32
	_ = v840
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v848 int32
	_ = v848
	var v853 int32
	_ = v853
	var v859 int32
	_ = v859
	var v861 int32
	_ = v861
	var v863 int32
	_ = v863
	var v865 int32
	_ = v865
	var v869 int32
	_ = v869
	var v872 int32
	_ = v872
	var v874 int32
	_ = v874
	var v875 int32
	_ = v875
	var v881 int32
	_ = v881
	var v882 int32
	_ = v882
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v895 int32
	_ = v895
	var v896, v896__h uint64
	_, _ = v896, v896__h
	var v899 int32
	_ = v899
	var v900, v900__h uint64
	_, _ = v900, v900__h
	var v903 int32
	_ = v903
	var v904, v904__h uint64
	_, _ = v904, v904__h
	var v907 int32
	_ = v907
	var v908, v908__h uint64
	_, _ = v908, v908__h
	var v912 int32
	_ = v912
	var v913 int32
	_ = v913
	var v915 int32
	_ = v915
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v937 int32
	_ = v937
	var v942 int32
	_ = v942
	var v943 int32
	_ = v943
	var v949 int32
	_ = v949
	var v951 int32
	_ = v951
	var v953 int32
	_ = v953
	var v957 int32
	_ = v957
	var v961 int32
	_ = v961
	var v964 int32
	_ = v964
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v972 int32
	_ = v972
	var v977 int32
	_ = v977
	var v983 int32
	_ = v983
	var v985 int32
	_ = v985
	var v987 int32
	_ = v987
	var v989 int32
	_ = v989
	var v993 int32
	_ = v993
	var v996 int32
	_ = v996
	var v998 int32
	_ = v998
	var v999 int32
	_ = v999
	var v1005 int32
	_ = v1005
	var v1006 int32
	_ = v1006
	var v1012 int32
	_ = v1012
	var v1013 int32
	_ = v1013
	var v1019 int32
	_ = v1019
	var v1020, v1020__h uint64
	_, _ = v1020, v1020__h
	var v1023 int32
	_ = v1023
	var v1024, v1024__h uint64
	_, _ = v1024, v1024__h
	var v1027 int32
	_ = v1027
	var v1028, v1028__h uint64
	_, _ = v1028, v1028__h
	var v1031 int32
	_ = v1031
	var v1032, v1032__h uint64
	_, _ = v1032, v1032__h
	var v1036 int32
	_ = v1036
	var v1037 int32
	_ = v1037
	var v1039 int32
	_ = v1039
	var v1043 int32
	_ = v1043
	var v1044 int32
	_ = v1044
	var v1061 int32
	_ = v1061
	var v1067 int32
	_ = v1067
	var v1069 int32
	_ = v1069
	var v1075 int32
	_ = v1075
	var v1077 int32
	_ = v1077
	var v1079 int32
	_ = v1079
	var v1083 int32
	_ = v1083
	var v1087 int32
	_ = v1087
	var v1090 int32
	_ = v1090
	var v1094 int32
	_ = v1094
	var v1095 int32
	_ = v1095
	var v1098 int32
	_ = v1098
	var v1103 int32
	_ = v1103
	var v1109 int32
	_ = v1109
	var v1111 int32
	_ = v1111
	var v1113 int32
	_ = v1113
	var v1115 int32
	_ = v1115
	var v1119 int32
	_ = v1119
	var v1122 int32
	_ = v1122
	var v1124 int32
	_ = v1124
	var v1125 int32
	_ = v1125
	var v1131 int32
	_ = v1131
	var v1132 int32
	_ = v1132
	var v1138 int32
	_ = v1138
	var v1139 int32
	_ = v1139
	var v1145 int32
	_ = v1145
	var v1146, v1146__h uint64
	_, _ = v1146, v1146__h
	var v1149 int32
	_ = v1149
	var v1150, v1150__h uint64
	_, _ = v1150, v1150__h
	var v1153 int32
	_ = v1153
	var v1154, v1154__h uint64
	_, _ = v1154, v1154__h
	var v1157 int32
	_ = v1157
	var v1158, v1158__h uint64
	_, _ = v1158, v1158__h
	var v1162 int32
	_ = v1162
	var v1163 int32
	_ = v1163
	var v1165 int32
	_ = v1165
	var v1169 int32
	_ = v1169
	var v1170 int32
	_ = v1170
	var v1187 int32
	_ = v1187
	var v1195 int32
	_ = v1195
	var v1200 int32
	_ = v1200
	var v1206 int32
	_ = v1206
	var v1210 int32
	_ = v1210
	var v1212 int32
	_ = v1212
	var v1215 int32
	_ = v1215
	var v1222 int32
	_ = v1222
	var v1232 int32
	_ = v1232
	var v1235 int32
	_ = v1235
	var v1239 int32
	_ = v1239
	var v1243 int32
	_ = v1243
	var v1244 int32
	_ = v1244
	var v1245 int32
	_ = v1245
	var v1248 int32
	_ = v1248
	var v1253 int32
	_ = v1253
	var v1257 int32
	_ = v1257
	var v1258, v1258__h uint64
	_, _ = v1258, v1258__h
	var v1259 int32
	_ = v1259
	var v1265, v1265__h uint64
	_, _ = v1265, v1265__h
	var v1270 int32
	_ = v1270
	var v1273 int32
	_ = v1273
	var v1274 int32
	_ = v1274
	var v1275 int32
	_ = v1275
	var v1281, v1281__h uint64
	_, _ = v1281, v1281__h
	var v1282 int32
	_ = v1282
	var v1285 int32
	_ = v1285
	var v1289 int32
	_ = v1289
	var v1291 int32
	_ = v1291
	var v1292 int32
	_ = v1292
	var v1296 int32
	_ = v1296
	var v1303 int32
	_ = v1303
	var v1310 int32
	_ = v1310
	var v1314 int32
	_ = v1314
	var v1321 int32
	_ = v1321
	var v1324 int32
	_ = v1324
	var v1325 int32
	_ = v1325
	var v1329 int32
	_ = v1329
	var v1335 int32
	_ = v1335
	var v1341 int32
	_ = v1341
	var v1344 int32
	_ = v1344
	v4 = l3
	v6 = l5
	v12 = m.G0
	v14 = v12 - int32(176)
	m.G0 = v14
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 1))))
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
	if l0 == int32(0) {
		v33 = int32(0)
	} else {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
		if base.B2i32(l6 == int32(0)) == int32(base.Ui32(v23)>>(uint(int32(8))%32))&int32(3) {
			v33 = l0 + int32(516)
		} else {
			v33 = l0 + int32(580)
		}
	}
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 3, 1))) = uint8(v4)
	v36 = int32(base.Ui32(v4) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2, 1))) = uint8(v36)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))) = uint8(v6)
	v39 = int32(0)
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v41&int32(64) != 0 {
		v64 = v39
		v65 = v39
	} else {
		if l7 != 0 {
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
			v46 = v44 + int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = v46
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4)))
			if v46 != 0 {
				v64 = v48
				v65 = v44
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4))) = v48 + int32(1)
				v60 = v48
				v64 = v60
				v65 = int32(-1)
			}
		} else {
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4)))
			v54 = v52 + int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4))) = v54
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4)))
			if v54 != 0 {
				v64 = v56
				v65 = v52
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4))) = v56 + int32(1)
				v60 = v56
				v64 = v60
				v65 = int32(-1)
			}
		}
	}
	v67 = int32(16)
	v70 = int32(-16711936)
	v72 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = int32(base.Ui32((v65^base.I32_rotr(v65, v67))&v70)>>(uint(v72)%32)) ^ base.I32_rotr(v65, v72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = int32(base.Ui32((v64^base.I32_rotr(v64, v67))&v70)>>(uint(v72)%32)) ^ base.I32_rotr(v64, v72)
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	switch v90 - int32(1) {
	case 0:
		v94 = v14 + int32(12)
		v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
		v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
		if v94 == int32(0) {
			v109 = int32(-173)
		} else {
			v100, v100__h = 0xefcdab8967452301, 0x1032547698badcfe
			base.Simd_p_v128_store(m, v94, int32(76), v100, v100__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 92, 4))) = v95
			v104 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4))) = v104
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 8))) = int64(0)
			v109 = v104
		}
		if v109 != 0 {
			v1344 = v109
		} else {
			v111 = v14 + int32(12)
			v117 = m.G0
			v119 = v117 - int32(16)
			m.G0 = v119
			v121 = int32(-173)
			if v111 == int32(0) {
				v229 = v121
			} else {
				if v17 != 0 {
					v125 = v33
				} else {
					v125 = int32(1)
				}
				if v125 == int32(0) {
					v229 = v121
				} else {
					v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
					if base.Ui32(int32(63)) < base.Ui32(v129) {
						v229 = int32(-132)
					} else {
						v132 = int32(0)
						if v33|v17 == v132 {
							v229 = v132
						} else {
							v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
							v137 = v136 + v17
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4))) = v137
							if base.Ui32(v137) < base.Ui32(v136) {
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 4))) = v140 + int32(1)
							} else {
							}
							v145 = v14 + int32(24)
							if v129 == int32(0) {
								v173 = v33
								v174 = v17
							} else {
								v151 = int32(64) - v129
								if base.Ui32(v151) <= base.Ui32(v17) {
									v153 = int32(-1)
								} else {
									v153 = int32(0)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 12, 4))) = v153
								v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 12, 4)))
								v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 12, 4)))
								v161 = v155&v151 | v17&(v157^int32(-1))
								if v161 != 0 {
									base.MemoryCopy(m, v145+v129, v33, v161)
								} else {
								}
								v164 = v161 + v129
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4))) = v164
								v166 = v17 - v161
								v167 = v33 + v161
								if v164 != int32(64) {
									v173 = v167
									v174 = v166
								} else {
									F_Transform_1(m, v111, v145)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4))) = int32(0)
									v173 = v167
									v174 = v166
								}
							}
							if base.Ui32(int32(64)) <= base.Ui32(v174) {
								v180 = v173
								v181 = v174
								for {
									v187 = int32(48)
									v191 = int32(32)
									v195 = int32(16)
									v199 = int32(0)
									base.Simd_p_fx23(m, v180, v145)
									F_Transform_1(m, v111, v145)
									mBase = m.M
									v204 = int32(-64)
									v205 = v180 - v204
									v207 = v181 + v204
									if base.Ui32(int32(63)) < base.Ui32(v207) {
										v180 = v205
										v181 = v207
										continue
									} else {
										break
									}
									break
								}
								v211 = v205
								v212 = v207
							} else {
								v211 = v173
								v212 = v174
							}
							if v212 == int32(0) {
								v229 = v132
							} else {
								if v212 != 0 {
									base.MemoryCopy(m, v145, v211, v212)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4))) = v212
								v229 = v132
							}
						}
					}
				}
			}
			m.G0 = v119 + int32(16)
			v234 = v14 + int32(12)
			v235 = int32(15919312)
			v241 = m.G0
			v243 = v241 - int32(16)
			m.G0 = v243
			v245 = int32(-173)
			if v234 == int32(0) {
				v353 = v245
			} else {
				if v16 != 0 {
					v249 = v235
				} else {
					v249 = int32(1)
				}
				if v249 == int32(0) {
					v353 = v245
				} else {
					v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
					if base.Ui32(int32(63)) < base.Ui32(v253) {
						v353 = int32(-132)
					} else {
						v256 = int32(0)
						if v235|v16 == v256 {
							v353 = v256
						} else {
							v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 4, 4)))
							v261 = v260 + v16
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 4, 4))) = v261
							if base.Ui32(v261) < base.Ui32(v260) {
								v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 8, 4))) = v264 + int32(1)
							} else {
							}
							v269 = v14 + int32(24)
							if v253 == int32(0) {
								v297 = v235
								v298 = v16
							} else {
								v275 = int32(64) - v253
								if base.Ui32(v275) <= base.Ui32(v16) {
									v277 = int32(-1)
								} else {
									v277 = int32(0)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 12, 4))) = v277
								v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 12, 4)))
								v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 12, 4)))
								v285 = v279&v275 | v16&(v281^int32(-1))
								if v285 != 0 {
									base.MemoryCopy(m, v269+v253, v235, v285)
								} else {
								}
								v288 = v285 + v253
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4))) = v288
								v290 = v16 - v285
								v291 = v235 + v285
								if v288 != int32(64) {
									v297 = v291
									v298 = v290
								} else {
									F_Transform_1(m, v234, v269)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4))) = int32(0)
									v297 = v291
									v298 = v290
								}
							}
							if base.Ui32(int32(64)) <= base.Ui32(v298) {
								v304 = v297
								v305 = v298
								for {
									v311 = int32(48)
									v315 = int32(32)
									v319 = int32(16)
									v323 = int32(0)
									base.Simd_p_fx23(m, v304, v269)
									F_Transform_1(m, v234, v269)
									mBase = m.M
									v328 = int32(-64)
									v329 = v304 - v328
									v331 = v305 + v328
									if base.Ui32(int32(63)) < base.Ui32(v331) {
										v304 = v329
										v305 = v331
										continue
									} else {
										break
									}
									break
								}
								v335 = v329
								v336 = v331
							} else {
								v335 = v297
								v336 = v298
							}
							if v336 == int32(0) {
								v353 = v256
							} else {
								if v336 != 0 {
									base.MemoryCopy(m, v269, v335, v336)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4))) = v336
								v353 = v256
							}
						}
					}
				}
			}
			m.G0 = v243 + int32(16)
			v359 = v14 + int32(12)
			v361 = v14 + int32(4)
			v362 = int32(8)
			v368 = m.G0
			v370 = v368 - int32(16)
			m.G0 = v370
			v372 = int32(-173)
			if v359 == int32(0) {
				v480 = v372
			} else {
				if v361 == int32(0) {
					v480 = v372
				} else {
					v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 4)))
					if base.Ui32(int32(63)) < base.Ui32(v380) {
						v480 = int32(-132)
					} else {
						v383 = int32(0)
						if v361|v362 == v383 {
							v480 = v383
						} else {
							v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 4, 4)))
							v388 = v387 + v362
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 4, 4))) = v388
							if base.Ui32(v388) < base.Ui32(v387) {
								v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 8, 4))) = v391 + int32(1)
							} else {
							}
							v396 = v14 + int32(24)
							if v380 == int32(0) {
								v424 = v361
								v425 = v362
							} else {
								v402 = int32(64) - v380
								if base.Ui32(v402) <= base.Ui32(v362) {
									v404 = int32(-1)
								} else {
									v404 = int32(0)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 12, 4))) = v404
								v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 12, 4)))
								v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 12, 4)))
								v412 = v406&v402 | v362&(v408^int32(-1))
								if v412 != 0 {
									base.MemoryCopy(m, v396+v380, v361, v412)
								} else {
								}
								v415 = v412 + v380
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 4))) = v415
								v417 = v362 - v412
								v418 = v361 + v412
								if v415 != int32(64) {
									v424 = v418
									v425 = v417
								} else {
									F_Transform_1(m, v359, v396)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 4))) = int32(0)
									v424 = v418
									v425 = v417
								}
							}
							if base.Ui32(int32(64)) <= base.Ui32(v425) {
								v431 = v424
								v432 = v425
								for {
									v438 = int32(48)
									v442 = int32(32)
									v446 = int32(16)
									v450 = int32(0)
									base.Simd_p_fx23(m, v431, v396)
									F_Transform_1(m, v359, v396)
									mBase = m.M
									v455 = int32(-64)
									v456 = v431 - v455
									v458 = v432 + v455
									if base.Ui32(int32(63)) < base.Ui32(v458) {
										v431 = v456
										v432 = v458
										continue
									} else {
										break
									}
									break
								}
								v462 = v456
								v463 = v458
							} else {
								v462 = v424
								v463 = v425
							}
							if v463 == int32(0) {
								v480 = v383
							} else {
								if v463 != 0 {
									base.MemoryCopy(m, v396, v462, v463)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 4))) = v463
								v480 = v383
							}
						}
					}
				}
			}
			m.G0 = v370 + int32(16)
			v486 = v14 + int32(12)
			v488 = v14 + int32(1)
			v489 = int32(3)
			v495 = m.G0
			v497 = v495 - int32(16)
			m.G0 = v497
			v499 = int32(-173)
			if v486 == int32(0) {
				v607 = v499
			} else {
				if v488 == int32(0) {
					v607 = v499
				} else {
					v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 0, 4)))
					if base.Ui32(int32(63)) < base.Ui32(v507) {
						v607 = int32(-132)
					} else {
						v510 = int32(0)
						if v488|v489 == v510 {
							v607 = v510
						} else {
							v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 4, 4)))
							v515 = v514 + v489
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 4, 4))) = v515
							if base.Ui32(v515) < base.Ui32(v514) {
								v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 8, 4))) = v518 + int32(1)
							} else {
							}
							v523 = v14 + int32(24)
							if v507 == int32(0) {
								v551 = v488
								v552 = v489
							} else {
								v529 = int32(64) - v507
								if base.Ui32(v529) <= base.Ui32(v489) {
									v531 = int32(-1)
								} else {
									v531 = int32(0)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 12, 4))) = v531
								v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 12, 4)))
								v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 12, 4)))
								v539 = v533&v529 | v489&(v535^int32(-1))
								if v539 != 0 {
									base.MemoryCopy(m, v523+v507, v488, v539)
								} else {
								}
								v542 = v539 + v507
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 0, 4))) = v542
								v544 = v489 - v539
								v545 = v488 + v539
								if v542 != int32(64) {
									v551 = v545
									v552 = v544
								} else {
									F_Transform_1(m, v486, v523)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 0, 4))) = int32(0)
									v551 = v545
									v552 = v544
								}
							}
							if base.Ui32(int32(64)) <= base.Ui32(v552) {
								v558 = v551
								v559 = v552
								for {
									v565 = int32(48)
									v569 = int32(32)
									v573 = int32(16)
									v577 = int32(0)
									base.Simd_p_fx23(m, v558, v523)
									F_Transform_1(m, v486, v523)
									mBase = m.M
									v582 = int32(-64)
									v583 = v558 - v582
									v585 = v559 + v582
									if base.Ui32(int32(63)) < base.Ui32(v585) {
										v558 = v583
										v559 = v585
										continue
									} else {
										break
									}
									break
								}
								v589 = v583
								v590 = v585
							} else {
								v589 = v551
								v590 = v552
							}
							if v590 == int32(0) {
								v607 = v510
							} else {
								if v590 != 0 {
									base.MemoryCopy(m, v523, v589, v590)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 0, 4))) = v590
								v607 = v510
							}
						}
					}
				}
			}
			m.G0 = v497 + int32(16)
			v613 = v14 + int32(12)
			v619 = m.G0
			v621 = v619 - int32(16)
			m.G0 = v621
			v623 = int32(-173)
			if v613 == int32(0) {
				v731 = v623
			} else {
				if v4 != 0 {
					v627 = l2
				} else {
					v627 = int32(1)
				}
				if v627 == int32(0) {
					v731 = v623
				} else {
					v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 4)))
					if base.Ui32(int32(63)) < base.Ui32(v631) {
						v731 = int32(-132)
					} else {
						v634 = int32(0)
						if l2|v4 == v634 {
							v731 = v634
						} else {
							v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 4, 4)))
							v639 = v638 + v4
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 4, 4))) = v639
							if base.Ui32(v639) < base.Ui32(v638) {
								v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 8, 4))) = v642 + int32(1)
							} else {
							}
							v647 = v14 + int32(24)
							if v631 == int32(0) {
								v675 = l2
								v676 = v4
							} else {
								v653 = int32(64) - v631
								if base.Ui32(v653) <= base.Ui32(v4) {
									v655 = int32(-1)
								} else {
									v655 = int32(0)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 12, 4))) = v655
								v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 12, 4)))
								v659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 12, 4)))
								v663 = v657&v653 | v4&(v659^int32(-1))
								if v663 != 0 {
									base.MemoryCopy(m, v647+v631, l2, v663)
								} else {
								}
								v666 = v663 + v631
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 4))) = v666
								v668 = v4 - v663
								v669 = l2 + v663
								if v666 != int32(64) {
									v675 = v669
									v676 = v668
								} else {
									F_Transform_1(m, v613, v647)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 4))) = int32(0)
									v675 = v669
									v676 = v668
								}
							}
							if base.Ui32(int32(64)) <= base.Ui32(v676) {
								v682 = v675
								v683 = v676
								for {
									v689 = int32(48)
									v693 = int32(32)
									v697 = int32(16)
									v701 = int32(0)
									base.Simd_p_fx23(m, v682, v647)
									F_Transform_1(m, v613, v647)
									mBase = m.M
									v706 = int32(-64)
									v707 = v682 - v706
									v709 = v683 + v706
									if base.Ui32(int32(63)) < base.Ui32(v709) {
										v682 = v707
										v683 = v709
										continue
									} else {
										break
									}
									break
								}
								v713 = v707
								v714 = v709
							} else {
								v713 = v675
								v714 = v676
							}
							if v714 == int32(0) {
								v731 = v634
							} else {
								if v714 != 0 {
									base.MemoryCopy(m, v647, v713, v714)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 4))) = v714
								v731 = v634
							}
						}
					}
				}
			}
			m.G0 = v621 + int32(16)
			if v229|v353|v480|v607|v731 != 0 {
				v1344 = int32(-305)
			} else {
				v738 = v14 + int32(12)
				v740 = v14 + int32(112)
				v745 = int32(-173)
				if v738 == int32(0) {
					v815 = v745
				} else {
					if v740 == int32(0) {
						v815 = v745
					} else {
						v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 0, 4)))
						if base.Ui32(int32(63)) < base.Ui32(v751) {
							v815 = int32(-132)
						} else {
							v755 = v14 + int32(24)
							v757 = int32(128)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755+v751)), 0, 1))) = uint8(v757)
							v760 = v751 + int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 0, 4))) = v760
							if base.Ui32(int32(56)) <= base.Ui32(v751) {
								if v751 == int32(63) {
								} else {
									v767 = v751 ^ int32(63)
									if v767 == int32(0) {
									} else {
										base.MemoryFill(m, v760+v755, int32(0), v767)
									}
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 0, 4))) = int32(64)
								F_Transform_1(m, v738, v755)
								mBase = m.M
								v777 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 0, 4))) = v777
								v780 = v777
							} else {
								v780 = v760
							}
							v784 = int32(56) - v780
							if v784 != 0 {
								base.MemoryFill(m, v780+v755, int32(0), v784)
							} else {
							}
							v788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 4, 4)))
							v789 = int32(3)
							v790 = v788 << (uint(v789) % 32)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 68, 4))) = v790
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 4, 4))) = v790
							v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 8, 4)))
							v798 = v793<<(uint(v789)%32) | int32(base.Ui32(v788)>>(uint(int32(29))%32))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 8, 4))) = v798
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 72, 4))) = v798
							F_Transform_1(m, v738, v755)
							mBase = m.M
							v802 = int32(76)
							v804 = int32(0)
							base.Simd_p_fx24(m, v738, v740)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 8, 4))) = v804
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 0, 8))) = int64(0)
							v810, v810__h = 0xefcdab8967452301, 0x1032547698badcfe
							base.Simd_p_v128_store(m, v738, v802, v810, v810__h)
							v815 = int32(0)
						}
					}
				}
				if v815 != 0 {
					v1344 = int32(-305)
				} else {
					v819 = v14 + int32(12)
					v825 = m.G0
					v827 = v825 - int32(16)
					m.G0 = v827
					v829 = int32(-173)
					if v819 == int32(0) {
						v937 = v829
					} else {
						if v17 != 0 {
							v833 = v33
						} else {
							v833 = int32(1)
						}
						if v833 == int32(0) {
							v937 = v829
						} else {
							v837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 0, 4)))
							if base.Ui32(int32(63)) < base.Ui32(v837) {
								v937 = int32(-132)
							} else {
								v840 = int32(0)
								if v33|v17 == v840 {
									v937 = v840
								} else {
									v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 4, 4)))
									v845 = v844 + v17
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 4, 4))) = v845
									if base.Ui32(v845) < base.Ui32(v844) {
										v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 8, 4))) = v848 + int32(1)
									} else {
									}
									v853 = v14 + int32(24)
									if v837 == int32(0) {
										v881 = v33
										v882 = v17
									} else {
										v859 = int32(64) - v837
										if base.Ui32(v859) <= base.Ui32(v17) {
											v861 = int32(-1)
										} else {
											v861 = int32(0)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 12, 4))) = v861
										v863 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 12, 4)))
										v865 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 12, 4)))
										v869 = v863&v859 | v17&(v865^int32(-1))
										if v869 != 0 {
											base.MemoryCopy(m, v853+v837, v33, v869)
										} else {
										}
										v872 = v869 + v837
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 0, 4))) = v872
										v874 = v17 - v869
										v875 = v33 + v869
										if v872 != int32(64) {
											v881 = v875
											v882 = v874
										} else {
											F_Transform_1(m, v819, v853)
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 0, 4))) = int32(0)
											v881 = v875
											v882 = v874
										}
									}
									if base.Ui32(int32(64)) <= base.Ui32(v882) {
										v888 = v881
										v889 = v882
										for {
											v895 = int32(48)
											v899 = int32(32)
											v903 = int32(16)
											v907 = int32(0)
											base.Simd_p_fx23(m, v888, v853)
											F_Transform_1(m, v819, v853)
											mBase = m.M
											v912 = int32(-64)
											v913 = v888 - v912
											v915 = v889 + v912
											if base.Ui32(int32(63)) < base.Ui32(v915) {
												v888 = v913
												v889 = v915
												continue
											} else {
												break
											}
											break
										}
										v919 = v913
										v920 = v915
									} else {
										v919 = v881
										v920 = v882
									}
									if v920 == int32(0) {
										v937 = v840
									} else {
										if v920 != 0 {
											base.MemoryCopy(m, v853, v919, v920)
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 0, 4))) = v920
										v937 = v840
									}
								}
							}
						}
					}
					m.G0 = v827 + int32(16)
					v942 = v14 + int32(12)
					v943 = int32(15919360)
					v949 = m.G0
					v951 = v949 - int32(16)
					m.G0 = v951
					v953 = int32(-173)
					if v942 == int32(0) {
						v1061 = v953
					} else {
						if v16 != 0 {
							v957 = v943
						} else {
							v957 = int32(1)
						}
						if v957 == int32(0) {
							v1061 = v953
						} else {
							v961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v942)), 0, 4)))
							if base.Ui32(int32(63)) < base.Ui32(v961) {
								v1061 = int32(-132)
							} else {
								v964 = int32(0)
								if v943|v16 == v964 {
									v1061 = v964
								} else {
									v968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v942)), 4, 4)))
									v969 = v968 + v16
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v942)), 4, 4))) = v969
									if base.Ui32(v969) < base.Ui32(v968) {
										v972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v942)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v942)), 8, 4))) = v972 + int32(1)
									} else {
									}
									v977 = v14 + int32(24)
									if v961 == int32(0) {
										v1005 = v943
										v1006 = v16
									} else {
										v983 = int32(64) - v961
										if base.Ui32(v983) <= base.Ui32(v16) {
											v985 = int32(-1)
										} else {
											v985 = int32(0)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 12, 4))) = v985
										v987 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 12, 4)))
										v989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 12, 4)))
										v993 = v987&v983 | v16&(v989^int32(-1))
										if v993 != 0 {
											base.MemoryCopy(m, v977+v961, v943, v993)
										} else {
										}
										v996 = v993 + v961
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v942)), 0, 4))) = v996
										v998 = v16 - v993
										v999 = v943 + v993
										if v996 != int32(64) {
											v1005 = v999
											v1006 = v998
										} else {
											F_Transform_1(m, v942, v977)
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v942)), 0, 4))) = int32(0)
											v1005 = v999
											v1006 = v998
										}
									}
									if base.Ui32(int32(64)) <= base.Ui32(v1006) {
										v1012 = v1005
										v1013 = v1006
										for {
											v1019 = int32(48)
											v1023 = int32(32)
											v1027 = int32(16)
											v1031 = int32(0)
											base.Simd_p_fx23(m, v1012, v977)
											F_Transform_1(m, v942, v977)
											mBase = m.M
											v1036 = int32(-64)
											v1037 = v1012 - v1036
											v1039 = v1013 + v1036
											if base.Ui32(int32(63)) < base.Ui32(v1039) {
												v1012 = v1037
												v1013 = v1039
												continue
											} else {
												break
											}
											break
										}
										v1043 = v1037
										v1044 = v1039
									} else {
										v1043 = v1005
										v1044 = v1006
									}
									if v1044 == int32(0) {
										v1061 = v964
									} else {
										if v1044 != 0 {
											base.MemoryCopy(m, v977, v1043, v1044)
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v942)), 0, 4))) = v1044
										v1061 = v964
									}
								}
							}
						}
					}
					m.G0 = v951 + int32(16)
					v1067 = v14 + int32(12)
					v1069 = v14 + int32(112)
					v1075 = m.G0
					v1077 = v1075 - int32(16)
					m.G0 = v1077
					v1079 = int32(-173)
					if v1067 == int32(0) {
						v1187 = v1079
					} else {
						if v17 != 0 {
							v1083 = v1069
						} else {
							v1083 = int32(1)
						}
						if v1083 == int32(0) {
							v1187 = v1079
						} else {
							v1087 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1067)), 0, 4)))
							if base.Ui32(int32(63)) < base.Ui32(v1087) {
								v1187 = int32(-132)
							} else {
								v1090 = int32(0)
								if v1069|v17 == v1090 {
									v1187 = v1090
								} else {
									v1094 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1067)), 4, 4)))
									v1095 = v1094 + v17
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1067)), 4, 4))) = v1095
									if base.Ui32(v1095) < base.Ui32(v1094) {
										v1098 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1067)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1067)), 8, 4))) = v1098 + int32(1)
									} else {
									}
									v1103 = v14 + int32(24)
									if v1087 == int32(0) {
										v1131 = v1069
										v1132 = v17
									} else {
										v1109 = int32(64) - v1087
										if base.Ui32(v1109) <= base.Ui32(v17) {
											v1111 = int32(-1)
										} else {
											v1111 = int32(0)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1077)), 12, 4))) = v1111
										v1113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1077)), 12, 4)))
										v1115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1077)), 12, 4)))
										v1119 = v1113&v1109 | v17&(v1115^int32(-1))
										if v1119 != 0 {
											base.MemoryCopy(m, v1103+v1087, v1069, v1119)
										} else {
										}
										v1122 = v1119 + v1087
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1067)), 0, 4))) = v1122
										v1124 = v17 - v1119
										v1125 = v1069 + v1119
										if v1122 != int32(64) {
											v1131 = v1125
											v1132 = v1124
										} else {
											F_Transform_1(m, v1067, v1103)
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1067)), 0, 4))) = int32(0)
											v1131 = v1125
											v1132 = v1124
										}
									}
									if base.Ui32(int32(64)) <= base.Ui32(v1132) {
										v1138 = v1131
										v1139 = v1132
										for {
											v1145 = int32(48)
											v1149 = int32(32)
											v1153 = int32(16)
											v1157 = int32(0)
											base.Simd_p_fx23(m, v1138, v1103)
											F_Transform_1(m, v1067, v1103)
											mBase = m.M
											v1162 = int32(-64)
											v1163 = v1138 - v1162
											v1165 = v1139 + v1162
											if base.Ui32(int32(63)) < base.Ui32(v1165) {
												v1138 = v1163
												v1139 = v1165
												continue
											} else {
												break
											}
											break
										}
										v1169 = v1163
										v1170 = v1165
									} else {
										v1169 = v1131
										v1170 = v1132
									}
									if v1170 == int32(0) {
										v1187 = v1090
									} else {
										if v1170 != 0 {
											base.MemoryCopy(m, v1103, v1169, v1170)
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1067)), 0, 4))) = v1170
										v1187 = v1090
									}
								}
							}
						}
					}
					m.G0 = v1077 + int32(16)
					if v937|v1061|v1187 != 0 {
						v1344 = int32(-305)
					} else {
						v1195 = v14 + int32(12)
						v1200 = int32(-173)
						if v1195 == int32(0) {
							v1270 = v1200
						} else {
							if l1 == int32(0) {
								v1270 = v1200
							} else {
								v1206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1195)), 0, 4)))
								if base.Ui32(int32(63)) < base.Ui32(v1206) {
									v1270 = int32(-132)
								} else {
									v1210 = v14 + int32(24)
									v1212 = int32(128)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1210+v1206)), 0, 1))) = uint8(v1212)
									v1215 = v1206 + int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1195)), 0, 4))) = v1215
									if base.Ui32(int32(56)) <= base.Ui32(v1206) {
										if v1206 == int32(63) {
										} else {
											v1222 = v1206 ^ int32(63)
											if v1222 == int32(0) {
											} else {
												base.MemoryFill(m, v1215+v1210, int32(0), v1222)
											}
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1195)), 0, 4))) = int32(64)
										F_Transform_1(m, v1195, v1210)
										mBase = m.M
										v1232 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1195)), 0, 4))) = v1232
										v1235 = v1232
									} else {
										v1235 = v1215
									}
									v1239 = int32(56) - v1235
									if v1239 != 0 {
										base.MemoryFill(m, v1235+v1210, int32(0), v1239)
									} else {
									}
									v1243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1195)), 4, 4)))
									v1244 = int32(3)
									v1245 = v1243 << (uint(v1244) % 32)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1195)), 68, 4))) = v1245
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1195)), 4, 4))) = v1245
									v1248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1195)), 8, 4)))
									v1253 = v1248<<(uint(v1244)%32) | int32(base.Ui32(v1243)>>(uint(int32(29))%32))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1195)), 8, 4))) = v1253
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1195)), 72, 4))) = v1253
									F_Transform_1(m, v1195, v1210)
									mBase = m.M
									v1257 = int32(76)
									v1259 = int32(0)
									base.Simd_p_fx24(m, v1195, l1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1195)), 8, 4))) = v1259
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1195)), 0, 8))) = int64(0)
									v1265, v1265__h = 0xefcdab8967452301, 0x1032547698badcfe
									base.Simd_p_v128_store(m, v1195, v1257, v1265, v1265__h)
									v1270 = int32(0)
								}
							}
						}
						if v1270 != 0 {
							v1344 = int32(-305)
						} else {
							v1344 = int32(0)
						}
					}
				}
			}
		}
	case 1:
		v1273 = v14 + int32(12)
		v1274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
		v1275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
		if v1273 == int32(0) {
			v1289 = int32(-173)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1273)), 92, 4))) = int32(-1009589776)
			v1281, v1281__h = 0xefcdab8967452301, 0x1032547698badcfe
			v1282 = int32(76)
			base.Simd_p_v128_store(m, v1273, v1282, v1281, v1281__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1273)), 96, 4))) = v1274
			v1285 = int32(0)
			base.MemoryFill(m, v1273, v1285, v1282)
			v1289 = v1285
		}
		if v1289 != 0 {
			v1344 = v1289
		} else {
			v1291 = v14 + int32(12)
			v1292 = F_wc_ShaUpdate(m, v1291, v33, v17)
			mBase = m.M
			v1296 = F_wc_ShaUpdate(m, v1291, int32(15919312), v16)
			mBase = m.M
			v1303 = F_wc_ShaUpdate(m, v1291, v14+int32(4), int32(8))
			mBase = m.M
			v1310 = F_wc_ShaUpdate(m, v1291, v14+int32(1), int32(3))
			mBase = m.M
			v1314 = F_wc_ShaUpdate(m, v1291, l2, v4)
			mBase = m.M
			if v1292|v1296|v1303|v1310|v1314 != 0 {
				v1344 = int32(-305)
			} else {
				v1321 = F_wc_ShaFinal(m, v14+int32(12), v14+int32(112))
				mBase = m.M
				if v1321 != 0 {
					v1344 = int32(-305)
				} else {
					v1324 = v14 + int32(12)
					v1325 = F_wc_ShaUpdate(m, v1324, v33, v17)
					mBase = m.M
					v1329 = F_wc_ShaUpdate(m, v1324, int32(15919360), v16)
					mBase = m.M
					v1335 = F_wc_ShaUpdate(m, v1324, v14+int32(112), v17)
					mBase = m.M
					if v1325|v1329|v1335 != 0 {
						v1344 = int32(-305)
					} else {
						v1341 = F_wc_ShaFinal(m, v14+int32(12), l1)
						mBase = m.M
						if v1341 != 0 {
							v1344 = int32(-305)
						} else {
							v1344 = int32(0)
						}
					}
				}
			}
		}
	default:
		v1344 = int32(-305)
	}
	m.G0 = v14 + int32(176)
	return v1344
}

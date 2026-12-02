package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_BuildCertHashes(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v83, v83__h uint64
	_, _ = v83, v83__h
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v168 int64
	_ = v168
	var v170 int32
	_ = v170
	var v182 int32
	_ = v182
	var v194 int64
	_ = v194
	var v196 int32
	_ = v196
	var v208 int32
	_ = v208
	var v220 int32
	_ = v220
	var v232 int32
	_ = v232
	var v245, v245__h uint64
	_, _ = v245, v245__h
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v278, v278__h uint64
	_, _ = v278, v278__h
	var v281 int32
	_ = v281
	var v282, v282__h uint64
	_, _ = v282, v282__h
	var v285 int32
	_ = v285
	var v286, v286__h uint64
	_, _ = v286, v286__h
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v317, v317__h uint64
	_, _ = v317, v317__h
	var v320 int32
	_ = v320
	var v321, v321__h uint64
	_, _ = v321, v321__h
	var v324 int32
	_ = v324
	var v325, v325__h uint64
	_, _ = v325, v325__h
	var v328 int32
	_ = v328
	var v329, v329__h uint64
	_, _ = v329, v329__h
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v392 int32
	_ = v392
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v434 int32
	_ = v434
	var v435, v435__h uint64
	_, _ = v435, v435__h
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
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v476 int32
	_ = v476
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v515 int32
	_ = v515
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v531 int32
	_ = v531
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v557 int32
	_ = v557
	var v558, v558__h uint64
	_, _ = v558, v558__h
	var v561 int32
	_ = v561
	var v562, v562__h uint64
	_, _ = v562, v562__h
	var v565 int32
	_ = v565
	var v566, v566__h uint64
	_, _ = v566, v566__h
	var v569 int32
	_ = v569
	var v570, v570__h uint64
	_, _ = v570, v570__h
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v599 int32
	_ = v599
	var v604 int32
	_ = v604
	var v609 int32
	_ = v609
	var v615 int32
	_ = v615
	var v619 int32
	_ = v619
	var v621 int32
	_ = v621
	var v624 int32
	_ = v624
	var v631 int32
	_ = v631
	var v641 int32
	_ = v641
	var v644 int32
	_ = v644
	var v648 int32
	_ = v648
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v657 int32
	_ = v657
	var v662 int32
	_ = v662
	var v666 int32
	_ = v666
	var v667, v667__h uint64
	_, _ = v667, v667__h
	var v668 int32
	_ = v668
	var v674, v674__h uint64
	_, _ = v674, v674__h
	var v679 int32
	_ = v679
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v686, v686__h uint64
	_, _ = v686, v686__h
	var v690 int32
	_ = v690
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v705 int32
	_ = v705
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v717 int32
	_ = v717
	var v720 int32
	_ = v720
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v728 int32
	_ = v728
	var v733 int32
	_ = v733
	var v739 int32
	_ = v739
	var v741 int32
	_ = v741
	var v743 int32
	_ = v743
	var v745 int32
	_ = v745
	var v749 int32
	_ = v749
	var v752 int32
	_ = v752
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v768 int32
	_ = v768
	var v769 int32
	_ = v769
	var v775 int32
	_ = v775
	var v776, v776__h uint64
	_, _ = v776, v776__h
	var v779 int32
	_ = v779
	var v780, v780__h uint64
	_, _ = v780, v780__h
	var v783 int32
	_ = v783
	var v784, v784__h uint64
	_, _ = v784, v784__h
	var v787 int32
	_ = v787
	var v788, v788__h uint64
	_, _ = v788, v788__h
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v795 int32
	_ = v795
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v817 int32
	_ = v817
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v828 int32
	_ = v828
	var v830 int32
	_ = v830
	var v840 int32
	_ = v840
	var v843 int32
	_ = v843
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v851 int32
	_ = v851
	var v856 int32
	_ = v856
	var v862 int32
	_ = v862
	var v864 int32
	_ = v864
	var v866 int32
	_ = v866
	var v868 int32
	_ = v868
	var v872 int32
	_ = v872
	var v875 int32
	_ = v875
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v898 int32
	_ = v898
	var v899, v899__h uint64
	_, _ = v899, v899__h
	var v902 int32
	_ = v902
	var v903, v903__h uint64
	_, _ = v903, v903__h
	var v906 int32
	_ = v906
	var v907, v907__h uint64
	_, _ = v907, v907__h
	var v910 int32
	_ = v910
	var v911, v911__h uint64
	_, _ = v911, v911__h
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v918 int32
	_ = v918
	var v922 int32
	_ = v922
	var v923 int32
	_ = v923
	var v940 int32
	_ = v940
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v952 int32
	_ = v952
	var v954 int32
	_ = v954
	var v956 int32
	_ = v956
	var v964 int32
	_ = v964
	var v967 int32
	_ = v967
	var v971 int32
	_ = v971
	var v972 int32
	_ = v972
	var v975 int32
	_ = v975
	var v980 int32
	_ = v980
	var v986 int32
	_ = v986
	var v988 int32
	_ = v988
	var v990 int32
	_ = v990
	var v992 int32
	_ = v992
	var v996 int32
	_ = v996
	var v999 int32
	_ = v999
	var v1001 int32
	_ = v1001
	var v1002 int32
	_ = v1002
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1015 int32
	_ = v1015
	var v1016 int32
	_ = v1016
	var v1022 int32
	_ = v1022
	var v1023, v1023__h uint64
	_, _ = v1023, v1023__h
	var v1026 int32
	_ = v1026
	var v1027, v1027__h uint64
	_, _ = v1027, v1027__h
	var v1030 int32
	_ = v1030
	var v1031, v1031__h uint64
	_, _ = v1031, v1031__h
	var v1034 int32
	_ = v1034
	var v1035, v1035__h uint64
	_, _ = v1035, v1035__h
	var v1039 int32
	_ = v1039
	var v1040 int32
	_ = v1040
	var v1042 int32
	_ = v1042
	var v1046 int32
	_ = v1046
	var v1047 int32
	_ = v1047
	var v1064 int32
	_ = v1064
	var v1072 int32
	_ = v1072
	var v1078 int32
	_ = v1078
	var v1082 int32
	_ = v1082
	var v1084 int32
	_ = v1084
	var v1087 int32
	_ = v1087
	var v1094 int32
	_ = v1094
	var v1104 int32
	_ = v1104
	var v1107 int32
	_ = v1107
	var v1111 int32
	_ = v1111
	var v1115 int32
	_ = v1115
	var v1116 int32
	_ = v1116
	var v1117 int32
	_ = v1117
	var v1120 int32
	_ = v1120
	var v1125 int32
	_ = v1125
	var v1129 int32
	_ = v1129
	var v1130, v1130__h uint64
	_, _ = v1130, v1130__h
	var v1131 int32
	_ = v1131
	var v1137, v1137__h uint64
	_, _ = v1137, v1137__h
	var v1142 int32
	_ = v1142
	var v1144 int32
	_ = v1144
	var v1147 int32
	_ = v1147
	var v1149 int32
	_ = v1149
	var v1151 int32
	_ = v1151
	var v1159 int32
	_ = v1159
	var v1160 int32
	_ = v1160
	var v1164 int32
	_ = v1164
	var v1167 int32
	_ = v1167
	var v1170 int32
	_ = v1170
	var v1171 int32
	_ = v1171
	var v1172 int32
	_ = v1172
	var v1178, v1178__h uint64
	_, _ = v1178, v1178__h
	var v1179 int32
	_ = v1179
	var v1182 int32
	_ = v1182
	var v1186 int32
	_ = v1186
	var v1187 int32
	_ = v1187
	var v1191 int32
	_ = v1191
	var v1194 int32
	_ = v1194
	var v1198 int32
	_ = v1198
	var v1201 int32
	_ = v1201
	var v1204 int32
	_ = v1204
	v5 = m.G0
	v7 = v5 - int32(144)
	m.G0 = v7
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v9&int32(8) != 0 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
		v14 = v12 + int32(460)
		v19 = m.G0
		v21 = v19 - int32(96)
		m.G0 = v21
		v23 = int32(-173)
		if v14 == int32(0) {
			v88 = v23
		} else {
			if l1 == int32(0) {
				v88 = v23
			} else {
				base.MemoryCopy(m, v21, v14, int32(96))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
				if base.Ui32(int32(63)) < base.Ui32(v31) {
					v88 = int32(-132)
				} else {
					v35 = v21 + int32(12)
					v37 = int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+v31)), 0, 1))) = uint8(v37)
					v40 = v31 + int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v40
					if base.Ui32(int32(56)) <= base.Ui32(v31) {
						if v31 == int32(63) {
						} else {
							v47 = v31 ^ int32(63)
							if v47 == int32(0) {
							} else {
								base.MemoryFill(m, v40+v35, int32(0), v47)
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(64)
						F_Transform_1(m, v21, v35)
						mBase = m.M
						v57 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v57
						v60 = v57
					} else {
						v60 = v40
					}
					v64 = int32(56) - v60
					if v64 != 0 {
						base.MemoryFill(m, v60+v35, int32(0), v64)
					} else {
					}
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
					v69 = int32(3)
					v70 = v68 << (uint(v69) % 32)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 4))) = v70
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v70
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
					v78 = v73<<(uint(v69)%32) | int32(base.Ui32(v68)>>(uint(int32(29))%32))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v78
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4))) = v78
					F_Transform_1(m, v21, v35)
					mBase = m.M
					base.Simd_p_fx24(m, v21, l1)
					v88 = int32(0)
				}
			}
		}
		m.G0 = v21 + int32(96)
		if v88 != 0 {
			v1204 = v88
		} else {
			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
			v95 = v93 + int32(360)
			v97 = l1 + int32(16)
			v100 = m.G0
			v102 = v100 - int32(112)
			m.G0 = v102
			v104 = int32(-173)
			if v95 == int32(0) {
				v112 = v104
			} else {
				if v97 == int32(0) {
					v112 = v104
				} else {
					base.MemoryCopy(m, v102, v95, int32(100))
					v111 = F_wc_ShaFinal(m, v102, v97)
					mBase = m.M
					v112 = v111
				}
			}
			m.G0 = v102 + int32(112)
			if v112 != 0 {
				v1204 = v112
			} else {
				v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
				if v116 != int32(3) {
					v1204 = int32(0)
				} else {
					v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
					if base.Ui32(v119) < base.Ui32(int32(3)) {
						v1204 = int32(0)
					} else {
						v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
						v124 = v122 + int32(556)
						v126 = l1 + int32(36)
						v129 = m.G0
						v131 = v129 - int32(112)
						m.G0 = v131
						v133 = int32(-173)
						if v124 == int32(0) {
							v251 = v133
						} else {
							if v126 == int32(0) {
								v251 = v133
							} else {
								v138 = base.AtomicFence(m)
								base.MemoryCopy(m, v131, v124, int32(112))
								v141 = F_Sha256Final(m, v131)
								mBase = m.M
								if v141 == int32(0) {
									v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
									v145 = int32(16)
									v148 = int32(-16711936)
									v150 = int32(8)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = int32(base.Ui32((v144^base.I32_rotr(v144, v145))&v148)>>(uint(v150)%32)) ^ base.I32_rotr(v144, v150)
									v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 4, 4))) = int32(base.Ui32((v156^base.I32_rotr(v156, v145))&v148)>>(uint(v150)%32)) ^ base.I32_rotr(v156, v150)
									v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 8))) = v168
									v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 8, 4))) = int32(base.Ui32((v170^base.I32_rotr(v170, v145))&v148)>>(uint(v150)%32)) ^ base.I32_rotr(v170, v150)
									v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 12, 4))) = int32(base.Ui32((v182^base.I32_rotr(v182, v145))&v148)>>(uint(v150)%32)) ^ base.I32_rotr(v182, v150)
									v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 8, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 8))) = v194
									v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 16, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 16, 4))) = int32(base.Ui32((v196^base.I32_rotr(v196, v145))&v148)>>(uint(v150)%32)) ^ base.I32_rotr(v196, v150)
									v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 20, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 20, 4))) = int32(base.Ui32((v208^base.I32_rotr(v208, v145))&v148)>>(uint(v150)%32)) ^ base.I32_rotr(v208, v150)
									v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 24, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 24, 4))) = int32(base.Ui32((v220^base.I32_rotr(v220, v145))&v148)>>(uint(v150)%32)) ^ base.I32_rotr(v220, v150)
									v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 28, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 28, 4))) = int32(base.Ui32((v232^base.I32_rotr(v232, v145))&v148)>>(uint(v150)%32)) ^ base.I32_rotr(v232, v150)
									base.Simd_p_fx145(m, v131, v126)
								} else {
								}
								v249 = base.AtomicFence(m)
								v251 = v141
							}
						}
						m.G0 = v131 + int32(112)
						if v251 != 0 {
							v1204 = v251
						} else {
							v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
							v257 = v255 + int32(672)
							v259 = l1 + int32(68)
							v262 = m.G0
							v264 = v262 - int32(224)
							m.G0 = v264
							v266 = int32(-173)
							if v257 == int32(0) {
								v290 = v266
							} else {
								if v259 == int32(0) {
									v290 = v266
								} else {
									v271 = base.AtomicFence(m)
									base.MemoryCopy(m, v264, v257, int32(224))
									v274 = F_Sha512Final(m, v264)
									mBase = m.M
									if v274 == int32(0) {
										v277 = int32(32)
										v281 = int32(16)
										v285 = int32(0)
										base.Simd_p_fx38(m, v264, v259)
									} else {
									}
									v289 = base.AtomicFence(m)
									v290 = v274
								}
							}
							m.G0 = v264 + int32(224)
							if v290 != 0 {
								v1204 = v290
							} else {
								v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
								v296 = v294 + int32(896)
								v298 = l1 + int32(116)
								v301 = m.G0
								v303 = v301 - int32(224)
								m.G0 = v303
								v305 = int32(-173)
								if v296 == int32(0) {
									v333 = v305
								} else {
									if v298 == int32(0) {
										v333 = v305
									} else {
										v310 = base.AtomicFence(m)
										base.MemoryCopy(m, v303, v296, int32(224))
										v313 = F_Sha512Final(m, v303)
										mBase = m.M
										if v313 == int32(0) {
											v316 = int32(48)
											v320 = int32(32)
											v324 = int32(16)
											v328 = int32(0)
											base.Simd_p_fx23(m, v303, v298)
										} else {
										}
										v332 = base.AtomicFence(m)
										v333 = v313
									}
								}
								m.G0 = v303 + int32(224)
								if v333 == int32(0) {
									v1204 = int32(0)
								} else {
									v1204 = v333
								}
							}
						}
					}
				}
			}
		}
	} else {
		v339 = int32(0)
		base.MemoryFill(m, v7, v339, int32(96))
		v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
		v344 = v342 + int32(460)
		v346 = int32(-173)
		if v344 == v339 {
			v354 = v346
		} else {
			if v7 == int32(0) {
				v354 = v346
			} else {
				base.MemoryCopy(m, v7, v344, int32(96))
				v354 = int32(0)
			}
		}
		if v354 != 0 {
			v1204 = v354
		} else {
			v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v357 = v355 + int32(165)
			v358 = int32(48)
			v364 = m.G0
			v366 = v364 - int32(16)
			m.G0 = v366
			v368 = int32(-173)
			if v7 == int32(0) {
				v476 = v368
			} else {
				if v357 == int32(0) {
					v476 = v368
				} else {
					v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
					if base.Ui32(int32(63)) < base.Ui32(v376) {
						v476 = int32(-132)
					} else {
						v379 = int32(0)
						if v357|v358 == v379 {
							v476 = v379
						} else {
							v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
							v384 = v383 + v358
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v384
							if base.Ui32(v384) < base.Ui32(v383) {
								v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v387 + int32(1)
							} else {
							}
							v392 = v7 + int32(12)
							if v376 == int32(0) {
								v420 = v357
								v421 = v358
							} else {
								v398 = int32(64) - v376
								if base.Ui32(v398) <= base.Ui32(v358) {
									v400 = int32(-1)
								} else {
									v400 = int32(0)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 12, 4))) = v400
								v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 12, 4)))
								v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 12, 4)))
								v408 = v402&v398 | v358&(v404^int32(-1))
								if v408 != 0 {
									base.MemoryCopy(m, v392+v376, v357, v408)
								} else {
								}
								v411 = v408 + v376
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v411
								v413 = v358 - v408
								v414 = v357 + v408
								if v411 != int32(64) {
									v420 = v414
									v421 = v413
								} else {
									F_Transform_1(m, v7, v392)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
									v420 = v414
									v421 = v413
								}
							}
							if base.Ui32(int32(64)) <= base.Ui32(v421) {
								v427 = v420
								v428 = v421
								for {
									v434 = int32(48)
									v438 = int32(32)
									v442 = int32(16)
									v446 = int32(0)
									base.Simd_p_fx23(m, v427, v392)
									F_Transform_1(m, v7, v392)
									mBase = m.M
									v451 = int32(-64)
									v452 = v427 - v451
									v454 = v428 + v451
									if base.Ui32(int32(63)) < base.Ui32(v454) {
										v427 = v452
										v428 = v454
										continue
									} else {
										break
									}
									break
								}
								v458 = v452
								v459 = v454
							} else {
								v458 = v420
								v459 = v421
							}
							if v459 == int32(0) {
								v476 = v379
							} else {
								if v459 != 0 {
									base.MemoryCopy(m, v392, v458, v459)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v459
								v476 = v379
							}
						}
					}
				}
			}
			m.G0 = v366 + int32(16)
			if v476 != 0 {
				v1204 = v476
			} else {
				v480 = int32(15919312)
				v481 = int32(48)
				v487 = m.G0
				v489 = v487 - int32(16)
				m.G0 = v489
				if v7 == int32(0) {
					v599 = int32(-173)
				} else {
					v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
					if base.Ui32(int32(63)) < base.Ui32(v499) {
						v599 = int32(-132)
					} else {
						v502 = int32(0)
						v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
						v507 = v506 + v481
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v507
						if base.Ui32(v507) < base.Ui32(v506) {
							v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v510 + int32(1)
						} else {
						}
						v515 = v7 + int32(12)
						if v499 == int32(0) {
							v543 = v480
							v544 = v481
						} else {
							v521 = int32(64) - v499
							if base.Ui32(v521) <= base.Ui32(v481) {
								v523 = int32(-1)
							} else {
								v523 = int32(0)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 12, 4))) = v523
							v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 12, 4)))
							v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 12, 4)))
							v531 = v525&v521 | v481&(v527^int32(-1))
							if v531 != 0 {
								base.MemoryCopy(m, v515+v499, v480, v531)
							} else {
							}
							v534 = v531 + v499
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v534
							v536 = v481 - v531
							v537 = v480 + v531
							if v534 != int32(64) {
								v543 = v537
								v544 = v536
							} else {
								F_Transform_1(m, v7, v515)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
								v543 = v537
								v544 = v536
							}
						}
						if base.Ui32(int32(64)) <= base.Ui32(v544) {
							v550 = v543
							v551 = v544
							for {
								v557 = int32(48)
								v561 = int32(32)
								v565 = int32(16)
								v569 = int32(0)
								base.Simd_p_fx23(m, v550, v515)
								F_Transform_1(m, v7, v515)
								mBase = m.M
								v574 = int32(-64)
								v575 = v550 - v574
								v577 = v551 + v574
								if base.Ui32(int32(63)) < base.Ui32(v577) {
									v550 = v575
									v551 = v577
									continue
								} else {
									break
								}
								break
							}
							v581 = v575
							v582 = v577
						} else {
							v581 = v543
							v582 = v544
						}
						if v582 == int32(0) {
							v599 = v502
						} else {
							if v582 != 0 {
								base.MemoryCopy(m, v515, v581, v582)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v582
							v599 = v502
						}
					}
				}
				m.G0 = v489 + int32(16)
				if v599 != 0 {
					v1204 = v599
				} else {
					v604 = v7 + int32(112)
					v609 = int32(-173)
					if v7 == int32(0) {
						v679 = v609
					} else {
						if v604 == int32(0) {
							v679 = v609
						} else {
							v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
							if base.Ui32(int32(63)) < base.Ui32(v615) {
								v679 = int32(-132)
							} else {
								v619 = v7 + int32(12)
								v621 = int32(128)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619+v615)), 0, 1))) = uint8(v621)
								v624 = v615 + int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v624
								if base.Ui32(int32(56)) <= base.Ui32(v615) {
									if v615 == int32(63) {
									} else {
										v631 = v615 ^ int32(63)
										if v631 == int32(0) {
										} else {
											base.MemoryFill(m, v624+v619, int32(0), v631)
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(64)
									F_Transform_1(m, v7, v619)
									mBase = m.M
									v641 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v641
									v644 = v641
								} else {
									v644 = v624
								}
								v648 = int32(56) - v644
								if v648 != 0 {
									base.MemoryFill(m, v644+v619, int32(0), v648)
								} else {
								}
								v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
								v653 = int32(3)
								v654 = v652 << (uint(v653) % 32)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 4))) = v654
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v654
								v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
								v662 = v657<<(uint(v653)%32) | int32(base.Ui32(v652)>>(uint(int32(29))%32))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v662
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 72, 4))) = v662
								F_Transform_1(m, v7, v619)
								mBase = m.M
								v666 = int32(76)
								v668 = int32(0)
								base.Simd_p_fx24(m, v7, v604)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v668
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8))) = int64(0)
								v674, v674__h = 0xefcdab8967452301, 0x1032547698badcfe
								base.Simd_p_v128_store(m, v7, v666, v674, v674__h)
								v679 = int32(0)
							}
						}
					}
					if v679 != 0 {
						v1204 = v679
					} else {
						v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
						v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
						if v7 == int32(0) {
							v695 = int32(-173)
						} else {
							v686, v686__h = 0xefcdab8967452301, 0x1032547698badcfe
							base.Simd_p_v128_store(m, v7, int32(76), v686, v686__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 92, 4))) = v681
							v690 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v690
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8))) = int64(0)
							v695 = v690
						}
						if v695 != 0 {
							v1204 = v695
						} else {
							v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							v698 = v696 + int32(165)
							v699 = int32(48)
							v705 = m.G0
							v707 = v705 - int32(16)
							m.G0 = v707
							v709 = int32(-173)
							if v7 == int32(0) {
								v817 = v709
							} else {
								if v698 == int32(0) {
									v817 = v709
								} else {
									v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
									if base.Ui32(int32(63)) < base.Ui32(v717) {
										v817 = int32(-132)
									} else {
										v720 = int32(0)
										if v698|v699 == v720 {
											v817 = v720
										} else {
											v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
											v725 = v724 + v699
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v725
											if base.Ui32(v725) < base.Ui32(v724) {
												v728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v728 + int32(1)
											} else {
											}
											v733 = v7 + int32(12)
											if v717 == int32(0) {
												v761 = v698
												v762 = v699
											} else {
												v739 = int32(64) - v717
												if base.Ui32(v739) <= base.Ui32(v699) {
													v741 = int32(-1)
												} else {
													v741 = int32(0)
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 12, 4))) = v741
												v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 12, 4)))
												v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 12, 4)))
												v749 = v743&v739 | v699&(v745^int32(-1))
												if v749 != 0 {
													base.MemoryCopy(m, v733+v717, v698, v749)
												} else {
												}
												v752 = v749 + v717
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v752
												v754 = v699 - v749
												v755 = v698 + v749
												if v752 != int32(64) {
													v761 = v755
													v762 = v754
												} else {
													F_Transform_1(m, v7, v733)
													mBase = m.M
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
													v761 = v755
													v762 = v754
												}
											}
											if base.Ui32(int32(64)) <= base.Ui32(v762) {
												v768 = v761
												v769 = v762
												for {
													v775 = int32(48)
													v779 = int32(32)
													v783 = int32(16)
													v787 = int32(0)
													base.Simd_p_fx23(m, v768, v733)
													F_Transform_1(m, v7, v733)
													mBase = m.M
													v792 = int32(-64)
													v793 = v768 - v792
													v795 = v769 + v792
													if base.Ui32(int32(63)) < base.Ui32(v795) {
														v768 = v793
														v769 = v795
														continue
													} else {
														break
													}
													break
												}
												v799 = v793
												v800 = v795
											} else {
												v799 = v761
												v800 = v762
											}
											if v800 == int32(0) {
												v817 = v720
											} else {
												if v800 != 0 {
													base.MemoryCopy(m, v733, v799, v800)
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v800
												v817 = v720
											}
										}
									}
								}
							}
							m.G0 = v707 + int32(16)
							if v817 != 0 {
								v1204 = v817
							} else {
								v821 = int32(15919360)
								v822 = int32(48)
								v828 = m.G0
								v830 = v828 - int32(16)
								m.G0 = v830
								if v7 == int32(0) {
									v940 = int32(-173)
								} else {
									v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
									if base.Ui32(int32(63)) < base.Ui32(v840) {
										v940 = int32(-132)
									} else {
										v843 = int32(0)
										v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
										v848 = v847 + v822
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v848
										if base.Ui32(v848) < base.Ui32(v847) {
											v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v851 + int32(1)
										} else {
										}
										v856 = v7 + int32(12)
										if v840 == int32(0) {
											v884 = v821
											v885 = v822
										} else {
											v862 = int32(64) - v840
											if base.Ui32(v862) <= base.Ui32(v822) {
												v864 = int32(-1)
											} else {
												v864 = int32(0)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 12, 4))) = v864
											v866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 12, 4)))
											v868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 12, 4)))
											v872 = v866&v862 | v822&(v868^int32(-1))
											if v872 != 0 {
												base.MemoryCopy(m, v856+v840, v821, v872)
											} else {
											}
											v875 = v872 + v840
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v875
											v877 = v822 - v872
											v878 = v821 + v872
											if v875 != int32(64) {
												v884 = v878
												v885 = v877
											} else {
												F_Transform_1(m, v7, v856)
												mBase = m.M
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
												v884 = v878
												v885 = v877
											}
										}
										if base.Ui32(int32(64)) <= base.Ui32(v885) {
											v891 = v884
											v892 = v885
											for {
												v898 = int32(48)
												v902 = int32(32)
												v906 = int32(16)
												v910 = int32(0)
												base.Simd_p_fx23(m, v891, v856)
												F_Transform_1(m, v7, v856)
												mBase = m.M
												v915 = int32(-64)
												v916 = v891 - v915
												v918 = v892 + v915
												if base.Ui32(int32(63)) < base.Ui32(v918) {
													v891 = v916
													v892 = v918
													continue
												} else {
													break
												}
												break
											}
											v922 = v916
											v923 = v918
										} else {
											v922 = v884
											v923 = v885
										}
										if v923 == int32(0) {
											v940 = v843
										} else {
											if v923 != 0 {
												base.MemoryCopy(m, v856, v922, v923)
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v923
											v940 = v843
										}
									}
								}
								m.G0 = v830 + int32(16)
								if v940 != 0 {
									v1204 = v940
								} else {
									v945 = v7 + int32(112)
									v946 = int32(16)
									v952 = m.G0
									v954 = v952 - v946
									m.G0 = v954
									v956 = int32(-173)
									if v7 == int32(0) {
										v1064 = v956
									} else {
										if v945 == int32(0) {
											v1064 = v956
										} else {
											v964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
											if base.Ui32(int32(63)) < base.Ui32(v964) {
												v1064 = int32(-132)
											} else {
												v967 = int32(0)
												if v945|v946 == v967 {
													v1064 = v967
												} else {
													v971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
													v972 = v971 + v946
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v972
													if base.Ui32(v972) < base.Ui32(v971) {
														v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v975 + int32(1)
													} else {
													}
													v980 = v7 + int32(12)
													if v964 == int32(0) {
														v1008 = v945
														v1009 = v946
													} else {
														v986 = int32(64) - v964
														if base.Ui32(v986) <= base.Ui32(v946) {
															v988 = int32(-1)
														} else {
															v988 = int32(0)
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954)), 12, 4))) = v988
														v990 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954)), 12, 4)))
														v992 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954)), 12, 4)))
														v996 = v990&v986 | v946&(v992^int32(-1))
														if v996 != 0 {
															base.MemoryCopy(m, v980+v964, v945, v996)
														} else {
														}
														v999 = v996 + v964
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v999
														v1001 = v946 - v996
														v1002 = v945 + v996
														if v999 != int32(64) {
															v1008 = v1002
															v1009 = v1001
														} else {
															F_Transform_1(m, v7, v980)
															mBase = m.M
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
															v1008 = v1002
															v1009 = v1001
														}
													}
													if base.Ui32(int32(64)) <= base.Ui32(v1009) {
														v1015 = v1008
														v1016 = v1009
														for {
															v1022 = int32(48)
															v1026 = int32(32)
															v1030 = int32(16)
															v1034 = int32(0)
															base.Simd_p_fx23(m, v1015, v980)
															F_Transform_1(m, v7, v980)
															mBase = m.M
															v1039 = int32(-64)
															v1040 = v1015 - v1039
															v1042 = v1016 + v1039
															if base.Ui32(int32(63)) < base.Ui32(v1042) {
																v1015 = v1040
																v1016 = v1042
																continue
															} else {
																break
															}
															break
														}
														v1046 = v1040
														v1047 = v1042
													} else {
														v1046 = v1008
														v1047 = v1009
													}
													if v1047 == int32(0) {
														v1064 = v967
													} else {
														if v1047 != 0 {
															base.MemoryCopy(m, v980, v1046, v1047)
														} else {
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v1047
														v1064 = v967
													}
												}
											}
										}
									}
									m.G0 = v954 + int32(16)
									if v1064 != 0 {
										v1204 = v1064
									} else {
										v1072 = int32(-173)
										if v7 == int32(0) {
											v1142 = v1072
										} else {
											if l1 == int32(0) {
												v1142 = v1072
											} else {
												v1078 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
												if base.Ui32(int32(63)) < base.Ui32(v1078) {
													v1142 = int32(-132)
												} else {
													v1082 = v7 + int32(12)
													v1084 = int32(128)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1082+v1078)), 0, 1))) = uint8(v1084)
													v1087 = v1078 + int32(1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v1087
													if base.Ui32(int32(56)) <= base.Ui32(v1078) {
														if v1078 == int32(63) {
														} else {
															v1094 = v1078 ^ int32(63)
															if v1094 == int32(0) {
															} else {
																base.MemoryFill(m, v1087+v1082, int32(0), v1094)
															}
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(64)
														F_Transform_1(m, v7, v1082)
														mBase = m.M
														v1104 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v1104
														v1107 = v1104
													} else {
														v1107 = v1087
													}
													v1111 = int32(56) - v1107
													if v1111 != 0 {
														base.MemoryFill(m, v1107+v1082, int32(0), v1111)
													} else {
													}
													v1115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
													v1116 = int32(3)
													v1117 = v1115 << (uint(v1116) % 32)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 4))) = v1117
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v1117
													v1120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
													v1125 = v1120<<(uint(v1116)%32) | int32(base.Ui32(v1115)>>(uint(int32(29))%32))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v1125
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 72, 4))) = v1125
													F_Transform_1(m, v7, v1082)
													mBase = m.M
													v1129 = int32(76)
													v1131 = int32(0)
													base.Simd_p_fx24(m, v7, l1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v1131
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8))) = int64(0)
													v1137, v1137__h = 0xefcdab8967452301, 0x1032547698badcfe
													base.Simd_p_v128_store(m, v7, v1129, v1137, v1137__h)
													v1142 = int32(0)
												}
											}
										}
										if v1142 != 0 {
											v1204 = v1142
										} else {
											v1144 = int32(0)
											base.MemoryFill(m, v7, v1144, int32(100))
											v1147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
											v1149 = v1147 + int32(360)
											v1151 = int32(-173)
											if v1149 == v1144 {
												v1159 = v1151
											} else {
												if v7 == int32(0) {
													v1159 = v1151
												} else {
													base.MemoryCopy(m, v7, v1149, int32(100))
													v1159 = int32(0)
												}
											}
											if v1159 != 0 {
												v1204 = v1159
											} else {
												v1160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
												v1164 = F_wc_ShaUpdate(m, v7, v1160+int32(165), int32(48))
												mBase = m.M
												if v1164 != 0 {
													v1204 = v1164
												} else {
													v1167 = F_wc_ShaUpdate(m, v7, int32(15919312), int32(40))
													mBase = m.M
													if v1167 != 0 {
														v1204 = v1167
													} else {
														v1170 = F_wc_ShaFinal(m, v7, v7+int32(112))
														mBase = m.M
														if v1170 != 0 {
															v1204 = v1170
														} else {
															v1171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
															v1172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
															if v7 == int32(0) {
																v1186 = int32(-173)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 92, 4))) = int32(-1009589776)
																v1178, v1178__h = 0xefcdab8967452301, 0x1032547698badcfe
																v1179 = int32(76)
																base.Simd_p_v128_store(m, v7, v1179, v1178, v1178__h)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 96, 4))) = v1171
																v1182 = int32(0)
																base.MemoryFill(m, v7, v1182, v1179)
																v1186 = v1182
															}
															if v1186 != 0 {
																v1204 = v1186
															} else {
																v1187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
																v1191 = F_wc_ShaUpdate(m, v7, v1187+int32(165), int32(48))
																mBase = m.M
																if v1191 != 0 {
																	v1204 = v1191
																} else {
																	v1194 = F_wc_ShaUpdate(m, v7, int32(15919360), int32(40))
																	mBase = m.M
																	if v1194 != 0 {
																		v1204 = v1194
																	} else {
																		v1198 = F_wc_ShaUpdate(m, v7, v7+int32(112), int32(20))
																		mBase = m.M
																		if v1198 != 0 {
																			v1204 = v1198
																		} else {
																			v1201 = F_wc_ShaFinal(m, v7, l1+int32(16))
																			mBase = m.M
																			if v1201 != 0 {
																				v1204 = v1201
																			} else {
																				v1204 = int32(0)
																			}
																		}
																	}
																}
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	m.G0 = v7 + int32(144)
	return v1204
}
func F_DecodeCertInternal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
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
	var v268 int32
	_ = v268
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
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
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
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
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
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v341 int32
	_ = v341
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v360 int32
	_ = v360
	var v365 int32
	_ = v365
	var v375 int32
	_ = v375
	var v386 int32
	_ = v386
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v476 int64
	_ = v476
	var v477 int64
	_ = v477
	var v480 int64
	_ = v480
	var v481 int64
	_ = v481
	var v486 int32
	_ = v486
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v513 int32
	_ = v513
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v557 int32
	_ = v557
	var v573 int32
	_ = v573
	var v577 int32
	_ = v577
	var v583 int32
	_ = v583
	var v587 int32
	_ = v587
	var v593 int32
	_ = v593
	var v601 int32
	_ = v601
	var v617 int32
	_ = v617
	var v622 int32
	_ = v622
	var v627 int32
	_ = v627
	var v637 int32
	_ = v637
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v644 int32
	_ = v644
	var v648 int32
	_ = v648
	var v671 int32
	_ = v671
	var v679 int32
	_ = v679
	var v685 int32
	_ = v685
	var v697 int32
	_ = v697
	var v705 int32
	_ = v705
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v737 int32
	_ = v737
	var v746 int32
	_ = v746
	var v750, v750__h uint64
	_, _ = v750, v750__h
	var v751 int32
	_ = v751
	var v760 int32
	_ = v760
	var v762 int32
	_ = v762
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v770 int32
	_ = v770
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v776 int32
	_ = v776
	var v789 int32
	_ = v789
	var v801 int32
	_ = v801
	var v804 int32
	_ = v804
	var v806 int32
	_ = v806
	var v809 int32
	_ = v809
	var v813 int32
	_ = v813
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v821 int32
	_ = v821
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v840 int32
	_ = v840
	var v842 int32
	_ = v842
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v852 int32
	_ = v852
	var v855 int32
	_ = v855
	var v860 int32
	_ = v860
	var v870 int32
	_ = v870
	var v874 int32
	_ = v874
	var v880 int32
	_ = v880
	var v884 int32
	_ = v884
	var v891 int32
	_ = v891
	var v893 int32
	_ = v893
	var v901 int32
	_ = v901
	var v905 int32
	_ = v905
	var v911 int32
	_ = v911
	var v914 int32
	_ = v914
	var v917 int32
	_ = v917
	var v918 int32
	_ = v918
	var v921 int32
	_ = v921
	var v926 int32
	_ = v926
	var v939 int32
	_ = v939
	var v941 int32
	_ = v941
	var v944 int32
	_ = v944
	var v955 int32
	_ = v955
	var v957 int32
	_ = v957
	var v979 int32
	_ = v979
	var v983 int32
	_ = v983
	var v984 int32
	_ = v984
	var v985 int32
	_ = v985
	var v986 int32
	_ = v986
	var v988 int32
	_ = v988
	var v990 int32
	_ = v990
	var v992 int32
	_ = v992
	var v996 int32
	_ = v996
	var v998 int32
	_ = v998
	var v1011 int32
	_ = v1011
	var v1014 int32
	_ = v1014
	var v1019 int32
	_ = v1019
	var v1030 int32
	_ = v1030
	var v1033 int32
	_ = v1033
	var v1034 int32
	_ = v1034
	var v1037 int32
	_ = v1037
	var v1057 int32
	_ = v1057
	var v1058 int32
	_ = v1058
	var v1061 int32
	_ = v1061
	var v1062 int32
	_ = v1062
	var v1064 int32
	_ = v1064
	var v1075 int32
	_ = v1075
	var v1078 int32
	_ = v1078
	var v1081 int32
	_ = v1081
	var v1084 int32
	_ = v1084
	var v1085 int32
	_ = v1085
	var v1086 int32
	_ = v1086
	var v1087 int32
	_ = v1087
	var v1088 int32
	_ = v1088
	var v1091 int32
	_ = v1091
	var v1092 int32
	_ = v1092
	var v1094 int32
	_ = v1094
	var v1105 int32
	_ = v1105
	var v1109 int32
	_ = v1109
	var v1116 int32
	_ = v1116
	var v1121 int32
	_ = v1121
	var v1122 int32
	_ = v1122
	var v1123 int32
	_ = v1123
	var v1125 int32
	_ = v1125
	var v1127 int32
	_ = v1127
	var v1129 int32
	_ = v1129
	var v1133 int32
	_ = v1133
	var v1135 int32
	_ = v1135
	var v1148 int32
	_ = v1148
	var v1151 int32
	_ = v1151
	var v1156 int32
	_ = v1156
	var v1167 int32
	_ = v1167
	var v1170 int32
	_ = v1170
	var v1171 int32
	_ = v1171
	var v1174 int32
	_ = v1174
	var v1194 int32
	_ = v1194
	var v1195 int32
	_ = v1195
	var v1198 int32
	_ = v1198
	var v1199 int32
	_ = v1199
	var v1201 int32
	_ = v1201
	var v1212 int32
	_ = v1212
	var v1215 int32
	_ = v1215
	var v1218 int32
	_ = v1218
	var v1221 int32
	_ = v1221
	var v1222 int32
	_ = v1222
	var v1223 int32
	_ = v1223
	var v1224 int32
	_ = v1224
	var v1225 int32
	_ = v1225
	var v1228 int32
	_ = v1228
	var v1229 int32
	_ = v1229
	var v1231 int32
	_ = v1231
	var v1242 int32
	_ = v1242
	var v1246 int32
	_ = v1246
	var v1253 int32
	_ = v1253
	var v1258 int32
	_ = v1258
	var v1259 int32
	_ = v1259
	var v1261 int32
	_ = v1261
	var v1264 int32
	_ = v1264
	var v1266 int32
	_ = v1266
	var v1267 int32
	_ = v1267
	var v1275, v1275__h uint64
	_, _ = v1275, v1275__h
	var v1280 int32
	_ = v1280
	var v1289 int32
	_ = v1289
	var v1290 int64
	_ = v1290
	var v1293 int32
	_ = v1293
	var v1297 int32
	_ = v1297
	var v1306 int32
	_ = v1306
	var v1308 int32
	_ = v1308
	var v1309 int32
	_ = v1309
	var v1310 int32
	_ = v1310
	var v1314 int32
	_ = v1314
	var v1316 int32
	_ = v1316
	var v1317 int32
	_ = v1317
	var v1321 int32
	_ = v1321
	var v1326 int32
	_ = v1326
	var v1346 int32
	_ = v1346
	var v1364 int32
	_ = v1364
	var v1368 int32
	_ = v1368
	var v1369 int32
	_ = v1369
	var v1374, v1374__h uint64
	_, _ = v1374, v1374__h
	var v1379 int32
	_ = v1379
	var v1388 int32
	_ = v1388
	var v1389 int32
	_ = v1389
	var v1393 int32
	_ = v1393
	var v1415 int32
	_ = v1415
	var v1418 int32
	_ = v1418
	var v1422 int32
	_ = v1422
	var v1436 int32
	_ = v1436
	var v1437 int32
	_ = v1437
	var v1439 int32
	_ = v1439
	var v1440 int32
	_ = v1440
	var v1441 int32
	_ = v1441
	var v1444 int32
	_ = v1444
	var v1445 int32
	_ = v1445
	var v1446 int32
	_ = v1446
	var v1448 int32
	_ = v1448
	var v1449 int32
	_ = v1449
	var v1450 int32
	_ = v1450
	var v1452 int32
	_ = v1452
	var v1453 int32
	_ = v1453
	var v1455 int32
	_ = v1455
	var v1460 int32
	_ = v1460
	var v1468 int32
	_ = v1468
	var v1488 int32
	_ = v1488
	var v1489 int32
	_ = v1489
	var v1492 int32
	_ = v1492
	var v1493 int32
	_ = v1493
	var v1500 int32
	_ = v1500
	var v1503 int32
	_ = v1503
	var v1527 int32
	_ = v1527
	var v1547 int32
	_ = v1547
	var v1548 int32
	_ = v1548
	v7 = int32(0)
	v19, v19__h = 0x0, 0x0
	v24 = m.G0
	v26 = v24 - int32(1120)
	m.G0 = v26
	v29 = v26 + int32(16)
	base.MemoryFill(m, v29, v7, int32(896))
	v33 = int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v33
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 15, 1))) = uint8(v7)
	v37 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 124, 1))) = uint8(v37)
	v39 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 152, 1))) = uint8(v39)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 816, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 536, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 200, 4))) = v37
	v48 = l0 + int32(860)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 136, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 108, 4))) = v26 + int32(15)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 140, 4))) = v26 + int32(4)
	v56 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 592, 4))) = v56
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 844, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 852, 4)))
	v67 = F_GetASN_Items(m, int32(15940576), v29, v33, v37, v63, l0+int32(848), v66)
	mBase = m.M
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 15, 1))))
	if base.Ui32(v56) < base.Ui32(v69) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if l4|v282 != 0 {
		v386 = v282
		goto L92
	} else {
		goto L93
	}
L2:
	;
	v72 = int32(-140)
	goto L4
L3:
	;
	v72 = v67
	goto L4
L4:
	;
	if v67 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v73 = v67
	goto L7
L6:
	;
	v73 = v72
	goto L7
L7:
	;
	if v73 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v74 = int32(0)
	v281 = v74
	v282 = v73
	v283 = v74
	v286 = v7
	v287 = v7
	v288 = base.B2i32(l4 != v74)
	v289 = v7
	v290 = v7
	v291 = v7
	goto L1
L9:
	;
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v69
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4))) = v79
	if v79 == int32(1) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))))
	if v85 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v87 = v7
	goto L13
L13:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 464, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 204, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v89
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 540, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v91
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v93
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 349, 1))))
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 377, 1))))
	if v96 != 0 {
		goto L18
	} else {
		goto L19
	}
L14:
	;
	v86 = int32(0)
	goto L16
L15:
	;
	v86 = int32(-140)
	goto L16
L16:
	;
	v87 = v86
	goto L13
L17:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 844, 4)))
	v148 = v96 & int32(255)
	if v148 != 0 {
		goto L34
	} else {
		goto L35
	}
L18:
	;
	v98 = v96
	goto L20
L19:
	;
	v98 = v97
	goto L20
L20:
	;
	if base.Ui32(int32(1)) < base.Ui32((v98-int32(23))&int32(255)) {
		v141 = int32(1)
		goto L17
	} else {
		goto L21
	}
L21:
	;
	if v96 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v110 = int32(312)
	goto L24
L23:
	;
	v110 = int32(340)
	goto L24
L24:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(16)+v110)), 0, 4)))
	if base.Ui32(v112-int32(33)) < base.Ui32(int32(-21)) {
		v141 = int32(1)
		goto L17
	} else {
		goto L25
	}
L25:
	;
	if v96 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v121 = int32(316)
	goto L28
L27:
	;
	v121 = int32(344)
	goto L28
L28:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(16)+v121)), 0, 4)))
	if v96 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v132 = int32(320)
	goto L31
L30:
	;
	v132 = int32(348)
	goto L31
L31:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(16)+v132)), 0, 4)))
	v135 = F_wc_ValidateDateWithTime(m, v123, v98&int32(255), int32(0), int64(0), v134)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	return int32(0)
L33:
	;
	v141 = base.B2i32(v135 == int32(0))
	goto L17
L34:
	;
	v149 = int32(308)
	goto L36
L35:
	;
	v149 = int32(336)
	goto L36
L36:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(16)+v149)), 0, 4)))
	v152 = v142 + v151
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048, 4))) = v152
	if v148 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v158 = int32(316)
	goto L39
L38:
	;
	v158 = int32(344)
	goto L39
L39:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(16)+v158)), 0, 4)))
	if v148 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v165 = int32(312)
	goto L42
L41:
	;
	v165 = int32(340)
	goto L42
L42:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(16)+v165)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4))) = v160 + (v167 - v152)
	v171 = int32(0)
	if v141 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v174 = int32(-150)
	goto L45
L44:
	;
	v174 = v171
	goto L45
L45:
	;
	if l1 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v176 = v174
	goto L48
L47:
	;
	v176 = int32(0)
	goto L48
L48:
	;
	v179 = base.B2i32(l1 != int32(5))
	if l1 != int32(5) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v180 = v176
	goto L51
L50:
	;
	v180 = int32(0)
	goto L51
L51:
	;
	v182 = base.B2i32(l1 != int32(0))
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 405, 1))))
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 433, 1))))
	if v183 != 0 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	if v79 != 0 {
		goto L68
	} else {
		goto L69
	}
L53:
	;
	v185 = v183
	goto L55
L54:
	;
	v185 = v184
	goto L55
L55:
	;
	if base.Ui32(int32(1)) < base.Ui32((v185-int32(23))&int32(255)) {
		v229 = v142
		v230 = v182
		goto L52
	} else {
		goto L56
	}
L56:
	;
	if v183 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v196 = int32(368)
	goto L59
L58:
	;
	v196 = int32(396)
	goto L59
L59:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(16)+v196)), 0, 4)))
	if base.Ui32(v198-int32(33)) < base.Ui32(int32(-21)) {
		v229 = v142
		v230 = v182
		goto L52
	} else {
		goto L60
	}
L60:
	;
	if v183 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v207 = int32(372)
	goto L63
L62:
	;
	v207 = int32(400)
	goto L63
L63:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(16)+v207)), 0, 4)))
	if v183 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v218 = int32(376)
	goto L66
L65:
	;
	v218 = int32(404)
	goto L66
L66:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(16)+v218)), 0, 4)))
	v221 = F_wc_ValidateDateWithTime(m, v209, v185&int32(255), int32(1), int64(0), v220)
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L32
	} else {
		goto L67
	}
L67:
	;
	v223 = int32(0)
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 844, 4)))
	v229 = v228
	v230 = base.B2i32(v221 == v223) & base.B2i32(l1 != v223)
	goto L52
L68:
	;
	v232 = v87
	goto L70
L69:
	;
	v232 = int32(-140)
	goto L70
L70:
	;
	v238 = v183 & int32(255)
	if v238 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v239 = int32(364)
	goto L73
L72:
	;
	v239 = int32(392)
	goto L73
L73:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(16)+v239)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1056, 4))) = v229 + v241
	if v238 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v248 = int32(372)
	goto L76
L75:
	;
	v248 = int32(400)
	goto L76
L76:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(16)+v248)), 0, 4)))
	if v238 != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v255 = int32(368)
	goto L79
L78:
	;
	v255 = int32(396)
	goto L79
L79:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(16)+v255)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1060, 4))) = v250 + (v257 - (v241 + v229))
	if v230 != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v263 = int32(-151)
	goto L82
L81:
	;
	v263 = v180
	goto L82
L82:
	;
	if l1 != int32(5) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v264 = v263
	goto L85
L84:
	;
	v264 = v180
	goto L85
L85:
	;
	v265 = int32(0)
	v266 = base.B2i32(l4 != v265)
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 464, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 436, 4)))
	v269 = v267 - v268
	v270 = v268 + v229
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 296, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 268, 4)))
	v273 = v271 - v272
	v274 = v272 + v229
	if l4 == v265 {
		v281 = v274
		v282 = v232
		v283 = v270
		v286 = v269
		v287 = v171
		v288 = v266
		v289 = v264
		v290 = v273
		v291 = v88
		goto L1
	} else {
		goto L86
	}
L86:
	;
	if v232 != 0 {
		v281 = v274
		v282 = v232
		v283 = v270
		v286 = v269
		v287 = v171
		v288 = v266
		v289 = v264
		v290 = v273
		v291 = v88
		goto L1
	} else {
		goto L87
	}
L87:
	;
	if l3 != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v264
	goto L90
L89:
	;
	goto L90
L90:
	;
	v279 = int32(1)
	v281 = v274
	v282 = int32(0)
	v283 = v270
	v286 = v269
	v287 = v279
	v288 = v279
	v289 = v264
	v290 = v273
	v291 = v88
	goto L1
L91:
	;
	if v405|v408 != 0 {
		v434 = v405
		goto L134
	} else {
		goto L135
	}
L92:
	;
	if v386|v287 != 0 {
		v405 = v386
		v406 = int32(0)
		v408 = v287
		goto L91
	} else {
		goto L128
	}
L93:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 772, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v293
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 892, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v295
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 896, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v297
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 820, 4)))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v299 != v300 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v405 = int32(-152)
	v406 = int32(0)
	v408 = v287
	goto L91
L95:
	;
	goto L96
L96:
	;
	if v299 <= int32(1280016918) {
		goto L99
	} else {
		goto L100
	}
L97:
	;
	v322 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 881, 1))))
	if v322 != 0 {
		goto L110
	} else {
		goto L111
	}
L98:
	;
	v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 881, 1))))
	v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 853, 1))))
	if v318|v319 != 0 {
		goto L107
	} else {
		goto L108
	}
L99:
	;
	if v299 == int32(826901015) {
		goto L98
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	if v299 == int32(1280016919) {
		goto L98
	} else {
		goto L104
	}
L102:
	;
	if v299 == int32(1246462487) {
		goto L98
	} else {
		goto L103
	}
L103:
	;
	goto L97
L104:
	;
	if v299 == int32(2140104148) {
		goto L98
	} else {
		goto L105
	}
L105:
	;
	if v299 != int32(1296794135) {
		goto L97
	} else {
		goto L106
	}
L106:
	;
	goto L98
L107:
	;
	v321 = int32(-140)
	goto L109
L108:
	;
	v321 = int32(0)
	goto L109
L109:
	;
	v386 = v321
	goto L92
L110:
	;
	v323 = int32(0)
	v324 = int32(-140)
	if v299 != int32(2025223208) {
		v405 = v324
		v406 = v323
		v408 = v287
		goto L91
	} else {
		goto L113
	}
L111:
	;
	goto L112
L112:
	;
	v386 = int32(0)
	goto L92
L113:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 248, 4)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 244, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 844, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 240, 4)))
	v331 = v329 + v330
	v333 = v327 + (v328 - v331)
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 864, 4)))
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 860, 4)))
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 856, 4)))
	v337 = v336 + v329
	if v333 != v334+(v335-v337) {
		v405 = v324
		v406 = v323
		v408 = v287
		goto L91
	} else {
		goto L114
	}
L114:
	;
	v341 = int32(0)
	if v333 == v341 {
		v365 = v341
		goto L116
	} else {
		goto L117
	}
L115:
	;
	if v365 != 0 {
		v405 = v324
		v406 = v323
		v408 = v287
		goto L91
	} else {
		goto L124
	}
L116:
	;
	goto L115
L117:
	;
	v346 = v331
	v347 = v337
	v348 = v333
	goto L118
L118:
	;
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 1))))
	v353 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 1))))
	if v352 == v353 {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	v365 = v352 - v353
	goto L116
L120:
	;
	v355 = int32(1)
	v360 = v348 - v355
	if v360 != 0 {
		v346 = v346 + v355
		v347 = v347 + v355
		v348 = v360
		goto L118
	} else {
		goto L123
	}
L121:
	;
	goto L122
L122:
	;
	goto L119
L123:
	;
	v365 = v341
	goto L116
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v336
	if base.Ui32(v335) < base.Ui32(int32(128)) {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v375 = v335 + int32(2)
	goto L127
L126:
	;
	v375 = v335 + v334 - v337
	goto L127
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v375
	goto L112
L128:
	;
	v396 = int32(0)
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 660, 4)))
	if l5 == v396 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v405 = v396
	v406 = v397
	v408 = int32(0)
	goto L91
L130:
	;
	goto L131
L131:
	;
	v401 = int32(1)
	if l3 == int32(0) {
		v405 = v396
		v406 = v397
		v408 = v401
		goto L91
	} else {
		goto L132
	}
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v289
	v405 = v396
	v406 = v397
	v408 = v401
	goto L91
L133:
	;
	if l4|v491 != 0 {
		v1346 = v491
		goto L156
	} else {
		goto L157
	}
L134:
	;
	if v434 != 0 {
		v448 = v434
		goto L141
	} else {
		goto L142
	}
L135:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 752, 4)))
	if v415 == int32(0) {
		v434 = v405
		goto L134
	} else {
		goto L136
	}
L136:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v419 < int32(2) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v422 = int32(-141)
	goto L139
L138:
	;
	v422 = v405
	goto L139
L139:
	;
	if v422 != 0 {
		v491 = v422
		goto L133
	} else {
		goto L140
	}
L140:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 716, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 904, 4))) = v423
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 844, 4)))
	v426 = v423 + v425
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4))) = v426
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 724, 4)))
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 720, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 4))) = v428 + (v429 - v426)
	v434 = int32(0)
	goto L134
L141:
	;
	if v448 != 0 {
		v462 = v448
		goto L145
	} else {
		goto L146
	}
L142:
	;
	if v281 == int32(0) {
		v448 = v434
		goto L141
	} else {
		goto L143
	}
L143:
	;
	v437 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v437
	v446 = F_GetCertName(m, l0, l0+int32(117), l0+int32(84), v437, v281, v26+int32(8), v290)
	mBase = m.M
	v447 = m.ExcPending
	if v447 != 0 {
		goto L32
	} else {
		goto L144
	}
L144:
	;
	v448 = v446
	goto L141
L145:
	;
	if v462 != 0 {
		v491 = v462
		goto L133
	} else {
		goto L149
	}
L146:
	;
	if v283 == int32(0) {
		v462 = v448
		goto L145
	} else {
		goto L147
	}
L147:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = int32(0)
	v460 = F_GetCertName(m, l0, l0+int32(477), l0-int32(-64), int32(1), v283, v26+int32(8), v286)
	mBase = m.M
	v461 = m.ExcPending
	if v461 != 0 {
		goto L32
	} else {
		goto L148
	}
L148:
	;
	v462 = v460
	goto L145
L149:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(100))), 0, 4)))
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(80))), 0, 4)))
	v476 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 8)))
	v477 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
	v480 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 8)))
	v481 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
	if base.I64_extend_i32_u(v470^v473)|(v476^v477)|(v480^v481) == int64(0) {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	v486 = int32(131072)
	goto L152
L151:
	;
	v486 = int32(0)
	goto L152
L152:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4))) = v463&int32(-131073) | v486
	if v288 != 0 {
		goto L153
	} else {
		goto L154
	}
L153:
	;
	v490 = v291
	goto L155
L154:
	;
	v490 = int32(0)
	goto L155
L155:
	;
	v491 = v490
	goto L133
L156:
	;
	if l4|l5|v1346 != 0 {
		v1527 = v1346
		goto L340
	} else {
		goto L341
	}
L157:
	;
	v493 = int32(-140)
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 844, 4)))
	if v494 == int32(0) {
		v1346 = v493
		goto L156
	} else {
		goto L158
	}
L158:
	;
	v498 = v291 + int32(1)
	if base.Ui32(v406) < base.Ui32(v498) {
		v1346 = v493
		goto L156
	} else {
		goto L159
	}
L159:
	;
	v500 = v494 + v291
	v501 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 0, 1))))
	if v501 != int32(48) {
		v1346 = v493
		goto L156
	} else {
		goto L160
	}
L160:
	;
	v505 = v291 + int32(2)
	if base.Ui32(v406) < base.Ui32(v505) {
		v1346 = v493
		goto L156
	} else {
		goto L161
	}
L161:
	;
	v508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494+v498)), 0, 1))))
	v509 = base.I32_extend8_s(v508)
	if int32(0) <= v509 {
		goto L163
	} else {
		goto L164
	}
L162:
	;
	if v697+v705 != v406 {
		v1346 = v493
		goto L156
	} else {
		goto L190
	}
L163:
	;
	v697 = v508
	v705 = v505
	goto L162
L164:
	;
	goto L165
L165:
	;
	v513 = v508 & int32(127)
	if v509 != int32(-128) {
		goto L169
	} else {
		goto L170
	}
L166:
	;
	if v671 < int32(0) {
		v1346 = v493
		goto L156
	} else {
		goto L188
	}
L167:
	;
	v537 = int32(3)
	v538 = v508 & v537
	if base.Ui32(v537) <= base.Ui32(v513-int32(1)) {
		goto L178
	} else {
		goto L179
	}
L168:
	;
	v533 = v291 + int32(3)
	if base.Ui32(v406) < base.Ui32(v533) {
		v1346 = v493
		goto L156
	} else {
		goto L176
	}
L169:
	;
	if v513 == int32(1) {
		goto L168
	} else {
		goto L172
	}
L170:
	;
	v527 = int32(0)
	goto L171
L171:
	;
	v528 = v513 + v505
	if base.Ui32(v406) < base.Ui32(v528) {
		v1346 = v493
		goto L156
	} else {
		goto L174
	}
L172:
	;
	if base.Ui32(int32(4)) < base.Ui32(v513) {
		v1346 = v493
		goto L156
	} else {
		goto L173
	}
L173:
	;
	v527 = int32(1) << (uint(v513<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L171
L174:
	;
	if v513 != 0 {
		v535 = v527
		v536 = v528
		goto L167
	} else {
		goto L175
	}
L175:
	;
	v671 = int32(0)
	v679 = v505
	v685 = v527
	goto L166
L176:
	;
	v535 = int32(128)
	v536 = v533
	goto L167
L177:
	;
	v671 = v648
	v679 = v536
	v685 = v535
	goto L166
L178:
	;
	v545 = v508 & int32(124)
	v548 = v291 + v545 + int32(2)
	v557 = v545
	goto L181
L179:
	;
	v593 = int32(0)
	v601 = v505
	goto L180
L180:
	;
	v617 = v593
	v622 = v494 + v601
	v627 = v538
	goto L185
L181:
	;
	v573 = v557 - int32(4)
	if v573 != 0 {
		v557 = v573
		goto L181
	} else {
		goto L183
	}
L182:
	;
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494+v548-int32(4))), 0, 4)))
	v583 = int32(8)
	v587 = int32(base.Ui32((v577^base.I32_rotr(v577, int32(16)))&int32(-16711936))>>(uint(v583)%32)) ^ base.I32_rotr(v577, v583)
	if v538 == int32(0) {
		v648 = v587
		goto L177
	} else {
		goto L184
	}
L183:
	;
	goto L182
L184:
	;
	v593 = v587
	v601 = v548
	goto L180
L185:
	;
	v637 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 0, 1))))
	v640 = v637 | v617<<(uint(int32(8))%32)
	v641 = int32(1)
	v644 = v627 - v641
	if v644 != 0 {
		v617 = v640
		v622 = v622 + v641
		v627 = v644
		goto L185
	} else {
		goto L187
	}
L186:
	;
	v648 = v640
	goto L177
L187:
	;
	goto L186
L188:
	;
	if base.Ui32(v671) < base.Ui32(v685) {
		v1346 = v493
		goto L156
	} else {
		goto L189
	}
L189:
	;
	v697 = v671
	v705 = v679
	goto L162
L190:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 944, 4))) = v705
	v721 = v26 + int32(1008)
	v722 = int32(0)
	base.MemoryFill(m, v721, v722, int32(84))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1052, 4))) = int32(2)
	v734 = F_GetASN_Items(m, int32(15940256), v721, int32(3), v722, v494, v26+int32(944), v406)
	mBase = m.M
	if v734 != 0 {
		v1346 = v493
		goto L156
	} else {
		goto L191
	}
L191:
	;
	v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1056, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v735
	v737 = int32(-148)
	switch v735 - int32(2025223203) {
	case 0:
		goto L195
	case 1, 2, 3, 4:
		v1346 = v737
		goto L156
	case 5:
		goto L196
	default:
		goto L197
	}
L192:
	;
	v1346 = int32(-140)
	goto L156
L193:
	;
	v1326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 944, 4)))
	if v766 != 0 {
		goto L337
	} else {
		goto L338
	}
L194:
	;
	v1293 = v26 + int32(1008)
	base.MemoryFill(m, v1293, int32(0), int32(84))
	v1297 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1024, 4))) = v1297
	v1306 = F_GetASN_Items(m, int32(15940712), v1293, v1297, int32(1), v494, v26+int32(944), v406)
	mBase = m.M
	if v1306 != 0 {
		v1346 = v1306
		goto L156
	} else {
		goto L326
	}
L195:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1056, 8))) = int64(0)
	v1275, v1275__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v26, int32(1040), v1275, v1275__h)
	base.Simd_p_v128_store(m, v26, int32(1024), v19, v19__h)
	v1280 = int32(1008)
	base.Simd_p_v128_store(m, v26, v1280, v19, v19__h)
	v1289 = F_GetASN_Items(m, int32(15940704), v26+v1280, int32(2), int32(1), v494, v26+int32(944), v406)
	mBase = m.M
	if v1289 != 0 {
		v1346 = v1289
		goto L156
	} else {
		goto L325
	}
L196:
	;
	v770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 944, 4)))
	if v770 == v406 {
		goto L195
	} else {
		goto L204
	}
L197:
	;
	if v735 == int32(826901527) {
		goto L194
	} else {
		goto L198
	}
L198:
	;
	if v735 != int32(2140104148) {
		v1346 = v737
		goto L156
	} else {
		goto L199
	}
L199:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1044, 4))) = int32(2140104148)
	v746 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1032, 4))) = v746
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1024, 8))) = int64(0)
	v750, v750__h = 0x0, 0x0
	v751 = int32(1008)
	base.Simd_p_v128_store(m, v26, v751, v750, v750__h)
	v760 = F_GetASN_Items(m, int32(15937804), v26+v751, int32(1), v746, v494, v26+int32(944), v406)
	mBase = m.M
	if v760 != 0 {
		v1346 = v760
		goto L156
	} else {
		goto L200
	}
L200:
	;
	v762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1016, 4)))
	v765 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762-int32(1))), 0, 1))))
	if v765 != 0 {
		v1346 = int32(-146)
		goto L156
	} else {
		goto L201
	}
L201:
	;
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1020, 4)))
	v767 = F_wolfSSL_Malloc(m, v766)
	mBase = m.M
	v768 = m.ExcPending
	if v768 != 0 {
		goto L32
	} else {
		goto L202
	}
L202:
	;
	if v767 != 0 {
		goto L193
	} else {
		goto L203
	}
L203:
	;
	v1346 = int32(-125)
	goto L156
L204:
	;
	v772 = v494 + v770
	v773 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v772)), 0, 1))))
	if v773 != int32(48) {
		goto L195
	} else {
		goto L205
	}
L205:
	;
	v776 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 940, 4))) = v776
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 936, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 932, 4))) = v776
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 928, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 924, 4))) = int32(26)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 920, 4))) = int32(20)
	v789 = v26 + int32(944)
	v801 = int32(-140)
	if v494 == v776 {
		v979 = v801
		goto L207
	} else {
		goto L208
	}
L206:
	;
	if v979 < int32(0) {
		goto L192
	} else {
		goto L241
	}
L207:
	;
	goto L206
L208:
	;
	v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789)), 0, 4)))
	v806 = v804 + int32(1)
	if base.Ui32(v406) < base.Ui32(v806) {
		v979 = v801
		goto L207
	} else {
		goto L209
	}
L209:
	;
	v809 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494+v804)), 0, 1))))
	if v809 != int32(48) {
		v979 = v801
		goto L207
	} else {
		goto L210
	}
L210:
	;
	v813 = v804 + int32(2)
	if base.Ui32(v406) < base.Ui32(v813) {
		v979 = v801
		goto L207
	} else {
		goto L211
	}
L211:
	;
	v816 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494+v806)), 0, 1))))
	v817 = base.I32_extend8_s(v816)
	if int32(0) <= v817 {
		goto L213
	} else {
		goto L214
	}
L212:
	;
	if base.Ui32(v406) < base.Ui32(v955+v957) {
		v979 = v801
		goto L207
	} else {
		goto L240
	}
L213:
	;
	v955 = v816
	v957 = v813
	goto L212
L214:
	;
	goto L215
L215:
	;
	v821 = v816 & int32(127)
	if v817 != int32(-128) {
		goto L219
	} else {
		goto L220
	}
L216:
	;
	if v939 < int32(0) {
		v979 = v801
		goto L207
	} else {
		goto L238
	}
L217:
	;
	v844 = int32(3)
	v845 = v816 & v844
	if base.Ui32(v844) <= base.Ui32(v821-int32(1)) {
		goto L228
	} else {
		goto L229
	}
L218:
	;
	v840 = v804 + int32(3)
	if base.Ui32(v406) < base.Ui32(v840) {
		v979 = v801
		goto L207
	} else {
		goto L226
	}
L219:
	;
	if v821 == int32(1) {
		goto L218
	} else {
		goto L222
	}
L220:
	;
	v834 = v776
	goto L221
L221:
	;
	v835 = v813 + v821
	if base.Ui32(v406) < base.Ui32(v835) {
		v979 = v801
		goto L207
	} else {
		goto L224
	}
L222:
	;
	if base.Ui32(int32(4)) < base.Ui32(v821) {
		v979 = v801
		goto L207
	} else {
		goto L223
	}
L223:
	;
	v834 = int32(1) << (uint(v821<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L221
L224:
	;
	if v821 != 0 {
		v842 = v834
		v843 = v835
		goto L217
	} else {
		goto L225
	}
L225:
	;
	v939 = int32(0)
	v941 = v813
	v944 = v834
	goto L216
L226:
	;
	v842 = int32(128)
	v843 = v840
	goto L217
L227:
	;
	v939 = v926
	v941 = v843
	v944 = v842
	goto L216
L228:
	;
	v852 = v816 & int32(124)
	v855 = v804 + v852 + int32(2)
	v860 = v852
	goto L231
L229:
	;
	v891 = int32(0)
	v893 = v813
	goto L230
L230:
	;
	v901 = v494 + v893
	v905 = v891
	v911 = v845
	goto L235
L231:
	;
	v870 = v860 - int32(4)
	if v870 != 0 {
		v860 = v870
		goto L231
	} else {
		goto L233
	}
L232:
	;
	v874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494+v855-int32(4))), 0, 4)))
	v880 = int32(8)
	v884 = int32(base.Ui32((v874^base.I32_rotr(v874, int32(16)))&int32(-16711936))>>(uint(v880)%32)) ^ base.I32_rotr(v874, v880)
	if v845 == int32(0) {
		v926 = v884
		goto L227
	} else {
		goto L234
	}
L233:
	;
	goto L232
L234:
	;
	v891 = v884
	v893 = v855
	goto L230
L235:
	;
	v914 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v901)), 0, 1))))
	v917 = v914 | v905<<(uint(int32(8))%32)
	v918 = int32(1)
	v921 = v911 - v918
	if v921 != 0 {
		v901 = v901 + v918
		v905 = v917
		v911 = v921
		goto L235
	} else {
		goto L237
	}
L236:
	;
	v926 = v917
	goto L227
L237:
	;
	goto L236
L238:
	;
	if base.Ui32(v939) < base.Ui32(v944) {
		v979 = v801
		goto L207
	} else {
		goto L239
	}
L239:
	;
	v955 = v939
	v957 = v941
	goto L212
L240:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(1008))), 0, 4))) = v955
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789)), 0, 4))) = v957
	v979 = v955
	goto L207
L241:
	;
	v983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 944, 4)))
	v984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1008, 4)))
	v985 = v983 + v984
	v986 = v985 - v770
	v988 = v26 + int32(940)
	v990 = v26 + int32(936)
	v992 = v26 + int32(932)
	v996 = m.G0
	v998 = v996 - int32(448)
	m.G0 = v998
	if v772 == int32(0) {
		goto L244
	} else {
		goto L245
	}
L242:
	;
	if v1116 != 0 {
		goto L192
	} else {
		goto L278
	}
L243:
	;
	m.G0 = v998 + int32(448)
	goto L242
L244:
	;
	v1116 = int32(-173)
	goto L243
L245:
	;
	goto L246
L246:
	;
	if v986 == int32(0) {
		goto L248
	} else {
		goto L249
	}
L247:
	;
	v1116 = int32(0)
	goto L243
L248:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 0, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v990)), 0, 4))) = int32(26)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992)), 0, 4))) = int32(20)
	goto L247
L249:
	;
	goto L250
L250:
	;
	v1011 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v772)), 0, 1))))
	if v1011 != int32(48) {
		goto L251
	} else {
		goto L252
	}
L251:
	;
	v1014 = int32(-140)
	if v1011 != int32(5) {
		v1116 = v1014
		goto L243
	} else {
		goto L254
	}
L252:
	;
	goto L253
L253:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 0, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v990)), 0, 4))) = int32(26)
	v1030 = int32(20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 14, 2))) = uint16(v1030)
	v1033 = v998 + int32(16)
	v1034 = int32(0)
	base.MemoryFill(m, v1033, v1034, int32(420))
	v1037 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 376, 1))) = uint8(v1037)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 284, 4))) = v1034
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 228, 4))) = int32(21)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 116, 4))) = v1034
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 8, 4))) = v1034
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 360, 4))) = v998 + int32(14)
	v1057 = F_GetASN_Items(m, int32(15940272), v1033, int32(15), int32(1), v772, v998+int32(8), v986)
	mBase = m.M
	if v1057 != 0 {
		v1078 = v1057
		goto L257
	} else {
		goto L258
	}
L254:
	;
	if v986 == int32(1) {
		v1116 = v1014
		goto L243
	} else {
		goto L255
	}
L255:
	;
	v1019 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v772)), 1, 1))))
	if v1019 != 0 {
		v1116 = v1014
		goto L243
	} else {
		goto L256
	}
L256:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 0, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v990)), 0, 4))) = int32(26)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992)), 0, 4))) = int32(20)
	goto L247
L257:
	;
	v1081 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 232, 4)))
	if v1081 != int32(2025223210) {
		goto L264
	} else {
		goto L265
	}
L258:
	;
	v1058 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 125, 1))))
	if v1058 == int32(0) {
		v1078 = v1057
		goto L257
	} else {
		goto L259
	}
L259:
	;
	v1061 = int32(-140)
	v1062 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 120, 4)))
	v1064 = v1062 - int32(2092137208)
	if base.Ui32(int32(6)) < base.Ui32(v1064) {
		v1078 = v1061
		goto L257
	} else {
		goto L260
	}
L260:
	;
	if int32(base.Ui32(int32(75))>>(uint(v1064)%32))&int32(1) == int32(0) {
		v1078 = v1061
		goto L257
	} else {
		goto L261
	}
L261:
	;
	v1075 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064+int32(15940988))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 0, 4))) = v1075
	v1078 = int32(0)
	goto L257
L262:
	;
	v1109 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 14, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992)), 0, 4))) = v1109
	goto L247
L263:
	;
	if v1087 != 0 {
		v1116 = v1087
		goto L243
	} else {
		goto L277
	}
L264:
	;
	v1084 = int32(-140)
	goto L266
L265:
	;
	v1084 = v1078
	goto L266
L266:
	;
	v1085 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 237, 1))))
	if v1085 != 0 {
		goto L267
	} else {
		goto L268
	}
L267:
	;
	v1086 = v1084
	goto L269
L268:
	;
	v1086 = v1078
	goto L269
L269:
	;
	if v1078 != 0 {
		goto L270
	} else {
		goto L271
	}
L270:
	;
	v1087 = v1078
	goto L272
L271:
	;
	v1087 = v1086
	goto L272
L272:
	;
	if v1087 != 0 {
		goto L263
	} else {
		goto L273
	}
L273:
	;
	v1088 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 293, 1))))
	if v1088 == int32(0) {
		goto L263
	} else {
		goto L274
	}
L274:
	;
	v1091 = int32(-140)
	v1092 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 288, 4)))
	v1094 = v1092 - int32(2092137208)
	if base.Ui32(int32(6)) < base.Ui32(v1094) {
		v1116 = v1091
		goto L243
	} else {
		goto L275
	}
L275:
	;
	if int32(base.Ui32(int32(75))>>(uint(v1094)%32))&int32(1) == int32(0) {
		v1116 = v1091
		goto L243
	} else {
		goto L276
	}
L276:
	;
	v1105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1094+int32(15940996))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v990)), 0, 4))) = v1105
	goto L262
L277:
	;
	goto L262
L278:
	;
	v1121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v1122 = v494 + v1121
	v1123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v1125 = v26 + int32(928)
	v1127 = v26 + int32(924)
	v1129 = v26 + int32(920)
	v1133 = m.G0
	v1135 = v1133 - int32(448)
	m.G0 = v1135
	if v1122 == int32(0) {
		goto L281
	} else {
		goto L282
	}
L279:
	;
	if v1253 != 0 {
		goto L192
	} else {
		goto L315
	}
L280:
	;
	m.G0 = v1135 + int32(448)
	goto L279
L281:
	;
	v1253 = int32(-173)
	goto L280
L282:
	;
	goto L283
L283:
	;
	if v1123 == int32(0) {
		goto L285
	} else {
		goto L286
	}
L284:
	;
	v1253 = int32(0)
	goto L280
L285:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1125)), 0, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 0, 4))) = int32(26)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1129)), 0, 4))) = int32(20)
	goto L284
L286:
	;
	goto L287
L287:
	;
	v1148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1122)), 0, 1))))
	if v1148 != int32(48) {
		goto L288
	} else {
		goto L289
	}
L288:
	;
	v1151 = int32(-140)
	if v1148 != int32(5) {
		v1253 = v1151
		goto L280
	} else {
		goto L291
	}
L289:
	;
	goto L290
L290:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1125)), 0, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 0, 4))) = int32(26)
	v1167 = int32(20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135)), 14, 2))) = uint16(v1167)
	v1170 = v1135 + int32(16)
	v1171 = int32(0)
	base.MemoryFill(m, v1170, v1171, int32(420))
	v1174 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135)), 376, 1))) = uint8(v1174)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135)), 284, 4))) = v1171
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135)), 228, 4))) = int32(21)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135)), 116, 4))) = v1171
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135)), 8, 4))) = v1171
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135)), 360, 4))) = v1135 + int32(14)
	v1194 = F_GetASN_Items(m, int32(15940272), v1170, int32(15), int32(1), v1122, v1135+int32(8), v1123)
	mBase = m.M
	if v1194 != 0 {
		v1215 = v1194
		goto L294
	} else {
		goto L295
	}
L291:
	;
	if v1123 == int32(1) {
		v1253 = v1151
		goto L280
	} else {
		goto L292
	}
L292:
	;
	v1156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1122)), 1, 1))))
	if v1156 != 0 {
		v1253 = v1151
		goto L280
	} else {
		goto L293
	}
L293:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1125)), 0, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 0, 4))) = int32(26)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1129)), 0, 4))) = int32(20)
	goto L284
L294:
	;
	v1218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135)), 232, 4)))
	if v1218 != int32(2025223210) {
		goto L301
	} else {
		goto L302
	}
L295:
	;
	v1195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135)), 125, 1))))
	if v1195 == int32(0) {
		v1215 = v1194
		goto L294
	} else {
		goto L296
	}
L296:
	;
	v1198 = int32(-140)
	v1199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135)), 120, 4)))
	v1201 = v1199 - int32(2092137208)
	if base.Ui32(int32(6)) < base.Ui32(v1201) {
		v1215 = v1198
		goto L294
	} else {
		goto L297
	}
L297:
	;
	if int32(base.Ui32(int32(75))>>(uint(v1201)%32))&int32(1) == int32(0) {
		v1215 = v1198
		goto L294
	} else {
		goto L298
	}
L298:
	;
	v1212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1201+int32(15940988))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1125)), 0, 4))) = v1212
	v1215 = int32(0)
	goto L294
L299:
	;
	v1246 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135)), 14, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1129)), 0, 4))) = v1246
	goto L284
L300:
	;
	if v1224 != 0 {
		v1253 = v1224
		goto L280
	} else {
		goto L314
	}
L301:
	;
	v1221 = int32(-140)
	goto L303
L302:
	;
	v1221 = v1215
	goto L303
L303:
	;
	v1222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135)), 237, 1))))
	if v1222 != 0 {
		goto L304
	} else {
		goto L305
	}
L304:
	;
	v1223 = v1221
	goto L306
L305:
	;
	v1223 = v1215
	goto L306
L306:
	;
	if v1215 != 0 {
		goto L307
	} else {
		goto L308
	}
L307:
	;
	v1224 = v1215
	goto L309
L308:
	;
	v1224 = v1223
	goto L309
L309:
	;
	if v1224 != 0 {
		goto L300
	} else {
		goto L310
	}
L310:
	;
	v1225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135)), 293, 1))))
	if v1225 == int32(0) {
		goto L300
	} else {
		goto L311
	}
L311:
	;
	v1228 = int32(-140)
	v1229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135)), 288, 4)))
	v1231 = v1229 - int32(2092137208)
	if base.Ui32(int32(6)) < base.Ui32(v1231) {
		v1253 = v1228
		goto L280
	} else {
		goto L312
	}
L312:
	;
	if int32(base.Ui32(int32(75))>>(uint(v1231)%32))&int32(1) == int32(0) {
		v1253 = v1228
		goto L280
	} else {
		goto L313
	}
L313:
	;
	v1242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231+int32(15940996))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 0, 4))) = v1242
	goto L299
L314:
	;
	goto L299
L315:
	;
	v1258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 940, 4)))
	if v1258 != 0 {
		goto L316
	} else {
		goto L317
	}
L316:
	;
	v1259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 928, 4)))
	if v1258 != v1259 {
		goto L192
	} else {
		goto L319
	}
L317:
	;
	goto L318
L318:
	;
	v1261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 936, 4)))
	if v1261 != int32(-1) {
		goto L320
	} else {
		goto L321
	}
L319:
	;
	goto L318
L320:
	;
	v1264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 924, 4)))
	if v1261 != v1264 {
		goto L192
	} else {
		goto L323
	}
L321:
	;
	goto L322
L322:
	;
	v1266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 932, 4)))
	v1267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 920, 4)))
	if v1267 < v1266 {
		goto L192
	} else {
		goto L324
	}
L323:
	;
	goto L322
L324:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 944, 4))) = v985
	goto L195
L325:
	;
	v1290 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1016, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v1290
	v1346 = v1289
	goto L156
L326:
	;
	v1308 = v705 - v291 + v697
	v1309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1033, 1))))
	if v1309 != 0 {
		goto L327
	} else {
		goto L328
	}
L327:
	;
	v1310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1028, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1044, 4))) = v1310
	v1314 = int32(0)
	goto L329
L328:
	;
	v1314 = int32(-140)
	goto L329
L329:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v1308
	v1316 = F_wolfSSL_Malloc(m, v1308)
	mBase = m.M
	v1317 = m.ExcPending
	if v1317 != 0 {
		goto L32
	} else {
		goto L330
	}
L330:
	;
	if v1316 == int32(0) {
		goto L331
	} else {
		goto L332
	}
L331:
	;
	v1346 = int32(-125)
	goto L156
L332:
	;
	goto L333
L333:
	;
	v1321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v1321 != 0 {
		goto L334
	} else {
		goto L335
	}
L334:
	;
	base.MemoryCopy(m, v1316, v500, v1321)
	goto L336
L335:
	;
	goto L336
L336:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v1316
	v1346 = v1314
	goto L156
L337:
	;
	base.MemoryCopy(m, v767, v494+v1326, v766)
	goto L339
L338:
	;
	goto L339
L339:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v767
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v766
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 944, 4))) = v766 + v1326
	v1346 = int32(0)
	goto L156
L340:
	;
	m.G0 = v26 + int32(1120)
	if v1527|v408 != 0 {
		goto L377
	} else {
		goto L378
	}
L341:
	;
	v1364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4)))
	if v1364 == int32(0) {
		goto L342
	} else {
		goto L343
	}
L342:
	;
	v1527 = int32(0)
	goto L340
L343:
	;
	goto L344
L344:
	;
	v1368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 4)))
	v1369 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 940, 4))) = v1369
	if v1368 != 0 {
		goto L346
	} else {
		goto L347
	}
L345:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1500
	v1527 = v1503
	goto L340
L346:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 992, 8))) = int64(0)
	v1374, v1374__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v26, int32(976), v1374, v1374__h)
	base.Simd_p_v128_store(m, v26, int32(960), v19, v19__h)
	v1379 = int32(944)
	base.Simd_p_v128_store(m, v26, v1379, v19, v19__h)
	v1388 = F_GetASN_Items(m, int32(15940724), v26+v1379, int32(2), int32(0), v1364, v26+int32(940), v1368)
	mBase = m.M
	if v1388 != 0 {
		v1468 = v1388
		goto L349
	} else {
		goto L350
	}
L347:
	;
	goto L348
L348:
	;
	v1493 = int32(-173)
	if l2 == int32(0) {
		v1527 = v1493
		goto L340
	} else {
		goto L376
	}
L349:
	;
	if l2 == int32(0) {
		v1527 = v1468
		goto L340
	} else {
		goto L369
	}
L350:
	;
	v1389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 940, 4)))
	if base.Ui32(v1368) <= base.Ui32(v1389) {
		v1468 = v1388
		goto L349
	} else {
		goto L351
	}
L351:
	;
	v1393 = int32(0)
	goto L352
L352:
	;
	v1415 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 932, 1))) = uint8(v1415)
	v1418 = v26 + int32(1008)
	base.MemoryFill(m, v1418, v1415, int32(112))
	v1422 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1088, 1))) = uint8(v1422)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1052, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1072, 4))) = v26 + int32(932)
	v1436 = F_GetASN_Items(m, int32(15940736), v1418, int32(4), v1415, v1364, v26+int32(940), v1368)
	mBase = m.M
	v1437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 940, 4)))
	if v1436 != 0 {
		goto L355
	} else {
		goto L356
	}
L353:
	;
	if v1455 != 0 {
		goto L366
	} else {
		goto L367
	}
L354:
	;
	v1450 = int32(-160)
	v1452 = base.B2i32(v1448 == v1450)
	if v1448 == v1450 {
		goto L359
	} else {
		goto L360
	}
L355:
	;
	v1448 = v1436
	v1449 = v1437
	goto L354
L356:
	;
	goto L357
L357:
	;
	v1439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1096, 4)))
	v1440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1056, 4)))
	v1441 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 932, 1))))
	v1444 = F_DecodeExtensionType(m, v1437+v1364, v1439, v1440, v1441, l0, v26+int32(936))
	mBase = m.M
	v1445 = m.ExcPending
	if v1445 != 0 {
		goto L32
	} else {
		goto L358
	}
L358:
	;
	v1446 = v1437 + v1439
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 940, 4))) = v1446
	v1448 = v1444
	v1449 = v1446
	goto L354
L359:
	;
	v1453 = v1450
	goto L361
L360:
	;
	v1453 = v1393
	goto L361
L361:
	;
	if v1448 == v1450 {
		goto L362
	} else {
		goto L363
	}
L362:
	;
	v1455 = int32(0)
	goto L364
L363:
	;
	v1455 = v1448
	goto L364
L364:
	;
	if base.B2i32(v1455 == int32(0))&base.B2i32(base.Ui32(v1449) < base.Ui32(v1368)) != 0 {
		v1393 = v1453
		goto L352
	} else {
		goto L365
	}
L365:
	;
	goto L353
L366:
	;
	v1460 = v1455
	goto L368
L367:
	;
	v1460 = v1453
	goto L368
L368:
	;
	v1468 = v1460
	goto L349
L369:
	;
	v1488 = base.B2i32(v1468 == int32(-160))
	if v1468 == int32(-160) {
		goto L370
	} else {
		goto L371
	}
L370:
	;
	v1489 = int32(0)
	goto L372
L371:
	;
	v1489 = v1468
	goto L372
L372:
	;
	if v1468 == int32(-160) {
		goto L373
	} else {
		goto L374
	}
L373:
	;
	v1492 = int32(-160)
	goto L375
L374:
	;
	v1492 = int32(0)
	goto L375
L375:
	;
	v1500 = v1492
	v1503 = v1489
	goto L345
L376:
	;
	v1500 = v1369
	v1503 = v1493
	goto L345
L377:
	;
	v1547 = v1527
	goto L379
L378:
	;
	v1547 = v289
	goto L379
L379:
	;
	if v289 != 0 {
		goto L380
	} else {
		goto L381
	}
L380:
	;
	v1548 = v1547
	goto L382
L381:
	;
	v1548 = v1527
	goto L382
L382:
	;
	return v1548
}
